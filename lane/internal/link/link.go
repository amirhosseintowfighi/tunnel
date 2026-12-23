// Package link glues a TUN-like device to a datagram socket through a
// Noise session and a set of facades. The client walks the facade list until a
// handshake reply comes back (auto fallback); the server accepts any facade
// and answers in the one the client used.
package link

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"log"
	"net"
	"sync"
	"time"

	"github.com/flynn/noise"

	"lane/internal/facade"
	"lane/internal/secure"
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

	// stats
	TxPkts, RxPkts uint64
}

func New(c Config) *Link {
	if c.KeepAl == 0 {
		c.KeepAl = 3 * time.Second
	}
	if c.Dead == 0 {
		c.Dead = 9 * time.Second
	}
	if c.MaxFrame == 0 {
		c.MaxFrame = 1280
	}
	if c.Logf == nil {
		c.Logf = log.Printf
	}
	return &Link{c: c, pend: map[int]*secure.Initiator{}}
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
	_, err = l.c.Conn.WriteTo(w, to)
	return err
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
		l.mu.Unlock()
		if !l.c.Server {
			if sess == nil || time.Since(last) > l.c.Dead {
				if sess != nil { // silent path: drop the session, move on to the next facade
					l.mu.Lock()
					l.sess = nil
					l.mu.Unlock()
				}
				i := attempt % len(l.c.Facades)
				attempt++
				ini, m1, err := secure.NewInitiator(l.c.Static, l.c.PeerPub)
				if err != nil {
					continue
				}
				l.mu.Lock()
				l.pend[i] = ini
				l.mu.Unlock()
				f := l.c.Facades[i]
				if err := l.send(f, l.c.Remote, tagHS1, m1, false); err != nil {
					l.c.Logf("handshake send (%s): %v", f.Name(), err)
				}
				continue
			}
		}
		if sess != nil && time.Since(lastKeep) >= l.c.KeepAl {
			lastKeep = time.Now()
			l.sendData(sess, fac, peer, kindKeep, nil)
		}
	}
}

func (l *Link) sendData(sess *secure.Session, f facade.Facade, to net.Addr, kind byte, ip []byte) {
	pad := 0
	if l.c.MaxPad > 0 {
		var r [2]byte
		rand.Read(r[:])
		pad = int(binary.BigEndian.Uint16(r[:])) % (l.c.MaxPad + 1)
	}
	pt := make([]byte, 1+len(ip)+pad)
	pt[0] = kind
	copy(pt[1:], ip)
	if pad > 0 {
		rand.Read(pt[1+len(ip):])
	}
	if err := l.send(f, to, tagData, sess.Seal(pt), l.c.Server); err == nil {
		l.mu.Lock()
		l.TxPkts++
		l.mu.Unlock()
	}
}

func (l *Link) devLoop(ctx context.Context) error {
	handle := func(p []byte) {
		l.mu.Lock()
		sess, peer, fac := l.sess, l.peer, l.fac
		l.mu.Unlock()
		if sess == nil || len(p) > l.c.MaxFrame {
			return
		}
		l.sendData(sess, fac, peer, kindIP, p)
	}
	if pk, ok := l.c.Dev.(tun.Packeter); ok {
		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case p, ok := <-pk.Packets():
				if !ok {
					return net.ErrClosed
				}
				handle(p)
			}
		}
	}
	buf := make([]byte, 65536)
	for {
		n, err := l.c.Dev.Read(buf)
		if err != nil {
			return err
		}
		handle(buf[:n])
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
	buf := make([]byte, 65536)
	for {
		n, from, err := l.c.Conn.ReadFrom(buf)
		if err != nil {
			return err
		}
		pkt := buf[:n]
		for idx, f := range l.c.Facades {
			pl, ok := f.Unwrap(pkt)
			if !ok || len(pl) < 1 {
				continue
			}
			if l.handle(idx, f, from, pl[0], pl[1:]) {
				break
			}
		}
	}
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
		l.sess, l.peer, l.fac, l.last = s, l.c.Remote, f, time.Now()
		delete(l.pend, idx)
		l.mu.Unlock()
		l.sendData(s, f, l.c.Remote, kindKeep, nil) // the server starts using the session on this
		l.c.Logf("session up via %s", f.Name())
		return true
	case tag == tagData:
		l.mu.Lock()
		s, next := l.sess, l.next
		l.mu.Unlock()
		var pt []byte
		err := errNoSession
		if s != nil {
			pt, err = s.Open(body)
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
		if fresh != nil {
			l.c.Logf("session up via %s from %s", f.Name(), from)
		}
		l.mu.Lock()
		if fresh != nil {
			l.sess, l.next = fresh, nil
		}
		l.last = time.Now()
		l.RxPkts++
		if l.c.Server { // roaming: follow the authenticated source
			l.peer, l.fac = from, f
		}
		l.mu.Unlock()
		if pt[0] == kindIP {
			ip := pt[1:]
			if n := ipLen(ip); n > 0 && n <= len(ip) {
				l.c.Dev.Write(ip[:n])
			}
		}
		return true
	}
	return false
}

// maxNext bounds the sessions waiting for their client.
const maxNext = 8

var errNoSession = errors.New("no session")

var ErrNoFacade = errors.New("no facades configured")
