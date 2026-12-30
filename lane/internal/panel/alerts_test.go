package panel

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lane/internal/bench"
	"lane/internal/config"
	"lane/internal/sup"
)

// userPanel is a panel with an admin and somebody who only looks.
func userPanel(t *testing.T) (*Server, string, *http.Client, *http.Client) {
	_, _, m := setup(t)
	h, _ := bcrypt.GenerateFromPassword([]byte("correct horse"), 4)
	s := &Server{M: m, Logs: NewRing(10), Version: "v1.3.0", Cfg: config.Panel{User: "admin", PassHash: string(h),
		Users: []config.User{{Name: "guest", PassHash: string(h), Role: "viewer"}}}}
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	in := func(user string) *http.Client {
		jar, _ := cookiejar.New(nil)
		c := &http.Client{Jar: jar}
		if r := do(c, "POST", ts.URL+"/api/login", map[string]string{"user": user, "pass": "correct horse"}, true); r.StatusCode != 200 {
			t.Fatal(user, r.StatusCode)
		}
		return c
	}
	return s, ts.URL, in("admin"), in("guest")
}

func get(t *testing.T, c *http.Client, url string, v any) int {
	t.Helper()
	r, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	if r.StatusCode == 200 {
		if err := json.NewDecoder(r.Body).Decode(v); err != nil {
			t.Fatal(url, err)
		}
	}
	return r.StatusCode
}

func TestAlerts(t *testing.T) {
	s, url, admin, viewer := userPanel(t)
	const secret = "tok-9f8e7d6c5b4a3210ffee"
	s.M.Update(func(c *config.Client) error {
		c.Exits = []config.Exit{{Name: "de", Host: "192.0.2.1", Label: "آلمان", Approved: config.Approvals{"spoof": {Risk: config.RiskSpoof, By: config.ByEarlier}},
			Carriers: []config.Carrier{{Name: "spoof", Proto: "noise", Wire: "spoof"}, {Name: "frp", Proto: "frp"}}}}
		c.Forwards = []config.Forward{{ID: 1, Exit: "de", Ports: "443", Proto: "tcp", Plan: &config.Plan{Expires: time.Now().Add(time.Hour).Unix()}}}
		c.Panel = &config.Panel{User: "admin", PassHash: s.Cfg.PassHash, Users: s.Cfg.Users, Listen: "0.0.0.0:2244",
			Webhook: &config.Webhook{URL: "http://192.0.2.9/x"},
			Remotes: []config.Remote{{Name: "teh", URL: "https://192.0.2.7", Token: secret}},
			Fleet:   &config.Fleet{Hosts: []config.FleetHost{{Name: "box", Addr: "192.0.2.8:22", User: "root"}}}}
		return nil
	})
	s.M.start = time.Now().Add(-time.Hour)
	s.remotes.view = map[string]RemoteView{"teh": {Name: "teh", Error: "Get https://192.0.2.7/?t=" + secret}}
	s.fleet.init()
	s.fleet.view["box"] = &FleetView{Error: "permission denied with " + secret}
	s.fleet.tasks["box"] = &FleetTask{Kind: "install", State: "failed", Error: secret}
	s.latest.set("v1.4.0")

	var all, some []Alert
	if c := get(t, admin, url+"/api/alerts", &all); c != 200 {
		t.Fatal(c)
	}
	get(t, viewer, url+"/api/alerts", &some)
	has := func(l []Alert, kind, text string) bool {
		return slices.ContainsFunc(l, func(a Alert) bool { return a.Kind == kind && strings.Contains(a.Text, text) && a.Fa != "" })
	}
	for _, w := range [][2]string{{"health", "no tunnel works"}, {"risk", "nobody approved: spoof"}, {"risk", "not encrypted by FastLane: frp"}, {"port", "443 expires"},
		{"update", "v1.4.0"}, {"security", "without HTTPS"}, {"security", "Two-step"}, {"security", "webhook"}, {"server", "teh is unreachable"}, {"server", "box (SSH)"}, {"server", `job "install" failed`}} {
		if !has(all, w[0], w[1]) {
			t.Errorf("missing: %v in %+v", w, all)
		}
	}
	if b, _ := json.Marshal(all); strings.Contains(string(b), secret) {
		t.Errorf("a secret is in the alerts: %s", b)
	}
	if !has(some, "health", "no tunnel works") || slices.ContainsFunc(some, func(a Alert) bool { return a.Kind == "server" || a.Kind == "security" }) {
		t.Errorf("viewer: %+v", some)
	}
	if !slices.IsSortedFunc(all, func(a, b Alert) int {
		r := map[string]int{"bad": 0, "warn": 1, "info": 2}
		return r[a.Level] - r[b.Level]
	}) {
		t.Error("not sorted")
	}
	var ov struct{ Alerts int }
	get(t, admin, url+"/api/overview", &ov)
	if ov.Alerts != alertCount(all) || ov.Alerts == 0 {
		t.Error(ov, alertCount(all))
	}
	s.latest.set("<script>")
	if s.latest.get() != "v1.4.0" {
		t.Error("took a version that is none")
	}
}

