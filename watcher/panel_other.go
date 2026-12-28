// SPDX-License-Identifier: GPL-2.0-only

//go:build !linux

package main

import "errors"

type panel struct{}

func openPanel(string, string) (*panel, error) { return nil, errors.New("no such screen here") }
func (*panel) show(View) error                 { return nil }
func (*panel) close()                          {}
