// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestJudge(t *testing.T) {
	fine := Disk{Name: "disk1", State: "ok", Size: 15 << 20, Free: 480 << 10, Heat: 38}
	for _, c := range []struct {
		change func(h *Health, d *Disk)
		open   string // what is known already
		want   string // bad ones have a !
	}{
		{func(h *Health, d *Disk) {}, "", ""},
		{func(h *Health, d *Disk) { h.Array = "stopped" }, "", "!its array is not running (stopped)"},
		{func(h *Health, d *Disk) { d.State = "bad" }, "", "!disk1 does not work any more"},
		{func(h *Health, d *Disk) { d.State = "closed" }, "", "!disk1 cannot be opened: there is no file system on it that the server knows"},
		{func(h *Health, d *Disk) { d.State = "care" }, "", "disk1 is not protected now: when it breaks, what is on it is gone"},
		{func(h *Health, d *Disk) { d.State, d.Name = "care", "parity2" }, "", "parity2 is not valid, so the disks are not protected as they should be"},
		{func(h *Health, d *Disk) { d.State, h.Array = "care", "" }, "", "disk1 can only be read"},
		{func(h *Health, d *Disk) { d.Errors = 1 }, "", "disk1 had 1 error"},
		{func(h *Health, d *Disk) { d.Heat = 50 }, "", "disk1 is hot, 50 °C"},
		{func(h *Health, d *Disk) { d.Heat = 49 }, "", ""},
		{func(h *Health, d *Disk) { d.Heat = 48 }, "disk1:heat", "disk1 is hot, 48 °C"},
		{func(h *Health, d *Disk) { d.Heat = 46 }, "disk1:heat", ""},
		{func(h *Health, d *Disk) { d.Heat, d.Flash = 60, true }, "", ""},
		{func(h *Health, d *Disk) { d.Heat, d.Flash = 70, true }, "", "disk1 is hot, 70 °C"},
		{func(h *Health, d *Disk) { d.Free = 12 << 10 }, "", "disk1 is nearly full, 13 GB free"},
		{func(h *Health, d *Disk) { d.Free = 27 << 10 }, "", ""},
		{func(h *Health, d *Disk) { d.Free = 27 << 10 }, "disk1:space", "disk1 is nearly full, 29 GB free"},
		{func(h *Health, d *Disk) { d.Free = 31 << 10 }, "disk1:space", ""},
		{func(h *Health, d *Disk) { d.Size, d.Free = 30<<10, 2<<10 }, "", ""}, // a stick to start from
		{func(h *Health, d *Disk) { d.Size, d.Free = 30<<10, 1<<10 }, "", "disk1 is nearly full, 1 GB free"},
		{func(h *Health, d *Disk) { d.Size, d.Free = 14<<10, 0 }, "", "disk1 is nearly full, 0 MB free"},
		{func(h *Health, d *Disk) { d.Size, d.Free = 200, 0 }, "", ""},
		{func(h *Health, d *Disk) { d.Size, d.Free = 0, 0 }, "", ""}, // no files on it
		{func(h *Health, d *Disk) { h.Heat = 95 }, "", "its processor is hot, 95 °C"},
		{func(h *Health, d *Disk) { h.Heat = 88 }, "heat", "its processor is hot, 88 °C"},
		{func(h *Health, d *Disk) { d.State, d.Errors, d.Heat, d.Free = "care", 7, 55, 0 }, "",
			"disk1 is not protected now: when it breaks, what is on it is gone|disk1 had 7 errors|disk1 is hot, 55 °C|disk1 is nearly full, 0 MB free"},
	} {
		h := &Health{Array: "started", Disks: []Disk{fine}}
		c.change(h, &h.Disks[0])
		var got []string
		for _, f := range h.judge(func(key string) bool { return key == c.open }) {
			if f.Bad {
				f.Text = "!" + f.Text
			}
			if got = append(got, f.Text); f.Fine == "" || f.Key == "" {
				t.Errorf("%+v", f)
			}
		}
		if s := strings.Join(got, "|"); s != c.want {
			t.Errorf("%q, want %q", s, c.want)
		}
	}
}