func TestHealthRoutes(t *testing.T) {
	s, url, admin, viewer := userPanel(t)
	var calls [][]string
	s.health.run = func(_ context.Context, wait bool, a ...string) ([]byte, error) {
		calls = append(calls, a)
		if a[0] == "doctor" {
			return []byte(`{"version":"v1","role":"entry","bad":1,"checks":[{"check":"routes","level":"bad","text":"gone","repair":"nat"},{"check":"x","level":"ok","text":"y"}]}`), errors.New("exit status 1")
		}
		return nil, nil
	}
	var h struct {
		Report  struct{ Checks []map[string]string }
		Repairs []struct {
			ID   string
			Cuts bool
		}
	}
	for range 5 {
		if c := get(t, admin, url+"/api/health", &h); c != 200 || len(h.Report.Checks) != 2 || len(h.Repairs) != 1 || h.Repairs[0].ID != "nat" {
			t.Fatal(c, h)
		}
	}
	if len(calls) != 1 {
		t.Errorf("the doctor ran %d times", len(calls))
	}
	calls = nil
	post := func(c *http.Client, b any) int { return do(c, "POST", url+"/api/health/repair", b, true).StatusCode }
	type m = map[string]any
	for _, b := range []any{m{}, m{"repairs": []string{"nat"}}, m{"accept": true}, m{"accept": true, "repairs": []string{"nat", "rm -rf /"}},
		m{"accept": true, "repairs": []string{"nat;reboot"}}, m{"accept": true, "repairs": []string{"-c"}}, m{"accept": true, "repairs": slices.Repeat([]string{"nat"}, 50)}} {
		if c := post(admin, b); c != 400 {
			t.Errorf("%v: %d", b, c)
		}
	}
	good := m{"accept": true, "repairs": []string{"nat", "restart"}}
	if c := post(viewer, good); c != 403 {
		t.Error("a viewer may repair:", c)
	}
	if len(calls) != 0 {
		t.Fatal("something ran:", calls)
	}
	if c := post(admin, good); c != 200 || len(calls) != 1 || strings.Join(calls[0], " ") != "repair -y -only nat,restart -by panel:admin -c "+s.M.path {
		t.Fatal(c, calls)
	}
	b, _ := os.ReadFile(filepath.Join(s.M.dataDir, "audit.log"))
	if !strings.Contains(string(b), "nat,restart") {
		t.Errorf("not in the audit log: %s", b)
	}
	// one at a time, and the log shows only the last session
	log := filepath.Join(s.M.dataDir, "repair.log")
	os.WriteFile(log, []byte("2026-12-30 10:00:00 BEGIN by a: x\n2026-12-30 10:00:01 END ok\n2026-12-30 11:00:00 BEGIN by b: nat\n2026-12-30 11:00:01 nat \n"), 0o600)
	var l struct {
		Lines   []string
		Running bool
	}
	if get(t, admin, url+"/api/health/log", &l); !l.Running || len(l.Lines) != 2 {
		t.Errorf("%+v", l)
	}
	if c := post(admin, good); c != 400 {
		t.Error("two repairs at once:", c)
	}
	// one that was killed does not block for ever
	old := time.Now().Add(-time.Hour)
	os.Chtimes(log, old, old)
	if c := post(admin, good); c != 200 {
		t.Error(c)
	}
	s.health.at = time.Time{}
	s.health.run = func(context.Context, bool, ...string) ([]byte, error) { return nil, errors.New("no systemd") }
	if c := get(t, admin, url+"/api/health", &h); c != 500 {
		t.Error(c)
	}
}

