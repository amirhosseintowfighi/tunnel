// Package sayeh ("shadow") is WireGuard with AmneziaWG-style obfuscation, built
// on wireguard-go (userspace, no kernel module needed):
//
//   - the fixed 4-byte message-type headers (1,2,3,4) are replaced by
//     per-deployment random magic values H1..H4;
//   - S1 / S2 random bytes are prepended to handshake initiation / response,
//     so their sizes are not the well-known 148 / 92;
//   - Jc junk datagrams of Jmin..Jmax random bytes are sent before every
//     handshake initiation.
//
// The datagram socket is any net.PacketConn, so Sayeh also runs inside the
// DNS or ICMP facades.
package sayeh

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	mrand "math/rand/v2"
	"net"
	"net/netip"
	"strings"
	"sync"

	"golang.org/x/crypto/curve25519"
	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
)

type Params struct {
	Jc   int    `json:"jc"`
	Jmin int    `json:"jmin"`
	Jmax int    `json:"jmax"`
	S1   int    `json:"s1"`
	S2   int    `json:"s2"`
	H1   uint32 `json:"h1"`
	H2   uint32 `json:"h2"`
	H3   uint32 `json:"h3"`
	H4   uint32 `json:"h4"`
}

const (
	initSize   = 148
	respSize   = 92
	cookieSize = 64
)

// RandomParams picks distinct magics whose first wire byte is >= 0x40, so a
// shared UDP/53 socket can tell Sayeh apart from the Noise (<10) and DTLS
// (20..25) carriers by the first byte.
func RandomParams() Params {
	p := Params{Jc: 4 + mrand.IntN(4), Jmin: 40, Jmax: 70 + mrand.IntN(900), S1: 15 + mrand.IntN(50), S2: 15 + mrand.IntN(50)}
	for p.S1+initSize == p.S2+respSize {
		p.S2++
	}
	seen := map[uint32]bool{}
	pick := func() uint32 {
		for {
			var b [4]byte
			rand.Read(b[:])
			if b[0] < 0x40 {
				continue
			}
			v := binary.LittleEndian.Uint32(b[:])
			if v > 4 && !seen[v] {
				seen[v] = true
				return v
			}
		}
	}
	p.H1, p.H2, p.H3, p.H4 = pick(), pick(), pick(), pick()
	return p
}

// FirstByteIsSayeh reports whether a datagram may be Sayeh traffic (magics and
// junk both start at >= 0x40; junk is dropped by the decoder anyway).
func FirstByteIsSayeh(b byte) bool { return b >= 0x40 }

func (p Params) encode(b []byte) []byte {
	if len(b) < 4 {
		return b
	}
	t := binary.LittleEndian.Uint32(b)
	var h uint32
	var pad int
	switch t {
	case device.MessageInitiationType:
		h, pad = p.H1, p.S1
	case device.MessageResponseType:
		h, pad = p.H2, p.S2
	case device.MessageCookieReplyType:
		h = p.H3
	case device.MessageTransportType:
		h = p.H4
	default:
		return b
	}
	out := make([]byte, pad+len(b))
	if pad > 0 {
		rand.Read(out[:pad])
		out[0] |= 0x40 // padding leads the datagram: keep it in the Sayeh range (see FirstByteIsSayeh)
	}
	copy(out[pad:], b)
	binary.LittleEndian.PutUint32(out[pad:], h)
	return out
}

// decode returns the plain WireGuard message, or nil for junk/foreign data.
func (p Params) decode(b []byte) []byte {
	try := func(off, size int, h, t uint32) []byte {
		if size >= 0 && len(b) != off+size {
			return nil
		}
		if len(b) < off+4 || binary.LittleEndian.Uint32(b[off:]) != h {
			return nil
		}
		m := b[off:]
		binary.LittleEndian.PutUint32(m, t)
		return m
	}
	if m := try(p.S1, initSize, p.H1, device.MessageInitiationType); m != nil {
		return m
	}
	if m := try(p.S2, respSize, p.H2, device.MessageResponseType); m != nil {
		return m
	}
	if m := try(0, cookieSize, p.H3, device.MessageCookieReplyType); m != nil {
		return m
	}
	if len(b) >= 32 {
		if m := try(0, -1, p.H4, device.MessageTransportType); m != nil {
			return m
		}
	}
	return nil
}

// ---- conn.Bind over any PacketConn --------------------------------------

type endpoint struct {
	ap   netip.AddrPort
	addr net.Addr
}

func (e *endpoint) ClearSrc()           {}
func (e *endpoint) SrcToString() string { return "" }
func (e *endpoint) DstToString() string { return e.ap.String() }
func (e *endpoint) DstToBytes() []byte  { b, _ := e.ap.MarshalBinary(); return b }
func (e *endpoint) DstIP() netip.Addr   { return e.ap.Addr() }
func (e *endpoint) SrcIP() netip.Addr   { return netip.Addr{} }

type Bind struct {
	P      Params
	Listen func() (net.PacketConn, error)
	// ToAddr turns a parsed endpoint into the socket's address type
	// (UDPAddr for udp/dns, IPAddr for icmp).
	ToAddr func(netip.AddrPort) net.Addr

	mu sync.Mutex
	pc net.PacketConn
}

