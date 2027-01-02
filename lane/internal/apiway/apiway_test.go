package apiway

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"lane/internal/control"
	"lane/internal/dgram"
)

// exit runs the exit's side of the requests; the API is at the address of ts.
func exit(t *testing.T, serve func(pin string, in json.RawMessage) (any, error)) func(ctx context.Context, host string) (net.Conn, error) {
	c, k, pin, err := dgram.CertPEM("cdn-x")
	if err != nil {
		t.Fatal(err)
	}
	crt, _ := tls.X509KeyPair(c, k)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				io.ReadFull(c, make([]byte, 2))
				control.Serve(c, "127.0.0.1", func(p string) bool { return p == pin }, func(pin, op string, in json.RawMessage) (any, error) {
					if op != Op {
						return nil, control.ErrUnknown
					}
					return serve(pin, in)
				})
			}()
		}
	}()
	return func(ctx context.Context, host string) (net.Conn, error) {
		return control.Open(ctx, l.Addr().String(), crt, Op, Ask{host})
	}
}

func TestServeRefuses(t *testing.T) {
	for _, q := range []string{`{"host":"example.com"}`, `{"host":"127.0.0.1"}`, `{"host":"api.cloudflare.com:80"}`, `{}`, `[`} {
		if _, err := Serve(context.Background(), "p", json.RawMessage(q)); err == nil || !strings.Contains(err.Error(), "not allowed") {
			t.Errorf("%s: %v", q, err)
		}
	}
	for a, want := range map[string]bool{"104.19.1.1": true, "10.0.0.1": false, "127.0.0.1": false, "169.254.169.254": false, "192.168.1.1": false, "fd00::1": false, "::1": false, "2606:4700::1": true} {
		if outside(netip.MustParseAddr(a)) != want {
			t.Error(a)
		}
	}
	for range maxOpen {
		if !take("x") {
			t.Fatal("too early")
		}
	}
	if take("x") || !take("y") {
		t.Error("the limit is not one of each entry")
	}
	for range maxOpen {
		give("x")
	}
	give("y")
	if len(open.n) != 0 {
		t.Error(open.n)
	}
}

// The straight way is closed: the request goes through the exit, whole, once,
// and with TLS to the far end. Then the exit is used first.
func TestThroughExit(t *testing.T) {
	var mu sync.Mutex
	var got []string
	api := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		got = append(got, r.Method+" "+r.Host+" "+r.Header.Get("Authorization")+" "+string(b))
		mu.Unlock()
		io.WriteString(w, strings.Repeat("x", 100000))
	}))
	api.StartTLS()
	defer api.Close()
	var seen []byte // what the exit could read
	dials := 0
	ex := exit(t, func(pin string, in json.RawMessage) (any, error) {
		var q Ask
		if json.Unmarshal(in, &q) != nil || q.Host != Hosts[0] {
			return nil, errors.New("this host is not allowed")
		}
		c, err := net.Dial("tcp", api.Listener.Addr().String())
		if err != nil {
			return nil, err
		}
		mu.Lock()
		dials++
		mu.Unlock()
		return control.Stream(func(e net.Conn) { pass(c, spy{e, &mu, &seen}) }), nil
	})
	straight := 0
	tr := &Transport{Try: 3 * time.Second, Ways: func() []Way {
		return []Way{{"old", func(context.Context, string) (net.Conn, error) { return nil, control.ErrUnknown }}, {"de", ex}}
	}}
	tr.tls = api.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	tr.tls.ServerName = "example.com" // of the test certificate
	tr.direct = &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) {
		mu.Lock()
		defer mu.Unlock()
		straight++
		return nil, errors.New("blocked")
	}}
	cl := &http.Client{Transport: tr}
	for range 3 {
		req, _ := http.NewRequest("PUT", "https://"+Hosts[0]+"/x", strings.NewReader("the body"))
		req.Header.Set("Authorization", "Bearer secret-token")
		res, err := cl.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(res.Body)
		res.Body.Close()
		if len(b) != 100000 || err != nil {
			t.Fatal(len(b), err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 3 || got[0] != "PUT "+Hosts[0]+" Bearer secret-token the body" || straight != 1 || dials != 3 || tr.Last() != "de" {
		t.Error(got, straight, dials, tr.Last())
	}
	if len(seen) == 0 || strings.Contains(string(seen), "secret-token") {
		t.Error("the exit can read the token")
	}
}

type spy struct {
	net.Conn
	mu   *sync.Mutex
	seen *[]byte
}

func (s spy) Read(p []byte) (int, error) {
	n, err := s.Conn.Read(p)
	s.mu.Lock()
	*s.seen = append(*s.seen, p[:n]...)
	s.mu.Unlock()
	return n, err
}

// An exit is asked for the names of the list only, a hanging way ends in time,
// and an answer that says no is an answer.
func TestTransportLimits(t *testing.T) {
	var n atomic.Int32
	tr := &Transport{Try: 200 * time.Millisecond, Ways: func() []Way {
		return []Way{{"de", func(ctx context.Context, _ string) (net.Conn, error) { n.Add(1); <-ctx.Done(); return nil, ctx.Err() }}}
	}}
	dead, _ := net.Listen("tcp", "127.0.0.1:0")
	dead.Close()
	_, err := (&http.Client{Transport: tr}).Get("http://" + dead.Addr().String() + "/")
	if err == nil || n.Load() != 0 || !strings.Contains(err.Error(), "not through an exit") {
		t.Error(err, n.Load())
	}
	tr.direct = &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) { <-ctx.Done(); return nil, ctx.Err() }}
	at := time.Now()
	_, err = (&http.Client{Transport: tr}).Get("https://" + Hosts[1] + "/")
	if d := time.Since(at); err == nil || n.Load() != 1 || d > 2*time.Second || !strings.Contains(err.Error(), "through exit de") {
		t.Error(err, n.Load(), d)
	}
	ts := httptest.NewServer(http.NotFoundHandler())
	defer ts.Close()
	tr = &Transport{Ways: tr.Ways}
	res, err := (&http.Client{Transport: tr}).Get(ts.URL)
	if err != nil || res.StatusCode != 404 || n.Load() != 1 || tr.Last() != "" {
		t.Error(res, err, n.Load())
	}
}
