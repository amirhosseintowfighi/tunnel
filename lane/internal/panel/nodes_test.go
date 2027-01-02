package panel

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"lane/internal/config"
	"lane/internal/fleet"
	"lane/internal/node"
	"lane/internal/web"
)

// nodePanel is a panel that listens as a real one does, with https.
func nodePanel(t *testing.T) (url string, c *http.Client, s *Server, addr string) {
	t.Helper()
	ts, c, s := panelServer(t, false)
	t.Cleanup(ts.Close)
	cert, _, err := web.NewCert("panel.test")
	if err != nil {
		t.Fatal(err)
	}
	key, _ := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
	addr = freePort(t)
	s.M.Update(func(cl *config.Client) error {
		p := s.Cfg
		p.Listen = addr
		p.CertPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]}))
		p.KeyPEM = string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}))
		cl.Panel = &p
		return nil
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.Serve(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	return ts.URL, c, s, addr
}

func freePort(t *testing.T) string {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

// agent joins with a token and answers until the test ends.
func agent(t *testing.T, tok string, allow []string, do func(op string, in any) (any, error)) *node.Agent {
	t.Helper()
	tk, err := node.ReadToken(tok)
	if err != nil {
		t.Fatal(err)
	}
	h := node.Hello{Version: "v9.0.0", Status: fleet.Status{Version: "v9.0.0", Service: "active", Role: "exit"}}
	id, err := node.Join(t.Context(), tk, allow, h)
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	a := &node.Agent{Path: filepath.Join(d, "node.json"), Memory: filepath.Join(d, "memory.json"), Version: "v9.0.0", Logf: t.Logf, Poll: 300 * time.Millisecond,
		Status: func(context.Context) node.Hello { return h },
		Do: func(_ context.Context, op string, in any, _ *node.Link, _ func(string)) (any, error) {
			return do(op, in)
		}}
	if err := id.Save(a.Path); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	return a
}

func nodeToken(t *testing.T, c *http.Client, url, name string) string {
	t.Helper()
	code, r := postJSON(c, url+"/api/nodes/token", map[string]any{"name": name, "want": []string{"update"}})
	tok, _ := r["token"].(string)
	if code != 200 || !strings.HasPrefix(tok, "FLN1:") {
		t.Fatalf("token: %d %v", code, r)
	}
	return tok
}

func soon(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("never: " + what)
}

func postRaw(t *testing.T, c *http.Client, url string, body []byte, h map[string]string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("X-FastLane", "1")
	for k, v := range h {
		req.Header.Set(k, v)
	}
	r, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	return r.StatusCode, string(b)
}

func TestNodesOnThePanelsPort(t *testing.T) {
	url, c, s, addr := nodePanel(t)
	if code, r := postJSON(c, url+"/api/nodes/token", map[string]any{"name": "de"}); code != 400 {
		t.Fatalf("a token without an address: %v", r)
	}
	for _, bad := range []map[string]any{{"addrs": []string{}}, {"addrs": []string{"1.2.3.4"}}, {"addrs": []string{"a b:1"}}, {"addrs": []string{addr}, "listen": "2245"}, {"addrs": []string{addr}, "listen": addr}} {
		if code, r := postJSON(c, url+"/api/nodes/center", bad); code != 400 {
			t.Errorf("%v: %d %v", bad, code, r)
		}
	}
	if code, r := postJSON(c, url+"/api/nodes/center", map[string]any{"addrs": []string{addr}}); code != 200 {
		t.Fatal(r)
	}
	for _, bad := range []map[string]any{{"name": "a b"}, {"name": ""}, {"name": "de", "want": []string{"root"}}, {"name": "de", "minutes": 9999999}} {
		if code, r := postJSON(c, url+"/api/nodes/token", bad); code != 400 {
			t.Errorf("%v: %d %v", bad, code, r)
		}
	}
	tok := nodeToken(t, c, url, "de")
	pass := make(chan string, 1)
	agent(t, tok, []string{node.Backup}, func(op string, in any) (any, error) {
		switch v := in.(type) {
		case *node.LogsIn:
			return node.Text{Text: "line with FL2:abcdefghijklmnopqrstuvwxyz0123456789"}, nil
		case *node.BackupIn:
			pass <- v.Pass
			return node.Archive{Data: []byte("sealed")}, nil
		}
		return nil, errors.New("no: " + op)
	})
	soon(t, "online", func() bool { return s.center().State("de").Online })

	// browsers see the panel as before, under every name but the center's
	plain := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool(s), ServerName: "panel.test"}}}
	r, err := plain.Get("https://" + addr + "/api/nodes")
	if err != nil || r.StatusCode != 401 {
		t.Fatalf("the panel for browsers: %v %v", r, err)
	}
	r.Body.Close()
	if r, err := plain.Get("https://" + addr + "/poll"); err != nil || r.StatusCode == 200 && r.Header.Get("Content-Type") == "application/json" {
		t.Fatal("the servers' way is open to browsers")
	}

	list := getJSON(t, c, url+"/api/nodes")
	if !strings.Contains(list, `"name":"de"`) || !strings.Contains(list, `"online":true`) {
		t.Fatal(list)
	}
	tk, _ := node.ReadToken(tok)
	raw, _ := os.ReadFile(s.M.path)
	log, _ := os.ReadFile(filepath.Join(s.M.dataDir, "audit.log"))
	if strings.Contains(list+string(raw)+string(log)+strings.Join(s.Logs.Lines(), ""), tk.Secret) || strings.Contains(list, "PRIVATE KEY") {
		t.Fatal("a secret is where it should not be")
	}

	if code, b := postRaw(t, c, url+"/api/nodes/de/logs", []byte(`{"lines":5}`), nil); code != 200 || !strings.Contains(b, "line with") || strings.Contains(b, "abcdefghijklmnop") {
		t.Fatalf("log: %d %s", code, b)
	}
	if code, b := postRaw(t, c, url+"/api/nodes/de/backup", []byte(`{"pass":"my-backup-pass"}`), nil); code != 200 || b != "sealed" || <-pass != "my-backup-pass" {
		t.Fatalf("backup: %d %s", code, b)
	}
	log, _ = os.ReadFile(filepath.Join(s.M.dataDir, "audit.log"))
	if !strings.Contains(string(log), "node backup de done") || strings.Contains(string(log), "my-backup-pass") {
		t.Fatalf("audit: %s", log)
	}
	// what it does not allow never leaves the panel
	if code, r := postJSON(c, url+"/api/nodes/jobs", map[string]any{"kind": "restart", "nodes": []string{"de"}}); code != 400 || !strings.Contains(r["error"].(string), "node allow update") {
		t.Fatalf("%d %v", code, r)
	}
	for _, j := range []map[string]any{{"kind": "sh", "nodes": []string{"de"}}, {"kind": "update", "nodes": []string{"de"}, "version": "v1.5.0;id"}, {"kind": "update", "nodes": []string{"de"}, "version": "v1.4.0"}, {"kind": "restart"}} {
		if code, r := postJSON(c, url+"/api/nodes/jobs", j); code != 400 {
			t.Errorf("%v: %d %v", j, code, r)
		}
	}

	// a server that is away: removed only when that is said
	if code, _ := postJSON(c, url+"/api/nodes/de/revoke", nil); code != 200 {
		t.Fatal("revoke")
	}
	nodeToken(t, c, url, "gone")
	s.center().Edit(func(n *config.NodeCenter) error { n.List[len(n.List)-1].Pin = strings.Repeat("a", 64); return nil })
	if code, r := postJSON(c, url+"/api/nodes/gone/remove", nil); code != 409 || r["unreached"] != true {
		t.Fatalf("%d %v", code, r)
	}
	if code, r := postJSON(c, url+"/api/nodes/gone/remove", map[string]bool{"force": true}); code != 200 {
		t.Fatalf("%d %v", code, r)
	}
	if code, _ := postJSON(c, url+"/api/nodes/nobody/remove", nil); code != 400 {
		t.Fatal("a server that is not there was removed")
	}
}

