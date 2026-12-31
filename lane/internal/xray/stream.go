package xray

import (
	"encoding/json"
	"fmt"
	"strings"
)

// The streamSettings of both sides for every transport. The usual one, Reality
// over TCP, is written the way it always was.

type obj map[string]any

func block(o obj) string {
	b, _ := json.MarshalIndent(o, "    ", "  ")
	return string(b)
}

func (k Keys) host(exit string) string {
	if k.CDN != "" {
		return k.CDN
	}
	return exit
}

// crypt is the encryption of VLESS itself, for the one transport that has no TLS
// or Reality around it. Xray does not even connect to a public address without.
func (k Keys) crypt(mode, key string) string {
	if k.Transport != "kcp" {
		return "none"
	}
	return "mlkem768x25519plus.native." + mode + "." + key
}

func (k Keys) reality() bool { return k.Transport == "" || strings.HasPrefix(k.Transport, "reality-") }

func serverStream(k Keys) string {
	if k.Transport == "" {
		return fmt.Sprintf(`{
      "network": "tcp",
      "security": "reality",
      "realitySettings": {
        "show": false,
        "dest": %q,
        "serverNames": [%q],
        "privateKey": %q,
        "shortIds": [%q]
      }
    }`, k.SNI+":443", k.SNI, k.PrivateKey, k.ShortID)
	}
	o := k.network(false)
	switch {
	case k.reality():
		o["security"] = "reality"
		o["realitySettings"] = obj{"show": false, "dest": k.SNI + ":443", "serverNames": []string{k.SNI}, "privateKey": k.PrivateKey, "shortIds": []string{k.ShortID}}
	case k.Transport != "kcp":
		lines := func(pem string) []string { return strings.Split(strings.TrimSpace(pem), "\n") }
		o["security"] = "tls"
		o["tlsSettings"] = obj{"alpn": k.alpn(), "minVersion": "1.2",
			"certificates": []obj{{"certificate": lines(k.Cert), "key": lines(k.Key)}}}
	}
	return block(o)
}

func clientStream(k Keys) string {
	if k.Transport == "" {
		return fmt.Sprintf(`{
      "network": "tcp",
      "security": "reality",
      "realitySettings": {
        "serverName": %q,
        "fingerprint": "chrome",
        "publicKey": %q,
        "shortId": %q
      }
    }`, k.SNI, k.PublicKey, k.ShortID)
	}
	o := k.network(true)
	switch {
	case k.reality():
		o["security"] = "reality"
		o["realitySettings"] = obj{"serverName": k.SNI, "fingerprint": "chrome", "publicKey": k.PublicKey, "shortId": k.ShortID}
	case k.Transport != "kcp":
		tls := obj{"serverName": k.SNI, "fingerprint": "chrome", "alpn": k.alpn()}
		if k.CDN == "" { // a CDN shows its own certificate: that one is checked like a browser does
			tls["pinnedPeerCertSha256"] = k.Pin
		}
		o["security"], o["tlsSettings"] = "tls", tls
	}
	return block(o)
}

func (k Keys) alpn() []string {
	if k.Transport == "ws" || k.Transport == "httpupgrade" {
		return []string{"http/1.1"}
	}
	return []string{"h2"}
}

func (k Keys) network(client bool) obj {
	path := "/" + k.Path
	switch strings.TrimPrefix(k.Transport, "reality-") {
	case "ws":
		s := obj{"path": path}
		if client {
			s["host"] = k.SNI
		}
		return obj{"network": "ws", "wsSettings": s}
	case "httpupgrade":
		s := obj{"path": path}
		if client {
			s["host"] = k.SNI
		}
		return obj{"network": "httpupgrade", "httpupgradeSettings": s}
	case "grpc":
		return obj{"network": "grpc", "grpcSettings": obj{"serviceName": k.Path, "multiMode": true, "idle_timeout": 60}}
	case "kcp":
		// MTU leaves room for the mask on paths of 1400 bytes. The capacities are
		// in MB/s: they only bound what is sent before the path answers.
		return obj{"network": "kcp",
			"kcpSettings": obj{"mtu": 1300, "tti": 20, "uplinkCapacity": 100, "downlinkCapacity": 100, "cwndMultiplier": 1, "maxSendingWindow": 4 << 20},
			"finalmask":   obj{"udp": []obj{{"type": "mkcp-legacy", "settings": obj{"value": k.Path}}}}}
	}
	s := obj{"path": path}
	if client {
		s["host"] = k.SNI
		s["mode"] = "stream-one"
		if k.CDN != "" {
			s["mode"] = "packet-up" // the only one that every CDN passes on
			// xray waits 30 ms between two requests, which holds a tunnel at
			// about 15 Mbit/s. Shorter means more requests for the CDN to count.
			s["scMinPostsIntervalMs"] = 5
		}
		// a connection for each stream: FastLane spreads its packets over several
		s["xmux"] = obj{"maxConcurrency": 1}
	}
	return obj{"network": "xhttp", "xhttpSettings": s}
}
