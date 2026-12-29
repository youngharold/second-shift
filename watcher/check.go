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

// Check is one thing to look after. Exactly one of URL, TCP, Host and Server is set.
type Check struct {
	Group string `json:"group"`
	Name  string `json:"name"`
	URL   string `json:"url,omitempty"`  // a web page
	TCP   string `json:"tcp,omitempty"`  // host:port that must accept a connection
	Host  string `json:"host,omitempty"` // host:port, a refusal counts as alive too

	Server string `json:"server,omitempty"` // host:port of a server that runs ../health

	Contains string `json:"contains,omitempty"` // text the page must have
	LandsOn  string `json:"lands_on,omitempty"` // for a forwarding address: where it must end
	Every    int    `json:"every,omitempty"`    // seconds between looks
	SlowMS   int    `json:"slow_ms,omitempty"`  // slower than this is worth a word
	CertDays int    `json:"cert_days,omitempty"`
	Home     bool   `json:"home,omitempty"` // at home, although the name does not show it
}

// Result is the outcome of one look.
type Result struct {
	OK      bool
	Problem string        // plain words, empty when OK
	NoName  bool          // the name could not be looked up
	Took    time.Duration // until the whole answer was there
	CertEnd time.Time     // when the certificate of a web page ends
	Health  *Health       // what a server says about itself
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
		DialContext:         (&net.Dialer{Timeout: 10 * time.Second, ControlContext: keepOut}).DialContext,
		ForceAttemptHTTP2:   true,
	},
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		// The certificate of a forwarding address must not run out either
		if v, ok := r.Context().Value(visitKey{}).(*visit); ok && r.Response != nil {
			v.certificate(r.Response.TLS)
		}
		return nil
	},
}

// visit is what one look at a page knows and collects on the way.
type visit struct {
	home bool
	end  time.Time // the first certificate to run out
}

type visitKey struct{}

func (v *visit) certificate(c *tls.ConnectionState) {
	if c == nil || len(c.PeerCertificates) == 0 {
		return
	}
	if e := c.PeerCertificates[0].NotAfter; v.end.IsZero() || e.Before(v.end) {
		v.end = e
	}
}

var errInside = errors.New("leads to an address inside the home")

// keepOut stops a website from sending the watcher to machines at home.
func keepOut(ctx context.Context, _, addr string, _ syscall.RawConn) error {
	v, ok := ctx.Value(visitKey{}).(*visit)
	if ok && !v.home && !public(addr) {
		return errInside
	}
	return nil
}

var shared = net.IPNet{IP: net.IPv4(100, 64, 0, 0).To4(), Mask: net.CIDRMask(10, 32)}

func public(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	host, _, _ = strings.Cut(host, "%")
	ip := net.ParseIP(host)
	return ip != nil && ip.IsGlobalUnicast() && !ip.IsPrivate() && !shared.Contains(ip)
}

// atHome tells the machines at home from the rest of the world.
func (c *Check) atHome() bool {
	if c.Home || c.Server != "" {
		return true
	}
	host := c.TCP + c.Host
	if c.URL != "" {
		u, err := url.Parse(c.URL)
		if err != nil {
			return false
		}
		host = u.Host
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if net.ParseIP(host) != nil {
		return !public(net.JoinHostPort(host, "0"))
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	for _, end := range []string{".local", ".lan", ".home", ".home.arpa", ".internal"} {
		if strings.HasSuffix(host, end) {
			return true
		}
	}
	return !strings.Contains(host, ".")
}

// needsNames is true when a name server is needed to get there.
func (c *Check) needsNames() bool {
	host := c.TCP + c.Host + c.Server
	if c.URL != "" {
		if u, err := url.Parse(c.URL); err == nil {
			host = u.Host
		}
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return net.ParseIP(strings.Trim(host, "[]")) == nil
}

func look(ctx context.Context, c *Check) Result {
	start := time.Now()
	var r Result
	switch {
	case c.URL != "":
		r = lookPage(ctx, c)
	case c.TCP != "":
		r = lookPort(ctx, c.TCP, false)
	case c.Server != "":
		r = lookServer(ctx, c)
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
		return failure(err)
	}
	conn.Close()
	return Result{}
}

func failure(err error) Result {
	var dns *net.DNSError
	return Result{Problem: explain(err), NoName: errors.As(err, &dns) && !dns.IsNotFound}
}

func lookPage(ctx context.Context, c *Check) Result {
	v := &visit{home: c.atHome()}
	ctx = context.WithValue(ctx, visitKey{}, v)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return Result{Problem: "the address is not valid"}
	}
	req.Header.Set("User-Agent", "second-shift-watcher/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return failure(err)
	}
	defer resp.Body.Close()
	var r Result
	v.certificate(resp.TLS)
	r.CertEnd = v.end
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
	case errors.Is(err, errInside):
		return errInside.Error()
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
