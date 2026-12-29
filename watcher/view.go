// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

//go:embed page.html
var files embed.FS

var page = template.Must(template.ParseFS(files, "page.html"))

// Row and View are what people get to see. They hold no addresses.
type Row struct {
	Name  string  `json:"name"`
	State string  `json:"state"` // ok, slow, down, cert, new
	Text  string  `json:"text"`
	MS    int64   `json:"ms"`
	Since string  `json:"since"`
	Good  float64 `json:"good"` // share of good looks, 0 to 100

	Health *Health `json:"health,omitempty"` // of a server that tells
	Age    int64   `json:"age,omitempty"`    // of that, in seconds
	Old    bool    `json:"old,omitempty"`    // it should have come again by now
}

type Group struct {
	Name string `json:"name"`
	Rows []Row  `json:"rows"`
}

type View struct {
	Title   string    `json:"title"`
	State   string    `json:"state"`
	Summary string    `json:"summary"`
	At      time.Time `json:"at"`
	Up      string    `json:"up"`
	Notice  string    `json:"notice"`
	Groups  []Group   `json:"groups"`
	Events  []Event   `json:"events"`
	Device  []Fact    `json:"device"`
}

func (b *Board) view() View {
	device, notice := b.facts(), b.notice() // before the lock, they may take a moment
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	v := View{Title: b.title, At: now, Up: span(now.Sub(b.started)), State: "ok", Events: []Event{}, Device: device, Notice: notice}
	down, slow, fresh := 0, 0, 0
	at := map[string]int{}
	for _, it := range b.items {
		r := Row{Name: it.Name, State: "ok", Text: "works", MS: it.Took.Milliseconds(), Since: span(now.Sub(it.Since))}
		if it.Looks > 0 {
			r.Good = 100 * float64(it.Good) / float64(it.Looks)
		}
		if it.Health != nil {
			age := now.Sub(it.told)
			r.Health, r.Age, r.Old = it.Health, int64(age.Seconds()), age > time.Duration(2*it.Every)*time.Second+time.Minute
		}
		found, all := it.worst()
		switch {
		case !it.Seen:
			r.State, r.Text = "new", "not looked at yet"
			fresh++
		case it.forgotten():
			r.State, r.Text = "down", "I have stopped looking at this"
			down++
		case it.Down:
			r.State, r.Text = "down", it.Problem
			down++
		case found != nil && found.Bad:
			r.State, r.Text, r.Since = "down", found.say(all), span(now.Sub(found.Since))
			down++
		case it.fails > 0:
			r.State, r.Text, r.Since = "slow", "looking again: "+it.Problem, span(now.Sub(it.firstFail))
			slow++
		case found != nil:
			r.State, r.Text, r.Since = "slow", found.say(all), span(now.Sub(found.Since))
			slow++
		case it.Slow:
			r.State, r.Text = "slow", "works, but slowly"
			slow++
		case it.CertSoon:
			r.State, r.Text = "cert", "certificate ends "+it.CertEnd.Format("Jan 2, 2006")
			slow++
		}
		i, ok := at[it.Group]
		if !ok {
			i = len(v.Groups)
			at[it.Group] = i
			v.Groups = append(v.Groups, Group{Name: it.Group})
		}
		v.Groups[i].Rows = append(v.Groups[i].Rows, r)
	}
	switch {
	case b.stage != "":
		v.State, v.Summary = "new", b.stage
	case !b.offline.IsZero():
		v.State, v.Summary = "down", "No internet since "+b.offline.Format("3:04 PM")
	case !b.noNames.IsZero():
		v.State, v.Summary = "down", "No name server since "+b.noNames.Format("3:04 PM")
	case down == 1:
		v.State, v.Summary = "down", "1 of "+fmt.Sprint(len(b.items))+" has a problem"
	case down > 1:
		v.State, v.Summary = "down", fmt.Sprintf("%d of %d have a problem", down, len(b.items))
	case slow > 0:
		v.State, v.Summary = "slow", fmt.Sprintf("Everything answers, %d to keep an eye on", slow)
	case fresh > 0:
		v.State, v.Summary = "new", fmt.Sprintf("Starting, %d still to look at", fresh)
	default:
		v.Summary = fmt.Sprintf("All %d work", len(b.items))
	}
	for i := len(b.events) - 1; i >= 0 && len(v.Events) < 20; i-- {
		v.Events = append(v.Events, b.events[i])
	}
	return v
}

