package shim

import (
	"errors"
	"net"
	"net/netip"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/net/ipv4"
	"golang.org/x/sys/unix"
)

// BatchConn is a datagram socket that moves many packets per call.
type BatchConn interface {
	net.PacketConn
	// ReadBatch fills r with at least one packet.
	ReadBatch(r *Rx) error
	WriteBatch(pkts [][]byte, to net.Addr) error
}

// From is where a packet came from. Key identifies the sender cheaply.
type From struct {
	Key  netip.AddrPort
	Addr net.Addr
}

// KeyOf returns the key of an address.
func KeyOf(a net.Addr) netip.AddrPort {
	switch v := a.(type) {
	case *net.UDPAddr:
		ap := v.AddrPort()
		return netip.AddrPortFrom(ap.Addr().Unmap(), ap.Port())
	case *net.IPAddr:
		ip, _ := netip.AddrFromSlice(v.IP)
		return netip.AddrPortFrom(ip.Unmap(), 1)
	}
	return netip.AddrPort{} // a wire with one fixed peer
}

// Rx holds received packets. They stay valid until the Rx is read into again,
// or, if it came from a pool, until everyone who holds it released it.
type Rx struct {
	Pkts [][]byte
	From []From

	msgs []ipv4.Message
	refs atomic.Int32
	pool *RxPool
}

func (r *Rx) reset() { r.Pkts, r.From = r.Pkts[:0], r.From[:0] }

func (r *Rx) add(p []byte, f From) { r.Pkts, r.From = append(r.Pkts, p), append(r.From, f) }

// Hold adds n holders.
func (r *Rx) Hold(n int) { r.refs.Add(int32(n)) }

// Release gives r back to its pool when the last holder calls it.
func (r *Rx) Release() {
	if r.refs.Add(-1) == 0 && r.pool != nil {
		r.pool.free <- r
	}
}

// RxPool bounds the memory of packets that were received but not handled yet.
type RxPool struct {
	free chan *Rx
	mu   sync.Mutex
	left int
}

func NewRxPool(n int) *RxPool { return &RxPool{free: make(chan *Rx, n), left: n} }

// Get returns an Rx with one holder. It waits while all are in use.
func (p *RxPool) Get() *Rx {
	var r *Rx
	select {
	case r = <-p.free:
	default:
		p.mu.Lock()
		if p.left > 0 {
			p.left--
			r = &Rx{pool: p}
		}
		p.mu.Unlock()
		if r == nil {
			r = <-p.free
		}
	}
	r.refs.Store(1)
	return r
}

// Batched returns pc itself if it can move batches, else a wrapper: a fast one
// for UDP and ICMP sockets, one packet at a time for any other.
func Batched(pc net.PacketConn) BatchConn {
	switch c := pc.(type) {
	case BatchConn:
		return c
	case *net.UDPConn:
		return newSockConn(c, true)
	case *net.IPConn:
		return newSockConn(c, false)
	}
	return single{pc}
}

type single struct{ net.PacketConn }

func (s single) ReadBatch(r *Rx) error {
	r.reset()
	if len(r.msgs) == 0 {
		r.msgs = []ipv4.Message{{Buffers: [][]byte{make([]byte, 65536)}}}
	}
	b := r.msgs[0].Buffers[0]
	n, a, err := s.ReadFrom(b)
	if err == nil {
		r.add(b[:n], From{KeyOf(a), a})
	}
	return err
}

func (s single) WriteBatch(pkts [][]byte, to net.Addr) error {
	for _, p := range pkts {
		if _, err := s.WriteTo(p, to); err != nil {
			return err
		}
	}
	return nil
}

// sockConn is a kernel socket read with recvmmsg and written with sendmmsg.
// UDP also uses segmentation offload: one message carries up to 64 packets of
// the same size, and received ones come merged the same way.
type sockConn struct {
	net.PacketConn
	p    *ipv4.PacketConn
	udp  bool
	gro  bool
	gso  atomic.Bool
	last atomic.Pointer[From] // saves an allocation per packet
}

func newSockConn(pc net.PacketConn, udp bool) *sockConn {
	c := &sockConn{PacketConn: pc, p: ipv4.NewPacketConn(pc), udp: udp}
	if rc, err := pc.(syscall.Conn).SyscallConn(); err == nil && udp {
		rc.Control(func(fd uintptr) {
			_, err := unix.GetsockoptInt(int(fd), unix.IPPROTO_UDP, unix.UDP_SEGMENT)
			c.gso.Store(err == nil)
			c.gro = unix.SetsockoptInt(int(fd), unix.IPPROTO_UDP, unix.UDP_GRO, 1) == nil
		})
	}
	return c
}

const (
	groMsgs   = 8  // 64 KB each
	plainMsgs = 64 // one packet each
	plainSize = 9216
	oobSize   = 64
)

// ReadFrom must not be used together with UDP_GRO, which merges packets.
func (c *sockConn) ReadFrom(b []byte) (int, net.Addr, error) {
	if c.gro {
		return 0, nil, errors.New("shim: use ReadBatch")
	}
	return c.PacketConn.ReadFrom(b)
}

// recv reads messages into r, which keeps the memory for the next call.
func (r *Rx) recv(p *ipv4.PacketConn, msgs, size, oob int) ([]ipv4.Message, error) {
	r.reset()
	if len(r.msgs) == 0 {
		r.msgs = make([]ipv4.Message, msgs)
		for i := range r.msgs {
			r.msgs[i] = ipv4.Message{Buffers: [][]byte{make([]byte, size)}, OOB: make([]byte, oob)}
		}
	}
	n, err := p.ReadBatch(r.msgs, 0)
	return r.msgs[:max(n, 0)], err
}

