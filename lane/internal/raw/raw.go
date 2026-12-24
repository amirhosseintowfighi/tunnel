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
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/net/bpf"
	"golang.org/x/net/ipv4"
	"golang.org/x/sys/unix"

	"lane/internal/facade"
	"lane/internal/ops"
	"lane/internal/shim"
)

// Mode selects the on-wire shape.
type Mode int

const (
	TCP       Mode = iota // payload inside a TCP segment, real src/dst
	SpoofUDP              // payload inside a UDP datagram, forged source
	SpoofICMP             // payload inside an ICMP echo, forged source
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
	send     *os.File // raw socket, IP_HDRINCL
	recv     *os.File // raw socket for the carried protocol
	sendRC   syscall.RawConn
	peer     peerAddr
	seq, ack uint32
	mu       sync.Mutex

	in, out   *ipv4.PacketConn // the same sockets, for batches
	inC, outC net.PacketConn
	dst       *net.IPAddr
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
	// Non-blocking sockets behind os.File use Go's poller: deadlines work and
	// Close wakes a pending read.
	const typ = unix.SOCK_RAW | unix.SOCK_NONBLOCK | unix.SOCK_CLOEXEC
	send, err := unix.Socket(unix.AF_INET, typ, unix.IPPROTO_RAW)
	if err != nil {
		return nil, fmt.Errorf("raw send socket: %w", err)
	}
	sf := os.NewFile(uintptr(send), "raw-send")
	if err := unix.SetsockoptInt(send, unix.IPPROTO_IP, unix.IP_HDRINCL, 1); err != nil {
		sf.Close()
		return nil, err
	}
	recv, err := unix.Socket(unix.AF_INET, typ, proto(cfg.Mode))
	if err != nil {
		sf.Close()
		return nil, fmt.Errorf("raw recv socket: %w", err)
	}
	rf := os.NewFile(uintptr(recv), "raw-recv")
	// Bind the recv socket to the real local address so we only capture our
	// own flow and not every TCP/UDP packet on the host.
	sa := &unix.SockaddrInet4{Addr: cfg.LocalReal.As4()}
	_ = unix.Bind(recv, sa) // best effort; a bound raw socket still gets full IP headers
	ops.BigBuffers(sf)
	ops.BigBuffers(rf)
	rc, err := sf.SyscallConn()
	if err != nil {
		sf.Close()
		rf.Close()
		return nil, err
	}
	c := &Conn{cfg: cfg, send: sf, recv: rf, sendRC: rc, peer: peerAddr{cfg.PeerReal.String()}, seq: 1,
		dst: &net.IPAddr{IP: cfg.PeerReal.AsSlice()}}
	if c.inC, err = net.FilePacketConn(rf); err == nil {
		c.outC, err = net.FilePacketConn(sf)
	}
	if err != nil {
		c.Close()
		return nil, err
	}
	c.in, c.out = ipv4.NewPacketConn(c.inC), ipv4.NewPacketConn(c.outC)
	if f, err := filter(cfg); err == nil {
		c.in.SetBPF(f) // best effort: match checks again
	}
	return c, nil
}

// Close releases the sockets; a pending ReadFrom returns net.ErrClosed.
func (c *Conn) Close() error {
	for _, x := range []net.PacketConn{c.inC, c.outC} {
		if x != nil {
			x.Close()
		}
	}
	c.send.Close()
	return c.recv.Close()
}

func (c *Conn) LocalAddr() net.Addr                { return peerAddr{c.cfg.LocalReal.String()} }
func (c *Conn) SetWriteDeadline(t time.Time) error { return nil }
func (c *Conn) SetDeadline(t time.Time) error      { return c.SetReadDeadline(t) }

func (c *Conn) SetReadDeadline(t time.Time) error { return c.recv.SetReadDeadline(t) }

// filter makes the kernel drop what is not ours. A raw socket otherwise gets a
// copy of all TCP (or UDP, ICMP) traffic of the server.
func filter(cfg Config) ([]bpf.RawInstruction, error) {
	src := cfg.PeerReal
	if cfg.Mode != TCP {
		src = cfg.PeerSpoof
	}
	off, val := uint32(0), uint32(cfg.PeerPort)<<16|uint32(cfg.LocalPort) // source and destination port
	size := 4
	if cfg.Mode == SpoofICMP {
		off, val, size = 4, uint32(cfg.ICMPID), 2
	}
	a := src.As4()
	return bpf.Assemble([]bpf.Instruction{
		bpf.LoadAbsolute{Off: 12, Size: 4},
		bpf.JumpIf{Cond: bpf.JumpEqual, Val: binary.BigEndian.Uint32(a[:]), SkipFalse: 4},
		bpf.LoadMemShift{Off: 0},
		bpf.LoadIndirect{Off: off, Size: size},
		bpf.JumpIf{Cond: bpf.JumpEqual, Val: val, SkipFalse: 1},
		bpf.RetConstant{Val: 0xffff},
		bpf.RetConstant{Val: 0},
	})
}

