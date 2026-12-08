package sayeh

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"testing"

	"golang.zx2c4.com/wireguard/device"
)

func msg(t uint32, n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	binary.LittleEndian.PutUint32(b, t)
	return b
}

func TestObfsRoundTripAndNoPlainHeaders(t *testing.T) {
	for i := 0; i < 2000; i++ { // padding and magics are random: repeat to cover them
		obfsRoundTrip(t, RandomParams())
	}
}

func obfsRoundTrip(t *testing.T, p Params) {
	t.Helper()
	for _, c := range []struct {
		t uint32
		n int
	}{{device.MessageInitiationType, initSize}, {device.MessageResponseType, respSize}, {device.MessageCookieReplyType, cookieSize}, {device.MessageTransportType, 32}, {device.MessageTransportType, 1300}} {
		m := msg(c.t, c.n)
		w := p.encode(append([]byte(nil), m...))
		if binary.LittleEndian.Uint32(w) <= 4 {
			t.Fatalf("type %d: plain WireGuard header visible", c.t)
		}
		if c.t == device.MessageInitiationType && len(w) == initSize || c.t == device.MessageResponseType && len(w) == respSize {
			t.Fatalf("type %d: handshake size not disguised", c.t)
		}
		if !FirstByteIsSayeh(w[0]) {
			t.Fatalf("first byte %x not in Sayeh range", w[0])
		}
		got := p.decode(w)
		if !bytes.Equal(got, m) {
			t.Fatalf("type %d: roundtrip mismatch", c.t)
		}
	}
	// junk and foreign data are dropped
	other := RandomParams()
	if p.decode(other.encode(msg(device.MessageTransportType, 200))) != nil {
		t.Fatal("decoded packet from other params")
	}
	for i := 0; i < 500; i++ {
		j := make([]byte, 40+i)
		rand.Read(j)
		if m := p.decode(j); m != nil && binary.LittleEndian.Uint32(j) != p.H4 {
			t.Fatal("junk accepted")
		}
	}
}
