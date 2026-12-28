// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"syscall"
	"time"
)

func setClock(d time.Duration) error {
	t := syscall.NsecToTimeval(time.Now().Add(d).UnixNano())
	return syscall.Settimeofday(&t)
}
