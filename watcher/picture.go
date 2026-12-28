// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// The letters: one grey picture and the place of each letter in it, made by
// tools/make-glyphs.swift from the font Inter (SIL Open Font License 1.1).
//
//go:embed glyphs.png
var glyphPicture []byte

//go:embed glyphs.json
var glyphPlaces []byte

// x, y, width, height, left, top, and the step to the next letter in 1/64
type glyph [7]int

type letters struct {
	picture *image.Alpha // how much of the colour each point gets
	styles  map[string]map[rune]glyph
}

var loadLetters = sync.OnceValues(func() (*letters, error) {
	p, err := png.Decode(bytes.NewReader(glyphPicture))
	if err != nil {
		return nil, err
	}
	g, ok := p.(*image.Gray)
	if !ok {
		return nil, fmt.Errorf("the letters are not a grey picture")
	}
	var places map[string]map[string]glyph
	if err := json.Unmarshal(glyphPlaces, &places); err != nil {
		return nil, err
	}
	l := &letters{&image.Alpha{Pix: g.Pix, Stride: g.Stride, Rect: g.Rect}, map[string]map[rune]glyph{}}
	for style, m := range places {
		l.styles[style] = map[rune]glyph{}
		for s, g := range m {
			r, _ := utf8.DecodeRuneInString(s)
			l.styles[style][r] = g
		}
	}
	return l, nil
})

const (
	pictureW = 1440
	pictureH = 2560
	margin   = 90
)

type canvas struct {
	*image.RGBA
	*letters
	dx, dy int
	dim    float64
}

func (c *canvas) shade(k color.RGBA) color.RGBA {
	f := func(v uint8) uint8 { return uint8(float64(v) * c.dim) }
	return color.RGBA{f(k.R), f(k.G), f(k.B), 255}
}

func (c *canvas) width(style, s string) int {
	n := 0
	for _, r := range s {
		n += c.glyph(style, r)[6]
	}
	return n / 64
}

func (c *canvas) glyph(style string, r rune) glyph {
	if g, ok := c.styles[style][r]; ok {
		return g
	}
	return c.styles[style]['?']
}

// text writes s with its left end at x and its foot at y. It returns the right end.
func (c *canvas) text(style string, x, y int, k color.RGBA, s string) int {
	src := image.NewUniform(c.shade(k))
	at := (x + c.dx) * 64
	for _, r := range s {
		g := c.glyph(style, r)
		p := image.Pt((at+32)/64+g[4], y+c.dy-g[5])
		draw.DrawMask(c.RGBA, image.Rectangle{Min: p, Max: p.Add(image.Pt(g[2], g[3]))}, src, image.Point{},
			c.picture, image.Pt(g[0], g[1]), draw.Over)
		at += g[6]
	}
	return at/64 - c.dx
}

func (c *canvas) right(style string, x, y int, k color.RGBA, s string) {
	c.text(style, x-c.width(style, s), y, k, s)
}

