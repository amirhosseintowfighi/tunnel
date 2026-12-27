package panel

import (
	"testing"

	"lane/internal/config"
)

// A risky carrier runs only after an admin accepted the warning, and an API
// token cannot do that.
func TestApprove(t *testing.T) {
	ts, c, m := setup(t)
	defer ts.Close()
	do(c, "POST", ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"}, true)
	vx := config.Carrier{Name: "vxlan", Short: "vx", Proto: "vxlan", Subnet: "10.77.9.0/30"}
	if err := m.AddExit(config.Exit{Name: "de", Host: "127.0.0.1", Index: 9, Carriers: []config.Carrier{vx}}); err != nil {
		t.Fatal(err)
	}
	if err := m.SetEnabled("de", false); err != nil {
		t.Fatal(err)
	}
	state := func() (blocked bool) { return m.Exits()[0].Carriers[0].Blocked }
	url := ts.URL + "/api/exits/de/approve"
	if !state() {
		t.Fatal("it runs without an approval")
	}
	if r := do(c, "POST", url, map[string]any{"carrier": "vxlan", "on": true}, true); r.StatusCode != 400 || !state() {
		t.Fatalf("approved without accepting the warning: %d", r.StatusCode)
	}
	if r := do(c, "POST", url, map[string]any{"carrier": "nope", "on": true, "accept": true}, true); r.StatusCode != 400 {
		t.Fatalf("unknown carrier: %d", r.StatusCode)
	}
	if r := do(c, "POST", url, map[string]any{"carrier": "vxlan", "on": true, "accept": true}, true); r.StatusCode != 200 || state() {
		t.Fatalf("not approved: %d", r.StatusCode)
	}
	if a := m.Client().Exits[0].Approved["vxlan"]; a.By != "panel:admin" || a.At == 0 {
		t.Fatalf("who approved is not kept: %+v", a)
	}
	if r := do(c, "POST", url, map[string]any{"carrier": "vxlan"}, true); r.StatusCode != 200 || !state() {
		t.Fatalf("not revoked: %d", r.StatusCode)
	}
	for _, scope := range []string{"read", "ports", "full"} {
		if tokenAllowed(scope, "POST", "/api/exits/de/approve") {
			t.Fatalf("an API token (%s) can approve", scope)
		}
	}
}
