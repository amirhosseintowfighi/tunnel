package panel

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"

	"lane/internal/config"
)

// API tokens and recovery codes are random, so a fast hash is enough. It is
// keyed with the panel's pepper, which is stored with the secrets: a leaked
// config.json is no use for checking guesses against it.

const hashV2 = "h2:"

func hashV1(t string) string { h := sha256.Sum256([]byte(t)); return hex.EncodeToString(h[:]) }

func peppered(pepper, t string) string {
	m := hmac.New(sha256.New, []byte(pepper))
	m.Write([]byte(t))
	return hashV2 + hex.EncodeToString(m.Sum(nil))
}

// newHash hashes t for storage in p.
func newHash(p *config.Panel, t string) string {
	if p.Pepper == "" {
		b := make([]byte, 32)
		rand.Read(b)
		p.Pepper = hex.EncodeToString(b)
	}
	return peppered(p.Pepper, t)
}

// hashOf says whether stored is the hash of t; up to v1.2.0 it was a bare sha256.
func hashOf(stored, pepper, t string) bool {
	h := hashV1(t)
	if strings.HasPrefix(stored, hashV2) {
		if pepper == "" {
			return false
		}
		h = peppered(pepper, t)
	}
	return subtle.ConstantTimeCompare([]byte(stored), []byte(h)) == 1
}
