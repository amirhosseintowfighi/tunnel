package raw

import (
	"encoding/binary"
	"fmt"
	"net/netip"
	"sort"
	"time"

	"golang.org/x/sys/unix"
)

// magic marks a scanner probe so the receiver ignores unrelated traffic.
var magic = []byte("FLSPOOFSCAN1")

// probePayload is magic + the 4-byte source address the sender claimed, so the
// receiver learns which forged address arrived even after any rewriting.
func probePayload(src netip.Addr) []byte {
	p := append([]byte(nil), magic...)
	return append(p, src.AsSlice()...)
}

// ScanSend sends `tries` probes from each candidate source address to dst, so a
// receiver on dst can record which forged sources get through. proto is TCP,
// SpoofUDP (udp) or SpoofICMP. port is used for tcp/udp.
func ScanSend(dst netip.Addr, sources []netip.Addr, proto Mode, port uint16, tries int, gap time.Duration) error {
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_RAW, unix.IPPROTO_RAW)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	if err := unix.SetsockoptInt(fd, unix.IPPROTO_IP, unix.IP_HDRINCL, 1); err != nil {
		return err
	}
	var da unix.SockaddrInet4
	copy(da.Addr[:], dst.AsSlice())
	for _, src := range sources {
		pl := probePayload(src)
		var pkt []byte
		switch proto {
		case TCP:
			pkt = buildIPv4(src, dst, unix.IPPROTO_TCP, tcpSegment(src, dst, port, port, 1, 0, pl))
		case SpoofICMP:
			pkt = buildIPv4(src, dst, unix.IPPROTO_ICMP, icmpEcho(0x5ca5, pl))
		default:
			pkt = buildIPv4(src, dst, unix.IPPROTO_UDP, udpDatagram(src, dst, port, port, pl))
		}
		for i := 0; i < tries; i++ {
			_ = unix.Sendto(fd, pkt, 0, &da)
			time.Sleep(gap)
		}
	}
	return nil
}

// ScanResult is one candidate source's arrival count.
type ScanResult struct {
	Source string
	Got    int
	Loss   float64
}

// ScanRecv listens on the given protocol until `dur` elapses and reports, for
// each forged source that arrived, how many probes were seen (out of tries).
func ScanRecv(proto Mode, dur time.Duration, tries int) ([]ScanResult, error) {
	p := unix.IPPROTO_UDP
	switch proto {
	case TCP:
		p = unix.IPPROTO_TCP
	case SpoofICMP:
		p = unix.IPPROTO_ICMP
	}
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_RAW, p)
	if err != nil {
		return nil, err
	}
	defer unix.Close(fd)
	deadline := time.Now().Add(dur)
	counts := map[string]int{}
	buf := make([]byte, 2048)
	for time.Until(deadline) > time.Millisecond {
		tv := unix.NsecToTimeval(time.Until(deadline).Nanoseconds())
		_ = unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &tv)
		n, _, err := unix.Recvfrom(fd, buf, 0)
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			break
		}
		claimed, ok := carriedSource(buf[:n], proto)
		if ok {
			counts[claimed]++
		}
	}
	var out []ScanResult
	for s, c := range counts {
		loss := 0.0
		if tries > 0 {
			loss = float64(tries-c) / float64(tries) * 100
			if loss < 0 {
				loss = 0
			}
		}
		out = append(out, ScanResult{Source: s, Got: c, Loss: loss})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Got > out[j].Got })
	return out, nil
}

// carriedSource extracts the claimed source address from a probe payload.
func carriedSource(ip []byte, proto Mode) (string, bool) {
	if len(ip) < 20 || ip[0]>>4 != 4 {
		return "", false
	}
	ihl := int(ip[0]&0x0f) * 4
	if len(ip) < ihl {
		return "", false
	}
	l4 := ip[ihl:]
	var data []byte
	switch proto {
	case TCP:
		if len(l4) < 20 {
			return "", false
		}
		doff := int(l4[12]>>4) * 4
		if len(l4) < doff {
			return "", false
		}
		data = l4[doff:]
	case SpoofICMP:
		if len(l4) < 8 {
			return "", false
		}
		data = l4[8:]
	default:
		if len(l4) < 8 {
			return "", false
		}
		ulen := int(binary.BigEndian.Uint16(l4[4:]))
		if ulen < 8 || ulen > len(l4) {
			return "", false
		}
		data = l4[8:ulen]
	}
	if len(data) < len(magic)+4 || string(data[:len(magic)]) != string(magic) {
		return "", false
	}
	a, ok := netip.AddrFromSlice(data[len(magic) : len(magic)+4])
	if !ok {
		return "", false
	}
	return a.String(), true
}

// ParseIPList expands "a.b.c.d", "a.b.c.d-a.b.c.e" and "a.b.c.0/24" forms into
// individual addresses.
func ParseIPList(spec string) ([]netip.Addr, error) {
	if i := indexByte(spec, '/'); i >= 0 {
		pfx, err := netip.ParsePrefix(spec)
		if err != nil {
			return nil, err
		}
		var out []netip.Addr
		for a := pfx.Masked().Addr(); pfx.Contains(a) && len(out) < 1<<16; a = a.Next() {
			out = append(out, a)
		}
		return out, nil
	}
	if i := indexByte(spec, '-'); i >= 0 {
		lo, err := netip.ParseAddr(spec[:i])
		if err != nil {
			return nil, err
		}
		hi, err := netip.ParseAddr(spec[i+1:])
		if err != nil {
			return nil, err
		}
		var out []netip.Addr
		for a := lo; a.Compare(hi) <= 0 && len(out) < 1<<16; a = a.Next() {
			out = append(out, a)
		}
		return out, nil
	}
	a, err := netip.ParseAddr(spec)
	if err != nil {
		return nil, fmt.Errorf("not an IP, range or CIDR: %q", spec)
	}
	return []netip.Addr{a}, nil
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}
