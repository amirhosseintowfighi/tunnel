package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"time"
)

// On disk a configuration is three files, all with mode 0600:
//
//	config.json          everything but the secrets; "secret:<id>" stands for one
//	config.secrets.json  the secrets by id, sealed with AES-256-GCM
//	config.secrets.key   the key of that file
//
// So config.json can be shown or copied without giving anything away, and one
// leaked file is not enough. Whoever can read all three (root) has everything.
//
// Files up to v1.2.0 hold the secrets themselves. They are still read, and stay
// that way until Secure is called, so that an update can be rolled back.
const (
	SchemaSecrets = 2
	mark          = "secret:"
)

func secretsPath(path string) string { return strings.TrimSuffix(path, ".json") + ".secrets.json" }
func keyPath(path string) string     { return strings.TrimSuffix(path, ".json") + ".secrets.key" }

// Files lists everything a configuration at path consists of.
func Files(path string) []string { return []string{path, secretsPath(path), keyPath(path)} }

// real follows a symlinked config: a link is not replaced by a file.
func real(path string) string {
	if p, err := filepath.EvalSymlinks(path); err == nil {
		return p
	}
	return path
}

// Load reads a configuration and puts the secrets in.
func Load(path string) (*File, error) {
	path = real(path)
	f, err := load(path)
	if errors.Is(err, errMissing) { // it was being saved just now
		time.Sleep(200 * time.Millisecond)
		f, err = load(path)
	}
	if err == nil {
		learn(f)
	}
	return f, err
}

var errMissing = errors.New("a secret is missing")

func load(path string) (*File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f File
	if err = json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	if f.Schema > SchemaSecrets {
		return nil, fmt.Errorf("%s was written by a newer FastLane (schema %d)", path, f.Schema)
	}
	var store map[string]string
	each(&f, func(v *string) {
		id, ok := strings.CutPrefix(*v, mark)
		if !ok || err != nil {
			return
		}
		if store == nil {
			if store, err = readSecrets(path); err != nil {
				err = fmt.Errorf("the secrets of %s cannot be read: %w", path, err)
				return
			}
		}
		if s, ok := store[id]; ok {
			*v = s
		} else {
			err = fmt.Errorf("%w in %s", errMissing, secretsPath(path))
		}
	})
	if err != nil {
		return nil, err
	}
	f.Migrate()
	return &f, nil
}

