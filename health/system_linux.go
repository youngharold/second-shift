// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

type system struct {
	root       string // for tests
	idle, work uint64
	names      map[string]string // of the disks, by their places
}

func (s *system) file(name string) string {
	b, _ := os.ReadFile(filepath.Join(s.root, name))
	return string(b)
}

func (s *system) read(h *Health) {
	if f := strings.Fields(s.file("/proc/uptime")); len(f) > 0 {
		up, _ := strconv.ParseFloat(f[0], 64)
		h.Up = int64(up)
	}
	h.System = "Linux " + strings.TrimSpace(s.file("/proc/sys/kernel/osrelease"))
	for l := range strings.Lines(s.file("/etc/os-release")) {
		if n, ok := strings.CutPrefix(l, "PRETTY_NAME="); ok {
			h.System = strings.Trim(strings.TrimSpace(n), `"`)
		}
	}
	line, _, _ := strings.Cut(s.file("/proc/stat"), "\n")
	var idle, all uint64
	for i, f := range strings.Fields(line) {
		n, _ := strconv.ParseUint(f, 10, 64)
		if i == 4 || i == 5 { // idle, and waiting for a disk
			idle += n
		}
		if i >= 1 && i <= 8 {
			all += n
		}
	}
	work := all - idle
	if d := (idle - s.idle) + (work - s.work); s.idle+s.work > 0 && idle >= s.idle && work >= s.work && d > 0 {
		h.Busy = int((work - s.work) * 100 / d)
	}
	s.idle, s.work = idle, work
	mem := map[string]int64{}
	for l := range strings.Lines(s.file("/proc/meminfo")) {
		k, v, _ := strings.Cut(l, ":")
		if f := strings.Fields(v); len(f) > 0 {
			mem[k], _ = strconv.ParseInt(f[0], 10, 64)
		}
	}
	h.MemAll, h.Mem = mem["MemTotal"]>>10, (mem["MemTotal"]-mem["MemAvailable"])>>10
	h.Heat = s.heat()
}

func (s *system) number(file string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s.file(file)))
	return n
}

// heat is the warmest place of the processor
func (s *system) heat() (most int) {
	all, _ := filepath.Glob(filepath.Join(s.root, "/sys/class/hwmon/hwmon*/name"))
	for _, f := range all {
		b, _ := os.ReadFile(f)
		switch strings.TrimSpace(string(b)) {
		case "coretemp", "k10temp", "zenpower", "cpu_thermal":
			in, _ := filepath.Glob(filepath.Join(filepath.Dir(f), "temp*_input"))
			for _, t := range in {
				most = max(most, s.number(strings.TrimPrefix(t, s.root))/1000)
			}
		}
	}
	return most
}

// disks are the file systems on real disks, each once
func (s *system) disks() (all []Disk) {
	seen, places := map[string]bool{}, []string{}
	for l := range strings.Lines(s.file("/proc/self/mountinfo")) {
		one, about, ok := strings.Cut(l, " - ")
		f, m := strings.Fields(one), strings.Fields(about)
		if !ok || len(f) < 5 || len(m) < 3 {
			continue
		}
		kind, from, options := m[0], m[1], strings.Split(m[2], ",")
		if !strings.HasPrefix(from, "/dev/") || from == "/dev/fuse" || strings.HasPrefix(from, "/dev/loop") || seen[from] || kind == "squashfs" || kind == "iso9660" {
			continue
		}
		at := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`).Replace(f[4])
		d := Disk{State: "ok"}
		var st syscall.Statfs_t
		i, err := os.Stat(filepath.Join(s.root, at))
		if err == nil && !i.IsDir() {
			continue // in a container, single files of the host lie on such a disk
		}
		if err == nil {
			err = syscall.Statfs(filepath.Join(s.root, at), &st)
		}
		// These are the options of the file system itself. A container may only read a folder of
		// it, and that is no fault. After one, the kernel stops writing, or shuts it down
		switch real := kind == "ext4" || kind == "xfs" || kind == "btrfs" || kind == "f2fs"; {
		case errors.Is(err, syscall.EIO) || slices.Contains(options, "shutdown"):
			d.State = "bad"
		case err != nil || st.Blocks == 0:
			continue // a place that is not for us
		case real && (slices.Contains(options, "ro") || slices.Contains(options, "emergency_ro")):
			d.State = "care"
		}
		seen[from] = true
		b := int64(st.Bsize)
		d.Size, d.Free = int64(st.Blocks)*b>>20, int64(st.Bavail)*b>>20
		if i := slices.Index(places, at); i >= 0 { // it lies over the one before it
			all[i] = d
			continue
		}
		all, places = append(all, d), append(places, at)
	}
	s.name(all, places)
	return all
}

// name gives each disk the end of its place that no other one has. A name stays for as long as
// this runs: a second disk must not make another one of the first, which would look as if that
// had gone. Of two that come together, neither gets the short one, because next time they may
// come the other way round. Where a disk hangs in the tree is nobody's business.
func (s *system) name(all []Disk, places []string) {
	if len(s.names) > 300 { // somebody makes new places all the time
		s.names = nil
	}
	if s.names == nil {
		s.names = map[string]string{}
	}
	taken, fresh := map[string]bool{}, []string{}
	for _, n := range s.names {
		taken[n] = true
	}
	for _, p := range places {
		if s.names[p] == "" {
			fresh = append(fresh, p)
		}
	}
	for _, p := range fresh {
		parts, name := strings.Split(strings.Trim(p, "/"), "/"), p
		for n := 1; n <= len(parts) && parts[0] != ""; n++ {
			end := strings.Join(parts[len(parts)-n:], "/")
			if !taken[end] && !slices.ContainsFunc(fresh, func(o string) bool { return o != p && strings.HasSuffix(o, "/"+end) }) {
				name = end
				break
			}
		}
		s.names[p] = name
	}
	for i, p := range places {
		all[i].Name = s.names[p]
	}
}
