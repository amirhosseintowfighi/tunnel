package update

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSignedRelease(t *testing.T) {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
	old := releasePub
	t.Cleanup(func() { releasePub = old })
	releasePub = string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))

	const ver = "v9.9.7"
	d := t.TempDir()
	file := filepath.Join(d, Asset(ver))
	a := tgz(t, map[string]string{"fastlane": "x", "LICENSES/LICENSE": "new"})
	os.WriteFile(file, a, 0o644)
	sums := []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(a), Asset(ver)))
	os.WriteFile(filepath.Join(d, "SHA256SUMS"), sums, 0o644)
	nolog := func(string, ...any) {}

	if _, _, err := Open(file, nolog); err == nil || !strings.Contains(err.Error(), "no signature") {
		t.Fatalf("unsigned: %v", err)
	}
	h := sha256.Sum256(sums)
	sig, _ := ecdsa.SignASN1(rand.Reader, k, h[:])
	put := func(s []byte) {
		os.WriteFile(filepath.Join(d, "SHA256SUMS.sig"), []byte(base64.StdEncoding.EncodeToString(s)+"\n"), 0o644)
	}
	put(sig)
	dir, v, err := Open(file, nolog)
	if err != nil || v != ver {
		t.Fatal(v, err)
	}
	defer os.RemoveAll(dir)
	doc := t.TempDir()
	os.MkdirAll(filepath.Join(doc, "LICENSES"), 0o755)
	os.WriteFile(filepath.Join(doc, "LICENSES", "GONE"), nil, 0o644)
	if err := Docs(dir, doc); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(doc, "LICENSES", "LICENSE")); string(b) != "new" {
		t.Fatal("licences not refreshed")
	}
	if _, err := os.Stat(filepath.Join(doc, "LICENSES", "GONE")); err == nil {
		t.Fatal("old licence left")
	}

	other, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	bad, _ := ecdsa.SignASN1(rand.Reader, other, h[:])
	put(bad)
	if _, _, err := Open(file, nolog); err == nil || !strings.Contains(err.Error(), "not signed by") {
		t.Fatalf("signed by another key: %v", err)
	}
	put(sig)
	os.WriteFile(filepath.Join(d, "SHA256SUMS"), append(sums, '\n'), 0o644)
	if _, _, err := Open(file, nolog); err == nil {
		t.Fatal("changed SHA256SUMS accepted")
	}
}

// Mirror takes nothing that is not signed, and asks for nothing twice.
func TestMirror(t *testing.T) {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
	old, oldBase := releasePub, Base
	t.Cleanup(func() { releasePub, Base = old, oldBase })
	releasePub = string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
	const ver = "v9.9.6"
	name := AssetFor(ver, "arm64")
	files := map[string][]byte{name: []byte("archive"), "install.sh": []byte("script")}
	sums := fmt.Sprintf("%x  %s\n%x  install.sh\n", sha256.Sum256(files[name]), name, sha256.Sum256(files["install.sh"]))
	h := sha256.Sum256([]byte(sums))
	sig, _ := ecdsa.SignASN1(rand.Reader, k, h[:])
	files["SHA256SUMS"], files["SHA256SUMS.sig"] = []byte(sums), []byte(base64.StdEncoding.EncodeToString(sig))
	asked, broken := 0, ""
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		n := filepath.Base(r.URL.Path)
		if n == broken {
			w.Write([]byte("something else"))
			return
		}
		w.Write(files[n])
	}))
	defer ts.Close()
	Base = ts.URL
	for n := range files {
		broken = n
		if _, err := Mirror(t.Context(), ts.Client(), ver, "arm64", t.TempDir()); err == nil {
			t.Errorf("took a wrong %s", n)
		}
	}
	broken = ""
	d := filepath.Join(t.TempDir(), ver)
	for want := range 2 {
		asked = 0
		names, err := Mirror(t.Context(), ts.Client(), ver, "arm64", d)
		if err != nil || len(names) != 4 || names[3] != name || asked != 4*(1-want) {
			t.Fatalf("%v %v, %d requests", names, err, asked)
		}
	}
	os.WriteFile(filepath.Join(d, name), []byte("changed"), 0o600)
	if _, err := Mirror(t.Context(), ts.Client(), ver, "arm64", d); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(d, name)); string(b) != "archive" {
		t.Fatalf("%q", b)
	}
}