// Save writes f. At every moment, also if this is cut short, the files on disk
// belong together: new secrets are added first, old ones removed last.
func (f *File) Save(path string) error {
	path = real(path)
	learn(f)
	if f.Schema < SchemaSecrets {
		b, err := json.MarshalIndent(f, "", "  ")
		if err != nil {
			return err
		}
		return writeFile(path, b)
	}
	unlock, err := lock(path)
	if err != nil {
		return err
	}
	defer unlock()
	key, err := readKey(path)
	if errors.Is(err, fs.ErrNotExist) {
		if _, e := os.Stat(secretsPath(path)); e == nil {
			// never start a new key over secrets that are still sealed
			if old, e := os.ReadFile(path); e == nil && strings.Contains(string(old), `"`+mark) {
				return fmt.Errorf("%s is missing; without it %s cannot be read", keyPath(path), secretsPath(path))
			}
			os.Remove(secretsPath(path))
		}
		key = make([]byte, 32)
		rand.Read(key)
		err = writeFile(keyPath(path), []byte(base64.StdEncoding.EncodeToString(key)+"\n"))
	}
	if err != nil {
		return err
	}
	old, err := readSecrets(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	b, err := json.Marshal(f)
	if err != nil {
		return err
	}
	var c File // a deep copy: f keeps its secrets
	if err := json.Unmarshal(b, &c); err != nil {
		return err
	}
	now := map[string]string{}
	each(&c, func(v *string) {
		if *v == "" {
			return
		}
		h := hmac.New(sha256.New, key)
		h.Write([]byte(*v))
		id := hex.EncodeToString(h.Sum(nil)[:12])
		now[id] = *v
		*v = mark + id
	})
	if b, err = json.MarshalIndent(c, "", "  "); err != nil {
		return err
	}
	both := maps.Clone(now)
	maps.Copy(both, old)
	if !maps.Equal(both, old) {
		if err := writeSecrets(path, key, both); err != nil {
			return err
		}
	}
	if err := writeFile(path, b); err != nil {
		return err
	}
	if !maps.Equal(both, now) {
		return writeSecrets(path, key, now)
	}
	return nil
}

// Secure moves the secrets of a configuration out of the main file.
func Secure(path string) error {
	f, err := Load(path)
	if err != nil || f.Schema >= SchemaSecrets {
		return err
	}
	f.Schema = SchemaSecrets
	return f.Save(path)
}

// Plain puts the secrets back in, for versions up to v1.2.0.
func Plain(path string) error {
	f, err := Load(path)
	if err != nil || f.Schema < SchemaSecrets {
		return err
	}
	f.Schema = 0
	if err := f.Save(path); err != nil {
		return err
	}
	path = real(path)
	os.Remove(secretsPath(path))
	return os.Remove(keyPath(path))
}

func readKey(path string) ([]byte, error) {
	b, err := os.ReadFile(keyPath(path))
	if err != nil {
		return nil, err
	}
	k, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(k) != 32 {
		return nil, fmt.Errorf("%s is damaged", keyPath(path))
	}
	return k, nil
}

type sealed struct {
	V     int    `json:"v"`
	Nonce []byte `json:"nonce"`
	Data  []byte `json:"data"`
}

func aead(key []byte) cipher.AEAD {
	b, _ := aes.NewCipher(key)
	g, _ := cipher.NewGCM(b)
	return g
}

var context = []byte("fastlane-secrets-1")

func readSecrets(path string) (map[string]string, error) {
	b, err := os.ReadFile(secretsPath(path))
	if err != nil {
		return nil, err
	}
	key, err := readKey(path)
	if err != nil {
		return nil, err
	}
	var s sealed
	if json.Unmarshal(b, &s) != nil || s.V != 1 || len(s.Nonce) != 12 {
		return nil, fmt.Errorf("%s is damaged", secretsPath(path))
	}
	p, err := aead(key).Open(nil, s.Nonce, s.Data, context)
	if err != nil {
		return nil, fmt.Errorf("%s does not fit %s", keyPath(path), secretsPath(path))
	}
	m := map[string]string{}
	return m, json.Unmarshal(p, &m)
}

func writeSecrets(path string, key []byte, m map[string]string) error {
	p, err := json.Marshal(m)
	if err != nil {
		return err
	}
	s := sealed{V: 1, Nonce: make([]byte, 12)}
	rand.Read(s.Nonce)
	s.Data = aead(key).Seal(nil, s.Nonce, p, context)
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return writeFile(secretsPath(path), b)
}

// lock keeps two processes (the service and a command) from saving at once.
func lock(path string) (func(), error) {
	d, err := os.Open(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(d.Fd()), syscall.LOCK_EX); err != nil {
		d.Close()
		return nil, err
	}
	return func() { d.Close() }, nil
}

// writeFile writes a new file and moves it over the old one: a crash or a full
// disk must never leave a config that is cut off.
func writeFile(path string, b []byte) error {
	t, err := os.CreateTemp(filepath.Dir(path), ".config-*") // mode 0600
	if err != nil {
		return err
	}
	_, err = t.Write(b)
	if err == nil {
		err = t.Sync()
	}
	if e := t.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(t.Name(), path)
	}
	if err != nil {
		os.Remove(t.Name())
	}
	return err
}

// Complete makes sure that f holds its secrets and not references to them.
func (f *File) Complete() (err error) {
	each(f, func(v *string) {
		if strings.HasPrefix(*v, mark) {
			err = errors.New("this is a config.json without its secrets, not a backup")
		}
	})
	return
}

// each calls fn for every field of f that is tagged as a secret.
func each(f *File, fn func(v *string)) { walk(reflect.ValueOf(f), fn) }

func walk(v reflect.Value, fn func(*string)) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			walk(v.Elem(), fn)
		}
	case reflect.Slice:
		if k := v.Type().Elem().Kind(); k == reflect.Struct || k == reflect.Pointer {
			for i := range v.Len() {
				walk(v.Index(i), fn)
			}
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).Tag.Get("secret") != "" {
				fn(v.Field(i).Addr().Interface().(*string))
			} else {
				walk(v.Field(i), fn)
			}
		}
	}
}
