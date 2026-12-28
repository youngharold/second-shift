// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNotesSurviveARestart(t *testing.T) {
	file := filepath.Join(t.TempDir(), "notes.json")
	c := Check{Name: "site", Every: 300}
	b, it, now, _ := setup(c)
	*now = now.AddDate(0, 1, 0)
	it.Since = *now
	for i := 0; i < 5; i++ {
		b.note(it, Result{Problem: "answers with error 522"})
	}
	if err := writeMemory(file, b.remember()); err != nil {
		t.Fatal(err)
	}

	b2, it2, now2, told := setup(c)
	*now2 = now.Add(10 * time.Minute)
	m, err := readMemory(file)
	if err != nil {
		t.Fatal(err)
	}
	b2.recall(m)
	if !it2.Down || it2.Looks != 5 || it2.Problem != "answers with error 522" || len(b2.events) != 2 {
		t.Fatalf("not remembered: %+v, %d events", it2, len(b2.events))
	}
	if len(*told) != 1 || !strings.HasPrefix((*told)[0], "I started again") {
		t.Fatalf("told %v", *told)
	}
	// Still down: that is no news. Then it comes back.
	for i := 0; i < 4; i++ {
		b2.note(it2, Result{Problem: "answers with error 522"})
	}
	if len(*told) != 1 {
		t.Fatalf("an old fault was told again: %v", *told)
	}
	b2.note(it2, Result{OK: true})
	b2.note(it2, Result{OK: true})
	if it2.Down || len(*told) != 2 || (*told)[1] != "site works again after 10 minutes" {
		t.Fatalf("told %v", *told)
	}
}

func TestNotesFromAWrongClock(t *testing.T) {
	for _, off := range []time.Duration{time.Hour, -60 * 365 * 24 * time.Hour} {
		b, it, now, told := setup(Check{Name: "site", Every: 300})
		at := now.Add(off)
		b.recall(memory{Saved: at, Events: []Event{{At: at, Text: "x"}}, Items: map[string]past{"site": {Down: true, Since: at, Looks: 9}}})
		if it.Down || it.Looks != 0 || len(b.events) != 0 || len(*told) != 0 {
			t.Fatalf("believed notes that are %v off", off)
		}
	}
}

func TestBrokenNotes(t *testing.T) {
	file := filepath.Join(t.TempDir(), "notes.json")
	if err := os.WriteFile(file, []byte(`{"saved":"2026-`), 0o600); err != nil {
		t.Fatal(err)
	}
	b, _, _, told := setup(Check{Name: "site", Every: 300})
	w := &Watcher{Board: b, keep: file}
	w.save()
	if s, _ := os.ReadFile(file); string(s) != `{"saved":"2026-` {
		t.Fatal("wrote over notes that had not been read")
	}
	w.recallFrom(file)
	w.recallFrom(file + ".none")
	if len(*told) != 0 || len(b.events) != 0 {
		t.Fatal("half a file was believed")
	}
	w.save()
	if _, err := readMemory(file); err != nil {
		t.Fatal(err)
	}
}

func TestOnlySoManyEventsAreKept(t *testing.T) {
	b, _, now, _ := setup(Check{Name: "site", Every: 300})
	m := memory{Saved: *now}
	for range 3 * eventCount {
		m.Events = append(m.Events, Event{At: *now, Text: "x"})
	}
	b.recall(m)
	if len(b.events) != eventCount {
		t.Fatalf("%d events", len(b.events))
	}
}

func TestUnsentMessagesSurvive(t *testing.T) {
	file := filepath.Join(t.TempDir(), "notes.json")
	b, _, now, _ := setup(Check{Name: "site", Every: 300})
	w := &Watcher{Board: b, keep: file, tell: newTeller(filepath.Join(t.TempDir(), "url"), "test")}
	w.recallFrom(file)
	w.tell.add(Event{At: *now, Bad: true, Text: "site: gone"})
	w.save()

	b2, _, _, _ := setup(Check{Name: "site", Every: 300})
	w2 := &Watcher{Board: b2, keep: file, tell: newTeller("somewhere", "test")}
	w2.tell.add(Event{At: *now, Text: "newer"})
	w2.recallFrom(file)
	if q := w2.tell.waiting(); len(q) != 2 || q[0].Text != "site: gone" || q[1].Text != "newer" {
		t.Fatalf("waiting: %v", q)
	}
}

func TestMessageOnItsWayIsNotForgotten(t *testing.T) {
	file := filepath.Join(t.TempDir(), "url")
	os.WriteFile(file, []byte("not an address"), 0o600)
	tl := newTeller(file, "test")
	tl.sending = []Event{{Text: "on its way"}}
	tl.add(Event{Text: "waits"})
	if q := tl.waiting(); len(q) != 2 || q[0].Text != "on its way" {
		t.Fatalf("waiting: %v", q)
	}
	tl.sending = nil
	tl.round(context.Background(), time.Now())
	if q := tl.waiting(); len(q) != 1 || tl.sending != nil {
		t.Fatalf("after a failure: %v, sending %v", q, tl.sending)
	}
}