func (b *Board) serve(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		if err := page.Execute(&buf, b.view()); err != nil {
			http.Error(w, "page", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(buf.Bytes())
	})
	mux.HandleFunc("GET /status.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(b.view())
	})
	// What the computer says that this phone has started, see initramfs/plug
	mux.HandleFunc("GET /computer.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		http.ServeFile(w, r, "/tmp/computer.json")
	})
	s := &http.Server{
		Addr:              addr,
		ReadTimeout:       5 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    8 << 10,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !private(r.RemoteAddr) {
				http.Error(w, "home network only", http.StatusForbidden)
				return
			}
			// A web page elsewhere could point its own name at this phone and
			// let a browser at home read the answer
			if !ownName(r.Host) {
				http.Error(w, "ask for me by my address", http.StatusForbidden)
				return
			}
			h := w.Header()
			h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("Cache-Control", "no-store")
			mux.ServeHTTP(w, r)
		}),
	}
	// Only the old kind of address: the new kind exists on the cable alone, and
	// the computer there is a stranger. See initramfs/plug
	l, err := net.Listen("tcp4", addr)
	if err != nil {
		return err
	}
	return s.Serve(&fewAtOnce{l, make(chan struct{}, 32)})
}

func ownName(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(strings.Trim(host, "[]"))
	return net.ParseIP(host) != nil || !strings.Contains(host, ".") ||
		strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".lan") || strings.HasSuffix(host, ".home.arpa")
}

// fewAtOnce keeps somebody at home from using up all connections, which the
// watching needs too.
type fewAtOnce struct {
	net.Listener
	slots chan struct{}
}

type slotConn struct {
	net.Conn
	free func()
}

func (l *fewAtOnce) Accept() (net.Conn, error) {
	l.slots <- struct{}{}
	c, err := l.Listener.Accept()
	if err != nil {
		<-l.slots
		return nil, err
	}
	return &slotConn{c, sync.OnceFunc(func() { <-l.slots })}, nil
}

func (c *slotConn) Close() error {
	c.free()
	return c.Conn.Close()
}

/* ---------- the phone's own screen ---------- */

var colour = map[string]string{"ok": "\x1b[32m", "slow": "\x1b[33m", "cert": "\x1b[33m", "down": "\x1b[1;31m", "new": "\x1b[90m"}

// fit cuts or fills a text to exactly n places.
func fit(s string, n int) string {
	if c := utf8.RuneCountInString(s); c <= n {
		return s + strings.Repeat(" ", n-c)
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}

// drawText makes the board for a text screen. The top line moves down a little
// every minute, so that nothing burns in.
func drawText(v View, cols, rows int) string {
	var l []string
	add := func(s string) { l = append(l, "  "+s+"\x1b[0m") }
	w := cols - 4
	add("\x1b[1m" + fit(v.Title, w-20) + fit(v.At.Format("Mon Jan 2  3:04 PM"), 20))
	add(colour[v.State] + fit(v.Summary, w))
	for _, g := range v.Groups {
		add("")
		add("\x1b[1m" + g.Name)
		for _, r := range g.Rows {
			t := r.Text
			if r.State == "ok" {
				t = fmt.Sprintf("%d ms", r.MS)
			}
			mark := map[string]string{"ok": "+", "down": "X", "new": "."}[r.State]
			if mark == "" {
				mark = "!"
			}
			add(colour[r.State] + mark + " \x1b[0m" + fit(r.Name, 30) + " " + colour[r.State] + fit(t, w-33))
		}
	}
	if len(v.Events) > 0 {
		add("")
		add("\x1b[1mLast changes")
		for i, e := range v.Events {
			if i == 6 {
				break
			}
			add("\x1b[90m" + e.At.Format("Jan 2 3:04 PM") + "  \x1b[0m" + fit(e.Text, w-18))
		}
	}
	add("")
	for _, f := range v.Device {
		add("\x1b[90m" + fit(f.Name, 14) + f.Value)
	}
	if room := rows - 1; len(l) > room {
		l = l[:room]
	}
	shift := 0
	if free := rows - 1 - len(l); free > 0 {
		shift = v.At.Minute() % min(free, 8)
	}
	return "\x1b[2J\x1b[H\x1b[?25l" + strings.Repeat("\n", shift) + strings.Join(l, "\r\n")
}

// showOn keeps the board on the phone's own screen: as a picture when the
// screen is the one it was made for, as text otherwise. The picture is drawn
// again every minute, and at once when something changes.
func (b *Board) showOn(dev string) {
	var p *panel
	last := ""
	for ; ; time.Sleep(5 * time.Second) {
		v := b.view()
		if p == nil {
			p, _ = openPanel("/dev/fb0", dev)
		}
		if p != nil {
			now := v.At.Format("15:04") + v.State + v.Summary + v.Notice
			if now == last {
				continue
			}
			if err := p.show(v); err != nil {
				log.Print("screen: ", err)
				p.close()
				p, last = nil, ""
				continue
			}
			last = now
			continue
		}
		f, err := os.OpenFile(dev, os.O_WRONLY, 0)
		if err != nil {
			continue
		}
		cols, rows := screenSize(f)
		f.WriteString(drawText(v, cols, rows))
		f.Close()
	}
}
