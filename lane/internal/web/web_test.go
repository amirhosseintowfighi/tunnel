package web

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

type dev struct{ in, out chan []byte }

func (d *dev) Read(p []byte) (int, error) {
	b, ok := <-d.in
	if !ok {
		return 0, net.ErrClosed
	}
	return copy(p, b), nil
}
func (d *dev) Write(p []byte) (int, error) { d.out <- append([]byte(nil), p...); return len(p), nil }
func (d *dev) Close() error                { return nil }
func nd() *dev                             { return &dev{make(chan []byte, 8), make(chan []byte, 8)} }

func start(t *testing.T) (addr, pin string, sd *dev, cancel func()) {
	cert, pin, _ := NewCert("www.example.com")
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	sd = nd()
	ctx, c := context.WithCancel(context.Background())
	go Serve(ctx, l, cert, []byte("s3cret"), sd, quiet)
	return l.Addr().String(), pin, sd, c
}

func TestTunnelAndPin(t *testing.T) {
	addr, pin, sd, cancel := start(t)
	defer cancel()
	cd := nd()
	go Dial(context.Background(), addr, "www.example.com", pin, []byte("s3cret"), cd, quiet)
	pkt := []byte{0x45, 0, 0, 24, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}
	cd.in <- pkt
	select {
	case g := <-sd.out:
		if string(g) != string(pkt) {
			t.Fatal("mismatch")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no packet")
	}
	sd.in <- pkt
	select {
	case <-cd.out:
	case <-time.After(5 * time.Second):
		t.Fatal("no reverse packet")
	}
	// wrong pin must fail the handshake
	if _, _, err := dialOne(context.Background(), addr, "www.example.com", strings.Repeat("0", 64), []byte("s3cret")); err == nil {
		t.Fatal("pin mismatch accepted")
	}
}

func TestProbeGetsDecoy(t *testing.T) {
	addr, _, _, cancel := start(t)
	defer cancel()
	c, err := tls.Dial("tcp", addr, &tls.Config{InsecureSkipVerify: true, ServerName: "www.example.com"})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.Write([]byte("GET " + Path + " HTTP/1.1\r\nHost: x\r\nCookie: sid=1.deadbeef\r\n\r\n"))
	b, _ := io.ReadAll(c)
	if !strings.Contains(string(b), "Welcome to nginx") {
		t.Fatalf("probe did not get decoy: %q", b)
	}
}

// quiet: sessions may still log when the test is over
func quiet(string, ...any) {}
