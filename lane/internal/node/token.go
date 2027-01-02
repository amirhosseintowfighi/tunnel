package node

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"strconv"
	"strings"
	"time"
)

// Token lets one server join, once and for a short time. It also holds the
// center's certificate, so the server knows whom it talks to from the first
// connection on.
type Token struct {
	Addrs  []string `json:"a"` // host:port
	SNI    string   `json:"s"`
	Cert   []byte   `json:"c"` // DER
	Name   string   `json:"n"` // of the server at the center
	Secret string   `json:"k"`
	Until  int64    `json:"u"`
	Want   []string `json:"w,omitempty"` // groups the center asks for
}

const tokenHead = "FLN1:"

func (t Token) String() string {
	b, _ := json.Marshal(t)
	return tokenHead + base64.RawURLEncoding.EncodeToString(b)
}

// ReadToken checks a token that somebody pasted.
func ReadToken(s string) (t Token, err error) {
	bad := errors.New("this is not a join token: it starts with FLN1:")
	s, ok := strings.CutPrefix(strings.Join(strings.Fields(s), ""), tokenHead)
	if !ok || len(s) > 16<<10 {
		return t, bad
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || json.Unmarshal(b, &t) != nil {
		return t, bad
	}
	if _, err := x509.ParseCertificate(t.Cert); err != nil || !hostRe.MatchString(t.SNI) || len(t.Secret) < 32 || len(t.Secret) > 128 || name(t.Name) != nil {
		return t, bad
	}
	for _, g := range t.Want {
		if Explain(g) == "" {
			return t, bad
		}
	}
	return t, CheckAddrs(t.Addrs)
}

// CheckAddrs checks where a center says it is.
func CheckAddrs(l []string) error {
	if len(l) == 0 || len(l) > 8 {
		return errors.New("1 to 8 addresses of the panel are needed")
	}
	for _, a := range l {
		h, p, err := net.SplitHostPort(a)
		n, _ := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 || net.ParseIP(h) == nil && !hostRe.MatchString(h) {
			return errors.New("an address looks like 192.0.2.1:2244 or panel.example.com:2244")
		}
	}
	return nil
}

// NewCert makes a key and a certificate that vouches for itself. It is never
// renewed by date: whoever trusts it trusts exactly this one.
func NewCert(host string) (certPEM, keyPEM string, err error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", "", err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return "", "", err
	}
	t := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: host}, DNSNames: []string{host},
		// the clock of a new server may be wrong
		NotBefore: time.Now().AddDate(-2, 0, 0), NotAfter: time.Now().AddDate(40, 0, 0),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, t, t, &k.PublicKey, k)
	if err != nil {
		return "", "", err
	}
	kb, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		return "", "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: kb})), nil
}

// NewName is a name for the center's TLS that says nothing. Nobody looks it up.
func NewName() string { return random(5) + ".net" }

func random(n int) string { b := make([]byte, n); rand.Read(b); return hex.EncodeToString(b) }

// Pin is how a certificate is remembered.
func Pin(der []byte) string { h := sha256.Sum256(der); return hex.EncodeToString(h[:]) }

func hash(secret string) string { return Pin([]byte("fastlane node\x00" + secret)) }

func derOf(certPEM string) []byte {
	b, _ := pem.Decode([]byte(certPEM))
	if b == nil {
		return nil
	}
	return b.Bytes
}

// clientTLS trusts one certificate and nothing else.
func clientTLS(sni string, center []byte, own tls.Certificate) (*tls.Config, error) {
	crt, err := x509.ParseCertificate(center)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	pool.AddCert(crt)
	return &tls.Config{RootCAs: pool, ServerName: sni, Certificates: []tls.Certificate{own}, MinVersion: tls.VersionTLS13}, nil
}
