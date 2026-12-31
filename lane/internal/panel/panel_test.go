package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"lane/internal/config"
)

func setup(t *testing.T) (*httptest.Server, *http.Client, *Manager) {
	h, _ := bcrypt.GenerateFromPassword([]byte("correct horse"), 4)
	f := &config.File{Role: "entry", Client: &config.Client{}}
	path := filepath.Join(t.TempDir(), "c.json")
	f.Save(path)
	m := NewManagerIn(path, t.TempDir(), t.TempDir(), f, t.Logf)
	m.Fwd.Load = func(string) error { return nil } // not the rules of the machine that runs the tests
	m.Start(context.Background())
	s := &Server{M: m, Logs: NewRing(10), Cfg: config.Panel{User: "admin", PassHash: string(h)}}
	ts := httptest.NewServer(s.Handler())
	jar, _ := cookiejar.New(nil)
	return ts, &http.Client{Jar: jar}, m
}

func do(c *http.Client, method, url string, body any, csrf bool) *http.Response {
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, url, bytes.NewReader(b))
	if csrf {
		req.Header.Set("X-FastLane", "1")
	}
	r, err := c.Do(req)
	if err != nil {
		panic(err)
	}
	r.Body.Close()
	return r
}

func TestPanelAuthAndCSRF(t *testing.T) {
	ts, c, m := setup(t)
	defer ts.Close()
	if r := do(c, "GET", ts.URL+"/api/state", nil, false); r.StatusCode != 401 {
		t.Fatalf("state without login: %d", r.StatusCode)
	}
	if r := do(c, "POST", ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "wrong"}, true); r.StatusCode != 401 {
		t.Fatalf("wrong password accepted: %d", r.StatusCode)
	}
	if r := do(c, "POST", ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"}, true); r.StatusCode != 200 {
		t.Fatalf("login failed: %d", r.StatusCode)
	}
	if r := do(c, "GET", ts.URL+"/api/state", nil, false); r.StatusCode != 200 {
		t.Fatalf("state after login: %d", r.StatusCode)
	}
	// state-changing call without the custom header is refused (CSRF)
	if r := do(c, "POST", ts.URL+"/api/settings", map[string]any{}, false); r.StatusCode != 403 {
		t.Fatalf("csrf not blocked: %d", r.StatusCode)
	}
	bad := map[string]any{"check_every": "1s", "speed_every": "1m", "speed_bytes": 2 << 20, "hysteresis": 1.2, "strategy": "fastest"}
	if r := do(c, "POST", ts.URL+"/api/settings", bad, true); r.StatusCode != 400 {
		t.Fatalf("invalid settings accepted: %d", r.StatusCode)
	}
	noBudget := map[string]any{"check_every": "10s", "speed_every": "1m", "speed_bytes": 2 << 20, "speed_budget_gb": 0, "hysteresis": 1.2, "strategy": "fastest"}
	if r := do(c, "POST", ts.URL+"/api/settings", noBudget, true); r.StatusCode != 400 {
		t.Fatalf("zero budget accepted: %d", r.StatusCode)
	}
	good := map[string]any{"check_every": "10s", "speed_test": false, "speed_every": "1m", "speed_bytes": 2 << 20, "speed_budget_gb": 10, "hysteresis": 1.2, "strategy": "fastest"}
	if r := do(c, "POST", ts.URL+"/api/settings", good, true); r.StatusCode != 200 {
		t.Fatalf("valid settings refused: %d", r.StatusCode)
	}
	if cl := m.Client(); cl.SpeedTest == nil || *cl.SpeedTest || cl.SpeedBudget != 10 {
		t.Fatalf("settings not stored: speed_test=%v budget=%v", cl.SpeedTest, cl.SpeedBudget)
	}
	if r := do(c, "POST", ts.URL+"/api/exits", map[string]string{"invite": "garbage"}, true); r.StatusCode != 400 {
		t.Fatalf("bad invite accepted: %d", r.StatusCode)
	}
}

func TestLoginThrottle(t *testing.T) {
	ts, c, _ := setup(t)
	defer ts.Close()
	for i := 0; i < 5; i++ {
		do(c, "POST", ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "x"}, true)
	}
	if r := do(c, "POST", ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"}, true); r.StatusCode != 429 {
		t.Fatalf("expected throttling, got %d", r.StatusCode)
	}
}
