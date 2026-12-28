// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

const (
	failsToBelieve = 3 // looks in a row before a fault counts
	goodsToBelieve = 2 // looks in a row before it counts as solved
	sampleCount    = 5 // the middle one of these decides about "slow"
	eventCount     = 100
)

// Item is a check and what is known about it.
type Item struct {
	Check
	Down     bool
	Slow     bool
	CertSoon bool
	Seen     bool // looked at least once
	Problem  string
	Since    time.Time // of the present state
	Last     time.Time
	Took     time.Duration
	CertEnd  time.Time
	Looks    int
	Good     int

	fails, goods int
	times        []time.Duration
}

// Event is something worth telling.
type Event struct {
	At   time.Time `json:"at"`
	Bad  bool      `json:"bad"`
	Text string    `json:"text"`
}

// Board holds everything. All methods are safe for use from many goroutines.
type Board struct {
	mu      sync.Mutex
	title   string
	started time.Time
	items   []*Item
	events  []Event
	offline time.Time // since when our own connection is gone, zero when fine
	tell    func(Event)
	now     func() time.Time
}

func newBoard(title string, checks []Check, tell func(Event), now func() time.Time) *Board {
	b := &Board{title: title, tell: tell, now: now, started: now()}
	for _, c := range checks {
		b.items = append(b.items, &Item{Check: c, Since: b.started})
	}
	return b
}

func (b *Board) event(bad bool, format string, a ...any) {
	e := Event{At: b.now(), Bad: bad, Text: fmt.Sprintf(format, a...)}
	b.events = append(b.events, e)
	if len(b.events) > eventCount {
		b.events = b.events[len(b.events)-eventCount:]
	}
	if b.tell != nil {
		b.tell(e)
	}
}

// setOnline notes whether the watcher itself has a connection.
func (b *Board) setOnline(ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch {
	case !ok && b.offline.IsZero():
		b.offline = b.now()
	case ok && !b.offline.IsZero():
		b.event(true, "My own connection was gone for %s. Nothing was checked in that time.", span(b.now().Sub(b.offline)))
		b.offline = time.Time{}
	}
}

func (b *Board) isOffline() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return !b.offline.IsZero()
}

// note records one look and returns how long to wait until the next one.
func (b *Board) note(it *Item, r Result) time.Duration {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	every := time.Duration(it.Every) * time.Second
	it.Seen, it.Last, it.Took = true, now, r.Took
	it.Looks++
	if !r.OK {
		it.fails++
		it.goods = 0
		it.Problem = r.Problem
		if !it.Down && it.fails >= failsToBelieve {
			it.Down, it.Slow, it.Since = true, false, now
			it.times = nil
			b.event(true, "%s: %s", it.Name, r.Problem)
		}
		// Look again soon while a fault is new, then at the normal pace
		if it.fails < failsToBelieve+3 && every > 20*time.Second {
			return 20 * time.Second
		}
		return every
	}
	it.Good++
	it.goods++
	it.fails = 0
	if it.Down {
		if it.goods < goodsToBelieve {
			return min(every, 20*time.Second)
		}
		b.event(false, "%s works again after %s", it.Name, span(now.Sub(it.Since)))
		it.Down, it.Since = false, now
	}
	it.Problem = ""

	it.times = append(it.times, r.Took)
	if len(it.times) > sampleCount {
		it.times = it.times[1:]
	}
	if it.SlowMS > 0 && len(it.times) == sampleCount {
		s := append([]time.Duration(nil), it.times...)
		sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
		mid, limit := s[sampleCount/2], time.Duration(it.SlowMS)*time.Millisecond
		if !it.Slow && mid > limit {
			it.Slow, it.Since = true, now
			b.event(true, "%s is slow: %.1f seconds", it.Name, mid.Seconds())
		} else if it.Slow && mid < limit*3/4 {
			it.Slow, it.Since = false, now
			b.event(false, "%s is fast again: %.1f seconds", it.Name, mid.Seconds())
		}
	}

	if !r.CertEnd.IsZero() {
		it.CertEnd = r.CertEnd
		soon := r.CertEnd.Sub(now) < time.Duration(it.CertDays)*24*time.Hour
		if soon && !it.CertSoon {
			b.event(true, "%s: the security certificate ends on %s", it.Name, r.CertEnd.Format("Jan 2, 2006"))
		}
		it.CertSoon = soon
	}
	return every
}

func span(d time.Duration) string {
	unit := func(n int, s string) string {
		if n == 1 {
			return "1 " + s
		}
		return fmt.Sprintf("%d %ss", n, s)
	}
	switch {
	case d < time.Minute:
		return unit(int(d.Seconds()), "second")
	case d < 2*time.Hour:
		return unit(int(d.Minutes()), "minute")
	case d < 48*time.Hour:
		return unit(int(d.Hours()), "hour")
	}
	return unit(int(d.Hours()/24), "day")
}
