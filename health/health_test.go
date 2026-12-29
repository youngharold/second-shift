// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const sampleVar = `version="6.12.10"
NAME="Tower"
mdResync="0"
mdResyncPos="0"
mdResyncAction="check P"
mdState="STARTED"
`

const sampleDisks = `["parity"]
device="sdb"
rotational="1"
spundown="0"
temp="32"
numErrors="0"
color="green-on"
["parity2"]
device=""
temp="*"
color="grey-off"
["disk1"]
device="sdc"
rotational="1"
spundown="1"
temp="*"
numErrors="0"
color="green-blink"
fsStatus="Mounted"
fsSize="15623792588"
fsFree="492900492"
["disk2"]
device=""
temp="*"
numErrors="12"
color="red-off"
fsStatus="Mounted"
fsSize="7811939620"
fsFree="811939620"
["disk3"]
device=""
temp="*"
color="grey-off"
fsStatus="-"
["cache"]
device="nvme0n1"
rotational="0"
spundown="0"
temp="41"
numErrors="0"
color="yellow-on"
fsStatus="Mounted"
fsSize="976761560"
fsFree="336908708"
`

func tower(t *testing.T, v, d string) string {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "var.ini"), []byte(v), 0o600)
	os.WriteFile(filepath.Join(dir, "disks.ini"), []byte(d), 0o600)
	return dir
}

func TestUnraid(t *testing.T) {
	h := Health{}
	if err := unraid(tower(t, sampleVar, sampleDisks), &h); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(h)
	want := `{"name":"","system":"Unraid 6.12.10","busy":0,"array":"started","disks":[` +
		`{"name":"parity","state":"ok","heat":32},` +
		`{"name":"disk1","state":"ok","size":15257609,"free":481348,"asleep":true},` +
		`{"name":"disk2","state":"bad","size":7628847,"free":792909,"errors":12},` +
		`{"name":"cache","state":"care","size":953868,"free":329012,"heat":41,"flash":true}]}`
	if string(b) != want {
		t.Errorf("%s\nwant %s", b, want)
	}
	busy := strings.NewReplacer(`mdResync="0"`, `mdResync="1000"`, `mdResyncPos="0"`, `mdResyncPos="437"`)
	for action, want := range map[string]string{"check P": "checks its parity", "check": "reads all disks", "recon D5": "rebuilds a disk", "recon P": "builds its parity", "clear": "clears a new disk", "": "busy"} {
		h := Health{}
		err := unraid(tower(t, strings.Replace(busy.Replace(sampleVar), "check P", action, 1), sampleDisks), &h)
		if err != nil || h.Doing != want || h.Done != 43 {
			t.Errorf("%q: %q %d %v", action, h.Doing, h.Done, err)
		}
	}
	for _, v := range []string{"", "version=\"6\"\n"} { // caught while it was being written
		if err := unraid(tower(t, v, sampleDisks), &h); err == nil {
			t.Error("half a file is fine")
		}
	}
	if err := unraid(t.TempDir(), &h); err == nil {
		t.Error("no files are fine")
	}
}

func TestAsked(t *testing.T) {
	phone := netip.MustParseAddr("192.168.0.52")
	for _, c := range []struct {
		from, host string
		only       []netip.Addr
		want       bool
	}{
		{"192.168.0.52:999", "192.168.0.20:4246", nil, true},
		{"[::ffff:192.168.0.52]:999", "tower:4246", nil, true},
		{"192.168.0.52:999", "tower.local:4246", nil, true},
		{"[fe80::1%eth0]:999", "[fe80::2]:4246", nil, true},
		{"8.8.8.8:999", "192.168.0.20:4246", nil, false},
		{"192.168.0.52:999", "evil.example.com:4246", nil, false},
		{"192.168.0.52:999", "192.168.0.20", []netip.Addr{phone}, true},
		{"192.168.0.53:999", "192.168.0.20", []netip.Addr{phone}, false},
		{"127.0.0.1:999", "localhost", []netip.Addr{phone}, true},
		{"nonsense", "tower", nil, false},
	} {
		if got := asked(c.from, c.host, c.only); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}

func TestAnswer(t *testing.T) {
	s := &source{name: "Tower", dir: tower(t, sampleVar, sampleDisks)}
	h := httptest.NewServer(s.handler(nil))
	defer h.Close()
	for _, c := range []struct {
		method, path string
		want         int
	}{{"GET", "/health.json", 200}, {"POST", "/health.json", 405}, {"GET", "/", 404}, {"GET", "/../etc/passwd", 404}} {
		q, _ := http.NewRequest(c.method, h.URL+c.path, nil)
		r, err := http.DefaultClient.Do(q)
		if err != nil {
			t.Fatal(err)
		}
		var got Health
		json.NewDecoder(r.Body).Decode(&got)
		if r.Body.Close(); r.StatusCode != c.want || c.want == 200 && (got.Name != "Tower" || len(got.Disks) != 4) {
			t.Errorf("%+v: %d %+v", c, r.StatusCode, got)
		}
	}
	s.dir, s.at = t.TempDir(), time.Time{}
	r, _ := http.Get(h.URL + "/health.json")
	b, _ := io.ReadAll(r.Body)
	if r.Body.Close(); r.StatusCode != 503 || string(b) != "the state of the array cannot be read\n" {
		t.Error(r.StatusCode, string(b))
	}
}

// At the start of an Unraid server this can be there before its files are
func TestLater(t *testing.T) {
	old := unraidDir
	defer func() { unraidDir = old }()
	unraidDir = t.TempDir()
	s := &source{name: "Tower"}
	if b, err := s.answer(); err != nil || strings.Contains(string(b), "array") {
		t.Errorf("%s %v", b, err)
	}
	unraidDir, s.at = tower(t, sampleVar, sampleDisks), time.Time{}
	if b, err := s.answer(); err != nil || !strings.Contains(string(b), `"array":"started"`) {
		t.Errorf("%s %v", b, err)
	}
}

func TestUnraidTroubles(t *testing.T) {
	for _, c := range []struct{ v, d, array, state string }{
		{sampleVar + "fsState=\"Started\"\n", sampleDisks, "started", "ok"},
		{sampleVar + "fsState=\"Stopped\"\n", sampleDisks, "stopped", "ok"},
		{strings.Replace(sampleVar, "STARTED", "STOPPED", 1) + "fsState=\"Stopped\"\n", sampleDisks, "stopped", "ok"},
		{strings.Replace(sampleVar, "STARTED", "ERROR:TOO_MANY_MISSING_DISKS", 1) + "fsState=\"Stopped\"\n", sampleDisks, "error:too_many_missing_disks", "ok"},
		{sampleVar, strings.Replace(sampleDisks, "Mounted", "Unmountable: Wrong or no file system", 1), "started", "closed"},
	} {
		h := Health{}
		if err := unraid(tower(t, c.v, c.d), &h); err != nil || h.Array != c.array || h.Disks[1].Name != "disk1" || h.Disks[1].State != c.state {
			t.Errorf("%q %+v %v, want %s %s", h.Array, h.Disks[1], err, c.array, c.state)
		}
	}
}
