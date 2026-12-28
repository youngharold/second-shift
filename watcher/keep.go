// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// memory is what the watcher still knows after a restart.
type memory struct {
	Saved  time.Time       `json:"saved"`
	Events []Event         `json:"events"`
	Items  map[string]past `json:"items"`
	Unsent []Event         `json:"unsent,omitempty"` // messages that did not get through yet
}

type past struct {
	Down     bool      `json:"down,omitempty"`
	Slow     bool      `json:"slow,omitempty"`
	CertSoon bool      `json:"cert_soon,omitempty"`
	CertEnd  time.Time `json:"cert_end,omitzero"`
	Problem  string    `json:"problem,omitempty"`
	Since    time.Time `json:"since"`
	Looks    int       `json:"looks"`
	Good     int       `json:"good"`
}

func (b *Board) remember() memory {
	b.mu.Lock()
	defer b.mu.Unlock()
	m := memory{Saved: b.now(), Events: slices.Clone(b.events), Items: map[string]past{}}
	for _, it := range b.items {
		m.Items[it.Name] = past{it.Down, it.Slow, it.CertSoon, it.CertEnd, it.Problem, it.Since, it.Looks, it.Good}
	}
	return m
}

// recall takes over what an earlier run knew. Call it when the clock is right.
// Something that was down stays down until it has been seen working, so its
// return is told, and a fault that is already known is not told twice.
func (b *Board) recall(m memory) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	sane := func(t time.Time) bool { return t.After(notBefore) && !t.After(now.Add(time.Minute)) }
	if !sane(m.Saved) {
		return false // written with a wrong clock
	}
	old := slices.DeleteFunc(slices.Clone(m.Events), func(e Event) bool { return !sane(e.At) })
	b.events = append(old, b.events...)
	if n := len(b.events); n > eventCount {
		b.events = slices.Clone(b.events[n-eventCount:])
	}
	for _, it := range b.items {
		p, ok := m.Items[it.Name]
		if !ok || it.Looks > 0 || !sane(p.Since) {
			continue
		}
		it.Down, it.Slow, it.Problem, it.Since = p.Down, p.Slow, p.Problem, p.Since
		it.CertSoon, it.CertEnd = p.CertSoon, p.CertEnd
		it.Looks, it.Good = p.Looks, p.Good
	}
	b.event(false, "I started again. My last note is from %s.", m.Saved.In(time.Local).Format("Jan 2, 15:04"))
	return true
}

func readMemory(file string) (m memory, err error) {
	s, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(s, &m)
	}
	return m, err
}

// writeMemory replaces the file in one step. Whenever the power goes, there is
// either the old one or the new one.
func writeMemory(file string, m memory) error {
	s, err := json.Marshal(m)
	if err != nil {
		return err
	}
	f, err := os.Create(file + ".new")
	if err != nil {
		return err
	}
	_, err = f.Write(s)
	err = errors.Join(err, f.Sync(), f.Close())
	if err == nil {
		err = os.Rename(file+".new", file)
	}
	if err != nil {
		return err
	}
	if d, err := os.Open(filepath.Dir(file)); err == nil {
		d.Sync()
		d.Close()
	}
	return nil
}

const (
	saveEvery = 10 * time.Minute
	saveCheck = 30 * time.Second
)

func (w *Watcher) recallFrom(file string) {
	defer w.recalled.Store(true)
	m, err := readMemory(file)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err != nil {
		log.Print("the notes of the last run cannot be read: ", err)
		return
	}
	if w.recall(m) && w.tell != nil {
		w.tell.putBack(m.Unsent)
	}
}

// save writes the notes down, now. Before the old ones have been read there is
// nothing to say, and it would only wipe them out.
func (w *Watcher) save() {
	if w.keep == "" || !w.recalled.Load() {
		return
	}
	w.saving.Lock()
	defer w.saving.Unlock()
	m := w.remember()
	if w.tell != nil {
		m.Unsent = w.tell.waiting()
	}
	if err := writeMemory(w.keep, m); err != nil {
		log.Print("cannot write the notes: ", err)
	}
}

// keepNotes saves every ten minutes, and soon after something has happened or a
// message has been sent.
func (w *Watcher) keepNotes() {
	last := time.Now()
	var seen time.Time
	unsent := 0
	for ; ; time.Sleep(saveCheck) {
		newest, n := w.newest(), 0
		if w.tell != nil {
			n = len(w.tell.waiting())
		}
		if time.Since(last) < saveEvery && newest.Equal(seen) && n == unsent {
			continue
		}
		w.save()
		last, seen, unsent = time.Now(), newest, n
	}
}

func (b *Board) newest() time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.events) == 0 {
		return time.Time{}
	}
	return b.events[len(b.events)-1].At
}
