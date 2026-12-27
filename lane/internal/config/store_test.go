package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// full sets every string in a configuration to something recognisable.
func full() *File {
	f := New("entry")
	n := 0
	var fill func(v reflect.Value, secret bool)
	fill = func(v reflect.Value, secret bool) {
		switch v.Kind() {
		case reflect.String:
			n++
			s := "public-"
			if secret {
				s = "TOPSECRET-"
			}
			v.SetString(s + strings.Repeat("x", n%5) + string(rune('a'+n%26)) + string(rune('a'+n/26)))
		case reflect.Pointer:
			v.Set(reflect.New(v.Type().Elem()))
			fill(v.Elem(), secret)
		case reflect.Slice:
			v.Set(reflect.MakeSlice(v.Type(), 2, 2))
			fill(v.Index(0), secret)
			fill(v.Index(1), secret)
		case reflect.Struct:
			for i := range v.NumField() {
				fill(v.Field(i), v.Type().Field(i).Tag.Get("secret") != "")
			}
		}
	}
	fill(reflect.ValueOf(f).Elem().FieldByName("Client"), false)
	fill(reflect.ValueOf(f).Elem().FieldByName("Server"), false)
	for i := range f.Client.Exits {
		f.Client.Exits[i].Approved = nil // one filled in for no carrier says nothing
	}
	f.Server.Approved = nil
	return f
}

func TestSecretsAreNotInTheConfig(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	f := full()
	if err := f.Save(p); err != nil {
		t.Fatal(err)
	}
	for _, x := range Files(p) {
		b, err := os.ReadFile(x)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(b, []byte("TOPSECRET")) {
			t.Errorf("%s holds a secret in the clear", x)
		}
		if st, _ := os.Stat(x); st.Mode().Perm() != 0o600 {
			t.Errorf("%s: mode %v", x, st.Mode())
		}
	}
	g, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if a, b := js(f), js(g); a != b {
		t.Fatalf("changed on the way:\n%s\n%s", a, b)
	}
	// a secret that is no longer used goes away; the rest stays readable
	g.Client.Panel.TOTP = "TOPSECRET-new-one"
	if err := g.Save(p); err != nil {
		t.Fatal(err)
	}
	m, _ := readSecrets(p)
	for _, v := range m {
		if v == f.Client.Panel.TOTP {
			t.Error("the old secret is still stored")
		}
	}
	if h, err := Load(p); err != nil || js(h) != js(g) {
		t.Fatal(err)
	}
}

func js(f *File) string { b, _ := json.Marshal(f); return string(b) }

// Names that sound like a secret must carry the tag.
func TestSecretFieldsAreTagged(t *testing.T) {
	seen := map[reflect.Type]bool{}
	var look func(reflect.Type)
	look = func(ty reflect.Type) {
		for ty.Kind() == reflect.Pointer || ty.Kind() == reflect.Slice {
			ty = ty.Elem()
		}
		if ty.Kind() != reflect.Struct || seen[ty] {
			return
		}
		seen[ty] = true
		for i := range ty.NumField() {
			f := ty.Field(i)
			n := strings.ToLower(f.Name)
			for _, w := range []string{"secret", "token", "pass", "priv", "keypem", "totp", "lwkey", "hostkey", "sshkey"} {
				if f.Type.Kind() == reflect.String && strings.Contains(n, w) && !strings.HasSuffix(n, "hash") && f.Tag.Get("secret") == "" {
					t.Errorf("%s.%s is not tagged", ty, f.Name)
				}
			}
			look(f.Type)
		}
	}
	look(reflect.TypeOf(File{}))
}

func TestOldConfigStaysUntilSecured(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	f := full()
	f.Schema = 0
	f.Save(p)
	if b, _ := os.ReadFile(p); !bytes.Contains(b, []byte("TOPSECRET")) {
		t.Fatal("an old config must stay readable for the old version")
	}
	if err := Secure(p); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); bytes.Contains(b, []byte("TOPSECRET")) {
		t.Fatal("not secured")
	}
	if err := Plain(p); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	var g File // as v1.2.0 reads it
	if json.Unmarshal(b, &g) != nil || js(&g) != js(f) {
		t.Fatal("not the same after Secure and Plain")
	}
	if _, err := os.Stat(keyPath(p)); err == nil {
		t.Fatal("key left behind")
	}
}

func TestLostKeyIsNotOverwritten(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	f := full()
	f.Save(p)
	os.Rename(keyPath(p), keyPath(p)+".moved")
	if _, err := Load(p); err == nil || !strings.Contains(err.Error(), "secrets.key") {
		t.Fatal(err)
	}
	if err := f.Save(p); err == nil {
		t.Fatal("saved over secrets that can no longer be read")
	}
	os.Rename(keyPath(p)+".moved", keyPath(p))
	if _, err := Load(p); err != nil {
		t.Fatal(err)
	}
}

func TestRedact(t *testing.T) {
	learn(&File{Client: &Client{Panel: &Panel{TOTP: "ABCDEFGH23456789", KeyPEM: "-----BEGIN X-----\nMHcCAQEEIabcdefg\n-----END X-----\n"}}})
	var b bytes.Buffer
	RedactWriter(&b).Write([]byte("code ABCDEFGH23456789, key MHcCAQEEIabcdefg, -----BEGIN X-----"))
	if b.String() != "code ***, key ***, -----BEGIN X-----" {
		t.Fatal(b.String())
	}
}
