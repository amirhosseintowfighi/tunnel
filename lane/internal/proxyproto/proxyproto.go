// Package proxyproto writes and reads the header of version 2 of the PROXY
// protocol (https://www.haproxy.org/download/3.0/doc/proxy-protocol.txt), which
// tells a server the address of the client behind a proxy.
package proxyproto

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/netip"
)

const sig = "\r\n\r\n\x00\r\nQUIT\n"

// MaxLen bounds what follows the first 16 bytes: the addresses and the TLVs.
const MaxLen = 2048

const (
	verLocal = 0x20
	verProxy = 0x21
	tcp4     = 0x11
	tcp6     = 0x21
)

// TLV is an extra field of the header.
type TLV struct {
	Type  byte
	Value []byte
}

// Header is one header. Local means that the proxy speaks for itself (a health
// check): there are no addresses.
type Header struct {
	Local    bool
	Src, Dst netip.AddrPort
	TLVs     []TLV
}

// Append adds the header to b. An IPv4 address written as IPv6 counts as IPv4;
// if one end is IPv4 and the other IPv6, both are written as IPv6.
func (h Header) Append(b []byte) ([]byte, error) {
	var addr []byte
	cmd, fam := byte(verLocal), byte(0)
	if !h.Local {
		if !h.Src.IsValid() || !h.Dst.IsValid() {
			return nil, errors.New("proxy header: no address")
		}
		cmd = verProxy
		s, d := h.Src.Addr().Unmap(), h.Dst.Addr().Unmap()
		if s.Is4() && d.Is4() {
			fam = tcp4
			x, y := s.As4(), d.As4()
			addr = append(append(addr, x[:]...), y[:]...)
		} else {
			fam = tcp6
			x, y := s.As16(), d.As16()
			addr = append(append(addr, x[:]...), y[:]...)
		}
		addr = binary.BigEndian.AppendUint16(addr, h.Src.Port())
		addr = binary.BigEndian.AppendUint16(addr, h.Dst.Port())
	}
	for _, t := range h.TLVs {
		if len(t.Value) > MaxLen {
			return nil, errors.New("proxy header: too long")
		}
		addr = binary.BigEndian.AppendUint16(append(addr, t.Type), uint16(len(t.Value)))
		addr = append(addr, t.Value...)
	}
	if len(addr) > MaxLen {
		return nil, errors.New("proxy header: too long")
	}
	b = append(append(b, sig...), cmd, fam)
	return append(binary.BigEndian.AppendUint16(b, uint16(len(addr))), addr...), nil
}

// Read takes one header from r and not a byte more.
func Read(r io.Reader) (Header, error) {
	var f [16]byte
	if _, err := io.ReadFull(r, f[:]); err != nil {
		return Header{}, fmt.Errorf("proxy header: %w", err)
	}
	if string(f[:12]) != sig {
		return Header{}, errors.New("proxy header: not version 2")
	}
	n := int(binary.BigEndian.Uint16(f[14:]))
	if n > MaxLen {
		return Header{}, errors.New("proxy header: too long")
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(r, b); err != nil {
		return Header{}, fmt.Errorf("proxy header: %w", err)
	}
	var h Header
	switch f[12] {
	case verLocal:
		h.Local = true // whatever addresses it carries must be ignored
		return h, nil
	case verProxy:
	default:
		return h, fmt.Errorf("proxy header: unknown version or command %#x", f[12])
	}
	size := 0
	switch f[13] {
	case tcp4:
		size = 4
	case tcp6:
		size = 16
	default:
		return h, fmt.Errorf("proxy header: unsupported address family %#x", f[13])
	}
	if n < 2*size+4 {
		return h, errors.New("proxy header: too short for its addresses")
	}
	s, _ := netip.AddrFromSlice(b[:size])
	d, _ := netip.AddrFromSlice(b[size : 2*size])
	b = b[2*size:]
	h.Src = netip.AddrPortFrom(s, binary.BigEndian.Uint16(b))
	h.Dst = netip.AddrPortFrom(d, binary.BigEndian.Uint16(b[2:]))
	for b = b[4:]; len(b) > 0; {
		if len(b) < 3 || len(b)-3 < int(binary.BigEndian.Uint16(b[1:])) {
			return h, errors.New("proxy header: a field is cut off")
		}
		l := int(binary.BigEndian.Uint16(b[1:]))
		h.TLVs = append(h.TLVs, TLV{b[0], b[3 : 3+l]})
		b = b[3+l:]
	}
	return h, nil
}
