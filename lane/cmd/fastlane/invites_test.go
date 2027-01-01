package main

import (
	"testing"

	"lane/internal/config"
)

// Revoking a client must leave it without any secret that still opens a
// carrier: this fails when a carrier with a secret for all clients is added and
// revoke does not know it.
func TestRevoke(t *testing.T) {
	x := &config.XrayParams{UUID: "old", PublicKey: "pk", ShortID: "s", SNI: "www.example.com"}
	s := &config.Server{Host: "192.0.2.1", Index: 1, Clients: []config.Identity{{Name: "a", NoisePub: "1"}, {Name: "b", NoisePub: "2"}, {Name: "b", NoisePub: "3"}}}
	for _, p := range config.Catalog {
		c := config.ServerCarrier{Carrier: config.Carrier{Name: p.Name, Proto: p.Proto, Wire: p.Wire, Secret: "old", LWPass: "old", Token: "old"}}
		if p.Proto == "xray" {
			c.Xray = x
		}
		s.Carriers = append(s.Carriers, c)
	}
	if _, err := findClient(s, "b"); err == nil {
		t.Fatal("two clients of the same name, one was picked")
	}
	if i, err := findClient(s, "#3"); err != nil || i != 2 {
		t.Fatal(i, err)
	}
	for _, w := range []string{"#0", "#4", "#x", "nobody"} {
		if _, err := findClient(s, w); err == nil {
			t.Fatalf("%s found", w)
		}
	}
	s.History = []config.CarrierSet{{ID: "x", Carriers: s.Carriers}}
	renewed, open, err := revoke(s, 0)
	if s.History != nil {
		t.Error("the old secrets are still in the history")
	}
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Clients) != 2 || s.Clients[0].Name != "b" {
		t.Fatalf("clients: %v", s.Clients)
	}
	t.Log("renewed:", renewed, "open:", open)
	if x.UUID != "old" {
		t.Fatal("the shared parameters were changed in place")
	}
	for _, c := range s.Carriers {
		var secret string
		switch c.Proto {
		case "fastlane", "noise", "sayeh", "khaymali", "ssh": // a key for every client
			continue
		case "vxlan", "gre", "6to4", "4in6": // no secret
			continue
		case config.LinkProto:
			if !c.IsWSS() { // the engines prove who they are
				continue
			}
			secret = c.Secret
		case "web", "wss", "golden-gre", "ipsec":
			secret = c.Secret
		case "lightway":
			secret = c.LWPass
		case "frp", "backhaul":
			secret = c.Token
		case "xray":
			secret = c.Xray.UUID
		default:
			t.Fatalf("%s: does revoke know how its clients are told apart?", c.Name)
		}
		if secret == "old" || secret == "" {
			t.Errorf("%s keeps its secret", c.Name)
		}
	}
}
