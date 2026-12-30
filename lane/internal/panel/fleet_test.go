package panel

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"lane/internal/config"
	"lane/internal/fleet"
	"lane/internal/fleet/fleettest"
	"lane/internal/web"
)

// fleetPanel is a panel and a server that was added to it with its password.
func fleetPanel(t *testing.T) (url string, c *http.Client, s *Server, srv *fleettest.Server) {
	t.Helper()
	base, bin := fleet.Base, fleet.Bin
	fleet.Base, fleet.Bin = t.TempDir(), filepath.Join(t.TempDir(), "fastlane")
	t.Cleanup(func() { fleet.Base, fleet.Bin = base, bin })
	ts, c, s := panelServer(t, false)
	t.Cleanup(ts.Close)
	s.M.Update(func(cl *config.Client) error {
		p := s.Cfg
		cl.Panel = &p
		cl.Exits = []config.Exit{{Name: "de", Host: "127.0.0.1", Index: 1, Disabled: true}, {Name: "nl", Host: "192.0.2.9", Index: 2, Disabled: true}}
		return nil
	})
	srv = fleettest.New(t)
	req := map[string]string{"name": "de-1", "addr": srv.Addr, "password": "root-pass"}
	code, r := postJSON(c, ts.URL+"/api/fleet", req)
	key, _ := r["host_key"].(string)
	if fp, _ := fleet.Fingerprint(srv.Line); code != 409 || key != srv.Line || r["fingerprint"] != fp || srv.Calls.Load() != 0 {
		t.Fatalf("first contact: %d %v", code, r)
	}
	req["host_key"] = key
	if code, r := postJSON(c, ts.URL+"/api/fleet", req); code != 200 {
		t.Fatalf("add: %d %v", code, r)
	}
	return ts.URL, c, s, srv
}

func getJSON(t *testing.T, c *http.Client, url string) string {
	r, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	return string(b)
}

func (s *Server) waitTask(t *testing.T, name string) FleetTask {
	t.Helper()
	for end := time.Now().Add(60 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if v := s.fleetViews(); len(v) > 0 && v[0].Task != nil && v[0].Task.State != "running" {
			return *v[0].Task
		}
	}
	t.Fatal("the task does not end")
	return FleetTask{}
}

func TestFleetServer(t *testing.T) {
	url, c, s, srv := fleetPanel(t)
	list := getJSON(t, c, url+"/api/fleet")
	if !strings.Contains(list, `"name":"de-1"`) || !strings.Contains(list, `"exits":["de"]`) || !strings.Contains(list, `"ok":true`) || strings.Contains(list, "PRIVATE KEY") {
		t.Fatal(list)
	}
	raw, _ := os.ReadFile(s.M.path)
	log, _ := os.ReadFile(filepath.Join(s.M.dataDir, "audit.log"))
	if strings.Contains(string(raw)+string(log)+strings.Join(s.Logs.Lines(), ""), "root-pass") {
		t.Fatal("a secret is in the config or in a log")
	}
	for _, bad := range []map[string]string{
		{"name": "b", "addr": srv.Addr}, {"name": "ok-1", "addr": "a b"}, {"name": "ok-1", "addr": "1.2.3.4:99999"}, {"name": "ok-1", "addr": "-oProxyCommand=x"},
		{"name": "ok-1", "addr": "0.0.0.0"}, {"name": "ok-1", "addr": srv.Addr, "user": "ro ot"}, {"name": "ok-1", "addr": srv.Addr, "known": "SHA256:AAAA"},
		{"name": "ok-1", "addr": srv.Addr, "host_key": srv.Line}, {"name": "de-1", "addr": "127.0.0.9", "host_key": srv.Line}} {
		if code, r := postJSON(c, url+"/api/fleet", bad); code != 400 {
			t.Errorf("%v: %d %v", bad, code, r)
		}
	}
	// only the tasks on the list
	for _, k := range []string{"", "sh", "prepare; id", "status"} {
		if code, _ := postJSON(c, url+"/api/fleet/de-1/task", map[string]string{"kind": k}); code != 400 {
			t.Errorf("task %q: %d", k, code)
		}
	}
	for _, v := range []string{"", "v1.2.3-../../x", "v1.2.3; id", "../v1.2.3"} {
		if code, _ := postJSON(c, url+"/api/fleet/de-1/task", map[string]string{"kind": "install", "version": v}); code != 400 {
			t.Errorf("version %q: %d", v, code)
		}
	}
	// a viewer and a token have no business here
	if viewerAllowed("GET", "/api/fleet") || tokenAllowed("full", "GET", "/api/fleet") || tokenAllowed("full", "POST", "/api/fleet/de-1/task") {
		t.Error("open to others")
	}

	if code, r := postJSON(c, url+"/api/fleet/de-1/task", map[string]string{"kind": "measure"}); code != 200 || r["state"] != "running" {
		t.Fatalf("%d %v", code, r)
	}
	if code, r := postJSON(c, url+"/api/fleet/de-1/task", map[string]string{"kind": "measure"}); code != 400 || r["error"] != errTask.Error() {
		t.Fatalf("a second one: %d %v", code, r)
	}
	if err := s.RemoveFleet(t.Context(), "de-1", true); !errors.Is(err, errTask) {
		t.Fatal(err)
	}
	if k := s.waitTask(t, "de-1"); k.State != "done" || !strings.Contains(k.Log, "disk: ") {
		t.Fatalf("%+v", k)
	}
	log, _ = os.ReadFile(filepath.Join(s.M.dataDir, "audit.log"))
	if !strings.Contains(string(log), "fleet measure de-1 done") {
		t.Fatalf("%s", log)
	}
	if code, r := postJSON(c, url+"/api/fleet/de-1/remove", map[string]any{}); code != 200 {
		t.Fatalf("%d %v", code, r)
	}
	if b, _ := os.ReadFile(filepath.Join(srv.Home, ".ssh/authorized_keys")); len(b) != 0 || len(s.fleetViews()) != 0 {
		t.Fatalf("%q", b)
	}
}

