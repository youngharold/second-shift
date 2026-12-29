// SPDX-License-Identifier: GPL-2.0-only

// watcher looks after websites and machines from a place outside of them.
//
//	watcher -config FILE [-screen /dev/tty1] [-notify FILE] [-set-clock] [-dir FOLDER] [-keep FILE]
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
	Names    []string `json:"names"` // well-known names, to see whether the name server works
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
		Names:   []string{"cloudflare.com", "google.com"},
		NTP:     []string{"time.cloudflare.com", "time.google.com", "pool.ntp.org"}}
	d := json.NewDecoder(f)
	d.DisallowUnknownFields()
	if err := d.Decode(c); err != nil {
		return nil, err
	}
	if len(c.Checks) == 0 || len(c.Anchors) == 0 || len(c.Names) == 0 {
		return nil, fmt.Errorf("no checks, anchors or names")
	}
	for i := range c.Checks {
		k := &c.Checks[i]
		set := 0
		for _, s := range []string{k.URL, k.TCP, k.Host, k.Server} {
			if s != "" {
				set++
			}
		}
		if k.Name == "" || set != 1 {
			return nil, fmt.Errorf("check %d needs a name and exactly one of url, tcp, host, server", i+1)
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

func main() {
	log.SetFlags(0)
	file := flag.String("config", "", "configuration file")
	screen := flag.String("screen", "", "text screen to show the board on")
	notify := flag.String("notify", "", "file with the web address for messages")
	clock := flag.Bool("set-clock", false, "set the system clock from time servers")
	dir := flag.String("dir", "", "folder for the small notes that the rest of the phone reads")
	keep := flag.String("keep", "", "file for what it should still know after a restart")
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
	tell := newTeller(*notify, conf.Title)
	b := newBoard(conf.Title, conf.Checks, tell.add, time.Now)
	b.notice = tell.trouble
	var s sensors
	go s.run()
	b.facts = s.facts
	if *dir != "" {
		if err := os.MkdirAll(*dir, 0o755); err != nil {
			log.Fatal(err)
		}
	}
	w := &Watcher{Board: b, conf: conf, tell: tell, dir: *dir, keep: *keep, slots: make(chan struct{}, 4)}
	// People can see the board from the first moment on
	if *screen != "" {
		go b.showOn(*screen)
	}
	go w.goodbye(ctx)
	go w.start(ctx, *clock)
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
