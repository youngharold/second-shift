// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestPageAndScreen(t *testing.T) {
	b, it, now, _ := setup(Check{Group: "Sites", Name: "<b>site</b>", Every: 300, URL: "https://secret.example/token"})
	for i := 0; i < 3; i++ {
		b.note(it, Result{Problem: "does not answer"})
	}
	*now = now.Add(3 * time.Minute)
	var buf bytes.Buffer
	if err := page.Execute(&buf, b.view()); err != nil {
		t.Fatal(err)
	}
	h := buf.String()
	if strings.Contains(h, "<b>site") || strings.Contains(h, "secret.example") {
		t.Error("the page must escape names and must not show addresses")
	}
	if !strings.Contains(h, "1 of 1 has a problem") || !strings.Contains(h, "for 3 minutes") {
		t.Error("summary or duration is missing")
	}
	s := drawText(b.view(), 90, 80)
	if !strings.Contains(s, "does not answer") || strings.Count(s, "\n") > 79 {
		t.Error("the text screen is wrong")
	}
	if utf8.RuneCountInString(fit(strings.Repeat("ä", 50), 20)) != 20 {
		t.Error("fit")
	}
}

func TestPrivate(t *testing.T) {
	for a, want := range map[string]bool{"192.168.1.5:99": true, "10.0.0.1:1": true, "[fe80::1]:5": true, "127.0.0.1:2": true, "8.8.8.8:5": false, "x": false} {
		if private(a) != want {
			t.Errorf("%s", a)
		}
	}
}

func TestMessage(t *testing.T) {
	at := time.Date(2026, 12, 28, 14, 5, 0, 0, time.UTC)
	m := message("Second Shift", []Event{{at, true, "a is down"}, {at, false, "b works"}})
	if m != "Second Shift\n⚠️ 2:05 PM  a is down\n✅ 2:05 PM  b works" {
		t.Errorf("%q", m)
	}
}
