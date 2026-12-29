// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"unicode"
)

// Health is what the small program in ../health says about its server.
type Health struct {
	Name   string `json:"name"`
	System string `json:"system,omitempty"`
	Up     int64  `json:"up,omitempty"`  // seconds
	Busy   int    `json:"busy"`          // per cent
	Mem    int64  `json:"mem,omitempty"` // MB
	MemAll int64  `json:"mem_all,omitempty"`
	Heat   int    `json:"heat,omitempty"`
	Array  string `json:"array,omitempty"`
	Doing  string `json:"doing,omitempty"`
	Done   int    `json:"done,omitempty"`
	Disks  []Disk `json:"disks,omitempty"`
}

type Disk struct {
	Name   string `json:"name"`
	State  string `json:"state"`          // ok, bad, care, closed
	Size   int64  `json:"size,omitempty"` // MB
	Free   int64  `json:"free,omitempty"`
	Heat   int    `json:"heat,omitempty"`
	Errors int64  `json:"errors,omitempty"`
	Asleep bool   `json:"asleep,omitempty"`
	Flash  bool   `json:"flash,omitempty"`
	Mark   string `json:"mark,omitempty"` // what judge has to say about it: heat, space, errors
}

const (
	mostDisks   = 64
	hotDisk     = 50 // °C. A disk that turns lives shorter above that
	hotFlash    = 70
	hotServer   = 90
	cooler      = 3        // so much below the limit it is not hot any more
	littleSpace = 25 << 10 // MB, on a disk that is nearly full
	smallDisk   = 50 << 10 // there it is one part in twenty
	tinyDisk    = 1 << 10  // some of those are always full
)

// straight goes nowhere else: a server that sends us away is not the one we know
var straight = &http.Client{Timeout: client.Timeout, Transport: client.Transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func lookServer(ctx context.Context, c *Check) Result {
	ctx, stop := context.WithTimeout(context.WithValue(ctx, visitKey{}, &visit{home: true}), hostTimeout)
	defer stop()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+c.Server+"/health.json", nil)
	if err != nil {
		return Result{Problem: "the address is not valid"}
	}
	resp, err := straight.Do(req)
	if err != nil {
		return failure(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusServiceUnavailable { // it is there, and says why
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		return Result{Problem: "cannot say how it is: " + short(string(b))}
	}
	if resp.StatusCode != http.StatusOK {
		return Result{Problem: fmt.Sprintf("answers with error %d", resp.StatusCode)}
	}
	h := &Health{}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(h); err != nil {
		h.Name = ""
	}
	if h.tidy(); h.Name == "" { // anything can answer there
		return Result{Problem: "says something that I do not understand"}
	}
	return Result{Health: h}
}

// tidy keeps nonsense from a server off the screen
func (h *Health) tidy() {
	for _, s := range []*string{&h.Name, &h.System, &h.Array, &h.Doing} {
		*s = short(*s)
	}
	part := func(n *int) { *n = min(max(*n, 0), 100) }
	part(&h.Busy)
	part(&h.Done)
	h.Heat = min(max(h.Heat, 0), 200)
	h.Up, h.MemAll = max(h.Up, 0), max(h.MemAll, 0)
	h.Mem = min(max(h.Mem, 0), h.MemAll)
	for i := range h.Disks {
		d := &h.Disks[i]
		d.Name, d.Heat, d.Mark = short(d.Name), min(max(d.Heat, 0), 200), ""
		d.Size, d.Errors = max(d.Size, 0), max(d.Errors, 0)
		d.Free = min(max(d.Free, 0), d.Size)
		if d.State != "bad" && d.State != "care" && d.State != "closed" {
			d.State = "ok"
		}
	}
}

func short(s string) string {
	r := []rune(strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, s))
	return string(r[:min(len(r), 40)])
}

// size counts as people who sell disks do
func size(mb int64) string {
	gb := float64(mb) * (1 << 20) / 1e9
	switch {
	case gb >= 99950:
		return fmt.Sprintf("%.0f TB", gb/1000)
	case gb >= 999.5:
		return fmt.Sprintf("%.1f TB", gb/1000)
	case gb >= 1:
		return fmt.Sprintf("%.0f GB", gb)
	}
	return fmt.Sprintf("%.0f MB", gb*1000)
}

// hot and full go on for a little longer than they begin, so that nothing at its limit comes
// and goes all the time
func (d *Disk) hot(already bool) bool {
	most := hotDisk
	if d.Flash {
		most = hotFlash
	}
	if already {
		most -= cooler
	}
	return d.Heat >= most
}

func (d *Disk) full(already bool) bool {
	free := d.Free
	if already {
		free = free * 5 / 6
	}
	if d.Size <= smallDisk {
		return d.Size >= tinyDisk && free*20 < d.Size
	}
	return free < littleSpace && free*10 < d.Size
}

func (h *Health) has(disk string) bool {
	return disk == "" || slices.ContainsFunc(h.Disks, func(d Disk) bool { return d.Name == disk })
}

// judge says what has to be looked at now, and what soon. open knows what was so already.
func (h *Health) judge(open func(key string) bool) (all []Finding) {
	if h.Array != "" && h.Array != "started" {
		all = append(all, Finding{Key: "array", Text: "its array is not running (" + h.Array + ")", Fine: "its array runs again", Bad: true})
	}
	for i := range h.Disks {
		d := &h.Disks[i]
		add := func(rank int, bad, often bool, what, text, fine string) {
			all = append(all, Finding{Key: d.Name + ":" + what, Of: d.Name, About: what, Rank: rank, Bad: bad, Often: often, Text: d.Name + " " + text, Fine: d.Name + " " + fine})
		}
		mark := func(what string) string { // of two only the worse one has a colour
			if d.Mark == "" {
				d.Mark = what
			}
			return what
		}
		switch parity := strings.HasPrefix(strings.ToLower(d.Name), "parity"); {
		case d.State == "bad":
			add(1, true, false, "works", "does not work any more", "works again")
		case d.State == "closed":
			add(2, true, false, "opens", "cannot be opened: there is no file system on it that the server knows", "can be opened again")
		case d.State == "care" && h.Array != "" && parity:
			add(3, false, false, "safe", "is not valid, so the disks are not protected as they should be", "is valid again")
		case d.State == "care" && h.Array != "":
			add(3, false, false, "safe", "is not protected now: when it breaks, what is on it is gone", "is protected again")
		case d.State == "care":
			add(3, false, false, "safe", "can only be read", "can be written again")
		}
		if d.Errors > 0 && d.State != "bad" {
			add(4, false, false, mark("errors"), "had "+count(int(min(d.Errors, 1e9)), "error"), "counts no errors any more")
		}
		if d.hot(open(d.Name + ":heat")) {
			add(5, false, true, mark("heat"), fmt.Sprintf("is hot, %d °C", d.Heat), "is not hot any more")
		}
		if d.full(open(d.Name + ":space")) {
			add(7, false, true, mark("space"), "is nearly full, "+size(d.Free)+" free", "has room again")
		}
	}
	if h.Heat >= hotServer || h.Heat >= hotServer-cooler && open("heat") {
		all = append(all, Finding{Key: "heat", Rank: 6, Often: true, Text: fmt.Sprintf("its processor is hot, %d °C", h.Heat), Fine: "its processor is not hot any more"})
	}
	return all
}
