package main

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lane/internal/config"
	"lane/internal/health"
	"lane/internal/ops"
)

func entryFile() *config.File {
	return &config.File{Role: "entry", Schema: config.SchemaSecrets, Client: &config.Client{Panel: &config.Panel{Listen: "127.0.0.1:2244", User: "admin", PassHash: "x", Pepper: "a-secret"}}}
}

// Every action that can be named has something behind it, and no other.
func TestRepairsAreComplete(t *testing.T) {
	for _, a := range health.Actions {
		if repairs[a.ID] == nil {
			t.Errorf("%s does nothing", a.ID)
		}
	}
	if len(repairs) != len(health.Actions) {
		t.Error("a repair is missing from health.Actions")
	}
}

// A broken config, whichever of its files it is, is replaced by the last good
// one and kept; if the good one cannot be saved, nothing has moved.
func TestRepairConfig(t *testing.T) {
	for i := range 3 {
		cfg := filepath.Join(t.TempDir(), "config.json")
		f := entryFile()
		if err := errors.Join(f.Save(cfg), f.Save(cfg+".bak")); err != nil {
			t.Fatal(err)
		}
		broken := config.Files(cfg)[i]
		os.WriteFile(broken, []byte("{half"), 0o600)
		l, _ := examine(cfg)
		if a := health.Args(l, "config"); len(a) != 1 {
			t.Fatalf("%s: the doctor does not offer it: %+v", broken, l)
		}
		sys := &fakeSystemd{on: true, up: true}
		sys.use(t)
		if err := repairs["config"](cfg, "", t.Logf); err != nil {
			t.Fatal(broken, err)
		}
		g, err := config.Load(cfg)
		if err != nil || g.Client.Panel.Pepper != "a-secret" {
			t.Fatal(broken, err)
		}
		kept, _ := filepath.Glob(broken + ".broken-*")
		if len(kept) != 1 {
			t.Fatal(broken, "was not kept")
		}
		if b, _ := os.ReadFile(kept[0]); string(b) != "{half" {
			t.Fatalf("%s: %q", kept[0], b)
		}
	}
}

func TestRepairPerms(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "config.json")
	entryFile().Save(cfg)
	os.Chmod(cfg, 0o644)
	other := filepath.Join(t.TempDir(), "other")
	os.WriteFile(other, nil, 0o644)
	if repairs["perms"](cfg, other, t.Logf) == nil {
		t.Error("touched a file that is not the config")
	}
	l, _ := examine(cfg)
	plan := health.Plan(l, []string{"perms"})
	if len(plan) != 1 || !doRepairs(plan, l, cfg, t.Logf) {
		t.Fatal(plan)
	}
	if st, _ := os.Stat(cfg); st.Mode().Perm() != 0o600 {
		t.Error(st.Mode())
	}
}

// The panel's port is taken: it moves to one that is free and not forwarded, and
// the service is off while the config changes.
func TestRepairPanelPort(t *testing.T) {
	defer func(l []int) { panelPorts = l }(panelPorts)
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	_, port, _ := net.SplitHostPort(busy.Addr().String())
	panelPorts = []int{busy.Addr().(*net.TCPAddr).Port, 21001, 21002}
	cfg := filepath.Join(t.TempDir(), "config.json")
	f := entryFile()
	f.Client.Panel.Listen = "127.0.0.1:" + port
	f.Client.Forwards = []config.Forward{{ID: 1, Ports: "21000-21001", Proto: "tcp"}}
	f.Save(cfg)
	sys := &fakeSystemd{on: true, up: true}
	sys.use(t)
	if err := repairs["panel-port"](cfg, "", t.Logf); err != nil {
		t.Fatal(err)
	}
	g, err := config.Load(cfg)
	if err != nil || g.Client.Panel.Listen != "127.0.0.1:21002" {
		t.Fatal(err, g.Client.Panel.Listen)
	}
	if o, err := config.Load(cfg + ".bak"); err != nil || o.Client.Panel.Listen != "127.0.0.1:"+port {
		t.Error("the config before is not kept", err)
	}
	if len(sys.log) < 2 || sys.log[0] != "stop fastlane" || sys.log[len(sys.log)-1] != "restart fastlane" {
		t.Error(sys.log)
	}
	// it cannot be changed: the service runs again all the same
	sys.log, sys.up = nil, true
	os.WriteFile(cfg, []byte("{"), 0o600)
	if repairs["panel-port"](cfg, "", t.Logf) == nil || !sys.up {
		t.Error("the service was left stopped", sys.log)
	}
}

func TestRepairPackages(t *testing.T) {
	defer func(f func(string, ...string) (string, error)) { runOut = f }(runOut)
	var did []string
	runOut = func(name string, a ...string) (string, error) {
		did = append(did, name+" "+a[len(a)-1])
		if len(did) == 1 {
			return "", errors.New("no such package yet")
		}
		return "", nil
	}
	if err := repairs["packages"]("", "nftables", t.Logf); err != nil || strings.Join(did, ",") != "apt-get nftables,apt-get update,apt-get nftables" {
		t.Error(err, did)
	}
	did = nil
	for _, p := range []string{"-o=x", "a b", "../x.deb", ""} {
		if repairs["packages"]("", p, t.Logf) == nil {
			t.Errorf("%q was installed", p)
		}
	}
	if did != nil {
		t.Error(did)
	}
}

