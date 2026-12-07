package config

import "testing"

func TestInviteRoundTrip(t *testing.T) {
	e := Exit{Name: "de", Host: "1.2.3.4", Index: 3, Carriers: []Carrier{{Name: "noise-dns", Proto: "noise", Wire: "dns", Subnet: "10.77.3.0/30"}},
		ID: Identity{Name: "x", NoisePub: "ab"}}
	got, err := DecodeInvite(EncodeInvite(e))
	if err != nil || got.Host != e.Host || got.Index != 3 || got.Carriers[0].Name != "noise-dns" || got.ID.NoisePub != "ab" {
		t.Fatalf("roundtrip failed: %+v %v", got, err)
	}
	for _, bad := range []string{"", "hello", "FL1:!!!", "FL1:e30"} {
		if _, err := DecodeInvite(bad); err == nil {
			t.Fatalf("accepted bad invite %q", bad)
		}
	}
}
