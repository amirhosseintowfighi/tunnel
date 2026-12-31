package realip

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

type fake struct {
	log  []string
	nft  string // the last script
	fail string // part of a command or script that is refused
}

func (f *fake) run(in, name string, arg ...string) error {
	c := name + " " + strings.Join(arg, " ")
	if f.fail != "" && strings.Contains(c+in, f.fail) {
		return os.ErrInvalid
	}
	f.log = append(f.log, c)
	if in != "" {
		f.nft = in
	}
	return nil
}

func (f *fake) has(s string) bool { return strings.Contains(strings.Join(f.log, "\n"), s) }

func newTest(t *testing.T, on bool) (*Exit, *fake) {
	f := &fake{}
	x := New(t.Logf)
	x.six = sixOps{func(string, string, string) error { return nil }, func(string) {}, func() error { return nil }, func() bool { return true }, func([]string, string) []string { return nil }}
	x.run, x.own = f.run, func(bool) string { return "192.0.2.10" }
	if err := x.Configure(on, 1, 22, 7777); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(x.Close)
	return x, f
}

func dev(t *testing.T, name, addr, peer string) Dev {
	d, err := DevOf(name, addr, peer, "")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func ask(t *testing.T, x *Exit, d Dev, pin string, q Request) (Answer, error) {
	b, _ := json.Marshal(q)
	return x.Handle(d, pin, b)
}

func TestExit(t *testing.T) {
	x, f := newTest(t, false)
	// the address is that of loopback so that the listener can open
	d := dev(t, "fssy", "127.0.0.1", "10.77.1.14")
	if a, err := ask(t, x, d, "a", Request{Want: true}); err != nil || a.On || a.Ready || f.has("ip rule") {
		t.Fatalf("off: %+v %v", a, err)
	}
	if !strings.Contains(f.nft, "10.178.1.0/24 } return\n  ip saddr 198.18.0.0/15 meta l4proto esp return\n  drop") {
		t.Errorf("off: other sources are not dropped:\n%s", f.nft)
	}
	x.Configure(true, 1, 22, 7777)
	a, err := ask(t, x, d, "a", Request{Want: true})
	if err != nil || !a.Ready || strings.Contains(f.nft, "tcp dport") || !strings.Contains(f.nft, "saddr type != local ct mark set 0x47000001 return") {
		t.Fatalf("preserve: %+v %v\n%s", a, err, f.nft)
	}
	if !f.has("rule add pref 9000 fwmark 0x47000001 lookup 7700") || !f.has("default via 10.77.1.14 dev fssy onlink table 7700") {
		t.Errorf("routes: %q", f.log)
	}
	if a, err = ask(t, x, d, "a", Request{Want: true, Proxy: []string{"443", "2053-2056"}}); err != nil || len(a.Proxy) != 2 {
		t.Fatalf("proxy: %+v %v", a, err)
	}
	// two entries: the ports of both, and overlaps are joined for nft
	if a, err = ask(t, x, d, "b", Request{Want: true, Proxy: []string{"2055-2060"}}); err != nil || len(a.Proxy) != 3 || !strings.Contains(f.nft, "tcp dport { 443, 2053-2060 } dnat to") {
		t.Fatalf("two entries: %+v %v\n%s", a, err, f.nft)
	}
	for _, p := range []string{"0", "70000", "5-4", "443 } accept", ""} {
		if a, err := ask(t, x, d, "a", Request{Want: true, Proxy: []string{p}}); err == nil {
			t.Errorf("port %q accepted: %+v", p, a)
		}
	}
	if a, err = ask(t, x, d, "a", Request{Want: true, Proxy: []string{"22", "20-30", "7777", "443"}}); err != nil || strings.Join(a.Proxy, " ") != "2055-2060 443" {
		t.Errorf("reserved ports: %+v %v", a, err)
	}
	// an entry that went away for long is forgotten, the other stays
	x.devs["fssy"].want["b"] = wish{time.Now().Add(-keepFor - time.Second), []string{"2055-2060"}}
	if a, _ = ask(t, x, d, "a", Request{Want: true, Proxy: []string{"443"}}); len(a.Proxy) != 1 {
		t.Errorf("forgotten entry: %+v", a)
	}
	if _, err = ask(t, x, d, "a", Request{}); err != nil || !f.has("rule del pref 9000") || strings.Contains(f.nft, "fssy") {
		t.Errorf("taken back: %v %s", err, f.nft)
	}
	lw := d
	lw.NoSource = "translates"
	if a, _ = ask(t, x, lw, "a", Request{Want: true}); a.Ready || a.Why != "translates" || !a.On {
		t.Errorf("lightway: %+v", a)
	}
	if _, err := x.Handle(d, "a", json.RawMessage(`[]`)); err == nil {
		t.Error("a bad request was accepted")
	}
}

// When a step fails the entry must not be told that it works.
func TestExitErrors(t *testing.T) {
	d := dev(t, "fssy", "127.0.0.1", "10.77.1.14")
	for _, c := range []string{"ip -4 route replace default", "ip -4 rule add", "nft -f -"} {
		x, f := newTest(t, true)
		f.fail = c
		if a, err := ask(t, x, d, "a", Request{Want: true, Proxy: []string{"443"}}); err == nil || a.Ready {
			t.Errorf("%s fails: %+v %v", c, a, err)
		}
		f.fail = ""
		if a, err := ask(t, x, d, "a", Request{Want: true, Proxy: []string{"443"}}); err != nil || !a.Ready || len(a.Proxy) != 1 {
			t.Errorf("%s works again: %+v %v", c, a, err)
		}
	}
	x, f := newTest(t, true)
	f.fail = "socket wildcard" // an old kernel
	if a, err := ask(t, x, d, "a", Request{Want: true}); err != nil || !a.Ready || strings.Contains(f.nft, "socket") {
		t.Errorf("without socket: %+v %v", a, err)
	}
}

// nft itself reads the rules (needs root and nft).
func TestRenderNft(t *testing.T) {
	if _, err := exec.LookPath("nft"); err != nil || os.Geteuid() != 0 {
		t.Skip("needs root and nft")
	}
	ds := []*devState{{Dev: dev(t, "fssy", "10.77.1.13", "10.77.1.14"), port: 4000}, {Dev: dev(t, "fskh", "10.77.1.17", "10.77.1.18")}}
	s := render(false, 1, ds, map[string][]string{"fssy": {"443", "80-90", "85-95", "96"}}, "192.0.2.1")
	c := exec.Command("nft", "-c", "-f", "-")
	c.Stdin = strings.NewReader(s)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%s\n%s", out, s)
	}
}

