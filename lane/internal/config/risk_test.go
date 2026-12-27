package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRiskyCarriersAreNotRecommended(t *testing.T) {
	for _, x := range Catalog {
		c := Carrier{Name: x.Name, Proto: x.Proto, Wire: x.Wire, Sealed: true, Secret: "x"}
		r := c.Risk()
		if r != "" && x.Recommended {
			t.Errorf("%s is risky and recommended", x.Name)
		}
		if r != "" && (RiskText(r, "fa") == "" || RiskText(r, "en") == "") {
			t.Errorf("%s: no warning text for %q", x.Name, r)
		}
		want := map[string]string{"fastlane-raw": RiskRaw, "fastlane-spoof": RiskSpoof, "vxlan": RiskPlain, "gre": RiskPlain, "6to4": RiskPlain, "4in6": RiskPlain}[x.Name]
		if r != want {
			t.Errorf("%s: risk %q, want %q", x.Name, r, want)
		}
	}
	if (Carrier{Proto: "backhaul"}).Risk() != RiskPlain {
		t.Error("an unsealed backhaul carrier is not encrypted")
	}
}

func TestApprovals(t *testing.T) {
	vx := Carrier{Name: "v", Proto: "vxlan"}
	var none Approvals
	if none.Allow(vx) || !none.Allow(Carrier{Name: "f", Proto: "fastlane", Wire: "udp"}) {
		t.Fatal("wrong without any approval")
	}
	a := none.Set(vx, true, "command")
	if !a.Allow(vx) || none.Allow(vx) || a.Unconfirmed(vx) {
		t.Fatal("approving")
	}
	// an approval is for what was approved, not for the name
	if a.Allow(Carrier{Name: "v", Proto: "fastlane", Wire: "spoof"}) {
		t.Fatal("the approval of an unencrypted carrier covers a spoofing one")
	}
	if a.Set(vx, false, "").Allow(vx) || !a.Allow(vx) {
		t.Fatal("revoking")
	}
}

// What ran before approvals existed goes on; what is added later needs one.
func TestEarlierCarriersGoOn(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(p, []byte(`{"role":"entry","client":{"exits":[{"name":"a","host":"h","index":1,"carriers":[{"name":"v","proto":"vxlan"},{"name":"f","proto":"fastlane","wire":"udp"}]}]}}`), 0o600)
	for range 2 { // the second time as saved by this version
		f, err := Load(p)
		if err != nil {
			t.Fatal(err)
		}
		e := f.Client.Exits[0]
		if !e.Approved.Unconfirmed(e.Carriers[0]) || len(e.Approved) != 1 {
			t.Fatalf("approvals: %+v", e.Approved)
		}
		if err := f.Save(p); err != nil {
			t.Fatal(err)
		}
	}
	f, _ := Load(p)
	f.Client.Exits = append(f.Client.Exits, Exit{Name: "b", Carriers: []Carrier{{Name: "v", Proto: "vxlan"}}})
	f.Save(p)
	if f, _ = Load(p); f.Client.Exits[1].Approved.Allow(f.Client.Exits[1].Carriers[0]) {
		t.Fatal("a new carrier counts as an earlier one")
	}
}

func TestInviteApprovesNothing(t *testing.T) {
	e := sampleExit()
	vx := Carrier{Name: "vxlan", Short: "vx", Proto: "vxlan", Subnet: "10.77.1.100/30"}
	e.Carriers = append(e.Carriers, vx)
	e.Approved = e.Approved.Set(vx, true, "x")
	got, err := DecodeInvite(EncodeInvite(e))
	if err != nil || got.Approved.Allow(vx) {
		t.Fatalf("%v %+v", err, got.Approved)
	}
}
