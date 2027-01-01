// Package config holds FastLane's on-disk configuration and the portable
// "invite" string that carries everything a client needs for one exit.
package config

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Carrier describes one transport between an entry and an exit. Everything in
// it is data: an invite can never make the entry run an arbitrary command (see
// Check).
type Carrier struct {
	Name   string `json:"name"`           // unique per exit, e.g. fastlane-dns
	Proto  string `json:"proto"`          // fastlane | noise | sayeh | web | wss | khaymali | golden-gre | lightway | vxlan | gre | ipsec | link
	Wire   string `json:"wire,omitempty"` // udp | dns | icmp (fastlane, noise, sayeh); dns | icmp (golden-gre)
	Port   int    `json:"port,omitempty"` // udp / tcp port
	ICMPID uint16 `json:"icmp_id,omitempty"`
	Subnet string `json:"subnet"`          // /30: exit .1, entry .2
	Short  string `json:"short,omitempty"` // <=6 chars, used in device names

	// public material the client needs
	ServerPin string       `json:"server_pin,omitempty"`        // fastlane / web / lightway cert pin
	ServerPub string       `json:"server_pub,omitempty"`        // noise, khaymali: hex X25519; sayeh: base64
	Secret    string       `json:"secret,omitempty" secret:"1"` // web HMAC secret, golden-gre / vxlan key material
	SNI       string       `json:"sni,omitempty"`
	Sayeh     *SayehParams `json:"sayeh,omitempty"`
	VNI       int          `json:"vni,omitempty"`       // vxlan
	GREKey    int          `json:"gre_key,omitempty"`   // gre / golden-gre / 6to4 / 4in6
	RemoteV6  string       `json:"remote_v6,omitempty"` // 4in6: the exit's public IPv6
	LWUser    string       `json:"lw_user,omitempty"`   // lightway
	LWPass    string       `json:"lw_pass,omitempty" secret:"1"`
	CACert    string       `json:"ca_cert,omitempty"` // lightway server CA (PEM)
	// Spoof (Wire == "spoof"): the forged source address each side stamps on
	// its outgoing packets. The entry sends from SpoofEntry, the exit from
	// SpoofExit; each expects the other as the source of what it receives.
	// Operators set these to addresses the path's whitelist firewall passes
	// (find them with `fastlane spoof-scan`).
	SSHPool int         `json:"ssh_pool,omitempty"`         // ssh carrier: number of pooled connections
	Xray    *XrayParams `json:"xray,omitempty"`             // xray carrier: Reality public parameters
	Token   string      `json:"token,omitempty" secret:"1"` // frp/backhaul carrier: shared auth token
	// Sealed (frp, backhaul): FastLane encrypts what it hands to the helper
	// program, with keys made from Token. Set in every new invite; carriers made
	// before v1.3.0 do not have it, and both ends must agree.
	Sealed bool `json:"sealed,omitempty"`
	// Wrapped (backhaul): each TCP connection between the servers is a Noise
	// session made from Token, and the helper program speaks inside it. Backhaul
	// itself sends its token and the address to connect to in plain text. Set in
	// every new invite; both ends must agree.
	Wrapped bool `json:"wrapped,omitempty"`
	// Direction says which side opens the connections: "" the entry, "reverse"
	// the exit (xray, frp, backhaul). Port is then a port of the entry.
	Direction string `json:"direction,omitempty"`
	// Transport is how the helper program carries it (see Transports), "" the
	// usual way. CDN is the domain that points at the listening server through a
	// CDN; without one the certificate is pinned (ServerPin).
	Transport string `json:"transport,omitempty"`
	CDN       string `json:"cdn,omitempty"`
	// wss: the path only this carrier knows, and the name in the Host header if
	// it is not the SNI.
	Path     string `json:"path,omitempty" secret:"1"`
	HTTPHost string `json:"http_host,omitempty"`
	// TLSCert and TLSKey are in the invite only if the entry is the one that
	// listens, for a transport with TLS.
	TLSCert    string `json:"tls_cert,omitempty"`
	TLSKey     string `json:"tls_key,omitempty" secret:"1"`
	SpoofEntry string `json:"spoof_entry,omitempty"`
	SpoofExit  string `json:"spoof_exit,omitempty"`
	Off        bool   `json:"off,omitempty"` // turned off on both servers, keys kept
}

