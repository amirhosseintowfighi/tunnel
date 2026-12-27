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
