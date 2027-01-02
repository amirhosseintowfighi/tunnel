package dnsfo

import (
	"context"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"

	"lane/internal/config"
)

// Timeout is how long one check of the record may take.
func Timeout(c config.DNSCheck) time.Duration {
	if c.Timeout == 0 {
		return 5 * time.Second
	}
	return time.Duration(c.Timeout) * time.Second
}

// Port is the one that the check looks at.
func Port(c config.DNSCheck) int {
	switch {
	case c.Port != 0:
		return c.Port
	case c.Kind == "http":
		return 80
	}
	return 443
}

// Probe checks a target from here, once.
func Probe(ctx context.Context, target string, r config.DNSRecord) bool {
	c := r.Check
	ctx, cancel := context.WithTimeout(ctx, Timeout(c))
	defer cancel()
	switch c.Kind {
	case "", "tcp":
		var d net.Dialer
		n, err := d.DialContext(ctx, "tcp", net.JoinHostPort(target, fmt.Sprint(Port(c))))
		if err != nil {
			return false
		}
		n.Close()
		return true
	case "http", "https":
		return httpProbe(ctx, target, r)
	case "icmp":
		return Echo(ctx, target)
	}
	return false
}

// httpProbe asks the target itself, whatever the name points at now. The
// certificate must be good for the name.
func httpProbe(ctx context.Context, target string, r config.DNSRecord) bool {
	c, host := r.Check, r.Check.Host
	if host == "" {
		host = strings.TrimPrefix(r.Name, "*.")
	}
	var d net.Dialer
	tr := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return d.DialContext(ctx, "tcp", net.JoinHostPort(target, fmt.Sprint(Port(c))))
	}}
	defer tr.CloseIdleConnections()
	path := c.Path
	if path == "" {
		path = "/"
	}
	at := host
	if p := Port(c); c.Kind == "http" && p != 80 || c.Kind == "https" && p != 443 {
		at = fmt.Sprintf("%s:%d", host, p)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Kind+"://"+at+path, nil)
	if err != nil {
		return false
	}
	res, err := (&http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
	if err != nil {
		return false
	}
	io.CopyN(io.Discard, res.Body, 4096)
	res.Body.Close()
	if c.Status != 0 {
		return res.StatusCode == c.Status
	}
	return res.StatusCode >= 200 && res.StatusCode < 400
}

// Echo pings target once. It needs a raw socket.
func Echo(ctx context.Context, target string) bool {
	a, err := netip.ParseAddr(target)
	if err != nil {
		return false
	}
	network, local, proto := "ip4:icmp", "0.0.0.0", 1
	var ask, answer icmp.Type = ipv4.ICMPTypeEcho, ipv4.ICMPTypeEchoReply
	if a.Is6() {
		network, local, proto = "ip6:ipv6-icmp", "::", 58
		ask, answer = ipv6.ICMPTypeEchoRequest, ipv6.ICMPTypeEchoReply
	}
	c, err := icmp.ListenPacket(network, local)
	if err != nil {
		return false
	}
	defer c.Close()
	end, ok := ctx.Deadline()
	if !ok {
		end = time.Now().Add(5 * time.Second)
	}
	c.SetDeadline(end)
	defer context.AfterFunc(ctx, func() { c.Close() })()
	id, seq := os.Getpid()&0xffff, rand.IntN(1<<16)
	b, err := (&icmp.Message{Type: ask, Body: &icmp.Echo{ID: id, Seq: seq, Data: []byte("fastlane-dns")}}).Marshal(nil)
	if err != nil {
		return false
	}
	if _, err := c.WriteTo(b, &net.IPAddr{IP: a.AsSlice()}); err != nil {
		return false
	}
	buf := make([]byte, 1500)
	for {
		n, from, err := c.ReadFrom(buf)
		if err != nil {
			return false
		}
		if f, ok := from.(*net.IPAddr); !ok || !f.IP.Equal(a.AsSlice()) {
			continue
		}
		m, err := icmp.ParseMessage(proto, buf[:n])
		if err != nil || m.Type != answer {
			continue
		}
		if x, ok := m.Body.(*icmp.Echo); ok && x.ID == id && x.Seq == seq {
			return true
		}
	}
}