// One restart is enough, a failure does not stop the rest, and no two sessions
// run at once. The log is private and says how it ended.
func TestRepairSession(t *testing.T) {
	defer func(p string, d any) { repairLog = p }(repairLog, nil)
	repairLog = filepath.Join(t.TempDir(), "d", "repair.log")
	old := settle
	settle = 0
	defer func() { settle = old }()
	sys := &fakeSystemd{on: true, up: true}
	sys.use(t)
	cfg := filepath.Join(t.TempDir(), "config.json")
	f := entryFile()
	errors.Join(f.Save(cfg), f.Save(cfg+".bak"))
	os.WriteFile(cfg, []byte("{"), 0o600)
	l := findings{{Level: "bad", Repair: "restart"}, {Level: "bad", Repair: "config"}, {Level: "bad", Repair: "perms", Arg: "/etc/passwd"}}
	if repairSession("panel: me\nEND ok", health.Plan(l, nil), l, cfg) {
		t.Error("a failed step was not reported")
	}
	restarts := 0
	for _, c := range sys.log {
		if c == "restart fastlane" {
			restarts++
		}
	}
	if restarts != 1 {
		t.Error(sys.log)
	}
	b, _ := os.ReadFile(repairLog)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if !strings.Contains(lines[0], "BEGIN by panel: me END ok: config, perms, restart") || !strings.Contains(string(b), "perms FAILED") || !strings.HasSuffix(lines[len(lines)-1], "END not everything is repaired") {
		t.Errorf("%s", b)
	}
	if st, _ := os.Stat(repairLog); st.Mode().Perm() != 0o600 {
		t.Error(st.Mode())
	}
}

func TestForeign(t *testing.T) {
	u := func(name, addr string) ops.PortUser { return ops.PortUser{Name: name, Addr: addr} }
	for _, c := range []struct {
		l    []ops.PortUser
		want string
	}{
		{nil, ""},
		{[]ops.PortUser{u("nginx", "0.0.0.0:443")}, "nginx"},
		{[]ops.PortUser{u("nginx", "*:443")}, "nginx"},
		{[]ops.PortUser{u("nginx", "[::]:443")}, "nginx"},
		{[]ops.PortUser{u("nginx", "192.0.2.1:443")}, "nginx"},
		{[]ops.PortUser{u("nginx", "127.0.0.1:443")}, ""},
		{[]ops.PortUser{u("systemd-resolve", "127.0.0.53%lo:53")}, ""},
		{[]ops.PortUser{u("nginx", "127.0.0.1:443"), u("xray", "192.0.2.1:443")}, ""},
		{[]ops.PortUser{u("fastlane", "0.0.0.0:443")}, ""},
	} {
		if got := foreign(c.l, "192.0.2.1"); got != c.want {
			t.Errorf("%v: %q, want %q", c.l, got, c.want)
		}
	}
}

func TestRouted(t *testing.T) {
	e := config.Exit{Index: 3, Sources: []string{"10.8.0.0/24"}, Dests: []string{"1.1.1.1"}}
	routes := "default dev fl3web scope link \nunreachable default metric 4000000\n"
	rules := "0:\tfrom all lookup local\n10300:\tfrom 10.8.0.0/24 lookup 103\n10301:\tfrom all to 1.1.1.1 lookup 103\n"
	if !routed(routes, rules, e, "fl3web") {
		t.Error("good routes are called broken")
	}
	if routed(routes, rules, e, "fl3we") || routed("unreachable default metric 4000000\n", rules, e, "fl3web") || routed(routes, strings.Replace(rules, "10301", "", 1)[:70], e, "fl3web") {
		t.Error("missing routes are not seen")
	}
}

func TestRepairClock(t *testing.T) {
	defer func(f func(string, ...string) (string, error)) { runOut = f }(runOut)
	for can, want := range map[string]int{"yes\n": 0, "no\n": 1} {
		installs, set := 0, 0
		runOut = func(name string, a ...string) (string, error) {
			switch {
			case name == "apt-get" && a[len(a)-1] == "systemd-timesyncd":
				installs++
			case name == "timedatectl" && a[0] == "show":
				return can, nil
			case name == "timedatectl" && a[0] == "set-ntp":
				set++
			default:
				t.Errorf("ran %s %q", name, a)
			}
			return "", nil
		}
		if err := repairs["clock"]("", "", t.Logf); err != nil || installs != want || set != 1 {
			t.Errorf("CanNTP %q: installs %d, set %d, %v", can, installs, set, err)
		}
	}
}

func TestLeftOver(t *testing.T) {
	down := health.Finding{Level: "bad", Check: "exits", Text: "x: no carrier works"}
	nat := health.Finding{Level: "bad", Check: "routes", Text: "no nat", Repair: "nat"}
	for _, c := range []struct {
		before, now findings
		good        bool
	}{
		{findings{nat}, nil, true},
		{findings{nat, down}, findings{down}, true},
		{findings{nat}, findings{nat}, false},
		{findings{nat}, findings{down}, false}, // it came with the repair
		{findings{nat}, findings{{Level: "warn", Text: "x"}}, true},
	} {
		if g := leftOver(c.before, c.now, t.Logf); g != c.good {
			t.Errorf("%v then %v: %v", c.before, c.now, g)
		}
	}
}
