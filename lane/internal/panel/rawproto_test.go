package panel

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"slices"
	"testing"
	"time"

	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/sup"
)

func TestRawNeedsConsent(t *testing.T) {
	ts, c, m := setup(t)
	defer ts.Close()
	if err := m.Update(func(cl *config.Client) error {
		cl.Exits = []config.Exit{{Name: "de", Index: 1, Host: "198.51.100.7", Disabled: true}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	postJSON(c, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"})
	body := func(extra map[string]any) map[string]any {
		b := map[string]any{"exit": "de", "proto": "ip", "ip_protos": []string{"47"}, "allow_from": []string{"203.0.113.0/24"}}
		for k, v := range extra {
			b[k] = v
		}
		return b
	}
	if code, r := postJSON(c, ts.URL+"/api/forwards", body(nil)); code != 400 || r["error"] != errRawAsk.Error() {
		t.Fatal(code, r)
	}
	if code, r := postJSON(c, ts.URL+"/api/forwards", map[string]any{"exit": "de", "proto": "l2tp-ipsec", "allow_from": []string{"198.51.100.0/24"}}); code != 400 || r["error"] != errRawAsk.Error() {
		t.Fatal("the choice for L2TP:", code, r)
	}
	if code, r := postJSON(c, ts.URL+"/api/forwards", body(map[string]any{"accept_ip_protos": true})); code != 200 {
		t.Fatal(code, r)
	}
	f := m.Client().Forwards[0]
	if forward.Name(f) != "gre" {
		t.Errorf("%+v", f)
	}
	up := func(extra map[string]any) int {
		b := body(extra)
		b["id"] = f.ID
		code, _ := postJSON(c, ts.URL+"/api/forwards/update", b)
		return code
	}
	for _, x := range []struct {
		name  string
		extra map[string]any
		code  int
	}{
		{"a new label", map[string]any{"label": "vpn"}, 200},
		{"another protocol", map[string]any{"ip_protos": []string{"gre", "esp"}}, 400},
		{"another network", map[string]any{"allow_from": []string{"203.0.112.0/20"}}, 400},
		{"accepted", map[string]any{"ip_protos": []string{"gre", "esp"}, "accept_ip_protos": true}, 200},
		{"fewer", nil, 200},
	} {
		if code := up(x.extra); code != x.code {
			t.Errorf("%s: %d, want %d", x.name, code, x.code)
		}
	}
	// a program with a token may not, whatever it accepts
	_, r := postJSON(c, ts.URL+"/api/tokens", map[string]string{"name": "bot", "scope": "full"})
	tok, _ := r["token"].(string)
	if tok == "" {
		t.Fatal("no token:", r)
	}
	bot := &http.Client{Transport: bearer(tok)}
	if code, r := postJSON(bot, ts.URL+"/api/forwards", body(map[string]any{"allow_from": []string{"192.0.2.0/24"}, "accept_ip_protos": true})); code != 403 {
		t.Error("token:", code, r)
	}
	if code, r := postJSON(bot, ts.URL+"/api/forwards", map[string]any{"exit": "de", "proto": "tcp", "ports": "8443"}); code != 200 {
		t.Error("a port with a token:", code, r)
	}
}

type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}

func TestExitNames(t *testing.T) {
	asked, fail := make(chan string, 9), false
	x := exitNames{look: func(_ context.Context, h string) ([]netip.Addr, error) {
		asked <- h
		if fail {
			return nil, errors.New("no answer")
		}
		return []netip.Addr{netip.MustParseAddr("198.51.100.7"), netip.MustParseAddr("::ffff:192.0.2.1")}, nil
	}}
	want := []string{"192.0.2.1", "198.51.100.7"}
	if got := x.of("203.0.113.1"); !slices.Equal(got, []string{"203.0.113.1"}) || len(asked) != 0 {
		t.Error(got)
	}
	if got := x.of("de.example.com"); !slices.Equal(got, want) {
		t.Error(got)
	}
	x.of("de.example.com")
	if len(asked) != 1 {
		t.Error("asked again:", len(asked))
	}
	// later without an answer: the last one stays
	fail = true
	x.at["de.example.com"] = time.Now().Add(-time.Hour)
	<-asked
	x.of("de.example.com")
	<-asked
	if got := x.of("de.example.com"); !slices.Equal(got, want) {
		t.Error("forgotten:", got)
	}
}

func TestUpPeers(t *testing.T) {
	states := []sup.State{{Exit: "de", Carriers: []sup.CState{{Up: true, Peer: "10.77.1.1"}, {Peer: "10.77.1.5"}}}, {Exit: "nl", Carriers: []sup.CState{{Up: true, Peer: "10.77.2.1"}}}}
	r := forward.Route{Peer: "10.77.1.1"}
	got := upPeers([]config.Forward{{ID: 1, Exit: "de", Proto: "ip"}, {ID: 2, Exit: "de", Proto: "udp"}, {ID: 3, Exit: "de", Proto: "ip"}}, states,
		map[int]forward.Route{1: r, 2: r}, map[int]string{2: "off"}, func(sup.State) string { return "10.77.9.254" })
	if len(got) != 1 || !slices.Contains(got[1], "10.77.9.254") || !slices.Contains(got[1], "10.77.1.1") || slices.Contains(got[1], "10.77.1.5") || slices.Contains(got[1], "10.77.2.1") {
		t.Error(got)
	}
	states[0].Carriers[0].Up = false // nothing of that exit works: not its own address either
	got = upPeers([]config.Forward{{ID: 1, Exit: "de", Proto: "udp"}}, states, map[int]forward.Route{1: r}, nil, func(sup.State) string { return "10.77.9.254" })
	if len(got[1]) != 0 {
		t.Error(got)
	}
}
