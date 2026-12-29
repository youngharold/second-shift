// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type system struct{}

func say(program string, args ...string) string {
	b, _ := exec.Command(program, args...).Output()
	return strings.TrimSpace(string(b))
}

var pages = regexp.MustCompile(`(?m)^(Pages active|Pages wired down|Pages occupied by compressor|Mach Virtual Memory Statistics): *(?:\(page size of )?(\d+)`)

func (s *system) read(h *Health) {
	h.System = "macOS " + say("/usr/bin/sw_vers", "-productVersion")
	if _, t, ok := strings.Cut(say("/usr/sbin/sysctl", "-n", "kern.boottime"), "sec = "); ok {
		t, _, _ = strings.Cut(t, ",")
		n, _ := strconv.ParseInt(t, 10, 64)
		h.Up = time.Now().Unix() - n
	}
	if f := strings.Fields(strings.Trim(say("/usr/sbin/sysctl", "-n", "vm.loadavg"), "{} ")); len(f) > 0 {
		n, _ := strconv.ParseFloat(f[0], 64)
		h.Busy = int(min(n*100/float64(runtime.NumCPU()), 100))
	}
	all, _ := strconv.ParseInt(say("/usr/sbin/sysctl", "-n", "hw.memsize"), 10, 64)
	size, used := int64(0), int64(0)
	for _, m := range pages.FindAllStringSubmatch(say("/usr/bin/vm_stat"), -1) {
		n, _ := strconv.ParseInt(m[2], 10, 64)
		if strings.HasPrefix(m[1], "Mach") {
			size = n
		} else {
			used += n
		}
	}
	h.MemAll, h.Mem = all>>20, used*size>>20
}

func (s *system) disks() []Disk {
	var st syscall.Statfs_t
	if syscall.Statfs("/System/Volumes/Data", &st) != nil {
		return nil
	}
	b := int64(st.Bsize)
	return []Disk{{Name: "disk", State: "ok", Flash: true, Size: int64(st.Blocks) * b >> 20, Free: int64(st.Bavail) * b >> 20}}
}
