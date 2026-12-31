package six

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net/netip"
	"os"
	"strconv"
	"strings"
)

// Deaf returns those of want ("tcp 443", "udp 2053-2056") that nothing listens
// on for the address addr: a service that opened 0.0.0.0 only does not hear
// IPv6. A range counts as heard if one of its ports is.
func Deaf(want []string, addr string) []string {
	a, err := netip.ParseAddr(addr)
	if err != nil {
		return nil
	}
	heard := map[string][]uint16{}
	for _, p := range []string{"tcp", "udp"} {
		f, err := os.Open("/proc/net/" + p + "6")
		if err != nil {
			return nil // cannot tell
		}
		heard[p] = listeners(f, p, a)
		f.Close()
	}
	var out []string
	for _, w := range want {
		p, ports, _ := strings.Cut(w, " ")
		lo, hi, isRange := strings.Cut(ports, "-")
		x, _ := strconv.Atoi(lo)
		y := x
		if isRange {
			y, _ = strconv.Atoi(hi)
		}
		ok := false
		for _, h := range heard[p] {
			ok = ok || int(h) >= x && int(h) <= y
		}
		if !ok {
			out = append(out, w)
		}
	}
	return out
}

// listeners reads /proc/net/tcp6 or udp6: the ports open for a.
func listeners(r io.Reader, proto string, a netip.Addr) []uint16 {
	state := map[string]string{"tcp": "0A", "udp": "07"}[proto]
	var out []uint16
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 4 || f[3] != state {
			continue
		}
		h, p, _ := strings.Cut(f[1], ":")
		raw, err := hex.DecodeString(h)
		port, err2 := strconv.ParseUint(p, 16, 16)
		if err != nil || err2 != nil || len(raw) != 16 {
			continue
		}
		var b [16]byte
		for i := 0; i < 16; i += 4 { // four words, each in the order of this machine
			binary.BigEndian.PutUint32(b[i:], binary.NativeEndian.Uint32(raw[i:]))
		}
		if at := netip.AddrFrom16(b); at.IsUnspecified() || at == a {
			out = append(out, uint16(port))
		}
	}
	return out
}
