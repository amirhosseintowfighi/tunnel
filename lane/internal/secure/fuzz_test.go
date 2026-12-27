package secure

import (
	"encoding/binary"
	"testing"
)

// The replay window against the obvious, slow way to do the same.
func FuzzReplayWindow(f *testing.F) {
	f.Add([]byte{0, 0, 0, 1, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 0, 1})
	f.Add([]byte{255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0})
	f.Fuzz(func(t *testing.T, b []byte) {
		var s Session
		seen, top := map[uint64]bool{}, uint64(0)
		for ; len(b) >= 4; b = b[4:] {
			n := uint64(binary.BigEndian.Uint32(b))
			if n%2 == 0 {
				n >>= 12 // many close to each other
			}
			want := !seen[n] && (len(seen) == 0 || n > top || top-n < winBits)
			if s.fresh(n) != want || s.mark(n) != want {
				t.Fatalf("packet %d (highest %d): want %v", n, top, want)
			}
			if want {
				seen[n], top = true, max(top, n)
			}
		}
	})
}

// Strangers reach the handshake: nothing they send may crash it or get an answer.
func FuzzRespond(f *testing.F) {
	srv, _ := GenerateKey()
	cli, _ := GenerateKey()
	ini, m1, _ := NewInitiator(cli, srv.Public)
	f.Add(m1)
	f.Add(make([]byte, 104))
	f.Fuzz(func(t *testing.T, m []byte) {
		if _, m2, err := Respond(srv, m, func([]byte) bool { return false }); err == nil || m2 != nil {
			t.Fatal("a stranger got an answer")
		}
		if _, err := ini.Finish(m); err == nil {
			t.Fatal("the client took a made-up answer")
		}
	})
}
