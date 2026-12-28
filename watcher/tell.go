// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	gather     = 20 * time.Second // what happens together goes into one message
	perHour    = 12
	perHourBad = 40 // a new fault may go over the limit, up to here
)

// Teller sends events to one web address, a few at a time.
type Teller struct {
	mu      sync.Mutex
	file    string
	title   string
	queue   []Event
	sending []Event // on the way right now, nobody knows yet whether it arrives
	sent    []time.Time
	failing time.Time // since when messages do not get through
	wait    time.Duration
	next    time.Time
}

func newTeller(file, title string) *Teller { return &Teller{file: file, title: title} }

func (t *Teller) add(e Event) {
	log.Print(e.At.Format("Jan 2 15:04:05 "), e.Text)
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.file == "" {
		return
	}
	t.queue = append(t.queue, e)
	if len(t.queue) > eventCount {
		t.queue = t.queue[1:] // the newest matter most
	}
}

// trouble says in words when messages do not get through.
func (t *Teller) trouble() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.failing.IsZero() {
		return ""
	}
	return "Messages are not getting through since " + t.failing.Format("Jan 2, 3:04 PM")
}

// waiting returns a copy of what has not been sent yet.
func (t *Teller) waiting() []Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append(slices.Clone(t.sending), t.queue...)
}

func (t *Teller) take() []Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	list := t.queue
	t.queue = nil
	return list
}

// putBack puts older messages in front of the queue again.
func (t *Teller) putBack(list []Event) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.queue = append(slices.Clone(list), t.queue...)
	if n := len(t.queue); n > eventCount {
		t.queue = t.queue[n-eventCount:]
	}
}

func (t *Teller) run(ctx context.Context) {
	for range time.Tick(gather) {
		t.round(ctx, time.Now())
	}
}

func (t *Teller) round(ctx context.Context, now time.Time) {
	t.mu.Lock()
	for len(t.sent) > 0 && now.Sub(t.sent[0]) > time.Hour {
		t.sent = t.sent[1:]
	}
	list, limit := t.queue, perHour
	for _, e := range list {
		if e.Bad {
			limit = perHourBad
		}
	}
	if len(list) == 0 || len(t.sent) >= limit || now.Before(t.next) {
		t.mu.Unlock()
		return
	}
	t.queue, t.sending = nil, list
	t.mu.Unlock()

	err := t.send(ctx, list)

	t.mu.Lock()
	defer t.mu.Unlock()
	t.sending = nil
	switch {
	case errors.Is(err, fs.ErrNotExist): // no address, nobody to tell
		t.failing = time.Time{}
	case err != nil:
		if t.failing.IsZero() {
			t.failing = now
			// The address is a secret, so it stays out of the log
			log.Print("message not sent, trying again")
		}
		t.wait = min(max(2*t.wait, gather), time.Hour)
		t.next = now.Add(t.wait)
		t.queue = append(list, t.queue...)
		if n := len(t.queue); n > eventCount {
			t.queue = t.queue[n-eventCount:]
		}
	default:
		t.failing, t.wait = time.Time{}, 0
		t.sent = append(t.sent, now)
	}
}

func message(title string, list []Event) string {
	var s strings.Builder
	s.WriteString(title)
	for i, e := range list {
		if s.Len() > 1500 {
			s.WriteString("\n…and " + count(len(list)-i, "more change") + ", see the status page")
			break
		}
		mark := "✅"
		if e.Bad {
			mark = "⚠️"
		}
		s.WriteString("\n" + mark + " " + e.At.Format("3:04 PM") + "  " + e.Text)
	}
	return s.String()
}

func (t *Teller) send(ctx context.Context, list []Event) error {
	raw, err := os.ReadFile(t.file)
	if err != nil {
		return err
	}
	to, err := url.Parse(strings.TrimSpace(string(raw)))
	if err != nil || to.Scheme != "https" || to.Host == "" {
		return errors.New("not a usable address")
	}
	text := message(t.title, list)
	kind, body := "text/plain; charset=utf-8", []byte(text)
	if strings.Contains(to.Path, "/api/webhooks/") {
		kind = "application/json"
		body, _ = json.Marshal(map[string]any{"content": text, "allowed_mentions": map[string]any{"parse": []string{}}})
	}
	ctx, stop := context.WithTimeout(ctx, pageTimeout)
	defer stop()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, to.String(), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", kind)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		return http.ErrNotSupported
	}
	return nil
}
