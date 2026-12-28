// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"testing"
	"time"
)

func sampleView(sites, broken int, at time.Time) View {
	v := View{Title: "Second Shift", State: "ok", At: at, Up: "3 days", Summary: fmt.Sprintf("All %d work", sites+7),
		Groups: []Group{{Name: "At home"}, {Name: "Websites"}},
		Device: []Fact{{"Linux", "7.4.0-second-shift"}, {"Speed", "384 MHz"}, {"Hottest part", "43 °C"}, {"Battery", "100 %, 33 °C"}}}
	for i, n := range []string{"Router", "Workshop computer", "Media server", "Backup server", "Printer", "Door camera", "twentytwo-letters-.com"} {
		v.Groups[0].Rows = append(v.Groups[0].Rows, Row{Name: n, State: "ok", MS: int64(7 + 3*i)})
	}
	for i := range sites {
		r := Row{Name: fmt.Sprintf("site-%d.example.com", i+1), State: "ok", MS: int64(120 + 37*i%400)}
		if i%9 == 4 {
			r.Name = "a-rather-long-name-for-a-website.example.com"
		}
		if i < broken {
			r.State, r.Text = []string{"down", "slow", "cert"}[i%3], "no answer"
		}
		v.Groups[1].Rows = append(v.Groups[1].Rows, r)
	}
	if broken > 0 {
		v.State, v.Summary = "down", fmt.Sprintf("%d of %d have a problem", broken, sites+7)
		v.Events = []Event{{At: at.Add(-3 * time.Minute), Text: "site-1.example.com: no answer in time, looked at three times in a row"}}
	}
	return v
}

// Nothing may be drawn outside of the margins, whatever the names, the number
// of checks and the minute are. WATCHER_PICTURE=file keeps one picture.
func TestPicture(t *testing.T) {
	day := time.Date(2026, 12, 28, 10, 8, 0, 0, time.UTC)
	img := image.NewRGBA(image.Rect(0, 0, pictureW, pictureH))
	for i, c := range []struct{ sites, broken int }{{30, 0}, {30, 3}, {3, 1}, {0, 0}, {60, 60}, {400, 0}} {
		for _, at := range []time.Time{day, day.Add(41 * time.Minute), day.Add(13 * time.Hour)} {
			if err := drawPicture(img, sampleView(c.sites, c.broken, at)); err != nil {
				t.Fatal(err)
			}
			lit := 0
			for y := range pictureH {
				for x := range pictureW {
					p := img.RGBAAt(x, y)
					if p.R|p.G|p.B == 0 {
						continue
					}
					lit++
					if x < 50 || x >= pictureW-50 || y < 40 || y >= pictureH-30 {
						t.Fatalf("%d sites at %v: drawn at %d,%d", c.sites, at, x, y)
					}
				}
			}
			if lit < 10000 {
				t.Errorf("%d sites: almost nothing drawn", c.sites)
			}
		}
		if f := os.Getenv("WATCHER_PICTURE"); f != "" {
			drawPicture(img, sampleView(c.sites, c.broken, day))
			o, err := os.Create(fmt.Sprintf("%s-%d.png", f, i))
			if err != nil {
				t.Fatal(err)
			}
			png.Encode(o, img)
			o.Close()
		}
	}
}

// The picture for the front page of the project: WATCHER_SAMPLE=file.png
func TestSample(t *testing.T) {
	f := os.Getenv("WATCHER_SAMPLE")
	if f == "" {
		t.Skip("no WATCHER_SAMPLE")
	}
	v := sampleView(0, 0, time.Date(2026, 12, 28, 10, 8, 0, 0, time.UTC))
	v.Groups[0].Rows = v.Groups[0].Rows[:6]
	for i, n := range []string{"example.com", "www.example.com", "shop.example.com", "blog.example.com", "docs.example.com",
		"status.example.com", "example.org", "www.example.org", "news.example.org", "photos.example.org", "mail.example.org",
		"example.net", "games.example.net", "maps.example.net", "music.example.net", "api.example.net"} {
		v.Groups[1].Rows = append(v.Groups[1].Rows, Row{Name: n, State: "ok", MS: int64(90 + 31*i)})
	}
	v.Groups[1].Rows[3].State = "down"
	v.State, v.Summary = "down", "1 of 22 has a problem"
	v.Events = []Event{{At: v.At.Add(-3 * time.Minute), Bad: true, Text: "blog.example.com: answers with error 502"}}
	img := image.NewRGBA(image.Rect(0, 0, pictureW, pictureH))
	if err := drawPicture(img, v); err != nil {
		t.Fatal(err)
	}
	o, err := os.Create(f)
	if err != nil {
		t.Fatal(err)
	}
	defer o.Close()
	if err := png.Encode(o, img); err != nil {
		t.Fatal(err)
	}
}

func BenchmarkPicture(b *testing.B) {
	img := image.NewRGBA(image.Rect(0, 0, pictureW, pictureH))
	v := sampleView(30, 0, time.Date(2026, 12, 28, 10, 8, 0, 0, time.UTC))
	for b.Loop() {
		drawPicture(img, v)
	}
}
