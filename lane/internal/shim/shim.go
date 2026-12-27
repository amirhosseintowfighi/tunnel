// Package shim composes datagram sockets: a codec wrapper that applies a
// facade to every packet, a splitter that shares one socket between two
// protocols, and a per-remote demultiplexer that lets pion/dtls serve many
// peers over any PacketConn.
package shim

import (
	"net"
	"net/netip"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"lane/internal/facade"
)

// Conn applies a facade to a PacketConn. Reply=true on the server side.
type Conn struct {
	net.PacketConn
	F     facade.Facade
	Reply bool

	once sync.Once
	bc   BatchConn
	mu   sync.Mutex // guards rx and next, used by ReadFrom
	rx   Rx
	next int
}

func (c *Conn) inner() BatchConn {
	c.once.Do(func() { c.bc = Batched(c.PacketConn) })
	return c.bc
}

// ReadBatch unwraps packets in place.
func (c *Conn) ReadBatch(r *Rx) error {
	for {
		if err := c.inner().ReadBatch(r); err != nil {
			return err
		}
		n := 0
		for i, b := range r.Pkts {
			if p, ok := c.F.Unwrap(b); ok && len(p) > 0 {
				r.Pkts[n], r.From[n] = p, r.From[i]
				n++
			}
		}
		if r.Pkts, r.From = r.Pkts[:n], r.From[:n]; n > 0 {
			return nil
		}
	}
}

func (c *Conn) WriteBatch(pkts [][]byte, a net.Addr) error {
	out := make([][]byte, len(pkts))
	for i, p := range pkts {
		w, err := c.F.Wrap(p, c.Reply)
		if err != nil {
			return err
		}
		out[i] = w
	}
	return c.inner().WriteBatch(out, a)
}

func (c *Conn) ReadFrom(b []byte) (int, net.Addr, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for c.next >= len(c.rx.Pkts) {
		c.next = 0
		if err := c.ReadBatch(&c.rx); err != nil {
			c.rx.reset()
			return 0, nil, err
		}
	}
	p, f := c.rx.Pkts[c.next], c.rx.From[c.next]
	c.next++
	return copy(b, p), f.Addr, nil
}

func (c *Conn) WriteTo(b []byte, a net.Addr) (int, error) {
	w, err := c.F.Wrap(b, c.Reply)
	if err != nil {
		return 0, err
	}
	if _, err = c.inner().WriteTo(w, a); err != nil {
		return 0, err
	}
	return len(b), nil
}

// ---- Split ---------------------------------------------------------------

type portion struct {
	pkts [][]byte
	from []From
}

// Part is one branch of a split socket. Closing a part only detaches that
// branch; the shared socket is closed by its owner.
type Part struct {
	s      *splitter
	idx    int
	in     chan portion
	queued atomic.Int64 // packets in in
	done   chan struct{}
	once   sync.Once

	mu   sync.Mutex // guards cur and next, used by ReadFrom
	cur  portion
	next int
}

type splitter struct {
	BatchConn
	mu    sync.Mutex
	parts []*Part
	dead  bool // the shared socket failed or was closed
}

func (s *splitter) newPart(i int) *Part {
	return &Part{s: s, idx: i, in: make(chan portion, partQueue), done: make(chan struct{})}
}

