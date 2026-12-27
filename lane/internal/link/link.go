// Package link glues a TUN-like device to a datagram socket through a
// Noise session and a set of facades. The client walks the facade list until a
// handshake reply comes back (auto fallback); the server accepts any facade
// and answers in the one the client used.
package link

import (
	"context"
	"encoding/binary"
	"errors"
	"log"
	mrand "math/rand/v2"
	"net"
	"runtime"
	"sync"
	"time"

	"github.com/flynn/noise"

	"lane/internal/facade"
	"lane/internal/secure"
	"lane/internal/shim"
	"lane/internal/tun"
)

const (
	tagHS1  = 1
	tagHS2  = 2
	tagData = 3

	kindIP   = 0
	kindKeep = 1
)

type Config struct {
	Server   bool
	Static   noise.DHKey
	PeerPub  []byte                // client: server public key
	Allowed  [][]byte              // server: permitted client keys (static list)
	Allow    func(pub []byte) bool // server: dynamic check, used in addition to Allowed
	Conn     net.PacketConn
	Remote   net.Addr // client only
	Facades  []facade.Facade
	Dev      tun.Device
	MaxPad   int           // random padding 0..MaxPad bytes per data frame
	MaxFrame int           // max IP packet size accepted from the device (default 1280)
	KeepAl   time.Duration // default 3s
	Dead     time.Duration // silence before client re-handshakes, default 9s
	Rekey    time.Duration // the client makes new keys after this long, up to twice as long; default 3m
	Logf     func(string, ...any)
}

type Link struct {
	c    Config
	mu   sync.Mutex
	sess *secure.Session
	peer net.Addr
	fac  facade.Facade
	last time.Time
	pend map[int]*secure.Initiator // client: per-facade pending handshake
	// Server: sessions whose client has not sent anything yet. A handshake
	// message can be a recording that somebody plays back, so it must not
	// replace the session in use; only the real client can use the new keys.
	next []*secure.Session
	// Keys are changed while the link runs. prev is the session before this
	// one: packets that were on the way when it was replaced can still be read.
	prev      *secure.Session
	prevUntil time.Time
	facIdx    int       // client: the facade in use
	rekeyAt   time.Time // client: when to ask for new keys

	// stats
	TxPkts, RxPkts uint64

	conn shim.BatchConn
}

func New(c Config) *Link {
	if c.KeepAl == 0 {
		c.KeepAl = 3 * time.Second
	}
	if c.Dead == 0 {
		c.Dead = 9 * time.Second
	}
	if c.Rekey == 0 {
		c.Rekey = 3 * time.Minute
	}
	if c.MaxFrame == 0 {
		c.MaxFrame = 1280
	}
	if c.Logf == nil {
		c.Logf = log.Printf
	}
	return &Link{c: c, conn: shim.Batched(c.Conn), pend: map[int]*secure.Initiator{}}
}

// Facade reports the facade currently in use ("" before handshake).
func (l *Link) Facade() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fac == nil {
		return ""
	}
	return l.fac.Name()
}

// RunNoClose is Run without closing the socket and device on shutdown (the
// caller owns them, e.g. across reconnects).
func (l *Link) RunNoClose(ctx context.Context) error { return l.run(ctx, false) }

func (l *Link) Run(ctx context.Context) error { return l.run(ctx, true) }

func (l *Link) run(ctx context.Context, closeOnDone bool) error {
	errc := make(chan error, 3)
	go func() { errc <- l.rxLoop() }()
	go func() { errc <- l.devLoop(ctx) }()
	go l.timers(ctx)
	select {
	case <-ctx.Done():
		if closeOnDone {
			l.c.Conn.Close()
			l.c.Dev.Close()
		}
		return ctx.Err()
	case err := <-errc:
		return err
	}
}

func (l *Link) send(f facade.Facade, to net.Addr, tag byte, body []byte, reply bool) error {
	p := make([]byte, 1+len(body))
	p[0] = tag
	copy(p[1:], body)
	w, err := f.Wrap(p, reply)
	if err != nil {
		return err
	}
	_, err = l.conn.WriteTo(w, to)
	return err
}

// replace puts s in use; the session before it can be read a little longer.
// Called with mu held.
func (l *Link) replace(s *secure.Session) {
	l.prev, l.prevUntil = l.sess, time.Now().Add(prevFor)
	l.sess = s
	l.rekeyAt = time.Now().Add(l.c.Rekey + mrand.N(l.c.Rekey)) // no fixed rhythm on the wire
}

const (
	prevFor    = 15 * time.Second
	rekeyRetry = 5 * time.Second
)

// handshake sends the first message through facade i.
func (l *Link) handshake(i int) {
	ini, m1, err := secure.NewInitiator(l.c.Static, l.c.PeerPub)
	if err != nil {
		return
	}
	l.mu.Lock()
	l.pend[i] = ini
	l.mu.Unlock()
	f := l.c.Facades[i]
	if err := l.send(f, l.c.Remote, tagHS1, m1, false); err != nil {
		l.c.Logf("handshake send (%s): %v", f.Name(), err)
	}
}

