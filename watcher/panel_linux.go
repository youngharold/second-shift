// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"os"
	"syscall"
	"unsafe"
)

// panel is the phone's own screen, used as a picture instead of as text.
type panel struct {
	f    *os.File
	tty  *os.File
	step int // bytes from one line to the next
	img  *image.RGBA
	buf  []byte
}

func control(f *os.File, req, arg uintptr) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), req, arg); e != 0 {
		return e
	}
	return nil
}

// openPanel fails when there is no such screen. The caller then writes text.
func openPanel(dev, tty string) (*panel, error) {
	f, err := os.OpenFile(dev, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	const varInfo, fixInfo, setMode, graphics = 0x4600, 0x4602, 0x4B3A, 1
	v, x := make([]byte, 160), make([]byte, 80)
	if err = control(f, varInfo, uintptr(unsafe.Pointer(&v[0]))); err == nil {
		err = control(f, fixInfo, uintptr(unsafe.Pointer(&x[0])))
	}
	w, h, bits := binary.LittleEndian.Uint32(v), binary.LittleEndian.Uint32(v[4:]), binary.LittleEndian.Uint32(v[24:])
	red, blue := binary.LittleEndian.Uint32(v[32:]), binary.LittleEndian.Uint32(v[56:])
	step := int(binary.LittleEndian.Uint32(x[48:]))
	if err == nil && (w != pictureW || h != pictureH || bits != 32 || red != 16 || blue != 0 || step < 4*pictureW) {
		err = fmt.Errorf("a screen of %dx%d with %d bits is not what the picture is made for", w, h, bits)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	p := &panel{f: f, step: step, img: image.NewRGBA(image.Rect(0, 0, pictureW, pictureH)), buf: make([]byte, step*pictureH)}
	// From now on the kernel's own messages stay out of the picture
	if p.tty, err = os.OpenFile(tty, os.O_RDWR|syscall.O_NOCTTY, 0); err == nil {
		control(p.tty, setMode, graphics)
	}
	return p, nil
}

func (p *panel) show(v View) error {
	if err := drawPicture(p.img, v); err != nil {
		return err
	}
	for y := range pictureH {
		from, to := p.img.Pix[y*p.img.Stride:], p.buf[y*p.step:]
		for x := 0; x < 4*pictureW; x += 4 {
			to[x], to[x+1], to[x+2], to[x+3] = from[x+2], from[x+1], from[x], 255
		}
	}
	_, err := p.f.WriteAt(p.buf, 0)
	return err
}

func (p *panel) close() {
	const setMode, text = 0x4B3A, 0
	if p.tty != nil {
		control(p.tty, setMode, text)
		p.tty.Close()
	}
	p.f.Close()
}