// headers is the room in front of the payload.
const headers = 40

// craft makes the packet that carries b, in the memory of buf if it is enough.
func (c *Conn) craft(buf, b []byte) []byte {
	src := c.cfg.LocalReal
	if c.cfg.Mode != TCP {
		src = c.cfg.LocalSpoof
	}
	l4, proto := 8, proto(c.cfg.Mode)
	if c.cfg.Mode == TCP {
		l4 = 20
	}
	total := 20 + l4 + len(b)
	if cap(buf) < total {
		buf = make([]byte, total)
	}
	p := buf[:total]
	clear(p[:20+l4])
	copy(p[20+l4:], b)
	seg := p[20:]
	switch c.cfg.Mode {
	case TCP:
		c.mu.Lock()
		seq, ack := c.seq, c.ack
		c.seq += uint32(len(b))
		c.mu.Unlock()
		putTCP(seg, c.cfg.LocalPort, c.cfg.PeerPort, seq, ack)
	case SpoofUDP:
		putUDP(seg, c.cfg.LocalPort, c.cfg.PeerPort)
	case SpoofICMP:
		putICMP(seg, c.cfg.ICMPID)
	}
	setL4Checksum(src, c.cfg.PeerReal, proto, seg)
	putIPv4(p, src, c.cfg.PeerReal, proto)
	return p
}

// WriteTo crafts one packet carrying b. addr is ignored: the peer is fixed.
func (c *Conn) WriteTo(b []byte, _ net.Addr) (int, error) {
	pkt := c.craft(nil, b)
	da := &unix.SockaddrInet4{Addr: c.cfg.PeerReal.As4()}
	var serr error
	err := c.sendRC.Write(func(fd uintptr) bool {
		serr = unix.Sendto(int(fd), pkt, 0, da)
		return serr != unix.EAGAIN
	})
	if err != nil {
		return 0, net.ErrClosed
	}
	if serr != nil {
		return 0, serr
	}
	return len(b), nil
}

type txBatch struct {
	mem  [128][]byte
	msgs [128]ipv4.Message
}

var txBatches = sync.Pool{New: func() any { return &txBatch{} }}

// WriteBatch is WriteTo for many packets at a time.
func (c *Conn) WriteBatch(pkts [][]byte, _ net.Addr) error {
	t := txBatches.Get().(*txBatch)
	defer txBatches.Put(t)
	for len(pkts) > 0 {
		n := min(len(pkts), len(t.msgs))
		for i, b := range pkts[:n] {
			if cap(t.mem[i]) < headers+len(b) {
				t.mem[i] = make([]byte, max(2048, headers+len(b)))
			}
			t.msgs[i] = ipv4.Message{Buffers: [][]byte{c.craft(t.mem[i], b)}, Addr: c.dst}
		}
		for sent := 0; sent < n; {
			k, err := c.out.WriteBatch(t.msgs[sent:n], 0)
			if err != nil {
				return err
			}
			sent += k
		}
		pkts = pkts[n:]
	}
	return nil
}

// ReadBatch is ReadFrom for many packets at a time.
func (c *Conn) ReadBatch(r *shim.Rx) error {
	for {
		if err := r.Recv(c.in); err != nil {
			return err
		}
		n := 0
		for _, p := range r.Pkts {
			if b, ok := c.match(p); ok && len(b) > 0 {
				r.Pkts[n], r.From[n] = b, shim.From{Addr: c.peer}
				n++
			}
		}
		if r.Pkts, r.From = r.Pkts[:n], r.From[:n]; n > 0 {
			return nil
		}
	}
}

// ReadFrom returns the payload of the next matching packet.
func (c *Conn) ReadFrom(b []byte) (int, net.Addr, error) {
	bp := bufs.Get().(*[]byte)
	defer bufs.Put(bp)
	for {
		n, err := c.recv.Read(*bp)
		switch {
		case errors.Is(err, os.ErrClosed):
			return 0, nil, net.ErrClosed
		case errors.Is(err, os.ErrDeadlineExceeded):
			return 0, nil, os.ErrDeadlineExceeded // a net.Error with Timeout() true
		case err != nil:
			return 0, nil, err
		}
		if payload, ok := c.match((*bp)[:n]); ok {
			return copy(b, payload), c.peer, nil
		}
	}
}