func TestBench(t *testing.T) {
	s, url, admin, _ := userPanel(t)
	m := s.M
	m.Update(func(c *config.Client) error {
		c.Exits = []config.Exit{{Name: "de", Host: "192.0.2.1"}}
		return nil
	})
	if c := do(admin, "POST", url+"/api/bench/isp", map[string]string{"isp": " همراه   اول "}, true).StatusCode; c != 200 || m.Client().ISP != "همراه اول" {
		t.Fatal(c, m.Client().ISP)
	}
	now := time.Now()
	st := []sup.State{{Exit: "de", Carriers: []sup.CState{
		{Name: "a", Up: true, RTTms: 50, DownMbps: 20, CheckedAt: now, SpeedAt: now},
		{Name: "b", CheckedAt: now},
		{Name: "c", Blocked: true, CheckedAt: now},
	}}}
	m.benchTick(st, now)
	m.benchTick(st, now) // nothing new was measured
	st[0].Carriers[0].CheckedAt = now.Add(time.Second)
	m.benchTick(st, now)
	type view struct {
		Rows []bench.Row
		ISPs []string
		ISP  string
	}
	var v view
	get(t, admin, url+"/api/bench?days=7&tz=210", &v)
	if len(v.Rows) != 2 || v.Rows[0].Carrier != "a" || v.Rows[0].Tests != 1 || v.Rows[0].Down != 20 || v.Rows[1].Alive != 0 || v.ISP != "همراه اول" {
		t.Fatalf("%+v", v)
	}

	send := func(rep string, isp string) int {
		return do(admin, "POST", url+"/api/bench/import", map[string]any{"isp": isp, "report": json.RawMessage(rep)}, true).StatusCode
	}
	at := now.UTC().Format(time.RFC3339)
	good := `{"time":"` + at + `","isp":"MCI Tehran","exit":"x","host":"192.0.2.1","results":[{"name":"a","up":true,"rtt_ms":70,"down_mbps":33,"up_mbps":9},{"name":"b","up":false},{"name":"<img src=x>","up":true,"down_mbps":1}]}`
	for name, r := range map[string]string{
		"nothing": `{}`, "text": `"x"`, "a list": `[1]`,
		"another exit":  strings.Replace(good, "192.0.2.1", "192.0.2.99", 1),
		"old":           strings.Replace(good, at, "2019-01-01T00:00:00Z", 1),
		"no provider":   strings.Replace(good, "MCI Tehran", "", 1),
		"no results":    `{"time":"` + at + `","isp":"x","host":"192.0.2.1"}`,
		"only bad ones": `{"time":"` + at + `","isp":"x","host":"192.0.2.1","results":[{"name":"a","up":true,"down_mbps":-5,"rtt_ms":-1}]}`,
	} {
		if c := send(r, ""); c != 400 {
			t.Errorf("%s: %d", name, c)
		}
	}
	if c := send(good, ""); c != 200 {
		t.Fatal(c)
	}
	v = view{}
	get(t, admin, url+"/api/bench?isp=MCI+Tehran", &v)
	if len(v.Rows) != 2 || v.Rows[0].FDown != 33 || v.Rows[0].Exit != "de" || len(v.ISPs) != 2 {
		t.Fatalf("%+v", v)
	}
	// the exit goes: so does its history
	m.RemoveExit("de")
	get(t, admin, url+"/api/bench", &v)
	if len(v.Rows) != 0 {
		t.Error(v.Rows)
	}
}

func TestCountry(t *testing.T) {
	_, _, m := setup(t)
	m.Update(func(c *config.Client) error { c.Exits = []config.Exit{{Name: "de", Host: "h"}}; return nil })
	if err := m.SetCountry("de", " de "); err != nil || m.Client().Exits[0].Country != "DE" {
		t.Error(err, m.Client().Exits[0].Country)
	}
	for _, c := range []string{"DEU", "1", "<b", "آل"} {
		if m.SetCountry("de", c) == nil {
			t.Errorf("%q was taken", c)
		}
	}
	if m.SetCountry("de", "") != nil || m.Client().Exits[0].Country != "" {
		t.Error("cannot be removed")
	}
}
