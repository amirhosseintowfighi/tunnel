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

// Somebody who recorded a handshake and plays it back from another address
// must not cut the session in use.
func TestReplayedHandshakeKeepsTheSession(t *testing.T) {
	srvK, _ := secure.GenerateKey()
	cliK, _ := secure.GenerateKey()
	sc, _ := net.ListenPacket("udp", "127.0.0.1:0")
	cc, _ := net.ListenPacket("udp", "127.0.0.1:0")
	evil, _ := net.ListenPacket("udp", "127.0.0.1:0")
	defer evil.Close()
	rec := &recorder{PacketConn: cc, first: make(chan []byte, 1)}
	sd, cd := newDev(), newDev()
	raw := []facade.Facade{facade.Raw{}}
	sl := New(Config{Server: true, Static: srvK, Allowed: [][]byte{cliK.Public}, Conn: sc, Facades: raw, Dev: sd, Logf: t.Logf})
	cl := New(Config{Static: cliK, PeerPub: srvK.Public, Conn: rec, Remote: sc.LocalAddr(), Facades: raw, Dev: cd, Logf: t.Logf})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go sl.Run(ctx)
	go cl.Run(ctx)

	hs1 := <-rec.first
	for end := time.Now().Add(5 * time.Second); cl.Facade() == "" || sl.Facade() == ""; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("no session")
		}
	}
	for i := 0; i < 2*maxNext; i++ {
		evil.WriteTo(hs1, sc.LocalAddr())
	}
	time.Sleep(200 * time.Millisecond)
	for _, d := range []struct {
		name     string
		from, to *fakeDev
	}{{"client to server", cd, sd}, {"server to client", sd, cd}} {
		want := ipv4(100, 7)
		d.from.in <- want
		select {
		case got := <-d.to.out:
			if !bytes.Equal(got, want) {
				t.Fatalf("%s: wrong packet", d.name)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s: the replay cut the session", d.name)
		}
	}
}

type recorder struct {
	net.PacketConn
	first chan []byte
}

func (r *recorder) WriteTo(b []byte, a net.Addr) (int, error) {
	select {
	case r.first <- append([]byte(nil), b...):
	default:
	}
	return r.PacketConn.WriteTo(b, a)
}
