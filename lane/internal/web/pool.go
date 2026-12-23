package web

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"lane/internal/tun"
)

// PoolSize is how many TCP connections a stream carrier uses side by side. One
// connection over a long, lossy path is limited by its own losses, and one lost
// segment holds up everything behind it; several share the load. A packet goes to
// whichever connection can send. (Tying each flow to one connection keeps its
// packets in order, but test/e2e_wan.sh measured it slower at 1-5% loss.)
// More than four is not better: every new connection probes for the speed of the
// path, and together they overrun it.
const PoolSize = 4

// A pool introduces itself in-band: the first frame of every connection is a
// hello with the pool's id, and the other side answers with one. Only then are
// the further connections opened: a peer older than v1.1.1 does not answer
// (it drops the frame, which is not an IP packet) and keeps one connection.
var helloMagic = []byte("\x00FLPOOL1")

const helloLen = 24 // magic and a 16-byte id

func hello(id []byte) []byte {
	f := binary.BigEndian.AppendUint16(nil, helloLen)
	return append(append(f, helloMagic...), id...)
}

func helloID(p []byte) (string, bool) {
	if len(p) != helloLen || !bytes.HasPrefix(p, helloMagic) {
		return "", false
	}
	return string(p[len(helloMagic):]), true
}

// Dialer opens one connection of a pool.
type Dialer func(context.Context) (net.Conn, *bufio.Reader, error)

// KeepPool runs n connections side by side until ctx ends. member(i, dev) runs
// connection i until it ends; it is called again after a pause.
func KeepPool(ctx context.Context, n int, dev tun.Device, member func(i int, dev tun.Device)) {
	dev = shared{dev, packetsOf(ctx, dev)}
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				member(i, dev)
				select {
				case <-ctx.Done():
				case <-time.After(2 * time.Second):
				}
			}
		}()
	}
	wg.Wait()
}

// DialPool keeps n connections made by dial open and pumps them to dev until
// ctx ends.
func DialPool(ctx context.Context, n int, dial Dialer, dev tun.Device, opt PumpOpts, logf func(string, ...any)) {
	id := make([]byte, helloLen-len(helloMagic))
	rand.Read(id)
	known := make(chan struct{})
	var once sync.Once
	opt.onHello = func() { once.Do(func() { close(known) }) }
	var mu sync.Mutex
	last := ""
	say := func(err error) { // the members fail alike: say it once
		mu.Lock()
		defer mu.Unlock()
		if s := fmt.Sprint(err); s != last && ctx.Err() == nil && logf != nil {
			last = s
			logf("connection ended: %v", err)
		}
	}
	KeepPool(ctx, n, dev, func(i int, dev tun.Device) {
		if i > 0 {
			select {
			case <-known:
			case <-ctx.Done():
				return
			}
		}
		c, br, err := dial(ctx)
		if err == nil {
			c.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if _, err = c.Write(hello(id)); err != nil {
				c.Close()
			} else {
				c.SetWriteDeadline(time.Time{})
				err = Pump(ctx, c, br, dev, opt)
			}
		}
		say(err)
	})
}

// Pools is the accepting side. Only the connections of the newest pool are
// kept: those a restarted peer left behind would go on taking packets.
type Pools struct {
	ctx context.Context
	dev tun.Device
	opt PumpOpts

	mu     sync.Mutex
	id     string
	cur    context.Context
	cancel context.CancelFunc
}

func NewPools(ctx context.Context, dev tun.Device, opt PumpOpts) *Pools {
	return &Pools{ctx: ctx, dev: shared{dev, packetsOf(ctx, dev)}, opt: opt}
}

// Join returns the context and the device of pool id, ending the pool before
// it. An empty id is a pool of its own.
func (p *Pools) Join(id string) (context.Context, tun.Device) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cur == nil || id == "" || p.id != id {
		if p.cancel != nil {
			p.cancel()
		}
		p.id = id
		p.cur, p.cancel = context.WithCancel(p.ctx)
	}
	return p.cur, p.dev
}

// Serve pumps one accepted connection until it ends.
func (p *Pools) Serve(c net.Conn, br *bufio.Reader) error {
	defer c.Close()
	stop := context.AfterFunc(p.ctx, func() { c.Close() })
	defer stop()
	if p.opt.Idle > 0 {
		c.SetReadDeadline(time.Now().Add(p.opt.Idle))
	}
	h, err := br.Peek(2)
	if err != nil {
		return err
	}
	id, ok := "", false
	if binary.BigEndian.Uint16(h) == helloLen {
		f, err := br.Peek(2 + helloLen)
		if err != nil {
			return err
		}
		if id, ok = helloID(f[2:]); ok {
			br.Discard(2 + helloLen)
			if id == "" {
				return errors.New("bad hello")
			}
			if _, err := c.Write(hello([]byte(id))); err != nil {
				return err
			}
		}
	}
	ctx, dev := p.Join(id)
	return Pump(ctx, c, br, dev, p.opt)
}

// shared is a device whose packets all connections of a pool take from a single
// queue.
type shared struct {
	tun.Device
	ch <-chan []byte
}

func (s shared) Packets() <-chan []byte { return s.ch }

// packetsOf returns the packet queue of dev, giving it a reader if it has none.
func packetsOf(ctx context.Context, dev tun.Device) <-chan []byte {
	if pk, ok := dev.(tun.Packeter); ok {
		return pk.Packets()
	}
	ch := make(chan []byte, 64)
	go func() {
		defer close(ch)
		buf := make([]byte, 65536)
		for {
			n, err := dev.Read(buf)
			if err != nil {
				return
			}
			select {
			case ch <- append([]byte(nil), buf[:n]...):
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch
}
