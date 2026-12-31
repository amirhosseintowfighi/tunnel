package manage

import (
	"strings"
	"testing"

	"lane/internal/config"
)

func TestReversed(t *testing.T) {
	r := newRig(t, "fastlane")
	for _, o := range r.list().Offers {
		if tp := o.Name; o.Reverse != (tp == "frp" || tp == "xray" || tp == "backhaul") {
			t.Errorf("%s: %v", tp, o.Reverse)
		}
	}
	rev := func(tp string, port int, ip string) Change {
		c := add(tp, port)
		c.New.Direction, c.New.SNI, c.New.EntryIP = config.Reverse, "www.example.com", ip
		return c
	}
	for _, c := range []Change{rev("ssh", 7000, ""), rev("frp", 7000, "nonsense")} {
		if _, err := r.prepare(c); err == nil {
			t.Errorf("%+v was accepted", c.New)
		}
	}
	r.want("fastlane", "fastlane")

	// the address that the entry gives replaces the one that was typed long ago
	p, err := r.prepare(rev("xray", 8443, "203.0.113.77"))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.ask("confirm", id{p.ID}, nil); err != nil {
		t.Fatal(err)
	}
	r.want("fastlane xray", "fastlane xray")
	f, err := config.Load(r.path)
	if err != nil {
		t.Fatal(err)
	}
	if ip := f.Server.Clients[0].PublicIP; ip != "203.0.113.77" {
		t.Error("connects to", ip)
	}
	c := f.Server.Carriers[1]
	if !c.Reversed() || c.Port != 8443 || c.Xray.PrivateKey == "" || c.XrayPriv != "" || !c.Sealed {
		t.Errorf("%+v", c)
	}
	// the exit's own ports are something else than the entry's
	p, err = r.prepare(add("ssh", 8443))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.ask("confirm", id{p.ID}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := r.prepare(rev("frp", 8443, "")); err == nil || !strings.Contains(err.Error(), "same time") {
		t.Error("one port of the entry twice:", err)
	}
}
