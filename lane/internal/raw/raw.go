// Package raw carries FastLane's already-encrypted datagrams inside crafted
// IPv4 packets, so the stack rides over transports that a stateful filter
// treats differently from an ordinary UDP flow:
//
//   - mode "tcp" (raket-style): each datagram becomes the payload of a TCP
//     segment between the two real addresses. The kernel owns no socket for
//     the flow, so an nft rule drops the RST it would send for the peer's
//     segments; the segments themselves are ordinary TCP on the wire.
//
//   - mode "spoof": each datagram becomes a UDP (or ICMP echo) packet whose
//     source address is forged. Each side sends from its own spoof address to
//     the peer's real address and expects the peer's spoof address as source,
//     so a conntrack / fixed-source-IP filter sees two unrelated one-way flows
//     (the model Spoof Tunnel uses for the Jan-2026 whitelist firewall).
//
// Both modes expose a net.PacketConn with a single fixed peer, so the fastlane
// and noise stacks run over them unchanged (crypto and the TUN sit on top).
package raw

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sys/unix"
)

func atomicInc(p *uint32) uint32 { return atomic.AddUint32(p, 1) }

// Mode selects the on-wire shape.
type Mode int

const (
	TCP      Mode = iota // payload inside a TCP segment, real src/dst
	SpoofUDP             // payload inside a UDP datagram, forged source
	SpoofICMP            // payload inside an ICMP echo, forged source
)

// Config describes one end of a raw carrier.
type Config struct {
	Mode       Mode
	LocalReal  netip.Addr // this host's real address (source of sent packets, unless spoofing)
	PeerReal   netip.Addr // the peer's real address (destination of sent packets)
	LocalSpoof netip.Addr // forged source this host puts on sent packets (spoof modes)
	PeerSpoof  netip.Addr // forged source expected on received packets (spoof modes)
	LocalPort  uint16     // this host's port (tcp/udp)
	PeerPort   uint16     // the peer's port (tcp/udp)
	ICMPID     uint16     // identifier for ICMP echo
}

// peerAddr is the sentinel remote for the single-peer PacketConn.
type peerAddr struct{ s string }

func (p peerAddr) Network() string { return "raw" }
func (p peerAddr) String() string  { return p.s }

// Conn is a net.PacketConn with one fixed peer.
type Conn struct {
	cfg      Config
	send     int // raw socket, IP_HDRINCL
	recv     int // raw socket for the carried protocol
	peer     peerAddr
	seq, ack uint32
	mu       sync.Mutex
	rdl      time.Time
	closed   chan struct{}
	once     sync.Once
}

func proto(m Mode) int {
	switch m {
	case TCP:
		return unix.IPPROTO_TCP
	case SpoofICMP:
		return unix.IPPROTO_ICMP
	default:
		return unix.IPPROTO_UDP
	}
}

// Open creates the sockets for one end. bindRecv is the real address the recv
// socket binds to (so only this host's traffic is seen); "" binds to all.
func Open(cfg Config) (*Conn, error) {
	if !cfg.LocalReal.Is4() || !cfg.PeerReal.Is4() {
		return nil, errors.New("raw: needs IPv4 real addresses")
	}
	p := proto(cfg.Mode)
	send, err := unix.Socket(unix.AF_INET, unix.SOCK_RAW, unix.IPPROTO_RAW)
	if err != nil {
		return nil, fmt.Errorf("raw send socket: %w", err)
	}
	if err := unix.SetsockoptInt(send, unix.IPPROTO_IP, unix.IP_HDRINCL, 1); err != nil {
		unix.Close(send)
		return nil, err
	}
	recv, err := unix.Socket(unix.AF_INET, unix.SOCK_RAW, p)
	if err != nil {
		unix.Close(send)
		return nil, fmt.Errorf("raw recv socket: %w", err)
	}
	// Bind the recv socket to the real local address so we only capture our
	// own flow and not every TCP/UDP packet on the host.
	sa := &unix.SockaddrInet4{}
	copy(sa.Addr[:], cfg.LocalReal.AsSlice())
	_ = unix.Bind(recv, sa) // best effort; a bound raw socket still gets full IP headers
	c := &Conn{cfg: cfg, send: send, recv: recv, peer: peerAddr{cfg.PeerReal.String()}, closed: make(chan struct{})}
	c.seq, c.ack = 1, 0
	return c, nil
}

func (c *Conn) Close() error {
	c.once.Do(func() {
		close(c.closed)
		unix.Close(c.send)
		unix.Close(c.recv)
	})
	return nil
}

