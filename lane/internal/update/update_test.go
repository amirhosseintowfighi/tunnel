package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tgz(t *testing.T, files map[string]string) []byte {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for name, body := range files {
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg})
		tw.Write([]byte(body))
	}
	tw.Close()
	zw.Close()
	return buf.Bytes()
}

func serve(t *testing.T, ver string, archive []byte, sum string) {
	old := releasePub // signatures have their own test
	releasePub = ""
	t.Cleanup(func() { releasePub = old })
	mux := http.NewServeMux()
	mux.HandleFunc("/"+ver+"/SHA256SUMS", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s  %s\n", sum, Asset(ver))
	})
	mux.HandleFunc("/"+ver+"/"+Asset(ver), func(w http.ResponseWriter, r *http.Request) { w.Write(archive) })
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	Base = ts.URL
}

func TestFetchCheckSwapUndo(t *testing.T) {
	const ver = "v9.9.9"
	a := tgz(t, map[string]string{"fastlane": "#!/bin/sh\necho fastlane " + ver + "\n", "lib/khaymali": "new-lib"})
	serve(t, ver, a, fmt.Sprintf("%x", sha256.Sum256(a)))
	logf := func(string, ...any) {}

	dir, err := Fetch(context.Background(), http.DefaultClient, ver, logf)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := Check(dir, ver); err != nil {
		t.Fatal(err)
	}
	if err := Check(dir, "v1.0.0"); err == nil {
		t.Fatal("wrong version accepted")
	}

	root := t.TempDir()
	bin, lib := filepath.Join(root, "fastlane"), filepath.Join(root, "lib")
	os.WriteFile(bin, []byte("old-bin"), 0o755)
	os.MkdirAll(lib, 0o755)
	os.WriteFile(filepath.Join(lib, "khaymali"), []byte("old-lib"), 0o755)
	undo, err := Swap(dir, bin, lib)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(bin); !strings.Contains(string(b), ver) {
		t.Fatal("binary not replaced")
	}
	if b, _ := os.ReadFile(bin + ".prev"); string(b) != "old-bin" {
		t.Fatal("old binary not kept")
	}
	if b, _ := os.ReadFile(filepath.Join(lib, "khaymali")); string(b) != "new-lib" {
		t.Fatal("lib not replaced")
	}
	if err := undo(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(bin); string(b) != "old-bin" {
		t.Fatal("undo did not restore the binary")
	}
	if b, _ := os.ReadFile(filepath.Join(lib, "khaymali")); string(b) != "old-lib" {
		t.Fatal("undo did not restore lib")
	}
}

func TestChecksumMismatchAndBadPaths(t *testing.T) {
	const ver = "v9.9.8"
	a := tgz(t, map[string]string{"fastlane": "x"})
	serve(t, ver, a, strings.Repeat("0", 64))
	if _, err := Fetch(context.Background(), http.DefaultClient, ver, func(string, ...any) {}); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("mismatch not caught: %v", err)
	}
	bad := tgz(t, map[string]string{"../../etc/evil": "x"})
	serve(t, ver, bad, fmt.Sprintf("%x", sha256.Sum256(bad)))
	if _, err := Fetch(context.Background(), http.DefaultClient, ver, func(string, ...any) {}); err == nil || !strings.Contains(err.Error(), "bad path") {
		t.Fatalf("path escape not caught: %v", err)
	}
	if _, err := Sum([]byte("abc  other.tar.gz\n"), "x.tar.gz"); err == nil {
		t.Fatal("missing entry not caught")
	}
}

// An update that fails half way (a full disk) must leave the old files.
func TestSwapFailureKeepsTheOldRelease(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(dir, "lib"), 0o755)
	os.WriteFile(filepath.Join(dir, "fastlane"), []byte("new"), 0o755)
	os.WriteFile(filepath.Join(dir, "lib", "khaymali"), []byte("new-lib"), 0o755)
	lib := filepath.Join(root, "lib")
	os.MkdirAll(lib, 0o755)
	os.WriteFile(filepath.Join(lib, "khaymali"), []byte("old-lib"), 0o755)
	bin := filepath.Join(root, "fastlane")
	os.WriteFile(bin, []byte("old"), 0o755)
	os.MkdirAll(filepath.Join(bin+".prev", "x"), 0o755) // makes replacing the program fail
	if _, err := Swap(dir, bin, lib); err == nil {
		t.Fatal("the swap should have failed")
	}
	for p, want := range map[string]string{bin: "old", filepath.Join(lib, "khaymali"): "old-lib"} {
		if b, _ := os.ReadFile(p); string(b) != want {
			t.Errorf("%s holds %q, want %q", p, b, want)
		}
	}
}

func TestCheckPrev(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "fastlane")
	p := bin + ".prev"
	for _, c := range []struct{ name, body, want string }{
		{"good", "#!/bin/sh\necho fastlane v1.2.0\n", ""}, {"empty", "", "not a program"},
		{"cut off", "\x7fELF\x02\x01", "does not run"}, {"fails", "#!/bin/sh\necho fastlane v1.2.0; exit 1\n", "does not run"},
		{"something else", "#!/bin/sh\necho hello\n", "does not run"},
	} {
		os.WriteFile(p, []byte(c.body), 0o755)
		v, err := CheckPrev(bin)
		if c.want == "" && (err != nil || v != "v1.2.0") || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: %q %v", c.name, v, err)
		}
	}
	os.Remove(p)
	if _, err := CheckPrev(bin); err == nil {
		t.Error("nothing kept")
	}
	os.Symlink("/bin/true", p)
	if _, err := CheckPrev(bin); err == nil || !strings.Contains(err.Error(), "not a program") {
		t.Errorf("symlink: %v", err)
	}
}
