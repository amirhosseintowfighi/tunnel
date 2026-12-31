package forward

import (
	"strings"
	"testing"

	"lane/internal/config"
)

func TestClientIP(t *testing.T) {
	ok := config.Forward{Exit: "de", Ports: "443", Proto: "tcp"}
	for _, c := range []struct {
		edit func(*config.Forward)
		bad  string
	}{
		{func(f *config.Forward) { f.ClientIP = "preserve"; f.Proto = "both" }, ""},
		{func(f *config.Forward) { f.ClientIP = "proxy_v2" }, ""},
		{func(f *config.Forward) { f.ClientIP = "proxy_v2"; f.Proto = "udp" }, "TCP only"},
		{func(f *config.Forward) { f.ClientIP = "x" }, "client address"},
		{func(f *config.Forward) { f.AllowFrom = []string{"203.0.113.0/24", "198.51.100.7/32"} }, ""},
		{func(f *config.Forward) { f.AllowFrom = []string{"203.0.113.5/24"} }, "bad allowed"},
		{func(f *config.Forward) { f.AllowFrom = []string{"0.0.0.0/0 } accept"} }, "bad allowed"},
		{func(f *config.Forward) { f.AllowFrom = []string{"203.0.113.0/24", "203.0.113.7/32"} }, "overlap"},
		{func(f *config.Forward) { f.AllowFrom = []string{"2001:db8::/32"} }, "does not listen"},
		{func(f *config.Forward) { f.Listen = "ipv6"; f.AllowFrom = []string{"203.0.113.0/24"} }, "does not listen"},
		{func(f *config.Forward) { f.Listen = "dual"; f.AllowFrom = []string{"203.0.113.0/24", "2001:db8::/32"} }, ""},
		{func(f *config.Forward) { f.Listen = "dual"; f.AllowFrom = []string{"::ffff:203.0.113.0/120"} }, "bad allowed"},
		{func(f *config.Forward) { f.Listen = "dual"; f.AllowFrom = []string{"fe80::1%eth0/128"} }, "bad allowed"},
		{func(f *config.Forward) { f.Listen = "[::]" }, "listen must"},
	} {
		f := ok
		c.edit(&f)
		if err := Validate(f, nil); (err == nil) != (c.bad == "") || (err != nil && !strings.Contains(err.Error(), c.bad)) {
			t.Errorf("%+v: %v, want %q", f, err, c.bad)
		}
	}
	rt := map[int]Route{1: {Exit: "de", Peer: "10.77.1.1"}, 2: {Exit: "de", Peer: "10.77.1.1", Real: []string{"10.77.1.1"}}}
	fs := []config.Forward{{ID: 1, Exit: "de", Ports: "80", Proto: "tcp"}, {ID: 2, Exit: "de", Ports: "443", Proto: "tcp", ClientIP: "preserve", AllowFrom: []string{"203.0.113.0/24"}}}
	s := Render(fs, rt, nil)
	for _, w := range []string{"ct mark set 0x46000001 dnat", "ct mark set 0x47000002 dnat", "ip saddr != { 203.0.113.0/24 } drop",
		"ct mark 0x47000002 ip daddr { 10.77.1.1 } ip saddr != { 0.0.0.0/8", "ct mark & 0xff000000 == { 0x46000000, 0x47000000 } masquerade"} {
		if !strings.Contains(s, w) {
			t.Errorf("missing %q in\n%s", w, s)
		}
	}
	// the exit does not take the address (any more): hidden again
	rt[2] = rt[1]
	if s = Render(fs, rt, nil); strings.Contains(s, "accept\n  ct mark &") {
		t.Errorf("not hidden:\n%s", s)
	}
}