func pool(s *Server) *x509.CertPool {
	p := x509.NewCertPool()
	p.AppendCertsFromPEM([]byte(s.panelCfg().CertPEM))
	return p
}

// The pages and the API of the servers are for administrators who signed in.
func TestNodesNeedAnAdmin(t *testing.T) {
	for _, p := range []string{"/api/nodes", "/api/nodes/jobs", "/api/nodes/token", "/api/nodes/export", "/api/nodes/de/backup"} {
		for _, m := range []string{"GET", "POST"} {
			if viewerAllowed(m, p) {
				t.Errorf("a viewer may %s %s", m, p)
			}
			for _, scope := range []string{"read", "full"} {
				if tokenAllowed(scope, m, p) {
					t.Errorf("a %s token may %s %s", scope, m, p)
				}
			}
		}
	}
}

// A port of its own carries the servers only.
func TestNodesOwnPort(t *testing.T) {
	ts, c, s := panelServer(t, false)
	defer ts.Close()
	s.M.Update(func(cl *config.Client) error { p := s.Cfg; p.Listen = "127.0.0.1:1"; cl.Panel = &p; return nil })
	s.center()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go s.nodeListen(ctx)
	busy, _ := net.Listen("tcp", "127.0.0.1:0")
	defer busy.Close()
	postJSON(c, ts.URL+"/api/nodes/center", map[string]any{"addrs": []string{"127.0.0.1:9"}, "listen": busy.Addr().String()})
	soon(t, "it says that the port is in use", func() bool { return strings.Contains(getJSON(t, c, ts.URL+"/api/nodes"), "in use") })
	own := freePort(t)
	if code, r := postJSON(c, ts.URL+"/api/nodes/center", map[string]any{"addrs": []string{own}, "listen": own}); code != 200 {
		t.Fatal(r)
	}
	page := func() string { return getJSON(t, c, ts.URL+"/api/nodes") }
	soon(t, "the port opens", func() bool {
		c, err := net.Dial("tcp", own)
		if err == nil {
			c.Close()
		}
		return err == nil && !strings.Contains(page(), "in use")
	})
	agent(t, nodeToken(t, c, ts.URL, "de"), nil, func(op string, in any) (any, error) { return nil, nil })
	soon(t, "online", func() bool { return s.center().State("de").Online })
	var seen x509.UnknownAuthorityError
	if _, err := tls.Dial("tcp", own, &tls.Config{ServerName: "panel.example"}); err == nil || errors.As(err, &seen) { // a scanner
		t.Fatalf("another name gets a certificate: %v", err)
	}
}

