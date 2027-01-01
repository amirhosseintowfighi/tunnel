package web

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

// raw is one frame, as wrong as wanted. The key is part of head.
func raw(b0, b1 byte, rest ...[]byte) []byte {
	return append([]byte{b0, b1}, bytes.Join(rest, nil)...)
}

func reader(b []byte, client bool) (*wsConn, *bytes.Buffer) {
	var out bytes.Buffer
	return newWS(outConn{w: &out}, bufio.NewReader(bytes.NewReader(b)), client), &out
}

type outConn struct {
	net.Conn
	w io.Writer
}

func (o outConn) Write(p []byte) (int, error)      { return o.w.Write(p) }
func (o outConn) SetWriteDeadline(time.Time) error { return nil }

func TestFrameSizes(t *testing.T) {
	for _, n := range []int{1, 125, 126, 127, 65535, 65536, 65537, 3*wsWrite + 5} {
		for _, client := range []bool{true, false} {
			in := make([]byte, n)
			for i := range in {
				in[i] = byte(i * 7)
			}
			w, out := reader(nil, client)
			if k, err := w.Write(in); k != n || err != nil {
				t.Fatal(k, err)
			}
			if client && n > 16 && bytes.Contains(out.Bytes(), in[:16]) {
				t.Error("the client did not mask")
			}
			r, _ := reader(out.Bytes(), !client)
			r.br = bufio.NewReader(&chunks{out.Bytes(), 7}) // cut up anywhere
			got, err := io.ReadAll(r)
			if err != nil || !bytes.Equal(got, in) {
				t.Errorf("%d bytes, client %v: got %d, %v", n, client, len(got), err)
			}
		}
	}
}

func TestFragmentsAndControl(t *testing.T) {
	b := bytes.Join([][]byte{
		raw(opBinary, 2, []byte("ab")),
		raw(0x80|opPing, 3, []byte("hey")), // between the pieces of a message
		raw(opMore, 0),
		raw(0x80|opPong, 0),
		raw(0x80|opMore, 1, []byte("c")),
		raw(0x80|opBinary, 1, []byte("d")),
		raw(0x80|opClose, 2, []byte{3, 232}),
		raw(0x80|opBinary, 1, []byte("x")), // nothing counts after the close
	}, nil)
	a, z := net.Pipe()
	defer a.Close()
	w := newWS(z, bufio.NewReader(bytes.NewReader(b)), true)
	sent := make(chan []byte, 1)
	go func() {
		srv := newWS(a, bufio.NewReader(a), false)
		var ops []byte
		var h [6]byte
		for len(ops) < 1 {
			if _, err := io.ReadFull(a, h[:]); err != nil {
				break
			}
			p := make([]byte, h[1]&0x7f)
			io.ReadFull(srv.br, p)
			mask(p, [4]byte(h[2:]), 0)
			ops = append(append(ops, h[0]), p...)
		}
		io.Copy(io.Discard, a)
		sent <- ops
	}()
	one := make([]byte, 1)
	got := ""
	for range 3 {
		if _, err := io.ReadFull(w, one); err != nil {
			t.Fatal(err)
		}
		got += string(one)
	}
	time.Sleep(50 * time.Millisecond) // the pong goes out on its own
	rest, err := io.ReadAll(w)
	if got += string(rest); got != "abcd" || err != nil {
		t.Errorf("%q %v", got, err)
	}
	w.Close()
	if ops := <-sent; !bytes.Equal(ops, append([]byte{0x80 | opPong}, "hey"...)) {
		t.Errorf("answered %q", ops)
	}
}

