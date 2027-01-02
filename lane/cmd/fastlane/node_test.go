package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"lane/internal/backup"
	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/node"
)

func exitHere(t *testing.T, clients ...string) *nodeOps {
	t.Helper()
	l, err := easy("192.0.2.1", 7)
	if err != nil {
		t.Fatal(err)
	}
	f := config.New("exit")
	f.Server = &config.Server{Host: "192.0.2.1", Index: 7, Carriers: l}
	for _, c := range clients {
		id, err := newIdentity(c)
		if err != nil {
			t.Fatal(err)
		}
		f.Server.Clients = append(f.Server.Clients, id)
	}
	n := &nodeOps{cfg: filepath.Join(t.TempDir(), "config.json")}
	if err := f.Save(n.cfg); err != nil {
		t.Fatal(err)
	}
	return n
}

func (n *nodeOps) clients(t *testing.T) (l []string) {
	t.Helper()
	f, err := config.Load(n.cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range f.Server.Clients {
		l = append(l, c.Name)
	}
	return l
}

func quiet(string) {}

// The carriers that a new exit gets: no two on the same port, none that needs an
// approval, and the invite made from them is a good one.
func TestEasyCarriers(t *testing.T) {
	l, err := easy("192.0.2.1", 7)
	if err != nil || len(l) < 3 {
		t.Fatalf("%d %v", len(l), err)
	}
	ports, nets := map[string]string{}, map[string]bool{}
	for _, c := range l {
		if c.Risk() != "" {
			t.Errorf("%s is risky", c.Name)
		}
		if nets[c.Subnet] {
			t.Errorf("%s has the network of another", c.Name)
		}
		nets[c.Subnet] = true
		for _, p := range carrier.Ports(c.Carrier) {
			k := carrier.PortKey(c.Carrier, p)
			if o := ports[k]; o != "" && c.Wire != "dns" {
				t.Errorf("%s and %s are both on %s", o, c.Name, k)
			}
			ports[k] = c.Name
		}
	}
	id, _ := newIdentity("node-a")
	e, err := config.DecodeInvite(inviteFor(&config.Server{Host: "192.0.2.1", Index: 7, Carriers: l}, id))
	if err != nil || len(e.Carriers) != len(l) {
		t.Fatal(err)
	}
}

func TestInviteFromThePanel(t *testing.T) {
	n := exitHere(t)
	sys := &fakeSystemd{on: true, up: true}
	sys.use(t)
	a, err := n.inviteAdd(&node.InviteIn{Name: "node-a", PublicIP: "198.51.100.1"})
	if err != nil || !a.(node.Invite).Made || !slices.Equal(sys.log, []string{"reload fastlane"}) {
		t.Fatal(err, sys.log)
	}
	// asked again, as after an answer that got lost: the same one
	b, err := n.inviteAdd(&node.InviteIn{Name: "node-a"})
	if err != nil || b.(node.Invite).Made || b.(node.Invite).Invite != a.(node.Invite).Invite || len(n.clients(t)) != 1 {
		t.Fatal(err)
	}
	// without a service that runs nothing may stay behind
	sys.up = false
	if _, err := n.inviteAdd(&node.InviteIn{Name: "node-b"}); err == nil || len(n.clients(t)) != 1 {
		t.Fatal(err, n.clients(t))
	}
	sys.up = true
	if _, err := n.inviteRemove(&node.InviteRemoveIn{Name: "node-b"}, quiet); err != nil || len(n.clients(t)) != 1 {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := n.inviteRemove(&node.InviteRemoveIn{Name: "node-a"}, quiet); err != nil || len(n.clients(t)) != 0 {
			t.Fatal(err)
		}
	}
}

// Taking back an invite that nobody used leaves the keys of the others alone;
// removing one that was in use renews what it knew.
func TestInviteRemoveKeys(t *testing.T) {
	n := exitHere(t, "home", "node-a")
	(&fakeSystemd{on: true, up: true}).use(t)
	keys := func() string {
		f, _ := config.Load(n.cfg)
		return inviteFor(f.Server, f.Server.Clients[0])
	}
	before := keys()
	if _, err := n.inviteRemove(&node.InviteRemoveIn{Name: "node-a", Unused: true}, quiet); err != nil || keys() != before {
		t.Fatalf("the other client lost its keys (%v)", err)
	}
	if _, err := n.inviteAdd(&node.InviteIn{Name: "node-a"}); err != nil {
		t.Fatal(err)
	}
	o, err := n.inviteRemove(&node.InviteRemoveIn{Name: "node-a"}, quiet)
	if err != nil || keys() == before || !strings.Contains(o.(node.Text).Text, "need a new invite") {
		t.Fatal(o, err)
	}
}

// A configuration that the service does not run with is replaced by the one from before.
func TestRestoreGoesBack(t *testing.T) {
	n := exitHere(t, "home")
	old, _ := os.ReadFile(n.cfg)
	next, _ := config.Load(exitHere(t, "other").cfg)
	data, err := backup.Encrypt(backup.Plain(*next, "v9.0.0"), "backup-pass")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := n.restore(&node.RestoreIn{Data: data, Pass: "wrong-pass"}, quiet); err == nil {
		t.Fatal("a wrong password")
	}
	sys := &fakeSystemd{on: true, up: true, fail: func(c string, _ int) bool { return c == "daemon-reload" }}
	sys.use(t)
	// the unit is not there in a test, so putting it in place fails: as good as any failure
	if _, err := n.restore(&node.RestoreIn{Data: data, Pass: "backup-pass"}, quiet); err == nil || !strings.Contains(err.Error(), "from before is back") {
		t.Fatal(err)
	}
	if now, _ := os.ReadFile(n.cfg); len(now) != len(old) || n.clients(t)[0] != "home" || !sys.up {
		t.Fatal("not as it was")
	}
	entry := &config.File{Role: "entry", Client: &config.Client{}}
	data, _ = backup.Encrypt(backup.Plain(*entry, "v9.0.0"), "backup-pass")
	if _, err := n.restore(&node.RestoreIn{Data: data, Pass: "backup-pass"}, quiet); err == nil || !strings.Contains(err.Error(), "is an exit") {
		t.Fatal(err)
	}
	if _, err := n.exitSetup(&node.ExitSetupIn{Host: "192.0.2.9", Index: 9}, quiet); err == nil || n.clients(t)[0] != "home" {
		t.Fatal("a server that is set up was set up again")
	}
	if _, err := n.exitSetup(&node.ExitSetupIn{Host: "192.0.2.1", Index: 7}, quiet); err != nil {
		t.Fatal("the same again is fine:", err)
	}
}

func TestNodeGroups(t *testing.T) {
	for in, want := range map[string]string{"all": "update backup tunnels move", "none": "", "": "", "update, backup,update": "update backup"} {
		l, err := nodeGroups(in)
		slices.Sort(l)
		w := strings.Fields(want)
		slices.Sort(w)
		if err != nil || !slices.Equal(l, w) {
			t.Errorf("%q: %v %v", in, l, err)
		}
	}
	if _, err := nodeGroups("update,root"); err == nil {
		t.Error("an unknown group")
	}
}

func TestNodeUnit(t *testing.T) {
	u := nodeUnit("/usr/local/bin/fastlane", "/etc/fastlane/config.json")
	for _, w := range []string{"ExecStart=/usr/local/bin/fastlane node run -c /etc/fastlane/config.json\n", "ConditionPathExists=" + nodePath, "NoNewPrivileges=yes", "Restart=always"} {
		if !strings.Contains(u, w) {
			t.Errorf("no %q", w)
		}
	}
}

// What the status says comes from the files of this server, without any secret.
func TestNodeStatus(t *testing.T) {
	n := exitHere(t, "home")
	h := n.status(context.Background())
	if h.Status.Role != "exit" || h.Index != 7 || h.Host != "192.0.2.1" || !slices.Equal(h.Clients, []string{"home"}) {
		t.Fatalf("%+v", h)
	}
	if h := (&nodeOps{cfg: filepath.Join(t.TempDir(), "none.json")}).status(context.Background()); h.Status.Role != "" || h.Version == "" {
		t.Fatalf("%+v", h)
	}
}
