package panel

import (
	"path/filepath"
	"testing"
	"time"

	"lane/internal/config"
)

func TestAutoStep(t *testing.T) {
	c := config.AutoTunnels{On: true, List: []string{"a", "b", "c"}, MaxHour: 2, RestMin: 10, BadMin: 5}
	now := time.Unix(1e9, 0)
	a := &autoState{}
	run := func(min int, good, reach bool) (got string, at int) {
		for i := range min * 2 {
			now = now.Add(30 * time.Second)
			if x := a.step(now, c, good, reach); x != "" {
				return x, (i + 1) / 2
			}
		}
		return "", 0
	}
	if x, _ := run(60, true, true); x != "" {
		t.Fatal("acts while all is well")
	}
	// short trouble, and one that comes and goes
	if x, _ := run(4, false, true); x != "" {
		t.Fatal("acts too soon")
	}
	run(3, true, true)
	if x, _ := run(4, false, true); x != "" {
		t.Fatal("a calm time does not restart the count")
	}
	a = &autoState{}
	for range 5 { // a good moment now and then is not calm
		run(1, false, true)
		run(1, true, true)
	}
	if x, at := run(3, false, true); x != "a" || at > 1 {
		t.Fatalf("%q after %d minutes: flapping is not seen as trouble", x, at)
	}
	a.tries = append(a.tries, now)
	a.fail("a", now)
	x, at := run(30, false, true)
	if x != "b" || at < 9 || at > 10 {
		t.Fatalf("%q after %d minutes, want b after the rest", x, at)
	}
	a.tries = append(a.tries, now)
	a.fail("b", now)
	x, at = run(120, false, true)
	if x != "c" || at < 48 {
		t.Fatalf("%q after %d minutes: more than two in an hour", x, at)
	}
	a.tries = append(a.tries, now)
	a.fail("c", now)
	if x, _ = run(4*60, false, true); x != "" || a.note != "exhausted" {
		t.Fatalf("%q %s: a kind that failed is tried again at once", x, a.note)
	}
	// the exit cannot be reached: only wait, however long
	if x, _ = run(24*60, false, false); x != "" || a.note != "unreachable" {
		t.Fatal(x, a.note)
	}
	if x, _ = run(5, false, true); x != "a" {
		t.Fatalf("%q: stuck after the exit is back", x)
	}
}

func TestSetAutoRefuses(t *testing.T) {
	dir := t.TempDir()
	m := NewManagerIn(filepath.Join(dir, "c.json"), dir, dir, &config.File{Role: "entry", Client: &config.Client{Exits: []config.Exit{{Name: "de", Index: 1}}}}, t.Logf)
	ok := config.AutoTunnels{On: true, List: []string{"sayeh", "ssh:2222", "web-tls"}, SNI: "www.example.com", MaxHour: 2, RestMin: 15, BadMin: 5}
	name := m.Client().Exits[0].Name
	if err := m.SetAuto(name, ok); err != nil {
		t.Fatal(err)
	}
	for what, f := range map[string]func(*config.AutoTunnels){
		"risky":   func(a *config.AutoTunnels) { a.List = []string{"gre"} },
		"spoof":   func(a *config.AutoTunnels) { a.List = []string{"fastlane-spoof"} },
		"unknown": func(a *config.AutoTunnels) { a.List = []string{"x;y"} },
		"port":    func(a *config.AutoTunnels) { a.List = []string{"ssh:99999"} },
		"twice":   func(a *config.AutoTunnels) { a.List = []string{"ssh", "ssh"} },
		"empty":   func(a *config.AutoTunnels) { a.List = nil },
		"no site": func(a *config.AutoTunnels) { a.SNI = "" },
		"often":   func(a *config.AutoTunnels) { a.MaxHour = 60 },
		"hasty":   func(a *config.AutoTunnels) { a.RestMin = 0 },
	} {
		a := ok
		f(&a)
		if m.SetAuto(name, a) == nil {
			t.Error("accepted:", what)
		}
	}
	wss := ok
	wss.List = []string{"web-wss"}
	if wss.SNI = ""; m.SetAuto(name, wss) == nil {
		t.Error("web-wss was taken without a site")
	}
	e, _ := m.exitCfg(name)
	if e.Auto == nil || len(e.Auto.List) != 3 {
		t.Error("a refused setting was stored")
	}
}

func TestCarrierRoutesNotForTokens(t *testing.T) {
	for _, p := range []string{"/api/exits/de/carriers", "/api/exits/de/carriers/auto", "/api/exits/de/carriers/path", "/api/exits/de/carriers/sync", "/api/exits/de/carriers/stop"} {
		if tokenAllowed("full", "POST", p) {
			t.Error("a token may", p)
		}
	}
}
