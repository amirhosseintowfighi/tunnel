package dgram

import (
	"bytes"
	"cmp"
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"lane/internal/facade"
	"lane/internal/shim"
)

type dev struct{ in, out chan []byte }

func (d *dev) Read(p []byte) (int, error) {
	b, ok := <-d.in
	if !ok {
		return 0, net.ErrClosed
	}
	return copy(p, b), nil
}
func (d *dev) Write(p []byte) (int, error) { d.out <- append([]byte(nil), p...); return len(p), nil }
func (d *dev) Close() error                { return nil }
func nd() *dev                             { return &dev{make(chan []byte, 64), make(chan []byte, 64)} }

func pkt(n int, b byte) []byte {
	p := make([]byte, 20+n)
	p[0] = 0x45
	p[2], p[3] = byte(len(p)>>8), byte(len(p))
	for i := 20; i < len(p); i++ {
		p[i] = b
	}
	return p
}

// wire is overridden per test to run the same stack over different carriers.
var wire = func(c net.PacketConn) net.PacketConn { return c }

func TestOverDNSFacade(t *testing.T) {
	old := wire
	defer func() { wire = old }()
	// client sockets use a client-side DNS facade; the server side gets its own
	n := 0
	wire = func(c net.PacketConn) net.PacketConn {
		n++
		return &shim.Conn{PacketConn: c, F: &facade.DNS{}, Reply: n == 1} // first wrap call is the server socket
	}
	endToEnd(t, false, false)
}

func TestEndToEnd(t *testing.T) { endToEnd(t, false, false) }

// The two servers are not updated at the same moment.
func TestWithAnOlderPeer(t *testing.T) {
	t.Run("old exit", func(t *testing.T) { endToEnd(t, true, false) })
	t.Run("old entry", func(t *testing.T) { endToEnd(t, false, true) })
}

