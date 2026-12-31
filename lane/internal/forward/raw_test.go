package forward

import (
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lane/internal/config"
	"lane/internal/ct"
	"lane/internal/realip"
)

func rawForward(protos ...string) config.Forward {
	return config.Forward{ID: 1, Exit: "de", Proto: "ip", IPProtos: protos, AllowFrom: []string{"203.0.113.0/24"}}
}

func TestRawValidate(t *testing.T) {
	edit := func(f func(*config.Forward)) config.Forward { x := rawForward("gre", "esp"); f(&x); return x }
	for name, f := range map[string]config.Forward{
		"gre and esp": rawForward("gre", "esp"),
		"a number":    rawForward("132"),
		"with ports":  edit(func(f *config.Forward) { f.Proto, f.Ports = "udp", "500" }),
		"ping v6": edit(func(f *config.Forward) {
			f.IPProtos, f.Listen, f.AllowFrom = []string{"icmpv6"}, "ipv6", []string{"2001:db8::/32"}
		}),
		"sticky pool": edit(func(f *config.Forward) { f.Mode, f.Members = "sticky", []config.Member{{Exit: "de"}, {Exit: "nl"}} }),
	} {
		if err := Validate(f, []int{22}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, f := range map[string]config.Forward{
		"no protocol":         rawForward(),
		"tcp by number":       rawForward("6"),
		"ospf":                rawForward("89"),
		"injection":           rawForward("47 } accept"),
		"twice":               rawForward("gre", "47"),
		"ports":               edit(func(f *config.Forward) { f.Ports = "80" }),
		"no networks":         edit(func(f *config.Forward) { f.AllowFrom = nil }),
		"everyone":            edit(func(f *config.Forward) { f.AllowFrom = []string{"0.0.0.0/0"} }),
		"everyone in halves":  edit(func(f *config.Forward) { f.AllowFrom = []string{"0.0.0.0/1", "128.0.0.0/1"} }),
		"proxy header":        edit(func(f *config.Forward) { f.ClientIP = "proxy_v2" }),
		"icmpv6 without IPv6": rawForward("icmpv6"),
		"destination port":    edit(func(f *config.Forward) { f.Proto, f.Ports, f.To = "udp", "500", 501 }),
		"balance":             edit(func(f *config.Forward) { f.Mode, f.Members = "balance", []config.Member{{Exit: "de"}} }),
		"tcp without ports":   {ID: 1, Exit: "de", Proto: "tcp"},
	} {
		if Validate(f, nil) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestRawNorm(t *testing.T) {
	f := config.Forward{Exit: "de", Proto: L2TP, AllowFrom: []string{"203.0.113.0/24"}, To: 9}
	Norm(&f)
	if err := Validate(f, []int{22, 7777}); err != nil || Name(f) != "500,1701,4500+esp" || f.Proto != "udp" {
		t.Errorf("%v %+v", err, f)
	}
	f = rawForward("47", " ESP ")
	Norm(&f)
	if Name(f) != "gre+esp" {
		t.Error(Name(f))
	}
}

func TestRawOverlap(t *testing.T) {
	a, b := rawForward("gre"), rawForward("47", "esp")
	if !Overlaps(a, b) {
		t.Error("the same protocol and clients")
	}
	b.AllowFrom = []string{"198.51.100.0/24"}
	if Overlaps(a, b) {
		t.Error("other clients")
	}
	if Overlaps(a, rawForward("esp")) || Overlaps(a, config.Forward{Proto: "both", Ports: "443"}) {
		t.Error("another protocol")
	}
}

// The rules of every kind are compared with testdata/raw. UPDATE=1 writes them.
func TestRawGolden(t *testing.T) {
	v6 := func(f config.Forward) config.Forward {
		f.Listen, f.AllowFrom = "dual", append(f.AllowFrom, "2001:db8::/32")
		return f
	}
	own := func(f config.Forward) config.Forward { f.ClientIP = "preserve"; return f }
	l2tp := config.Forward{ID: 1, Exit: "de", Proto: L2TP, AllowFrom: []string{"203.0.113.0/24"}}
	Norm(&l2tp)
	pool := rawForward("esp")
	pool.Mode, pool.Members = "sticky", []config.Member{{Exit: "de"}, {Exit: "nl"}}
	all := rawForward()
	for _, p := range ipProtos {
		all.IPProtos = append(all.IPProtos, p.name)
	}
	plan := rawForward("gre")
	plan.Plan = &config.Plan{MaxIPs: 2, MaxConns: 3, RateMbit: 8}
	one := Route{Exit: "de", Peer: "10.77.1.1", Peer6: p6, Real: []string{"10.77.1.1"}, Real6: []string{p6},
		Exits: []string{"198.51.100.9", "2001:db8::9", "198.51.100.8"}}
	two := one
	two.Sticky, two.Targets = true, []Target{{Exit: "de", Peer: "10.77.1.1", Weight: 1}, {Exit: "nl", Peer: "10.77.2.1", Weight: 1}}
	for name, x := range map[string]struct {
		f  config.Forward
		rt Route
	}{
		"gre": {rawForward("gre"), one}, "esp": {own(rawForward("esp")), one}, "ah": {rawForward("ah"), one}, "icmp": {rawForward("icmp"), one},
		"icmp-dual": {v6(rawForward("icmp", "icmpv6")), one}, "number": {rawForward("132"), one}, "l2tp-ipsec": {own(l2tp), one},
		"all-dual": {v6(own(all)), one}, "pool": {pool, two}, "plan": {plan, one}, "no-tunnel": {rawForward("gre"), Route{}},
	} {
		if err := Validate(x.f, []int{22}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		s := Render([]config.Forward{x.f}, map[int]Route{1: x.rt}, nil)
		nftCheck(t, s)
		file := filepath.Join("testdata", "raw", name+".nft")
		if os.Getenv("UPDATE") != "" {
			os.MkdirAll(filepath.Dir(file), 0o755)
			os.WriteFile(file, []byte(s), 0o644)
		}
		if want, err := os.ReadFile(file); err != nil || string(want) != s {
			t.Errorf("%s differs (%v):\n%s", name, err, s)
		}
	}
}

// No rule for IP protocols may match without a source and without leaving the
// tunnels alone, and nothing of ICMP but pings.
func TestRawIsNotOpen(t *testing.T) {
	f := rawForward("gre", "icmp", "icmpv6")
	f.Listen = "dual"
	f.AllowFrom = append(f.AllowFrom, "2001:db8::/32")
	n := 0
	for _, l := range strings.Split(Render([]config.Forward{f}, map[int]Route{1: {Peer: "10.77.1.1", Peer6: p6}}, nil), "\n") {
		if !strings.Contains(l, "jump r_1") {
			continue
		}
		n++
		if !strings.Contains(l, " saddr { ") || !strings.Contains(l, `iifname != "fl*"`) || !strings.Contains(l, "fib daddr type local") {
			t.Error("open:", l)
		}
		if strings.Contains(l, "icmp") && !strings.Contains(l, "type echo-request") {
			t.Error("all of ICMP:", l)
		}
	}
	if n != 4 {
		t.Error("rules:", n)
	}
}

func TestStale(t *testing.T) {
	a := netip.MustParseAddr
	fl := func(id int, base uint32, proto uint8, src, peer string) ct.Flow {
		return ct.Flow{Src: a(src), As: a(src), Peer: a(peer), Mark: base | uint32(id), Proto: proto}
	}
	const c1 = "203.0.113.7"
	fs := []config.Forward{{ID: 1, AllowFrom: []string{"203.0.113.0/25"}}, {ID: 2, ClientIP: "preserve"}, {ID: 3}}
	rt := map[int]Route{1: {Peer: "10.77.1.1"}, 2: {Peer: "10.77.1.1", Real: []string{"10.77.1.1"}}}
	up := map[int][]string{1: {"10.77.1.1", "10.77.1.13"}, 2: {"10.77.1.1"}}
	for _, x := range []struct {
		name string
		f    ct.Flow
		gone bool
	}{
		{"works", fl(1, markBase, 50, c1, "10.77.1.1"), false},
		{"another tunnel that works", fl(1, markBase, 50, c1, "10.77.1.13"), false},
		{"ESP to a dead tunnel", fl(1, markBase, 50, c1, "10.77.1.5"), true},
		{"UDP to a dead tunnel", fl(1, markBase, 17, c1, "10.77.1.9"), true},
		{"TCP cannot move", fl(1, markBase, 6, c1, "10.77.1.5"), false},
		{"no longer allowed", fl(1, markBase, 50, "203.0.113.200", "10.77.1.1"), true},
		{"with its own address", fl(2, realip.Mark, 47, c1, "10.77.1.1"), false},
		{"from before that choice", fl(2, markBase, 47, c1, "10.77.1.1"), true},
		{"from before the exit agreed", func() ct.Flow { f := fl(2, realip.Mark, 47, c1, "10.77.1.1"); f.As = a("10.77.1.2"); return f }(), true},
		{"a private client", func() ct.Flow {
			f := fl(2, realip.Mark, 47, "192.168.1.2", "10.77.1.1")
			f.As = a("10.77.1.2")
			return f
		}(), false},
		{"from before the choice against it", fl(1, realip.Mark, 47, c1, "10.77.1.1"), true},
		{"no way now", fl(3, markBase, 50, c1, "10.77.1.5"), false},
		{"removed", fl(9, markBase, 50, c1, "10.77.1.1"), true},
	} {
		if got := len(Stale([]ct.Flow{x.f}, fs, rt, up)) == 1; got != x.gone {
			t.Errorf("%s: %v", x.name, got)
		}
	}
}

func TestMissed(t *testing.T) {
	a := netip.MustParseAddr
	me, c1 := a("127.0.0.1"), a("203.0.113.7")
	f := config.Forward{ID: 1, Exit: "de", Proto: L2TP, AllowFrom: []string{"203.0.113.0/25"}}
	Norm(&f)
	rt := map[int]Route{1: {Peer: "10.77.1.1", Exits: []string{"203.0.113.9"}}}
	up := map[int][]string{1: {"10.77.1.1"}}
	for name, x := range map[string]struct {
		f    ct.Flow
		gone bool
	}{
		"ESP":                {ct.Flow{Src: c1, Dst: me, Peer: me, Proto: 50}, true},
		"IKE":                {ct.Flow{Src: c1, Dst: me, Peer: me, Proto: 17, Port: 500}, true},
		"another port":       {ct.Flow{Src: c1, Dst: me, Peer: me, Proto: 17, Port: 53}, false},
		"another protocol":   {ct.Flow{Src: c1, Dst: me, Peer: me, Proto: 47}, false},
		"TCP":                {ct.Flow{Src: c1, Dst: me, Peer: me, Proto: 6, Port: 500}, false},
		"another client":     {ct.Flow{Src: a("203.0.113.200"), Dst: me, Peer: me, Proto: 50}, false},
		"an exit":            {ct.Flow{Src: a("203.0.113.9"), Dst: me, Peer: me, Proto: 50}, false},
		"through the server": {ct.Flow{Src: c1, Dst: a("198.51.100.1"), Peer: a("198.51.100.1"), Proto: 50}, false},
		"of another rule":    {ct.Flow{Src: c1, Dst: me, Peer: a("172.17.0.2"), Proto: 50}, false},
		"marked":             {ct.Flow{Src: c1, Dst: me, Peer: me, Proto: 50, Mark: 7}, false},
	} {
		if got := len(Missed([]ct.Flow{x.f}, []config.Forward{f}, rt, up)) == 1; got != x.gone {
			t.Errorf("%s: %v", name, got)
		}
		if len(Missed([]ct.Flow{x.f}, []config.Forward{f}, rt, nil)) != 0 {
			t.Errorf("%s: nowhere to go", name)
		}
	}
}
