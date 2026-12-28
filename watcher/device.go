// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Fact is one line about the watcher's own machine.
type Fact struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func readInt(file string) (int, bool) {
	s, err := os.ReadFile(file)
	if err != nil {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(s)))
	return n, err == nil
}

func facts() []Fact {
	var f []Fact
	if s, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
		f = append(f, Fact{"Linux", strings.TrimSpace(string(s))})
	}
	if n, ok := readInt("/sys/devices/system/cpu/cpu0/cpufreq/scaling_cur_freq"); ok {
		f = append(f, Fact{"Speed", fmt.Sprintf("%d MHz", n/1000)})
	}
	hot := -1
	zones, _ := filepath.Glob("/sys/class/thermal/thermal_zone*/temp")
	for _, z := range zones {
		if n, ok := readInt(z); ok && n < 200000 {
			hot = max(hot, n/1000)
		}
	}
	if hot >= 0 {
		f = append(f, Fact{"Hottest part", fmt.Sprintf("%d °C", hot)})
	}
	if n, ok := readInt("/sys/class/power_supply/battery/capacity"); ok {
		t := level(n, "/tmp/battery-care")
		if d, ok := readInt("/sys/class/power_supply/battery/temp"); ok {
			t += fmt.Sprintf(", %d °C", d/10)
		}
		if c := charger("/sys/class/power_supply/charger"); c != "" {
			t += ", " + c
		}
		f = append(f, Fact{"Battery", t})
	}
	return f
}

// level is what the owner sees: 100 % is the limit they have set. The true
// level stands behind it.
func level(n int, file string) string {
	b, _ := os.ReadFile(file)
	limit := 0
	if _, err := fmt.Sscanf(string(b), "%d", &limit); err != nil || limit < 60 || limit > 100 {
		return fmt.Sprintf("%d %%", n)
	}
	return fmt.Sprintf("%d %% (%d %% of its cells)", max(0, min(100, (n-5)*100/(limit-5))), n)
}

// charger says in a word what caretaker lets the battery do.
func charger(dir string) string {
	b, _ := os.ReadFile(filepath.Join(dir, "charge_behaviour"))
	s, _ := os.ReadFile(filepath.Join(dir, "status"))
	switch {
	case strings.Contains(string(b), "[force-discharge]"):
		return "in use"
	case strings.Contains(string(b), "[inhibit-charge]"):
		return "resting"
	case strings.TrimSpace(string(s)) == "Charging":
		return "charging"
	}
	return ""
}

// sensors reads the facts in the background. A sensor that hangs must not hang
// the watching, so everybody else only ever gets the last known facts.
type sensors struct {
	last atomic.Pointer[reading]
}

type reading struct {
	at    time.Time // monotonic, a change of the clock does not matter
	facts []Fact
}

func (s *sensors) run() {
	for ; ; time.Sleep(10 * time.Second) {
		s.last.Store(&reading{time.Now(), facts()})
	}
}

func (s *sensors) facts() []Fact {
	r := s.last.Load()
	if r == nil {
		return nil
	}
	if time.Since(r.at) > time.Minute {
		return []Fact{{"Sensors", "do not answer"}}
	}
	return r.facts
}