// A new panel with the key of a lost one is the same to its servers.
func TestCenterKey(t *testing.T) {
	url, c, s, addr := nodePanel(t)
	postJSON(c, url+"/api/nodes/center", map[string]any{"addrs": []string{addr}})
	if code, _ := postRaw(t, c, url+"/api/nodes/export", []byte(`{"pass":"long-enough-pass"}`), nil); code != 400 {
		t.Fatal("there is nothing to save yet")
	}
	a := agent(t, nodeToken(t, c, url, "de"), nil, func(string, any) (any, error) { return node.Text{}, nil })
	if code, _ := postRaw(t, c, url+"/api/nodes/export", []byte(`{"pass":"short"}`), nil); code != 400 {
		t.Fatal("a short password")
	}
	code, file := postRaw(t, c, url+"/api/nodes/export", []byte(`{"pass":"long-enough-pass"}`), nil)
	if code != 200 || strings.Contains(file, "PRIVATE") || strings.Contains(file, s.panelCfg().Nodes.SNI) {
		t.Fatalf("export: %d %.200s", code, file)
	}

	url2, c2, s2, addr2 := nodePanel(t)
	for _, h := range []map[string]string{{"X-Backup-Pass": "another-password"}, {"X-Backup-Pass": "long-enough-pass", "X-Addrs": "nowhere"}} {
		if code, b := postRaw(t, c2, url2+"/api/nodes/import", []byte(file), h); code != 400 {
			t.Fatalf("%v: %d %s", h, code, b)
		}
	}
	if code, b := postRaw(t, c2, url2+"/api/nodes/import", []byte(file), map[string]string{"X-Backup-Pass": "long-enough-pass", "X-Addrs": addr2}); code != 200 {
		t.Fatalf("import: %d %s", code, b)
	}
	if err := node.Edit(a.Path, func(id *node.Identity) error { id.Addrs = []string{addr2}; return nil }); err != nil {
		t.Fatal(err)
	}
	s.center().Remove("de") // the old one lets go
	soon(t, "online at the new one", func() bool { return s2.center().State("de").Online })

	// it does not replace a center that has servers of its own
	url3, c3, _, addr3 := nodePanel(t)
	postJSON(c3, url3+"/api/nodes/center", map[string]any{"addrs": []string{addr3}})
	nodeToken(t, c3, url3, "nl")
	if code, b := postRaw(t, c3, url3+"/api/nodes/import", []byte(file), map[string]string{"X-Backup-Pass": "long-enough-pass"}); code != 400 || !strings.Contains(b, "of its own") {
		t.Fatalf("%d %s", code, b)
	}
}

