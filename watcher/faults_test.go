// SPDX-License-Identifier: GPL-2.0-only
package main

// One test for each way in which the watcher once could have gone blind,
// cried wolf or kept quiet.

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var good, bad = Result{OK: true}, Result{Problem: "does not answer"}

func TestComingAndGoingDoesNotFillTheMessages(t *testing.T) {
	b, it, now, told := setup(Check{Name: "site", Every: 60})
	for range 40 {
		for _, r := range []Result{bad, bad, bad, good, good} {
			b.note(it, r)
			*now = now.Add(time.Minute)
		}
	}
	if len(*told) > 8 || !strings.Contains((*told)[len(*told)-1], "keeps failing and coming back") {
		t.Fatalf("%d messages: %v", len(*told), *told)
	}
	n := len(*told)
	for range 70 {
		b.note(it, good)
		*now = now.Add(time.Minute)
	}
	if len(*told) != n+1 || (*told)[n] != "site has been steady for an hour" {
		t.Fatalf("got %v", (*told)[n:])
	}
	for range 3 {
		b.note(it, bad)
	}
	if len(*told) != n+2 {
		t.Fatal("a later fault must be told again")
	}
}

func TestDownWhileQuietIsToldInTheEnd(t *testing.T) {
	b, it, now, told := setup(Check{Name: "site", Every: 60})
	for range 6 {
		for _, r := range []Result{bad, bad, bad, good, good} {
			b.note(it, r)
			*now = now.Add(time.Minute)
		}
	}
	for range 70 {
		b.note(it, bad)
		*now = now.Add(time.Minute)
	}
	if last := (*told)[len(*told)-1]; last != "site has been down for an hour: does not answer" {
		t.Fatal(last)
	}
}

func TestNowAndThenIsAFault(t *testing.T) {
	b, it, now, told := setup(Check{Name: "site", Every: 300})
	for i := range 60 {
		b.note(it, []Result{bad, bad, good}[i%3])
		*now = now.Add(5 * time.Minute)
	}
	if !it.Down || len(*told) != 1 || (*told)[0] != "site works only now and then: does not answer" {
		t.Fatalf("got %v", *told)
	}
	for range steadyGoods {
		b.note(it, good)
	}
	if it.Down || len(*told) != 2 {
		t.Fatalf("got %v", *told)
	}
}

func TestTwoCertificates(t *testing.T) {
	b, it, now, told := setup(Check{Name: "site", Every: 300, CertDays: 10})
	for i := range 40 {
		b.note(it, Result{OK: true, CertEnd: now.Add([]time.Duration{5, 80}[i%2] * 24 * time.Hour)})
	}
	if len(*told) != 1 || !it.CertSoon {
		t.Fatalf("got %v", *told)
	}
}

func TestDurationsCountFromTheFirstFailure(t *testing.T) {
	b, it, now, told := setup(Check{Name: "site", Every: 300})
	b.note(it, good)
	*now = now.Add(12 * 24 * time.Hour)
	b.note(it, bad)
	if s := b.view().Groups[0].Rows[0].Since; s != "0 seconds" {
		t.Errorf("a new failure has lasted for %s", s)
	}
	for range 5 {
		*now = now.Add(20 * time.Second)
		b.note(it, bad)
	}
	b.note(it, good)
	b.note(it, good)
	if last := (*told)[len(*told)-1]; last != "site works again after 1 minute" {
		t.Error(last)
	}
}

func TestAStuckSensorStopsNothing(t *testing.T) {
	b, it, _, _ := setup(Check{Name: "site"})
	var s sensors
	b.facts = s.facts
	if len(b.view().Device) != 0 {
		t.Error("facts from nowhere")
	}
	s.last.Store(&reading{time.Now().Add(-2 * time.Minute), []Fact{{"Speed", "384 MHz"}}})
	if d := b.view().Device; len(d) != 1 || d[0].Value != "do not answer" {
		t.Errorf("old numbers look new: %v", d)
	}
	// Even if reading itself hangs, the board must not
	hang := make(chan struct{})
	defer close(hang)
	b.facts = func() []Fact { <-hang; return nil }
	go b.view()
	time.Sleep(50 * time.Millisecond)
	done := make(chan struct{})
	go func() { b.note(it, bad); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the board waits for a sensor")
	}
}

