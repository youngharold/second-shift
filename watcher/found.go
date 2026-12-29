// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Finding is one thing that somebody should know about a server which answers. There can be
// many at a time, and an old one must not hide a new one: a disk can stay full for months.
type Finding struct {
	Key   string `json:"key"`   // which disk, and what about it. The text can change meanwhile
	Of    string `json:"of"`    // the disk
	Text  string `json:"text"`  // "disk1 is hot, 52 °C"
	Fine  string `json:"fine"`  // and when that is over
	Rank  int    `json:"rank"`  // the smallest is the worst
	Bad   bool   `json:"bad"`   // it is broken, and not only in danger
	Often bool   `json:"often"` // it comes and goes by itself, like heat: once a day is enough
	About string `json:"about"` // what of the disk it is: works, opens, safe, errors, heat, space, here
}

// found is a finding over time. There are two things to know about it: how it is, and what
// somebody has last heard of it. A message is only the way from the one to the other, so none
// can get lost: what may not be said now is said later, when it is still so.
type found struct {
	Finding
	Open   bool      `json:"open"`             // it is so
	Said   bool      `json:"said"`             // the last word about it was that it is so
	Hushed bool      `json:"hushed,omitempty"` // or that it comes and goes, and that I stay quiet
	Since  time.Time `json:"since"`
	Told   time.Time `json:"told"` // the last time that somebody heard that it is so

	hidden bool // nobody can see just now how it is
	looks  int  // in a row that say something else than Open
	quiet  flaps
}

// seen is a disk that the server has told about
type seen struct {
	Name  string    `json:"name"`
	Last  time.Time `json:"last"`
	Looks int       `json:"looks"` // one that was there only for a moment is not missed
}

const (
	mostFound = 300
	oneByOne  = 3  // more news than that at a time become one message
	mostNews  = 12 // messages about the findings of one server in an hour. A strange one must not hide all others
	daily     = 24 * time.Hour
)

// hides says that what is known about this cannot be seen just now. That it is not there is no
// good news then: a broken disk counts no errors, and a closed one has no room.
func (h *Health) hides(k *found) bool {
	if k.Of == "" || k.About == "here" {
		return false
	}
	i := slices.IndexFunc(h.Disks, func(d Disk) bool { return d.Name == k.Of })
	if i < 0 {
		return true
	}
	if h.Array != "" && h.Array != "started" && k.About != "heat" && k.About != "errors" {
		return true
	}
	d := h.Disks[i]
	return k.About != "works" && (d.State == "bad" || d.State == "closed") || k.About == "space" && d.Size == 0
}

// missing are the disks that were there within the last day. Whoever has taken one out on
// purpose hears of it once, and then it is forgotten.
func (it *Item) missing(h *Health, now time.Time) (all []Finding) {
	for _, d := range h.Disks {
		i := slices.IndexFunc(it.disks, func(s seen) bool { return s.Name == d.Name })
		if i < 0 {
			if len(it.disks) >= mostFound {
				continue
			}
			i = len(it.disks)
			it.disks = append(it.disks, seen{Name: d.Name})
		}
		it.disks[i].Last, it.disks[i].Looks = now, min(it.disks[i].Looks+1, failsToBelieve)
	}
	it.disks = slices.DeleteFunc(it.disks, func(s seen) bool {
		return !h.has(s.Name) && (s.Looks < failsToBelieve || now.Sub(s.Last) >= daily)
	})
	for _, s := range it.disks {
		if !h.has(s.Name) {
			all = append(all, Finding{Key: s.Name + ":here", Of: s.Name, About: "here", Rank: 2, Text: s.Name + " is not in its list any more", Fine: s.Name + " is in its list again"})
		}
	}
	return all
}

// gone says that nobody waits for this disk any more
func (it *Item) gone(h *Health, disk string) bool {
	return disk != "" && !h.has(disk) && !slices.ContainsFunc(it.disks, func(s seen) bool { return s.Name == disk })
}

// due says whether there may be a message about it again
func (k *found) due(now time.Time) bool {
	return !k.Often || k.Told.IsZero() || now.Sub(k.Told) >= daily
}

func (it *Item) isOpen(key string) bool {
	return slices.ContainsFunc(it.found, func(k *found) bool { return k.Key == key && k.Open })
}

// worst is what the board says about a server, and how many things there are in all
func (it *Item) worst() (w *found, all int) {
	for _, k := range it.found {
		if !k.Open || k.hidden {
			continue
		}
		if all++; w == nil || k.Rank < w.Rank {
			w = k
		}
	}
	return w, all
}