// XrayParams is the public half of a Reality identity, carried in the invite.
type XrayParams struct {
	UUID      string `json:"uuid" secret:"1"`
	PublicKey string `json:"public_key"`
	ShortID   string `json:"short_id"`
	SNI       string `json:"sni"`
	// PrivateKey is in the invite only if the entry is the one that listens.
	PrivateKey string `json:"private_key,omitempty" secret:"1"`
	// Path is the path or service name that only this carrier knows.
	Path string `json:"path,omitempty" secret:"1"`
}

type SayehParams struct {
	Jc   int    `json:"jc"`
	Jmin int    `json:"jmin"`
	Jmax int    `json:"jmax"`
	S1   int    `json:"s1"`
	S2   int    `json:"s2"`
	H1   uint32 `json:"h1"`
	H2   uint32 `json:"h2"`
	H3   uint32 `json:"h3"`
	H4   uint32 `json:"h4"`
}

// Identity is what one client uses to authenticate (generated by the exit).
type Identity struct {
	Name      string `json:"name"`
	CertPEM   string `json:"cert_pem"`
	KeyPEM    string `json:"key_pem" secret:"1"`
	NoisePriv string `json:"noise_priv" secret:"1"`
	NoisePub  string `json:"noise_pub"`
	CertPin   string `json:"rakhsh_pin"`                      // the JSON name is in every invite and config made so far
	SayehPriv string `json:"sayeh_priv,omitempty" secret:"1"` // base64 WireGuard key
	SayehPub  string `json:"sayeh_pub,omitempty"`
	SSHKey    string `json:"ssh_key,omitempty" secret:"1"` // ssh carrier: this client's private key (PEM)
	SSHPub    string `json:"ssh_pub,omitempty"`            // ssh carrier: this client's authorized public line
	PublicIP6 string `json:"public_ip6,omitempty"`         // 4in6: the entry's public IPv6, needed on the exit
	PublicIP  string `json:"public_ip,omitempty"`          // entry address, needed by vxlan / gre / golden-gre on the exit
}

// Exit is a foreign server as seen from an entry.
type Exit struct {
	Name     string    `json:"name"`
	Host     string    `json:"host"`
	Index    int       `json:"index"` // 1..99, selects table / device prefix
	Carriers []Carrier `json:"carriers"`
	ID       Identity  `json:"identity"`
	// optional routing on the entry
	Sources []string `json:"sources,omitempty"` // route traffic from these CIDRs through this exit
	Dests   []string `json:"dests,omitempty"`   // route traffic to these CIDRs through this exit

	Label   string `json:"label,omitempty"`   // display name (any language); Name stays the id
	Country string `json:"country,omitempty"` // where it is, two letters like DE; the administrator says so
	// Approved holds the risky carriers this server's administrator accepted.
	Approved Approvals      `json:"approved,omitempty"`
	Ways     map[string]Way `json:"ways,omitempty"`      // the engines that go through a link, by name
	Disabled bool           `json:"disabled,omitempty"`  // turned off from the panel: carriers stopped, settings kept
	RateMbit float64        `json:"rate_mbit,omitempty"` // speed cap per direction on this exit's tunnels (0 = none)
	QuotaGB  float64        `json:"quota_gb,omitempty"`  // monthly traffic cap; the exit turns off until the 1st (0 = none)
	Auto     *AutoTunnels   `json:"auto,omitempty"`      // add another tunnel by itself when none works well
}

