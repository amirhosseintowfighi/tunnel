// Package shim composes datagram sockets: a codec wrapper that applies a
// facade to every packet, a splitter that shares one socket between two
// protocols, and a per-remote demultiplexer that lets pion/dtls serve many
// peers over any PacketConn.
package shim

import (
	"net"
	"sync"
	"time"

	"lane/internal/facade"
)

// Conn applies a facade to a PacketConn. Reply=true on the server side.
type Conn struct {
	net.PacketConn
	F     facade.Facade
	Reply bool
}

// bufs saves allocating (and clearing) 64 KB for every packet.
var bufs = sync.Pool{New: func() any { b := make([]byte, 65536); return &b }}

func (c *Conn) ReadFrom(b []byte) (int, net.Addr, error) {
	bp := bufs.Get().(*[]byte)
	defer bufs.Put(bp)
	buf := *bp
	for {
		n, a, err := c.PacketConn.ReadFrom(buf)
		if err != nil {
			return 0, nil, err
		}
		if p, ok := c.F.Unwrap(buf[:n]); ok {
			return copy(b, p), a, nil
		}
	}
}

func (c *Conn) WriteTo(b []byte, a net.Addr) (int, error) {
	w, err := c.F.Wrap(b, c.Reply)
	if err != nil {
		return 0, err
	}
	if _, err = c.PacketConn.WriteTo(w, a); err != nil {
		return 0, err
	}
	return len(b), nil
}

// ---- Split ---------------------------------------------------------------

type pkt struct {
	b []byte
	a net.Addr
}

// Part is one branch of a split socket. Closing a part only detaches that
// branch; the shared socket is closed by its owner.
type Part struct {
	s    *splitter
	idx  int
	in   chan pkt
	done chan struct{}
	once sync.Once
}

type splitter struct {
	net.PacketConn
	mu    sync.Mutex
	parts []*Part
	dead  bool // the shared socket failed or was closed
}

func (s *splitter) newPart(i int) *Part {
	return &Part{s: s, idx: i, in: make(chan pkt, 4096), done: make(chan struct{})}
}

// Reopen returns a fresh part for the same branch, for a carrier that starts
// again on the shared socket. p stops receiving.
func (p *Part) Reopen() *Part {
	p.Close()
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	n := p.s.newPart(p.idx)
	if p.s.dead {
		close(n.in)
	}
	p.s.parts[p.idx] = n
	return n
}

// Dead reports whether the shared socket no longer works.
func (p *Part) Dead() bool {
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	return p.s.dead
}

// SplitN routes each incoming packet to parts[classify(first byte)]; an
// out-of-range index drops the packet. Writes go straight to the inner socket.
func SplitN(pc net.PacketConn, n int, classify func(first byte) int) []*Part {
	s := &splitter{PacketConn: pc}
	for i := 0; i < n; i++ {
		s.parts = append(s.parts, s.newPart(i))
	}
	out := append([]*Part(nil), s.parts...)
	go func() {
		buf := make([]byte, 65536)
		for {
			k, a, err := pc.ReadFrom(buf)
			if err != nil {
				s.mu.Lock()
				s.dead = true
				for _, p := range s.parts {
					close(p.in)
				}
				s.mu.Unlock()
				return
			}
			if k == 0 {
				continue
			}
			i := classify(buf[0])
			if i < 0 || i >= n {
				continue
			}
			s.mu.Lock()
			p := s.parts[i]
			s.mu.Unlock()
			select {
			case p.in <- pkt{append([]byte(nil), buf[:k]...), a}:
			default: // consumer absent or slow: drop
			}
		}
	}()
	return out
}

// Split is SplitN with two branches: pred true -> first.
func Split(pc net.PacketConn, pred func(first byte) bool) (net.PacketConn, net.PacketConn) {
	p := SplitN(pc, 2, func(b byte) int {
		if pred(b) {
			return 0
		}
		return 1
	})
	return p[0], p[1]
}

func (p *Part) ReadFrom(b []byte) (int, net.Addr, error) {
	select {
	case q, ok := <-p.in:
		if !ok {
			return 0, nil, net.ErrClosed
		}
		return copy(b, q.b), q.a, nil
	case <-p.done:
		return 0, nil, net.ErrClosed
	}
}
func (p *Part) WriteTo(b []byte, a net.Addr) (int, error) {
	select {
	case <-p.done:
		return 0, net.ErrClosed
	default:
	}
	return p.s.PacketConn.WriteTo(b, a)
}
func (p *Part) Close() error                       { p.once.Do(func() { close(p.done) }); return nil }
func (p *Part) LocalAddr() net.Addr                { return p.s.PacketConn.LocalAddr() }
func (p *Part) SetDeadline(t time.Time) error      { return nil }
func (p *Part) SetReadDeadline(t time.Time) error  { return nil }
func (p *Part) SetWriteDeadline(t time.Time) error { return nil }

// ---- per-remote demultiplexer (dtlsnet.PacketListener) ---------------------

type Listener struct {
	pc     net.PacketConn
	mu     sync.Mutex
	conns  map[string]*vconn
	accept chan *vconn
	done   chan struct{}
}

func NewListener(pc net.PacketConn) *Listener {
	l := &Listener{pc: pc, conns: map[string]*vconn{}, accept: make(chan *vconn, 16), done: make(chan struct{})}
	go l.loop()
	return l
}

func (l *Listener) loop() {
	buf := make([]byte, 65536)
	for {
		n, a, err := l.pc.ReadFrom(buf)
		if err != nil {
			close(l.done)
			return
		}
		k := a.String()
		l.mu.Lock()
		v := l.conns[k]
		if v == nil {
			v = &vconn{l: l, raddr: a, key: k, in: make(chan []byte, 4096), dead: make(chan struct{})}
			l.conns[k] = v
			select {
			case l.accept <- v:
			default:
				delete(l.conns, k)
				v = nil
			}
		}
		l.mu.Unlock()
		if v != nil {
			select {
			case v.in <- append([]byte(nil), buf[:n]...):
			default:
			}
		}
	}
}

func (l *Listener) Accept() (net.PacketConn, net.Addr, error) {
	select {
	case v := <-l.accept:
		return v, v.raddr, nil
	case <-l.done:
		return nil, nil, net.ErrClosed
	}
}
func (l *Listener) Close() error   { return l.pc.Close() }
func (l *Listener) Addr() net.Addr { return l.pc.LocalAddr() }

type vconn struct {
	l      *Listener
	raddr  net.Addr
	key    string
	in     chan []byte
	closed sync.Once
	dead   chan struct{}
}

func (v *vconn) ReadFrom(b []byte) (int, net.Addr, error) {
	select {
	case p := <-v.in:
		return copy(b, p), v.raddr, nil
	case <-v.dead:
		return 0, nil, net.ErrClosed
	case <-v.l.done:
		return 0, nil, net.ErrClosed
	}
}
func (v *vconn) WriteTo(b []byte, _ net.Addr) (int, error) { return v.l.pc.WriteTo(b, v.raddr) }
func (v *vconn) Close() error {
	v.closed.Do(func() { close(v.dead) })
	v.l.mu.Lock()
	if v.l.conns[v.key] == v {
		delete(v.l.conns, v.key)
	}
	v.l.mu.Unlock()
	return nil
}
func (v *vconn) LocalAddr() net.Addr              { return v.l.pc.LocalAddr() }
func (v *vconn) SetDeadline(time.Time) error      { return nil }
func (v *vconn) SetReadDeadline(time.Time) error  { return nil }
func (v *vconn) SetWriteDeadline(time.Time) error { return nil }
