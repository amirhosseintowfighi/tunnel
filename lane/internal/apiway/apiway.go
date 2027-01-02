// Package apiway reaches the API of a DNS provider when the entry's own internet
// does not let it through: the connection then goes inside the tunnel to an exit,
// which passes on the bytes.
//
// TLS is between the entry and the provider, so the exit sees neither the token
// nor what is asked. And the exit connects to the few names below and nowhere
// else, for requests signed with the key of an invite: it is no open proxy.
package apiway

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"time"

	"lane/internal/control"
)

// Op is the name of the request to the exit.
const Op = "dns-api"

// Hosts are the names an exit connects to, on port 443.
var Hosts = []string{"api.cloudflare.com", "napi.arvancloud.ir"}

// Ask is the request.
type Ask struct {
	Host string `json:"host"`
}

const (
	maxLife  = time.Minute
	maxBytes = 8 << 20 // each way
	maxOpen  = 4       // of one entry
)

var open struct {
	sync.Mutex
	n map[string]int
}

// Serve is the exit's side.
func Serve(ctx context.Context, pin string, in json.RawMessage) (any, error) {
	var q Ask
	if err := json.Unmarshal(in, &q); err != nil || !slices.Contains(Hosts, q.Host) {
		return nil, errors.New("this host is not allowed")
	}
	if !take(pin) {
		return nil, errors.New("too many connections to the DNS provider at once")
	}
	ok := false
	defer func() {
		if !ok {
			give(pin)
		}
	}()
	dctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	d := net.Dialer{}
	c, err := d.DialContext(dctx, "tcp", net.JoinHostPort(q.Host, "443"))
	if err != nil {
		return nil, fmt.Errorf("%s cannot be reached from here", q.Host)
	}
	if a, err := netip.ParseAddrPort(c.RemoteAddr().String()); err != nil || !outside(a.Addr().Unmap()) {
		c.Close()
		return nil, fmt.Errorf("%s has an internal address here", q.Host)
	}
	ok = true
	return control.Stream(func(e net.Conn) {
		defer give(pin)
		defer context.AfterFunc(ctx, func() { c.Close(); e.Close() })()
		pass(c, e)
	}), nil
}

func take(pin string) bool {
	open.Lock()
	defer open.Unlock()
	if open.n == nil {
		open.n = map[string]int{}
	}
	if open.n[pin] >= maxOpen {
		return false
	}
	open.n[pin]++
	return true
}

func give(pin string) {
	open.Lock()
	defer open.Unlock()
	if open.n[pin]--; open.n[pin] <= 0 {
		delete(open.n, pin)
	}
}

// outside: a resolver that lies must not lead into the exit's own network.
var outside = func(a netip.Addr) bool {
	return a.IsGlobalUnicast() && !a.IsPrivate()
}

func pass(a, b net.Conn) {
	end := time.Now().Add(maxLife)
	a.SetDeadline(end)
	b.SetDeadline(end)
	var wg sync.WaitGroup
	one := func(dst, src net.Conn) {
		defer wg.Done()
		io.Copy(dst, io.LimitReader(src, maxBytes))
		if t, ok := dst.(*net.TCPConn); ok {
			t.CloseWrite()
		} else {
			dst.Close()
		}
	}
	wg.Add(2)
	go one(a, b)
	go one(b, a)
	wg.Wait()
	a.Close()
}

// Way is an exit that can be asked now.
type Way struct {
	Exit string
	Dial func(ctx context.Context, host string) (net.Conn, error)
}

// Transport sends requests straight and, if no answer comes back that way,
// through the exits. What worked is used first for a while.
type Transport struct {
	Ways func() []Way
	Try  time.Duration // for one way, default 10 s

	mu     sync.Mutex
	good   string // "" = straight
	until  time.Time
	direct *http.Transport
	tls    *tls.Config // tests: who vouches for the far end
}

const keepWay = 30 * time.Minute

// Last is the exit that the last answer came through, "" if it came straight.
func (t *Transport) Last() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.good
}

func (t *Transport) RoundTrip(r *http.Request) (*http.Response, error) {
	var body []byte
	if r.Body != nil {
		var err error
		body, err = io.ReadAll(r.Body)
		r.Body.Close()
		if err != nil {
			return nil, err
		}
	}
	type way struct {
		name string
		rt   *http.Transport
	}
	t.mu.Lock()
	if t.direct == nil {
		t.direct = &http.Transport{Proxy: http.ProxyFromEnvironment, TLSHandshakeTimeout: 8 * time.Second, IdleConnTimeout: 20 * time.Second}
	}
	ways := []way{{"", t.direct}}
	for _, w := range t.Ways() {
		// dialled anew each time: the tunnel address of an exit changes
		ways = append(ways, way{w.Exit, &http.Transport{DisableKeepAlives: true, TLSHandshakeTimeout: 8 * time.Second, TLSClientConfig: t.tls,
			DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
				host, port, _ := net.SplitHostPort(addr)
				if port != "443" || !slices.Contains(Hosts, host) {
					return nil, errors.New("not through an exit")
				}
				return w.Dial(ctx, host)
			}}})
	}
	if time.Now().Before(t.until) {
		if i := slices.IndexFunc(ways, func(w way) bool { return w.name == t.good }); i > 0 {
			w := ways[i]
			ways = slices.Insert(slices.Delete(ways, i, i+1), 0, w)
		}
	}
	t.mu.Unlock()
	try := t.Try
	if try == 0 {
		try = 10 * time.Second
	}
	var errs []error
	for _, w := range ways {
		// the time is for the headers; the body may take as long as the caller allows
		ctx, cancel := context.WithCancel(r.Context())
		timer := time.AfterFunc(try, cancel)
		q := r.Clone(ctx)
		if body != nil {
			q.Body = io.NopCloser(bytes.NewReader(body))
		}
		res, err := w.rt.RoundTrip(q)
		if err == nil && timer.Stop() {
			res.Body = &closer{res.Body, cancel}
			t.mu.Lock()
			if t.good != w.name || time.Now().After(t.until) {
				t.good, t.until = w.name, time.Now().Add(keepWay) // then the straight way gets another chance
			}
			t.mu.Unlock()
			return res, nil
		}
		if err == nil {
			res.Body.Close()
			err = context.DeadlineExceeded
		}
		cancel()
		if r.Context().Err() != nil {
			return nil, r.Context().Err()
		}
		if errors.Is(err, context.Canceled) {
			err = errors.New("no answer in time")
		}
		if w.name != "" {
			err = fmt.Errorf("through exit %s: %w", w.name, err)
		}
		errs = append(errs, err)
	}
	if len(errs) > 1 {
		return nil, fmt.Errorf("%w (%w)", errs[0], errs[1])
	}
	return nil, errs[0]
}

type closer struct {
	io.ReadCloser
	cancel func()
}

func (c *closer) Close() error { defer c.cancel(); return c.ReadCloser.Close() }
