package config

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWays(t *testing.T) {
	frp := Carrier{Name: "frp", Proto: "frp", Port: 7000, Sealed: true, Token: strings.Repeat("t", 36)}
	link := Carrier{Name: "link-gre", Proto: LinkProto, Wire: "gre"}
	with := func(f func(*Carrier)) Carrier { c := frp; f(&c); return c }
	for name, c := range map[string]Carrier{
		"not encrypted": with(func(c *Carrier) { c.Sealed = false }),
		"UDP":           with(func(c *Carrier) { c.Transport = "kcp" }),
		"exit opens":    with(func(c *Carrier) { c.Direction = Reverse }),
		"CDN":           {Name: "xray", Proto: "xray", Transport: "ws", CDN: "cdn.example.com", Sealed: true, Token: frp.Token},
		"not one of":    {Name: "web-tls", Proto: "web"},
	} {
		if err := c.CanRide(); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, c := range []Carrier{frp, {Name: "xray", Proto: "xray"}, with(func(c *Carrier) { c.Proto, c.Wrapped = "backhaul", true })} {
		if err := c.CanRide(); err != nil {
			t.Error(err)
		}
	}
	l := []Carrier{frp, link}
	for _, x := range []struct {
		ways map[string]Way
		bad  string
	}{
		{map[string]Way{"frp": {Over: "link-gre"}}, ""},
		{map[string]Way{"frp": {Over: "link-gre", Path: "public"}}, ""},
		{map[string]Way{"frp": {Over: "link-wss"}, "gone": {Over: "x"}}, ""}, // not there now
		{map[string]Way{"frp": {Over: "link-gre", Path: "fast"}}, "unknown path"},
		{map[string]Way{"frp": {Over: "a b"}}, "bad link name"},
		{map[string]Way{"frp": {}}, "bad link name"},
		{map[string]Way{"../x": {Over: "link-gre"}}, "bad carrier name"},
		{map[string]Way{"link-gre": {Over: "frp"}}, "not"},
		{map[string]Way{"x": {Over: "frp"}}, "frp is not a link"},
	} {
		err := CheckWays(x.ways, l)
		if (err == nil) != (x.bad == "") || err != nil && !strings.Contains(err.Error(), x.bad) {
			t.Errorf("%v: %v", x.ways, err)
		}
	}
	all := map[string]Way{"frp": {Over: "link-gre"}, "gone": {Over: "link-gre"}, "link-gre": {Over: "x"}}
	if w := WaysOf(all, l); len(w) != 1 || w["frp"].Over != "link-gre" {
		t.Error(w)
	}
	if link.Risk() != "" || LinkText("fa") == "" || LinkText("en") == "" {
		t.Error("a link needs a text, not an approval")
	}
}

// Configs and invites without links are as before.
func TestNoWaysNoChange(t *testing.T) {
	for _, v := range []any{Exit{}, Server{}} {
		if b, _ := json.Marshal(v); strings.Contains(string(b), "ways") {
			t.Errorf("%s", b)
		}
	}
}

func TestInviteBringsWays(t *testing.T) {
	e := Exit{Name: "de", Host: "198.51.100.7", Index: 1, ID: Identity{Name: "a"}, Ways: map[string]Way{"frp": {Over: "link-gre", Path: WayPublic}}, Carriers: []Carrier{
		{Name: "frp", Short: "frp", Proto: "frp", Port: 7000, Subnet: "10.77.1.4/30", Sealed: true, Token: strings.Repeat("t", 36)},
		{Name: "link-gre", Short: "lkg", Proto: LinkProto, Wire: "gre", GREKey: 4301, Subnet: "10.77.1.8/30"},
	}}
	got, err := DecodeInvite(EncodeInvite(e))
	if err != nil || got.Ways["frp"] != e.Ways["frp"] {
		t.Fatal(got.Ways, err)
	}
	e.Ways = map[string]Way{"link-gre": {Over: "frp"}}
	if _, err := DecodeInvite(EncodeInvite(e)); err == nil {
		t.Error("a wrong way is taken from an invite")
	}
}