func TestTidy(t *testing.T) {
	h := &Health{Name: "a\x1b[2Jb\n" + strings.Repeat("x", 100), Busy: 900, Mem: 5, MemAll: 3, Heat: -4, Up: -1, Done: -5}
	for range 200 {
		h.Disks = append(h.Disks, Disk{Name: "d\u202e", State: "<b>", Size: 5, Free: 9, Heat: 9999, Errors: -1})
	}
	h.tidy()
	if h.Name != "a[2Jb"+strings.Repeat("x", 35) || h.Busy != 100 || h.Mem != 3 || h.Heat != 0 || h.Up != 0 || h.Done != 0 || len(h.Disks) != 200 {
		t.Errorf("%+v", h)
	}
	if d := h.Disks[0]; d != (Disk{Name: "d", State: "ok", Size: 5, Free: 5, Heat: 200}) {
		t.Errorf("%+v", d)
	}
}

func TestLookServer(t *testing.T) {
	answer, status := `{"name":"Tower","busy":7,"array":"started","disks":[{"name":"disk1","state":"ok","heat":55}]}`, 200
	away := ""
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if away != "" {
			http.Redirect(w, r, away, 302)
			return
		}
		if r.Method != "GET" || r.URL.Path != "/health.json" {
			t.Error(r.Method, r.URL.Path)
		}
		w.WriteHeader(status)
		w.Write([]byte(answer))
	}))
	c := &Check{Name: "Server", Server: strings.TrimPrefix(s.URL, "http://")}
	r := look(context.Background(), c)
	if !r.OK || r.Health == nil || r.Health.Name != "Tower" || r.Health.Disks[0].Heat != 55 {
		t.Errorf("%+v", r)
	}
	if !c.atHome() || c.needsNames() {
		t.Error("it is at home and has an address")
	}
	for _, other := range []string{"<html>", "{}", "null", `{"status":"down","error":"db"}`, `{"name":"\u0007"}`} {
		answer = other
		if r = look(context.Background(), c); r.OK || r.Problem != "says something that I do not understand" {
			t.Errorf("%s: %+v", other, r)
		}
	}
	answer, status = "a disk does not answer\n\x1b[2J", 503
	if r = look(context.Background(), c); r.Problem != "cannot say how it is: a disk does not answer[2J" {
		t.Errorf("%+v", r)
	}
	if status = 500; look(context.Background(), c).Problem != "answers with error 500" {
		t.Error("an error is fine")
	}
	if away = "/other"; look(context.Background(), c).Problem != "answers with error 302" {
		t.Error("it goes where the server sends it")
	}
	if s.Close(); look(context.Background(), c).Problem != "refuses the connection" {
		t.Error("nobody there is fine")
	}
}

// tower is a board with one server, and a clock that goes on by a minute with each look
type tower struct {
	*Board
	it  *Item
	at  time.Time
	h   Health
	say []string
	t   *testing.T
}

func aTower(t *testing.T) *tower {
	w := &tower{at: time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC), t: t}
	w.h = Health{Name: "Tower", Array: "started"}
	for i := 1; i <= 12; i++ {
		w.h.Disks = append(w.h.Disks, Disk{Name: fmt.Sprintf("disk%d", i), State: "ok", Size: 15 << 20, Free: 480 << 10, Heat: 38})
	}
	w.Board = newBoard("t", []Check{{Name: "Server", Server: "192.168.1.20:4246", Every: 60}, {Name: "Other", Every: 60}}, func(e Event) { w.say = append(w.say, e.Text) }, func() time.Time { return w.at })
	w.it = w.items[0]
	return w
}

func (w *tower) look(n int) {
	for range n {
		w.at = w.at.Add(time.Minute)
		h := w.h
		h.Disks = slices.Clone(h.Disks)
		w.note(w.it, Result{OK: true, Health: &h})
	}
}

// said wants these messages since the last time
func (w *tower) said(want ...string) {
	w.t.Helper()
	if !slices.Equal(w.say, want) {
		w.t.Errorf("it says %q, want %q", w.say, want)
	}
	w.say = nil
}

func (w *tower) row(state, text string) {
	w.t.Helper()
	if r := w.view().Groups[0].Rows[0]; r.State != state || r.Text != text {
		w.t.Errorf("%s %q, want %s %q", r.State, r.Text, state, text)
	}
}