var bufs = sync.Pool{New: func() any { b := make([]byte, 65535); return &b }}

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

// ---- header construction -------------------------------------------------

// The put functions write a header in front of the payload that is already in
// place; the rest of the header must be zero.

var ipID atomic.Uint32

func putIPv4(p []byte, src, dst netip.Addr, proto int) {
	p[0] = 0x45
	binary.BigEndian.PutUint16(p[2:], uint16(len(p)))
	binary.BigEndian.PutUint16(p[4:], uint16(ipID.Add(1)))
	p[8] = 64 // TTL
	p[9] = byte(proto)
	s, d := src.As4(), dst.As4()
	copy(p[12:16], s[:])
	copy(p[16:20], d[:])
	// The kernel (with IP_HDRINCL) recomputes the checksum on some systems; a
	// correct header is safe either way.
	binary.BigEndian.PutUint16(p[10:], facade.Checksum(p[:20], 0))
}

func putTCP(seg []byte, sport, dport uint16, seq, ack uint32) {
	binary.BigEndian.PutUint16(seg[0:], sport)
	binary.BigEndian.PutUint16(seg[2:], dport)
	binary.BigEndian.PutUint32(seg[4:], seq)
	binary.BigEndian.PutUint32(seg[8:], ack)
	seg[12] = 5 << 4                             // data offset 5 words
	seg[13] = 0x18                               // PSH|ACK
	binary.BigEndian.PutUint16(seg[14:], 0xffff) // window
}

func putUDP(d []byte, sport, dport uint16) {
	binary.BigEndian.PutUint16(d[0:], sport)
	binary.BigEndian.PutUint16(d[2:], dport)
	binary.BigEndian.PutUint16(d[4:], uint16(len(d)))
}

func putICMP(m []byte, id uint16) {
	m[0] = 8 // echo request
	binary.BigEndian.PutUint16(m[4:], id)
}

// l4Sum is the checksum of a segment including, except for ICMP, the pseudo
// header.
func l4Sum(src, dst netip.Addr, proto int, l4 []byte) uint16 {
	var ps uint32
	if proto != unix.IPPROTO_ICMP {
		for _, a := range [2]netip.Addr{src, dst} {
			b := a.As4()
			ps += uint32(binary.BigEndian.Uint16(b[0:])) + uint32(binary.BigEndian.Uint16(b[2:]))
		}
		ps += uint32(proto) + uint32(len(l4))
	}
	return facade.Checksum(l4, ps)
}

func setL4Checksum(src, dst netip.Addr, proto int, l4 []byte) {
	cs := l4Sum(src, dst, proto, l4)
	switch proto {
	case unix.IPPROTO_TCP:
		binary.BigEndian.PutUint16(l4[16:], cs)
	case unix.IPPROTO_UDP:
		if cs == 0 {
			cs = 0xffff
		}
		binary.BigEndian.PutUint16(l4[6:], cs)
	case unix.IPPROTO_ICMP:
		binary.BigEndian.PutUint16(l4[2:], cs)
	}
}

func buildIPv4(src, dst netip.Addr, proto int, payload []byte) []byte {
	p := make([]byte, 20+len(payload))
	copy(p[20:], payload)
	putIPv4(p, src, dst, proto)
	return p
}

func tcpSegment(src, dst netip.Addr, sport, dport uint16, seq, ack uint32, data []byte) []byte {
	seg := make([]byte, 20+len(data))
	copy(seg[20:], data)
	putTCP(seg, sport, dport, seq, ack)
	setL4Checksum(src, dst, unix.IPPROTO_TCP, seg)
	return seg
}

func udpDatagram(src, dst netip.Addr, sport, dport uint16, data []byte) []byte {
	d := make([]byte, 8+len(data))
	copy(d[8:], data)
	putUDP(d, sport, dport)
	setL4Checksum(src, dst, unix.IPPROTO_UDP, d)
	return d
}

func icmpEcho(id uint16, data []byte) []byte {
	m := make([]byte, 8+len(data))
	copy(m[8:], data)
	putICMP(m, id)
	setL4Checksum(netip.Addr{}, netip.Addr{}, unix.IPPROTO_ICMP, m)
	return m
}