func TestBadFrames(t *testing.T) {
	long := func(n uint64) []byte { return binary.BigEndian.AppendUint64(nil, n) }
	many := raw(opBinary, 127, long(100<<10), make([]byte, 100<<10))
	for range 11 {
		many = append(many, raw(opMore, 127, long(100<<10), make([]byte, 100<<10))...)
	}
	for name, c := range map[string]struct {
		b    []byte
		code uint16
	}{
		"reserved bit":           {raw(0xc0|opBinary, 1, []byte("a")), 1002},
		"masked by the server":   {raw(0x80|opBinary, 0x81, []byte("kkkka")), 1002},
		"text":                   {raw(0x80|opText, 1, []byte("a")), 1003},
		"unknown kind":           {raw(0x83, 1, []byte("a")), 1002},
		"unknown control":        {raw(0x8b, 0), 1002},
		"more of nothing":        {raw(0x80|opMore, 1, []byte("a")), 1002},
		"a new one inside":       {append(raw(opBinary, 1, []byte("a")), raw(0x80|opBinary, 1, []byte("a"))...), 1002},
		"ping in pieces":         {raw(opPing, 0), 1002},
		"long ping":              {raw(0x80|opPing, 126, []byte{0, 126}, make([]byte, 126)), 1002},
		"short length in 16 bit": {raw(0x80|opBinary, 126, []byte{0, 5}), 1002},
		"short length in 64 bit": {raw(0x80|opBinary, 127, long(500)), 1002},
		"large frame":            {raw(0x80|opBinary, 127, long(wsMaxFrame+1)), 1009},
		"huge frame":             {raw(0x80|opBinary, 127, long(1<<63)), 1009},
		"large message":          {many, 1009},
	} {
		w, out := reader(c.b, true)
		_, err := io.Copy(io.Discard, w)
		var bad frameError
		if !errors.As(err, &bad) || bad.code != c.code {
			t.Errorf("%s: %v", name, err)
			continue
		}
		f := out.Bytes() // the close frame, masked
		if len(f) != 8 || f[0] != 0x80|opClose {
			t.Errorf("%s: closed with %x", name, f)
			continue
		}
		mask(f[6:], [4]byte(f[2:6]), 0)
		if binary.BigEndian.Uint16(f[6:]) != c.code {
			t.Errorf("%s: closed with %x", name, f)
		}
		if _, again := w.Read(make([]byte, 1)); again != err {
			t.Errorf("%s: then %v", name, again)
		}
	}
	w, _ := reader(raw(0x80|opBinary, 1, []byte("a")), false)
	if _, err := w.Read(make([]byte, 1)); err == nil {
		t.Error("the server took an unmasked frame")
	}
	w, _ = reader(raw(0x80|opBinary, 5, []byte("ab")), true)
	if _, err := io.ReadAll(w); err != io.ErrUnexpectedEOF {
		t.Error("cut off:", err)
	}
}

// A ping must not make the reader wait for a writer that is stuck: the other
// side may be stuck the same way.
func TestPingWhileWriting(t *testing.T) {
	a, z := net.Pipe()
	defer a.Close()
	b := bytes.Join([][]byte{raw(0x80|opPing, 1, []byte("1")), raw(0x80|opPing, 1, []byte("2")), raw(0x80|opBinary, 1, []byte("a"))}, nil)
	w := newWS(z, bufio.NewReader(bytes.NewReader(b)), true)
	go w.Write([]byte("stuck")) // nobody reads a
	time.Sleep(20 * time.Millisecond)
	got := make(chan error, 1)
	go func() { _, err := w.Read(make([]byte, 1)); got <- err }()
	select {
	case err := <-got:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the reader waits for the writer")
	}
	done := make(chan struct{})
	go func() { w.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Close waits for the writer")
	}
}

// Nothing that comes in crashes the reader, gives more than it was sent, or
// goes on after an error.
func FuzzFrames(f *testing.F) {
	f.Add(raw(0x80|opBinary, 2, []byte("ab")), true)
	f.Add(raw(0x80|opBinary, 0x82, []byte("keyzab")), false)
	f.Add(raw(opBinary, 1, []byte("a"), raw(0x80|opPing, 0), raw(0x80|opMore, 0), raw(0x80|opClose, 0)), true)
	f.Add(raw(0x80|opBinary, 127, bytes.Repeat([]byte{255}, 8)), true)
	f.Fuzz(func(t *testing.T, b []byte, client bool) {
		a, z := net.Pipe()
		go io.Copy(io.Discard, a)
		w := newWS(z, bufio.NewReader(bytes.NewReader(b)), client)
		got, err := io.ReadAll(w)
		if len(got) > len(b) {
			t.Fatalf("%d bytes out of %d", len(got), len(b))
		}
		if n, e := w.Read(make([]byte, 9)); n != 0 || e == nil {
			t.Fatalf("goes on after %v: %d %v", err, n, e)
		}
		w.Close()
		a.Close()
	})
}
