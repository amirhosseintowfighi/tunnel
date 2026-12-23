// Package xray runs Xray-core as an obfuscating transport for the FastLane
// tunnel: VLESS over Reality, so the traffic between the two servers looks
// like an ordinary HTTPS visit to a real, unrelated site (the SNI). FastLane's
// own packets ride a plain TCP connection that Xray carries end to end:
//
//	entry FastLane -> 127.0.0.1 (Xray dokodemo inbound) == VLESS/Reality ==>
//	exit Xray (VLESS inbound) -> 127.0.0.1 (FastLane TCP listener) -> TUN
//
// FastLane still encrypts and frames its own packets, so Xray is a camouflage
// carrier, not the security boundary. Xray-core is fetched on demand and
// checked against a pinned SHA-256 (see internal/update), never bundled.
package xray

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// uuidV4 returns a random RFC-4122 version-4 UUID string.
func uuidV4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// Keys is one Reality identity shared between the two servers.
type Keys struct {
	UUID       string // VLESS user id
	PrivateKey string // Reality private key (base64 raw url), exit only
	PublicKey  string // Reality public key (base64 raw url), in the invite
	ShortID    string // Reality short id (hex)
	SNI        string // the borrowed site, e.g. www.microsoft.com
}

// GenKeys makes a fresh Reality identity for the given disguise SNI.
func GenKeys(sni string) (Keys, error) {
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return Keys{}, err
	}
	sid := make([]byte, 8)
	if _, err := rand.Read(sid); err != nil {
		return Keys{}, err
	}
	if sni == "" {
		sni = "www.microsoft.com"
	}
	id, err := uuidV4()
	if err != nil {
		return Keys{}, err
	}
	return Keys{
		UUID:       id,
		PrivateKey: base64.RawURLEncoding.EncodeToString(priv.Bytes()),
		PublicKey:  base64.RawURLEncoding.EncodeToString(priv.PublicKey().Bytes()),
		ShortID:    hex.EncodeToString(sid),
		SNI:        sni,
	}, nil
}

// ServerConfig returns the exit's Xray config: a VLESS/Reality inbound on
// listenPort whose traffic is handed to FastLane's TCP listener at
// flAddr:flPort (a loopback address).
func ServerConfig(k Keys, bind string, listenPort int, flAddr string, flPort int) string {
	return fmt.Sprintf(`{
  "log": {"loglevel": "warning"},
  "inbounds": [{
    "listen": %q,
    "port": %d,
    "protocol": "vless",
    "settings": {"clients": [{"id": %q, "flow": ""}], "decryption": "none"},
    "streamSettings": {
      "network": "tcp",
      "security": "reality",
      "realitySettings": {
        "show": false,
        "dest": %q,
        "serverNames": [%q],
        "privateKey": %q,
        "shortIds": [%q]
      }
    },
    "sniffing": {"enabled": false}
  }],
  "outbounds": [{
    "protocol": "freedom",
    "settings": {
      "redirect": "%s:%d",
      "finalRules": [{"action": "allow", "ip": ["127.0.0.0/8"]}]
    }
  }]
}`, bind, listenPort, k.UUID, k.SNI+":443", k.SNI, k.PrivateKey, k.ShortID, flAddr, flPort)
}

// ClientConfig returns the entry's Xray config: a dokodemo inbound on
// localAddr:localPort (loopback) that FastLane dials, routed out over VLESS/Reality to
// the exit. The exit's freedom outbound redirects to its FastLane listener, so
// the dokodemo target is a placeholder the redirect overrides.
func ClientConfig(k Keys, exitHost string, exitPort int, localAddr string, localPort int) string {
	return fmt.Sprintf(`{
  "log": {"loglevel": "warning"},
  "inbounds": [{
    "listen": %q,
    "port": %d,
    "protocol": "dokodemo-door",
    "settings": {"address": "127.0.0.1", "port": 1, "network": "tcp"},
    "sniffing": {"enabled": false}
  }],
  "outbounds": [{
    "protocol": "vless",
    "settings": {"vnext": [{"address": %q, "port": %d, "users": [{"id": %q, "encryption": "none", "flow": ""}]}]},
    "streamSettings": {
      "network": "tcp",
      "security": "reality",
      "realitySettings": {
        "serverName": %q,
        "fingerprint": "chrome",
        "publicKey": %q,
        "shortId": %q
      }
    }
  }]
}`, localAddr, localPort, exitHost, exitPort, k.UUID, k.SNI, k.PublicKey, k.ShortID)
}
