package link

import (
	"bytes"
	"context"
	"net"
	"testing"
	"time"

	"lane/internal/facade"
	"lane/internal/secure"
)

type fakeDev struct{ in, out chan []byte }

func newDev() *fakeDev { return &fakeDev{make(chan []byte, 64), make(chan []byte, 64)} }
func (d *fakeDev) Read(p []byte) (int, error) {
	b, ok := <-d.in
	if !ok {
		return 0, net.ErrClosed
	}
	return copy(p, b), nil
}
func (d *fakeDev) Write(p []byte) (int, error) {
	d.out <- append([]byte(nil), p...)
	return len(p), nil
}
func (d *fakeDev) Close() error { return nil }

func ipv4(payloadLen int, tag byte) []byte {
	p := make([]byte, 20+payloadLen)
	p[0] = 0x45
	p[2], p[3] = byte(len(p)>>8), byte(len(p))
	p[9] = 17
	for i := 20; i < len(p); i++ {
		p[i] = tag
	}
	return p
}

// run connects a client offering cliFacades to a server accepting srvFacades
// through a middle UDP proxy that drops every packet for which drop() is true.
func run(t *testing.T, cliF, srvF []facade.Facade, drop func([]byte) bool) (name string) {
	srvK, _ := secure.GenerateKey()
	cliK, _ := secure.GenerateKey()
	sc, _ := net.ListenPacket("udp", "127.0.0.1:0")
	mc, _ := net.ListenPacket("udp", "127.0.0.1:0") // filter box
	cc, _ := net.ListenPacket("udp", "127.0.0.1:0")
	sd, cd := newDev(), newDev()
	sl := New(Config{Server: true, Static: srvK, Allowed: [][]byte{cliK.Public}, Conn: sc, Facades: srvF, Dev: sd, MaxPad: 16, Logf: t.Logf})
	cl := New(Config{Static: cliK, PeerPub: srvK.Public, Conn: cc, Remote: mc.LocalAddr(), Facades: cliF, Dev: cd, MaxPad: 16, Logf: t.Logf})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	go sl.Run(ctx)
	go cl.Run(ctx)
	// relay with filter: client<->srv
	go func() {
		buf := make([]byte, 65536)
		var cliAddr net.Addr
		for {
			mc.SetReadDeadline(time.Now().Add(25 * time.Second))
			n, from, err := mc.ReadFrom(buf)
			if err != nil {
				return
			}
			if drop(buf[:n]) {
				continue
			}
			if from.String() == sc.LocalAddr().String() {
				mc.WriteTo(buf[:n], cliAddr)
			} else {
				cliAddr = from
				mc.WriteTo(buf[:n], sc.LocalAddr())
			}
		}
	}()
	want := ipv4(300, 0xAB)
	deadline := time.After(15 * time.Second)
	for {
		cd.in <- want
		select {
		case got := <-sd.out:
			if !bytes.Equal(got, want) {
				t.Fatal("payload mismatch")
			}
			back := ipv4(100, 0xCD)
			sd.in <- back
			select {
			case g := <-cd.out:
				if !bytes.Equal(g, back) {
					t.Fatal("reverse mismatch")
				}
				return cl.Facade()
			case <-time.After(3 * time.Second):
				t.Fatal("no reverse traffic")
			}
		case <-time.After(1200 * time.Millisecond):
		case <-deadline:
			t.Fatal("tunnel never carried a packet")
		}
	}
}

func TestDNSFacadeEndToEnd(t *testing.T) {
	f := func() []facade.Facade { return []facade.Facade{&facade.DNS{}, facade.Raw{}} }
	if got := run(t, f(), f(), func([]byte) bool { return false }); got != "dns" {
		t.Fatalf("expected dns facade, got %s", got)
	}
}

// A filter that kills anything that is not a valid DNS message must push the
// client from "udp" to "dns" automatically.
func TestAutoFallbackToDNS(t *testing.T) {
	probe := &facade.DNS{}
	onlyDNS := func(p []byte) bool { _, ok := probe.Unwrap(p); return !ok }
	cli := []facade.Facade{facade.Raw{}, &facade.DNS{}}
	srv := []facade.Facade{&facade.DNS{}, facade.Raw{}}
	if got := run(t, cli, srv, onlyDNS); got != "dns" {
		t.Fatalf("expected fallback to dns, got %s", got)
	}
}
