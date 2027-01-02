package config

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"lane/internal/safehttp"
)

// CloudflareDNS keeps one DNS record pointed at a healthy server. The entry
// health-checks every target and makes the record resolve to one that is
// up. It moves to the first healthy target when the current one fails.
type CloudflareDNS struct {
	Token       string   `json:"token" secret:"1"`       // API token, Zone.DNS:Edit for the zone
	Zone        string   `json:"zone"`                   // zone name, e.g. example.com
	Record      string   `json:"record"`                 // the FQDN to steer, e.g. tunnel.example.com
	Type        string   `json:"type,omitempty"`         // A (default) or AAAA
	Targets     []string `json:"targets"`                // candidate server IPs, highest priority first
	Targets6    []string `json:"targets6,omitempty"`     // the same for an AAAA record of that name, next to the A record
	CheckPort   int      `json:"check_port,omitempty"`   // TCP port used for the health check, default 443
	IntervalSec int      `json:"interval_sec,omitempty"` // seconds between checks, default 30
	TTL         int      `json:"ttl,omitempty"`          // record TTL in seconds, default 60
	Proxied     bool     `json:"proxied,omitempty"`      // orange-cloud the record
}

// DNSPlan is the names that this server keeps on healthy servers.
type DNSPlan struct {
	Providers []DNSProvider `json:"providers,omitempty"`
	Records   []DNSRecord   `json:"records,omitempty"`
	Askers    []DNSAsker    `json:"askers,omitempty"`
}

// DNSProvider is where records are changed: an account at Cloudflare or
// ArvanCloud, a program of the owner's (or another FastLane) that gets a signed
// message, or a person.
type DNSProvider struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`                       // cloudflare | arvancloud | webhook | manual
	Token  string `json:"token,omitempty" secret:"1"` // API token; of a webhook the key that signs
	URL    string `json:"url,omitempty"`              // webhook only
	Pin    string `json:"pin,omitempty"`              // webhook only: sha256 of its certificate, if no public CA signed it
	Direct bool   `json:"direct,omitempty"`           // never through an exit's tunnel when the way to the API is blocked
}

// DNSRecord is one name. Its IPv4 targets make the A record, the IPv6 ones the
// AAAA record; each follows the health of its own targets.
type DNSRecord struct {
	Name     string      `json:"name"` // the full name, e.g. tunnel.example.com
	Zone     string      `json:"zone"`
	Provider string      `json:"provider"`
	Backup   string      `json:"backup,omitempty"` // provider of kind webhook that is asked when the first one cannot be reached
	Mode     string      `json:"mode,omitempty"`   // "" = the first healthy target | spread = all healthy ones, by weight
	Targets  []DNSTarget `json:"targets"`          // the first one is the most wanted
	Check    DNSCheck    `json:"check"`
	Failback string      `json:"failback,omitempty"`     // "" = stay until it fails or somebody moves it | auto
	After    int         `json:"failback_min,omitempty"` // auto: minutes that the better target must have been healthy, default 5
	TTL      int         `json:"ttl,omitempty"`          // seconds, default 60 (ArvanCloud 120)
	Proxied  bool        `json:"proxied,omitempty"`      // through the CDN of the provider
	Asker    string      `json:"asker,omitempty"`        // changes only when this other server asks for it, see DNSAsker
	Off      bool        `json:"off,omitempty"`
}

type DNSTarget struct {
	IP     string `json:"ip"`
	Weight int    `json:"weight,omitempty"` // spread: share, default 1
}

// DNSCheck says when a target is healthy.
type DNSCheck struct {
	Kind    string `json:"kind,omitempty"` // tcp (default) | http | https | icmp | tunnel
	Port    int    `json:"port,omitempty"` // default 443, http 80
	Host    string `json:"host,omitempty"` // http(s): name asked for and in the certificate, default the record's
	Path    string `json:"path,omitempty"`
	Status  int    `json:"status,omitempty"`  // http(s): the only good answer, default any from 200 to 399
	Every   int    `json:"every,omitempty"`   // seconds, default 30
	Timeout int    `json:"timeout,omitempty"` // seconds, default 5
	Bad     int    `json:"bad,omitempty"`     // failures in a row until it is down, default 3
	Good    int    `json:"good,omitempty"`    // successes in a row until it is up again, default 3
}

// DNSAsker is another FastLane server that may ask this one to change records.
// Only records that name it, and only to their own targets.
type DNSAsker struct {
	Name   string `json:"name"`
	Secret string `json:"secret" secret:"1"`
}

// Key names the record in the state file: a name may be at two providers.
func (r DNSRecord) Key() string { return r.Name + "@" + r.Provider }

func (p *DNSPlan) Provider(name string) (DNSProvider, bool) {
	for _, x := range p.Providers {
		if x.Name == name {
			return x, true
		}
	}
	return DNSProvider{}, false
}

// DNSPlan is the plan in force: of a configuration up to v1.4.0 the one record
// it has, as a plan. The file stays as it is until somebody changes the plan.
func (c Client) DNSPlan() *DNSPlan {
	d := c.DNS
	if c.Names != nil {
		return c.Names
	}
	if d == nil || d.Token == "" || d.Zone == "" || d.Record == "" {
		return nil
	}
	r := DNSRecord{Name: strings.ToLower(d.Record), Zone: strings.ToLower(d.Zone), Provider: "cloudflare", TTL: d.TTL, Proxied: d.Proxied,
		Check: DNSCheck{Port: d.CheckPort, Every: d.IntervalSec}}
	if r.Check.Every < 10 {
		r.Check.Every = 0
	}
	for _, t := range append(slices.Clone(d.Targets), d.Targets6...) {
		if a, err := netip.ParseAddr(t); err == nil {
			r.Targets = append(r.Targets, DNSTarget{IP: a.Unmap().String()})
		}
	}
	if len(r.Targets) == 0 {
		return nil
	}
	return &DNSPlan{Providers: []DNSProvider{{Name: "cloudflare", Kind: "cloudflare", Token: d.Token}}, Records: []DNSRecord{r}}
}

var (
	dnsName  = regexp.MustCompile(`^(\*\.)?([a-z0-9_]([a-z0-9_-]{0,61}[a-z0-9_])?\.)+[a-z0-9-]{2,63}$`)
	dnsLabel = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$`)
	hexPin   = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// Check puts the plan in order (spelling of names and addresses) and refuses
