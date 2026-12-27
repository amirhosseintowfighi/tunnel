package unpack

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tgz(hs ...*tar.Header) []byte {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	w := tar.NewWriter(z)
	for _, h := range hs {
		w.WriteHeader(h)
		io.CopyN(w, zeros{}, h.Size)
	}
	w.Close()
	z.Close()
	return b.Bytes()
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) { clear(p); return len(p), nil }

func reg(n string, size int64) *tar.Header {
	return &tar.Header{Name: n, Mode: 0o4755, Size: size, Typeflag: tar.TypeReg}
}

func TestTarRefusesWhatAReleaseNeverHolds(t *testing.T) {
	small = 1 << 16 // 13 MB, to be quick
	t.Cleanup(func() { small = 1 << 20 })
	discard := func(_ string, _ os.FileMode, r io.Reader) error { _, err := io.Copy(io.Discard, r); return err }
	for want, a := range map[string][]byte{
		"bad path":           tgz(reg("../x", 1)),
		"bad path in":        tgz(reg("a/../../x", 1)),
		"bad path in arch":   tgz(reg("/etc/x", 1)),
		"twice":              tgz(reg("a", 1), reg("./a", 1)),
		"not a regular":      tgz(&tar.Header{Name: "l", Linkname: "/etc", Typeflag: tar.TypeSymlink}, reg("l/x", 1)),
		"not a regular file": tgz(&tar.Header{Name: "l", Linkname: "/etc/passwd", Typeflag: tar.TypeLink}),
		"more data":          tgz(reg("bomb", 15<<20)),
		"more data than":     tgz(reg("a", 8<<20), reg("b", 8<<20)),
	} {
		if err := TarGz(a, discard); err == nil || !strings.Contains(err.Error(), strings.Fields(want)[0]) {
			t.Errorf("%s: %v", want, err)
		}
	}
	// the limits hold for members nobody reads, too
	if err := TarGz(tgz(reg("a", 10<<20), reg("b", 10<<20)), func(string, os.FileMode, io.Reader) error { return nil }); err == nil {
		t.Error("skipped data is not limited")
	}
}

func TestTo(t *testing.T) {
	d := t.TempDir()
	if err := TarGz(tgz(&tar.Header{Name: "lib/", Typeflag: tar.TypeDir, Mode: 0o755}, reg("lib/a", 10), reg("b", 3)), To(d)); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(filepath.Join(d, "lib", "a"))
	if err != nil || st.Size() != 10 || st.Mode() != 0o755 {
		t.Fatal(st, err)
	}
}

func TestZip(t *testing.T) {
	mk := func(names ...string) []byte {
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		for _, n := range names {
			h := &zip.FileHeader{Name: n}
			h.SetMode(0o755)
			if n == "link" {
				h.SetMode(os.ModeSymlink | 0o777)
			}
			f, _ := w.CreateHeader(h)
			f.Write([]byte("hello"))
		}
		w.Close()
		return b.Bytes()
	}
	got := ""
	if err := Zip(mk("a", "b"), func(n string, _ os.FileMode, r io.Reader) error {
		b, _ := io.ReadAll(r)
		got += n + string(b)
		return nil
	}); err != nil || got != "ahellobhello" {
		t.Fatal(got, err)
	}
	enc := mk("a")
	i := bytes.Index(enc, []byte("PK\x01\x02"))
	enc[i+8] |= 1
	for _, a := range [][]byte{mk("a", "a"), mk("../a"), mk("link"), mk(`a\b`), enc} {
		if err := Zip(a, func(string, os.FileMode, io.Reader) error { return nil }); err == nil {
			t.Error("accepted")
		}
	}
}
