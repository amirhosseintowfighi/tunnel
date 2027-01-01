package carrier

import (
	"bytes"
	"context"
	"flag"
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"lane/internal/config"
	"lane/internal/secure"
	"lane/internal/web"
	"lane/internal/xray"
)

var golden = flag.Bool("golden", false, "write the golden files")

func check(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *golden {
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte(got), 0o644)
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("%s changed:\n%s", name, got)
	}
}

// The files that the helper programs get. Those of the usual direction are as
// v1.4.0 wrote them.
func TestHelperConfigs(t *testing.T) {
	c := config.Carrier{Name: "frp", Port: 7000, Subnet: "10.77.1.4/30", Token: "TOKEN"}
	exit, entry, err := pipeAddrs(c.Subnet)
	if err != nil {
		t.Fatal(err)
	}
	k := xray.Keys{UUID: "UUID", PublicKey: "PUB", PrivateKey: "PRIV", ShortID: "ab12", SNI: "www.example.com"}
	pub := k
	pub.PrivateKey = ""
	for name, got := range map[string]string{
		"frpc.toml":             frpClientConfig(c, "198.51.100.7", entry),
		"frps.toml":             frpServerConfig(c, "0.0.0.0", exit),
		"backhaul-client.toml":  backhaulClientConfig(c, "198.51.100.7:3080"),
		"backhaul-server.toml":  backhaulServerConfig(c, "0.0.0.0:3080", at(exit, pipeExitPort), at(entry, pipeEntryPort)),
		"reverse-frps.toml":     frpEntryConfig(c, entry),
		"reverse-frpc.toml":     frpExitConfig(c, "203.0.113.9", exit),
		"reverse-xray-in.json":  xray.ReverseEntryConfig(k, entry, pipeDoorPort, pipeEntryPort),
		"reverse-xray-out.json": xray.ReverseExitConfig(pub, "203.0.113.9", 8443, 2, exit, pipeExitPort),
	} {
		check(t, name, got)
	}
	if s := xray.ReverseExitConfig(pub, "203.0.113.9", 8443, web.PoolSize, exit, pipeExitPort); strings.Contains(s, "PRIV") || strings.Count(s, `"to-entry-`) != web.PoolSize {
		t.Error(s)
	}
}

func TestFrpAllowed(t *testing.T) {
	for in, want := range map[string]bool{
		`{"op":"NewProxy","content":{"proxy_name":"fastlane-frp","proxy_type":"tcp","remote_port":29000}}`:             true,
		`{"op":"NewProxy","content":{"proxy_name":"fastlane-frp","proxy_type":"tcp","remote_port":29001}}`:             false,
		`{"op":"NewProxy","content":{"proxy_name":"fastlane-frp","proxy_type":"udp","remote_port":29000}}`:             false,
		`{"op":"NewProxy","content":{"proxy_name":"fastlane-frp","proxy_type":"stcp"}}`:                                false,
		`{"op":"NewProxy","content":{"proxy_name":"other","proxy_type":"tcp","remote_port":29000}}`:                    false,
		`{"op":"NewProxy","content":{"proxy_name":"fastlane-frp","proxy_type":"tcp","remote_port":29000,"group":"g"}}`: false,
		`{"op":"Login","content":{}}`: false,
		`{`:                           false,
		``:                            false,
	} {
		if got := frpAllowed("frp", []byte(in)); got != want {
			t.Errorf("%s: %v", in, got)
		}
	}
}

func TestGateLimits(t *testing.T) {
	g, now := newGate("198.51.100.200"), time.Unix(1000, 0)
	g.now = func() time.Time { return now }
	a, b := netip.MustParseAddr("192.0.2.1"), netip.MustParseAddr("192.0.2.2")
	in := func(x netip.Addr, n int) (ok int) {
		for range n {
			if g.enter(x) {
				ok++
			}
		}
		return ok
	}
	if n := in(a, 200); n != gateBurst {
		t.Error("at once:", n)
	}
	if n := in(b, 1); n != 1 {
		t.Error("another address has to wait")
	}
	now = now.Add(10 * time.Second)
	if n := in(a, 200); n != 10*gateRate {
		t.Error("ten seconds later:", n)
	}
	now = now.Add(time.Hour)
	if n := in(a, 200); n != gateSource-gateBurst-10*gateRate {
		t.Error("open at a time:", n)
	}
	g.leave(a)
	if n := in(a, 9); n != 1 {
		t.Error("after one left:", n)
	}
	for i := range 10 { // others, until everything is taken
		in(netip.AddrFrom4([4]byte{198, 51, 100, byte(i)}), gateBurst)
	}
	if g.all != gateAll || g.enter(netip.MustParseAddr("203.0.113.1")) {
		t.Error("in all:", g.all)
	}
	if n := in(netip.MustParseAddr("198.51.100.200"), 20); n != 20 {
		t.Error("strangers keep the other server out:", n)
	}
	// many addresses: forgotten once they are quiet
	g = newGate("198.51.100.200")
	g.now = func() time.Time { return now }
	for i := range gateKnown {
		x := netip.AddrFrom4([4]byte{10, 0, byte(i >> 8), byte(i)})
		if g.enter(x) {
			g.leave(x)
		}
	}
	if g.enter(a) {
		t.Error("no room, but let in")
	}
	now = now.Add(time.Minute)
	if !g.enter(a) || len(g.from) != 1 {
		t.Error("not forgotten:", len(g.from))
	}
	six := sourceOf(&net.TCPAddr{IP: net.ParseIP("2001:db8::1:2:3:4")})
	if six != netip.MustParseAddr("2001:db8::") || sourceOf(&net.TCPAddr{IP: net.ParseIP("192.0.2.1")}) != a {
		t.Error(six)
	}
}

