package panel

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sort"
	"sync"
	"time"

	"lane/internal/speed"
)

/* ---------------------------------------------------------------- route to Telegram */

// tgNet is an http.RoundTripper that reaches Telegram directly or through a tunnel.
type tgNet struct {
	m      *Manager
	direct *http.Transport
	tunnel *http.Transport

	mu        sync.Mutex
	tunnelTil time.Time // auto: keep using the tunnel until then
	via       string    // what worked last: "direct" or "tunnel:EXIT"
	viaExit   string
}

func newTGNet(m *Manager) *tgNet {
	n := &tgNet{m: m}
	d := &net.Dialer{Timeout: 7 * time.Second}
	n.direct = &http.Transport{Proxy: http.ProxyFromEnvironment, DialContext: d.DialContext, TLSHandshakeTimeout: 8 * time.Second, IdleConnTimeout: 60 * time.Second}
	n.tunnel = &http.Transport{DialContext: n.dialTunnel, TLSHandshakeTimeout: 10 * time.Second, IdleConnTimeout: 60 * time.Second}
	return n
}

func (n *tgNet) dialTunnel(ctx context.Context, network, addr string) (net.Conn, error) {
	if addr != speed.TelegramAPI {
		return nil, errors.New("the tunnel route only reaches the Telegram API")
	}
	peers, rtt := n.m.exitPeers()
	names := make([]string, 0, len(peers))
	for e := range peers {
		names = append(names, e)
	}
	sort.Slice(names, func(i, j int) bool { return rtt[names[i]] < rtt[names[j]] })
	err := errors.New("no exit has a working tunnel")
	for _, e := range names {
		var c net.Conn
		if c, err = speed.DialTelegram(ctx, peers[e]); err == nil {
			n.mu.Lock()
			n.viaExit = e
			n.mu.Unlock()
			return c, nil
		}
	}
	return nil, err
}

func (n *tgNet) route() string {
	if t := n.m.Client().Panel; t != nil && t.Telegram != nil && t.Telegram.Route != "" {
		return t.Telegram.Route
	}
	return "auto"
}

func (n *tgNet) used(via string) {
	n.mu.Lock()
	if via == "tunnel" {
		via += ":" + n.viaExit
	}
	n.via = via
	n.mu.Unlock()
}

// Via says how Telegram was reached last.
func (n *tgNet) Via() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.via
}

func again(r *http.Request) *http.Request {
	r2 := r.Clone(r.Context())
	if r.GetBody != nil {
		r2.Body, _ = r.GetBody()
	}
	return r2
}

func (n *tgNet) RoundTrip(r *http.Request) (*http.Response, error) {
	switch n.route() {
	case "direct":
		res, err := n.direct.RoundTrip(r)
		if err == nil {
			n.used("direct")
		}
		return res, err
	case "tunnel":
		res, err := n.tunnel.RoundTrip(r)
		if err == nil {
			n.used("tunnel")
		}
		return res, err
	}
	n.mu.Lock()
	tunnelFirst := time.Now().Before(n.tunnelTil)
	n.mu.Unlock()
	if tunnelFirst {
		if res, err := n.tunnel.RoundTrip(again(r)); err == nil {
			n.used("tunnel")
			return res, nil
		}
	}
	res, err := n.direct.RoundTrip(again(r))
	if err == nil {
		n.used("direct")
		n.mu.Lock()
		n.tunnelTil = time.Time{}
		n.mu.Unlock()
		return res, nil
	}
	if r.Context().Err() != nil {
		return nil, err
	}
	res, terr := n.tunnel.RoundTrip(again(r))
	if terr != nil {
		return nil, fmt.Errorf("direct: %v; through a tunnel: %v", err, terr)
	}
	n.used("tunnel")
	n.mu.Lock()
	n.tunnelTil = time.Now().Add(10 * time.Minute)
	n.mu.Unlock()
	return res, nil
}
