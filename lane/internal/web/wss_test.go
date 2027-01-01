package web

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/websocket"
)

func startWSS(t *testing.T) (WSS, string, *dev) {
	cert, pin, _ := NewCert("www.example.com")
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := WSS{SNI: "www.example.com", Host: "live.example.com", Path: "/live/feed", Pin: pin, Secret: []byte("s3cret")}
	d := nd()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go s.Serve(ctx, l, cert, d, quiet)
	return s, l.Addr().String(), d
}

func passes(t *testing.T, from, to *dev, size int) {
	t.Helper()
	p := make([]byte, size)
	rand.Read(p)
	p[0] = 0x45
	from.in <- p
	select {
	case g := <-to.out:
		if string(g) != string(p) {
			t.Fatalf("%d bytes came out as %d other ones", len(p), len(g))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no packet")
	}
}

func TestWSSTunnel(t *testing.T) {
	s, addr, sd := startWSS(t)
	ctx, cancel := context.WithCancel(context.Background())
	cd := nd()
	go s.Dial(ctx, addr, cd, quiet)
	for _, n := range []int{20, 21, 1200, 1500} {
		passes(t, cd, sd, n)
		passes(t, sd, cd, n)
	}
	cancel() // and a client that comes back is served
	time.Sleep(50 * time.Millisecond)
	again := nd()
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	go s.Dial(ctx, addr, again, quiet)
	passes(t, again, sd, 700)
}

func TestWSSWrongClient(t *testing.T) {
	s, addr, _ := startWSS(t)
	if w, err := s.dial(t.Context(), addr); err != nil {
		t.Fatal(err)
	} else {
		w.Close()
	}
	for name, f := range map[string]func(*WSS){
		"pin":    func(s *WSS) { s.Pin = strings.Repeat("0", 64) },
		"no pin": func(s *WSS) { s.Pin = "" },
		"secret": func(s *WSS) { s.Secret = []byte("other") },
		"path":   func(s *WSS) { s.Path = "/live" },
	} {
		x := s
		f(&x)
		_, err := x.dial(t.Context(), addr)
		want := "showed its site"
		if strings.Contains(name, "pin") {
			want = "pin mismatch"
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func ask(t *testing.T, addr, req string) *http.Response {
	t.Helper()
	c, err := tls.Dial("tcp", addr, &tls.Config{InsecureSkipVerify: true, ServerName: "www.example.com"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	c.SetDeadline(time.Now().Add(5 * time.Second))
	io.WriteString(c, req)
	method, _, _ := strings.Cut(req, " ")
	r, err := http.ReadResponse(bufio.NewReader(c), &http.Request{Method: method})
	if err != nil {
		t.Fatalf("%.80q: %v", req, err)
	}
	return r
}

func TestWSSStrangers(t *testing.T) {
	s, addr, _ := startWSS(t)
	now := time.Now().Unix()
	key := "Sec-WebSocket-Key: " + base64.StdEncoding.EncodeToString(make([]byte, 16)) + "\r\n"
	const up = "Connection: keep-alive, Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\n"
	cookie := "Cookie: a=b; sid=" + token(s.Secret, now) + "\r\n"
	get := func(path string, h ...string) string {
		return "GET " + path + " HTTP/1.1\r\nHost: x\r\n" + strings.Join(h, "") + "\r\n"
	}
	if r := ask(t, addr, get(s.Path, up, key, cookie)); r.StatusCode != 101 || r.Header.Get("Sec-WebSocket-Extensions") != "" {
		t.Fatal("the right request:", r.Status)
	}
	for name, c := range map[string]struct {
		req  string
		code int
		body string
	}{
		"front page":         {get("/"), 200, "Welcome to nginx!"},
		"HEAD":               {"HEAD / HTTP/1.1\r\nHost: x\r\n\r\n", 200, ""},
		"another path":       {get("/admin"), 404, "404 Not Found"},
		"POST":               {"POST / HTTP/1.1\r\nHost: x\r\nContent-Length: 0\r\n\r\n", 405, "405 Not Allowed"},
		"no HTTP":            {"\x16\x03\x01 what\r\n\r\n", 400, "400 Bad Request"},
		"endless head":       {"GET / HTTP/1.1\r\nA: " + strings.Repeat("a", maxHead), 400, "400 Bad Request"},
		"no cookie":          {get(s.Path, up, key), 404, "404"},
		"a forged cookie":    {get(s.Path, up, key, fmt.Sprintf("Cookie: sid=%d.%032d\r\n", now, 0)), 404, "404"},
		"an old cookie":      {get(s.Path, up, key, "Cookie: sid="+token(s.Secret, now-300)+"\r\n"), 404, "404"},
		"cookie, wrong path": {get("/live/fee", up, key, cookie), 404, "404"},
		"no upgrade":         {get(s.Path, key, cookie), 404, "404"},
		"an old version":     {get(s.Path, strings.Replace(up, "13", "8", 1), key, cookie), 404, "404"},
		"a short key":        {get(s.Path, up, "Sec-WebSocket-Key: YQ==\r\n", cookie), 404, "404"},
	} {
		r := ask(t, addr, c.req)
		b, err := io.ReadAll(r.Body)
		if r.StatusCode != c.code || !strings.Contains(string(b), c.body) || err != nil || r.Header.Get("Server") != "nginx" || r.Header.Get("Date") == "" {
			t.Errorf("%s: %s %q %v", name, r.Status, b, err)
		}
		if strings.Contains(strings.ToLower(string(b)+fmt.Sprint(r.Header)), "websocket") {
			t.Errorf("%s: it gives WebSocket away", name)
		}
	}
	c, err := tls.Dial("tcp", addr, &tls.Config{InsecureSkipVerify: true, MaxVersion: tls.VersionTLS12})
	if err == nil {
		c.Close()
		t.Error("TLS 1.2 was accepted")
	}
}

// Another implementation of WebSocket understands both sides.
func TestWSSInterop(t *testing.T) {
	s, addr, sd := startWSS(t)
	pkt := append([]byte{0x45}, make([]byte, 299)...)
	cfg, _ := websocket.NewConfig("wss://"+addr+s.Path, "https://x")
	cfg.TlsConfig = &tls.Config{InsecureSkipVerify: true}
	cfg.Header.Set("Cookie", "sid="+token(s.Secret, time.Now().Unix()))
	c, err := websocket.DialConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	c.PayloadType = websocket.BinaryFrame
	c.Write(frame(nil, pkt))
	if g := <-sd.out; string(g) != string(pkt) {
		t.Error("their client, our server: mismatch")
	}
	c.Close()

	h := httptest.NewUnstartedServer(websocket.Handler(func(c *websocket.Conn) {
		c.PayloadType = websocket.BinaryFrame
		io.Copy(c, c)
	}))
	cert, pin, _ := NewCert("www.example.com")
	h.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	h.StartTLS()
	defer h.Close()
	s.Pin = pin
	w, err := s.dial(t.Context(), h.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	in := make([]byte, 200<<10)
	rand.Read(in)
	go w.Write(in)
	got := make([]byte, len(in))
	w.SetReadDeadline(time.Now().Add(10 * time.Second))
	if _, err := io.ReadFull(w, got); err != nil || string(got) != string(in) {
		t.Error("our client, their server:", err)
	}
}

// Bytes per second of one connection, without the network.
func BenchmarkWS(b *testing.B) {
	a, z := net.Pipe()
	w, r := newWS(a, nil, true), newWS(z, bufio.NewReaderSize(z, 32<<10), false)
	p := make([]byte, 32<<10)
	b.SetBytes(int64(len(p)))
	go func() {
		for range b.N {
			w.Write(p)
		}
	}()
	got := make([]byte, len(p))
	for range b.N {
		io.ReadFull(r, got)
	}
}
