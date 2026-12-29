package carrier

import (
	"context"
	"net"
	"testing"
)

// A program that has the port on a local address only must not stop a carrier;
// one that has it on every address does.
func TestListenBesideALocalProgram(t *testing.T) {
	ip := OwnIP("")
	if ip == "" || net.ParseIP(ip).IsLoopback() {
		t.Skip("this machine has no address of its own")
	}
	for _, c := range []struct {
		busy string
		ok   bool
	}{{"127.0.0.2:0", true}, {"0.0.0.0:0", false}} {
		busy, err := net.Listen("tcp4", c.busy)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		l, err := (&exitServer{bind: "0.0.0.0"}).listen(ctx, busy.Addr().(*net.TCPAddr).Port, t.Logf)
		if (err == nil) != c.ok {
			t.Errorf("beside %s: %v", busy.Addr(), err)
		}
		if err == nil && l.Addr().(*net.TCPAddr).IP.String() != ip {
			t.Errorf("listens on %s, not on %s", l.Addr(), ip)
		}
		cancel()
		busy.Close()
	}
}
