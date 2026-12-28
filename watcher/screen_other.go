// SPDX-License-Identifier: GPL-2.0-only

//go:build !linux

package main

import "os"

func screenSize(*os.File) (cols, rows int) { return 90, 80 }
