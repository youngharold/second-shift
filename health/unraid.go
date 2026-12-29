// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Unraid writes down how its array is, in two files in its memory. Reading them asks no
// disk for anything: its heat, for example, is from the last time that Unraid has looked.
var unraidDir = "/var/local/emhttp"

var errNoState = errors.New("the state of the array cannot be read")

type section map[string]string

func (s section) number(key string) int64 {
	n, _ := strconv.ParseInt(s[key], 10, 64)
	return max(n, 0)
}

// ini reads lines such as ["disk1"] and temp="31". What comes before the first name
// belongs to the section "".
func ini(file string) (names []string, all map[string]section, err error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	all = map[string]section{"": {}}
	at := ""
	l := bufio.NewScanner(f)
	for l.Scan() {
		t := strings.TrimSpace(l.Text())
		if n, ok := strings.CutPrefix(t, "["); ok && strings.HasSuffix(n, "]") {
			at = strings.Trim(strings.TrimSuffix(n, "]"), `"`)
			if all[at] == nil {
				names, all[at] = append(names, at), section{}
			}
			continue
		}
		if k, v, ok := strings.Cut(t, "="); ok {
			all[at][k] = strings.Trim(v, `"`)
		}
	}
	return names, all, l.Err()
}

func unraid(dir string, h *Health) error {
	_, v, err := ini(filepath.Join(dir, "var.ini"))
	if err != nil {
		return errNoState
	}
	names, disks, err := ini(filepath.Join(dir, "disks.ini"))
	if err != nil {
		return errNoState
	}
	a := v[""]
	if a["mdState"] == "" { // it is being written right now, or this is something else
		return errNoState
	}
	h.System, h.Array = strings.TrimSpace("Unraid "+a["version"]), strings.ToLower(a["mdState"])
	if f := strings.ToLower(a["fsState"]); h.Array == "started" && f != "" { // the disks can still be closed
		h.Array = f
	}
	if all := a.number("mdResync"); all > 0 {
		h.Doing, h.Done = doing(a["mdResyncAction"]), int(min(a.number("mdResyncPos")*100/all, 100))
	}
	h.Disks = nil
	for _, n := range names {
		d := disks[n]
		if d["device"] == "" && !strings.HasPrefix(d["color"], "red") && !strings.HasPrefix(d["color"], "yellow") {
			continue // an empty place
		}
		k := Disk{Name: n, State: "ok", Heat: int(d.number("temp")), Errors: d.number("numErrors"), Asleep: d["spundown"] == "1", Flash: d["rotational"] == "0"}
		switch colour, _, _ := strings.Cut(d["color"], "-"); colour {
		case "red":
			k.State = "bad"
		case "yellow":
			k.State = "care"
		}
		if k.State != "bad" && strings.HasPrefix(d["fsStatus"], "Unmountable") {
			k.State = "closed"
		}
		if d["fsStatus"] == "Mounted" {
			k.Size, k.Free = d.number("fsSize")>>10, d.number("fsFree")>>10
		}
		h.Disks = append(h.Disks, k)
	}
	return nil
}

// doing turns what the array says into words
func doing(s string) string {
	switch f := strings.Fields(s); {
	case len(f) == 0:
		return "busy"
	case f[0] == "check" && len(f) == 1:
		return "reads all disks"
	case f[0] == "check":
		return "checks its parity"
	case f[0] == "recon" && len(f) > 1 && !strings.HasPrefix(f[1], "P") && !strings.HasPrefix(f[1], "Q"):
		return "rebuilds a disk"
	case f[0] == "recon":
		return "builds its parity"
	case f[0] == "clear":
		return "clears a new disk"
	}
	return "busy"
}