// what cannot work.
func (p *DNSPlan) Check() error {
	if len(p.Providers) > 20 || len(p.Records) > 100 || len(p.Askers) > 20 {
		return errors.New("too many: 20 providers, 100 records and 20 servers that ask are allowed")
	}
	seen := map[string]bool{}
	for i := range p.Providers {
		x := &p.Providers[i]
		if !dnsLabel.MatchString(x.Name) || seen[x.Name] {
			return fmt.Errorf("provider %q: a name has 1 to 32 letters, digits, dots and dashes, and is there once", x.Name)
		}
		seen[x.Name] = true
		if err := x.check(); err != nil {
			return fmt.Errorf("provider %s: %w", x.Name, err)
		}
	}
	asker := map[string]bool{}
	for _, a := range p.Askers {
		if !dnsLabel.MatchString(a.Name) || asker[a.Name] {
			return fmt.Errorf("server %q: a name has 1 to 32 letters, digits, dots and dashes, and is there once", a.Name)
		}
		if len(a.Secret) < 32 {
			return fmt.Errorf("server %s: the key is too short (32 characters at least)", a.Name)
		}
		asker[a.Name] = true
	}
	recs := map[string]bool{}
	for i := range p.Records {
		r := &p.Records[i]
		if err := p.checkRecord(r, asker); err != nil {
			return fmt.Errorf("record %s: %w", r.Name, err)
		}
		if recs[r.Key()] {
			return fmt.Errorf("record %s is there twice", r.Name)
		}
		recs[r.Key()] = true
	}
	return nil
}

func (x *DNSProvider) check() error {
	x.Token = strings.TrimSpace(x.Token)
	for _, w := range []string{"Apikey ", "Bearer "} { // copied with the word before it
		if len(x.Token) > len(w) && strings.EqualFold(x.Token[:len(w)], w) {
			x.Token = strings.TrimSpace(x.Token[len(w):])
		}
	}
	if strings.ContainsFunc(x.Token, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return errors.New("the token holds characters that no token has; copy it again")
	}
	if x.Kind != "webhook" {
		x.URL, x.Pin = "", ""
	}
	switch x.Kind {
	case "cloudflare", "arvancloud":
		if x.Token == "" {
			return errors.New("an API token is needed")
		}
	case "webhook":
		u, err := url.Parse(x.URL)
		if err != nil {
			return errors.New("bad address")
		}
		if err := safehttp.Check(u); err != nil {
			return err
		}
		if len(x.Token) < 32 {
			return errors.New("the key that signs is too short (32 characters at least)")
		}
		if x.Pin != "" && !hexPin.MatchString(x.Pin) {
			return errors.New("the fingerprint is not a sha256")
		}
	case "manual":
		x.Token = ""
	default:
		return fmt.Errorf("unknown kind %q", x.Kind)
	}
	return nil
}