func TestForgottenItem(t *testing.T) {
	b, it, _, _ := setup(Check{Name: "site", Every: 60})
	b.beat(it)
	b.note(it, good)
	if b.stuck() != "" {
		t.Fatal("too early")
	}
	it.beat = time.Now().Add(-10 * time.Minute)
	if b.stuck() != "site" || b.view().State != "down" {
		t.Fatal("nobody notices that the watching has stopped")
	}
}

func closedPort(t *testing.T) string {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

func openPort(t *testing.T) string {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	return l.Addr().String()
}

// run lets a watcher work for some seconds and returns what it told.
func run(t *testing.T, conf *Config, d time.Duration) (*Watcher, []string) {
	b := newBoard("test", conf.Checks, nil, time.Now)
	w := &Watcher{Board: b, conf: conf, tell: newTeller("", ""), dir: t.TempDir(), slots: make(chan struct{}, 4)}
	ctx, stop := context.WithCancel(context.Background())
	for _, it := range w.items {
		go w.watch(ctx, 0, it)
	}
	time.Sleep(d)
	stop()
	v := b.view()
	var told []string
	for _, e := range v.Events {
		told = append(told, e.Text)
	}
	return w, told
}

func TestDeadNameServerIsOneFault(t *testing.T) {
	old := net.DefaultResolver
	net.DefaultResolver = &net.Resolver{PreferGo: true, Dial: func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("nobody there")
	}}
	defer func() { net.DefaultResolver = old }()
	c := &Config{Anchors: []string{openPort(t)}, Names: []string{"example.com"}}
	for i := range 12 {
		c.Checks = append(c.Checks, Check{Name: fmt.Sprint("site ", i), URL: fmt.Sprintf("https://site-%d.example.com/", i), Every: 1})
	}
	home := Check{Name: "at home", TCP: openPort(t), Every: 1}
	c.Checks = append(c.Checks, home)
	w, told := run(t, c, 5*time.Second)
	if len(told) != 1 || !strings.HasPrefix(told[0], "The name server at home does not answer") {
		t.Errorf("got %d messages: %v", len(told), told)
	}
	if it := w.items[12]; it.Looks < 3 || it.Good != it.Looks {
		t.Errorf("machines at home must still be checked: %d looks, %d good", it.Looks, it.Good)
	}
}

func TestNoInternetIsNoFaultOfTheSites(t *testing.T) {
	c := &Config{Anchors: []string{closedPort(t)}, Names: []string{"example.com"}, Checks: []Check{
		{Name: "far away", TCP: "192.0.2.1:9", Every: 1},
		{Name: "at home", TCP: openPort(t), Every: 1},
		{Name: "broken at home", TCP: closedPort(t), Every: 1},
	}}
	w, told := run(t, c, 12*time.Second)
	if w.offlineFor() == 0 {
		t.Error("a refusing anchor must not count as internet")
	}
	if len(told) != 1 || told[0] != "broken at home: refuses the connection" {
		t.Errorf("got %v", told)
	}
}

func TestAWebsiteCannotReachIntoTheHome(t *testing.T) {
	var hits atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1); fmt.Fprint(w, "ok") }))
	defer s.Close()
	ctx := context.WithValue(context.Background(), visitKey{}, &visit{home: false})
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, s.URL+"/admin/reboot?now=1", nil)
	if _, err := client.Do(req); err == nil || hits.Load() != 0 || explain(err) != "leads to an address inside the home" {
		t.Errorf("%d hits, %v", hits.Load(), err)
	}
	for a, want := range map[string]bool{"1.1.1.1:443": true, "192.168.1.1:80": false, "10.1.2.3:80": false, "127.0.0.1:80": false,
		"169.254.1.1:80": false, "100.64.0.1:80": false, "[::1]:80": false, "[fe80::1%en0]:80": false, "[fd00::1]:80": false,
		"[::ffff:192.168.1.1]:80": false, "0.0.0.0:80": false, "[2606:4700::1111]:443": true} {
		if public(a) != want {
			t.Errorf("public(%s) = %v", a, !want)
		}
	}
	for u, want := range map[string]bool{"https://example.com/": false, "http://192.168.1.5:8080/x": true, "http://nas.local/": true,
		"http://nas/": true, "https://8.8.8.8/": false} {
		if c := (&Check{URL: u}); c.atHome() != want {
			t.Errorf("atHome(%s) = %v", u, !want)
		}
	}
}