func TestFleetMove(t *testing.T) {
	url, c, s, srv := fleetPanel(t)
	other := fleettest.New(t)
	move := func(addr string) (int, map[string]any) {
		return postJSON(c, url+"/api/fleet/de-1/move", map[string]string{"addr": addr})
	}
	host := func(exit string) string { e, _ := s.M.exitCfg(exit); return e.Host }
	// another server there: nothing is changed
	if code, r := move(other.Addr); code != 400 || !strings.Contains(r["error"].(string), "host key") || other.Calls.Load() != 0 || host("de") != "127.0.0.1" || s.fleetViews()[0].Addr != srv.Addr {
		t.Fatalf("%d %v", code, r)
	}
	// the same key, but a copy of the machine
	s.editPanel(func(p *config.Panel) error { p.Fleet.Hosts[0].Machine = "0123"; return nil })
	to := srv.Also(t, "127.0.0.2:0")
	if code, r := move(to); code != 400 || !strings.Contains(r["error"].(string), "another machine") || host("de") != "127.0.0.1" {
		t.Fatalf("%d %v", code, r)
	}
	id, _ := os.ReadFile("/etc/machine-id")
	s.editPanel(func(p *config.Panel) error { p.Fleet.Hosts[0].Machine = strings.TrimSpace(string(id)); return nil })
	if code, r := move(to); code != 200 || fmt.Sprint(r["exits"]) != "[de]" || host("de") != "127.0.0.2" || host("nl") != "192.0.2.9" || s.fleetViews()[0].Addr != to {
		t.Fatalf("%d %v %s", code, r, host("de"))
	}
}

