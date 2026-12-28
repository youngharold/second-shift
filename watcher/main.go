// SPDX-License-Identifier: GPL-2.0-only

// watcher looks after websites and machines from a place outside of them.
//
//	watcher -config FILE [-screen /dev/tty1] [-notify FILE] [-set-clock]
//	watcher -config FILE -once      look at everything once and print it
//
// It takes no orders over the network. Its page is read only and answers
// private addresses only. The -notify file holds one web address (a Discord
// webhook or an ntfy topic) that gets a message when something changes.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net"
	"os"
	"sync"
	"time"
	_ "time/tzdata"
)

// Config is the file given with -config.
type Config struct {
	Title    string   `json:"title"`
	Zone     string   `json:"zone"`   // time zone for people, such as Europe/Berlin
	Listen   string   `json:"listen"` // address of the status page, empty for none
	Anchors  []string `json:"anchors"`
	NTP      []string `json:"ntp"`
	CertDays int      `json:"cert_days"`
	Checks   []Check  `json:"checks"`
}

func readConfig(file string) (*Config, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	c := &Config{Title: "Watcher", Zone: "UTC", CertDays: 10,
		Anchors: []string{"1.1.1.1:443", "8.8.8.8:443", "9.9.9.9:443"},
		NTP:     []string{"time.cloudflare.com", "time.google.com", "pool.ntp.org"}}
	d := json.NewDecoder(f)
	d.DisallowUnknownFields()
	if err := d.Decode(c); err != nil {
		return nil, err
	}
	if len(c.Checks) == 0 || len(c.Anchors) == 0 {
		return nil, fmt.Errorf("no checks or no anchors")
	}
	for i := range c.Checks {
		k := &c.Checks[i]
		set := 0
		for _, s := range []string{k.URL, k.TCP, k.Host} {
			if s != "" {
				set++
			}
		}
		if k.Name == "" || set != 1 {
			return nil, fmt.Errorf("check %d needs a name and exactly one of url, tcp, host", i+1)
		}
		if k.Every < 10 {
			k.Every = 300
			if k.URL == "" {
				k.Every = 60
			}
		}
		if k.CertDays == 0 {
			k.CertDays = c.CertDays
		}
	}
	return c, nil
}

// online is true when at least one well-known address answers.
func online(ctx context.Context, anchors []string) bool {
	ctx, stop := context.WithTimeout(ctx, hostTimeout)
	defer stop()
	got := make(chan bool, len(anchors))
	for _, a := range anchors {
		go func() { got <- lookPort(ctx, a, true).Problem == "" }()
	}
	for range anchors {
		if <-got {
			return true
		}
	}
	return false
}

func watch(ctx context.Context, b *Board, it *Item, anchors []string, slots chan struct{}) {
	wait := time.Duration(rand.Int64N(int64(min(it.Every, 20)))+1) * time.Second
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		if b.isOffline() {
			wait = 10 * time.Second
			continue
		}
		slots <- struct{}{}
		r := look(ctx, &it.Check)
		<-slots
		// A failure only counts when our own connection is fine
		if !r.OK && !online(ctx, anchors) {
			b.setOnline(false)
			wait = 10 * time.Second
			continue
		}
		wait = b.note(it, r)
	}
}

func main() {
	log.SetFlags(0)
	file := flag.String("config", "", "configuration file")
	screen := flag.String("screen", "", "text screen to show the board on")
	notify := flag.String("notify", "", "file with the web address for messages")
	clock := flag.Bool("set-clock", false, "set the system clock from time servers")
	once := flag.Bool("once", false, "look at everything once and print it")
	flag.Parse()
	conf, err := readConfig(*file)
	if err != nil {
		log.Fatal("configuration: ", err)
	}
	zone, err := time.LoadLocation(conf.Zone)
	if err != nil {
		log.Fatal(err)
	}
	time.Local = zone
	ctx := context.Background()

	if *once {
		lookOnce(ctx, conf)
		return
	}
	for !online(ctx, conf.Anchors) {
		log.Print("waiting for a connection")
		time.Sleep(5 * time.Second)
	}
	if *clock {
		// Certificates cannot be checked with a wrong clock, so this comes first
		for {
			d, err := clockError(ctx, conf.NTP)
			if err == nil {
				err = setClock(d)
			}
			if err == nil {
				log.Printf("clock set, it was off by %v", d.Round(time.Millisecond))
				break
			}
			log.Print("clock: ", err)
			time.Sleep(10 * time.Second)
		}
		go func() {
			for range time.Tick(6 * time.Hour) {
				if d, err := clockError(ctx, conf.NTP); err == nil && d.Abs() < time.Minute {
					setClock(d)
				}
			}
		}()
	}

	tell := newTeller(*notify, conf.Title)
	b := newBoard(conf.Title, conf.Checks, tell.add, time.Now)
	go tell.run(ctx)
	slots := make(chan struct{}, 4)
	for _, it := range b.items {
		go watch(ctx, b, it, conf.Anchors, slots)
	}
	go func() {
		for ; ; time.Sleep(20 * time.Second) {
			// Two misses, so that a single lost packet is not an outage
			ok := online(ctx, conf.Anchors)
			if !ok {
				time.Sleep(3 * time.Second)
				ok = online(ctx, conf.Anchors)
			}
			b.setOnline(ok)
		}
	}()
	if *screen != "" {
		go b.showOn(*screen)
	}
	if conf.Listen == "" {
		select {}
	}
	log.Fatal(b.serve(conf.Listen))
}

func lookOnce(ctx context.Context, conf *Config) {
	res := make([]Result, len(conf.Checks))
	slots := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i := range conf.Checks {
		wg.Go(func() {
			slots <- struct{}{}
			res[i] = look(ctx, &conf.Checks[i])
			<-slots
		})
	}
	wg.Wait()
	bad := 0
	for i, r := range res {
		what := "ok"
		if !r.OK {
			what = r.Problem
			bad++
		}
		cert := ""
		if !r.CertEnd.IsZero() {
			cert = fmt.Sprintf(", certificate until %s", r.CertEnd.Format("Jan 2, 2006"))
		}
		fmt.Printf("%-28s %5d ms  %s%s\n", conf.Checks[i].Name, r.Took.Milliseconds(), what, cert)
	}
	fmt.Printf("%d looked at, %d with a problem\n", len(res), bad)
}

func private(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if i := net.ParseIP(host); i != nil {
		return i.IsPrivate() || i.IsLoopback() || i.IsLinkLocalUnicast()
	}
	return false
}
