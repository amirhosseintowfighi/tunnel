package carrier

// Making a new carrier for an exit: its keys, and what it may not share with
// the carriers that are there already.

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"

	"lane/internal/config"
	"lane/internal/dgram"
	"lane/internal/sayeh"
	"lane/internal/secure"
	"lane/internal/sshcarrier"
	"lane/internal/web"
	"lane/internal/xray"
)

// Spec is what a person (or the entry) chooses about a new carrier. Everything
// else is made here.
type Spec struct {
	Template   string `json:"template"`            // a name in config.Catalog
	Port       int    `json:"port,omitempty"`      // 0 = choose one
	SNI        string `json:"sni,omitempty"`       // web-tls, web-wss, xray: the site it looks like
	Path       string `json:"path,omitempty"`      // web-wss: "" = a random one
	HTTPHost   string `json:"http_host,omitempty"` // web-wss: the Host header, "" = SNI
	SpoofEntry string `json:"spoof_entry,omitempty"`
	SpoofExit  string `json:"spoof_exit,omitempty"`
	ExitV6     string `json:"exit_v6,omitempty"`   // 4in6: the exit's public IPv6
	Direction  string `json:"direction,omitempty"` // "" or config.Reverse
	Transport  string `json:"transport,omitempty"` // a name in config.Transports
	CDN        string `json:"cdn,omitempty"`       // a domain that points here through a CDN
}

var siteRe = config.DomainRe

// SubnetFor is the /30 of a slot (0..63) of exit index.
func SubnetFor(index, slot int) string {
	return netip.PrefixFrom(netip.AddrFrom4([4]byte{10, 77, byte(index), byte(4 * slot)}), 30).String()
}

// Template finds a carrier of the catalog.
func Template(name string) (config.Template, bool) {
	for _, t := range config.Catalog {
		if t.Name == name {
			return t, true
		}
	}
	return config.Template{}, false
}

// ExtraPorts is how many ports after its own c uses.
func ExtraPorts(c config.Carrier) int {
	if c.Proto == "ipsec" && c.Wire == "fou" {
		return 1
	}
	return 0
}

// Ports lists the ports that c takes on the exit.
func Ports(c config.Carrier) (p []int) {
	if c.Reversed() {
		return nil
	}
	for i := 0; c.Port != 0 && i <= ExtraPorts(c); i++ {
		p = append(p, c.Port+i)
	}
	return p
}

// PortKey names the port a carrier occupies: raw-TCP and the TCP carriers must
// not share one, nor may two UDP ones.
func PortKey(c config.Carrier, port int) string {
	switch {
	case c.Wire == "tcp", c.Wire == "raw-tcp":
		return fmt.Sprint("tcp ", port)
	case c.Wire == "udp" || c.Wire == "dns" || c.Wire == "spoof":
		return fmt.Sprint("udp ", port)
	}
	if c.Via().UDP {
		return fmt.Sprint("udp ", port)
	}
	if c.IsWSS() {
		return fmt.Sprint("tcp ", port)
	}
	switch c.Proto {
	case "web", "ssh", "xray", "frp", "backhaul", "khaymali":
		return fmt.Sprint("tcp ", port)
	}
	return fmt.Sprint("udp ", port)
}

// Holds lists what only one running carrier of an exit can have: ports, and for
// tunnels of the kernel the pair of addresses.
func Holds(c config.Carrier) (l []string) {
	switch p := proto(c); {
	case c.Reversed():
		return []string{fmt.Sprint("entry tcp ", c.Port)}
	case p == config.LinkProto && c.Wire == "gre": // next to a gre carrier: their keys differ
		return []string{"link gre"}
	case p == config.LinkProto && c.Wire != "wss":
		return []string{c.Wire}
	case p == "gre", p == "6to4", p == "4in6", p == "golden-gre":
		return []string{p}
	case c.Wire == "icmp":
		return []string{fmt.Sprint("icmp ", c.ICMPID)}
	case c.Wire == "dns": // carriers of different protocols share the port
		return []string{fmt.Sprint("dns ", p, " ", c.Port)}
	}
	for _, p := range Ports(c) {
		l = append(l, PortKey(c, p))
	}
	if c.Proto == "frp" && c.Via().UDP { // frps opens its TCP port in any case
		l = append(l, fmt.Sprint("tcp ", c.Port))
	}
	return l
}