// Recv fills r from a raw socket. The packets begin with their IP header.
func (r *Rx) Recv(p *ipv4.PacketConn) error {
	ms, err := r.recv(p, plainMsgs, plainSize, 0)
	for i := range ms {
		r.add(ms[i].Buffers[0][:ms[i].N], From{Addr: ms[i].Addr})
	}
	return err
}

func (c *sockConn) ReadBatch(r *Rx) error {
	for {
		if !c.udp {
			if err := r.Recv(c.p); err != nil {
				return err
			}
			n := 0
			for i, b := range r.Pkts {
				if len(b) > 20 && len(b) > int(b[0]&15)*4 {
					r.Pkts[n], r.From[n] = b[int(b[0]&15)*4:], c.from(r.From[i].Addr)
					n++
				}
			}
			r.Pkts, r.From = r.Pkts[:n], r.From[:n]
		} else {
			msgs, size := plainMsgs, plainSize
			if c.gro {
				msgs, size = groMsgs, 65536
			}
			ms, err := r.recv(c.p, msgs, size, oobSize)
			if err != nil {
				return err
			}
			for i := range ms {
				m := &ms[i]
				if m.N == 0 || m.Addr == nil {
					continue
				}
				b, f := m.Buffers[0][:m.N], c.from(m.Addr)
				seg := len(b)
				if c.gro {
					seg = groSize(m.OOB[:m.NN], seg)
				}
				for len(b) > seg {
					r.add(b[:seg:seg], f)
					b = b[seg:]
				}
				r.add(b, f)
			}
		}
		if len(r.Pkts) > 0 {
			return nil
		}
	}
}

func (c *sockConn) from(a net.Addr) From {
	k := KeyOf(a)
	if l := c.last.Load(); l != nil && l.Key == k {
		return *l
	}
	f := From{k, a}
	c.last.Store(&f)
	return f
}

func groSize(oob []byte, all int) int {
	for len(oob) >= unix.SizeofCmsghdr {
		h, data, rest, err := unix.ParseOneSocketControlMessage(oob)
		if err != nil {
			break
		}
		if h.Level == unix.SOL_UDP && h.Type == unix.UDP_GRO && len(data) >= 2 {
			if n := int(*(*uint16)(unsafe.Pointer(&data[0]))); n > 0 {
				return n
			}
		}
		oob = rest
	}
	return all
}

const (
	maxSegs  = 64    // packets in one UDP_SEGMENT message (older kernels allow no more)
	maxGSO   = 65000 // bytes in one
	maxSends = 128   // messages in one system call
)

type txState struct {
	msgs [maxSends]ipv4.Message
	oob  [maxSends][]byte
}

var txStates = sync.Pool{New: func() any {
	t := &txState{}
	for i := range t.oob {
		o := make([]byte, unix.CmsgSpace(2))
		h := (*unix.Cmsghdr)(unsafe.Pointer(&o[0]))
		h.Level, h.Type = unix.SOL_UDP, unix.UDP_SEGMENT
		h.SetLen(unix.CmsgLen(2))
		t.oob[i] = o
	}
	return t
}}

func (c *sockConn) WriteBatch(pkts [][]byte, to net.Addr) error {
	if len(pkts) == 1 {
		_, err := c.WriteTo(pkts[0], to)
		return err
	}
	t := txStates.Get().(*txState)
	defer func() {
		for i := range t.msgs {
			t.msgs[i] = ipv4.Message{}
		}
		txStates.Put(t)
	}()
	for len(pkts) > 0 {
		gso := c.gso.Load()
		n, used := 0, 0
		var first [maxSends]int // the packet each message starts with
		for n < maxSends && used < len(pkts) {
			k := 1
			size := len(pkts[used])
			if gso && size > 0 {
				k = run(pkts[used:])
			}
			m := &t.msgs[n]
			*m = ipv4.Message{Buffers: pkts[used : used+k : used+k], Addr: to}
			if k > 1 {
				*(*uint16)(unsafe.Pointer(&t.oob[n][unix.CmsgLen(0)])) = uint16(size)
				m.OOB = t.oob[n]
			}
			first[n] = used
			used += k
			n++
		}
		sent := 0
		for sent < n {
			k, err := c.p.WriteBatch(t.msgs[sent:n], 0)
			if k > 0 {
				sent += k
				continue
			}
			if err == nil {
				err = os.ErrInvalid
			}
			if t.msgs[sent].OOB != nil && (errors.Is(err, unix.EIO) || errors.Is(err, unix.EINVAL) || errors.Is(err, unix.EMSGSIZE) || errors.Is(err, unix.EOPNOTSUPP)) {
				break // this path or network card cannot segment: send one by one from here
			}
			return err
		}
		if sent < n {
			c.gso.Store(false)
			used = first[sent]
		}
		pkts = pkts[used:]
	}
	return nil
}

// run counts the packets from the start that fit in one UDP_SEGMENT message:
// all of the same size, except that the last may be shorter.
func run(pkts [][]byte) int {
	size, total := len(pkts[0]), len(pkts[0])
	k := 1
	for k < len(pkts) && k < maxSegs {
		l := len(pkts[k])
		if l > size || l == 0 || total+l > maxGSO {
			break
		}
		total += l
		k++
		if l < size {
			break
		}
	}
	return k
}
