package update

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"strings"
)

// releasePub is the public half of the key that signs releases (ECDSA P-256,
// PEM). The private half never touches the repository. While the file holds no
// key, releases are checked against SHA256SUMS only.
//
//go:embed release.pub
var releasePub string

// Signed says whether this build knows the release key, and so refuses
// releases without its signature.
func Signed() bool { return strings.Contains(releasePub, "BEGIN PUBLIC KEY") }

// Key is the public key of the releases (PEM), or empty.
func Key() string {
	if !Signed() {
		return ""
	}
	return releasePub
}

// Verify checks the signature of a SHA256SUMS file: base64 of an ASN.1 ECDSA
// signature over its SHA-256, as "cosign sign-blob" and "openssl dgst -sign" make.
func Verify(sums, sig []byte) error {
	p, _ := pem.Decode([]byte(releasePub))
	if p == nil {
		return errors.New("no release key in this build")
	}
	k, err := x509.ParsePKIXPublicKey(p.Bytes)
	if err != nil {
		return err
	}
	pub, ok := k.(*ecdsa.PublicKey)
	if !ok {
		return errors.New("the release key is not an ECDSA key")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(string(sig)), ""))
	if err != nil {
		return errors.New("SHA256SUMS.sig is damaged")
	}
	h := sha256.Sum256(sums)
	if !ecdsa.VerifyASN1(pub, h[:], raw) {
		return errors.New("SHA256SUMS is not signed by the FastLane release key: refusing to install")
	}
	return nil
}