// AutoTunnels is the automatic choice of tunnels for one exit.
type AutoTunnels struct {
	On        bool     `json:"on"`
	List      []string `json:"list"` // kinds to try, best first: "NAME" or "NAME:PORT"
	SNI       string   `json:"sni,omitempty"`
	MaxHour   int      `json:"max_hour"`        // changes an hour, of either sort
	RestMin   int      `json:"rest_min"`        // minutes between two changes
	BadMin    int      `json:"bad_min"`         // minutes without a good tunnel before anything is added
	LastAdded string   `json:"added,omitempty"` // by it; the next one takes its place if this breaks
}

// Forward sends one or more ports of the entry server through an exit's
// tunnel to the same (or another) port on the exit server.
type Forward struct {
	ID      int      `json:"id"`
	Exit    string   `json:"exit"`
	Ports   string   `json:"ports"`        // "443", "2053-2056" or "8080,8443"
	Proto   string   `json:"proto"`        // tcp | udp | both | ip (only IPProtos)
	To      int      `json:"to,omitempty"` // port on the exit (0 = same port)
	Label   string   `json:"label,omitempty"`
	Backups []string `json:"backups,omitempty"` // exits to use, in order, while Exit has no working tunnel
	Off     bool     `json:"off,omitempty"`
	Plan    *Plan    `json:"plan,omitempty"`

	// A pool: the port is served by several exits at once (Members). Mode is
	// failover, balance, sticky, latency or least; empty means one exit
	// (Exit, then Backups).
	Mode           string   `json:"mode,omitempty"`
	Members        []Member `json:"members,omitempty"`
	Check          string   `json:"check,omitempty"`       // "tcp": connect through the tunnel to the service
	CheckEvery     int      `json:"check_every,omitempty"` // seconds (default 5)
	ManualFailback bool     `json:"manual_failback,omitempty"`

	// ClientIP says what the service on the exit sees as the client's address:
	// "" the entry's tunnel address, "preserve" the client's own, "proxy_v2" the
	// client's own in a PROXY protocol v2 header (TCP only).
	ClientIP  string   `json:"client_ip,omitempty"`
	AllowFrom []string `json:"allow_from,omitempty"` // only clients of these networks (empty = everyone)

	// Listen says which of this server's addresses the port answers on: "" IPv4,
	// "dual" IPv4 and IPv6, "ipv6" IPv6 only.
	Listen string `json:"listen,omitempty"`

	// IPProtos are protocols without ports that go to the exit too ("gre",
	// "esp"), only from AllowFrom. A version that does not know them leaves them
	// out and keeps the ports.
	IPProtos []string `json:"ip_protos,omitempty"`
}

// V4 and V6 say which clients the port takes.
func (f Forward) V4() bool { return f.Listen != "ipv6" }
func (f Forward) V6() bool { return f.Listen == "dual" || f.Listen == "ipv6" }

// Member is one exit serving a pool.
type Member struct {
	Exit     string `json:"exit"`
	Weight   int    `json:"weight,omitempty"`   // balance, sticky and least (default 1)
	Priority int    `json:"priority,omitempty"` // failover: lowest first
	Standby  bool   `json:"standby,omitempty"`  // used only when no other member can take traffic
	Drain    bool   `json:"drain,omitempty"`    // no new connections
	MaxConns int    `json:"max_conns,omitempty"`
	Port     int    `json:"port,omitempty"` // port on this exit (0 = the forward's)
}

// Plan sells a forwarded port: traffic, time, speed and client limits.
type Plan struct {
	Customer   string  `json:"customer,omitempty"`
	QuotaGB    float64 `json:"quota_gb,omitempty"`   // download + upload per period (0 = unlimited)
	ResetDays  int     `json:"reset_days,omitempty"` // a new period every N days (0 = one period)
	Expires    int64   `json:"expires,omitempty"`    // unix seconds (0 = never)
	RateMbit   float64 `json:"rate_mbit,omitempty"`  // per direction, all clients together
	MaxConns   int     `json:"max_conns,omitempty"`
	MaxIPs     int     `json:"max_ips,omitempty"` // an IP counts until 5 minutes after its last packet
	Paused     bool    `json:"paused,omitempty"`
	PeriodFrom int64   `json:"period_from,omitempty"`
}

