package main

import (
	"net"
	"strings"
	"testing"

	"lane/internal/carrier"
	"lane/internal/config"
)

// What a revoked entry knows of the exit's reversed carriers is worthless after.
func TestRevokeReversed(t *testing.T) {
	s := &config.Server{Index: 1, Host: "198.51.100.7", Clients: []config.Identity{{Name: "a"}, {Name: "b"}}}
	for i, n := range []string{"xray", "frp", "backhaul"} {
		tp, _ := carrier.Template(n)
		c := config.ServerCarrier{Carrier: config.Carrier{Name: n, Short: tp.Short, Proto: tp.Proto, Port: 7000 + i, Subnet: carrier.SubnetFor(1, i)}}
		if err := carrier.Make(&c, carrier.Spec{Template: n, SNI: "www.example.com", Direction: config.Reverse}, s.Host, 1); err != nil {
			t.Fatal(err)
		}
		s.Carriers = append(s.Carriers, c)
	}
	old := make([]config.ServerCarrier, 3)
	for i, c := range s.Carriers {
		old[i] = c
		if c.Xray != nil {
			x := *c.Xray
			old[i].Xray = &x
		}
	}
	if _, _, err := revoke(s, 0); err != nil {
		t.Fatal(err)
	}
	for i, c := range s.Carriers {
		if err := c.Check(); err != nil {
			t.Error(err)
		}
		if c.Token == old[i].Token || !c.Reversed() || c.Port != old[i].Port {
			t.Errorf("%s: %+v", c.Name, c)
		}
		if c.Xray != nil && (c.Xray.PrivateKey == old[i].Xray.PrivateKey || c.Xray.UUID == old[i].Xray.UUID || c.Xray.PublicKey == old[i].Xray.PublicKey || c.XrayPriv != "") {
			t.Errorf("%+v", c.Xray)
		}
	}
}

func TestEntryPortsFree(t *testing.T) {
	c := &config.Client{Panel: &config.Panel{Listen: "0.0.0.0:2244"}, Forwards: []config.Forward{{Ports: "8000-8010", Proto: "tcp", Exit: "de"}},
		Exits: []config.Exit{{Name: "de", Carriers: []config.Carrier{{Name: "frp", Port: 7000, Direction: config.Reverse}}}}}
	l, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	used := l.Addr().(*net.TCPAddr).Port
	for port, want := range map[int]string{2244: "panel", 8005: "forwarded port", 7000: "exit de", used: "has that port"} {
		e := config.Exit{Name: "nl", Carriers: []config.Carrier{{Name: "xray", Port: port, Direction: config.Reverse}}}
		if err := entryPortsFree(c, e); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%d: %v", port, err)
		}
		e.Carriers[0].Direction = ""
		if err := entryPortsFree(c, e); err != nil {
			t.Error(err)
		}
	}
	l.Close()
	if err := entryPortsFree(c, config.Exit{Name: "nl", Carriers: []config.Carrier{{Name: "xray", Port: used, Direction: config.Reverse}}}); err != nil {
		t.Error(err)
	}
}
