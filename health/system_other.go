// SPDX-License-Identifier: GPL-2.0-only
//go:build !linux && !darwin

package main

// Here it knows only what Unraid or somebody else has written down.
type system struct{}

func (*system) read(*Health) {}

func (*system) disks() []Disk { return nil }
