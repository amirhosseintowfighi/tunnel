package panel

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestBackupEncryption(t *testing.T) {
	plain := []byte(`{"fastlane_backup":1,"config":{"role":"entry"}}`)
	enc, err := encryptBackup(plain, "long enough pass")
	if err != nil {
		t.Fatal(err)
	}
	if !isEncrypted(enc) || bytes.Contains(enc, []byte("entry")) {
		t.Fatal("not encrypted")
	}
	if _, err := decryptBackup(enc, "wrong password!"); err == nil {
		t.Fatal("wrong password accepted")
	}
	got, err := decryptBackup(enc, "long enough pass")
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("round trip: %v %s", err, got)
	}
}

func TestScheduledBackupsAPI(t *testing.T) {
	ts, c, _ := setup(t)
	defer ts.Close()
	postJSON(c, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"})
	if code, r := postJSON(c, ts.URL+"/api/backups/settings", map[string]any{"every_hours": 24, "keep": 2, "pass": "short"}); code != 400 {
		t.Fatalf("short password accepted: %v", r)
	}
	if code, _ := postJSON(c, ts.URL+"/api/backups/settings", map[string]any{"every_hours": 24, "keep": 2, "pass": "backup-pass-123"}); code != 200 {
		t.Fatal("settings")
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
	if _, err := decryptBackup(enc, "backup-pass-123"); err != nil {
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
