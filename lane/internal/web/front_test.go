package web

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"
)

// Whatever a stranger sends, it never reaches the program behind the door; what
// the other server's program sends arrives as it was, but for its own headers.
func FuzzFront(f *testing.F) {
	f.Add([]byte("GET /~!frp HTTP/1.1\r\nHost: x\r\n\r\n"), []byte("body"))
	f.Add([]byte("GET / HTTP/1.1\r\nCookie: sid=1.2\r\n\r\n"), []byte("\r\n\r\n"))
	f.Add([]byte("\r\n\r\n"), []byte(""))
	f.Add([]byte("A B C D\r\nCookie: sid=\r\n\r\n"), []byte{0})
	fr := Front{Host: "www.example.com", Secret: []byte("secret"), Program: "/~!frp"}
	accept := func(b []byte) (net.Conn, error) {
		a, z := net.Pipe()
		a.SetDeadline(time.Now().Add(5 * time.Second))
		go func() { a.Write(b); a.Close() }()
		go io.Copy(io.Discard, a)
		return fr.Accept(z)
	}
	f.Fuzz(func(t *testing.T, head, rest []byte) {
		if c, err := accept(append(head, rest...)); err == nil || c != nil {
			t.Fatalf("a stranger got in with %q", head)
		}
		req := "GET /~!frp HTTP/1.1\r\nHost: 127.0.0.1\r\nUpgrade: websocket\r\n\r\n"
		var wire bytes.Buffer
		out := &frontOut{Conn: into{w: &wire}, f: fr}
		for _, b := range [][]byte{[]byte(req[:7]), []byte(req[7:]), rest} {
			if n, err := out.Write(b); err != nil || n != len(b) {
				t.Fatal(n, err)
			}
		}
		if bytes.Contains(wire.Bytes()[:wire.Len()-len(rest)], []byte("frp")) {
			t.Fatalf("frp's name is on the wire: %q", wire.Bytes())
		}
		c, err := accept(wire.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		got, _ := io.ReadAll(c)
		if !bytes.HasPrefix(got, []byte("GET /~!frp HTTP/1.1\r\n")) || !bytes.HasSuffix(got, append([]byte("\r\n\r\n"), rest...)) {
			t.Fatalf("%q", got)
		}
	})
}

type into struct {
	net.Conn
	w io.Writer
}

func (i into) Write(b []byte) (int, error) { return i.w.Write(b) }
