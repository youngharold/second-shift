// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCharger(t *testing.T) {
	for _, c := range []struct{ behaviour, status, want string }{
		{"auto inhibit-charge [force-discharge]", "Discharging", "in use"},
		{"auto [inhibit-charge] force-discharge", "Not charging", "resting"},
		{"[auto] inhibit-charge force-discharge", "Charging", "charging"},
		{"[auto] inhibit-charge force-discharge", "Full", ""},
		{"", "", ""},
	} {
		d := t.TempDir()
		if c.behaviour != "" {
			os.WriteFile(filepath.Join(d, "charge_behaviour"), []byte(c.behaviour+"\n"), 0o644)
			os.WriteFile(filepath.Join(d, "status"), []byte(c.status+"\n"), 0o644)
		}
		if got := charger(d); got != c.want {
			t.Errorf("%s, %s: got %q, want %q", c.behaviour, c.status, got, c.want)
		}
	}
}
