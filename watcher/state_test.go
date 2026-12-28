// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func setup(c Check) (*Board, *Item, *time.Time, *[]string) {
	t := time.Date(2026, 12, 28, 1, 0, 0, 0, time.UTC)
	var told []string
	b := newBoard("test", []Check{c}, func(e Event) { told = append(told, e.Text) }, func() time.Time { return t })
	return b, b.items[0], &t, &told
}

func TestOneOrTwoFailuresAreNotNews(t *testing.T) {
	b, it, _, told := setup(Check{Name: "site", Every: 300})
	bad, good := Result{Problem: "does not answer"}, Result{OK: true}
	if d := b.note(it, bad); d != 20*time.Second {
		t.Fatalf("next look after a failure in %v", d)
	}
	b.note(it, bad)
	b.note(it, good)
	b.note(it, bad)
	b.note(it, bad)
	if it.Down || len(*told) != 0 {
		t.Fatalf("believed too early: %v", *told)
	}
}

func TestDownOnceAndBackOnce(t *testing.T) {
	b, it, now, told := setup(Check{Name: "site", Every: 300})
	for i := 0; i < 20; i++ {
		b.note(it, Result{Problem: "answers with error 522"})
		*now = now.Add(time.Minute)
	}
	if !it.Down || len(*told) != 1 || (*told)[0] != "site: answers with error 522" {
		t.Fatalf("want one message, got %v", *told)
	}
	b.note(it, Result{OK: true})
	if !it.Down {
		t.Fatal("one good look must not be enough")
	}
	b.note(it, Result{OK: true})
	if it.Down || len(*told) != 2 || (*told)[1] != "site works again after 20 minutes" {
		t.Fatalf("got %v", *told)
	}
}

func TestSlow(t *testing.T) {
	b, it, _, told := setup(Check{Name: "site", Every: 300, SlowMS: 1000})
	for _, ms := range []int{200, 5000, 200, 200, 200, 300} { // one hiccup
		b.note(it, Result{OK: true, Took: time.Duration(ms) * time.Millisecond})
	}
	if it.Slow {
		t.Fatal("one slow answer is not a slow site")
	}
	for i := 0; i < 6; i++ {
		b.note(it, Result{OK: true, Took: 2 * time.Second})
	}
	for i := 0; i < 6; i++ {
		b.note(it, Result{OK: true, Took: 100 * time.Millisecond})
	}
	if it.Slow || len(*told) != 2 {
		t.Fatalf("got %v", *told)
	}
}

func TestCertificateToldOnce(t *testing.T) {
	b, it, now, told := setup(Check{Name: "site", Every: 300, CertDays: 10})
	for i := 0; i < 5; i++ {
		b.note(it, Result{OK: true, CertEnd: now.Add(5 * 24 * time.Hour)})
	}
	if len(*told) != 1 || !strings.Contains((*told)[0], "January 2, 2027") && !strings.Contains((*told)[0], "Jan 2, 2027") {
		t.Fatalf("got %v", *told)
	}
}

func TestOwnConnection(t *testing.T) {
	b, _, now, told := setup(Check{Name: "site"})
	b.setOnline(true)
	b.setOnline(false)
	b.setOnline(false)
	*now = now.Add(5 * time.Minute)
	if b.offlineFor() == 0 {
		t.Fatal("should be offline")
	}
	b.setOnline(true)
	if len(*told) != 1 || !strings.Contains((*told)[0], "gone for 5 minutes") {
		t.Fatalf("got %v", *told)
	}
}

func TestLookPage(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			fmt.Fprint(w, "<html>hello</html>")
		case "/empty":
		case "/cut":
			w.Header().Set("Content-Length", "100")
			fmt.Fprint(w, "short")
		case "/away":
			http.Redirect(w, r, "/ok", http.StatusFound)
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		default:
			w.WriteHeader(503)
		}
	}))
	defer s.Close()
	for path, want := range map[string]string{
		"/ok": "", "/empty": "sends an empty page", "/cut": "stops in the middle of the page",
		"/loop": "breaks off the connection", "/other": "answers with error 503",
	} {
		if r := look(context.Background(), &Check{URL: s.URL + path}); r.Problem != want {
			t.Errorf("%s: %q, want %q", path, r.Problem, want)
		}
	}
	if r := look(context.Background(), &Check{URL: s.URL + "/away", LandsOn: "127.0.0.1"}); !r.OK {
		t.Error(r.Problem)
	}
	if r := look(context.Background(), &Check{URL: s.URL + "/away", LandsOn: "example.com"}); r.Problem != "forwards to the wrong place" {
		t.Errorf("got %q", r.Problem)
	}
	if r := look(context.Background(), &Check{URL: s.URL + "/ok", Contains: "bye"}); r.OK {
		t.Error("wrong page was accepted")
	}
}

func TestLookPort(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	if r := look(context.Background(), &Check{TCP: addr}); !r.OK {
		t.Error(r.Problem)
	}
	l.Close()
	if r := look(context.Background(), &Check{TCP: addr}); r.Problem != "refuses the connection" {
		t.Errorf("got %q", r.Problem)
	}
	if r := look(context.Background(), &Check{Host: addr}); !r.OK {
		t.Errorf("a refusal means the machine is alive, got %q", r.Problem)
	}
}

func TestTimeFromServers(t *testing.T) {
	base := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	at := func(s ...float64) (r []time.Duration) {
		for _, v := range s {
			r = append(r, time.Duration(v*float64(time.Second)))
		}
		return
	}
	if _, ok := agree(at(10)); ok {
		t.Error("one server is not enough")
	}
	if _, ok := agree(at(10, 500)); ok {
		t.Error("two that disagree are not enough")
	}
	if d, ok := agree(at(10, 10.4, 9000)); !ok || d.Seconds() > 11 {
		t.Errorf("two that agree should win: %v %v", d, ok)
	}
	_ = base
}