// Profile is a plan under a name, for selling the same thing again and again.
type Profile struct {
	Name      string  `json:"name"`
	Days      int     `json:"days,omitempty"` // how long it lasts (0 = without an end)
	QuotaGB   float64 `json:"quota_gb,omitempty"`
	ResetDays int     `json:"reset_days,omitempty"`
	RateMbit  float64 `json:"rate_mbit,omitempty"`
	MaxConns  int     `json:"max_conns,omitempty"`
	MaxIPs    int     `json:"max_ips,omitempty"`
}

// Token lets a program use the panel API without the password.
type Token struct {
	Name     string `json:"name"`
	Hash     string `json:"hash"`  // HMAC of the token with the panel's pepper ("h2:..."); up to v1.2.0 its sha256
	Scope    string `json:"scope"` // read | ports | full
	Created  int64  `json:"created"`
	LastUsed int64  `json:"last_used,omitempty"`
}

type Webhook struct {
	URL    string `json:"url"`
	Secret string `json:"secret" secret:"1"`
}

type Telegram struct {
	BotToken string `json:"bot_token" secret:"1"`
	ChatID   string `json:"chat_id"`
	Lang     string `json:"lang,omitempty"` // fa | en
	// Bot answers commands and buttons from paired Telegram accounts.
	Bot   bool     `json:"bot,omitempty"`
	Route string   `json:"route,omitempty"` // auto (default) | direct | tunnel
	Users []TGUser `json:"users,omitempty"`
}

// Backup makes copies of the configuration on a schedule.
type Backup struct {
	EveryHours int    `json:"every_hours,omitempty"`     // 0 = only by hand
	Keep       int    `json:"keep,omitempty"`            // files to keep (default 7)
	Pass       string `json:"pass,omitempty" secret:"1"` // encrypt with this password
	Telegram   bool   `json:"telegram,omitempty"`        // also send each one to Telegram
}

// Remote is another FastLane panel, read with one of its API tokens.
type Remote struct {
	Name  string `json:"name"`
	URL   string `json:"url"`
	Token string `json:"token" secret:"1"`
	Pin   string `json:"pin,omitempty"` // sha256 of its certificate, seen when added
}

// Fleet is the servers that the panel installs and updates over SSH.
type Fleet struct {
	Key   string      `json:"key" secret:"1"` // the panel's private SSH key, made for this alone
	Hosts []FleetHost `json:"hosts,omitempty"`
}

// FleetHost is one of them. There is no password: it was used once, if at all.
type FleetHost struct {
	Name    string `json:"name"`
	Addr    string `json:"addr"` // host:port
	User    string `json:"user"`
	Known   string `json:"known"`   // its public host key, confirmed by the admin
	Machine string `json:"machine"` // its /etc/machine-id
}

// TGUser is a Telegram account paired with the bot.
type TGUser struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Role   string `json:"role"` // admin | viewer
	Muted  bool   `json:"muted,omitempty"`
	Paired int64  `json:"paired"`
}

type Client struct {
	Exits       []Exit         `json:"exits"`
	Strategy    string         `json:"strategy"`               // fastest | ordered
	CheckEvery  string         `json:"check_every"`            // liveness probe of every carrier, default 10s
	SpeedEvery  string         `json:"speed_every"`            // speed test of every live carrier, default 1m
	SpeedBytes  int            `json:"speed_bytes"`            // cap per speed test, default 2 MB
	SpeedTest   *bool          `json:"speed_test,omitempty"`   // automatic speed tests, default on
	SpeedBudget float64        `json:"speed_budget_gb"`        // speed-test traffic per day, all exits together, default 10 GB
	ReevalEvery string         `json:"reeval_every,omitempty"` // legacy, ignored
	Hysteresis  float64        `json:"hysteresis"`             // challenger must be this much faster, default 1.2
	Standby     *bool          `json:"standby,omitempty"`      // keep every carrier up (instant failover), default true
	Panel       *Panel         `json:"panel,omitempty"`
	ISP         string         `json:"isp,omitempty"` // name of this server's internet, for the history of measurements
	Forwards    []Forward      `json:"forwards,omitempty"`
	Profiles    []Profile      `json:"profiles,omitempty"` // plans to choose from when selling a port
	StatusFile  string         `json:"status_file,omitempty"`
	DNS         *CloudflareDNS `json:"dns,omitempty"` // keep a Cloudflare record on a healthy server
}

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

