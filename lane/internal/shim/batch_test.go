package shim

import (
	"bytes"
	"errors"
	"net"
	"os"
	"testing"
	"time"

	"lane/internal/facade"
)

func udp(t *testing.T) *net.UDPConn {
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	c.SetReadBuffer(4 << 20)
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	return c
}

// Packets of any mix of sizes must arrive one by one and in order, whether the
// kernel merged them on the way or not.
func TestBatches(t *testing.T) {
	var want [][]byte
	add := func(n, size int) {
		for range n {
			want = append(want, bytes.Repeat([]byte{byte(len(want))}, size))
		}
	}
	add(100, 1280) // more than one segmented message
	add(1, 700)    // a short one ends a run
	add(3, 1280)
	add(1, 1300)
	add(70, 40)
	add(2, 1)
	for _, c := range []struct {
		name     string
		gso, dns bool
	}{{"segmentation", true, false}, {"no segmentation", false, false}, {"dns", true, true}} {
		t.Run(c.name, func(t *testing.T) {
			a, b := udp(t), udp(t)
			x := Batched(a)
			if !c.gso {
				x.(*sockConn).gso.Store(false)
			}
			y := Batched(b)
			if c.dns {
				x, y = &Conn{PacketConn: x, F: &facade.DNS{}}, &Conn{PacketConn: y, F: &facade.DNS{}, Reply: true}
			}
			if err := x.WriteBatch(want, b.LocalAddr()); err != nil {
				t.Fatal(err)
			}
			var rx Rx
			for n := 0; n < len(want); {
				if err := y.ReadBatch(&rx); err != nil {
					t.Fatalf("%v after %d packets", err, n)
				}
				for i, p := range rx.Pkts {
					if !bytes.Equal(p, want[n]) {
						t.Fatalf("packet %d has %d bytes, want %d", n, len(p), len(want[n]))
					}
					if rx.From[i].Addr.String() != a.LocalAddr().String() {
						t.Fatal("from", rx.From[i].Addr)
					}
					n++
				}
			}
		})
	}
}

type fakeSink struct{ got chan int }

func (fakeSink) Lane(p []byte) (int, bool) { return 3, p[0] == 23 }
func (f fakeSink) Give(lane int, rx *Rx, pkts [][]byte) {
	f.got <- len(pkts)
	rx.Release()
}

func hello(tag byte) []byte {
	return append(make([]byte, 0), 22, 0xfe, 0xfd, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, tag)
}

// A forged ClientHello must not cut the session; the real peer's restart from
// the same address must be possible all the same.
func TestRestartFromTheSameAddress(t *testing.T) {
	srv, cli := udp(t), udp(t)
	l := NewListener(srv)
	send := func(b []byte) { cli.WriteTo(b, srv.LocalAddr()) }
	accept := func() *Peer {
		p, err := l.Accept()
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	data := func(want fakeSink) {
		t.Helper()
		send([]byte{23, 0})
		select {
		case <-want.got:
		case <-time.After(2 * time.Second):
			t.Fatal("the data did not reach its session")
		}
	}
	buf := make([]byte, 100)
	send(hello(1))
	first := accept()
	if n, _, _ := first.ReadFrom(buf); n != 15 {
		t.Fatal("hello", n)
	}
	one := fakeSink{make(chan int, 10)}
	first.SetSink(one)
	data(one)

	send(hello(2))
	second := accept()
	if n, _, _ := second.ReadFrom(buf); n != 15 || buf[14] != 2 {
		t.Fatal("second hello")
	}
	data(one) // still the session in use
	second.Close()

	send(hello(3))
	third := accept()
	two := fakeSink{make(chan int, 10)}
	third.SetSink(two) // authenticated
	first.Close()
	data(two)
	third.Close()
	send([]byte{23, 0}) // nobody's: must not open anything
	send(hello(4))
	if accept().RemoteAddr().String() != cli.LocalAddr().String() {
		t.Fatal("address")
	}
}

// The peer may finish the handshake, and send data, before this side is ready.
func TestDataBeforeTheSessionIsReady(t *testing.T) {
	srv, cli := udp(t), udp(t)
	l := NewListener(srv)
	cli.WriteTo(hello(1), srv.LocalAddr())
	p, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 100)
	p.ReadFrom(buf)
	for range maxEarly + 5 {
		cli.WriteTo([]byte{23, 0}, srv.LocalAddr())
		if n, _, _ := p.ReadFrom(buf); n != 2 { // an older peer's data is for the library
			t.Fatal("the library did not get it", n)
		}
	}
	s := fakeSink{make(chan int, 100)}
	p.SetSink(s)
	if len(s.got) != maxEarly {
		t.Fatalf("%d early packets reached the session, want %d", len(s.got), maxEarly)
	}
}

func TestReadDeadline(t *testing.T) {
	v := Dialed(udp(t), udp(t).LocalAddr())
	defer v.Close()
	// begin runs with the clock already going, so that a read can not seem early
	late := func(want time.Duration, begin func()) {
		t.Helper()
		start := time.Now()
		begin()
		if _, _, err := v.ReadFrom(nil); !errors.Is(err, os.ErrDeadlineExceeded) || time.Since(start) < want || time.Since(start) > want+time.Second {
			t.Fatal(err, time.Since(start))
		}
	}
	in := func(d time.Duration) func() { return func() { v.SetReadDeadline(time.Now().Add(d)) } }
	late(50*time.Millisecond, in(50*time.Millisecond))
	late(0, func() {}) // stays expired
	late(50*time.Millisecond, in(50*time.Millisecond))
	v.SetReadDeadline(time.Time{})
	late(50*time.Millisecond, func() { // cancels a read in progress
		time.AfterFunc(50*time.Millisecond, func() { v.SetReadDeadline(time.Unix(1, 0)) })
	})
	for i := range 2000 { // set while the timer fires
		v.SetReadDeadline(time.Now().Add(time.Duration(i%20) * time.Microsecond))
	}
	late(20*time.Millisecond, in(20*time.Millisecond))
}