func (c *Conn) LocalAddr() net.Addr                { return peerAddr{c.cfg.LocalReal.String()} }
func (c *Conn) SetWriteDeadline(t time.Time) error { return nil }
func (c *Conn) SetDeadline(t time.Time) error      { return c.SetReadDeadline(t) }

func (c *Conn) SetReadDeadline(t time.Time) error {
	c.mu.Lock()
	c.rdl = t
	c.mu.Unlock()
	return nil
}

// WriteTo crafts one packet carrying b. addr is ignored: the peer is fixed.
func (c *Conn) WriteTo(b []byte, _ net.Addr) (int, error) {
	src := c.cfg.LocalReal
	if c.cfg.Mode == SpoofUDP || c.cfg.Mode == SpoofICMP {
		src = c.cfg.LocalSpoof
	}
	var pkt []byte
	switch c.cfg.Mode {
	case TCP:
		c.mu.Lock()
		seq := c.seq
		c.seq += uint32(len(b))
		ack := c.ack
		c.mu.Unlock()
		pkt = buildIPv4(src, c.cfg.PeerReal, unix.IPPROTO_TCP, tcpSegment(src, c.cfg.PeerReal, c.cfg.LocalPort, c.cfg.PeerPort, seq, ack, b))
	case SpoofUDP:
		pkt = buildIPv4(src, c.cfg.PeerReal, unix.IPPROTO_UDP, udpDatagram(src, c.cfg.PeerReal, c.cfg.LocalPort, c.cfg.PeerPort, b))
	case SpoofICMP:
		pkt = buildIPv4(src, c.cfg.PeerReal, unix.IPPROTO_ICMP, icmpEcho(c.cfg.ICMPID, b))
	}
	var da unix.SockaddrInet4
	copy(da.Addr[:], c.cfg.PeerReal.AsSlice())
	if err := unix.Sendto(c.send, pkt, 0, &da); err != nil {
		return 0, err
	}
	return len(b), nil
}

// ReadFrom returns the payload of the next matching packet.
func (c *Conn) ReadFrom(b []byte) (int, net.Addr, error) {
	buf := make([]byte, 65535)
	for {
		select {
		case <-c.closed:
			return 0, nil, net.ErrClosed
		default:
		}
		c.mu.Lock()
		dl := c.rdl
		c.mu.Unlock()
		if !dl.IsZero() {
			tv := unix.NsecToTimeval(time.Until(dl).Nanoseconds())
			if time.Until(dl) <= 0 {
				return 0, nil, timeoutErr{}
			}
			_ = unix.SetsockoptTimeval(c.recv, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &tv)
		}
		n, _, err := unix.Recvfrom(c.recv, buf, 0)
		if err != nil {
			if err == unix.EAGAIN || err == unix.EWOULDBLOCK {
				return 0, nil, timeoutErr{}
			}
			select {
			case <-c.closed:
				return 0, nil, net.ErrClosed
			default:
			}
			continue
		}
		payload, ok := c.match(buf[:n])
		if !ok {
			continue
		}
		return copy(b, payload), c.peer, nil
	}
}

// match validates a received IPv4 packet against the flow and returns the
// carried payload.
func (c *Conn) match(ip []byte) ([]byte, bool) {
	if len(ip) < 20 || ip[0]>>4 != 4 {
		return nil, false
	}
	ihl := int(ip[0]&0x0f) * 4
	if ihl < 20 || len(ip) < ihl {
		return nil, false
	}
	src := netip.AddrFrom4([4]byte{ip[12], ip[13], ip[14], ip[15]})
	wantSrc := c.cfg.PeerReal
	if c.cfg.Mode == SpoofUDP || c.cfg.Mode == SpoofICMP {
		wantSrc = c.cfg.PeerSpoof
	}
	if src != wantSrc {
		return nil, false
	}
	l4 := ip[ihl:]
	switch c.cfg.Mode {
	case TCP:
		if len(l4) < 20 {
			return nil, false
		}
		sport := binary.BigEndian.Uint16(l4[0:])
		dport := binary.BigEndian.Uint16(l4[2:])
		if sport != c.cfg.PeerPort || dport != c.cfg.LocalPort {
			return nil, false
		}
		doff := int(l4[12]>>4) * 4
		if doff < 20 || len(l4) < doff {
			return nil, false
		}
		seq := binary.BigEndian.Uint32(l4[4:])
		data := l4[doff:]
		if len(data) == 0 {
			return nil, false
		}
		c.mu.Lock()
		c.ack = seq + uint32(len(data)) // loosely track for plausible ack numbers
		c.mu.Unlock()
		return data, true
	case SpoofUDP:
		if len(l4) < 8 {
			return nil, false
		}
		sport := binary.BigEndian.Uint16(l4[0:])
		dport := binary.BigEndian.Uint16(l4[2:])
		if sport != c.cfg.PeerPort || dport != c.cfg.LocalPort {
			return nil, false
		}
		ulen := int(binary.BigEndian.Uint16(l4[4:]))
		if ulen < 8 || ulen > len(l4) {
			return nil, false
		}
		return l4[8:ulen], true
	case SpoofICMP:
		if len(l4) < 8 || l4[0] != 8 { // echo request both ways
			return nil, false
		}
		if binary.BigEndian.Uint16(l4[4:]) != c.cfg.ICMPID {
			return nil, false
		}
		return l4[8:], true
	}
	return nil, false
}