type Panel struct {
	Listen   string `json:"listen"`         // e.g. 0.0.0.0:2244
	Path     string `json:"path,omitempty"` // secret path the panel lives under, e.g. /k7m2xq9p4d (empty = /)
	User     string `json:"user"`
	PassHash string `json:"pass_hash"` // bcrypt
	CertPEM  string `json:"cert_pem,omitempty"`
	KeyPEM   string `json:"key_pem,omitempty" secret:"1"`

	Tokens   []Token   `json:"tokens,omitempty"`
	Webhook  *Webhook  `json:"webhook,omitempty"`
	Telegram *Telegram `json:"telegram,omitempty"`
	Lang     string    `json:"lang,omitempty"` // default panel language: fa | en

	TOTP        string   `json:"totp,omitempty" secret:"1"`   // two-step login secret of the main account (base32)
	Recovery    []string `json:"recovery,omitempty"`          // hashes of unused recovery codes
	Pepper      string   `json:"pepper,omitempty" secret:"1"` // key for the hashes of API tokens and recovery codes
	Users       []User   `json:"users,omitempty"`             // more accounts
	IdleMinutes int      `json:"idle_minutes,omitempty"`
	Backup      *Backup  `json:"backup,omitempty"`
	// Domain gets a Let's Encrypt certificate (HTTP-01 on port 80); the
	// self-signed one still answers for the IP address.
	Domain    string   `json:"domain,omitempty"`
	ACMEEmail string   `json:"acme_email,omitempty"`
	Remotes   []Remote `json:"remotes,omitempty"`  // other FastLane panels to watch
	Fleet     *Fleet   `json:"fleet,omitempty"`    // servers this panel works on over SSH
	Terminal  bool     `json:"terminal,omitempty"` // up to v1.2.0: web shell; ignored since (see: fastlane terminal)
}

// User is an extra panel account. A viewer can look but not change anything.
type User struct {
	Name     string   `json:"name"`
	PassHash string   `json:"pass_hash"`
	Role     string   `json:"role"` // admin | viewer
	TOTP     string   `json:"totp,omitempty" secret:"1"`
	Recovery []string `json:"recovery,omitempty"`
	Created  int64    `json:"created,omitempty"`
}

// ServerCarrier is a carrier plus its private material.
type ServerCarrier struct {
	Carrier
	CertPEM    string `json:"cert_pem,omitempty"`
	KeyPEM     string `json:"key_pem,omitempty" secret:"1"`
	NoisePriv  string `json:"noise_priv,omitempty" secret:"1"` // also the khaymali exit key
	SayehPriv  string `json:"sayeh_priv,omitempty" secret:"1"`
	LWCert     string `json:"lw_cert,omitempty"`
	LWKey      string `json:"lw_key,omitempty" secret:"1"`
	SSHHostKey string `json:"ssh_host_key,omitempty" secret:"1"` // ssh carrier: exit host private key (PEM)
	XrayPriv   string `json:"xray_priv,omitempty" secret:"1"`    // xray carrier: Reality private key (exit only)
}

type Server struct {
	Index    int             `json:"index"` // 1..99: tunnel subnets are 10.77.<index>.0/24
	Host     string          `json:"host"`  // public name/IP (for invites)
	Bind     string          `json:"bind"`  // default 0.0.0.0
	Carriers []ServerCarrier `json:"carriers"`
	Clients  []Identity      `json:"clients"`
	NAT      bool            `json:"nat"`
	OutIface string          `json:"out_iface,omitempty"`
	Approved Approvals       `json:"approved,omitempty"` // the risky carriers accepted on this server
	Ways     map[string]Way  `json:"ways,omitempty"`     // what new invites say about engines and links
	RealIP   bool            `json:"real_ip,omitempty"`  // let the entry show its clients' own addresses to the services here
	Manage   bool            `json:"manage,omitempty"`   // let the entry add, change and remove carriers
	History  []CarrierSet    `json:"history,omitempty"`  // the carriers before each change that the entry made, newest last
}

