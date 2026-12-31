package config

import (
	"strings"
	"testing"
)

func TestDirection(t *testing.T) {
	tok := strings.Repeat("a", 36)
	keys := &XrayParams{UUID: "b", PublicKey: "c", PrivateKey: "-d", ShortID: "ab", SNI: "www.example.com"}
	for _, x := range []struct {
		what string
		c    Carrier
		ok   bool
	}{
		{"frp", Carrier{Proto: "frp", Port: 7000, Sealed: true, Token: tok, Direction: Reverse}, true},
		{"backhaul", Carrier{Proto: "backhaul", Port: 7000, Sealed: true, Wrapped: true, Token: tok, Direction: Reverse}, true},
		{"xray", Carrier{Proto: "xray", Port: 443, Sealed: true, Token: tok, Xray: keys, Direction: Reverse}, true},
		{"old frp", Carrier{Proto: "frp", Port: 7000, Token: tok}, true},
		{"unknown direction", Carrier{Proto: "frp", Port: 7000, Sealed: true, Token: tok, Direction: "both"}, false},
		{"no port", Carrier{Proto: "frp", Sealed: true, Token: tok, Direction: Reverse}, false},
		{"not sealed", Carrier{Proto: "frp", Port: 7000, Token: tok, Direction: Reverse}, false},
		{"short secret", Carrier{Proto: "frp", Port: 7000, Sealed: true, Token: "abc", Direction: Reverse}, false},
		{"not wrapped", Carrier{Proto: "backhaul", Port: 7000, Sealed: true, Token: tok, Direction: Reverse}, false},
		{"no keys", Carrier{Proto: "xray", Port: 443, Sealed: true, Token: tok, Direction: Reverse}, false},
		{"ssh", Carrier{Proto: "ssh", Port: 22, Sealed: true, Token: tok, Direction: Reverse}, false},
		{"the exit's private key in an ordinary one", Carrier{Proto: "xray", Port: 443, Xray: keys}, false},
	} {
		x.c.Name, x.c.Subnet = "a", "10.77.1.0/30"
		e := Exit{Host: "198.51.100.7", Index: 1, Carriers: []Carrier{x.c}}
		got, err := DecodeInvite(EncodeInvite(e))
		if (err == nil) != x.ok {
			t.Errorf("%s: %v", x.what, err)
		}
		if err == nil && got.Carriers[0].Reversed() != (x.c.Direction == Reverse) {
			t.Errorf("%s: the direction got lost", x.what)
		}
	}
	c := &Client{Exits: []Exit{{Name: "de", Carriers: []Carrier{{Port: 1, Direction: Reverse}, {Port: 2}, {Port: 3, Direction: Reverse, Off: true}}}, {Name: "nl", Carriers: []Carrier{{Port: 4, Direction: Reverse}}}}}
	if m := c.ReversePorts("nl"); len(m) != 1 || m[1] != "de" {
		t.Error(m)
	}
}