func TestStrangersGetNoAnswer(t *testing.T) {
	for h, want := range map[string]bool{"192.168.1.9": true, "192.168.1.9:80": true, "[fe80::1]:80": true, "second-shift": true,
		"second-shift.local": true, "evil.example": false, "192.168.1.9.evil.example": false, "evil.example:80": false} {
		if ownName(h) != want {
			t.Errorf("ownName(%s) = %v", h, !want)
		}
	}
}

func TestManyConnectionsAtOnce(t *testing.T) {
	inner, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l := &fewAtOnce{inner, make(chan struct{}, 3)}
	defer l.Close()
	got := make(chan net.Conn, 10)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			got <- c
		}
	}()
	for range 6 {
		c, err := net.Dial("tcp", inner.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
	}
	time.Sleep(200 * time.Millisecond)
	if len(got) != 3 {
		t.Fatalf("%d at once", len(got))
	}
	c := <-got
	c.Close()
	c.Close() // twice must not free two places
	time.Sleep(200 * time.Millisecond)
	if len(got) != 3 {
		t.Fatalf("%d waiting after one left", len(got))
	}
}

func TestMessagesThatDoNotArrive(t *testing.T) {
	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)
	var got []string
	broken := true
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if broken {
			w.WriteHeader(404)
			return
		}
		body, _ := io.ReadAll(r.Body)
		got = append(got, string(body))
	}))
	defer s.Close()
	old := client
	client = s.Client()
	defer func() { client = old }()
	file := filepath.Join(t.TempDir(), "address")
	os.WriteFile(file, []byte(s.URL+"/topic\n"), 0o600)
	tl := newTeller(file, "test")
	now := time.Now()
	sends := 0
	for i := range 300 {
		tl.add(Event{At: now, Bad: true, Text: fmt.Sprint("event ", i)})
		before := tl.next
		tl.round(context.Background(), now)
		if tl.next != before {
			sends++
		}
		now = now.Add(gather)
	}
	if tl.trouble() == "" || sends > 12 {
		t.Errorf("trouble %q, %d tries in 100 minutes", tl.trouble(), sends)
	}
	broken = false
	tl.round(context.Background(), now.Add(time.Hour))
	if tl.trouble() != "" || len(got) != 1 || !strings.Contains(got[0], "event 200") || strings.Contains(got[0], "event 199\n") {
		t.Errorf("trouble %q, got %q", tl.trouble(), got)
	}
	os.WriteFile(file, []byte("http://example.com/not-safe"), 0o600)
	tl.add(Event{At: now, Text: "x"})
	tl.next = time.Time{}
	tl.round(context.Background(), now.Add(2*time.Hour))
	if tl.trouble() == "" {
		t.Error("an address without https counts as sent")
	}
}

func timeServer(t *testing.T, at time.Time) string {
	c, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	go func() {
		for {
			var q, a [48]byte
			_, from, err := c.ReadFrom(q[:])
			if err != nil {
				return
			}
			a[0], a[1] = 4<<3|4, 1
			copy(a[24:32], q[40:48])
			binary.BigEndian.PutUint32(a[40:], uint32(at.Unix()+ntpEpoch))
			c.WriteTo(a[:], from)
		}
	}()
	return c.LocalAddr().String()
}

func TestImpossibleTimes(t *testing.T) {
	ok := notBefore.Add(400 * 24 * time.Hour)
	wrong := []string{timeServer(t, notAfter.Add(time.Hour)), timeServer(t, notAfter.Add(time.Hour)), timeServer(t, notBefore.Add(-time.Hour))}
	if d, err := clockError(context.Background(), wrong); err == nil {
		t.Errorf("believed %v", d)
	}
	d, err := clockError(context.Background(), []string{wrong[0], timeServer(t, ok), timeServer(t, ok)})
	if err != nil || time.Now().Add(d).Sub(ok).Abs() > 3*time.Second {
		t.Errorf("%v, %v", d, err)
	}
}

func TestSettingTheClockChangesNoDuration(t *testing.T) {
	b := newBoard("test", []Check{{Name: "site", Every: 60}}, nil, time.Now)
	b.setOnline(false)
	jump := 56 * 365 * 24 * time.Hour
	b.now = func() time.Time { return time.Now().Round(0).Add(jump) }
	b.clockMoved(jump)
	if v := b.view(); v.Up != "0 seconds" {
		t.Errorf("up for %s", v.Up)
	}
	if d := b.offlineFor(); d > time.Second {
		t.Errorf("offline for %v", d)
	}
}
