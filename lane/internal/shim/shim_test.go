package shim

import (
	"net"
	"testing"
	"time"

	"lane/internal/facade"
)

func pair(t *testing.T) (net.PacketConn, net.PacketConn) {
	a, _ := net.ListenPacket("udp", "127.0.0.1:0")
	b, _ := net.ListenPacket("udp", "127.0.0.1:0")
	return a, b
}

func TestCodecConnRoundTripAndForeignDropped(t *testing.T) {
	a, b := pair(t)
	cli := &Conn{PacketConn: a, F: &facade.DNS{}}
	srv := &Conn{PacketConn: b, F: &facade.DNS{}, Reply: true}
	go func() {
		time.Sleep(50 * time.Millisecond)
		a.WriteTo([]byte("not dns at all......"), b.LocalAddr())
		cli.WriteTo([]byte("hello"), b.LocalAddr())
	}()
	buf := make([]byte, 2000)
	b.SetReadDeadline(time.Now().Add(3 * time.Second))
	n, from, err := srv.ReadFrom(buf) // must skip the garbage packet
	if err != nil || string(buf[:n]) != "hello" {
		t.Fatalf("got %q %v", buf[:n], err)
	}
	srv.WriteTo([]byte("world"), from)
	a.SetReadDeadline(time.Now().Add(3 * time.Second))
	n, _, err = cli.ReadFrom(buf)
	if err != nil || string(buf[:n]) != "world" {
		t.Fatalf("reply %q %v", buf[:n], err)
	}
}

func TestICMPCodec(t *testing.T) {
	c := &facade.ICMP{ID: 0x5201}
	for _, reply := range []bool{false, true} {
		w, _ := c.Wrap([]byte("payload"), reply)
		if w[0] != map[bool]byte{false: 8, true: 0}[reply] {
			t.Fatalf("type %d", w[0])
		}
		// checksum over the whole message must verify to 0
		var s uint32
		for i := 0; i+1 < len(w); i += 2 {
			s += uint32(w[i])<<8 | uint32(w[i+1])
		}
		if len(w)%2 == 1 {
			s += uint32(w[len(w)-1]) << 8
		}
		for s>>16 != 0 {
			s = s&0xffff + s>>16
		}
		if uint16(s) != 0xffff {
			t.Fatalf("bad checksum %x", s)
		}
		p, ok := c.Unwrap(w)
		if !ok || string(p) != "payload" {
			t.Fatal("unwrap")
		}
	}
	if _, ok := (&facade.ICMP{ID: 1}).Unwrap(func() []byte { w, _ := c.Wrap([]byte("x"), false); return w }()); ok {
		t.Fatal("foreign id accepted")
	}
}

func TestSplit(t *testing.T) {
	a, b := pair(t)
	lo, hi := Split(b, func(x byte) bool { return x < 10 })
	a.WriteTo([]byte{3, 'n'}, b.LocalAddr())
	a.WriteTo([]byte{22, 'd'}, b.LocalAddr())
	buf := make([]byte, 10)
	n, _, _ := lo.ReadFrom(buf)
	if buf[0] != 3 || n != 2 {
		t.Fatal("low half wrong")
	}
	n, _, _ = hi.ReadFrom(buf)
	if buf[0] != 22 || n != 2 {
		t.Fatal("high half wrong")
	}
}
