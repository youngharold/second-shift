// SPDX-License-Identifier: GPL-2.0-only

// health answers one question about a server: how is it? It says how busy and how warm
// the server is, how full its disks are, and how the array of an Unraid server is.
//
// It only reads what the system already keeps in its memory, so it wakes no disk. It
// takes no orders, needs no rights, and answers machines at home only.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Health is the whole answer. What the server does not know is left out.
type Health struct {
	Name   string `json:"name"`
	System string `json:"system,omitempty"`
	Up     int64  `json:"up,omitempty"`  // seconds
	Busy   int    `json:"busy"`          // of its processors, per cent
	Mem    int64  `json:"mem,omitempty"` // MB in use
	MemAll int64  `json:"mem_all,omitempty"`
	Heat   int    `json:"heat,omitempty"`  // of the processor, °C
	Array  string `json:"array,omitempty"` // of Unraid: started, stopped, ...
	Doing  string `json:"doing,omitempty"` // what the array is busy with
	Done   int    `json:"done,omitempty"`  // how far it is with that, per cent
	Disks  []Disk `json:"disks,omitempty"`
}

type Disk struct {
	Name   string `json:"name"`
	State  string `json:"state"`          // ok, bad: it is out of the array, care: its content is not safe, closed: no file system
	Size   int64  `json:"size,omitempty"` // MB. None for a disk without files, such as one with parity
	Free   int64  `json:"free,omitempty"`
	Heat   int    `json:"heat,omitempty"`
	Errors int64  `json:"errors,omitempty"`
	Asleep bool   `json:"asleep,omitempty"`
	Flash  bool   `json:"flash,omitempty"` // no moving parts, so it may get warmer
}

const (
	fresh   = 5 * time.Second // whoever asks more often gets the same answer again
	patient = 3 * time.Second // a broken disk can keep a question for ever
)

type source struct {
	name string
	dir  string // of Unraid, "" on any other server
	sys  system

	mu   sync.Mutex
	at   time.Time
	last []byte
	err  error
	busy chan struct{} // closed when the look that runs now is over
}

// answer waits for one look at a time. When a look hangs, the next ones wait for the same one.
func (s *source) answer() ([]byte, error) {
	s.mu.Lock()
	if s.busy == nil && (s.at.IsZero() || time.Since(s.at) >= fresh) {
		s.busy = make(chan struct{})
		go s.look(s.busy)
	}
	busy := s.busy
	s.mu.Unlock()
	if busy != nil {
		select {
		case <-busy:
		case <-time.After(patient):
			return nil, errors.New("one of its disks does not answer")
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.last, s.err
}

func (s *source) look(done chan struct{}) {
	h := Health{Name: s.name}
	dir := s.dir
	if _, err := os.Stat(filepath.Join(unraidDir, "var.ini")); dir == "" && err == nil { // it can come later than we do
		dir = unraidDir
	}
	s.sys.read(&h)
	var err error
	if dir == "" {
		h.Disks = s.sys.disks()
	} else {
		err = unraid(dir, &h)
	}
	var b []byte
	if err == nil {
		b, err = json.Marshal(h)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.last, s.err, s.at, s.busy = append(b, '\n'), err, time.Now(), nil
	close(done)
}

// asked says whether somebody at home asks, and for this server itself: a web page could
// point its own name at it and let a browser at home read the answer.
func asked(from, host string, only []netip.Addr) bool {
	p, err := netip.ParseAddrPort(from)
	if err != nil {
		return false
	}
	a := p.Addr().Unmap().WithZone("")
	if len(only) > 0 && !slices.Contains(only, a) && !a.IsLoopback() {
		return false
	}
	if !a.IsPrivate() && !a.IsLoopback() && !a.IsLinkLocalUnicast() {
		return false
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(strings.Trim(host, "[]"))
	if _, err := netip.ParseAddr(host); err == nil {
		return true
	}
	return !strings.Contains(host, ".") || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".lan") || strings.HasSuffix(host, ".home.arpa")
}

func (s *source) handler(only []netip.Addr) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health.json", func(w http.ResponseWriter, r *http.Request) {
		b, err := s.answer()
		if err != nil {
			log.Print(err)
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Write(b)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !asked(r.RemoteAddr, r.Host, only) {
			http.Error(w, "home network only", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func main() {
	log.SetFlags(0)
	host, _ := os.Hostname()
	listen := flag.String("listen", ":4246", "where it answers")
	name := flag.String("name", "", "what this server is called")
	dir := flag.String("unraid", "", "the folder in which Unraid keeps its state, /var/local/emhttp when it is there")
	whom := flag.String("for", "", "answer only these addresses, with commas between them")
	once := flag.Bool("once", false, "print the answer and end")
	flag.Parse()
	s := &source{name: *name, dir: *dir}
	if s.name == "" {
		s.name, _, _ = strings.Cut(host, ".")
	}
	var only []netip.Addr
	for a := range strings.SplitSeq(*whom, ",") {
		if a = strings.TrimSpace(a); a == "" {
			continue
		}
		ip, err := netip.ParseAddr(a)
		if err != nil {
			log.Fatal(err)
		}
		only = append(only, ip.Unmap())
	}
	if *once {
		s.sys.read(&Health{}) // how busy it is shows only between two looks
		time.Sleep(time.Second)
		b, err := s.answer()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(string(b))
		return
	}
	h := &http.Server{Addr: *listen, Handler: s.handler(only), ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second,
		IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8 << 10}
	log.Fatal(h.ListenAndServe())
}