// What is open does not hide what comes later
func TestFound(t *testing.T) {
	w := aTower(t)
	d := w.h.Disks
	w.look(3)
	w.row("ok", "works")
	d[0].Free = 10 << 10
	w.look(2)
	w.said()
	w.look(1)
	w.said("Server: disk1 is nearly full, 11 GB free")
	w.row("slow", "disk1 is nearly full, 11 GB free")
	d[1].State = "care"
	w.look(3)
	w.said("Server: disk2 is not protected now: when it breaks, what is on it is gone")
	d[2].Heat, d[3].Errors = 61, 500
	w.look(3)
	w.said("Server: disk4 had 500 errors", "Server: disk3 is hot, 61 °C")
	w.row("slow", "disk2 is not protected now: when it breaks, what is on it is gone, and 3 more")
	d[4].State = "bad"
	w.look(3)
	w.said("Server: disk5 does not work any more")
	w.row("down", "disk5 does not work any more, and 4 more")
	if s := w.view().Summary; s != "1 of 2 has a problem" {
		t.Error(s)
	}
	d[5].State = "bad" // a second one
	w.look(3)
	w.said("Server: disk6 does not work any more")
	for range 3 { // and then it is silent
		w.at = w.at.Add(time.Minute)
		w.note(w.it, Result{Problem: "does not answer"})
	}
	w.said("Server: does not answer")
	w.row("down", "does not answer")
	w.look(2)
	w.said("Server answers again after 4 minutes")
	w.row("down", "disk5 does not work any more, and 5 more")
	w.look(600) // nothing new for ten hours
	w.said()
	d[4].State, d[1].State = "ok", "ok"
	w.look(3)
	w.said("Server: disk5 works again", "Server: disk2 is protected again")
	w.h.Disks = append(slices.Clone(d[:5]), d[6:]...) // disk6 is out
	w.look(3)
	w.said("Server: disk6 is not in its list any more")
	w.row("slow", "disk6 is not in its list any more, and 3 more")
	w.look(60 * 25) // it was taken out on purpose
	w.row("slow", "disk4 had 500 errors, and 2 more")
	w.said()
}

// What cannot be seen any more is no good news, and what is worse is told alone
func TestFoundHidden(t *testing.T) {
	for _, c := range []struct {
		before, after func(h *Health, d *Disk)
		want          string
	}{
		{func(h *Health, d *Disk) { d.Errors = 5 }, func(h *Health, d *Disk) { d.State = "bad" }, "disk1 does not work any more"},
		{func(h *Health, d *Disk) { d.State = "care" }, func(h *Health, d *Disk) { d.State = "bad" }, "disk1 does not work any more"},
		{func(h *Health, d *Disk) { d.Free = 0 }, func(h *Health, d *Disk) { d.State, d.Size = "closed", 0 }, "disk1 cannot be opened: there is no file system on it that the server knows"},
		{func(h *Health, d *Disk) { d.State = "closed" }, func(h *Health, d *Disk) { d.State = "bad" }, "disk1 does not work any more"},
		{func(h *Health, d *Disk) { d.Free = 0 }, func(h *Health, d *Disk) { h.Array, d.Size = "stopped", 0 }, "its array is not running (stopped)"},
		{func(h *Health, d *Disk) { d.Errors = 5 }, func(h *Health, d *Disk) { d.Name = "disk1 new" }, "disk1 is not in its list any more"},
	} {
		w := aTower(t)
		fine := w.h.Disks[0]
		c.before(&w.h, &w.h.Disks[0])
		w.look(4)
		if len(w.say) != 1 {
			t.Error(w.say)
		}
		w.say = nil
		w.h.Disks[0] = fine
		c.after(&w.h, &w.h.Disks[0])
		w.look(5)
		w.said("Server: " + c.want)
	}
}

// Full again after an hour with room: it is told a day after the last time, and not never
func TestFoundAgain(t *testing.T) {
	w := aTower(t)
	d := &w.h.Disks[0]
	d.Free = 0
	w.look(60)
	d.Free = 400 << 10
	w.look(60)
	w.said("Server: disk1 is nearly full, 0 MB free", "Server: disk1 has room again")
	d.Free = 0
	w.look(20 * 60)
	w.said()
	w.look(5 * 60)
	w.said("Server: disk1 is nearly full, 0 MB free")
	w.look(5 * 24 * 60)
	w.said()
	d.Free = 400 << 10
	w.look(3)
	w.said("Server: disk1 has room again")
}

