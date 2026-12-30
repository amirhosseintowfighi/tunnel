// Package backup reads and writes the backup of a server's configuration. It
// holds every key and password, so it is encrypted with a password
// (AES-256-GCM, key from scrypt).
package backup

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"lane/internal/config"
	"time"

	"golang.org/x/crypto/scrypt"
)

// MinPass is the shortest backup password.
const MinPass = 8

type document struct {
	Backup  int         `json:"fastlane_backup"`
	Created int64       `json:"created"`
	Version string      `json:"version"`
	Config  config.File `json:"config"`
}

// Plain is the backup of f before it is encrypted.
func Plain(f config.File, version string) []byte {
	b, _ := json.MarshalIndent(document{1, time.Now().Unix(), version, f}, "", " ")
	return b
}

// Open reads a backup, encrypted or not, and brings its config up to date.
// schema is how the server that restores it keeps its secrets.
func Open(raw []byte, pass string, schema int) (*config.File, error) {
	if IsEncrypted(raw) {
		var err error
		if raw, err = Decrypt(raw, pass); err != nil {
			return nil, err
		}
	}
	var d document
	if json.Unmarshal(raw, &d) != nil || d.Backup != 1 {
		return nil, errors.New("not a FastLane backup file")
	}
	f := &d.Config
	if f.Role != "entry" && f.Role != "exit" || f.Role == "entry" && f.Client == nil || f.Role == "exit" && f.Server == nil {
		return nil, errors.New("the backup holds no complete configuration")
	}
	f.Migrate()
	f.Schema = schema
	if err := f.Complete(); err != nil {
		return nil, err
	}
	return f, nil
}

type sealed struct {
	Enc   int    `json:"fastlane_backup_enc"`
	KDF   string `json:"kdf"`
	N     int    `json:"n"`
	R     int    `json:"r"`
	P     int    `json:"p"`
	Salt  []byte `json:"salt"`
	Nonce []byte `json:"nonce"`
	Data  []byte `json:"data"`
}

// Encrypt protects a backup with a password.
func Encrypt(plain []byte, pass string) ([]byte, error) {
	e := sealed{Enc: 1, KDF: "scrypt", N: 1 << 15, R: 8, P: 1, Salt: make([]byte, 16), Nonce: make([]byte, 12)}
	rand.Read(e.Salt)
	rand.Read(e.Nonce)
	key, err := scrypt.Key([]byte(pass), e.Salt, e.N, e.R, e.P, 32)
	if err != nil {
		return nil, err
	}
	blk, _ := aes.NewCipher(key)
	g, _ := cipher.NewGCM(blk)
	e.Data = g.Seal(nil, e.Nonce, plain, []byte("fastlane-backup-1"))
	return json.MarshalIndent(e, "", " ")
}

// Decrypt opens what Encrypt made.
func Decrypt(b []byte, pass string) ([]byte, error) {
	var e sealed
	if json.Unmarshal(b, &e) != nil || e.Enc != 1 || e.KDF != "scrypt" {
		return nil, errors.New("not an encrypted FastLane backup")
	}
	if e.N < 1<<10 || e.N > 1<<20 || e.R < 1 || e.R > 32 || e.P < 1 || e.P > 4 || e.N*e.R > 1<<20 || // 128 MB
		len(e.Nonce) != 12 {
		return nil, errors.New("bad backup header")
	}
	key, err := scrypt.Key([]byte(pass), e.Salt, e.N, e.R, e.P, 32)
	if err != nil {
		return nil, err
	}
	blk, _ := aes.NewCipher(key)
	g, _ := cipher.NewGCM(blk)
	plain, err := g.Open(nil, e.Nonce, e.Data, []byte("fastlane-backup-1"))
	if err != nil {
		return nil, errors.New("wrong backup password")
	}
	return plain, nil
}

// IsEncrypted tells an encrypted backup from a plain one.
func IsEncrypted(b []byte) bool {
	return bytes.Contains(b[:min(len(b), 200)], []byte(`"fastlane_backup_enc"`))
}
