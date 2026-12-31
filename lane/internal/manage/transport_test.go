package manage

import (
	"slices"
	"strings"
	"testing"

	"lane/internal/config"
)

func TestTransports(t *testing.T) {
	r := newRig(t, "fastlane")
	for _, o := range r.list().Offers {
		tp := o.Name
		if (len(o.Transports) > 0) != (tp == "frp" || tp == "xray" || tp == "backhaul") || slices.Contains(o.Transports, "") {
			t.Errorf("%s: %q", tp, o.Transports)
		}
	}
	via := func(tp, tr, sni string) Change {
		c := add(tp, 0)
		c.New.Transport, c.New.SNI = tr, sni
		return c
	}
	if _, err := r.prepare(via("frp", "wss", "")); err == nil || !strings.Contains(err.Error(), "name of a site") {
		t.Error(err)
	}
	for _, x := range []struct {
		c    Change
		port int
	}{{via("frp", "wss", "www.example.com"), 443}, {via("backhaul", "wss", "www.example.com"), 8443}, {via("xray", "kcp", ""), 443}} {
		p, err := r.prepare(x.c)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.ask("confirm", id{p.ID}, nil); err != nil {
			t.Fatal(err)
		}
		f, err := config.Load(r.path)
		if err != nil {
			t.Fatal(err)
		}
		c := f.Server.Carriers[len(f.Server.Carriers)-1]
		if c.Transport != x.c.New.Transport || c.Port != x.port { // UDP 443 is free next to TCP 443
			t.Errorf("%s %s has port %d, not %d", c.Name, c.Transport, c.Port, x.port)
		}
		if b := p.Start[0]; b.TLSKey != "" || b.Transport != x.c.New.Transport {
			t.Errorf("the entry gets %+v", b)
		}
	}
}
