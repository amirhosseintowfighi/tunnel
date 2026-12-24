package facade

import (
	"math/rand"
	"testing"
)

func TestChecksum(t *testing.T) {
	for n := range 300 {
		b := make([]byte, n)
		rand.Read(b)
		start := rand.Uint32() >> 8
		s := uint64(start)
		for i := 0; i < n; i += 2 {
			s += uint64(b[i]) << 8
			if i+1 < n {
				s += uint64(b[i+1])
			}
		}
		for s>>16 != 0 {
			s = s>>16 + s&0xffff
		}
		if got := Checksum(b, start); got != ^uint16(s) {
			t.Fatalf("%d bytes: %x, want %x", n, got, ^uint16(s))
		}
	}
}