// Make fills in the keys and certificates that a carrier needs on the exit.
func Make(c *config.ServerCarrier, s Spec, host string, idx int) error {
	kind := c.Proto
	if c.IsLink() {
		kind = c.Wire // it has the keys of the carrier that it is made like
	}
	switch kind {
	case "fastlane", "rakhsh":
		crt, key, pin, err := dgram.CertPEM("cdn-" + host)
		if err != nil {
			return err
		}
		c.CertPEM, c.KeyPEM, c.ServerPin = string(crt), string(key), pin
	case "noise", "khaymali":
		k, err := secure.GenerateKey()
		if err != nil {
			return err
		}
		c.NoisePriv, c.ServerPub = hex.EncodeToString(k.Private), hex.EncodeToString(k.Public)
	case "sayeh":
		priv, pub := sayeh.GenKey()
		p := sayeh.RandomParams()
		c.SayehPriv, c.ServerPub = priv, pub
		c.Sayeh = &config.SayehParams{Jc: p.Jc, Jmin: p.Jmin, Jmax: p.Jmax, S1: p.S1, S2: p.S2, H1: p.H1, H2: p.H2, H3: p.H3, H4: p.H4}
	case "web", "wss":
		crt, key, pin, err := dgram.CertPEM(s.SNI)
		if err != nil {
			return err
		}
		c.CertPEM, c.KeyPEM, c.ServerPin, c.SNI, c.Secret = string(crt), string(key), pin, s.SNI, randHex(16)
		if c.IsWSS() {
			if c.Path, c.HTTPHost = s.Path, s.HTTPHost; c.Path == "" {
				c.Path = "/" + randHex(8)
			}
		}
	case "lightway":
		c.SNI = "lw-" + randHex(4) + ".fastlane"
		ca, crt, key, err := LightwayPKI(c.SNI)
		if err != nil {
			return err
		}
		c.CACert, c.LWCert, c.LWKey, c.LWUser, c.LWPass = ca, crt, key, "fastlane", randHex(16)
	case "ipsec":
		c.Secret = randHex(32)
	case "golden-gre":
		c.Secret, c.GREKey = randHex(32), 41+idx
	case "vxlan":
		c.VNI = 4200 + idx
	case "gre":
		if c.GREKey = 4100 + idx; c.IsLink() {
			c.GREKey += 200
		}
	case "6to4":
		c.GREKey = 60 + idx
	case "4in6":
		c.GREKey, c.RemoteV6 = 60+idx, s.ExitV6
	case "ssh":
		hk, pin, err := sshcarrier.GenHostKey()
		if err != nil {
			return err
		}
		c.SSHHostKey, c.ServerPin, c.SSHPool = hk, pin, web.PoolSize
	case "xray", "frp", "backhaul":
		c.Direction, c.Transport, c.CDN = s.Direction, s.Transport, s.CDN
		if s.CDN != "" {
			s.SNI = s.CDN // that is how the CDN knows where to send it
		}
		return makePipe(c, s.SNI)
	}
	if c.Wire == "spoof" {
		c.SpoofEntry, c.SpoofExit = s.SpoofEntry, s.SpoofExit
	}
	return nil
}

func makePipe(c *config.ServerCarrier, site string) error {
	via := c.Via()
	c.Token, c.Sealed = "", c.Proto != "xray" || c.Reversed() || !c.Reality()
	if c.Sealed {
		c.Token = randHex(18)
	}
	c.Wrapped = c.Proto == "backhaul" && !via.TLS
	if c.Proto == "xray" {
		k, err := xray.GenKeys(site)
		if err != nil {
			return err
		}
		c.XrayPriv = ""
		c.Xray = &config.XrayParams{UUID: k.UUID}
		if c.Reality() {
			c.Xray.PublicKey, c.Xray.ShortID, c.Xray.SNI = k.PublicKey, k.ShortID, k.SNI
			if c.Reversed() { // the entry is the server
				c.Xray.PrivateKey = k.PrivateKey
			} else {
				c.XrayPriv = k.PrivateKey
			}
		} else if via.UDP {
			c.Xray.PublicKey, c.XrayPriv = k.PublicKey, k.PrivateKey
		}
		if via.Name != "" {
			c.Xray.Path = randHex(12)
		}
	}
	if via.TLS {
		crt, key, pin, err := dgram.CertPEM(site)
		if err != nil {
			return err
		}
		c.SNI, c.ServerPin = site, pin
		if c.Reversed() {
			c.TLSCert, c.TLSKey = string(crt), string(key)
		} else {
			c.CertPEM, c.KeyPEM = string(crt), string(key)
		}
	}
	return nil
}