const partQueue = 8192 // packets waiting in one part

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
	s := &splitter{BatchConn: Batched(pc)}
	for i := 0; i < n; i++ {
		s.parts = append(s.parts, s.newPart(i))
	}
	out := append([]*Part(nil), s.parts...)
	go func() {
		var rx Rx
		for {
			if err := s.ReadBatch(&rx); err != nil {
				s.mu.Lock()
				s.dead = true
				for _, p := range s.parts {
					close(p.in)
				}
				s.mu.Unlock()
				return
			}
			got := make([]portion, n)
			size := make([]int, n)
			which := make([]int, len(rx.Pkts))
			for k, b := range rx.Pkts {
				if which[k] = classify(b[0]); which[k] >= 0 && which[k] < n {
					size[which[k]] += len(b)
				}
			}
			for i := range n {
				if size[i] == 0 {
					continue
				}
				mem := make([]byte, 0, size[i])
				for k, b := range rx.Pkts {
					if which[k] == i {
						at := len(mem)
						mem = append(mem, b...)
						got[i].pkts = append(got[i].pkts, mem[at:len(mem):len(mem)])
						got[i].from = append(got[i].from, rx.From[k])
					}
				}
				s.mu.Lock()
				p := s.parts[i]
				s.mu.Unlock()
				k := int64(len(got[i].pkts))
				if p.queued.Add(k) > partQueue { // consumer absent or slow: drop
					p.queued.Add(-k)
					continue
				}
				p.in <- got[i]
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

func (p *Part) take() (portion, error) {
	select {
	case q, ok := <-p.in:
		if !ok {
			return q, net.ErrClosed
		}
		p.queued.Add(-int64(len(q.pkts)))
		return q, nil
	case <-p.done:
		return portion{}, net.ErrClosed
	}
}

func (p *Part) ReadBatch(r *Rx) error {
	q, err := p.take()
	r.Pkts, r.From = q.pkts, q.from
	return err
}

func (p *Part) WriteBatch(pkts [][]byte, a net.Addr) error {
	select {
	case <-p.done:
		return net.ErrClosed
	default:
	}
	return p.s.BatchConn.WriteBatch(pkts, a)
}

func (p *Part) ReadFrom(b []byte) (int, net.Addr, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.next >= len(p.cur.pkts) {
		q, err := p.take()
		if err != nil {
			return 0, nil, err
		}
		p.cur, p.next = q, 0
	}
	i := p.next
	p.next++
	return copy(b, p.cur.pkts[i]), p.cur.from[i].Addr, nil
}
func (p *Part) WriteTo(b []byte, a net.Addr) (int, error) {
	select {
	case <-p.done:
		return 0, net.ErrClosed
	default:
	}
	return p.s.BatchConn.WriteTo(b, a)
}
func (p *Part) Close() error                       { p.once.Do(func() { close(p.done) }); return nil }
func (p *Part) LocalAddr() net.Addr                { return p.s.BatchConn.LocalAddr() }
func (p *Part) SetDeadline(t time.Time) error      { return nil }
func (p *Part) SetReadDeadline(t time.Time) error  { return nil }
func (p *Part) SetWriteDeadline(t time.Time) error { return nil }

// ---- per-remote demultiplexer ---------------------------------------------

// Sink takes the data packets of an established session off the reader, so
// that they do not pass through the handshake library one by one.
type Sink interface {
	// Lane says which worker a packet belongs to; ok is false if the packet is
	// not data.
	Lane(p []byte) (lane int, ok bool)
	// Give hands packets of one lane over. The sink holds rx until it is done.
	Give(lane int, rx *Rx, pkts [][]byte)
}

// Listener gives every remote its own PacketConn.
type Listener struct {
	pc     BatchConn
	mu     sync.Mutex
	conns  map[netip.AddrPort]*Peer
	accept chan *Peer
	done   chan struct{}
	only   *Peer // set on a client: everything comes from its server
}

const rxPool = 16 // half a megabyte each

func NewListener(pc net.PacketConn) *Listener {
	l := &Listener{pc: Batched(pc), conns: map[netip.AddrPort]*Peer{}, accept: make(chan *Peer, 16), done: make(chan struct{})}
	go l.loop()
	return l
}

// Dialed is the client side: one Peer that is the given server.
func Dialed(pc net.PacketConn, a net.Addr) *Peer {
	l := &Listener{pc: Batched(pc), conns: map[netip.AddrPort]*Peer{}, done: make(chan struct{})}
	l.only = l.newPeer(From{KeyOf(a), a})
	go l.loop()
	return l.only
}

func (l *Listener) newPeer(f From) *Peer {
	return &Peer{l: l, from: f, in: make(chan []byte, 4096), dead: make(chan struct{})}
}

func (l *Listener) loop() {
	defer close(l.done)
	pool := NewRxPool(rxPool)
	const lanes = 16
	var give [lanes][][]byte
	for {
		rx := pool.Get()
		if err := l.pc.ReadBatch(rx); err != nil {
			rx.Release()
			return
		}
		var v *Peer
		var s Sink
		flush := func() {
			for i, g := range give {
				if len(g) > 0 {
					rx.Hold(1)
					s.Give(i, rx, g)
					give[i] = nil
				}
			}
		}
		for i, b := range rx.Pkts {
			if v == nil || v != l.only && v.from.Key != rx.From[i].Key {
				if s != nil {
					flush()
				}
				v, s = l.peer(rx.From[i], b), nil
				if v == nil {
					continue
				}
				if p := v.sink.Load(); p != nil {
					s = *p
				}
			}
			if s != nil {
				if n, ok := s.Lane(b); ok {
					if n < lanes {
						give[n] = append(give[n], b)
					}
					continue
				}
				if t := l.restarted(v, b); t != nil {
					t.deliver(b)
					continue
				}
			}
			v.deliver(b)
		}
		if s != nil {
			flush()
		}
		rx.Release()
	}
}

// isHello recognises an unencrypted DTLS ClientHello.
func isHello(b []byte) bool {
	return len(b) > 13 && b[0] == 22 && b[3] == 0 && b[4] == 0 && b[13] == 1
}

func (l *Listener) peer(f From, b []byte) *Peer {
	if l.only != nil {
		return l.only
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	v := l.conns[f.Key]
	if v == nil {
		if !isHello(b) { // left over from a session that is gone
			return nil
		}
		v = l.newPeer(f)
		select {
		case l.accept <- v:
			l.conns[f.Key] = v
		default:
			return nil
		}
	}
	return v
}

// restarted returns the new session of a peer that started again from the same
// address, or nil. The old session goes on until the new one is authenticated:
// anyone can send a ClientHello with a forged source.
func (l *Listener) restarted(v *Peer, b []byte) *Peer {
	if l.only != nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if v.next == nil && isHello(b) {
		t := l.newPeer(v.from)
		select {
		case l.accept <- t:
			v.next, t.prev = t, v
		default:
		}
	}
	return v.next
}

func (l *Listener) Accept() (*Peer, error) {
	select {
	case v := <-l.accept:
		return v, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}
func (l *Listener) Close() error { return l.pc.Close() }

// Peer is the socket as seen by the session with one remote.
type Peer struct {
	l      *Listener
	from   From
	in     chan []byte
	closed sync.Once
	dead   chan struct{}
	sink   atomic.Pointer[Sink]

	earlyMu sync.Mutex
	early   [][]byte // data that came before SetSink

	readEnd deadline

	prev, next *Peer // guarded by l.mu, see restarted
}

const maxEarly = 32 // data packets kept for a session that is about to start

// deliver passes on one packet that did not go to the sink: to the handshake
// library, and data also to the sink once there is one. The other side can be
// ready, and send, a moment before this one.
func (v *Peer) deliver(b []byte) {
	b = append([]byte(nil), b...)
	v.earlyMu.Lock()
	s := v.sink.Load()
	if s == nil && len(b) > 0 && b[0] == 23 && len(v.early) < maxEarly {
		v.early = append(v.early, b)
	}
	v.earlyMu.Unlock()
	if s != nil && giveOne(*s, b) {
		return
	}
	select {
	case v.in <- b:
	default:
	}
}

func giveOne(s Sink, b []byte) bool {
	n, ok := s.Lane(b)
	if ok {
		rx := &Rx{}
		rx.Hold(1)
		s.Give(n, rx, [][]byte{b})
	}
	return ok
}

// SetSink diverts data packets to s from now on, and those kept until now.
func (v *Peer) SetSink(s Sink) {
	v.earlyMu.Lock()
	v.sink.Store(&s)
	early := v.early
	v.early = nil
	v.earlyMu.Unlock()
	for _, b := range early {
		giveOne(s, b)
	}
	v.l.mu.Lock()
	defer v.l.mu.Unlock()
	if v.prev != nil { // authenticated: it takes the place of the old session
		if v.l.conns[v.from.Key] == v.prev {
			v.l.conns[v.from.Key] = v
		}
		v.prev.next, v.prev = nil, nil
	}
}

func (v *Peer) RemoteAddr() net.Addr { return v.from.Addr }

func (v *Peer) WriteBatch(pkts [][]byte) error { return v.l.pc.WriteBatch(pkts, v.from.Addr) }

func (v *Peer) ReadFrom(b []byte) (int, net.Addr, error) {
	select {
	case p := <-v.in:
		return copy(b, p), v.from.Addr, nil
	case <-v.readEnd.wait():
		return 0, nil, os.ErrDeadlineExceeded
	case <-v.dead:
		return 0, nil, net.ErrClosed
	case <-v.l.done:
		return 0, nil, net.ErrClosed
	}
}
func (v *Peer) WriteTo(b []byte, _ net.Addr) (int, error) { return v.l.pc.WriteTo(b, v.from.Addr) }
func (v *Peer) Close() error {
	v.closed.Do(func() { close(v.dead) })
	v.l.mu.Lock()
	if v.l.conns[v.from.Key] == v {
		delete(v.l.conns, v.from.Key)
		if v.next != nil {
			v.l.conns[v.from.Key] = v.next
			v.next.prev, v.next = nil, nil
		}
	}
	if v.prev != nil {
		v.prev.next, v.prev = nil, nil
	}
	v.l.mu.Unlock()
	return nil
}
func (v *Peer) LocalAddr() net.Addr { return v.l.pc.LocalAddr() }

// The read deadline is how the handshake library cancels a read.
func (v *Peer) SetReadDeadline(t time.Time) error { v.readEnd.set(t); return nil }
func (v *Peer) SetDeadline(t time.Time) error     { return v.SetReadDeadline(t) }
func (v *Peer) SetWriteDeadline(time.Time) error  { return nil } // a write does not wait

// deadline has a channel that is closed once the time has come.
type deadline struct {
	mu    sync.Mutex
	timer *time.Timer
	ch    chan struct{}
}

func (d *deadline) wait() <-chan struct{} {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.ch == nil {
		d.ch = make(chan struct{})
	}
	return d.ch
}

func (d *deadline) set(t time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer != nil && !d.timer.Stop() {
		<-d.ch // it is just being closed
	}
	d.timer = nil
	if d.ch == nil {
		d.ch = make(chan struct{})
	}
	select {
	case <-d.ch:
		d.ch = make(chan struct{})
	default:
	}
	if t.IsZero() {
		return
	}
	if left := time.Until(t); left > 0 {
		ch := d.ch
		d.timer = time.AfterFunc(left, func() { close(ch) })
		return
	}
	close(d.ch)
}
