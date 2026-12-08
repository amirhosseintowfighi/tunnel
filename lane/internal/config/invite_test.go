package config

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func sampleExit() Exit {
	e := Exit{Name: "x", Host: "203.0.113.7", Index: 1, ID: Identity{Name: "iran", CertPEM: strings.Repeat("MIIBYjCCAQigAwIBAgII", 30)}}
	for _, n := range []string{"fastlane", "fastlane-dns", "sayeh", "noise-dns", "noise-icmp", "web-tls", "lightway", "khaymali"} {
		e.Carriers = append(e.Carriers, Carrier{Name: n, Proto: n, Subnet: "10.77.1.0/30", ServerPin: strings.Repeat("ab", 32), CACert: strings.Repeat("MIIBezCCASKgAwIBAgII", 20)})
	}
	return e
}

func TestInviteRoundTripAndSize(t *testing.T) {
	e := sampleExit()
	inv := EncodeInvite(e)
	if !strings.HasPrefix(inv, "FL2:") {
		t.Fatalf("prefix: %.8s", inv)
	}
	b, _ := json.Marshal(e)
	old := "FL1:" + base64.RawURLEncoding.EncodeToString(b)
	if len(inv) >= len(old)*3/4 {
		t.Fatalf("FL2 (%d) not much shorter than FL1 (%d)", len(inv), len(old))
	}
	got, err := DecodeInvite(inv)
	if err != nil || got.Host != e.Host || len(got.Carriers) != len(e.Carriers) || got.ID.CertPEM != e.ID.CertPEM {
		t.Fatalf("round trip: %v", err)
	}
	// invites made by older versions still work
	if got, err := DecodeInvite(old); err != nil || len(got.Carriers) != len(e.Carriers) {
		t.Fatalf("FL1: %v", err)
	}
}

func TestInviteSurvivesMessengers(t *testing.T) {
	inv := EncodeInvite(sampleExit())
	var w strings.Builder
	w.WriteString("  \"")
	for i, r := range inv { // wrapped lines, spaces, quotes
		w.WriteRune(r)
		if i%70 == 69 {
			w.WriteString("\r\n  ")
		}
	}
	w.WriteString("\"\n")
	if _, err := DecodeInvite(w.String()); err != nil {
		t.Fatalf("wrapped invite: %v", err)
	}
}

func TestTruncatedInviteHasClearError(t *testing.T) {
	inv := EncodeInvite(sampleExit())
	for _, cut := range []int{len(inv) / 2, len(inv) - 7, len(inv) - 1} {
		s := inv[:cut]
		_, err := DecodeInvite(s)
		if err == nil || !strings.Contains(err.Error(), "incomplete") && !strings.Contains(err.Error(), "damaged") {
			t.Fatalf("truncated invite: %v", err)
		}
	}
	if _, err := DecodeInvite("hello"); err == nil {
		t.Fatal("garbage accepted")
	}
}
