package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveReplacesTheFileWhole(t *testing.T) {
	d := t.TempDir()
	real, link := filepath.Join(d, "real.json"), filepath.Join(d, "c.json")
	os.WriteFile(real, []byte("old"), 0o644)
	os.Symlink(real, link)
	if err := (&File{Role: "entry", Client: &Client{}}).Save(link); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(real)
	if st.Mode().Perm() != 0o600 {
		t.Errorf("mode %v: the config holds private keys", st.Mode())
	}
	if l, err := os.Lstat(link); err != nil || l.Mode()&os.ModeSymlink == 0 {
		t.Error("the symlink was replaced")
	}
	if f, err := Load(link); err != nil || f.Role != "entry" {
		t.Errorf("reading it back: %v", err)
	}
	if e, _ := os.ReadDir(d); len(e) != 2 {
		t.Errorf("files left behind: %v", e)
	}
	if err := (&File{}).Save(filepath.Join(d, "missing", "c.json")); err == nil {
		t.Error("saving into a missing directory succeeded")
	}
}
