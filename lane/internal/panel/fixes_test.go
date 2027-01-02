package panel

import (
	"context"
	"strings"
	"testing"

	"lane/internal/config"
	"lane/internal/forward"
)

func TestPasswordsNamesAndSessions(t *testing.T) {
	ts, c, m := setup(t)
	defer ts.Close()
	login := func(user, pass string) int {
		return do(c, "POST", ts.URL+"/api/login", map[string]string{"user": user, "pass": pass}, true).StatusCode
	}
	if login("admin", "correct horse") != 200 {
		t.Fatal("login failed")
	}
	post := func(path string, body any) int { return do(c, "POST", ts.URL+path, body, true).StatusCode }
	long := strings.Repeat("x", 73) // bcrypt takes 72 bytes; an empty hash must never be stored
	if post("/api/users", map[string]string{"name": "sara", "pass": long, "role": "admin"}) != 400 {
		t.Fatal("73-byte password accepted for a new account")
	}
	if post("/api/me/password", map[string]string{"old": "correct horse", "new": long}) != 400 {
		t.Fatal("73-byte password accepted")
	}
	if post("/api/users", map[string]string{"name": "sara", "pass": "12345678", "role": "admin"}) != 200 {
		t.Fatal("adding an account failed")
	}
	if post("/api/settings/user", map[string]string{"user": "sara"}) != 400 {
		t.Fatal("the main account took the name of another one")
	}
	if post("/api/settings/user", map[string]string{"user": "boss"}) != 200 || do(c, "GET", ts.URL+"/api/me", nil, true).StatusCode != 200 {
		t.Fatal("renaming the account logged it out")
	}
	if post("/api/me/password", map[string]string{"old": "correct horse", "new": "battery staple"}) != 200 {
		t.Fatal("password change failed: the session lost its account")
	}
	if do(c, "GET", ts.URL+"/api/me", nil, true).StatusCode != 401 {
		t.Fatal("the old session survived a password change")
	}
	if login("boss", "battery staple") != 200 {
		t.Fatal("login with the new password failed")
	}
	// settings below 1 GB and a hysteresis of exactly 1 are valid and must be shown as they are
	m.Update(func(c *config.Client) error { c.SpeedBudget, c.Hysteresis = 0.5, 1; return nil })
	if v := (&Server{M: m}).settingsView(); v.BudgetGB != 0.5 || v.Hysteresis != 1 {
		t.Fatalf("settings shown wrong: %+v", v)
	}
	if post("/api/exits/none/limits", "not an object") != 400 {
		t.Fatal("a broken body was accepted")
	}
}

func TestCopiesDoNotShareLists(t *testing.T) {
	ts, _, m := setup(t)
	defer ts.Close()
	m.Update(func(c *config.Client) error {
		c.Forwards = []config.Forward{{ID: 1, Ports: "80", Members: []config.Member{{Exit: "a"}}}, {ID: 2, Ports: "81"}}
		c.Panel = &config.Panel{Users: []config.User{{Name: "u"}, {Name: "v"}}}
		return nil
	})
	c := m.Client()
	m.Update(func(c *config.Client) error {
		c.Forwards[0].Members[0].Exit = "b"
		c.Forwards = append(c.Forwards[:0], c.Forwards[1:]...)
		c.Panel.Users = append(c.Panel.Users[:0], c.Panel.Users[1:]...)
		return nil
	})
	if c.Forwards[0].ID != 1 || c.Forwards[0].Members[0].Exit != "a" || c.Panel.Users[0].Name != "u" {
		t.Fatalf("a copy changed with the config: %+v", c.Forwards)
	}
}

// The DNS failover must not think this server is down because it cannot dial
// its own forwarded ports, nor call it up when the tunnel behind them is not.
func TestOwnHealthFollowsTheForward(t *testing.T) {
	ts, _, m := setup(t)
	defer ts.Close()
	m.Update(func(c *config.Client) error {
		c.Exits = []config.Exit{{Name: "de", Index: 1, Disabled: true, ID: config.Identity{PublicIP: "203.0.113.5"}}}
		c.Forwards = []config.Forward{{ID: 1, Ports: "443", Proto: "tcp", Exit: "de"}}
		return nil
	})
	set := func(peer, closed string) {
		m.lmu.Lock()
		m.fwdRoute, m.fwdClosed = map[int]forward.Route{1: {Exit: "de", Peer: peer}}, map[int]string{1: closed}
		m.lmu.Unlock()
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // it need not wait for the exit
	up := func() bool { return m.targetUp(ctx, "203.0.113.5", config.DNSRecord{}) }
	if set("10.77.1.1", ""); !up() {
		t.Error("down although the forward works")
	}
	if set("", ""); up() {
		t.Error("up without a working tunnel")
	}
	if set("10.77.1.1", "quota"); up() {
		t.Error("up although the port is closed")
	}
}

func TestNewerNeverPanics(t *testing.T) {
	for _, v := range []string{"", "nightly", "v1.2", "v1.2.x"} {
		if newer(v, "v1.2.0") || newer("v1.2.0", v) {
			t.Errorf("%q compared as a release", v)
		}
	}
	if !newer("v1.10.0", "v1.9.9") {
		t.Error("v1.10.0 is newer than v1.9.9")
	}
}

func TestOneJobAtATime(t *testing.T) {
	j := NewJobs()
	if j.add(&Job{ID: "a", Phase: "ping"}) != nil || j.add(&Job{ID: "b", Phase: "ping"}) == nil {
		t.Fatal("two tests may run at once")
	}
}