func endToEnd(t *testing.T, oldServer, oldClient bool) {
	d := t.TempDir()
	sp, err := GenCert(filepath.Join(d, "s"))
	if err != nil {
		t.Fatal(err)
	}
	cp, _ := GenCert(filepath.Join(d, "c"))
	sc, _ := tls.LoadX509KeyPair(filepath.Join(d, "s.crt"), filepath.Join(d, "s.key"))
	cc, _ := tls.LoadX509KeyPair(filepath.Join(d, "c.crt"), filepath.Join(d, "c.key"))
	sw, _ := net.ListenPacket("udp", "127.0.0.1:0")
	addr := sw.LocalAddr()
	sd, cd := nd(), nd()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	go RunServer(ctx, ServerOpts{Cert: sc, Allow: func(p string) bool { return p == cp }, Conn: wire(sw), Dev: sd, Logf: quiet, old: oldServer})
	go RunClient(ctx, ClientOpts{Cert: cc, ServerPin: sp, Dev: cd, Logf: quiet, old: oldClient, Dial: func() (net.PacketConn, net.Addr, error) {
		c, err := net.ListenPacket("udp", "127.0.0.1:0")
		return wire(c), addr, err
	}})
	for i := 0; i < 50; i++ { // 50 packets, mixed sizes, both directions
		w := pkt(100+i*20, byte(i))
		cd.in <- w
		select {
		case g := <-sd.out:
			if !bytes.Equal(g, w) {
				t.Fatalf("pkt %d mismatch", i)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("pkt %d lost", i)
		}
		sd.in <- w
		select {
		case g := <-cd.out:
			if !bytes.Equal(g, w) {
				t.Fatalf("rev %d mismatch", i)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("rev %d lost", i)
		}
	}
}

func TestWrongPinRejected(t *testing.T) {
	d := t.TempDir()
	sp, _ := GenCert(filepath.Join(d, "s"))
	GenCert(filepath.Join(d, "c"))
	sc, _ := tls.LoadX509KeyPair(filepath.Join(d, "s.crt"), filepath.Join(d, "s.key"))
	cc, _ := tls.LoadX509KeyPair(filepath.Join(d, "c.crt"), filepath.Join(d, "c.key"))
	sw, _ := net.ListenPacket("udp", "127.0.0.1:0")
	addr := sw.LocalAddr()
	sd, cd := nd(), nd()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	go RunServer(ctx, ServerOpts{Cert: sc, Allow: func(string) bool { return false }, Conn: wire(sw), Dev: sd, Logf: quiet})
	go RunClient(ctx, ClientOpts{Cert: cc, ServerPin: sp, Dev: cd, Logf: quiet, Dial: func() (net.PacketConn, net.Addr, error) {
		c, err := net.ListenPacket("udp", "127.0.0.1:0")
		return wire(c), addr, err
	}})
	cd.in <- pkt(50, 1)
	select {
	case <-sd.out:
		t.Fatal("unauthorised client got through")
	case <-time.After(4 * time.Second):
	}
}

// mute loses everything it is told to send once it is off.
type mute struct {
	net.PacketConn
	off *atomic.Bool
}

func (m mute) WriteTo(b []byte, a net.Addr) (int, error) {
	if m.off.Load() {
		return len(b), nil
	}
	return m.PacketConn.WriteTo(b, a)
}

// An entry that crashed says no goodbye. When it comes back from the same
// address (as over ICMP and raw TCP), it must not have to wait until the exit
// gives up the old session.
func TestCrashedPeerComesBackAtOnce(t *testing.T) {
	d := t.TempDir()
	sp, _ := GenCert(filepath.Join(d, "s"))
	cp, _ := GenCert(filepath.Join(d, "c"))
	sc, _ := tls.LoadX509KeyPair(filepath.Join(d, "s.crt"), filepath.Join(d, "s.key"))
	cc, _ := tls.LoadX509KeyPair(filepath.Join(d, "c.crt"), filepath.Join(d, "c.key"))
	sw, _ := net.ListenPacket("udp", "127.0.0.1:0")
	sd := nd()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	go RunServer(ctx, ServerOpts{Cert: sc, Allow: func(p string) bool { return p == cp }, Conn: sw, Dev: sd, Logf: quiet})
	from := ""
	for i := range 3 {
		var off atomic.Bool
		c, err := net.ListenPacket("udp", cmp.Or(from, "127.0.0.1:0"))
		if err != nil {
			t.Fatal(err)
		}
		from = c.LocalAddr().String()
		cd := nd()
		cctx, crash := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() {
			defer close(done)
			RunClient(cctx, ClientOpts{Cert: cc, ServerPin: sp, Dev: cd, Logf: quiet, Dial: func() (net.PacketConn, net.Addr, error) {
				return mute{c, &off}, sw.LocalAddr(), nil
			}})
		}()
		start, w := time.Now(), pkt(200, byte(i))
		cd.in <- w
		again := time.NewTicker(100 * time.Millisecond) // a packet can overtake the end of the handshake and get lost
		for got := false; !got; {
			select {
			case g := <-sd.out:
				got = bytes.Equal(g, w) // else a repeated one of the start before
			case <-again.C:
				cd.in <- w
				if time.Since(start) > 8*time.Second {
					t.Fatalf("start %d: nothing arrives", i+1)
				}
			}
		}
		again.Stop()
		t.Logf("start %d: up after %v", i+1, time.Since(start))
		off.Store(true)
		crash()
		<-done
	}
}

// A client whose packets all vanish must still stop at once, or its device is
// not free for the next start.
func TestStopWithoutAnswer(t *testing.T) {
	d := t.TempDir()
	GenCert(filepath.Join(d, "c"))
	cc, _ := tls.LoadX509KeyPair(filepath.Join(d, "c.crt"), filepath.Join(d, "c.key"))
	hole, _ := net.ListenPacket("udp", "127.0.0.1:0")
	defer hole.Close()
	for _, after := range []time.Duration{0, 300 * time.Millisecond, 1500 * time.Millisecond} {
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() {
			defer close(done)
			RunClient(ctx, ClientOpts{Cert: cc, ServerPin: "x", Dev: nd(), Logf: quiet, Dial: func() (net.PacketConn, net.Addr, error) {
				c, err := net.ListenPacket("udp", "127.0.0.1:0")
				return c, hole.LocalAddr(), err
			}})
		}()
		time.Sleep(after)
		cancel()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			buf := make([]byte, 1<<16)
			t.Fatalf("still running 3 s after the stop (stopped after %v)\n%s", after, buf[:runtime.Stack(buf, true)])
		}
	}
}

// quiet: sessions may still log when the test is over
func quiet(string, ...any) {}

// An exit that stops or reads its configuration again says so: an entry that is
// not told waits for the silent exit until it gives the session up.
func TestStoppedExitSaysGoodbye(t *testing.T) {
	for _, old := range []bool{false, true} {
		for range 2 {
			d := t.TempDir()
			sp, _ := GenCert(filepath.Join(d, "s"))
			cp, _ := GenCert(filepath.Join(d, "c"))
			sc, _ := tls.LoadX509KeyPair(filepath.Join(d, "s.crt"), filepath.Join(d, "s.key"))
			cc, _ := tls.LoadX509KeyPair(filepath.Join(d, "c.crt"), filepath.Join(d, "c.key"))
			sw, _ := net.ListenPacket("udp", "127.0.0.1:0")
			up, said := make(chan bool, 9), make(chan string, 9)
			ctx, cancel := context.WithCancel(t.Context())
			sctx, stop := context.WithCancel(ctx)
			ended, left := make(chan struct{}), make(chan struct{})
			go func() {
				defer close(ended)
				RunServer(sctx, ServerOpts{Cert: sc, Allow: func(p string) bool { return p == cp }, Conn: sw, Dev: nd(), Logf: quiet, old: old, OnUp: func() { up <- true }})
			}()
			go func() {
				defer close(left)
				RunClient(ctx, ClientOpts{Cert: cc, ServerPin: sp, Dev: nd(), Dial: func() (net.PacketConn, net.Addr, error) {
					c, err := net.ListenPacket("udp", "127.0.0.1:0")
					return c, sw.LocalAddr(), err
				}, Logf: func(f string, a ...any) {
					if s := fmt.Sprintf(f, a...); strings.Contains(s, "ended") {
						said <- s
					}
				}})
			}()
			select {
			case <-up:
			case <-time.After(10 * time.Second):
				t.Fatal("no session")
			}
			time.Sleep(200 * time.Millisecond)
			stop()
			at := time.Now()
			select {
			case <-ended:
				t.Log("stopped after", time.Since(at))
			case <-time.After(3 * time.Second):
				t.Fatal("the exit does not stop")
			}
			select {
			case s := <-said:
				t.Log(s)
			case <-time.After(3 * time.Second):
				t.Fatalf("the entry was not told (old peer: %v)", old)
			}
			cancel()
			<-left
		}
	}
}
