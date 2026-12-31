package xray

import (
	"fmt"
	"strings"
)

// In the reversed direction the entry is the Reality server and the exit its
// client. The exit registers itself there (VLESS reverse proxy) and the entry
// sends its FastLane connections back through that registration:
//
//	entry FastLane -> 127.0.0.1 (dokodemo) -> [the exit's connection] ->
//	exit Xray -> 127.0.0.1 (FastLane TCP listener) -> TUN
//
// Xray refuses ordinary proxy requests of a user that is there for the reverse
// proxy, and nothing but the dokodemo inbound has a route on the entry: what
// else might come in ends in the blackhole.

// ReverseEntryConfig is the entry's: Reality on addr:door, the hand-off on
// addr:local.
func ReverseEntryConfig(k Keys, addr string, door, local int) string {
	return fmt.Sprintf(`{
  "log": {"loglevel": "warning"},
  "inbounds": [{
    "tag": "door",
    "listen": %[1]q,
    "port": %[2]d,
    "protocol": "vless",
    "settings": {"clients": [{"id": %[4]q, "flow": "", "reverse": {"tag": "exit"}}], "decryption": "none"},
    "streamSettings": {
      "network": "tcp",
      "security": "reality",
      "realitySettings": {
        "show": false,
        "dest": %[5]q,
        "serverNames": [%[6]q],
        "privateKey": %[7]q,
        "shortIds": [%[8]q]
      }
    },
    "sniffing": {"enabled": false}
  }, {
    "tag": "local",
    "listen": %[1]q,
    "port": %[3]d,
    "protocol": "dokodemo-door",
    "settings": {"address": "127.0.0.1", "port": 1, "network": "tcp"},
    "sniffing": {"enabled": false}
  }],
  "outbounds": [{"tag": "none", "protocol": "blackhole"}],
  "routing": {"rules": [{"inboundTag": ["local"], "outboundTag": "exit"}]}
}`, addr, door, local, k.UUID, k.SNI+":443", k.SNI, k.PrivateKey, k.ShortID)
}

// ReverseExitConfig is the exit's. Xray carries every stream of one registration
// over one TCP connection, so there are several: the entry spreads its streams
// over them.
func ReverseExitConfig(k Keys, entry string, port, conns int, flAddr string, flPort int) string {
	var out strings.Builder
	for i := range conns {
		fmt.Fprintf(&out, `, {
    "tag": "to-entry-%d",
    "protocol": "vless",
    "settings": {"address": %q, "port": %d, "id": %q, "encryption": "none", "flow": "", "reverse": {"tag": "from-entry"}},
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
  }`, i, entry, port, k.UUID, k.SNI, k.PublicKey, k.ShortID)
	}
	return fmt.Sprintf(`{
  "log": {"loglevel": "warning"},
  "outbounds": [{"tag": "none", "protocol": "blackhole"}, {
    "tag": "fastlane",
    "protocol": "freedom",
    "settings": {
      "redirect": "%s:%d",
      "finalRules": [{"action": "allow", "ip": ["127.0.0.0/8"]}]
    }
  }%s],
  "routing": {"rules": [{"inboundTag": ["from-entry"], "outboundTag": "fastlane"}]}
}`, flAddr, flPort, out.String())
}