type timeoutErr struct{}

func (timeoutErr) Error() string   { return "i/o timeout" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }

// ---- header construction -------------------------------------------------

func checksum(b []byte) uint16 {
	var s uint32
	for i := 0; i+1 < len(b); i += 2 {
		s += uint32(b[i])<<8 | uint32(b[i+1])
	}
	if len(b)%2 == 1 {
		s += uint32(b[len(b)-1]) << 8
	}
	for s>>16 != 0 {
		s = (s & 0xffff) + (s >> 16)
	}
	return ^uint16(s)
}

var ipID uint32

func buildIPv4(src, dst netip.Addr, proto int, payload []byte) []byte {
	total := 20 + len(payload)
	h := make([]byte, total)
	h[0] = 0x45
	binary.BigEndian.PutUint16(h[2:], uint16(total))
	id := uint16(atomicInc(&ipID))
	binary.BigEndian.PutUint16(h[4:], id)
	h[8] = 64 // TTL
	h[9] = byte(proto)
	copy(h[12:16], src.AsSlice())
	copy(h[16:20], dst.AsSlice())
	binary.BigEndian.PutUint16(h[10:], checksum(h[:20]))
	copy(h[20:], payload)
	// The kernel (with IP_HDRINCL) recomputes the IP checksum and byte order of
	// length/id on some systems; leaving a correct header is safe either way.
	return h
}

func pseudoSum(src, dst netip.Addr, proto int, l4 []byte) uint32 {
	var ph [12]byte
	copy(ph[0:4], src.AsSlice())
	copy(ph[4:8], dst.AsSlice())
	ph[9] = byte(proto)
	binary.BigEndian.PutUint16(ph[10:], uint16(len(l4)))
	var s uint32
	for i := 0; i < 12; i += 2 {
		s += uint32(ph[i])<<8 | uint32(ph[i+1])
	}
	return s
}

func fold(s uint32) uint16 {
	for s>>16 != 0 {
		s = (s & 0xffff) + (s >> 16)
	}
	return ^uint16(s)
}

func sumBytes(s uint32, b []byte) uint32 {
	for i := 0; i+1 < len(b); i += 2 {
		s += uint32(b[i])<<8 | uint32(b[i+1])
	}
	if len(b)%2 == 1 {
		s += uint32(b[len(b)-1]) << 8
	}
	return s
}

func tcpSegment(src, dst netip.Addr, sport, dport uint16, seq, ack uint32, data []byte) []byte {
	seg := make([]byte, 20+len(data))
	binary.BigEndian.PutUint16(seg[0:], sport)
	binary.BigEndian.PutUint16(seg[2:], dport)
	binary.BigEndian.PutUint32(seg[4:], seq)
	binary.BigEndian.PutUint32(seg[8:], ack)
	seg[12] = 5 << 4       // data offset 5 words
	seg[13] = 0x18         // PSH|ACK
	binary.BigEndian.PutUint16(seg[14:], 0xffff) // window
	copy(seg[20:], data)
	binary.BigEndian.PutUint16(seg[16:], fold(sumBytes(pseudoSum(src, dst, unix.IPPROTO_TCP, seg), seg)))
	return seg
}

func udpDatagram(src, dst netip.Addr, sport, dport uint16, data []byte) []byte {
	d := make([]byte, 8+len(data))
	binary.BigEndian.PutUint16(d[0:], sport)
	binary.BigEndian.PutUint16(d[2:], dport)
	binary.BigEndian.PutUint16(d[4:], uint16(len(d)))
	copy(d[8:], data)
	cs := fold(sumBytes(pseudoSum(src, dst, unix.IPPROTO_UDP, d), d))
	if cs == 0 {
		cs = 0xffff
	}
	binary.BigEndian.PutUint16(d[6:], cs)
	return d
}

func icmpEcho(id uint16, data []byte) []byte {
	m := make([]byte, 8+len(data))
	m[0] = 8 // echo request
	binary.BigEndian.PutUint16(m[4:], id)
	copy(m[8:], data)
	binary.BigEndian.PutUint16(m[2:], checksum(m))
	return m
}