// It comes and goes, and then something happens to the watcher or to the server
func TestFoundMutedAndGone(t *testing.T) {
	muted := func() *tower {
		w := aTower(t)
		for range 4 {
			w.h.Disks[0].State = "ok"
			w.look(3)
			w.h.Disks[0].State = "bad"
			w.look(3)
		}
		if !strings.Contains(w.say[len(w.say)-1], "I stay quiet about it") {
			t.Fatal(w.say)
		}
		w.say = nil
		return w
	}
	w := muted()
	w.look(58)
	w.said()
	w.look(3)
	w.said("Server: disk1 does not work any more, for an hour now")
	w = muted() // the watcher starts again
	s, _ := json.Marshal(w.remember())
	var m memory
	json.Unmarshal(s, &m)
	n := aTower(t)
	n.at, n.h = w.at.Add(5*time.Hour), w.h
	n.recall(m)
	n.say = nil
	n.look(50)
	n.said()
	n.look(12)
	n.said("Server: disk1 does not work any more, for an hour now")
	w = muted() // the server is off, and the disk works when it comes back
	w.at = w.at.Add(90 * time.Minute)
	w.h.Disks[0].State = "ok"
	w.look(50)
	w.said()
	w.look(20)
	w.said("Server: disk1 works again, for an hour now")
}

// A server with other disks each time does not fill the messages
func TestFoundLoud(t *testing.T) {
	w := aTower(t)
	for i := range 600 {
		for k := range w.h.Disks {
			w.h.Disks[k].Name, w.h.Disks[k].Heat = fmt.Sprint(i/4, "-", k), 99
		}
		w.look(1)
	}
	if n := len(w.say); n > mostNews*11 || n < 3 {
		t.Error(n)
	}
	if !slices.ContainsFunc(w.say, func(s string) bool { return strings.Contains(s, "so much changes there") }) {
		t.Error(w.say[:5])
	}
	w = aTower(t) // what there was no room for is told later, the good news too
	w.h.Disks[2].State = "bad"
	w.look(3)
	w.said("Server: disk3 does not work any more")
	w.it.news = slices.Repeat([]time.Time{w.at}, mostNews)
	w.h.Disks[2].State, w.h.Disks[3].State = "ok", "bad"
	w.look(6)
	w.said("Server: so much changes there that I stay quiet for a while. Its page shows how it is.")
	s, _ := json.Marshal(w.remember()) // and after a new start of the watcher too
	var m memory
	json.Unmarshal(s, &m)
	n := aTower(t)
	n.at, n.h = w.at, w.h
	n.recall(m)
	n.say = nil
	n.look(3)
	n.said("Server: disk4 does not work any more", "Server: disk3 works again")
	w.look(52)
	w.said()
	w.look(5)
	w.said("Server: disk4 does not work any more", "Server: disk3 works again")
}

// While nobody can see how something is, nothing is told, and nothing is forgotten
func TestFoundAway(t *testing.T) {
	w := aTower(t)
	d := &w.h.Disks[0]
	d.Free = 0
	w.look(3)
	w.said("Server: disk1 is nearly full, 0 MB free")
	fine := *d
	w.h.Array, d.Size = "stopped", 0
	w.look(5)
	w.said("Server: its array is not running (stopped)")
	w.row("down", "its array is not running (stopped)")
	*d, w.h.Array = fine, "started"
	d.Free = 900 << 10
	w.look(3)
	w.said("Server: its array runs again", "Server: disk1 has room again")
	d.Errors = 4
	w.look(3)
	w.said("Server: disk1 had 4 errors")
	for range 5 { // out for a moment, again and again
		all := w.h.Disks
		w.h.Disks = all[1:]
		w.look(2)
		w.h.Disks = all
		w.look(2)
	}
	w.said()
	all := w.h.Disks // away for an evening, as every evening
	w.h.Disks = all[1:]
	w.look(60 * 20)
	w.said("Server: disk1 is not in its list any more")
	w.h.Disks = all
	w.look(60)
	w.said("Server: disk1 is in its list again")
	w.at = w.at.Add(40 * time.Hour) // nobody hears from the server, and then a disk is missing
	w.h.Disks = append(slices.Clone(all[:11]), Disk{Name: "stick", State: "ok"})
	w.look(1)
	w.h.Disks = all[:11]
	w.look(5)
	w.said("Server: disk12 is not in its list any more")
}

