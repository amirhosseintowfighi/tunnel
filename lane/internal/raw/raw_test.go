//go:build linux

package raw

import (
	"bytes"
	"net/netip"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"lane/internal/facade"
	"lane/internal/shim"
)

// verify that each L4 checksum we write makes the receiver's full sum zero.
func sumZero(src, dst netip.Addr, proto int, l4 []byte) bool {
	return l4Sum(src, dst, proto, l4) == 0
}

func TestChecksums(t *testing.T) {
	src := netip.MustParseAddr("10.0.0.1")
	dst := netip.MustParseAddr("10.0.0.2")
	data := []byte("the quick brown fox jumps over 13 lazy dogs!!") // odd length

	tcp := tcpSegment(src, dst, 1234, 5678, 42, 7, data)
	if !sumZero(src, dst, unix.IPPROTO_TCP, tcp) {
		t.Error("TCP checksum does not verify")
	}
	udp := udpDatagram(src, dst, 1234, 5678, data)
	if !sumZero(src, dst, unix.IPPROTO_UDP, udp) {
		t.Error("UDP checksum does not verify")
	}
	icmp := icmpEcho(0x4321, data)
	if facade.Checksum(icmp, 0) != 0 {
		t.Error("ICMP checksum does not verify")
	}
	ip := buildIPv4(src, dst, unix.IPPROTO_UDP, udp)
	if facade.Checksum(ip[:20], 0) != 0 {
		t.Error("IPv4 header checksum does not verify")
	}
	if len(ip) != 20+len(udp) {
		t.Errorf("IPv4 total length wrong: %d", len(ip))
	}
}

func TestMatchRejectsForeignFlow(t *testing.T) {
	c := &Conn{cfg: Config{Mode: TCP,
		LocalReal: netip.MustParseAddr("10.0.0.2"), PeerReal: netip.MustParseAddr("10.0.0.1"),
		LocalPort: 5678, PeerPort: 1234}}
	src := netip.MustParseAddr("10.0.0.1")
	dst := netip.MustParseAddr("10.0.0.2")
	good := buildIPv4(src, dst, unix.IPPROTO_TCP, tcpSegment(src, dst, 1234, 5678, 1, 0, []byte("hi")))
	if p, ok := c.match(good); !ok || string(p) != "hi" {
		t.Errorf("good packet not matched: %q %v", p, ok)
	}
	// wrong source address
	other := netip.MustParseAddr("10.0.0.9")
	bad := buildIPv4(other, dst, unix.IPPROTO_TCP, tcpSegment(other, dst, 1234, 5678, 1, 0, []byte("hi")))
	if _, ok := c.match(bad); ok {
		t.Error("packet from a foreign source should not match")
	}
	// wrong port
	bp := buildIPv4(src, dst, unix.IPPROTO_TCP, tcpSegment(src, dst, 1111, 5678, 1, 0, []byte("hi")))
	if _, ok := c.match(bp); ok {
		t.Error("packet with a foreign source port should not match")
	}
}

// Both ends of every mode over loopback, with single packets and batches.
func TestBatches(t *testing.T) {
	for _, m := range []Mode{TCP, SpoofUDP, SpoofICMP} {
		a := loop(m)
		b := a
		b.LocalReal, b.PeerReal, b.LocalSpoof, b.PeerSpoof, b.LocalPort, b.PeerPort = a.PeerReal, a.LocalReal, a.PeerSpoof, a.LocalSpoof, a.PeerPort, a.LocalPort
		x, err := Open(a)
		if err != nil {
			t.Skip("no raw sockets here: ", err)
		}
		defer x.Close()
		y, err := Open(b)
		if err != nil {
			t.Fatal(err)
		}
		defer y.Close()
		var want [][]byte
		for i := range 200 {
			want = append(want, bytes.Repeat([]byte{byte(i)}, 1+i*6))
		}
		if err := x.WriteBatch(want, nil); err != nil {
			t.Fatal(err)
		}
		var rx shim.Rx
		for n := 0; n < len(want); {
			y.in.SetReadDeadline(time.Now().Add(2 * time.Second))
			if err := y.ReadBatch(&rx); err != nil {
				t.Fatalf("mode %d: %v after %d packets", m, err, n)
			}
			for _, p := range rx.Pkts {
				if !bytes.Equal(p, want[n]) {
					t.Fatalf("mode %d: packet %d has %d bytes, want %d", m, n, len(p), len(want[n]))
				}
				n++
			}
		}
	}
}
