package config

import (
	"errors"
	"fmt"
	"net/netip"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// An invite comes from another server, and what is in it ends up in device
// names, paths, command lines and the configuration files of the helper
// programs (one of them is a shell script's). So it may only hold what a
// FastLane exit writes: everything else is refused, not escaped.

// NameRe is what an exit can be called: the name is part of file names.
var NameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,39}$`)

var (
	carrierNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$`)
	shortRe       = regexp.MustCompile(`^[a-z0-9]{0,8}$`)
	hostRe        = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.:-]{0,251}[A-Za-z0-9])?$`)
	plainRe       = regexp.MustCompile(`^[A-Za-z0-9+/=_.:@-]*$`)
	pemRe         = regexp.MustCompile(`^[A-Za-z0-9+/=_.:@\r\n -]*$`)
)

// wires lists the wires of every protocol that has them.
var wires = map[string][]string{
	"fastlane":   {"udp", "dns", "icmp", "raw-tcp", "spoof"},
	"rakhsh":     {"udp", "dns", "icmp"},
	"noise":      {"udp", "dns", "icmp"},
	"sayeh":      {"udp", "dns", "icmp"},
	"lightway":   {"", "udp", "tcp"},
	"ipsec":      {"udp", "esp", "fou", "moi"},
	"golden-gre": {"dns", "icmp", "none"},
	LinkProto:    {"gre", "6to4", "4in6", "wss"},
}

var tunnelNet = netip.MustParsePrefix("10.77.0.0/16")

// Check tells what is wrong with a carrier description, nil if it is fine.
func (c Carrier) Check() error {
	bad := func(f string, a ...any) error { return fmt.Errorf("carrier %q: "+f, append([]any{c.Name}, a...)...) }
	if !carrierNameRe.MatchString(c.Name) {
		return bad("bad name")
	}
	if !shortRe.MatchString(c.Short) {
		return bad("bad device name %q", c.Short)
	}
	if w, ok := wires[c.Proto]; ok && !slices.Contains(w, c.Wire) {
		return bad("%s has no wire %q", c.Proto, c.Wire)
	}
	if c.Port < 0 || c.Port > 65535 {
		return bad("bad port %d", c.Port)
	}
	if c.Proto == "ipsec" && (c.Port == 0 || c.Port == 65535) {
		return bad("bad port %d", c.Port)
	}
	if c.IsWSS() && (c.Port == 0 || !WebPathRe.MatchString(c.Path) || !DomainRe.MatchString(c.SNI) || c.HTTPHost != "" && !DomainRe.MatchString(c.HTTPHost) ||
		len(c.ServerPin) != 64 || len(c.Secret) < 32) {
		return bad("its port, path, site name, certificate or secret is missing or wrong")
	}
	if err := c.checkDirection(); err != nil {
		return bad("%v", err)
	}
	if err := c.checkTransport(); err != nil {
		return bad("%v", err)
	}
	if c.VNI < 0 || c.VNI >= 1<<24 || c.GREKey < 0 || int64(c.GREKey) >= 1<<32 || c.SSHPool < 0 || c.SSHPool > 64 {
		return bad("a number is out of range")
	}
	p, err := netip.ParsePrefix(c.Subnet)
	if err != nil || p.Bits() != 30 || p != p.Masked() || !tunnelNet.Contains(p.Addr()) {
		return bad("bad tunnel subnet %q", c.Subnet)
	}
	return safeStrings(reflect.ValueOf(c), bad)
}

// loose are the fields that hold more than one word.
var loose = map[string]bool{"CACert": true, "CertPEM": true, "KeyPEM": true, "SSHKey": true, "SSHPub": true, "TLSCert": true, "TLSKey": true}

// dashed are base64url values, one in 64 of which starts with "-". They are only
// ever written into JSON, never on a command line.
var dashed = map[string]bool{"PublicKey": true, "PrivateKey": true}

// safeStrings checks the characters of every string in the struct v.
func safeStrings(v reflect.Value, bad func(string, ...any) error) error {
	for i := range v.NumField() {
		f, name := v.Field(i), v.Type().Field(i).Name
		if f.Kind() == reflect.Pointer && !f.IsNil() && f.Elem().Kind() == reflect.Struct {
			if err := safeStrings(f.Elem(), bad); err != nil {
				return err
			}
		}
		if f.Kind() != reflect.String {
			continue
		}
		re := plainRe
		if loose[name] {
			re = pemRe
		}
		if s := f.String(); len(s) > 64<<10 || !re.MatchString(s) || strings.HasPrefix(s, "-") && !loose[name] && !dashed[name] {
			return bad("characters that do not belong in %s", strings.ToLower(name))
		}
	}
	return nil
}

// CheckInvite tells what is wrong with an exit taken from an invite.
func (e Exit) CheckInvite() error {
	if !hostRe.MatchString(e.Host) {
		return fmt.Errorf("bad exit address %q", e.Host)
	}
	if e.Index < 1 || e.Index > 99 {
		return fmt.Errorf("bad exit number %d", e.Index)
	}
	if len(e.Carriers) == 0 || len(e.Carriers) > 64 {
		return errors.New("it holds no carriers, or too many")
	}
	names, shorts, nets := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, c := range e.Carriers {
		if err := c.Check(); err != nil {
			return err
		}
		if names[c.Name] || shorts[c.Short] || nets[c.Subnet] {
			return fmt.Errorf("carrier %q appears twice", c.Name)
		}
		names[c.Name], shorts[c.Short], nets[c.Subnet] = true, true, true
		if a := netip.MustParsePrefix(c.Subnet).Addr().As4(); int(a[2]) != e.Index {
			return fmt.Errorf("carrier %q: tunnel subnet %s is not one of exit %d", c.Name, c.Subnet, e.Index)
		}
	}
	if err := CheckWays(e.Ways, e.Carriers); err != nil {
		return err
	}
	id := e.ID
	if len(id.Name) > 200 || strings.ContainsFunc(id.Name, unicode.IsControl) {
		return errors.New("bad client name")
	}
	id.Name = "" // typed by a person, in any language
	return safeStrings(reflect.ValueOf(id), func(f string, a ...any) error { return fmt.Errorf("identity: "+f, a...) })
}

// SafeName turns an address or a name into one an exit can have here.
func SafeName(s string) string {
	s = strings.Trim(regexp.MustCompile(`[^A-Za-z0-9_-]+`).ReplaceAllString(s, "-"), "-_")
	if s = s[:min(len(s), 40)]; s == "" {
		return "exit"
	}
	return s
}
