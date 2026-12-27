package panel

import (
	"testing"

	"lane/internal/config"
)

func TestProfiles(t *testing.T) {
	ts, _, m := setup(t)
	defer ts.Close()
	for _, bad := range []config.Profile{{}, {Name: "x", Days: -1}, {Name: "x", RateMbit: -1}, {Name: "x", RateMbit: 1e300}, {Name: "x", QuotaGB: -5}, {Name: "x", MaxIPs: -1}} {
		if m.SaveProfile(bad) == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	if err := m.SaveProfile(config.Profile{Name: " ماهانه ", Days: 30, QuotaGB: 50}); err != nil {
		t.Fatal(err)
	}
	if err := m.SaveProfile(config.Profile{Name: "ماهانه", Days: 30, QuotaGB: 100}); err != nil {
		t.Fatal(err)
	}
	f, err := config.Load(m.path)
	if err != nil || len(f.Client.Profiles) != 1 || f.Client.Profiles[0].QuotaGB != 100 {
		t.Fatalf("saved: %v %+v", err, f)
	}
	if m.RemoveProfile("other") == nil || m.RemoveProfile("ماهانه") != nil || len(m.Client().Profiles) != 0 {
		t.Fatal("remove")
	}
}
