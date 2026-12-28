// SPDX-License-Identifier: GPL-2.0-only

//go:build !linux

package main

import (
	"errors"
	"time"
)

func setClock(time.Duration) error { return errors.New("only on Linux") }
