package addon

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestOnlyCheckedPrograms(t *testing.T) {
	self, err := os.ReadFile("/proc/self/exe") // a real program for this CPU
	if err != nil {
		t.Skip(err)
	}
	pack := func(b []byte) []byte {
		var buf bytes.Buffer
		z := gzip.NewWriter(&buf)
		w := tar.NewWriter(z)
		w.WriteHeader(&tar.Header{Name: "dir/prog", Mode: 0o755, Size: int64(len(b)), Typeflag: tar.TypeReg})
		w.Write(b)
		w.Close()
		z.Close()
		return buf.Bytes()
	}
	p := Program{Bin: "prog", Extract: "tar.gz"}
	dst := filepath.Join(t.TempDir(), "prog")
	a := pack(self)
	if err := put(p, a, sha256hex(a), dst); err != nil {
		t.Fatal(err)
	}
	if arch, whole := verifyInstalled(dst); !whole || arch != sha256hex(a) {
		t.Fatal("not recognised after installing")
	}
	os.WriteFile(dst, append(self, 0), 0o755)
	if _, whole := verifyInstalled(dst); whole {
		t.Fatal("a changed program passes")
	}
	os.Remove(dst + ".sum")
	if _, whole := verifyInstalled(dst); whole {
		t.Fatal("a program nobody checked passes")
	}
	wrong := bytes.Clone(self)
	wrong[18] ^= 0xff // e_machine
	for _, b := range [][]byte{[]byte("#!/bin/sh\n"), wrong} {
		if err := put(p, pack(b), "", dst); err == nil {
			t.Error("installed something that is no program for " + runtime.GOARCH)
		}
	}
	f := filepath.Join(t.TempDir(), "x.tar.gz")
	os.WriteFile(f, a, 0o644)
	if _, err := InstallFile(f); err == nil || !strings.Contains(err.Error(), "none of the downloads") {
		t.Fatal(err)
	}
}