func (l *Link) timers(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	attempt := 0
	var lastKeep time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		l.mu.Lock()
		sess, peer, fac, last := l.sess, l.peer, l.fac, l.last
		if l.prev != nil && time.Now().After(l.prevUntil) {
			l.prev = nil // these keys are gone for good
		}
		rekey := !l.c.Server && sess != nil && time.Now().After(l.rekeyAt)
		if rekey {
			l.rekeyAt = time.Now().Add(rekeyRetry) // unless the answer comes first
		}
		facIdx := l.facIdx
		l.mu.Unlock()
		if !l.c.Server {
			if sess == nil || time.Since(last) > l.c.Dead {
				if sess != nil { // silent path: drop the session, move on to the next facade
					l.mu.Lock()
					l.sess, l.prev = nil, nil
					l.mu.Unlock()
				}
				i := attempt % len(l.c.Facades)
				attempt++
				l.handshake(i)
				continue
			}
			if rekey {
				l.handshake(facIdx)
			}
		}
		if sess != nil && time.Since(lastKeep) >= l.c.KeepAl {
			lastKeep = time.Now()
			l.sendData(sess, fac, peer, kindKeep, nil)
		}
	}
}

// parallel calls f(from, to) on parts of [0,n), each on a processor of its own.
func parallel(n int, f func(from, to int)) {
	const least = 16 // packets worth handing to another processor
	k := min(runtime.GOMAXPROCS(0), 8, n/least)
	if k <= 1 {
		f(0, n)
		return
	}
	var wg sync.WaitGroup
	for i := 1; i < k; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); f(i*n/k, (i+1)*n/k) }()
	}
	f(0, n/k)
	wg.Wait()
}

func (l *Link) sendData(sess *secure.Session, f facade.Facade, to net.Addr, kind byte, ip []byte) {
	if w, err := l.seal(nil, sess, f, kind, ip, l.pad()); err == nil {
		if _, err := l.conn.WriteTo(w, to); err == nil {
			l.sent(1)
		}
	}
}

func (l *Link) sent(n int) {
	l.mu.Lock()
	l.TxPkts += uint64(n)
	l.mu.Unlock()
}

// pad picks how much to add to a packet.
func (l *Link) pad() int { return mrand.IntN(max(l.c.MaxPad, 0) + 1) }

// seal makes the datagram of a packet, using the memory of buf if it is enough.
// The random padding is encrypted, so it need not come from a secure source.
func (l *Link) seal(buf []byte, sess *secure.Session, f facade.Facade, kind byte, ip []byte, pad int) ([]byte, error) {
	size := 1 + secure.Overhead + 1 + len(ip) + pad
	if cap(buf) < 2*size { // the plaintext lies behind the ciphertext
		buf = make([]byte, 2*size)
	}
	pt := buf[size : 2*size-1-secure.Overhead]
	pt[0] = kind
	copy(pt[1:], ip)
	clear(pt[1+len(ip):])
	return f.Wrap(sess.SealTo(append(buf[:0], tagData), pt), l.c.Server)
}

func (l *Link) devLoop(ctx context.Context) error {
	in := tun.Batches(ctx, l.c.Dev)
	const run = 256
	var batches []*tun.Batch
	var pkts, out, bufs [][]byte
	add := func(b *tun.Batch) {
		if b.Take(time.Now()) {
			batches = append(batches, b)
			for _, p := range b.Pkts {
				if len(p) <= l.c.MaxFrame {
					pkts = append(pkts, p)
				}
			}
		}
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case b, ok := <-in:
			if !ok {
				return net.ErrClosed
			}
			add(b)
		}
	more:
		for len(pkts) < run {
			select {
			case b, ok := <-in:
				if !ok {
					break more
				}
				add(b)
			default:
				break more
			}
		}
		l.mu.Lock()
		sess, peer, fac := l.sess, l.peer, l.fac
		l.mu.Unlock()
		if sess != nil && len(pkts) > 0 {
			for len(bufs) < len(pkts) {
				bufs = append(bufs, make([]byte, 2*(l.c.MaxFrame+l.c.MaxPad+2+secure.Overhead)))
			}
			out = append(out[:0], make([][]byte, len(pkts))...)
			// A run of packets gets the same padding: the kernel sends those of
			// one size in one go.
			const same = 32
			var pads [run/same + 8]int
			for i := range pads {
				pads[i] = l.pad()
			}
			parallel(len(pkts), func(from, to int) {
				for i := from; i < to; i++ {
					out[i], _ = l.seal(bufs[i], sess, fac, kindIP, pkts[i], pads[i/same%len(pads)])
				}
			})
			n := 0
			for _, w := range out {
				if len(w) > 0 {
					out[n] = w
					n++
				}
			}
			if n > 0 && l.conn.WriteBatch(out[:n], peer) == nil {
				l.sent(n)
			}
		}
		for _, b := range batches {
			b.Free()
		}
		batches, pkts = batches[:0], pkts[:0]
	}
}

func ipLen(p []byte) int {
	if len(p) < 1 {
		return 0
	}
	switch p[0] >> 4 {
	case 4:
		if len(p) >= 4 {
			return int(binary.BigEndian.Uint16(p[2:4]))
		}
	case 6:
		if len(p) >= 6 {
			return 40 + int(binary.BigEndian.Uint16(p[4:6]))
		}
	}
	return 0
}

