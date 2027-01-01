package config

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
)

// Transport is one way in which a helper program can carry its connections.
// The one without a name is what the program did before there was a choice.
type Transport struct {
	Name string
	Desc string
	UDP  bool // the carrier's port is a UDP one
	TLS  bool // the listening side shows a certificate for SNI
	CDN  bool // may go through a CDN
}

// Transports lists the choices of every protocol that has any, the usual first.
var Transports = map[string][]Transport{
	"frp": {
		{Name: "", Desc: "TCP: several connections, frp's own TLS (usual)"},
		{Name: "tcpmux", Desc: "one TCP connection for everything: where many connections attract attention; slower with loss"},
		{Name: "kcp", UDP: true, Desc: "KCP over UDP: sends again early, uses more bandwidth; for paths that lose packets"},
		{Name: "quic", UDP: true, Desc: "QUIC over UDP; often blocked in Iran"},
		{Name: "ws", Desc: "WebSocket without TLS outside: for paths that let plain HTTP through"},
		{Name: "wss", TLS: true, Desc: "WebSocket in TLS like Chrome's, pinned certificate, a website for strangers"},
	},
	"backhaul": {
		{Name: "", Desc: "TCP: several connections (usual)"},
		{Name: "tcpmux", Desc: "a few TCP connections with many streams in each"},
		{Name: "ws", Desc: "WebSocket inside FastLane's encryption: the path does not see that it is WebSocket"},
		{Name: "wsmux", Desc: "the same with many streams in each connection"},
		{Name: "wss", TLS: true, Desc: "WebSocket in TLS like Chrome's, pinned certificate, a website for strangers"},
		{Name: "wssmux", TLS: true, Desc: "the same with many streams in each connection"},
	},
	"xray": {
		{Name: "", Desc: "Reality over TCP (usual)"},
		{Name: "reality-xhttp", Desc: "Reality with XHTTP: looks like requests of a browser over HTTP/2"},
		{Name: "reality-grpc", Desc: "Reality with gRPC: one HTTP/2 connection"},
		{Name: "kcp", UDP: true, Desc: "mKCP over UDP, encrypted from the first byte; for paths that lose packets, uses more bandwidth"},
		{Name: "ws", TLS: true, CDN: true, Desc: "WebSocket in TLS; can go through a CDN"},
		{Name: "httpupgrade", TLS: true, CDN: true, Desc: "HTTP upgrade in TLS, lighter than WebSocket; can go through a CDN"},
		{Name: "xhttp", TLS: true, CDN: true, Desc: "XHTTP in TLS; the one that most CDNs let through"},
		{Name: "grpc", TLS: true, CDN: true, Desc: "gRPC in TLS; the CDN must have gRPC turned on"},
	},
}

// TransportOf finds a transport of a protocol.
func TransportOf(proto, name string) (Transport, bool) {
	for _, t := range Transports[proto] {
		if t.Name == name {
			return t, true
		}
	}
	return Transport{}, name == ""
}

// Via is the transport of c; Check has refused unknown ones.
func (c Carrier) Via() Transport { t, _ := TransportOf(c.Proto, c.Transport); return t }

// Reality reports whether an xray carrier borrows the handshake of a site.
func (c Carrier) Reality() bool {
	t := c.Via()
	return c.Proto == "xray" && !t.TLS && !t.UDP
}

// DomainRe is a name that can be in a certificate.
var DomainRe = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

// WebPathRe is a path that a carrier can have on a web server.
var WebPathRe = regexp.MustCompile(`^(/[A-Za-z0-9_-][A-Za-z0-9._-]{0,63}){1,4}$`)

var pathRe = regexp.MustCompile(`^[a-z0-9]{8,64}$`)

func (c Carrier) checkTransport() error {
	t, ok := TransportOf(c.Proto, c.Transport)
	if !ok {
		return fmt.Errorf("%s has no transport %q", c.Proto, c.Transport)
	}
	if t.Name == "" {
		if c.CDN != "" || c.TLSCert != "" || c.TLSKey != "" {
			return errors.New("it holds settings of another transport")
		}
		return nil
	}
	switch {
	case !c.Reality() && (!c.Sealed || len(c.Token) < minToken):
		return errors.New("this transport needs FastLane's encryption inside") // a CDN reads what passes it
	case t.UDP && c.Reversed():
		return errors.New("a reversed carrier cannot use UDP")
	case c.Port == 0:
		return errors.New("it needs a port")
	case c.CDN != "" && (!t.CDN || !DomainRe.MatchString(c.CDN) || len(c.CDN) > 253):
		return fmt.Errorf("it cannot go through the CDN name %q", c.CDN)
	case c.CDN != "" && c.Reversed():
		return errors.New("a reversed carrier cannot go through a CDN")
	case t.TLS && (len(c.ServerPin) != 64 || !DomainRe.MatchString(c.SNI)):
		return errors.New("it needs a pinned certificate and the name in it")
	case (c.TLSCert != "" || c.TLSKey != "") && !(t.TLS && c.Reversed()):
		return errors.New("it holds a private key of the exit")
	case t.TLS && c.Reversed() && (c.TLSCert == "" || c.TLSKey == ""):
		return errors.New("it needs the certificate that the entry shows")
	case c.Proto == "xray" && (c.Xray == nil || c.Xray.UUID == "" || !pathRe.MatchString(c.Xray.Path)):
		return errors.New("it needs its xray keys")
	case c.Proto == "xray" && !t.TLS && c.Xray.PublicKey == "":
		return errors.New("it needs the public key of the exit")
	case c.Proto == "backhaul" && c.Wrapped == t.TLS:
		return errors.New("its connections have to be wrapped once")
	}
	return nil
}

// TransportNames lists the names for a protocol, "" for the usual one.
func TransportNames(proto string) (l []string) {
	for _, t := range Transports[proto] {
		l = append(l, t.Name)
	}
	return slices.Clip(l)
}
