package panel

import (
	"context"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"lane/internal/config"
)

func panelServer(t *testing.T, tlsOn bool) (*httptest.Server, *http.Client, *Server) {
	h, _ := bcrypt.GenerateFromPassword([]byte("correct horse"), 4)
	f := &config.File{Role: "entry", Client: &config.Client{}}
	path := filepath.Join(t.TempDir(), "c.json")
	f.Save(path)
	m := NewManagerIn(path, t.TempDir(), t.TempDir(), f, t.Logf)
	m.Start(context.Background())
	s := &Server{M: m, Logs: NewRing(10), Version: "v9.0.0", Cfg: config.Panel{User: "admin", PassHash: string(h)}}
	var ts *httptest.Server
	if tlsOn {
		ts = httptest.NewTLSServer(s.Handler())
	} else {
		ts = httptest.NewServer(s.Handler())
	}
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, Transport: ts.Client().Transport}
	if code, _ := postJSON(c, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"}); code != 200 {
		t.Fatal("login")
	}
	return ts, c, s
}

func TestServersPage(t *testing.T) {
	remote, rc, _ := panelServer(t, true)
	defer remote.Close()
	_, tok := postJSON(rc, remote.URL+"/api/tokens", map[string]string{"name": "central", "scope": "read"})
	token, _ := tok["token"].(string)
	if !strings.HasPrefix(token, "fl_") {
		t.Fatalf("token: %v", tok)
	}

	main, mc, ms := panelServer(t, false)
	defer main.Close()
	if code, r := postJSON(mc, main.URL+"/api/servers", map[string]string{"name": "tehran-2", "url": remote.URL, "token": "fl_wrong"}); code != 400 || !strings.Contains(r["error"].(string), "refused") {
		t.Fatalf("wrong token: %d %v", code, r)
	}
	code, r := postJSON(mc, main.URL+"/api/servers", map[string]string{"name": "tehran-2", "url": remote.URL, "token": token})
	if code != 200 || r["ok"] != true || r["version"] != "v9.0.0" {
		t.Fatalf("add: %d %v", code, r)
	}
	rs := ms.panelCfg().Remotes
	if len(rs) != 1 || len(rs[0].Pin) != 64 {
		t.Fatalf("pin not kept: %+v", rs)
	}
	// a different certificate is refused
	bad := rs[0]
	bad.Pin = strings.Repeat("0", 64)
	if _, err := fetchRemote(context.Background(), bad, nil); err == nil || !strings.Contains(err.Error(), "certificate changed") {
		t.Fatalf("pin not checked: %v", err)
	}
	if code, _ := postJSON(mc, main.URL+"/api/servers/remove", map[string]string{"name": "tehran-2"}); code != 200 || len(ms.panelCfg().Remotes) != 0 {
		t.Fatal("remove")
	}
}
