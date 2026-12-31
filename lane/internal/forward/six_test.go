package forward

import (
	"errors"
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"testing"

	"lane/internal/config"
	"lane/internal/ct"
)

const p6 = "fd66:6c61:7374::a4d:101"

func nftCheck(t *testing.T, s string) {
	if _, err := exec.LookPath("nft"); err != nil || os.Geteuid() != 0 {
		return
	}
	c := exec.Command("nft", "-c", "-f", "-")
	c.Stdin = strings.NewReader(s)
	if out, err := c.CombinedOutput(); err != nil {
		t.Errorf("%s\n%s", out, s)
	}
}

func TestDualStack(t *testing.T) {
	fs := []config.Forward{
		{ID: 1, Exit: "de", Ports: "443", Proto: "tcp"},
		{ID: 2, Exit: "de", Ports: "8443", Proto: "both", Listen: "dual", To: 443, ClientIP: "preserve", AllowFrom: []string{"2001:db8::/32"},
			Plan: &config.Plan{MaxIPs: 2, MaxConns: 9, RateMbit: 5}},
		{ID: 3, Exit: "de", Ports: "9443", Proto: "tcp", Listen: "ipv6"},
		{ID: 4, Ports: "80", Proto: "tcp", Listen: "dual", Mode: "sticky", Members: []config.Member{{Exit: "de"}, {Exit: "nl"}}},
	}
	rt := map[int]Route{
		1: {Peer: "10.77.1.1"},
		2: {Peer: "10.77.1.1", Peer6: p6, Real: []string{"10.77.1.1"}, Real6: []string{p6}},
		3: {Peer: "10.77.1.1"}, // the link for IPv6 is not ready
		4: {Peer: "10.77.1.1", Sticky: true, Targets: []Target{{Peer: "10.77.1.1", Peer6: p6}, {Peer: "10.77.2.1"}}},
	}
	s := Render(fs, rt, nil)
	nftCheck(t, s)
	for _, w := range []string{
		"table inet fastlane_fwd",
		"meta nfproto ipv4 fib daddr type local meta l4proto tcp th dport 443 jump r_1",
		"\n  fib daddr type local meta l4proto { tcp, udp } th dport 8443 jump r_2",
		"meta nfproto ipv6 fib daddr type local meta l4proto tcp th dport 9443 jump r_3",
		"meta nfproto ipv4 drop\n  ip6 saddr != { 2001:db8::/32 } drop\n  ct count over 9 drop",
		"update @ips6_2 { ip6 saddr and ffff:ffff:ffff:ffff:: } ct mark set 0x47000002 dnat ip6 to [" + p6 + "]:443",
		"ip6 daddr { " + p6 + " } ip6 saddr != {",
		"chain r_3 {\n  drop\n",
		"dnat ip to jhash ip saddr mod 2 seed 0x464c map { 0 : 10.77.1.1 . 80, 1 : 10.77.2.1 . 80 }",
		"meta nfproto ipv6 meta l4proto tcp ct mark set 0x46000004 dnat ip6 to " + p6 + "\n", // only one place has IPv6
	} {
		if !strings.Contains(s, w) {
			t.Errorf("missing %q in\n%s", w, s)
		}
	}
	if n := strings.Count(s, "limit rate over"); n != 2 {
		t.Errorf("%d speed limits: both families must share one per direction", n)
	}
	if s = Render(fs[:1], rt, nil); !strings.HasPrefix(s, "table ip ") || strings.Contains(s, "ip6") || strings.Contains(s, "nfproto") {
		t.Errorf("ports without IPv6 changed:\n%s", s)
	}
}

// A kernel that refuses the rules for both families must still get those for IPv4.
func TestV6Fallback(t *testing.T) {
	e := New(t.TempDir() + "/u")
	var last string
	e.Load = func(s string) error {
		if last = s; strings.Contains(s, "nfproto") {
			return errors.New("no inet nat")
		}
		return nil
	}
	fs := []config.Forward{{ID: 1, Exit: "de", Ports: "443", Proto: "tcp", Listen: "dual", AllowFrom: []string{"2001:db8::/32", "203.0.113.0/24"}},
		{ID: 2, Exit: "de", Ports: "444", Proto: "tcp", Listen: "ipv6"}}
	rt := map[int]Route{1: {Peer: "10.77.1.1", Peer6: p6}, 2: {Peer: "10.77.1.1", Peer6: p6}}
	if err := e.Apply(fs, rt, nil); err != nil || e.V6Error() == nil || !strings.Contains(last, "dport 443") || strings.Contains(last, "dport 444") {
		t.Fatalf("%v %v\n%s", err, e.V6Error(), last)
	}
	fs[0].Listen, fs[0].AllowFrom = "", nil
	if err := e.Apply(fs[:1], rt, nil); err != nil || e.V6Error() != nil {
		t.Error(err, e.V6Error())
	}
}

func TestGroup(t *testing.T) {
	a := netip.MustParseAddr
	got := group([]ct.Flow{{Src: a("203.0.113.7"), Mark: 0x46000001, Up: 1, Down: 2}, {Src: a("203.0.113.7"), Mark: 0x47000001, Up: 3, Down: 4}, {Src: a("2001:db8::7"), Mark: 0x46000001}})
	if c := got[1]["203.0.113.7"]; len(got[1]) != 2 || c.Conns != 2 || c.Tx != 4 || c.Rx != 6 {
		t.Errorf("%+v", got)
	}
}
