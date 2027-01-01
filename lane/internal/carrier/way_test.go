package carrier

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"lane/internal/config"
)

// run feeds checks to a judge, one every three seconds, and returns the seconds
// at which the path changed.
func run(j *judge, t0 time.Time, secs int, link, public func(s int) bool) (moves []int) {
	for s := 0; s < secs; s += 3 {
		if j.step(t0.Add(time.Duration(s)*time.Second), link(s), func() bool { return public(s) }) {
			moves = append(moves, s)
		}
	}
	return moves
}

func TestJudge(t *testing.T) {
	yes, no := func(int) bool { return true }, func(int) bool { return false }
	t0 := time.Now()
	start := func(ok bool) *judge { j := &judge{}; j.first(t0, ok); return j }

	if m := run(start(true), t0, 3600, func(s int) bool { return s%9 != 0 && s%9 != 3 }, yes); len(m) != 0 {
		t.Errorf("single failures moved it at %v", m)
	}
	// broken from 600 to 1200: leaves after three failures, returns after five
	// good checks
	j := start(true)
	if m := run(j, t0, 3600, func(s int) bool { return s < 600 || s >= 1200 }, yes); fmt.Sprint(m) != "[606 1212]" || !j.onLink {
		t.Errorf("moves at %v, on the link: %v", m, j.onLink)
	}
	if m := run(start(true), t0, 3600, no, no); len(m) != 0 {
		t.Errorf("it left for an address that does not answer: %v", m)
	}
	// the link works again and the public address breaks: no reason to wait
	if m := run(start(false), t0, 60, yes, no); fmt.Sprint(m) != "[3]" {
		t.Errorf("moves at %v", m)
	}
	if m := run(start(false), t0, 60, yes, yes); fmt.Sprint(m) != "[30]" {
		t.Errorf("it came back at %v, not after the rest", m)
	}
	// a link that works for 40 seconds and fails for 20, for three hours
	m := run(start(true), t0, 3*3600, func(s int) bool { return s%60 < 40 }, yes)
	if len(m) > 2*(6+3*6) {
		t.Errorf("%d moves in three hours", len(m))
	}
	late := 0
	for _, s := range m {
		if s > 2*3600 {
			late++
		}
	}
	if late > 12 {
		t.Errorf("still %d moves in the third hour", late)
	}
}

// net of a test: servers that say who they are.
type side struct {
	l    net.Listener
	open atomic.Int32
}

func newSide(t *testing.T, name string) *side {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	s := &side{l: l}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			s.open.Add(1)
			go func() {
				defer s.open.Add(-1)
				defer c.Close()
				io.WriteString(c, name+"\n")
				io.Copy(c, c)
			}()
		}
	}()
	return s
}

type fakePath struct {
	*relay
	linkOK, publicOK atomic.Bool
	addr             string
	mu               sync.Mutex
	log              []string
	link, public     *side
}

