package config

import (
	"encoding/base64"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func tryInvite(change func(e *Exit)) error {
	e := sampleExit()
	change(&e)
	_, err := DecodeInvite(EncodeInvite(e))
	return err
}

// The text of an invite reaches a shell script, YAML and TOML files, paths and
// command lines. None of these may be steered from the other server.
func TestInviteCannotSmuggle(t *testing.T) {
	if err := tryInvite(func(*Exit) {}); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(e *Exit){
		"shell in wire":       func(e *Exit) { e.Carriers[0].Proto, e.Carriers[0].Wire = "golden-gre", "icmp\ntouch /tmp/x" },
		"path in short":       func(e *Exit) { e.Carriers[0].Short = "../../x" },
		"toml in name":        func(e *Exit) { e.Carriers[0].Name = "x\"\nlocalPort = 22\n#" },
		"yaml in sni":         func(e *Exit) { e.Carriers[0].SNI = "a\nroute_mode: default" },
		"option in host":      func(e *Exit) { e.Host = "-oProxyCommand=x" },
		"option in key":       func(e *Exit) { e.Carriers[0].ServerPub = "--config=/x" },
		"quote in identity":   func(e *Exit) { e.ID.PublicIP = "1.2.3.4;id" },
		"xray":                func(e *Exit) { e.Carriers[0].Xray = &XrayParams{SNI: "a\",\"b"} },
		"subnet of this LAN":  func(e *Exit) { e.Carriers[0].Subnet = "192.168.1.0/30" },
		"another exit's net":  func(e *Exit) { e.Carriers[0].Subnet = "10.77.2.0/30" },
		"wide subnet":         func(e *Exit) { e.Carriers[0].Subnet = "10.77.1.0/24" },
		"same device twice":   func(e *Exit) { e.Carriers[1].Short = e.Carriers[0].Short },
		"exit number":         func(e *Exit) { e.Index = 0 },
		"control in the name": func(e *Exit) { e.ID.Name = "a\x1b[2J" },
	} {
		if err := tryInvite(change); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestInviteSetsNothingLocal(t *testing.T) {
	e := sampleExit()
	e.Name = "../../etc/x y"
	e.Sources, e.Dests, e.RateMbit, e.Disabled = []string{"0.0.0.0/0"}, []string{"0.0.0.0/0"}, 1, true
	got, err := DecodeInvite(EncodeInvite(e))
	if err != nil {
		t.Fatal(err)
	}
	if got.Sources != nil || got.Dests != nil || got.RateMbit != 0 || got.Disabled || !NameRe.MatchString(got.Name) {
		t.Fatalf("%+v", got)
	}
}

func TestClientNameInAnyLanguage(t *testing.T) {
	if err := tryInvite(func(e *Exit) { e.ID.Name = "سرور تهران" }); err != nil {
		t.Fatal(err)
	}
}

func FuzzDecodeInvite(f *testing.F) {
	f.Add(EncodeInvite(sampleExit()))
	b, _ := json.Marshal(sampleExit())
	f.Add("FL1:" + base64.RawURLEncoding.EncodeToString(b))
	f.Add("FL2:")
	f.Fuzz(func(t *testing.T, s string) {
		e, err := DecodeInvite(s)
		if err != nil {
			return
		}
		again, err := DecodeInvite(EncodeInvite(e))
		if err != nil || again.Host != e.Host || len(again.Carriers) != len(e.Carriers) {
			t.Fatalf("an accepted invite is not accepted again: %v", err)
		}
	})
}

// FuzzInviteFields skips the packing, which a fuzzer cannot get past, and
// changes the fields themselves.
func FuzzInviteFields(f *testing.F) {
	f.Add("fastlane", "fl", "udp", "203.0.113.7", "www.example.com", "10.77.1.0/30", 443)
	f.Add("x", "../..", "icmp\nid", "-h", "a: b", "0.0.0.0/0", -1)
	f.Fuzz(func(t *testing.T, name, short, wire, host, sni, subnet string, port int) {
		e := Exit{Name: name, Host: host, Index: 1, Carriers: []Carrier{{Name: name, Short: short, Proto: "golden-gre", Wire: wire, SNI: sni, Subnet: subnet, Port: port}}}
		if e.CheckInvite() != nil {
			return
		}
		for _, s := range []string{name, short, wire, host, sni, subnet} {
			if strings.ContainsAny(s, " \t\r\n\"'`$;|&<>(){}[]\\#*?!~%\x00") || strings.HasPrefix(s, "-") {
				t.Fatalf("accepted %q", s)
			}
		}
		if p := filepath.Join("/run/fastlane", "fl1"+short); filepath.Dir(p) != "/run/fastlane" {
			t.Fatalf("%q leaves the directory", short)
		}
	})
}

// A damaged or hostile config.json must give an error, not a crash.
func FuzzLoad(f *testing.F) {
	b, _ := json.Marshal(File{Role: "entry", Client: &Client{Exits: []Exit{sampleExit()}}})
	f.Add(b)
	f.Add([]byte(`{"schema_version":2,"role":"entry","client":{"exits":[{"identity":{"key_pem":"secret:00"}}]}}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		p := filepath.Join(t.TempDir(), "config.json")
		if err := writeFile(p, b); err != nil {
			t.Fatal(err)
		}
		c, err := Load(p)
		if err != nil {
			return
		}
		if err := c.Save(p); err != nil {
			t.Fatalf("read but cannot be written: %v", err)
		}
		if _, err := Load(p); err != nil {
			t.Fatalf("written but cannot be read: %v", err)
		}
	})
}

// Every key the generators can make must pass, whatever character it starts with.
func TestKeysOfEveryKindPass(t *testing.T) {
	for i := range 64 {
		raw := make([]byte, 32)
		raw[0] = byte(i << 2)
		for enc, set := range map[*base64.Encoding]func(c *Carrier, k string){
			base64.RawURLEncoding: func(c *Carrier, k string) {
				c.Name, c.Proto, c.Xray = "xray", "xray", &XrayParams{UUID: "6ba7b810-9dad-11d1-80b4-00c04fd430c8", PublicKey: k, ShortID: "ab12", SNI: "www.example.com"}
			},
			base64.StdEncoding: func(c *Carrier, k string) { c.Name, c.Proto, c.Wire, c.ServerPub = "sayeh", "sayeh", "udp", k },
		} {
			c := Carrier{Short: "x", Port: 443, Subnet: "10.77.1.0/30"}
			set(&c, enc.EncodeToString(raw))
			if err := c.Check(); err != nil {
				t.Errorf("%s: %v", enc.EncodeToString(raw), err)
			}
		}
	}
}
