package ipsec

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"syscall"
	"time"
)

// Config is one end of a carrier.
type Config struct {
	Dev    string
	Addr   string // of the device, with /30
	Subnet string // of the carrier
	Wire   string
	Port   int // UDP port of the exit
	PSK    []byte
	MTU    int
	Bind   string                                  // exit: address to listen on
	Exit   netip.Addr                              // entry: where the exit is
	Local  func(remote netip.Addr) (string, error) // this server's address towards remote
	Logf   func(string, ...any)
	Sys    System
}

var (
	resend    = time.Second
	pingEvery = 5 * time.Second
	deadAfter = 20 * time.Second
	overlap   = 20 * time.Second // that an old session can still be received with
	renew     = time.Hour
)

// life is when the kernel drops a session that nobody replaced.
func life() time.Duration { return 2*renew + 5*time.Minute }

type packet struct {
	from netip.AddrPort
	data []byte
}

// socket opens the UDP port of the handshake. With ESP in UDP the kernel takes
// the encrypted packets out of it and leaves us the rest.
func (c *Config) socket(ctx context.Context, addr string) (*net.UDPConn, <-chan packet, error) {
	a, err := net.ResolveUDPAddr("udp4", addr)
	if err != nil {
		return nil, nil, err
	}
	u, err := net.ListenUDP("udp4", a)
	if err != nil {
		return nil, nil, err
	}
	if c.Wire == WireUDP {
		rc, err := u.SyscallConn()
		if err == nil {
			cerr := rc.Control(func(fd uintptr) {
				const udpEncap, espInUDP = 100, 2
				err = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_UDP, udpEncap, espInUDP)
			})
			err = errors.Join(err, cerr)
		}
		if err != nil {
			u.Close()
			return nil, nil, fmt.Errorf("this kernel cannot do ESP in UDP: %w", err)
		}
	}
	ch := make(chan packet, 32)
	go func() {
		defer close(ch)
		b := make([]byte, 2048)
		for {
			n, from, err := u.ReadFromUDPAddrPort(b)
			if errors.Is(err, net.ErrClosed) || ctx.Err() != nil {
				return
			}
			if err != nil {
				time.Sleep(50 * time.Millisecond)
				continue
			}
			p := packet{netip.AddrPortFrom(from.Addr().Unmap(), from.Port()), append([]byte(nil), b[:n]...)}
			select {
			case ch <- p:
			default: // too many: they come again
			}
		}
	}()
	return u, ch, nil
}

func (c *Config) path(u *net.UDPConn, peer netip.AddrPort) (path, error) {
	l, err := c.Local(peer.Addr())
	if err != nil {
		return path{}, err
	}
	a, err := netip.ParseAddr(l)
	return path{local: a, remote: peer.Addr(), lport: u.LocalAddr().(*net.UDPAddr).AddrPort().Port(), rport: peer.Port()}, err
}

func (c *Config) start(ctx context.Context, addr string, entry bool) (*kernel, *net.UDPConn, <-chan packet, error) {
	if c.Sys == nil {
		c.Sys = OS{}
	}
	k, err := newKernel(c.Sys, c.Dev, c.Wire, c.Subnet, c.Port, entry)
	if err != nil {
		return nil, nil, nil, err
	}
	u, ch, err := c.socket(ctx, addr)
	if err != nil {
		return nil, nil, nil, err
	}
	if err := k.up(c.Addr, c.MTU); err != nil {
		u.Close()
		return nil, nil, nil, err
	}
	return k, u, ch, nil
}

// old removes sessions that were replaced, once packets under way have arrived.
type old struct {
	k    *kernel
	at   map[sessionID]time.Time
	live map[sessionID]*session
}

func (o *old) retire(s *session) {
	if s != nil {
		o.at[s.id], o.live[s.id] = time.Now().Add(overlap), s
	}
}

func (o *old) sweep() {
	for id, t := range o.at {
		if time.Now().After(t) {
			o.k.remove(id)
			delete(o.at, id)
			delete(o.live, id)
		}
	}
}

func newOld(k *kernel) *old { return &old{k, map[sessionID]time.Time{}, map[sessionID]*session{}} }

// Entry sets up the entry's end and returns; run keeps it going until ctx ends
// and then removes all of it.
func Entry(ctx context.Context, c Config) (run func(), err error) {
	k, u, ch, err := c.start(ctx, "0.0.0.0:0", true)
	if err != nil {
		return nil, err
	}
	return func() {
		defer k.down()
		defer u.Close()
		c.entry(ctx, k, u, ch)
	}, nil
}

