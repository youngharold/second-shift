// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"testing"
	"time"
)

func TestRounds(t *testing.T) {
	s := time.Second
	for _, c := range []struct{ sofar, wait, want time.Duration }{
		{0, 60 * s, 60 * s},
		{60*s + 400*time.Millisecond, 60 * s, 60*s - 400*time.Millisecond}, // a look that took 0.4 s
		{80 * s, 60 * s, 40 * s}, // one that ran into its time limit
		{119 * s, 60 * s, 61 * s},
		{61 * s, 300 * s, 299 * s},
		{90 * s, 90 * s, 90 * s},
		{61 * s, 20 * s, 20 * s}, // a new fault does not wait for a round
		{61 * s, 10 * s, 10 * s},
		{60 * s, 30 * s, 30 * s}, // twice in each round
		{91 * s, 30 * s, 29 * s},
		{104 * s, 30 * s, 16 * s},
	} {
		if got := untilRound(c.sofar, c.wait); got != c.want {
			t.Errorf("after %v, waiting %v: %v, want %v", c.sofar, c.wait, got, c.want)
		}
	}
	// However long the looks take, the starts stay in step and none is left out
	at := 7 * s
	for i, took := range []time.Duration{s, 0, 20 * s, 3 * s, 0, 29 * s, s} {
		at += took
		at += untilRound(at, 60*s)
		if at%round != 0 || at != time.Duration(i+1)*round {
			t.Fatalf("look %d started at %v", i, at)
		}
	}
	// 29 pages looked at every five minutes: about six in each round
	per := map[time.Duration]int{}
	for n := range 29 {
		per[firstWait(n, 300*s)]++
	}
	if len(per) != 5 {
		t.Fatalf("spread over %d rounds", len(per))
	}
	for w, n := range per {
		if n < 5 || n > 6 || w < round || w > 5*round {
			t.Errorf("%d looks after %v", n, w)
		}
	}
	if firstWait(3, 60*s) != 60*s || firstWait(9, 90*s) != 90*s {
		t.Error("what is looked at every round must not be delayed")
	}
}
