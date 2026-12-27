package dgram

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"testing"
)

// packets splits fuzz input into packets: length 1, bytes.
func packets(b []byte, f func([]byte)) {
	for len(b) > 0 {
		n := min(int(b[0])*8, len(b)-1)
		f(b[1 : 1+n])
		b = b[1+n:]
	}
}

// The peer is authenticated, but a broken one must not crash the receiver or
// make it hand over nonsense lengths.
func FuzzReceiver(f *testing.F) {
	pkt := func(kind byte, seq uint64, idx, k, m byte, body ...byte) []byte {
		b := make([]byte, hdrLen, 64)
		putHeader(b, kind, seq, 1)
		b[11], b[12], b[13] = idx, k, m
		b = append(b, body...)
		for len(b)%8 != 0 {
			b = append(b, 0)
		}
		return append([]byte{byte(len(b) / 8)}, b...)
	}
	f.Add(append(pkt(kindData, 1, 0, 0, 0, 0, 8, 1, 2, 3, 4, 5, 6, 7, 8), pkt(kindParity, 2, 0, 2, 1, 0, 8, 1, 2, 3, 4, 5, 6, 7, 8)...))
	f.Fuzz(func(t *testing.T, b []byte) {
		r := &fecReceiver{}
		packets(b, func(p []byte) {
			if len(p) > bufSize {
				p = p[:bufSize]
			}
			buf := append(r.get()[:0], p...)
			r.packet(buf)
			r.deliver(func(out [][]byte) {
				for _, o := range out {
					if len(o) == 0 || len(o) > bufSize {
						t.Fatalf("a packet of %d bytes", len(o))
					}
				}
			})
		})
	})
}

func FuzzReplay(f *testing.F) {
	f.Add([]byte{0, 0, 0, 1, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 0, 1})
	f.Fuzz(func(t *testing.T, b []byte) {
		r := &fecReceiver{}
		seen, top := map[uint64]bool{}, uint64(0)
		for ; len(b) >= 4; b = b[4:] {
			n := uint64(binary.BigEndian.Uint32(b))
			if n%2 == 0 {
				n >>= 12
			}
			want := !seen[n] && (len(seen) == 0 || n > top || top-n < replayBits)
			if r.fresh(n) != want {
				t.Fatalf("packet %d (highest %d): want %v", n, top, want)
			}
			if want {
				seen[n], top = true, max(top, n)
			}
		}
	})
}

// Without the key nothing opens, whatever it looks like.
func FuzzRecordOpen(f *testing.F) {
	h, _ := newHalf(bytes.Repeat([]byte{7}, recKeyLen))
	other, _ := newHalf(bytes.Repeat([]byte{8}, recKeyLen))
	var tmp scratch
	f.Add((&sealer{half: other}).seal(make([]byte, 0, 200), []byte("an IP packet"), 3, &tmp))
	f.Fuzz(func(t *testing.T, p []byte) {
		h.lane(p)
		if _, err := h.open(make([]byte, 0, len(p)+16), p, &tmp); err == nil {
			t.Fatal("a forged record was opened")
		}
	})
}

func TestPinCheck(t *testing.T) {
	cert := []byte("certificate")
	s := sha256.Sum256(cert)
	check := pinCheck(func(p string) bool { return p == hex.EncodeToString(s[:]) })
	if err := check([][]byte{cert}, nil); err != nil {
		t.Errorf("the right certificate: %v", err)
	}
	if check([][]byte{[]byte("another")}, nil) == nil {
		t.Error("another certificate passed")
	}
	if check([][]byte{[]byte("another"), cert}, nil) == nil {
		t.Error("the right certificate counts only as the peer's own, not further down the chain")
	}
	if check(nil, nil) == nil {
		t.Error("no certificate passed")
	}
}
