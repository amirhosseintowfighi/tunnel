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

// The keys change while traffic runs both ways, and no packet is lost.
func TestRekeyUnderTraffic(t *testing.T) {
	srvK, _ := secure.GenerateKey()
	cliK, _ := secure.GenerateKey()
	sc, _ := net.ListenPacket("udp", "127.0.0.1:0")
	cc, _ := net.ListenPacket("udp", "127.0.0.1:0")
	sd, cd := newDev(), newDev()
	raw := []facade.Facade{facade.Raw{}}
	sl := New(Config{Server: true, Static: srvK, Allowed: [][]byte{cliK.Public}, Conn: sc, Facades: raw, Dev: sd, Logf: t.Logf})
	cl := New(Config{Static: cliK, PeerPub: srvK.Public, Conn: cc, Remote: sc.LocalAddr(), Facades: raw, Dev: cd, Rekey: time.Second, Logf: t.Logf})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go sl.Run(ctx)
	go cl.Run(ctx)
	for end := time.Now().Add(5 * time.Second); cl.Facade() == "" || sl.Facade() == ""; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("no session")
		}
	}
	cur := func(l *Link) *secure.Session { l.mu.Lock(); defer l.mu.Unlock(); return l.sess }
	seenC, seenS := map[*secure.Session]bool{}, map[*secure.Session]bool{}
	sent, lost := 0, 0
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end); {
		for _, d := range []struct{ from, to *fakeDev }{{cd, sd}, {sd, cd}} {
			want := ipv4(200, byte(sent))
			sent++
			d.from.in <- want
			select {
			case got := <-d.to.out:
				if !bytes.Equal(got, want) {
					t.Fatal("wrong packet")
				}
			case <-time.After(time.Second):
				lost++
			}
		}
		seenC[cur(cl)], seenS[cur(sl)] = true, true
		time.Sleep(time.Millisecond)
	}
	t.Logf("%d packets, %d lost, keys: client %d, server %d", sent, lost, len(seenC), len(seenS))
	if lost > 0 || len(seenC) < 3 || len(seenS) < 3 {
		t.Fatal("changing the keys must happen, and must not cost packets")
	}
}
