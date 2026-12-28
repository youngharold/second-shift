// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	gather  = 20 * time.Second // what happens together goes into one message
	perHour = 12
)

// Teller sends events to one web address, a few at a time.
type Teller struct {
	mu    sync.Mutex
	file  string
	title string
	queue []Event
	sent  []time.Time
}

func newTeller(file, title string) *Teller { return &Teller{file: file, title: title} }

func (t *Teller) add(e Event) {
	log.Print(e.At.Format("Jan 2 15:04:05 "), e.Text)
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.file != "" && len(t.queue) < eventCount {
		t.queue = append(t.queue, e)
	}
}

func (t *Teller) run(ctx context.Context) {
	for range time.Tick(gather) {
		t.mu.Lock()
		now := time.Now()
		for len(t.sent) > 0 && now.Sub(t.sent[0]) > time.Hour {
			t.sent = t.sent[1:]
		}
		list := t.queue
		// Solved while it waited for the last message of the hour: still told, together
		if len(list) == 0 || len(t.sent) >= perHour {
			t.mu.Unlock()
			continue
		}
		t.queue = nil
		t.mu.Unlock()
		if err := t.send(ctx, list); err != nil {
			// The address is a secret, so it stays out of the log
			log.Print("message not sent, trying again")
			t.mu.Lock()
			t.queue = append(list, t.queue...)
			t.mu.Unlock()
			continue
		}
		t.sent = append(t.sent, now)
	}
}

func message(title string, list []Event) string {
	var s strings.Builder
	s.WriteString(title)
	for _, e := range list {
		if s.Len() > 1500 {
			s.WriteString("\n…and more, see the status page")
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
		return nil // no address, nobody to tell
	}
	to, err := url.Parse(strings.TrimSpace(string(raw)))
	if err != nil || to.Scheme != "https" {
		return nil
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
