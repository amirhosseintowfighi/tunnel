package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func okPlan() DNSPlan {
	return DNSPlan{
		Providers: []DNSProvider{{Name: "cf", Kind: "cloudflare", Token: "Bearer tok-1234567890"}, {Name: "ar", Kind: "arvancloud", Token: " apikey 1111-2222 "},
			{Name: "peer", Kind: "webhook", URL: "https://192.0.2.1:2244/x/hook/dns", Token: strings.Repeat("k", 32)}, {Name: "me", Kind: "manual", Token: "junk"}},
		Askers: []DNSAsker{{Name: "iran2", Secret: strings.Repeat("s", 32)}},
		Records: []DNSRecord{{Name: " T.Example.com. ", Zone: "example.COM", Provider: "cf", Backup: "peer", Targets: []DNSTarget{{IP: "1.1.1.1"}, {IP: "2001:DB8:0::1"}}},
			{Name: "t.example.com", Zone: "example.com", Provider: "ar", Mode: "spread", Targets: []DNSTarget{{IP: "1.1.1.1", Weight: 9}}, Check: DNSCheck{Kind: "http", Path: "/up"}}},
	}
}

func TestDNSPlanCheck(t *testing.T) {
	p := okPlan()
	if err := p.Check(); err != nil {
		t.Fatal(err)
	}
	if r := p.Records[0]; r.Name != "t.example.com" || r.Zone != "example.com" || r.Targets[1].IP != "2001:db8::1" ||
		p.Providers[0].Token != "tok-1234567890" || p.Providers[1].Token != "1111-2222" || p.Providers[3].Token != "" {
		t.Errorf("%+v", p)
	}
	for what, f := range map[string]func(p *DNSPlan){
		"same provider twice":    func(p *DNSPlan) { p.Providers[1].Name = "cf" },
		"provider without token": func(p *DNSPlan) { p.Providers[0].Token = "" },
		"token with a line":      func(p *DNSPlan) { p.Providers[0].Token = "a\r\nX: y" },
		"unknown kind":           func(p *DNSPlan) { p.Providers[0].Kind = "other" },
		"webhook in the clear":   func(p *DNSPlan) { p.Providers[2].URL = "http://192.0.2.1/x" },
		"webhook to a file":      func(p *DNSPlan) { p.Providers[2].URL = "file:///etc/passwd" },
		"short key":              func(p *DNSPlan) { p.Providers[2].Token = "short" },
		"short key of an asker":  func(p *DNSPlan) { p.Askers[0].Secret = "short" },
		"bad pin":                func(p *DNSPlan) { p.Providers[2].Pin = "xyz" },
		"no such provider":       func(p *DNSPlan) { p.Records[0].Provider = "gone" },
		"second way no webhook":  func(p *DNSPlan) { p.Records[0].Backup = "ar" },
		"outside the zone":       func(p *DNSPlan) { p.Records[0].Name = "t.badexample.com" },
		"a name with a slash":    func(p *DNSPlan) { p.Records[0].Zone = "../x" },
		"no target":              func(p *DNSPlan) { p.Records[0].Targets = nil },
		"a name as target":       func(p *DNSPlan) { p.Records[0].Targets[0].IP = "www.example.com" },
		"a target twice":         func(p *DNSPlan) { p.Records[0].Targets[0].IP = "2001:db8::1" },
		"weights at cloudflare":  func(p *DNSPlan) { p.Records[0].Mode = "spread"; p.Records[0].Targets[0].Weight = 3 },
		"record twice":           func(p *DNSPlan) { p.Records[1].Provider = "cf" },
		"unknown asker":          func(p *DNSPlan) { p.Records[1].Asker = "nobody" },
		"asker with a second":    func(p *DNSPlan) { p.Records[0].Asker = "iran2" },
		"short ttl":              func(p *DNSPlan) { p.Records[0].TTL = 5 },
		"check too often":        func(p *DNSPlan) { p.Records[0].Check.Every = 1 },
		"check of a bad path":    func(p *DNSPlan) { p.Records[1].Check.Path = "x y" },
		"unknown check":          func(p *DNSPlan) { p.Records[1].Check.Kind = "exec" },
	} {
		p := okPlan()
		f(&p)
		if p.Check() == nil {
			t.Error("accepted:", what)
		}
	}
}

// A configuration of v1.4.0 works as it is, and its file is not touched.
func TestDNSPlanOfOldConfig(t *testing.T) {
	c := Client{DNS: &CloudflareDNS{Token: "tok", Zone: "example.com", Record: "T.example.com", Targets: []string{"1.1.1.1", "host.example"}, Targets6: []string{"2001:DB8::1"},
		CheckPort: 8443, IntervalSec: 5, TTL: 120, Proxied: true}}
	p := c.DNSPlan()
	if p == nil || p.Check() != nil {
		t.Fatal(p)
	}
	r := p.Records[0]
	if r.Name != "t.example.com" || len(r.Targets) != 2 || r.Targets[1].IP != "2001:db8::1" || r.Check.Port != 8443 || r.Check.Every != 0 || r.TTL != 120 || !r.Proxied || r.Failback != "" {
		t.Errorf("%+v", r)
	}
	c.Names = &DNSPlan{}
	if len(c.DNSPlan().Records) != 0 || (Client{DNS: &CloudflareDNS{}}).DNSPlan() != nil {
		t.Error("the new plan does not replace the old one")
	}
}

func TestDNSSecretsAreSealed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.json")
	p := okPlan()
	if err := p.Check(); err != nil {
		t.Fatal(err)
	}
	f := &File{Schema: SchemaSecrets, Role: "entry", Client: &Client{Names: &p}}
	if err := f.Save(path); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	for _, s := range []string{"tok-1234567890", "1111-2222", strings.Repeat("k", 32), strings.Repeat("s", 32)} {
		if strings.Contains(string(b), s) {
			t.Error("in the clear:", s)
		}
		if strings.Contains(Redact("error "+s), s) {
			t.Error("not redacted:", s)
		}
	}
	g, err := Load(path)
	if err != nil || g.Client.Names.Providers[0].Token != "tok-1234567890" || g.Client.Names.Askers[0].Secret != p.Askers[0].Secret {
		t.Error(err)
	}
}