// cut shortens s until it is at most w wide.
func (c *canvas) cut(style, s string, w int) string {
	if c.width(style, s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && c.width(style, string(r)+"…") > w {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

type disc struct{ r float64 }

func (d disc) ColorModel() color.Model { return color.AlphaModel }
func (d disc) Bounds() image.Rectangle { n := int(d.r) + 2; return image.Rect(-n, -n, n, n) }
func (d disc) At(x, y int) color.Color {
	fx, fy := float64(x)+.5, float64(y)+.5
	// A soft edge one point wide
	e := (d.r*d.r-fx*fx-fy*fy)/(2*d.r) + .5
	return color.Alpha{uint8(255 * max(0, min(1, e)))}
}

func (c *canvas) dot(x, y int, r float64, k color.RGBA) {
	d := disc{r}
	b := d.Bounds()
	draw.DrawMask(c.RGBA, b.Add(image.Pt(x+c.dx, y+c.dy)), image.NewUniform(c.shade(k)), image.Point{}, d, b.Min, draw.Over)
}

var (
	white = color.RGBA{236, 239, 243, 255}
	grey  = color.RGBA{128, 137, 150, 255}
	line  = color.RGBA{34, 38, 44, 255}
	paint = map[string]color.RGBA{
		"ok": {62, 207, 142, 255}, "slow": {245, 183, 73, 255}, "cert": {245, 183, 73, 255},
		"down": {255, 99, 99, 255}, "new": {128, 137, 150, 255},
	}
)

// drawPicture makes the board for the phone's own screen. The background is
// black, which costs this kind of screen no power. Everything moves by a few
// points every minute, so that nothing burns in, and it is darker at night.
func drawPicture(img *image.RGBA, v View) error {
	l, err := loadLetters()
	if err != nil {
		return err
	}
	draw.Draw(img, img.Bounds(), image.Black, image.Point{}, draw.Src)
	m := v.At.Hour()*60 + v.At.Minute()
	c := &canvas{img, l, m%7*6 - 18, m/7%7*6 - 18, 1}
	if h := v.At.Hour(); h >= 22 || h < 7 {
		c.dim = .6
	}
	const left, end = margin, pictureW - margin

	c.text("small", left, 140, grey, v.Title)
	c.right("small", end, 140, grey, v.At.Format("Monday, January 2"))
	x := c.text("clock", left-18, 500, white, v.At.Format("3:04"))
	c.text("small", x+24, 500, grey, v.At.Format("PM"))
	c.text("head", left-4, 690, paint[v.State], c.cut("head", v.Summary, end-left))
	note := "Watching for " + v.Up
	if v.Notice != "" {
		note = v.Notice
	} else if len(v.Events) > 0 {
		e := v.Events[0]
		when := e.At.Format("3:04 PM")
		if v.At.Sub(e.At) > 20*time.Hour {
			when = e.At.Format("Jan 2")
		}
		note = when + "  " + e.Text
	}
	c.text("small", left, 772, grey, c.cut("small", note, end-left))

	// The checks in two columns. The rows get as much room as there is.
	const top, foot = 860, 2400
	rows := 0
	for _, g := range v.Groups {
		rows += (len(g.Rows) + 1) / 2
	}
	rowH := 84
	if rows > 0 {
		rowH = min(rowH, (foot-top-136*len(v.Groups))/rows)
	}
	y := top
	const gap, colW = 70, (end - left - 70) / 2
	for _, g := range v.Groups {
		if rowH < 44 {
			break // too many checks for this screen
		}
		r := image.Rect(left+c.dx, y+c.dy, end+c.dx, y+c.dy+2)
		draw.Draw(img, r, image.NewUniform(c.shade(line)), image.Point{}, draw.Src)
		y += 66
		c.text("small", left, y, grey, g.Name)
		y += 12
		half := (len(g.Rows) + 1) / 2
		// The whole name is worth more than the number: all get one, or none
		numbers := true
		for _, w := range g.Rows {
			if c.width("body", w.Name)+c.width("small", fmt.Sprintf("%d ms", w.MS))+24 > colW-44 {
				numbers = false
			}
		}
		for i, w := range g.Rows {
			cx := left + i/half*(colW+gap)
			cy := y + (i%half+1)*rowH
			k := paint[w.State]
			c.dot(cx+12, cy-17, 10, k)
			t, tk := fmt.Sprintf("%d ms", w.MS), grey
			room := colW - 44
			switch w.State {
			case "ok":
				if !numbers {
					t = ""
				}
			case "new":
				t = ""
			case "down":
				t, tk = "down", k
			case "cert":
				t, tk = "certificate", k
			default:
				tk = k
			}
			if t != "" {
				c.right("small", cx+colW, cy, tk, t)
				room -= c.width("small", t) + 24
			}
			name := white
			if w.State == "down" {
				name = k
			}
			c.text("body", cx+44, cy, name, c.cut("body", w.Name, room))
		}
		y += half*rowH + 56
	}

	x = left
	for i, f := range v.Device {
		s := f.Value
		switch f.Name {
		case "Battery":
			s = "Battery " + s
		case "Linux":
			s, _, _ = strings.Cut("Linux "+s, "-")
		}
		if i > 0 {
			s = "   ·   " + s
		}
		if x+c.width("small", s) > end {
			break
		}
		x = c.text("small", x, 2490, grey, s)
	}
	return nil
}