func (p *DNSPlan) checkRecord(r *DNSRecord, asker map[string]bool) error {
	low := func(s string) string { return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(s), ".")) }
	r.Name, r.Zone = low(r.Name), low(r.Zone)
	if !dnsName.MatchString(r.Name) || len(r.Name) > 253 {
		return errors.New("a name looks like tunnel.example.com")
	}
	if !dnsName.MatchString(r.Zone) || r.Name != r.Zone && !strings.HasSuffix(r.Name, "."+r.Zone) {
		return fmt.Errorf("the name is not in the zone %q", r.Zone)
	}
	pr, ok := p.Provider(r.Provider)
	if !ok {
		return fmt.Errorf("there is no provider %q", r.Provider)
	}
	if b, ok := p.Provider(r.Backup); r.Backup != "" && (!ok || b.Kind != "webhook" || r.Backup == r.Provider) {
		return errors.New("the second way must be another provider of the kind webhook")
	}
	if r.Mode != "" && r.Mode != "spread" || r.Failback != "" && r.Failback != "auto" {
		return errors.New("unknown mode")
	}
	if len(r.Targets) == 0 || len(r.Targets) > 16 {
		return errors.New("1 to 16 targets are needed")
	}
	ips := map[string]bool{}
	for i := range r.Targets {
		t := &r.Targets[i]
		a, err := netip.ParseAddr(strings.TrimSpace(t.IP))
		if err != nil || a.Zone() != "" || a.IsUnspecified() || a.IsMulticast() {
			return fmt.Errorf("%q is not an IP address", t.IP)
		}
		t.IP = a.Unmap().String()
		if ips[t.IP] {
			return fmt.Errorf("%s is there twice", t.IP)
		}
		ips[t.IP] = true
		if t.Weight < 0 || t.Weight > 100 {
			return errors.New("a weight is 1 to 100")
		}
		if t.Weight > 1 && r.Mode == "spread" && pr.Kind == "cloudflare" {
			return errors.New("the DNS of Cloudflare has no weights")
		}
	}
	if r.TTL != 0 && (r.TTL < 30 || r.TTL > 86400) {
		return errors.New("a TTL is 30 to 86400 seconds")
	}
	if r.After < 0 || r.After > 1440 {
		return errors.New("the time before moving back is 1 to 1440 minutes")
	}
	if r.Asker != "" {
		if !asker[r.Asker] {
			return fmt.Errorf("there is no server %q that may ask", r.Asker)
		}
		if pr.Kind == "manual" || pr.Kind == "webhook" || r.Backup != "" {
			return errors.New("a record that another server asks for needs an account at Cloudflare or ArvanCloud here")
		}
	}
	return r.Check.check()
}

func (c *DNSCheck) check() error {
	switch c.Kind {
	case "", "tcp", "icmp", "tunnel":
		c.Host, c.Path, c.Status = "", "", 0
	case "http", "https":
		if c.Path != "" && !strings.HasPrefix(c.Path, "/") || strings.ContainsAny(c.Path, " \r\n") {
			return errors.New("the path of the check starts with / and has no spaces")
		}
		if c.Host = strings.ToLower(c.Host); c.Host != "" && !dnsName.MatchString(c.Host) {
			return errors.New("the host of the check looks like www.example.com")
		}
		if c.Status != 0 && (c.Status < 100 || c.Status > 599) {
			return errors.New("the status of the check is 100 to 599")
		}
	default:
		return fmt.Errorf("unknown check %q", c.Kind)
	}
	in := func(v, lo, hi int) bool { return v == 0 || v >= lo && v <= hi }
	switch {
	case !in(c.Port, 1, 65535):
		return errors.New("bad port for the check")
	case !in(c.Every, 10, 3600):
		return errors.New("the check runs every 10 to 3600 seconds")
	case !in(c.Timeout, 1, 30):
		return errors.New("a check may take 1 to 30 seconds")
	case !in(c.Bad, 1, 20) || !in(c.Good, 1, 20):
		return errors.New("1 to 20 checks in a row decide")
	}
	return nil
}
