// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestLinux(t *testing.T) {
	root := t.TempDir()
	put := func(name, text string) {
		os.MkdirAll(filepath.Join(root, filepath.Dir(name)), 0o755)
		os.WriteFile(filepath.Join(root, name), []byte(text), 0o644)
	}
	put("/proc/uptime", "7384.21 1000.0\n")
	put("/proc/sys/kernel/osrelease", "6.1.0\n")
	put("/etc/os-release", "ID=x\nPRETTY_NAME=\"Some Linux 1\"\n")
	put("/proc/stat", "cpu  100 0 100 800 0 0 0 0 0 0\ncpu0 1 1 1 1\n")
	put("/proc/meminfo", "MemTotal:       2048000 kB\nMemFree: 1 kB\nMemAvailable:    1024000 kB\n")
	put("/sys/class/hwmon/hwmon0/name", "nvme\n")
	put("/sys/class/hwmon/hwmon0/temp1_input", "91000\n")
	put("/sys/class/hwmon/hwmon1/name", "coretemp\n")
	put("/sys/class/hwmon/hwmon1/temp1_input", "41000\n")
	put("/sys/class/hwmon/hwmon1/temp2_input", "52500\n")
	put("/mnt/my disk/x", "")
	put("/etc/hosts", "")
	put("/mnt/films/x", "")
	put("/srv/films/x", "")
	put("/proc/self/mountinfo", "22 1 0:20 / /proc rw - proc proc rw\n"+
		"23 1 8:1 / /mnt/my\\040disk rw,noatime shared:1 - ext4 /dev/sda1 ro,errors=remount-ro\n24 1 8:1 / /mnt rw - ext4 /dev/sda1 rw\n"+
		"25 1 8:17 /a /mnt/films ro,relatime - ext4 /dev/sdb1 rw\n26 1 8:33 / /srv/films rw - xfs /dev/sdc1 rw\n"+
		"27 1 8:49 /h /etc/hosts rw - ext4 /dev/sdd1 rw\n28 1 7:0 / /mnt ro - squashfs /dev/loop0 ro\n29 1 0:44 / /srv rw - fuse /dev/fuse rw\nnonsense - x\n\n")
	s := system{root: root}
	h := Health{}
	s.read(&h)
	if h.Busy != 0 {
		t.Error("nobody can know that yet", h.Busy)
	}
	put("/proc/stat", "cpu  200 0 150 850 0 0 0 0 0 0\n")
	s.read(&h)
	if h.Up != 7384 || h.System != "Some Linux 1" || h.Busy != 75 || h.MemAll != 2000 || h.Mem != 1000 || h.Heat != 52 {
		t.Errorf("%+v", h)
	}
	d := s.disks()
	if len(d) != 3 || d[0].Name != "my disk" || d[0].State != "care" || d[0].Size == 0 {
		t.Fatalf("%+v", d)
	}
	// A folder that a container may only read is no fault
	if d[1].Name != "mnt/films" || d[1].State != "ok" || d[2].Name != "srv/films" || d[2].State != "ok" {
		t.Errorf("%+v", d)
	}
	for options, want := range map[string]string{"rw,emergency_ro": "care", "ro,relatime": "care", "rw,errors=remount-ro": "ok", "rw,shutdown": "bad", "rw,emergency_ro,shutdown": "bad"} {
		put("/proc/self/mountinfo", "25 1 8:17 / /mnt/films rw,relatime - ext4 /dev/sdb1 "+options+"\n")
		s.names = nil
		if d := s.disks(); len(d) != 1 || d[0].Name != "films" || d[0].State != want {
			t.Errorf("%s: %+v", options, d)
		}
	}
	h, s = Health{}, system{root: t.TempDir()} // nothing is there
	if s.read(&h); len(s.disks()) != 0 {
		t.Error(s.disks())
	}
}

func TestName(t *testing.T) {
	for _, steps := range [][][2]string{ // one after the other, and the names stay
		{{"/", "/"}, {"/ /boot /boot/efi", "/ boot efi"}, {"/srv/films", "films"}, {"/mnt/films /srv/films", "mnt/films films"}, {"/films /srv/films", "/films films"}, {"/mnt/films", "mnt/films"}, {"", ""}},
		{{"/mnt/one/data /mnt/two/data", "one/data two/data"}, {"/mnt/two/data", "two/data"}},
		{{"/mnt/two/data /mnt/one/data", "two/data one/data"}},
		{{"/media/a/backup", "backup"}, {"/media/b/backup", "b/backup"}, {"/media/a/backup /media/b/backup", "backup b/backup"}},
		{{"/a/x/music /b/x/music /music2", "a/x/music b/x/music music2"}},
		{{"/films /srv/films", "/films srv/films"}},
	} {
		s := &system{}
		for _, c := range steps {
			places := strings.Fields(c[0])
			all := make([]Disk, len(places))
			s.name(all, places)
			var got []string
			for _, d := range all {
				got = append(got, d.Name)
			}
			if s := strings.Join(got, " "); s != c[1] {
				t.Errorf("%s: %s, want %s", c[0], s, c[1])
			}
		}
	}
	s := &system{}
	for i := range 1000 {
		s.name(make([]Disk, 1), []string{"/media/" + strconv.Itoa(i)})
	}
	if len(s.names) > 301 {
		t.Error(len(s.names))
	}
}

// A disk that hangs keeps one look, and nobody who asks
func TestHang(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "proc"), 0o755)
	pipe := filepath.Join(root, "proc/uptime")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Skip(err)
	}
	s := &source{name: "Tower", sys: system{root: root}}
	before := runtime.NumGoroutine()
	var all sync.WaitGroup
	for range 20 {
		all.Go(func() {
			if b, err := s.answer(); err == nil {
				t.Errorf("%s", b)
			}
		})
	}
	all.Wait()
	if n := runtime.NumGoroutine() - before; n > 2 {
		t.Error(n, "are still waiting")
	}
	os.WriteFile(pipe, []byte("5.0 1.0\n"), 0o600) // it comes back
	os.Remove(pipe)
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if b, err := s.answer(); err == nil && len(b) > 10 {
			break
		} else if time.Now().After(end) {
			t.Fatal(err)
		}
	}
}