// A program behind the door is reached only through a session with the key.
func TestWrappedDoor(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	listen := func() net.Listener {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	echo, door := listen(), listen()
	defer echo.Close()
	reached := make(chan struct{}, 9)
	go func() {
		for {
			c, err := echo.Accept()
			if err != nil {
				return
			}
			reached <- struct{}{}
			go func() { io.Copy(c, c); c.Close() }()
		}
	}()
	c := config.Carrier{Token: strings.Repeat("k", 36), Subnet: "10.77.1.8/30"}
	key := wrapKey(c)
	go serveGate(ctx, door, echo.Addr().String(), noiseLock(key), "", t.Logf)

	free := listen()
	at := free.Addr().String()
	free.Close()
	if err := wrapDial(ctx, at, door.Addr().String(), noiseLock(key)); err != nil {
		t.Fatal(err)
	}
	conn, err := net.Dial("tcp", at)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	msg := bytes.Repeat([]byte("through the door "), 20000)
	go conn.Write(msg)
	got := make([]byte, len(msg))
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err := io.ReadFull(conn, got); err != nil || !bytes.Equal(got, msg) {
		t.Fatal("not the same came back:", err)
	}
	<-reached

	if err := reach(ctx, door.Addr().String(), noiseLock(key)); err != nil {
		t.Error("the right key:", err)
	}
	<-reached
	// the program's own token, another tunnel's key, and no key at all
	c2 := c
	c2.Subnet = "10.77.1.12/30"
	for _, k := range [][]byte{[]byte(c.Token), wrapKey(c2)} {
		if err := reach(ctx, door.Addr().String(), noiseLock(k)); err == nil || !strings.Contains(err.Error(), "not the entry of this tunnel") {
			t.Error("a wrong key:", err)
		}
	}
	raw, err := net.Dial("tcp", door.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	raw.Write(bytes.Repeat([]byte("x"), 100))
	raw.SetDeadline(time.Now().Add(5 * time.Second))
	if b, _ := io.ReadAll(raw); len(b) != 0 {
		t.Errorf("a stranger got %q", b)
	}
	if len(reached) != 0 {
		t.Error("a stranger reached the program")
	}
	if bytes.Equal(key, pipeKey(config.Carrier{Token: c.Token, Subnet: c.Subnet, Sealed: true})) {
		t.Error("the same key twice")
	}
	if _, err := secure.NewStream(raw, nil, true); err == nil {
		t.Error("a session without a key")
	}
}

// Keys and holds of carriers in both directions.
func TestMakeReversed(t *testing.T) {
	for _, tp := range config.Catalog {
		s := Spec{Template: tp.Name, SNI: "www.example.com", Direction: config.Reverse, SpoofEntry: "8.8.8.8", SpoofExit: "8.8.4.4", ExitV6: "2a00::1"}
		if err := CheckSpec(s); (err == nil) != config.CanReverse(tp.Proto) {
			t.Errorf("%s: %v", tp.Name, err)
		}
		if !config.CanReverse(tp.Proto) {
			continue
		}
		for _, dir := range []string{"", config.Reverse} {
			s.Direction = dir
			c := config.ServerCarrier{Carrier: config.Carrier{Name: tp.Name, Short: tp.Short, Proto: tp.Proto, Port: 7000, Subnet: "10.77.1.0/30"}}
			if err := Make(&c, s, "198.51.100.7", 1); err != nil {
				t.Fatal(err)
			}
			if err := c.Check(); err != nil {
				t.Errorf("%s %q: %v", tp.Name, dir, err)
			}
			inInvite := c.Xray != nil && c.Xray.PrivateKey != ""
			if rev := dir != ""; c.Reversed() != rev || tp.Proto == "xray" && (inInvite != rev || (c.XrayPriv == "") != rev) {
				t.Errorf("%s %q: %+v", tp.Name, dir, c)
			}
			if c.Risk() != "" {
				t.Errorf("%s %q: risky", tp.Name, dir)
			}
			h := strings.Join(Holds(c.Carrier), ",")
			if dir == "" && (h != "tcp 7000" || len(Ports(c.Carrier)) != 1) || dir != "" && (h != "entry tcp 7000" || len(Ports(c.Carrier)) != 0) {
				t.Errorf("%s %q holds %s", tp.Name, dir, h)
			}
		}
	}
}
