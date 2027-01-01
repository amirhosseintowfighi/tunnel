package carrier

// The door of a carrier whose helper program must not face the internet
// itself: FastLane has the public port, and the program listens on loopback.

import (
	"context"
	"errors"
	"golang.org/x/sys/unix"
	"io"
	"net"
	"net/netip"
	"sync"
	"time"
)

const (
	gateAll    = 512 // connections at a time
	gateSource = 128 // of those, from one address
	gateBurst  = 64  // new ones at once from one address
	gateRate   = 4.0 // and then per second
	gateKnown  = 4096
)

// What comes through a link has the other server's tunnel address. Nobody gets
// an answer there otherwise, so this is no way around the limit.
var linkNet = netip.MustParsePrefix("10.77.0.0/16") // see SubnetFor

// gate limits who takes connections: everybody can reach the port, but one
// address cannot take all of them.
type gate struct {
	mu    sync.Mutex
	all   int
	from  map[netip.Addr]*visitor
	now   func() time.Time
	quiet time.Time  // no log line before
	peer  netip.Addr // the other server: strangers cannot take its place
}

type visitor struct {
	open   int
	tokens float64
	at     time.Time
}

func newGate(peer string) *gate {
	g := &gate{from: map[netip.Addr]*visitor{}, now: time.Now}
	if ip, err := netip.ParseAddr(peer); err == nil {
		g.peer = sourceOf(&net.TCPAddr{IP: ip.AsSlice()})
	}
	return g
}

func sourceOf(a net.Addr) netip.Addr {
	t, ok := a.(*net.TCPAddr)
	if !ok {
		return netip.Addr{}
	}
	ip := t.AddrPort().Addr().Unmap().WithZone("")
	if ip.Is6() { // one customer usually has a whole /64
		p, _ := ip.Prefix(64)
		return p.Addr()
	}
	return ip
}

func (g *gate) enter(a netip.Addr) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	v := g.from[a]
	if v == nil {
		if len(g.from) >= gateKnown && a != g.peer {
			g.forget(now)
			if len(g.from) >= gateKnown {
				return false
			}
		}
		v = &visitor{tokens: gateBurst, at: now}
		g.from[a] = v
	}
	v.tokens, v.at = min(gateBurst, v.tokens+now.Sub(v.at).Seconds()*gateRate), now
	if v.tokens < 1 || v.open >= gateSource || g.all >= gateAll && a != g.peer && !linkNet.Contains(a) {
		return false
	}
	v.tokens--
	v.open++
	g.all++
	return true
}

func (g *gate) leave(a netip.Addr) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.all--
	if v := g.from[a]; v != nil {
		v.open--
	}
}

// forget drops the addresses that have no connection and all their tokens back.
func (g *gate) forget(now time.Time) {
	for a, v := range g.from {
		if v.open == 0 && now.Sub(v.at).Seconds()*gateRate >= gateBurst {
			delete(g.from, a)
		}
	}
}

// say reports whether a refusal is worth a line in the log now.
func (g *gate) say() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	if now.Before(g.quiet) {
		return false
	}
	g.quiet = now.Add(10 * time.Minute)
	return true
}

// serveGate passes the connections of l on to the program at to, until ctx
// ends. With a lock, only a connection that opens it gets that far. peer is the address of
// the other server, if it is known.
func serveGate(ctx context.Context, l net.Listener, to string, lk lock, peer string, lg Logf) error {
	spawn(ctx, func() { <-ctx.Done(); l.Close() })
	g := newGate(peer)
	for {
		c, err := l.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			return err
		}
		soonDead(c)
		src := sourceOf(c.RemoteAddr())
		if !g.enter(src) {
			if g.say() {
				lg("too many connections from %s: some are refused", src)
			}
			c.Close()
			continue
		}
		spawn(ctx, func() {
			defer g.leave(src)
			defer c.Close()
			stop := context.AfterFunc(ctx, func() { c.Close() })
			defer stop()
			out := c
			if lk != nil {
				s, err := lk.Accept(c)
				if err != nil {
					if lk.tells() && !errors.Is(err, io.EOF) && g.say() { // not for a port scan
						lg("a connection from %s without the key of this carrier was refused", src)
					}
					return
				}
				out = s
			}
			in, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", to)
			if err != nil {
				return
			}
			splice(ctx, in, out)
		})
	}
}

// soonDead ends a connection within half a minute once the other server does
// not answer any more. Otherwise a helper program waits for many minutes for
// one whose path is gone: Backhaul takes no new client until the old one ends.
func soonDead(c net.Conn) {
	t, ok := c.(*net.TCPConn)
	if !ok {
		return
	}
	t.SetKeepAliveConfig(net.KeepAliveConfig{Enable: true, Idle: 10 * time.Second, Interval: 5 * time.Second, Count: 4})
	if rc, err := t.SyscallConn(); err == nil {
		rc.Control(func(fd uintptr) {
			unix.SetsockoptInt(int(fd), unix.IPPROTO_TCP, unix.TCP_USER_TIMEOUT, 20_000) // with data on the way
		})
	}
}

// wrapDial listens on the loopback address at for the helper program and takes
// each of its connections to the other server through the lock.
func wrapDial(ctx context.Context, at, to string, lk lock) error {
	l, err := net.Listen("tcp", at)
	if err != nil {
		return err
	}
	spawn(ctx, func() { <-ctx.Done(); l.Close() })
	spawn(ctx, func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			spawn(ctx, func() {
				defer c.Close()
				out, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp", to)
				if err != nil {
					return
				}
				soonDead(out)
				stop := context.AfterFunc(ctx, func() { out.Close() })
				defer stop()
				s, err := lk.Dial(ctx, out)
				if err != nil {
					out.Close()
					return
				}
				splice(ctx, c, s)
			})
		}
	})
	return nil
}

// splice copies both ways until one side ends, then closes both.
func splice(ctx context.Context, a, b net.Conn) {
	var once sync.Once
	end := func() { once.Do(func() { a.Close(); b.Close() }) }
	defer end()
	stop := context.AfterFunc(ctx, end)
	defer stop()
	done := make(chan struct{})
	go func() { defer close(done); defer end(); io.Copy(a, b) }()
	io.Copy(b, a)
	end()
	<-done
}