func newFakePath(t *testing.T) *fakePath {
	f := &fakePath{link: newSide(t, "link"), public: newSide(t, "public")}
	f.relay = newRelay("198.51.100.7", 7000, func(s string, a ...any) { f.mu.Lock(); f.log = append(f.log, fmt.Sprintf(s, a...)); f.mu.Unlock() })
	f.every = 3 * time.Millisecond
	f.check = func(ctx context.Context, local, peer string, port int, full bool) error {
		if local != "10.77.1.14" || peer != "10.77.1.13" || port != 7000 {
			t.Errorf("checks %s -> %s:%d", local, peer, port)
		}
		if !f.linkOK.Load() {
			return errors.New("dead link")
		}
		return nil
	}
	f.dial = func(ctx context.Context, local, to string) (net.Conn, error) {
		switch {
		case local == "10.77.1.14" && to == "10.77.1.13:7000" && f.linkOK.Load():
			return net.Dial("tcp", f.link.l.Addr().String())
		case local == "" && to == "198.51.100.7:7000" && f.publicOK.Load():
			return net.Dial("tcp", f.public.l.Addr().String())
		}
		return nil, errors.New("unreachable")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f.addr = l.Addr().String()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go f.watch(ctx)
	go f.serve(ctx, l)
	return f
}

// connect opens a connection as the engine does and says where it ended up.
func (f *fakePath) connect(t *testing.T) (net.Conn, *bufio.Reader, string) {
	t.Helper()
	c, err := net.Dial("tcp", f.addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	c.SetDeadline(time.Now().Add(10 * time.Second))
	r := bufio.NewReader(c)
	s, _ := r.ReadString('\n')
	return c, r, strings.TrimSpace(s)
}

func (f *fakePath) wait(t *testing.T, path string) {
	t.Helper()
	for range 2000 {
		if p, _ := f.now(); p == path {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	p, why := f.now()
	t.Fatalf("the path is %q (%s), not %q", p, why, path)
}

var aLink = &config.Carrier{Name: "link-gre", Proto: "link", Wire: "gre", Subnet: "10.77.1.12/30"}

func TestRelayFallsBackAndReturns(t *testing.T) {
	f := newFakePath(t)
	f.linkOK.Store(true)
	f.publicOK.Store(true)
	f.use(config.Way{Over: "link-gre"}, aLink)
	c, r, where := f.connect(t)
	if where != "link" {
		t.Fatalf("went to %q", where)
	}
	io.WriteString(c, "hello\n")
	if s, err := r.ReadString('\n'); s != "hello\n" {
		t.Fatal(s, err)
	}
	f.linkOK.Store(false)
	f.wait(t, config.WayPublic)
	if _, err := r.ReadString('\n'); err == nil {
		t.Fatal("the connection on the dead link stays open")
	}
	if _, why := f.now(); why != "dead link" {
		t.Errorf("why: %q", why)
	}
	c, r, where = f.connect(t)
	if where != "public" {
		t.Fatalf("went to %q", where)
	}
	f.linkOK.Store(true)
	time.Sleep(100 * time.Millisecond) // far more good checks than it takes
	if p, _ := f.now(); p != config.WayPublic {
		t.Error("it came back without a rest")
	}
	f.publicOK.Store(false) // now it has to
	f.wait(t, config.WayLink)
	if _, err := r.ReadString('\n'); err == nil {
		t.Fatal("the old connection stays open")
	}
	if _, _, where = f.connect(t); where != "link" {
		t.Fatalf("went to %q", where)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.log) != 3 {
		t.Errorf("log: %q", f.log)
	}
}

func TestRelayFixedPaths(t *testing.T) {
	f := newFakePath(t)
	f.linkOK.Store(true)
	f.publicOK.Store(true)
	f.use(config.Way{Over: "link-gre", Path: config.WayLink}, aLink)
	f.wait(t, config.WayLink)
	f.linkOK.Store(false)
	time.Sleep(100 * time.Millisecond)
	if p, _ := f.now(); p != config.WayLink {
		t.Fatal("it left the link that was chosen for good")
	}
	if _, _, where := f.connect(t); where != "" {
		t.Errorf("a connection went to %q", where)
	}
	if _, why := f.now(); why != "unreachable" {
		t.Errorf("why: %q", why)
	}
	f.use(config.Way{Over: "link-gre", Path: config.WayPublic}, aLink)
	f.wait(t, config.WayPublic)
	f.linkOK.Store(true)
	time.Sleep(100 * time.Millisecond)
	if _, _, where := f.connect(t); where != "public" {
		t.Errorf("went to %q", where)
	}
	f.use(config.Way{Over: "link-gre"}, aLink)
	f.wait(t, config.WayLink)
	// another link: what runs over the old one moves, too
	_, r, where := f.connect(t)
	other := *aLink
	other.Name, other.Subnet = "link-6to4", "10.77.1.16/30"
	f.use(config.Way{Over: "link-6to4", Path: config.WayLink}, &other)
	if _, err := r.ReadString('\n'); where != "link" || err == nil {
		t.Errorf("a connection (%s) stays on the link that was left", where)
	}
	// the link is removed: an automatic engine goes on, one that needs it waits
	f.use(config.Way{Over: "link-gre"}, nil)
	f.wait(t, config.WayPublic)
	if _, why := f.now(); !strings.Contains(why, "no link link-gre") {
		t.Errorf("why: %q", why)
	}
}

func TestStartWay(t *testing.T) {
	c := made(t, Spec{Template: "frp"}).Carrier
	e := config.Exit{Host: "198.51.100.7", Index: 1, Carriers: []config.Carrier{c, *aLink}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h := &Handle{}
	to, err := startWay(ctx, e, c, h, t.Logf)
	if err != nil || to != (target{"198.51.100.7", 7000}) || h.SetWay(config.Way{}, nil) {
		t.Fatal("an engine without a way is changed:", to, err)
	}
	e.Ways = map[string]config.Way{"frp": {Over: "link-gre", Path: config.WayPublic}}
	to, err = startWay(ctx, e, c, h, t.Logf)
	if err != nil || to != (target{"127.77.1.6", pipeWayPort}) {
		t.Fatal(to, err)
	}
	if !h.SetWay(config.Way{Over: "link-gre", Path: config.WayPublic}, aLink) {
		t.Error("no relay")
	}
	c.Sealed = false
	if _, err = startWay(ctx, e, c, h, t.Logf); err == nil || !strings.Contains(err.Error(), "not encrypted") {
		t.Error("an engine without encryption may use a link:", err)
	}
}

// What the engines get is the same over every link, and it names no address but
// the relay's: that is why a change of the path does not touch them.
func TestEngineConfigsOverLinks(t *testing.T) {
	secrets := strings.NewReplacer()
	show := func(cfg string) string { return secrets.Replace(cfg) }
	to := target{"127.77.1.6", pipeWayPort}
	for _, p := range []string{"", "tcpmux", "ws"} {
		c := made(t, Spec{Template: "frp", Transport: p}).Carrier
		secrets = strings.NewReplacer(c.Token, "TOKEN")
		c.Port = to.port
		check(t, "way/frp"+p+".toml", show(frpClientConfig(c, to.host, "127.77.1.6")))
	}
	for _, p := range []string{"", "tcpmux", "ws", "wsmux", "wss"} {
		exit := at(to.host, to.port)
		if p != "wss" {
			exit = at(to.host, pipeDoorPort) // through the lock, and from there to the relay
		}
		s := Spec{Template: "backhaul", Transport: p}
		if p == "wss" {
			s.SNI = "www.example.com"
		}
		c := made(t, s).Carrier
		if c.Wrapped != (p != "wss") {
			t.Errorf("%q: wrapped %v", p, c.Wrapped)
		}
		secrets = strings.NewReplacer(c.Token, "TOKEN")
		check(t, "way/backhaul"+p+".toml", show(backhaulClientConfig(c, exit)))
	}
}

func TestGuardRules(t *testing.T) {
	for _, w := range []string{"gre", "6to4", "4in6", "wss"} {
		check(t, "way/entry-"+w+".nft", guardRules("fl1lk", w, "10.77.1.13", nil))
		check(t, "way/exit-"+w+".nft", guardRules("fslk", w, "10.77.1.14", []int{7777, 8443, 7000, 7000}))
	}
	frp := made(t, Spec{Template: "frp"}).Carrier
	open := frp
	open.Sealed = false
	rev := made(t, Spec{Template: "backhaul", Direction: config.Reverse}).Carrier
	udp := made(t, Spec{Template: "xray", Transport: "kcp"}).Carrier
	if p := fmt.Sprint(enginePorts([]config.Carrier{frp, rev, udp, *aLink, {Name: "ssh", Proto: "ssh", Port: 2222}})); p != "[7777 7000]" {
		t.Error("a link lets through", p)
	}
	if p := fmt.Sprint(enginePorts([]config.Carrier{open})); p != "[7777]" {
		t.Error("a link lets an engine without encryption through:", p)
	}
}

func TestLinkMTU(t *testing.T) {
	// what the headers of each kind leave of a packet of 1500 bytes
	for w, over := range map[string]int{"gre": 20 + 8, "6to4": 20 + 40 + 4, "4in6": 40 + 4} {
		if room := 1500 - over - linkMTU(w); room < 92 { // PPPoE and one more tunnel
			t.Errorf("%s leaves only %d bytes", w, room)
		}
	}
	for _, w := range []string{"gre", "6to4", "4in6", "wss"} {
		if r := guardRules("x", w, "10.77.1.1", nil); strings.Count(r, fmt.Sprintf("maxseg size set %d\n", linkMTU(w)-40)) != 2 {
			t.Errorf("%s: segments are not held to the MTU:\n%s", w, r)
		}
	}
}

func TestMakeLinks(t *testing.T) {
	gre := made(t, Spec{Template: "gre"}).Carrier
	seen := map[string]bool{}
	for _, n := range []string{"link-gre", "link-6to4", "link-4in6", "link-wss"} {
		s := Spec{Template: n}
		switch n {
		case "link-wss":
			if CheckSpec(s) == nil {
				t.Error("link-wss without a site")
			}
			s.SNI, s.Path = "www.example.com", "/live"
		case "link-4in6":
			if CheckSpec(s) == nil {
				t.Error("link-4in6 without an IPv6 address")
			}
			s.ExitV6 = "2001:db9::7"
		}
		tp, _ := Template(n)
		c := config.ServerCarrier{Carrier: config.Carrier{Name: n, Short: tp.Short, Proto: tp.Proto, Wire: tp.Wire, Port: tp.Port, Subnet: "10.77.1.12/30"}}
		if err := Make(&c, s, "198.51.100.7", 1); err != nil {
			t.Fatal(err)
		}
		if err := c.Check(); err != nil {
			t.Fatal(err)
		}
		if c.Risk() != "" || !c.IsLink() || c.CanRide() == nil {
			t.Errorf("%s: risk %q", n, c.Risk())
		}
		h := fmt.Sprint(Holds(c.Carrier))
		if seen[h] || h == fmt.Sprint(Holds(gre)) {
			t.Errorf("%s holds %s", n, h)
		}
		seen[h] = true
		if n == "link-gre" && c.GREKey == gre.GREKey {
			t.Error("gre and link-gre cannot run together: one key")
		}
	}
}
