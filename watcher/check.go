// SPDX-License-Identifier: GPL-2.0-only
package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// Check is one thing to look after. Exactly one of URL, TCP and Host is set.
type Check struct {
	Group string `json:"group"`
	Name  string `json:"name"`
	URL   string `json:"url,omitempty"`  // a web page
	TCP   string `json:"tcp,omitempty"`  // host:port that must accept a connection
	Host  string `json:"host,omitempty"` // host:port, a refusal counts as alive too

	Contains string `json:"contains,omitempty"` // text the page must have
	LandsOn  string `json:"lands_on,omitempty"` // for a forwarding address: where it must end
	Every    int    `json:"every,omitempty"`    // seconds between looks
	SlowMS   int    `json:"slow_ms,omitempty"`  // slower than this is worth a word
	CertDays int    `json:"cert_days,omitempty"`
}

// Result is the outcome of one look.
type Result struct {
	OK      bool
	Problem string        // plain words, empty when OK
	Took    time.Duration // until the whole answer was there
	CertEnd time.Time     // when the certificate of a web page ends
}

const (
	pageLimit   = 2 << 20
	pageTimeout = 20 * time.Second
	hostTimeout = 5 * time.Second
)

var client = &http.Client{
	Timeout: pageTimeout,
	Transport: &http.Transport{
		// A new connection every time, as a visitor would have
		DisableKeepAlives:   true,
		TLSHandshakeTimeout: 10 * time.Second,
		DialContext:         (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
		ForceAttemptHTTP2:   true,
	},
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		return nil
	},
}

func look(ctx context.Context, c *Check) Result {
	start := time.Now()
	var r Result
	switch {
	case c.URL != "":
		r = lookPage(ctx, c)
	case c.TCP != "":
		r = lookPort(ctx, c.TCP, false)
	default:
		r = lookPort(ctx, c.Host, true)
	}
	r.Took = time.Since(start)
	r.OK = r.Problem == ""
	return r
}

func lookPort(ctx context.Context, addr string, refusedIsAlive bool) Result {
	conn, err := (&net.Dialer{Timeout: hostTimeout}).DialContext(ctx, "tcp", addr)
	if err != nil {
		if refusedIsAlive && errors.Is(err, syscall.ECONNREFUSED) {
			return Result{}
		}
		return Result{Problem: explain(err)}
	}
	conn.Close()
	return Result{}
}

func lookPage(ctx context.Context, c *Check) Result {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return Result{Problem: "the address is not valid"}
	}
	req.Header.Set("User-Agent", "second-shift-watcher/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return Result{Problem: explain(err)}
	}
	defer resp.Body.Close()
	var r Result
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		r.CertEnd = resp.TLS.PeerCertificates[0].NotAfter
	}
	if end := resp.Request.URL.Hostname(); c.LandsOn != "" && end != c.LandsOn {
		r.Problem = "forwards to the wrong place"
		return r
	}
	if resp.StatusCode >= 400 {
		r.Problem = fmt.Sprintf("answers with error %d", resp.StatusCode)
		return r
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, pageLimit))
	switch {
	case err != nil:
		r.Problem = "stops in the middle of the page"
	case len(body) == 0:
		r.Problem = "sends an empty page"
	case c.Contains != "" && !strings.Contains(string(body), c.Contains):
		r.Problem = "the page is not the expected one"
	}
	return r
}

// explain turns a network error into words a person can use.
func explain(err error) string {
	var dns *net.DNSError
	var cert *tls.CertificateVerificationError
	var ue *url.Error
	switch {
	case errors.As(err, &cert):
		return "the security certificate is not valid"
	case errors.As(err, &dns):
		if dns.IsNotFound {
			return "the name does not exist"
		}
		return "the name cannot be looked up"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "refuses the connection"
	case errors.Is(err, syscall.EHOSTUNREACH), errors.Is(err, syscall.ENETUNREACH):
		return "cannot be reached"
	case errors.Is(err, context.DeadlineExceeded):
		return "does not answer"
	case errors.As(err, &ue) && ue.Timeout():
		return "does not answer"
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return "does not answer"
	}
	return "breaks off the connection"
}
