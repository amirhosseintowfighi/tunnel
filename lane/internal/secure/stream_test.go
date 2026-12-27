package secure

import (
	"bytes"
	"crypto/rand"
	"io"
	"net"
	"sync"
	"testing"
)

// tap records what crosses a connection.
type tap struct {
	net.Conn
	mu  sync.Mutex
	out bytes.Buffer
}

func (t *tap) Write(p []byte) (int, error) {
	t.mu.Lock()
	t.out.Write(p)
	t.mu.Unlock()
	return t.Conn.Write(p)
}

func streamPair(t *testing.T, a, b []byte) (x, y *Stream, wire *tap, err error) {
	t.Helper()
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	c1, e := net.Dial("tcp", l.Addr().String())
	if e != nil {
		t.Fatal(e)
	}
	c2, e := l.Accept()
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { c1.Close(); c2.Close() })
	wire = &tap{Conn: c1}
	done := make(chan error, 1)
	go func() {
		var e error
		if y, e = NewStream(c2, b, false); e != nil {
			c2.Close()
		}
		done <- e
	}()
	x, err = NewStream(wire, a, true)
	if e := <-done; err == nil {
		err = e
	}
	return
}

func TestStream(t *testing.T) {
	k := []byte("0123456789abcdef0123456789abcdef")
	x, y, wire, err := streamPair(t, k, k)
	if err != nil {
		t.Fatal(err)
	}
	msg := bytes.Repeat([]byte("in the clear? "), 10000) // several messages
	for _, d := range [][2]*Stream{{x, y}, {y, x}} {
		go d[0].Write(msg)
		got := make([]byte, len(msg))
		if _, err := io.ReadFull(d[1], got); err != nil || !bytes.Equal(got, msg) {
			t.Fatalf("round trip: %v", err)
		}
	}
	wire.mu.Lock()
	defer wire.mu.Unlock()
	if bytes.Contains(wire.out.Bytes(), []byte("in the clear?")) {
		t.Fatal("the text is readable on the wire")
	}
}

func TestStreamNeedsTheSecret(t *testing.T) {
	if _, _, _, err := streamPair(t, bytes.Repeat([]byte("a"), 32), bytes.Repeat([]byte("b"), 32)); err == nil {
		t.Fatal("two different secrets were accepted")
	}
	if _, _, _, err := streamPair(t, nil, nil); err == nil {
		t.Fatal("no secret at all was accepted")
	}
}

func TestStreamChangesKeys(t *testing.T) {
	k := make([]byte, 32)
	rand.Read(k)
	x, y, _, err := streamPair(t, k, k)
	if err != nil {
		t.Fatal(err)
	}
	first := x.send.UnsafeKey()
	n := streamRekey + 10
	go func() {
		for range n {
			x.Write([]byte("abc"))
		}
	}()
	got := make([]byte, 3*n)
	if _, err := io.ReadFull(y, got); err != nil || !bytes.Equal(got, bytes.Repeat([]byte("abc"), n)) {
		t.Fatalf("over a key change: %v", err)
	}
	if y.recv.UnsafeKey() == first {
		t.Fatal("the key never changed")
	}
}

func TestStreamRefusesChanges(t *testing.T) {
	k := bytes.Repeat([]byte("k"), 32)
	x, y, wire, err := streamPair(t, k, k)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := x.send.Encrypt(nil, nil, []byte("hello"))
	c[2] ^= 1
	wire.Write(append([]byte{0, byte(len(c))}, c...))
	if _, err := y.Read(make([]byte, 10)); err == nil {
		t.Fatal("a changed message was accepted")
	}
}

func BenchmarkStream(b *testing.B) {
	k := bytes.Repeat([]byte("k"), 32)
	c1, c2 := net.Pipe()
	var y *Stream
	done := make(chan struct{})
	go func() { y, _ = NewStream(c2, k, false); close(done) }()
	x, err := NewStream(c1, k, true)
	if err != nil {
		b.Fatal(err)
	}
	<-done
	go io.Copy(io.Discard, y)
	p := make([]byte, 64<<10)
	b.SetBytes(int64(len(p)))
	for b.Loop() {
		x.Write(p)
	}
}