func TestStaleRules(t *testing.T) {
	got := staleRules("0:\tfrom all lookup local\n9000:\tfrom all fwmark 0x47000001 lookup 7700\n9001:\tfrom all fwmark 0x1 lookup 7701\n" +
		"9010:\tfrom all fwmark 0x4700000b lookup 7710 \n10000:\tfrom 10.8.0.0/24 lookup 101\n32766:\tfrom all lookup main\n")
	if len(got) != 2 || got[0] != 0 || got[1] != 10 {
		t.Error(got)
	}
}

// What the kernel decrypted for a service of the exit may have any address, but
// not what comes out of a tunnel of ours that is made of IPsec.
func TestDecrypted(t *testing.T) {
	d := Dev{Name: "fsfl", Addr: "10.77.1.1", Peer: "10.77.1.2"}
	own := Dev{Name: "fsipu", Addr: "10.77.1.5", Peer: "10.77.1.6", N: 1, IPsec: true}
	s := render(false, 1, []*devState{{Dev: d}, {Dev: own}}, nil, "")
	if !strings.Contains(s, `iifname "fsfl" meta secpath exists return`) || strings.Count(s, "secpath") != 1 {
		t.Error(s)
	}
	if s = render(true, 1, []*devState{{Dev: own.six()}}, nil, ""); strings.Contains(s, "secpath") {
		t.Error(s)
	}
}
