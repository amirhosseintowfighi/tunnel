package web

import (
	"bufio"
	"context"
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"
)

type sink struct {
	dev
	got [][]byte
}

func (s *sink) Write(p []byte) (int, error) {
	s.got = append(s.got, append([]byte(nil), p...))
	return len(p), nil
}

// chunks returns the stream in pieces of the given size.
type chunks struct {
	b []byte
	n int
}

func (c *chunks) Read(p []byte) (int, error) {
	if len(c.b) == 0 {
		return 0, io.EOF
	}
	n := copy(p[:min(len(p), c.n)], c.b)
	c.b = c.b[n:]
	return n, nil
}

// Whatever comes in, and however it is cut up, exactly the whole frames reach
// the device.
func FuzzPumpFrames(f *testing.F) {
	f.Add([]byte{0, 3, 0x45, 1, 2, 0, 0, 0, 1, 9}, uint16(1))
	f.Add(append([]byte{255, 255}, make([]byte, 65535+4)...), uint16(4000))
	f.Fuzz(func(t *testing.T, b []byte, size uint16) {
		var want [][]byte
		for r := b; len(r) >= 2; {
			n := int(binary.BigEndian.Uint16(r))
			if len(r) < 2+n {
				break
			}
			if _, hello := helloID(r[2 : 2+n]); n > 0 && !hello {
				want = append(want, r[2:2+n])
			}
			r = r[2+n:]
		}
		a, z := net.Pipe()
		defer z.Close()
		s := &sink{dev: *nd()}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := Pump(ctx, a, bufio.NewReader(&chunks{b, max(int(size), 1)}), s)
		close(s.in)
		if err != io.EOF {
			t.Fatalf("ended with %v", err)
		}
		if len(s.got) != len(want) {
			t.Fatalf("%d packets, want %d", len(s.got), len(want))
		}
		for i := range want {
			if string(s.got[i]) != string(want[i]) {
				t.Fatalf("packet %d differs", i)
			}
		}
	})
}

// A stranger must not find out a valid token, nor crash the check.
func FuzzCheckToken(f *testing.F) {
	f.Add(token([]byte("another"), time.Now().Unix()))
	f.Add("")
	f.Add("1.2")
	f.Fuzz(func(t *testing.T, s string) {
		if checkToken([]byte("s3cret-0123456789"), s) {
			t.Fatalf("%q passed", s)
		}
	})
}
