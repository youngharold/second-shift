// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"math/rand/v2"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Watcher is the part that goes out and looks.
type Watcher struct {
	*Board
	conf   *Config
	tell   *Teller
	dir    string // for the small files shared with the rest of the phone, may be empty
	slots  chan struct{}
	keep   string // file with the notes for the next run, empty for none
	saving sync.Mutex
	// The notes of the last run have been read, or there are none
	recalled atomic.Bool
	began    time.Time // the rounds are counted from here
}

// Every packet keeps the radio awake for two more seconds. Looks that are spread
// over the minute would never let it sleep, so they are made together, in rounds.
const round = time.Minute

// untilRound stretches or cuts a wait so that it ends at the start of a round, or
// in the middle of one for what is looked at twice as often. Shorter waits stay
// as they are: a new fault is looked at again at once.
func untilRound(sofar, wait time.Duration) time.Duration {
	step := round
	if wait < round {
		step = round / 2
	}
	if wait < step {
		return wait
	}
	at := (sofar + wait).Round(step)
	if at <= sofar {
		at += step
	}
	return at - sofar
}

// firstWait spreads what is looked at less often over the rounds.
func firstWait(n int, every time.Duration) time.Duration {
	if every < 2*round {
		return every
	}
	return time.Duration(1+n%int(every/round)) * round
}

// online is true when at least one well-known address accepts a connection.
func (w *Watcher) online(ctx context.Context) bool {
	return anyAnswers(ctx, w.conf.Anchors, false)
}

func anyAnswers(ctx context.Context, addrs []string, refusedIsAlive bool) bool {
	ctx, stop := context.WithTimeout(ctx, hostTimeout)
	defer stop()
	got := make(chan bool, len(addrs))
	for _, a := range addrs {
		go func() { got <- lookPort(ctx, a, refusedIsAlive).Problem == "" }()
	}
	for range addrs {
		if <-got {
			return true
		}
	}
	return false
}

// sureOnline asks twice, so that a single lost packet is not an outage.
func (w *Watcher) sureOnline(ctx context.Context) bool {
	if w.online(ctx) {
		return true
	}
	time.Sleep(3 * time.Second)
	return w.online(ctx)
}

// homeAnswers is true when any other machine at home can be reached.
func (w *Watcher) homeAnswers(ctx context.Context, but *Item) bool {
	var addrs []string
	for _, it := range w.items {
		if a := it.TCP + it.Host + it.Server; it != but && a != "" && it.atHome() && len(addrs) < 5 {
			addrs = append(addrs, a)
		}
	}
	return anyAnswers(ctx, addrs, true)
}

// namesWork is true when at least one well-known name can be looked up.
func (w *Watcher) namesWork(ctx context.Context) bool {
	ctx, stop := context.WithTimeout(ctx, 2*hostTimeout)
	defer stop()
	got := make(chan bool, len(w.conf.Names))
	for _, n := range w.conf.Names {
		go func() {
			_, err := net.DefaultResolver.LookupHost(ctx, n)
			got <- err == nil
		}()
	}
	for range w.conf.Names {
		if <-got {
			return true
		}
	}
	return false
}

func (w *Watcher) watch(ctx context.Context, n int, it *Item) {
	home, names := it.atHome(), it.needsNames()
	wait := time.Duration(rand.Int64N(int64(min(it.Every, 20)))+1) * time.Second
	for first := true; ; {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		w.beat(it)
		wait = 10 * time.Second
		if !home && (w.offlineFor() > 0 || names && w.namesGone()) {
			continue
		}
		w.slots <- struct{}{}
		r := look(ctx, &it.Check)
		<-w.slots
		// A failure only counts when the reason is not on our own side
		if !r.OK {
			switch {
			case home:
				if !w.homeAnswers(ctx, it) && !w.sureOnline(ctx) {
					w.setOnline(false)
					continue
				}
			case !w.sureOnline(ctx):
				w.setOnline(false)
				continue
			case r.NoName && !w.namesWork(ctx):
				w.setNames(false)
				continue
			}
		}
		wait = w.note(it, r)
		if first && r.OK {
			wait = firstWait(n, wait)
		}
		first = false
		wait = untilRound(time.Since(w.began), wait)
	}
}