// The agent of an entry changes its exits through the running service.
func TestServeNode(t *testing.T) {
	ts, _, s := panelServer(t, false)
	defer ts.Close()
	sock := filepath.Join(t.TempDir(), "n.sock")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go s.M.ServeNode(ctx, sock)
	soon(t, "the socket", func() bool { st, err := os.Stat(sock); return err == nil && st.Mode().Perm() == 0o600 })
	e := config.Exit{Name: "x", Host: "192.0.2.7", Index: 3, ID: config.Identity{Name: "node-a", CertPin: strings.Repeat("ab", 32)},
		Carriers: []config.Carrier{{Name: "web-tls", Short: "web", Proto: "tlsmux", Port: 443, Subnet: "10.77.3.0/30"}}}
	inv := config.EncodeInvite(e)
	add := func(name string) (string, error) {
		b, err := CallNode(t.Context(), sock, node.OpExitAdd, node.ExitAddIn{Name: name, Invite: inv})
		return string(b), err
	}
	if b, err := add("de"); err != nil || !strings.Contains(b, "true") {
		t.Fatal(b, err)
	}
	if b, err := add("de"); err != nil || strings.Contains(b, "true") {
		t.Fatal("added twice", b, err)
	}
	if _, err := add("nl"); err == nil || !strings.Contains(err.Error(), "as de") {
		t.Fatal(err)
	}
	if n := s.M.Client().Exits; len(n) != 1 || n[0].Name != "de" {
		t.Fatal(n)
	}
	if b, err := CallNode(t.Context(), sock, node.OpExitState, node.NameIn{Name: "de"}); err != nil {
		t.Fatal(string(b), err)
	}
	// undo takes away what it made and nothing else
	if _, err := CallNode(t.Context(), sock, node.OpExitRemove, node.RemoveIn{Name: "de", Pin: strings.Repeat("cd", 32)}); err == nil || len(s.M.Client().Exits) != 1 {
		t.Fatal("another exit was removed")
	}
	for range 2 {
		if _, err := CallNode(t.Context(), sock, node.OpExitRemove, node.RemoveIn{Name: "de", Pin: e.ID.CertPin}); err != nil {
			t.Fatal(err)
		}
	}
	if len(s.M.Client().Exits) != 0 {
		t.Fatal("still there")
	}
	// only the operations of an entry, and only as they should be written
	for _, x := range []struct {
		op string
		in any
	}{{node.OpUpdate, node.UpdateIn{Version: "v9.9.9"}}, {node.OpRestart, struct{}{}}, {"sh", struct{}{}}, {node.OpExitAdd, map[string]string{"Name": "de", "Invite": "FL2:x"}}, {node.OpExitRemove, map[string]string{"Name": "../x"}}, {node.OpExitState, map[string]string{"Name": "de", "Cmd": "id"}}} {
		if b, err := CallNode(t.Context(), sock, x.op, x.in); err == nil {
			t.Errorf("%s %v: %s", x.op, x.in, b)
		}
	}
	cancel()
	soon(t, "the end", func() bool {
		_, err := CallNode(t.Context(), sock, node.OpExitState, node.NameIn{Name: "de"})
		return err != nil
	})
}

// Servers that are silent, broken or old are on the list of alerts.
func TestNodeAlerts(t *testing.T) {
	url, c, s, addr := nodePanel(t)
	postJSON(c, url+"/api/nodes/center", map[string]any{"addrs": []string{addr}})
	nodeToken(t, c, url, "never") // did not join: nothing to say
	nodeToken(t, c, url, "gone")
	s.center().Edit(func(n *config.NodeCenter) error { n.List[1].Pin = strings.Repeat("a", 64); return nil })
	var got []string
	add := func(_, level, _, text, fa string) { got = append(got, level+" "+text) }
	s.nodeAlerts(add, s.M.start.Add(time.Minute))
	if len(got) != 0 {
		t.Fatalf("too early after the start: %q", got)
	}
	s.nodeAlerts(add, s.M.start.Add(time.Hour))
	if len(got) != 1 || !strings.Contains(got[0], "bad Server gone is not connected") {
		t.Fatalf("%q", got)
	}
}
