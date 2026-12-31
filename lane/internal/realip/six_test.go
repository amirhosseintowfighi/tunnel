package realip

import (
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestSix(t *testing.T) {
	x, f := newTest(t, true)
	var log []string
	var refuse error
	x.six.up = func(dev, a, b string) error { log = append(log, "up "+dev); return refuse }
	x.six.down = func(dev string) { log = append(log, "down "+dev) }
	x.six.deaf = func(p []string, a string) []string {
		for i := range p {
			p[i] += "@" + a
		}
		return p
	}
	at := ""
	up := x.six.up
	x.six.up = func(dev, a, b string) error { at = b; return up(dev, a, b) }
	d := dev(t, "fssy", "127.0.0.1", "10.77.1.14")
	ask6 := func(q SixRequest, pin string, nat bool) SixAnswer {
		t.Helper()
		b, _ := json.Marshal(q)
		a, err := x.Handle6(d, pin, b, nat)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	// what checks the sources must be there before the way in is
	f.fail = "table ip6"
	if a := ask6(SixRequest{Want: true}, "a", true); a.Ready || a.Why == "" || len(log) > 0 {
		t.Fatalf("%+v %v", a, log)
	}
	f.fail, refuse = "", errors.New("no sit")
	if a := ask6(SixRequest{Want: true}, "a", true); a.Ready || a.Why != "no sit" || !f.has("delete table ip6") {
		t.Fatalf("%+v", a)
	}
	refuse = nil
	a := ask6(SixRequest{Want: true, Ports: []string{"tcp 443"}}, "a", true)
	if !a.Ready || a.Out || a.Deaf[0] != "tcp 443@fd66:6c61:7374::7f00:1" || !strings.Contains(f.nft, "ip6 saddr fd66:6c61:7374::a4d:100/120 return\n  drop") {
		t.Fatalf("%+v\n%s", a, f.nft)
	}
	// a carrier that changes the entry's address: the answers go where it asks
	// from, also after a question over the link itself, which does not tell
	peer := d.Peer
	for _, p := range [][2]string{{"10.178.1.9", "10.178.1.9"}, {"", "10.178.1.9"}, {"10.178.1.12", "10.178.1.12"}, {peer, peer}} {
		if d.Peer = p[0]; !ask6(SixRequest{Want: true}, "a", true).Ready || at != p[1] {
			t.Errorf("asked from %q: the link leads to %q", p[0], at)
		}
	}
	if a = ask6(SixRequest{Want: true, Route: true}, "b", false); a.Out { // the exit lets nobody out
		t.Error("out without NAT")
	}
	if a = ask6(SixRequest{Want: true, Route: true}, "b", true); !a.Out || !strings.Contains(f.nft, `oifname != "fs*" masquerade`) {
		t.Errorf("%+v %s", a, f.nft)
	}
	// clients' own addresses for both families, only where the link is
	if r, err := ask(t, x, d, "a", Request{Want: true, Six: true}); err != nil || !r.Ready || !r.Six {
		t.Fatalf("%+v %v", r, err)
	}
	if !strings.Contains(f.nft, `iifname "fs6-sy" ip6 daddr fd66:6c61:7374::7f00:1 ip6 saddr != {`) || !f.has("ip -6 rule add pref 9000 fwmark 0x47000001 lookup 7700") {
		t.Error(f.nft, f.log)
	}
	ask6(SixRequest{}, "a", true)
	if log[len(log)-1] == "down fssy" {
		t.Error("closed although another entry uses it")
	}
	ask6(SixRequest{}, "b", true)
	if log[len(log)-1] != "down fssy" || !f.has("ip -6 rule del pref 9000") || len(x.devs) != 1 {
		t.Error("not taken back", log, x.devs)
	}
	if r, _ := ask(t, x, d, "a", Request{Want: true, Six: true}); r.Six || !r.Ready {
		t.Errorf("without a link: %+v", r)
	}
}

func TestRender6Nft(t *testing.T) {
	d := dev(t, "fssy", "10.77.1.13", "10.77.1.14").six()
	s := render(true, 1, []*devState{{Dev: d, port: 4000}}, map[string][]string{d.Name: {"443"}}, "2001:db8::1")
	c := exec.Command("nft", "-c", "-f", "-")
	c.Stdin = strings.NewReader(s)
	if out, err := c.CombinedOutput(); err != nil {
		if strings.Contains(string(out), "syntax") || strings.Contains(string(out), "rror: conflict") {
			t.Fatalf("%s\n%s", out, s)
		}
		t.Skip("needs root, nft and IPv6: ", string(out))
	}
}