func (k *found) say(all int) string {
	if all > 1 {
		return fmt.Sprintf("%s, and %d more", k.Text, all-1)
	}
	return k.Text
}

// find compares what a server has said now with what is known. A thing counts when three looks
// in a row say so, and it is over after three without it. What cannot be seen stays as it was.
// soon is true while something bad is new and has to be looked at again.
func (b *Board) find(it *Item, h *Health) (soon bool) {
	now, passed := b.now(), time.Duration(0)
	if !it.told.IsZero() {
		passed = max(0, now.Sub(it.told))
	}
	silent := passed > time.Duration(2*it.Every)*time.Second+time.Minute // nobody has seen how it was meanwhile
	if silent {
		for i := range it.disks {
			it.disks[i].Last = it.disks[i].Last.Add(passed)
		}
	}
	all := append(h.judge(it.isOpen), it.missing(h, now)...)
	it.found = slices.DeleteFunc(it.found, func(k *found) bool { return it.gone(h, k.Of) })
	for _, f := range all {
		if i := slices.IndexFunc(it.found, func(k *found) bool { return k.Key == f.Key }); i >= 0 {
			it.found[i].Finding = f
		} else if len(it.found) < mostFound {
			it.found = append(it.found, &found{Finding: f})
		}
	}
	slices.SortStableFunc(it.found, func(a, b *found) int { return a.Rank - b.Rank }) // the worst first
	var tell []*found
	for _, k := range it.found {
		there := slices.ContainsFunc(all, func(f Finding) bool { return f.Key == k.Key })
		k.hidden = !there && h.hides(k)
		if k.hidden || silent { // this time does not count as steady
			k.quiet.last = k.quiet.last.Add(passed)
		}
		if k.hidden {
			k.looks = 0
			continue
		}
		if there != k.Open {
			if k.looks++; k.looks < failsToBelieve {
				soon = soon || there && k.Bad
				continue
			}
			if k.Open = there; there {
				k.Since = now
			}
			if !there || k.Often {
				k.quiet.solved(now)
			} else {
				k.quiet.fault(now)
			}
		}
		k.looks = 0
		if k.quiet.calm(now); k.owed(now) {
			tell = append(tell, k)
		}
	}
	b.report(it, tell, now)
	it.found = slices.DeleteFunc(it.found, func(k *found) bool {
		return !k.Open && !k.Said && !k.Hushed && !k.quiet.muted && k.looks == 0 && now.Sub(k.Told) >= daily && now.Sub(k.quiet.last) >= time.Hour
	})
	return soon
}

// owed says whether somebody should hear something about it now
func (k *found) owed(now time.Time) bool {
	switch {
	case k.quiet.muted:
		return !k.Hushed && k.Open
	case k.Hushed: // it has been steady for an hour, whatever it is now
		return now.Sub(k.quiet.last) >= time.Hour
	case k.Open && !k.Said:
		return k.due(now)
	}
	return k.Open != k.Said
}

// report tells what is owed, and notes that it is told. What there is no room for stays owed.
func (b *Board) report(it *Item, tell []*found, now time.Time) {
	it.news = slices.DeleteFunc(it.news, func(t time.Time) bool { return now.Sub(t) > time.Hour })
	if len(tell) == 0 {
		return
	}
	if len(it.news) >= mostNews {
		if it.loud.IsZero() || now.Sub(it.loud) >= daily {
			it.loud = now
			b.event(true, "%s: so much changes there that I stay quiet for a while. Its page shows how it is.", it.Name)
		}
		return
	}
	var bad, good []string
	for _, k := range tell {
		switch {
		case k.quiet.muted:
			bad = append(bad, k.Text+". That comes and goes. I stay quiet about it until it has been steady for an hour.")
			k.Hushed, k.Told = true, now
			continue
		case k.Open:
			bad, k.Told = append(bad, k.Text+k.steady()), now
		default:
			good = append(good, k.Fine+k.steady())
		}
		k.Said, k.Hushed = k.Open, false
	}
	for i, all := range [][]string{bad, good} {
		if n := len(all); n > oneByOne {
			all = []string{fmt.Sprintf("%s, and %d more things", strings.TrimSuffix(all[0], "."), n-1)}
		}
		for _, s := range all {
			b.event(i == 0, "%s: %s", it.Name, s)
			it.news = append(it.news, now)
		}
	}
}

func (k *found) steady() string {
	if k.Hushed {
		return ", for an hour now"
	}
	return ""
}