func TestFleetUnreachable(t *testing.T) {
	url, c, s, _ := fleetPanel(t)
	s.editPanel(func(p *config.Panel) error { p.Fleet.Hosts[0].Addr = "127.0.0.1:1"; return nil })
	_, h, _ := s.fleetHost("de-1")
	for range 8 {
		s.fleetSaw(h, fleet.Status{}, errors.New("no answer"))
	}
	if v := s.fleet.view["de-1"]; v.OK || time.Until(v.next) > fleetSlow || time.Until(v.next) < fleetSlow-time.Minute {
		t.Fatalf("asked again in %s", time.Until(v.next))
	}
	s.fleetSaw(h, fleet.Status{MachineID: "another"}, nil)
	if v := s.fleet.view["de-1"]; v.OK || !strings.Contains(v.Error, "another machine") {
		t.Fatalf("%+v", v)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if err := s.RemoveFleet(ctx, "de-1", false); !errors.As(err, &errUnreached{}) || len(s.fleetViews()) != 1 {
		t.Fatal(err)
	}
	if err := s.RemoveFleet(ctx, "de-1", true); err != nil || len(s.fleetViews()) != 0 {
		t.Fatal(err)
	}
	if code, _ := postJSON(c, url+"/api/fleet/de-1/remove", map[string]any{}); code != 400 {
		t.Fatal(code)
	}
}

func TestOneTimeFile(t *testing.T) {
	ts, c, s := panelServer(t, false)
	defer ts.Close()
	s.editPanel(func(p *config.Panel) error { p.Path = "/secret"; return nil })
	file := filepath.Join(t.TempDir(), "x")
	os.WriteFile(file, []byte("contents"), 0o600)
	get := func(p string) (int, string, http.Header) {
		r, err := c.Get(ts.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return r.StatusCode, string(b), r.Header
	}
	nothing, page, _ := get("/nothing")
	p := s.fleet.offer("task1", file)
	if code, b, h := get(p); code != 200 || b != "contents" || h.Get("Cache-Control") != "no-store" {
		t.Fatalf("%d %q %v", code, b, h)
	}
	ended := s.fleet.offer("task2", file)
	s.fleet.withdraw("task2")
	old := s.fleet.offer("task3", file)
	x := s.fleet.blobs[strings.TrimPrefix(old, blobPath)]
	x.till = time.Now().Add(-time.Second)
	s.fleet.blobs[strings.TrimPrefix(old, blobPath)] = x
	dir := s.fleet.offer("task4", t.TempDir())
	for what, p := range map[string]string{"used": p, "ended": ended, "old": old, "not a file": dir, "unknown": blobPath + strings.Repeat("0", 64), "empty": blobPath} {
		if code, b, _ := get(p); code != nothing || b != page {
			t.Errorf("%s: %d %q", what, code, b)
		}
	}
}

// signedRelease is one whose installer puts a script in place of the program.
func signedRelease(t *testing.T, version string) (fleet.Release, string) {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
	dir, sums := t.TempDir(), ""
	big := make([]byte, 3<<20)
	rand.Read(big)
	for n, b := range map[string][]byte{"install.sh": []byte("printf '#!/bin/sh\\necho fastlane " + version + "\\n' > \"$FASTLANE_BIN/fastlane\"; chmod 755 \"$FASTLANE_BIN/fastlane\"\n"),
		fmt.Sprintf("fastlane-%s-linux-%s.tar.gz", version, runtime.GOARCH): big} {
		os.WriteFile(filepath.Join(dir, n), b, 0o600)
		sums += fmt.Sprintf("%x  %s\n", sha256.Sum256(b), n)
	}
	h := sha256.Sum256([]byte(sums))
	sig, _ := ecdsa.SignASN1(rand.Reader, k, h[:])
	os.WriteFile(filepath.Join(dir, "SHA256SUMS"), []byte(sums), 0o600)
	os.WriteFile(filepath.Join(dir, "SHA256SUMS.sig"), []byte(base64.StdEncoding.EncodeToString(sig)), 0o600)
	return fleet.Release{Version: version, Base: "https://127.0.0.1:1", Key: string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))}, dir
}

// The server cannot download anything: the panel hands the release over, from
// its port, and in pieces over SSH when that is not reachable.
func TestFleetInstallHandedOver(t *testing.T) {
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		t.Skip("needs systemd")
	}
	for _, way := range []string{"port", "pieces"} {
		t.Run(way, func(t *testing.T) {
			url, c, s, _ := fleetPanel(t)
			rel, dir := signedRelease(t, "v9.9.9")
			s.fleet.release = func(string) fleet.Release { return rel }
			s.fleet.mirror = func(_ context.Context, v, arch, to string) ([]string, error) {
				names := []string{"SHA256SUMS", "SHA256SUMS.sig", "install.sh", fmt.Sprintf("fastlane-%s-linux-%s.tar.gz", v, arch)}
				return names, os.CopyFS(to, os.DirFS(dir))
			}
			cert, _, _ := web.NewCert("10.9.9.9")
			key, _ := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
			l, _ := net.Listen("tcp", "127.0.0.1:0")
			_, port, _ := net.SplitHostPort(l.Addr().String())
			l.Close()
			if way == "pieces" {
				port = "1"
			}
			s.editPanel(func(p *config.Panel) error {
				p.Listen, p.Path = "0.0.0.0:"+port, "/secret"
				p.CertPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]}))
				p.KeyPEM = string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}))
				return nil
			})
			if way == "port" {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				go s.Serve(ctx)
			}
			if code, r := postJSON(c, url+"/secret/api/fleet/de-1/task", map[string]string{"kind": "install", "version": "v9.9.9"}); code != 200 {
				t.Fatalf("%d %v", code, r)
			}
			k := s.waitTask(t, "de-1")
			want := map[string]string{"port": "from the panel\nv9.9.9: signature and checksums ok", "pieces": "sent over SSH: 3 of 3 MB"}[way]
			if k.State != "done" || !strings.Contains(k.Log, want) || !strings.Contains(k.Log, "installed v9.9.9") {
				t.Fatalf("%+v", k)
			}
			if len(s.fleet.blobs) != 0 {
				t.Error("an address is still open")
			}
		})
	}
}