func (l *Link) allowed(pub []byte) bool {
	if l.c.Allow != nil && l.c.Allow(pub) {
		return true
	}
	for _, a := range l.c.Allowed {
		if string(a) == string(pub) {
			return true
		}
	}
	return false
}

func (l *Link) rxLoop() error {
	var rx shim.Rx
	var plain, bufs, out [][]byte
	for {
		if err := l.conn.ReadBatch(&rx); err != nil {
			return err
		}
		l.mu.Lock()
		s, fac := l.sess, l.fac
		l.mu.Unlock()
		// Fast path: data of the session in use, in the facade it uses.
		n := len(rx.Pkts)
		plain = append(plain[:0], make([][]byte, n)...)
		if s != nil && fac != nil {
			for len(bufs) < n {
				bufs = append(bufs, make([]byte, 2048))
			}
			parallel(n, func(from, to int) {
				for i := from; i < to; i++ {
					if pl, ok := fac.Unwrap(rx.Pkts[i]); ok && len(pl) > 1 && pl[0] == tagData {
						plain[i], _ = s.OpenTo(bufs[i][:0], pl[1:])
					}
				}
			})
		}
		out = out[:0]
		good, last := uint64(0), 0
		for i, pt := range plain {
			if len(pt) > 0 {
				good++
				last = i
				if ip := ipPacket(pt); ip != nil {
					out = append(out, ip)
				}
				continue
			}
			for idx, f := range l.c.Facades {
				if pl, ok := f.Unwrap(rx.Pkts[i]); ok && len(pl) > 0 && l.handle(idx, f, rx.From[i].Addr, pl[0], pl[1:]) {
					break
				}
			}
		}
		if good > 0 {
			l.mu.Lock()
			if l.sess == s {
				l.last = time.Now()
				l.RxPkts += good
				if l.c.Server { // roaming: follow the authenticated source
					l.peer = rx.From[last].Addr
				}
			}
			l.mu.Unlock()
		}
		if len(out) > 0 {
			tun.WriteBatch(l.c.Dev, out)
		}
	}
}

// ipPacket returns the IP packet in a decrypted frame, or nil.
func ipPacket(pt []byte) []byte {
	if pt[0] == kindIP {
		ip := pt[1:]
		if n := ipLen(ip); n > 0 && n <= len(ip) {
			return ip[:n]
		}
	}
	return nil
}

// handle returns true when the packet was consumed by this facade.
func (l *Link) handle(idx int, f facade.Facade, from net.Addr, tag byte, body []byte) bool {
	switch {
	case tag == tagHS1 && l.c.Server:
		s, m2, err := secure.Respond(l.c.Static, body, l.allowed)
		if err != nil {
			return true // silent
		}
		l.mu.Lock()
		if l.next = append(l.next, s); len(l.next) > maxNext {
			l.next = l.next[1:]
		}
		l.mu.Unlock()
		l.send(f, from, tagHS2, m2, true)
		return true
	case tag == tagHS2 && !l.c.Server:
		l.mu.Lock()
		ini := l.pend[idx]
		l.mu.Unlock()
		if ini == nil {
			return true
		}
		s, err := ini.Finish(body)
		if err != nil {
			return true
		}
		l.mu.Lock()
		first := l.sess == nil
		l.replace(s)
		l.peer, l.fac, l.facIdx, l.last = l.c.Remote, f, idx, time.Now()
		delete(l.pend, idx)
		l.mu.Unlock()
		l.sendData(s, f, l.c.Remote, kindKeep, nil) // the server starts using the session on this
		if first {
			l.c.Logf("session up via %s", f.Name())
		}
		return true
	case tag == tagData:
		l.mu.Lock()
		s, prev, next := l.sess, l.prev, l.next
		l.mu.Unlock()
		var pt []byte
		err := errNoSession
		if s != nil {
			pt, err = s.Open(body)
		}
		old := false
		if err != nil && prev != nil {
			if pt, err = prev.Open(body); err == nil {
				old = true
			}
		}
		var fresh *secure.Session
		for i := len(next) - 1; err != nil && i >= 0; i-- {
			if pt, err = next[i].Open(body); err == nil {
				fresh = next[i]
			}
		}
		if err != nil || len(pt) < 1 {
			return false
		}
		if fresh != nil && s == nil {
			l.c.Logf("session up via %s from %s", f.Name(), from)
		}
		l.mu.Lock()
		if fresh != nil {
			l.replace(fresh)
			l.next = nil
		}
		l.last = time.Now()
		l.RxPkts++
		if l.c.Server && !old { // roaming: follow the authenticated source
			l.peer, l.fac = from, f
		}
		l.mu.Unlock()
		if ip := ipPacket(pt); ip != nil {
			l.c.Dev.Write(ip)
		}
		return true
	}
	return false
}

// maxNext bounds the sessions waiting for their client.
const maxNext = 8

var errNoSession = errors.New("no session")

var ErrNoFacade = errors.New("no facades configured")
