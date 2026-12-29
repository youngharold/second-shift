// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"fmt"
	"slices"
	"sync"
	"time"
)

const (
	failsToBelieve = 3 // looks in a row before a fault counts
	goodsToBelieve = 2 // looks in a row before it counts as solved
	recentLooks    = 10
	recentBad      = 6 // this many bad ones of the recent looks count as a fault, too
	steadyGoods    = 5 // good looks in a row that end such a fault
	sampleCount    = 5 // the middle one of these decides about "slow"
	eventCount     = 100
	flapLimit      = 4 // faults within an hour before the watcher goes quiet
)

// Item is a check and what is known about it.
type Item struct {
	Check
	Down     bool
	Slow     bool
	CertSoon bool
	Seen     bool // looked at least once
	Problem  string
	Health   *Health   // what a server said about itself the last time
	Since    time.Time // of the present state
	Last     time.Time
	Took     time.Duration
	CertEnd  time.Time
	Looks    int
	Good     int

	beat         time.Time // when somebody last cared, see Board.beat
	fails, goods int
	firstFail    time.Time
	shaky        bool   // down because of the recent looks, not of the last three
	recent       []bool // good or not
	certGood     int
	times        []time.Duration
	quiet        flaps
	told         time.Time // when Health came
	found        []*found  // what there is to say about it
	disks        []seen
	news         []time.Time // the messages of the last hour
	loud         time.Time   // when there were too many
}

// flaps keeps something that comes and goes from filling the messages.
type flaps struct {
	at    []time.Time // of the faults in the last hour
	last  time.Time   // the last change of any kind
	muted bool
}

// fault notes one and says whether to tell: yes, no, or once "it keeps failing".
func (f *flaps) fault(now time.Time) (tell, mutedNow bool) {
	f.last = now
	f.at = slices.DeleteFunc(f.at, func(t time.Time) bool { return now.Sub(t) > time.Hour })
	f.at = append(f.at, now)
	if !f.muted && len(f.at) >= flapLimit {
		f.muted = true
		return false, true
	}
	return !f.muted, false
}

func (f *flaps) solved(now time.Time) (tell bool) {
	f.last = now
	return !f.muted
}

// calm is true once, when it has been steady for an hour.
func (f *flaps) calm(now time.Time) bool {
	if f.muted && now.Sub(f.last) >= time.Hour {
		f.muted, f.at = false, nil
		return true
	}
	return false
}

// Event is something worth telling.
type Event struct {
	At   time.Time `json:"at"`
	Bad  bool      `json:"bad"`
	Text string    `json:"text"`
}

// Board holds everything. All methods are safe for use from many goroutines.
// Nothing that can take long may happen while its lock is held.
type Board struct {
	mu      sync.Mutex
	title   string
	started time.Time
	stage   string // what the start is waiting for, empty when it is done
	items   []*Item
	events  []Event
	offline time.Time // since when there is no internet, zero when fine
	noNames time.Time // since when names cannot be looked up
	net     flaps
	tell    func(Event)
	now     func() time.Time
	facts   func() []Fact
	notice  func() string // trouble with sending messages
}

func newBoard(title string, checks []Check, tell func(Event), now func() time.Time) *Board {
	b := &Board{title: title, tell: tell, now: now, started: now(),
		facts: func() []Fact { return nil }, notice: func() string { return "" }}
	for _, c := range checks {
		b.items = append(b.items, &Item{Check: c, Since: b.started})
	}
	return b
}

func (b *Board) event(bad bool, format string, a ...any) {
	e := Event{At: b.now(), Bad: bad, Text: fmt.Sprintf(format, a...)}
	b.events = append(b.events, e)
	if len(b.events) > eventCount {
		b.events = slices.Clone(b.events[len(b.events)-eventCount:])
	}
	if b.tell != nil {
		b.tell(e)
	}
}

// say adds an event from outside of the board.
func (b *Board) say(bad bool, format string, a ...any) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.event(bad, format, a...)
}

func (b *Board) setStage(s string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stage = s
}

// clockMoved corrects all times after the clock was set, so that nothing seems
// to have lasted for years.
func (b *Board) clockMoved(d time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	move := func(t *time.Time) {
		if !t.IsZero() {
			*t = t.Round(0).Add(d) // without the part that counts on by itself
		}
	}
	move(&b.started)
	move(&b.offline)
	move(&b.noNames)
	for i := range b.events {
		move(&b.events[i].At)
	}
	for _, it := range b.items {
		move(&it.Since)
		move(&it.Last)
		move(&it.firstFail)
		move(&it.told)
		for _, k := range it.found {
			move(&k.Since)
			move(&k.Told)
			move(&k.quiet.last)
			for i := range k.quiet.at {
				move(&k.quiet.at[i])
			}
		}
		for i := range it.disks {
			move(&it.disks[i].Last)
		}
		for i := range it.news {
			move(&it.news[i])
		}
		move(&it.loud)
	}
}