// CarrierSet is what an exit offered at some time.
type CarrierSet struct {
	ID       string          `json:"id"`
	At       int64           `json:"at"`   // when it was replaced
	By       string          `json:"by"`   // the entry that did it
	What     string          `json:"what"` // the change, in short
	Carriers []ServerCarrier `json:"carriers"`
	Approved Approvals       `json:"approved,omitempty"`
}

type File struct {
	Schema int    `json:"schema_version,omitempty"` // SchemaSecrets: secrets live in their own file
	Role   string `json:"role"`                     // exit | entry
	// Approvals is 1 once risky carriers need an approval (see Migrate).
	Approvals int     `json:"approvals,omitempty"`
	NoTune    bool    `json:"no_tune,omitempty"` // do not apply kernel network tuning (BBR, buffers) at start
	Client    *Client `json:"client,omitempty"`
	Server    *Server `json:"server,omitempty"`
}

// Invites are "FL2:" + base64url(deflate(JSON)). The older "FL1:" form
// (uncompressed JSON) is still accepted. Compression keeps invites well under
// the ~4096 characters a terminal accepts on one input line.
const (
	invitePrefix   = "FL2:"
	invitePrefixV1 = "FL1:"
)

func EncodeInvite(e Exit) string {
	b, _ := json.Marshal(e)
	var z bytes.Buffer
	w, _ := flate.NewWriter(&z, flate.BestCompression)
	w.Write(b)
	w.Close()
	return invitePrefix + base64.RawURLEncoding.EncodeToString(z.Bytes())
}

// CleanInvite removes whatever a messenger or terminal may have added to a
// pasted invite: spaces, line breaks, quotes and other stray characters.
func CleanInvite(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "FL"); i > 0 {
		s = s[i:]
	}
	var o strings.Builder
	for i, r := range s {
		switch {
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			o.WriteRune(r)
		case r == ':' && i == 3:
			o.WriteRune(r)
		}
	}
	return o.String()
}

func DecodeInvite(s string) (Exit, error) {
	s = CleanInvite(s)
	var b []byte
	var err error
	switch {
	case strings.HasPrefix(s, invitePrefix):
		z, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(s, invitePrefix))
		if err != nil {
			return Exit{}, fmt.Errorf("invite is damaged or incomplete (%v)", err)
		}
		if b, err = io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(z)), 1<<20)); err != nil {
			return Exit{}, errors.New("invite is incomplete: copy the whole FL2:... string again")
		}
	case strings.HasPrefix(s, invitePrefixV1):
		if b, err = base64.RawURLEncoding.DecodeString(strings.TrimPrefix(s, invitePrefixV1)); err != nil {
			return Exit{}, fmt.Errorf("invite is damaged or incomplete (%v)", err)
		}
	default:
		return Exit{}, errors.New("not a FastLane invite (must start with FL2: or FL1:)")
	}
	var e Exit
	if err = json.Unmarshal(b, &e); err != nil {
		return Exit{}, errors.New("invite is incomplete or damaged: copy the whole string again")
	}
	if e.Host == "" || len(e.Carriers) == 0 {
		return Exit{}, errors.New("invite has no host/carriers")
	}
	// Only what an exit puts in: routes, limits and approvals are this server's
	// own decisions.
	e = Exit{Name: e.Name, Host: e.Host, Index: e.Index, Carriers: e.Carriers, ID: e.ID, Ways: e.Ways}
	if err := e.CheckInvite(); err != nil {
		return Exit{}, fmt.Errorf("this invite is not acceptable: %w", err)
	}
	if !NameRe.MatchString(e.Name) {
		e.Name = SafeName(e.Name)
	}
	return e, nil
}
