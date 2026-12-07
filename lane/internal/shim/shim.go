// Package shim composes datagram sockets: a codec wrapper that applies a
// facade to every packet, a splitter that shares one socket between two
// protocols, and a per-remote demultiplexer that lets pion/dtls serve many
// peers over any PacketConn.
package shim

import (
	"errors"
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

func (c *Conn) ReadFrom(b []byte) (int, net.Addr, error) {
	buf := make([]byte, 65536)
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

type part struct {
	s  *splitter
	in chan pkt
}

type splitter struct {
	net.PacketConn
	pred func(first byte) bool
	a, b *part
	once sync.Once
}

// Split routes incoming packets to a (pred true) or b (pred false). Writes
// go straight to the inner socket; closing either half closes it.
func Split(pc net.PacketConn, pred func(first byte) bool) (net.PacketConn, net.PacketConn) {
	s := &splitter{PacketConn: pc, pred: pred}
	s.a = &part{s, make(chan pkt, 256)}
	s.b = &part{s, make(chan pkt, 256)}
	go func() {
		buf := make([]byte, 65536)
		for {
			n, a, err := pc.ReadFrom(buf)
			if err != nil {
				close(s.a.in)
				close(s.b.in)
				return
			}
			if n == 0 {
				continue
			}
			p := pkt{append([]byte(nil), buf[:n]...), a}
			dst := s.b
			if pred(buf[0]) {
				dst = s.a
			}
			select {
			case dst.in <- p:
			default: // drop when a consumer is absent or slow
			}
		}
	}()
	return s.a, s.b
}

func (p *part) ReadFrom(b []byte) (int, net.Addr, error) {
	q, ok := <-p.in
	if !ok {
		return 0, nil, net.ErrClosed
	}
	return copy(b, q.b), q.a, nil
}
func (p *part) WriteTo(b []byte, a net.Addr) (int, error) { return p.s.PacketConn.WriteTo(b, a) }
func (p *part) Close() error                              { return p.s.PacketConn.Close() }
func (p *part) LocalAddr() net.Addr                       { return p.s.PacketConn.LocalAddr() }
func (p *part) SetDeadline(t time.Time) error             { return nil }
func (p *part) SetReadDeadline(t time.Time) error         { return nil }
func (p *part) SetWriteDeadline(t time.Time) error        { return nil }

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
			v = &vconn{l: l, raddr: a, key: k, in: make(chan []byte, 256)}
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

var errClosed = errors.New("closed")

func (v *vconn) ReadFrom(b []byte) (int, net.Addr, error) {
	select {
	case p := <-v.in:
		return copy(b, p), v.raddr, nil
	case <-v.l.done:
		return 0, nil, net.ErrClosed
	}
}
func (v *vconn) WriteTo(b []byte, _ net.Addr) (int, error) { return v.l.pc.WriteTo(b, v.raddr) }
func (v *vconn) Close() error {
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