// setOnline notes whether the internet can be reached.
func (b *Board) setOnline(ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	switch {
	case !ok && b.offline.IsZero():
		b.offline = now
	case ok && !b.offline.IsZero():
		gone := span(now.Sub(b.offline))
		b.offline = time.Time{}
		tell, muted := b.net.fault(now)
		if muted {
			b.event(true, "The internet keeps going away and coming back. I stay quiet about it until it has been steady for an hour.")
		} else if tell {
			b.event(true, "The internet was gone for %s. Websites were not checked in that time.", gone)
		}
	case ok && b.net.calm(now):
		b.event(false, "The internet has been steady for an hour.")
	}
}

func (b *Board) offlineFor() time.Duration {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.offline.IsZero() {
		return 0
	}
	return max(b.now().Sub(b.offline), 1)
}

// setNames notes whether the name server at home answers.
func (b *Board) setNames(ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch {
	case !ok && b.noNames.IsZero():
		b.noNames = b.now()
		b.event(true, "The name server at home does not answer. Websites cannot be checked until it does.")
	case ok && !b.noNames.IsZero():
		b.event(false, "The name server at home works again after %s", span(b.now().Sub(b.noNames)))
		b.noNames = time.Time{}
	}
}

func (b *Board) namesGone() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return !b.noNames.IsZero()
}

// beat notes that an item is being looked after, even if it has to wait.
func (b *Board) beat(it *Item) {
	b.mu.Lock()
	defer b.mu.Unlock()
	it.beat = time.Now()
}

// forgotten is true when nobody has looked after an item for far too long.
func (it *Item) forgotten() bool {
	return !it.beat.IsZero() && time.Since(it.beat) > time.Duration(3*it.Every)*time.Second+3*time.Minute
}

// stuck names an item that is no longer looked after, if there is one.
func (b *Board) stuck() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, it := range b.items {
		if it.forgotten() {
			return it.Name
		}
	}
	return ""
}

// note records one look and returns how long to wait until the next one.
func (b *Board) note(it *Item, r Result) time.Duration {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	every := time.Duration(it.Every) * time.Second
	it.Seen, it.Last, it.Took = true, now, r.Took
	soon := false
	if r.Health != nil {
		soon = b.find(it, r.Health)
		r.Health.Disks = r.Health.Disks[:min(len(r.Health.Disks), mostDisks)]
		it.Health, it.told = r.Health, now
	}
	it.Looks++
	it.recent = append(it.recent, r.OK)
	if len(it.recent) > recentLooks {
		it.recent = it.recent[1:]
	}
	if it.quiet.calm(now) {
		if it.Down {
			b.event(true, "%s has been down for an hour: %s", it.Name, it.Problem)
		} else {
			b.event(false, "%s has been steady for an hour", it.Name)
		}
	}
	if !r.OK {
		if it.fails == 0 {
			it.firstFail = now
		}
		it.fails++
		it.goods = 0
		it.Problem = r.Problem
		bad := 0
		for _, ok := range it.recent {
			if !ok {
				bad++
			}
		}
		if !it.Down && (it.fails >= failsToBelieve || bad >= recentBad) {
			it.shaky = it.fails < failsToBelieve
			it.Down, it.Slow, it.Since = true, false, it.firstFail
			it.times = nil
			tell, muted := it.quiet.fault(now)
			switch {
			case muted:
				b.event(true, "%s keeps failing and coming back. I stay quiet about it until it has been steady for an hour.", it.Name)
			case tell && it.shaky:
				b.event(true, "%s works only now and then: %s", it.Name, r.Problem)
			case tell:
				b.event(true, "%s: %s", it.Name, r.Problem)
			}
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
		need := goodsToBelieve
		if it.shaky {
			need = steadyGoods
		}
		if it.goods < need {
			return min(every, 20*time.Second)
		}
		if it.quiet.solved(now) {
			again := "works"
			if it.Server != "" { // one of its disks may still be broken
				again = "answers"
			}
			b.event(false, "%s %s again after %s", it.Name, again, span(now.Sub(it.Since)))
		}
		it.Down, it.shaky, it.Since, it.recent = false, false, now, nil
	}
	it.Problem = ""

	it.times = append(it.times, r.Took)
	if len(it.times) > sampleCount {
		it.times = it.times[1:]
	}
	if it.SlowMS > 0 && len(it.times) == sampleCount {
		s := slices.Sorted(slices.Values(it.times))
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
		if r.CertEnd.Sub(now) < time.Duration(it.CertDays)*24*time.Hour {
			it.CertEnd, it.certGood = r.CertEnd, 0
			if !it.CertSoon {
				it.CertSoon = true
				b.event(true, "%s: the security certificate ends on %s", it.Name, r.CertEnd.Format("Jan 2, 2006"))
			}
		} else if it.certGood++; !it.CertSoon || it.certGood >= steadyGoods {
			// Some servers of a site may still have the old one
			it.CertEnd, it.CertSoon = r.CertEnd, false
		}
	}
	if soon {
		return min(every, 20*time.Second)
	}
	return every
}

func count(n int, s string) string {
	if n == 1 {
		return "1 " + s
	}
	return fmt.Sprintf("%d %ss", n, s)
}

func span(d time.Duration) string {
	switch {
	case d < time.Minute:
		return count(int(d.Seconds()), "second")
	case d < 2*time.Hour:
		return count(int(d.Minutes()), "minute")
	case d < 48*time.Hour:
		return count(int(d.Hours()), "hour")
	}
	return count(int(d.Hours()/24), "day")
}
