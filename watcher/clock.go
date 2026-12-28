// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"sort"
	"time"
)

// This program did not run before the first day, and nobody should still use
// it unchanged after the second.
var (
	notBefore = time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	notAfter  = time.Date(2035, 1, 1, 0, 0, 0, 0, time.UTC)
)

const ntpEpoch = 2208988800 // seconds from 1900 to 1970

// askTime returns how far the clock is behind one server.
func askTime(ctx context.Context, server string) (time.Duration, error) {
	if _, _, err := net.SplitHostPort(server); err != nil {
		server = net.JoinHostPort(server, "123")
	}
	conn, err := (&net.Dialer{Timeout: 4 * time.Second}).DialContext(ctx, "udp", server)
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(4 * time.Second))
	var q, a [48]byte
	q[0] = 4<<3 | 3 // version 4, client
	sent := time.Now()
	binary.BigEndian.PutUint64(q[40:], uint64(sent.UnixNano())) // comes back, so it proves the answer is ours
	if _, err := conn.Write(q[:]); err != nil {
		return 0, err
	}
	n, err := conn.Read(a[:])
	if err != nil {
		return 0, err
	}
	took := time.Since(sent)
	if n < 48 || a[0]&7 != 4 || a[0]>>6 == 3 || a[1] == 0 || a[1] > 15 || [8]byte(a[24:32]) != [8]byte(q[40:48]) {
		return 0, errors.New("not a usable answer")
	}
	sec, frac := binary.BigEndian.Uint32(a[40:]), binary.BigEndian.Uint32(a[44:])
	secs := int64(sec) - ntpEpoch
	if sec < 1<<31 { // the counter starts again in 2036
		secs += 1 << 32
	}
	there := time.Unix(secs, int64(uint64(frac)*1e9>>32))
	if there.Before(notBefore) || there.After(notAfter) {
		return 0, errors.New("a time that cannot be")
	}
	return there.Add(took / 2).Sub(sent.Add(took)), nil
}

// agree picks the time that at least two servers give within two seconds.
func agree(d []time.Duration) (time.Duration, bool) {
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	for i := 1; i < len(d); i++ {
		if d[i]-d[i-1] < 2*time.Second {
			return d[i-1], true
		}
	}
	return 0, false
}

func clockError(ctx context.Context, servers []string) (time.Duration, error) {
	got := make(chan time.Duration, len(servers))
	fail := make(chan error, len(servers))
	for _, s := range servers {
		go func() {
			if d, err := askTime(ctx, s); err != nil {
				fail <- err
			} else {
				got <- d
			}
		}()
	}
	var all []time.Duration
	for range servers {
		select {
		case d := <-got:
			all = append(all, d)
		case <-fail:
		}
	}
	d, ok := agree(all)
	if !ok {
		return 0, errors.New("the time servers do not answer or do not agree")
	}
	return d, nil
}

// keepClock looks at the time servers now and then. A small error is corrected
// at once. A large one means that the first time was wrong or that this one is,
// so it takes two answers, some minutes apart, that say the same.
func (b *Board) keepClock(ctx context.Context, servers []string) {
	var before time.Duration
	wait := 6 * time.Hour
	for {
		time.Sleep(wait)
		wait = 6 * time.Hour
		d, err := clockError(ctx, servers)
		if err != nil {
			before = 0
			continue
		}
		switch {
		case d.Abs() < time.Minute:
			setClock(d)
			before = 0
		case before != 0 && (d-before).Abs() < 5*time.Second:
			if setClock(d) == nil {
				b.clockMoved(d)
				b.say(true, "My clock was wrong by %s. It is right again.", span(d.Abs()))
			}
			before = 0
		default:
			before, wait = d, 5*time.Minute
		}
	}
}
