package carrier

import (
	"context"
	"net"
	"strconv"
	"testing"
	"time"

	"lane/internal/config"
	"lane/internal/ops"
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

// The programs that open the port themselves get an address that is free, and
// the port is free again when they start.
func TestBindForPrograms(t *testing.T) {
	ip := OwnIP("")
	if ip == "" || net.ParseIP(ip).IsLoopback() {
		t.Skip("this machine has no address of its own")
	}
	port := func(a net.Addr) int {
		_, p, _ := net.SplitHostPort(a.String())
		n, _ := strconv.Atoi(p)
		return n
	}
	hold := func(udp bool, addr string) (net.Addr, func() error) {
		if udp {
			pc, err := net.ListenPacket("udp4", addr)
			if err != nil {
				t.Fatal(err)
			}
			return pc.LocalAddr(), pc.Close
		}
		l, err := net.Listen("tcp4", addr)
		if err != nil {
			t.Fatal(err)
		}
		return l.Addr(), l.Close
	}
	for _, c := range []struct{ proto, wire string }{{"xray", ""}, {"frp", ""}, {"backhaul", ""}, {"khaymali", ""}, {"lightway", "tcp"}, {"lightway", "udp"}} {
		udp := c.wire == "udp"
		for _, at := range []struct{ busy, bind, want string }{
			{"", "0.0.0.0", "0.0.0.0"},
			{"127.0.0.2:0", "0.0.0.0", ip},
			{"127.0.0.2:0", "127.0.0.4", "127.0.0.4"}, // a chosen address is kept
			{"0.0.0.0:0", "0.0.0.0", ""},
		} {
			t.Run(c.proto+c.wire+"/"+at.busy+"/"+at.bind, func(t *testing.T) {
				if at.busy != "" { // else another one could take the port just released
					t.Parallel() // a port in use is waited for
				}
				first := at.busy
				if first == "" {
					first = "0.0.0.0:0"
				}
				a, release := hold(udp, first)
				if at.busy == "" {
					release()
				} else {
					defer release()
				}
				sc := config.ServerCarrier{Carrier: config.Carrier{Proto: c.proto, Wire: c.wire, Port: port(a)}}
				got, err := (&exitServer{bind: at.bind}).bindFor(context.Background(), sc, t.Logf)
				if got != at.want || (err == nil) != (at.want != "") {
					t.Fatalf("%q, %v; want %q", got, err, at.want)
				}
				if err != nil {
					return
				}
				// free for the program; a command that starts at this moment holds
				// a copy of the socket for an instant
				addr := net.JoinHostPort(got, strconv.Itoa(sc.Port))
				if udp {
					for i := 0; i < 20; i++ {
						var pc net.PacketConn
						if pc, err = net.ListenPacket("udp4", addr); err == nil {
							pc.Close()
							return
						}
						time.Sleep(50 * time.Millisecond)
					}
				} else if l, e := ops.ListenTCP(context.Background(), addr); e == nil {
					l.Close()
				} else {
					err = e
				}
				if err != nil {
					t.Error(err)
				}
			})
		}
	}
}