// Renew gives an xray, frp or backhaul carrier new secrets: whoever had the old
// ones is locked out.
func Renew(c *config.ServerCarrier) error {
	if c.Proto == "xray" && c.Xray == nil {
		return nil
	}
	site := c.SNI
	if c.Reality() {
		site = c.Xray.SNI
	}
	open := !c.Sealed && c.Proto != "xray" // made before v1.3.0: sealing it is a step of its own
	if err := makePipe(c, site); err != nil {
		return err
	}
	c.Sealed = c.Sealed && !open
	return nil
}

// DefaultPort is the usual port of a template with a transport.
func DefaultPort(t config.Template, transport string) int {
	if v, _ := config.TransportOf(t.Proto, transport); v.TLS {
		return 443
	}
	return t.Port
}

// NeedsSite reports whether a template with a transport has to be told the
// name of a site.
func NeedsSite(t config.Template, transport, cdn string) bool {
	v, _ := config.TransportOf(t.Proto, transport)
	c := config.Carrier{Proto: t.Proto, Wire: t.Wire, Transport: transport}
	return cdn == "" && (t.Proto == "web" || c.IsWSS() || v.TLS || c.Reality())
}

// CheckSpec tells what is wrong with a choice made far away.
func CheckSpec(s Spec) error {
	t, ok := Template(s.Template)
	if !ok {
		return fmt.Errorf("there is no tunnel type %.40q", s.Template)
	}
	if s.Direction != "" && (s.Direction != config.Reverse || !config.CanReverse(t.Proto)) {
		return errors.New(t.Name + " has no direction \"" + s.Direction + "\"")
	}
	v, ok := config.TransportOf(t.Proto, s.Transport)
	switch {
	case !ok:
		return fmt.Errorf("%s has no transport %.40q", t.Name, s.Transport)
	case v.UDP && s.Direction != "":
		return errors.New(t.Name + " over UDP works only when the entry connects to the exit")
	case s.CDN != "" && !v.CDN:
		return errors.New("this transport of " + t.Name + " cannot go through a CDN")
	case s.CDN != "" && s.Direction != "":
		return errors.New("a CDN works only when the entry connects to the exit")
	case s.CDN != "" && !siteRe.MatchString(s.CDN):
		return errors.New("the CDN needs a domain of yours that points at the exit, for example cdn.example.com")
	}
	if s.Port < 0 || s.Port > 65534 || s.Port != 0 && (t.Port == 0 || t.Wire == "dns") {
		return errors.New("that port cannot be used for " + t.Name)
	}
	if NeedsSite(t, s.Transport, s.CDN) && !siteRe.MatchString(s.SNI) {
		return errors.New(t.Name + " needs the name of a site to look like, for example www.example.com")
	}
	switch {
	case (s.Path != "" || s.HTTPHost != "") && !(config.Carrier{Proto: t.Proto, Wire: t.Wire}).IsWSS():
		return errors.New(t.Name + " has no path or Host of its own")
	case s.Path != "" && !config.WebPathRe.MatchString(s.Path):
		return errors.New("the path has to look like /live/feed: letters, digits, dot, dash and underscore")
	case s.HTTPHost != "" && !siteRe.MatchString(s.HTTPHost):
		return errors.New("the Host header has to be the name of a site, for example www.example.com")
	}
	if t.Wire == "spoof" {
		for _, a := range []string{s.SpoofEntry, s.SpoofExit} {
			if ip, err := netip.ParseAddr(a); err != nil || !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() {
				return errors.New(t.Name + " needs a public IPv4 source address for each side")
			}
		}
	}
	if t.NeedsV6 {
		if ip, err := netip.ParseAddr(s.ExitV6); err != nil || !ip.Is6() || ip.Is4In6() || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" {
			return errors.New(t.Name + " needs the public IPv6 of the exit")
		}
	}
	return nil
}

func randHex(n int) string { b := make([]byte, n); rand.Read(b); return hex.EncodeToString(b) }
