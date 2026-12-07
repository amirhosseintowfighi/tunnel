package rakhsh

import (
	"bytes"
	"context"
	"crypto/tls"
	"net"
	"path/filepath"
	"testing"
	"time"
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

func TestDTLSKCPFECEndToEnd(t *testing.T) {
	d := t.TempDir()
	sp, err := GenCert(filepath.Join(d, "s"))
	if err != nil {
		t.Fatal(err)
	}
	cp, _ := GenCert(filepath.Join(d, "c"))
	sc, _ := tls.LoadX509KeyPair(filepath.Join(d, "s.crt"), filepath.Join(d, "s.key"))
	cc, _ := tls.LoadX509KeyPair(filepath.Join(d, "c.crt"), filepath.Join(d, "c.key"))
	pc, _ := net.ListenPacket("udp", "127.0.0.1:0")
	addr := pc.LocalAddr().(*net.UDPAddr)
	pc.Close()
	sd, cd := nd(), nd()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	go RunServer(ctx, addr, sc, []string{cp}, sd, t.Logf)
	time.Sleep(300 * time.Millisecond)
	go RunClient(ctx, addr, cc, sp, cd, t.Logf)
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
	pc, _ := net.ListenPacket("udp", "127.0.0.1:0")
	addr := pc.LocalAddr().(*net.UDPAddr)
	pc.Close()
	sd, cd := nd(), nd()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_ = sp
	go RunServer(ctx, addr, sc, []string{"00"}, sd, t.Logf) // client pin not allowed
	time.Sleep(300 * time.Millisecond)
	go RunClient(ctx, addr, cc, sp, cd, t.Logf)
	cd.in <- pkt(50, 1)
	select {
	case <-sd.out:
		t.Fatal("unauthorised client got through")
	case <-time.After(4 * time.Second):
	}
}
