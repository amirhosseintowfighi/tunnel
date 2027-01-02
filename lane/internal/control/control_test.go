package control

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"testing"

	"lane/internal/dgram"
)

func identity(t *testing.T) (tls.Certificate, string) {
	c, k, pin, err := dgram.CertPEM("cdn-x")
	if err != nil {
		t.Fatal(err)
	}
	crt, err := tls.X509KeyPair(c, k)
	if err != nil {
		t.Fatal(err)
	}
	return crt, pin
}

type in struct{ N int }

// server answers one request after another and records what reached the handler.
func server(t *testing.T, to, pin string, got *[]string, wrap func(net.Conn) net.Conn) string {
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
			if wrap != nil {
				c = wrap(c)
			}
			io.ReadFull(c, make([]byte, 2))
			Serve(c, to, func(p string) bool { return p == pin }, func(p, op string, raw json.RawMessage) (any, error) {
				var x in
				if err := json.Unmarshal(raw, &x); err != nil || op != "add" {
					return nil, errors.New("not known")
				}
				*got = append(*got, op)
				return in{x.N + 1}, nil
			})
			c.Close()
		}
	}()
	return l.Addr().String()
}

func TestCall(t *testing.T) {
	crt, pin := identity(t)
	other, _ := identity(t)
	var got []string
	a := server(t, "127.0.0.1", pin, &got, nil)
	ctx := context.Background()
	var out in
	if err := Call(ctx, a, crt, "add", in{1}, &out); err != nil || out.N != 2 {
		t.Fatal(out, err)
	}
	bad := func(name, want string, err error) {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	bad("another key", "unknown entry", Call(ctx, a, other, "add", in{1}, &out))
	// the right certificate, which is no secret, without its key
	stolen := tls.Certificate{Certificate: crt.Certificate, PrivateKey: other.PrivateKey}
	bad("stolen certificate", "bad signature", Call(ctx, a, stolen, "add", in{1}, &out))
	bad("unknown request", "not known", Call(ctx, a, crt, "sh -c id", in{1}, &out))
	bad("too long", "too long", Call(ctx, a, crt, "add", strings.Repeat("x", maxMsg), &out))
	bad("for another tunnel", "a request for", Call(ctx, server(t, "10.77.9.1", pin, &got, nil), crt, "add", in{1}, &out))
	if len(got) != 1 {
		t.Errorf("reached the handler: %v", got)
	}
}

type tee struct {
	net.Conn
	w io.Writer
}

func (t tee) Read(b []byte) (int, error) { n, err := t.Conn.Read(b); t.w.Write(b[:n]); return n, err }

// A request that was seen on the wire does nothing the second time.
func TestReplay(t *testing.T) {
	crt, pin := identity(t)
	var got []string
	var seen strings.Builder
	a := server(t, "127.0.0.1", pin, &got, func(c net.Conn) net.Conn { return tee{c, &seen} })
	if err := Call(context.Background(), a, crt, "add", in{1}, &in{}); err != nil {
		t.Fatal(err)
	}
	c, err := net.Dial("tcp", a)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	io.WriteString(c, seen.String())
	io.ReadFull(c, make([]byte, nonceLen))
	var r response
	if err := readMsg(c, &r); err != nil || r.Err != "bad signature" || len(got) != 1 {
		t.Errorf("%+v %v, handled %d", r, err, len(got))
	}
}

func TestOldExit(t *testing.T) {
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	defer l.Close()
	go func() {
		c, _ := l.Accept()
		io.ReadFull(c, make([]byte, 2))
		c.Close()
	}()
	crt, _ := identity(t)
	if err := Call(context.Background(), l.Addr().String(), crt, "add", in{}, &in{}); !errors.Is(err, ErrOld) {
		t.Error(err)
	}
}

func FuzzVerify(f *testing.F) {
	f.Add([]byte(`{"cert":"AAAA","sig":"AAAA","body":{"op":"x"}}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		var q request
		if json.Unmarshal(b, &q) != nil {
			return
		}
		if _, _, err := verify(q, make([]byte, nonceLen), "x", func(string) bool { return true }); err == nil {
			t.Fatal("accepted")
		}
	})
}

// A stream goes on after the answer, in both directions, and is refused like any
// other request.
func TestStream(t *testing.T) {
	crt, pin := identity(t)
	other, _ := identity(t)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			io.ReadFull(c, make([]byte, 2))
			Serve(c, "127.0.0.1", func(p string) bool { return p == pin }, func(string, string, json.RawMessage) (any, error) {
				return Stream(func(c net.Conn) { io.Copy(c, c) }), nil
			})
			c.Close()
		}
	}()
	ctx, cancel := context.WithCancel(context.Background())
	c, err := Open(ctx, l.Addr().String(), crt, "x", struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	cancel() // only the opening depends on it
	for range 3 {
		c.Write([]byte("hello"))
		b := make([]byte, 5)
		if _, err := io.ReadFull(c, b); err != nil || string(b) != "hello" {
			t.Fatal(string(b), err)
		}
	}
	c.Close()
	if _, err := Open(context.Background(), l.Addr().String(), other, "x", struct{}{}); err == nil {
		t.Error("another key was accepted")
	}
}