// Whatever happens, in the end somebody has heard how it is, once
func TestFoundSettles(t *testing.T) {
	seeds := uint64(12)
	if n, err := strconv.ParseUint(os.Getenv("SEEDS"), 10, 32); err == nil {
		seeds = n
	}
	for seed := range seeds {
		r := rand.New(rand.NewPCG(seed, 7))
		w := aTower(t)
		w.h.Disks = w.h.Disks[:5]
		all := slices.Clone(w.h.Disks)
		out := map[int]bool{}
		for range 250 {
			switch i := r.IntN(len(all)); r.IntN(9) {
			case 0, 1:
				all[i].State = []string{"ok", "bad", "care", "closed"}[r.IntN(4)]
			case 2:
				all[i].Errors = int64(r.IntN(2) * 5)
			case 3:
				all[i].Free = int64(r.IntN(2)) * 480 << 10
			case 4:
				all[i].Heat = 38 + r.IntN(2)*30
			case 5:
				out[i] = !out[i]
			case 6:
				w.h.Array = []string{"started", "stopped"}[r.IntN(2)]
			case 7:
				w.at = w.at.Add(time.Duration(r.IntN(30)) * time.Hour)
			case 8:
				s, _ := json.Marshal(w.remember())
				var m memory
				json.Unmarshal(s, &m)
				n := aTower(t)
				n.at, n.h = w.at.Add(time.Minute), w.h
				n.recall(m)
				w = n
			}
			w.h.Disks = nil
			for i, d := range all {
				if !out[i] {
					w.h.Disks = append(w.h.Disks, d)
				}
			}
			w.look(1 + r.IntN(90))
		}
		w.h.Array, w.h.Disks = "started", slices.Clone(all)
		w.look(60 * 30)
		w.say = nil
		w.look(60 * 30)
		if len(w.say) > 0 {
			t.Fatalf("seed %d: nothing changes, and it says %q", seed, w.say)
		}
		want := map[string]bool{}
		for _, f := range w.h.judge(w.it.isOpen) {
			want[f.Key] = true
		}
		for _, k := range w.it.found {
			if k.hidden { // nobody can know, so it stays as it was
				continue
			}
			if k.Said != want[k.Key] || k.Open != want[k.Key] || k.Hushed {
				t.Errorf("seed %d: %+v, and it is %v", seed, *k, want[k.Key])
			}
			delete(want, k.Key)
		}
		if len(want) > 0 {
			t.Errorf("seed %d: nobody has heard of %v", seed, want)
		}
	}
}

// A hot disk is told once a day, however often it goes up and down
func TestFoundOften(t *testing.T) {
	for _, half := range []int{1, 2, 5, 30} {
		w := aTower(t)
		n := 0
		for w.at.Before(time.Date(2027, 3, 2, 11, 0, 0, 0, time.UTC)) {
			w.h.Disks[0].Heat = 50
			w.look(half)
			w.h.Disks[0].Heat = []int{49, 40, 0}[n%3]
			w.look(half)
			n++
		}
		if len(w.say) > 2 || half > 2 && len(w.say) != 2 {
			t.Errorf("every %d minutes: %d messages, %q", half, len(w.say), w.say[:min(len(w.say), 6)])
		}
		w.say = nil
		w.h.Disks[0].Heat = 30
		w.look(4)
		w.at = w.at.Add(daily)
		w.h.Disks[0].Heat = 55
		w.look(3)
		w.say = w.say[max(0, len(w.say)-1):]
		w.said("Server: disk1 is hot, 55 °C")
	}
	w := aTower(t) // and what is broken may not fill the messages either
	for range 24 * 6 {
		w.h.Disks[0].State = "care"
		w.look(5)
		w.h.Disks[0].State = "ok"
		w.look(5)
	}
	if len(w.say) > 10 || len(w.say) < 5 || !strings.Contains(w.say[len(w.say)-1], "comes and goes") {
		t.Errorf("%d messages: %q", len(w.say), w.say)
	}
}

func TestFoundMany(t *testing.T) {
	w := aTower(t)
	for i := range w.h.Disks {
		w.h.Disks[i].Heat = 52
	}
	w.h.Array = "stopped"
	w.look(3)
	w.said("Server: its array is not running (stopped), and 12 more things")
	for i := range w.h.Disks {
		w.h.Disks[i].Heat = 40
	}
	w.look(3)
	w.said("Server: disk1 is not hot any more, and 11 more things")
	w.h.Array = "started"
	w.look(3)
	w.said("Server: its array runs again")
	// Something with other names each time does not fill the memory
	for i := range 2000 {
		for k := range w.h.Disks {
			w.h.Disks[k].Name, w.h.Disks[k].Heat = fmt.Sprint(i/3, "-", k), 99
		}
		w.look(1)
	}
	if n := len(w.it.found); n > mostFound {
		t.Error(n)
	}
	h := Health{Name: "Tower"} // a bad one far behind is not cut off before anybody has looked
	for i := range 70 {
		h.Disks = append(h.Disks, Disk{Name: fmt.Sprint("d", i), State: "ok"})
	}
	h.Disks[69].State = "bad"
	w = aTower(t)
	w.h = h
	w.look(3)
	w.said("Server: d69 does not work any more")
	if n := len(w.it.Health.Disks); n != mostDisks {
		t.Error(n)
	}
}