func toAP(a net.Addr) netip.AddrPort {
	switch v := a.(type) {
	case *net.UDPAddr:
		return v.AddrPort()
	case *net.IPAddr:
		ip, _ := netip.AddrFromSlice(v.IP)
		return netip.AddrPortFrom(ip.Unmap(), 1)
	}
	ap, _ := netip.ParseAddrPort(a.String())
	return ap
}

func (b *Bind) Open(uint16) ([]conn.ReceiveFunc, uint16, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.pc != nil {
		return nil, 0, conn.ErrBindAlreadyOpen
	}
	pc, err := b.Listen()
	if err != nil {
		return nil, 0, err
	}
	b.pc = pc
	buf := make([]byte, 65536) // wireguard-go calls recv from one goroutine
	recv := func(packets [][]byte, sizes []int, eps []conn.Endpoint) (int, error) {
		for {
			n, a, err := pc.ReadFrom(buf)
			if err != nil {
				return 0, net.ErrClosed
			}
			m := b.P.decode(buf[:n])
			if m == nil {
				continue
			}
			sizes[0] = copy(packets[0], m)
			eps[0] = &endpoint{ap: toAP(a), addr: a}
			return 1, nil
		}
	}
	port := uint16(0)
	if u, ok := pc.LocalAddr().(*net.UDPAddr); ok {
		port = uint16(u.Port)
	}
	return []conn.ReceiveFunc{recv}, port, nil
}

func (b *Bind) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.pc == nil {
		return nil
	}
	err := b.pc.Close()
	b.pc = nil
	return err
}

func (b *Bind) SetMark(uint32) error { return nil }
func (b *Bind) BatchSize() int       { return 1 }

func (b *Bind) ParseEndpoint(s string) (conn.Endpoint, error) {
	ap, err := netip.ParseAddrPort(s)
	if err != nil {
		return nil, err
	}
	return &endpoint{ap: ap, addr: b.ToAddr(ap)}, nil
}

func (b *Bind) Send(bufs [][]byte, ep conn.Endpoint) error {
	b.mu.Lock()
	pc := b.pc
	b.mu.Unlock()
	if pc == nil {
		return net.ErrClosed
	}
	e, ok := ep.(*endpoint)
	if !ok {
		return errors.New("foreign endpoint")
	}
	for _, m := range bufs {
		if len(m) >= 4 && binary.LittleEndian.Uint32(m) == device.MessageInitiationType {
			for i := 0; i < b.P.Jc; i++ { // junk burst before each handshake
				n := b.P.Jmin
				if b.P.Jmax > b.P.Jmin {
					n += mrand.IntN(b.P.Jmax - b.P.Jmin + 1)
				}
				j := make([]byte, n)
				rand.Read(j)
				j[0] |= 0x40
				pc.WriteTo(j, e.addr)
			}
		}
		if _, err := pc.WriteTo(b.P.encode(m), e.addr); err != nil {
			return err
		}
	}
	return nil
}

// ---- keys and device ----------------------------------------------------

func GenKey() (priv, pub string) {
	var k [32]byte
	rand.Read(k[:])
	k[0] &= 248
	k[31] = (k[31] & 127) | 64
	p, _ := curve25519.X25519(k[:], curve25519.Basepoint)
	return base64.StdEncoding.EncodeToString(k[:]), base64.StdEncoding.EncodeToString(p)
}

func b64hex(s string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b) != 32 {
		return "", fmt.Errorf("bad key")
	}
	return hex.EncodeToString(b), nil
}

type Peer struct {
	PublicKey string // base64
	Endpoint  string // ip:port (client side); empty on server
	AllowedIP string // e.g. 10.77.1.22/32 or 0.0.0.0/0
	Keepalive int
}

// Start creates a TUN named dev and runs WireGuard on it until Close.
func Start(dev string, mtu int, b *Bind, privB64 string, peers []Peer, logf func(string, ...any)) (*device.Device, error) {
	td, err := tun.CreateTUN(dev, mtu)
	if err != nil {
		return nil, err
	}
	lg := &device.Logger{Verbosef: device.DiscardLogf, Errorf: func(f string, a ...any) { logf("wg: "+f, a...) }}
	d := device.NewDevice(td, b, lg)
	priv, err := b64hex(privB64)
	if err != nil {
		d.Close()
		return nil, err
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "private_key=%s\n", priv)
	for _, p := range peers {
		pub, err := b64hex(p.PublicKey)
		if err != nil {
			d.Close()
			return nil, err
		}
		fmt.Fprintf(&sb, "public_key=%s\nallowed_ip=%s\n", pub, p.AllowedIP)
		if p.Endpoint != "" {
			fmt.Fprintf(&sb, "endpoint=%s\n", p.Endpoint)
		}
		if p.Keepalive > 0 {
			fmt.Fprintf(&sb, "persistent_keepalive_interval=%d\n", p.Keepalive)
		}
	}
	if err = d.IpcSet(sb.String()); err != nil {
		d.Close()
		return nil, err
	}
	if err = d.Up(); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}
