package panel

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"lane/internal/backup"
	"lane/internal/config"
)

func TestBackupEncryption(t *testing.T) {
	plain := []byte(`{"fastlane_backup":1,"config":{"role":"entry"}}`)
	enc, err := backup.Encrypt(plain, "long enough pass")
	if err != nil {
		t.Fatal(err)
	}
	if !backup.IsEncrypted(enc) || bytes.Contains(enc, []byte("entry")) {
		t.Fatal("not encrypted")
	}
	if _, err := backup.Decrypt(enc, "wrong password!"); err == nil {
		t.Fatal("wrong password accepted")
	}
	got, err := backup.Decrypt(enc, "long enough pass")
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("round trip: %v %s", err, got)
	}
}

func TestScheduledBackupsAPI(t *testing.T) {
	ts, c, m := setup(t)
	defer ts.Close()
	postJSON(c, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"})
	if code, r := postJSON(c, ts.URL+"/api/backups/settings", map[string]any{"every_hours": 24, "keep": 2, "pass": "short"}); code != 400 {
		t.Fatalf("short password accepted: %v", r)
	}
	for _, u := range []string{"/api/backups/now", "/api/backup"} {
		if code, r := postJSON(c, ts.URL+u, map[string]string{}); code != 400 {
			t.Fatalf("%s without a password: %d %v", u, code, r)
		}
	}
	if code, _ := postJSON(c, ts.URL+"/api/backups/settings", map[string]any{"every_hours": 24, "keep": 2}); code != 400 {
		t.Fatal("scheduled backups without a password")
	}
	// one that v1.2.0 left behind gets encrypted, too
	os.MkdirAll(filepath.Join(m.dataDir, "backups"), 0o700)
	old := filepath.Join(m.dataDir, "backups", "fastlane-backup-20250101-000000.json")
	os.WriteFile(old, []byte(`{"fastlane_backup":1}`), 0o600)
	if code, _ := postJSON(c, ts.URL+"/api/backups/settings", map[string]any{"every_hours": 24, "keep": 2, "pass": "backup-pass-123"}); code != 200 {
		t.Fatal("settings")
	}
	b, _ := os.ReadFile(old + ".enc")
	if p, err := backup.Decrypt(b, "backup-pass-123"); err != nil || string(p) != `{"fastlane_backup":1}` {
		t.Fatalf("old backup: %q %v", p, err)
	}
	if _, err := os.Stat(old); err == nil {
		t.Fatal("the plain backup is still there")
	}
	var names []string
	for i := 0; i < 3; i++ {
		code, r := postJSON(c, ts.URL+"/api/backups/now", nil)
		if code != 200 || !strings.HasSuffix(r["name"].(string), ".enc") {
			t.Fatalf("backup now: %d %v", code, r)
		}
		names = append(names, r["name"].(string))
		if i < 2 {
			// names carry seconds; make them differ
			time.Sleep(1100 * time.Millisecond)
		}
	}
	res, _ := c.Get(ts.URL + "/api/backups")
	var list struct {
		Files   []backupFile `json:"files"`
		HasPass bool         `json:"has_pass"`
	}
	json.NewDecoder(res.Body).Decode(&list)
	res.Body.Close()
	if len(list.Files) != 2 || !list.HasPass || list.Files[0].Name != names[2] {
		t.Fatalf("retention: %+v", list)
	}
	res, _ = c.Get(ts.URL + "/api/backups/file?name=" + names[2])
	enc, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if _, err := backup.Decrypt(enc, "backup-pass-123"); err != nil {
		t.Fatalf("downloaded backup: %v", err)
	}
	if res, _ := c.Get(ts.URL + "/api/backups/file?name=../../etc/passwd"); res.StatusCode != 400 {
		t.Fatal("path accepted")
	}
	req, _ := http.NewRequest("POST", ts.URL+"/api/backup/restore", bytes.NewReader(enc))
	req.Header.Set("X-FastLane", "1")
	req.Header.Set("X-Backup-Pass", "nope-nope-nope")
	if res, _ := c.Do(req); res.StatusCode != 400 {
		t.Fatal("restore with a wrong password accepted")
	}
}

// Tokens and recovery codes of v1.2.0 keep working, and get the new hash.
func TestOldHashesStillWork(t *testing.T) {
	ts, c, m := setup(t)
	defer ts.Close()
	postJSON(c, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"})
	sec := admin2FA(t, c, ts.URL)
	m.Update(func(cl *config.Client) error {
		cl.Panel.Tokens = []config.Token{{Name: "bot", Hash: hashV1("fl_old"), Scope: "read"}}
		cl.Panel.Recovery = []string{hashV1("abcd-efgh")}
		return nil
	})
	get := func(tok string) int {
		r, _ := http.NewRequest("GET", ts.URL+"/api/overview", nil)
		r.Header.Set("Authorization", "Bearer "+tok)
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if get("fl_old") != 200 || strings.HasPrefix(m.Client().Panel.Tokens[0].Hash, hashV2) {
		t.Fatal("before the move the old version must still know the token")
	}
	if err := m.Secure(); err != nil {
		t.Fatal(err)
	}
	if get("fl_old") != 200 || get("fl_old") != 200 || get("fl_older") != 401 || !strings.HasPrefix(m.Client().Panel.Tokens[0].Hash, hashV2) {
		t.Fatal("after the move")
	}
	raw, _ := os.ReadFile(m.path)
	if strings.Contains(string(raw), sec) || strings.Contains(string(raw), m.Client().Panel.Pepper) {
		t.Fatal("secrets in the config")
	}
	if code, _ := postJSON(&http.Client{}, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse", "code": "ABCD-efgh"}); code != 200 {
		t.Fatal("old recovery code")
	}
}