// After a restart it still knows what it has told, and says when it is over
func TestFoundKept(t *testing.T) {
	w := aTower(t)
	w.h.Disks[0].State, w.h.Disks[1].Heat, w.h.Disks[2].Heat = "bad", 60, 60
	w.look(3)
	w.h.Disks[2].Heat = 30
	w.look(3)
	s, _ := json.Marshal(w.remember())
	var m memory
	if err := json.Unmarshal(s, &m); err != nil {
		t.Fatal(err)
	}
	n := aTower(t)
	n.at, n.h = w.at.Add(time.Minute), w.h
	n.recall(m)
	n.say = nil
	n.h.Disks[2].Heat = 60 // told today
	n.look(10)
	n.said()
	n.row("down", "disk1 does not work any more, and 2 more")
	n.h.Disks[0].State, n.h.Disks[1].Heat = "ok", 30
	n.look(3)
	n.said("Server: disk1 works again", "Server: disk2 is not hot any more")
	n.clockMoved(time.Hour)
	var old memory // written by an older version
	if err := json.Unmarshal([]byte(`{"saved":"2027-03-01T12:00:00Z","items":{"Server":{"since":"2027-03-01T12:00:00Z","warn":"disk1 is hot","looks":5,"good":5}}}`), &old); err != nil {
		t.Fatal(err)
	}
	o := aTower(t)
	if !o.recall(old) || o.it.Looks != 5 {
		t.Error("an older note is lost")
	}
}

func TestServerRow(t *testing.T) {
	w := aTower(t)
	w.look(1)
	w.at = w.at.Add(100 * time.Second)
	if r := w.view().Groups[0].Rows[0]; r.Health.Name != "Tower" || r.Age != 100 || r.Old {
		t.Errorf("%+v", r)
	}
	w.at = w.at.Add(100 * time.Second)
	if r := w.view().Groups[0].Rows[0]; !r.Old {
		t.Errorf("%+v", r)
	}
	w.it.Every = 300 // it is asked less often
	if r := w.view().Groups[0].Rows[0]; r.Old {
		t.Errorf("%+v", r)
	}
	w.h.Disks[0].State = "bad"
	w.it.Every = 60
	if d := w.note(w.it, Result{OK: true, Health: &w.h}); d != 20*time.Second {
		t.Error("something bad is looked at again after", d)
	}
}

// Two checks in different groups can have one name, and each keeps its own past
func TestSameName(t *testing.T) {
	now := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)
	both := func() *Board {
		return newBoard("t", []Check{{Name: "Tower", Group: "Home", Every: 60}, {Name: "Tower", Group: "Work", Every: 60}}, func(Event) {}, func() time.Time { return now })
	}
	b := both()
	b.items[0].Down, b.items[0].Since, b.items[1].Since = true, now, now
	n := both()
	n.recall(b.remember())
	if !n.items[0].Down || n.items[1].Down {
		t.Error("one has the past of the other")
	}
}

// What was too much for the hour is told later as it is then, and an hour is an hour
func TestFoundLateHour(t *testing.T) {
	w := aTower(t)
	d := &w.h.Disks[0]
	for range 4 {
		d.State = "ok"
		w.look(3)
		d.State = "bad"
		w.look(3)
	}
	w.say = nil
	w.it.news, w.it.loud = slices.Repeat([]time.Time{w.at.Add(30 * time.Minute)}, mostNews), w.at
	w.look(80) // steady for an hour, and no room to say it
	w.said()
	d.State = "ok"
	w.look(16)
	w.said()
	w.look(60)
	w.said("Server: disk1 works again, for an hour now")

	w = aTower(t)
	d = &w.h.Disks[0]
	w.it.loud = w.at
	for i := range 8 {
		d.State = []string{"bad", "ok"}[i%2]
		w.it.news = slices.Repeat([]time.Time{w.at}, mostNews)
		w.look(3)
	}
	w.say = nil
	w.it.news = nil
	w.look(30) // it comes and goes, nobody has heard of it, and it works
	w.said()
}
