package steady

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lane/internal/config"
)

func server(pins ...string) config.Server {
	s := config.Server{Index: 3, Carriers: []config.ServerCarrier{{Carrier: config.Carrier{Name: "a", Subnet: "10.77.3.0/30"}}}}
	for _, p := range pins {
		s.Clients = append(s.Clients, config.Identity{CertPin: p})
	}
	return s
}

func TestAddrs(t *testing.T) {
	var pins []string
	for i := range 40 {
		pins = append(pins, fmt.Sprint("pin", i))
	}
	exit, all := Addrs(server(pins...))
	if exit != "10.77.3.254" || len(all) != spare {
		t.Fatal(exit, len(all))
	}
	seen := map[string]bool{exit: true}
	for _, a := range all {
		if seen[a] || !(Answer{a, exit}).Valid(3) {
			t.Fatal("twice or not ours: ", a)
		}
		seen[a] = true
	}
	_, one := Addrs(server("pin7"))
	if _, two := Addrs(server("pin7", "pin8", "")); two["pin7"] != one["pin7"] || len(two) != 2 {
		t.Fatal("the address changed with a new entry", one, two)
	}
	full := server("x")
	full.Carriers[0].Subnet = "10.77.3.224/30"
	if exit, m := Addrs(full); exit != "" || len(m) != 0 {
		t.Fatal("a carrier has that address")
	}
}

func TestValid(t *testing.T) {
	for _, a := range []Answer{{}, {"10.77.3.230", ""}, {"10.77.4.230", "10.77.3.254"}, {"10.77.3.230", "10.77.3.230"}, {"10.77.3.2", "10.77.3.254"},
		{"0.0.0.0", "10.77.3.254"}, {"10.77.3.230 } accept", "10.77.3.254"}} {
		if a.Valid(3) {
			t.Error(a)
		}
	}
}

func TestRender(t *testing.T) {
	got := Render([]Peer{{Index: 3, Answer: Answer{"10.77.3.230", "10.77.3.254"}, Devs: []string{"fl3web", "fl3fl"}}, {Index: 4}})
	want := `table ip fastlane_steady {}
delete table ip fastlane_steady
table ip fastlane_steady {
 chain post { type nat hook postrouting priority 99; policy accept;
  oifname { "fl3fl", "fl3web" } ip saddr != 10.77.3.0/24 ct mark & 0xff000000 != 0x47000000 snat to 10.77.3.230
 }
}
`
	if got != want {
		t.Error(got)
	}
}

func TestExit(t *testing.T) {
	file := filepath.Join(t.TempDir(), "run", "ways.json")
	var log []string
	devs := map[string]int{"fsa": 5, "fsb": 6}
	fail := ""
	open := func() *Exit {
		x := NewExit(file, t.Logf)
		x.index = func(d string) int { return devs[d] }
		x.run = func(_, name string, arg ...string) error {
			l := name + " " + strings.Join(arg, " ")
			if fail != "" && strings.Contains(l, fail) {
				return errors.New("no")
			}
			log = append(log, l)
			return nil
		}
		return x
	}
	saw := func(s string) bool { return strings.Contains(strings.Join(log, "\n"), s) }
	x := open()
	x.Configure(server("p"))
	if !saw("addr replace 10.77.3.254/32 dev lo") {
		t.Fatal(log)
	}
	if a, err := x.Handle("fsa", "10.77.3.2", "stranger"); err != nil || a != (Answer{}) {
		t.Fatal(a, err)
	}
	a, err := x.Handle("fsa", "10.77.3.2", "p")
	if err != nil || !a.Valid(3) || !saw("route replace "+a.Entry+"/32 via 10.77.3.2 dev fsa onlink") || !saw("replace blackhole "+a.Entry) {
		t.Fatal(a, err, log)
	}
	log = nil
	if x.look(); log != nil {
		t.Fatal("nothing changed", log)
	}
	devs["fsa"] = 0
	if x.look(); log != nil {
		t.Fatal(log)
	}
	devs["fsa"] = 9 // made anew
	if x.look(); !saw("dev fsa") {
		t.Fatal(log)
	}
	fail = "dev fsb"
	if _, err := x.Handle("fsb", "10.77.3.6", "p"); err == nil || x.ways[a.Entry].Dev != "fsa" {
		t.Fatal("a failure must not be remembered", err)
	}
	fail = ""
	x.Handle("fsb", "10.77.3.6", "p")
	x.Close()
	if !saw("route flush proto 77") || !saw("addr flush dev lo label lo:fastlane") {
		t.Fatal(log)
	}

	log = nil // after a restart it knows the way
	x = open()
	x.Configure(server("p"))
	if !saw("route replace " + a.Entry + "/32 via 10.77.3.6 dev fsb") {
		t.Fatal(log)
	}
	x.Configure(server("q")) // p was revoked
	var ways map[string]*way
	b, _ := os.ReadFile(file)
	if json.Unmarshal(b, &ways); len(ways) != 0 || !saw("route del "+a.Entry) {
		t.Fatal(string(b), log)
	}
	os.WriteFile(file, []byte(`{"10.77.3.230":null,"9.9.9.9":{"dev":"eth0"}}`), 0o600)
	log = nil
	if x = open(); true {
		x.Configure(server("p"))
	}
	if len(x.ways) != 0 || saw("eth0") {
		t.Fatal("only our own addresses", log)
	}
}
