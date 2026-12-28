// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"os"
	"syscall"
	"unsafe"
)

func screenSize(f *os.File) (cols, rows int) {
	var s struct{ rows, cols, x, y uint16 }
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&s)))
	if e != 0 || s.cols < 50 || s.rows < 20 {
		return 90, 80
	}
	return int(s.cols), int(s.rows)
}