func (c *Config) entry(ctx context.Context, k *kernel, u *net.UDPConn, ch <-chan packet) {
	exit := netip.AddrPortFrom(c.Exit, uint16(c.Port))
	send := func(b []byte) { u.WriteToUDPAddrPort(b, exit) }
	olds := newOld(k)
	var (
		cur, next    *session // in use; agreed on, but the exit has not said that it can receive
		off          *offer
		pt           path
		began, heard time.Time
		tries        int
		said         string
	)
	say := func(f string, a ...any) { // the same trouble once
		if s := fmt.Sprintf(f, a...); s != said {
			said = s
			c.Logf("%s", s)
		}
	}
	drop := func() {
		if next != nil {
			k.remove(next.id)
		}
		off, next = nil, nil
	}
	tick := time.NewTicker(resend)
	defer tick.Stop()
	var pinged time.Time
	step := func() {
		olds.sweep()
		now := time.Now()
		if cur != nil && now.Sub(heard) > deadAfter {
			say("the exit does not answer any more; connecting again")
			olds.retire(cur)
			cur = nil
		}
		if cur != nil && now.Sub(pinged) >= pingEvery {
			pinged = now
			send(cur.seal(mPing))
		}
		if off == nil && next == nil && (cur == nil || now.Sub(began) >= renew) {
			var err error
			if off, err = begin(c.PSK, c.Wire); err != nil {
				say("%v", err)
				return
			}
			tries = 0
		}
		if off == nil && next == nil {
			return
		}
		most := 8
		if next != nil { // the exit may have to load modules first
			most = 25
		}
		if tries++; tries > most { // begin anew, with other keys
			if cur == nil {
				say("no answer from the exit on UDP port %d", c.Port)
			}
			drop()
			return
		}
		if next != nil {
			send(next.seal(mConfirm))
		} else {
			send(off.msg)
		}
	}
	step()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			step()
		case p, ok := <-ch:
			if !ok {
				return
			}
			typ, id, body, ok := parse(p.data)
			if !ok || p.from != exit {
				continue
			}
			switch {
			case typ == mResp && off != nil && id == off.s.id:
				s, err := off.finish(body)
				if err != nil {
					continue
				}
				if pt, err = c.path(u, exit); err == nil {
					err = k.add(s, pt, life())
				}
				if err != nil {
					say("%v", err)
					off = nil
					continue
				}
				off, next, tries = nil, s, 0
				send(next.seal(mConfirm))
			case typ == mAck && next != nil && id == next.id && next.open(p.data):
				if err := k.use(next, pt); err != nil {
					say("%v", err)
					drop()
					continue
				}
				if cur == nil {
					said = ""
					c.Logf("IPsec is up with %s", exit.Addr())
				}
				olds.retire(cur)
				cur, next = next, nil
				began, heard = time.Now(), time.Now()
			case typ == mPong && cur != nil && id == cur.id && cur.open(p.data):
				heard = time.Now()
			}
		}
	}
}

// Exit sets up the exit's end, like Entry.
func Exit(ctx context.Context, c Config) (run func(), err error) {
	k, u, ch, err := c.start(ctx, net.JoinHostPort(c.Bind, fmt.Sprint(c.Port)), false)
	if err != nil {
		return nil, err
	}
	return func() {
		defer k.down()
		defer u.Close()
		c.exit(ctx, k, u, ch)
	}, nil
}

// maxPending limits what repeated old init messages can take up.
const maxPending = 16

type pending struct {
	s     *session
	reply []byte
	till  time.Time
}

func (c *Config) exit(ctx context.Context, k *kernel, u *net.UDPConn, ch <-chan packet) {
	wait := map[sessionID]*pending{}
	olds := newOld(k)
	var cur *session
	tick := time.NewTicker(resend)
	defer tick.Stop()
	for {
		var p packet
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			olds.sweep()
			for id, w := range wait {
				if time.Now().After(w.till) {
					delete(wait, id)
				}
			}
			continue
		case x, ok := <-ch:
			if !ok {
				return
			}
			p = x
		}
		typ, id, body, ok := parse(p.data)
		if !ok {
			continue
		}
		send := func(b []byte) { u.WriteToUDPAddrPort(b, p.from) }
		w := wait[id]
		switch {
		case typ == mInit && w != nil:
			send(w.reply)
		case typ == mInit && len(wait) < maxPending && (cur == nil || id != cur.id) && olds.live[id] == nil:
			// Nothing is told to the kernel yet: this may be a copy of an old message.
			if s, reply, err := answer(c.PSK, c.Wire, id, body); err == nil {
				wait[id] = &pending{s, reply, time.Now().Add(15 * time.Second)}
				send(reply)
			}
		case typ == mConfirm && w != nil && w.s.open(p.data):
			delete(wait, id)
			pt, err := c.path(u, p.from)
			if err == nil {
				err = k.add(w.s, pt, life())
			}
			if err == nil {
				if err = k.use(w.s, pt); err != nil {
					k.remove(id)
				}
			}
			if err != nil {
				c.Logf("%v", err)
				continue
			}
			if cur == nil {
				c.Logf("IPsec is up with %s", p.from.Addr())
			}
			olds.retire(cur)
			cur = w.s
			send(cur.seal(mAck))
		case typ == mConfirm && cur != nil && id == cur.id && cur.open(p.data): // the ack was lost
			send(cur.seal(mAck))
		case typ == mPing && cur != nil && id == cur.id && cur.open(p.data):
			send(cur.seal(mPong))
		case typ == mPing && olds.live[id] != nil && olds.live[id].open(p.data):
			send(olds.live[id].seal(mPong))
		}
	}
}