// touch leaves a note for the rest of the phone.
func (w *Watcher) touch(name string) {
	if w.dir == "" {
		return
	}
	if err := os.WriteFile(filepath.Join(w.dir, name), []byte(time.Now().Format(time.RFC3339)+"\n"), 0o644); err != nil {
		log.Print("note: ", err)
	}
}

// supervise looks after the watcher itself.
//
//	online    is written while the internet can be reached. Without it, a phone
//	          that lives on its own starts again after an hour.
//	alive     is written while everything is being looked at. When it gets old,
//	          the watcher is started again from outside.
//	no-data   is written when neither the internet nor a machine at home has
//	          answered for minutes. The Wi-Fi program then joins anew.
func (w *Watcher) supervise(ctx context.Context) {
	lastNote := time.Now()
	for {
		// Offline, it looks often. Otherwise once per round, like everything else
		if wait := 20 * time.Second; w.offlineFor() > 0 {
			time.Sleep(wait)
		} else {
			time.Sleep(untilRound(time.Since(w.began), round))
		}
		w.setOnline(w.sureOnline(ctx))
		if w.offlineFor() == 0 {
			w.touch("online")
		}
		if w.offlineFor() == 0 && w.namesGone() && w.namesWork(ctx) {
			w.setNames(true)
		}
		if w.offlineFor() > 3*time.Minute && time.Since(lastNote) > 3*time.Minute && !w.homeAnswers(ctx, nil) {
			w.touch("no-data")
			lastNote = time.Now()
		}
		if s := w.stuck(); s != "" {
			log.Print("not looked at in time: ", s)
		} else {
			w.touch("alive")
		}
	}
}

// goodbye sends a last message when the phone is about to leave its post.
func (w *Watcher) goodbye(ctx context.Context) {
	if w.dir == "" {
		return
	}
	file := filepath.Join(w.dir, "leaving")
	for ; ; time.Sleep(2 * time.Second) {
		why, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		c, stop := context.WithTimeout(ctx, 10*time.Second)
		list := append(w.tell.take(), Event{At: time.Now(), Bad: true, Text: "I am leaving my post: " + strings.TrimSpace(string(why))})
		if err := w.tell.send(c, list); err != nil && !errors.Is(err, fs.ErrNotExist) {
			w.tell.putBack(list) // the next run sends it
		}
		stop()
		w.save()
		w.touch("said-goodbye")
		return
	}
}

// start waits for a connection and the right time, then watches everything.
func (w *Watcher) start(ctx context.Context, clock bool) {
	for n := 0; !w.online(ctx); n++ {
		w.setStage("Waiting for a connection")
		if n%60 == 0 {
			log.Print("waiting for a connection")
		}
		if n%36 == 35 && !w.homeAnswers(ctx, nil) {
			w.touch("no-data")
		}
		w.touch("alive")
		time.Sleep(5 * time.Second)
	}
	if clock {
		// Certificates cannot be checked with a wrong clock. If it was set
		// since the phone started, there is no need to wait.
		for {
			d, err := clockError(ctx, w.conf.NTP)
			if err == nil {
				err = setClock(d)
			}
			if err == nil {
				w.clockMoved(d)
				log.Printf("clock set, it was off by %v", d.Round(time.Millisecond))
				break
			}
			log.Print("clock: ", err)
			if time.Now().After(notBefore) {
				break
			}
			w.setStage("Waiting for the time servers")
			w.touch("alive")
			time.Sleep(10 * time.Second)
		}
		go w.keepClock(ctx, w.conf.NTP)
	}
	if w.keep != "" {
		w.recallFrom(w.keep)
		go w.keepNotes()
	}
	w.setStage("")
	w.began = time.Now()
	w.touch("alive")
	for n, it := range w.items {
		w.beat(it)
		go w.watch(ctx, n, it)
	}
	go w.tell.run(ctx)
	w.supervise(ctx)
}
