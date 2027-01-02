package panel

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"lane/internal/apiway"
	"lane/internal/config"
	"lane/internal/control"
	"lane/internal/dnsfo"
	"lane/internal/forward"
	"lane/internal/notify"
	"lane/internal/speed"
)

// DNS failover: what the panel adds to the engine of internal/dnsfo.

// DNSState is the file of the engine in the data directory.
const DNSState = "dns.json"

func (m *Manager) newDNS() {
	m.dnsWay = &apiway.Transport{Ways: m.apiWays}
	c := dnsfo.Clients{
		Account: func(direct bool) *http.Client {
			var rt http.RoundTripper = m.dnsWay
			if direct {
				rt = &apiway.Transport{Ways: func() []apiway.Way { return nil }}
			}
			// an API has no business to send the token elsewhere
			return &http.Client{Timeout: 45 * time.Second, Transport: rt, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirected") }}
		},
		Hook: func(host, pin string) *http.Client {
			h := remoteClient(host, pin)
			h.Timeout = 60 * time.Second // the other server may have to go through an exit
			h.CheckRedirect = func(*http.Request, []*http.Request) error { return errors.New("redirected") }
			return h
		},
	}
	m.dns = dnsfo.New(filepath.Join(m.dataDir, DNSState), c, m.targetUp, m.logf, m.tellDNS)
}

// startDNS waits at first: the tunnels need a while to come up, until then this
// server would look down and the record would move away for nothing.
func (m *Manager) startDNS(ctx context.Context) {
	wait := dnsWait
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		m.dnsMu.Lock()
		defer m.dnsMu.Unlock()
		m.dnsOn = true
		m.useDNS()
	}()
}

var dnsWait = 45 * time.Second

// useDNS is called with dnsMu held.
func (m *Manager) useDNS() {
	c := m.Client()
	m.dns.Use(m.context(), c.DNSPlan())
}

// apiWays are the exits with a tunnel that works, for apiway.
func (m *Manager) apiWays() []apiway.Way {
	m.mu.Lock()
	exits := slices.Clone(m.f.Client.Exits)
	m.mu.Unlock()
	var out []apiway.Way
	for _, st := range m.States() {
		i := slices.IndexFunc(exits, func(e config.Exit) bool { return e.Name == st.Exit })
		if i < 0 {
			continue
		}
		for _, c := range st.Carriers {
			if !c.Up || c.Peer == "" || c.Link() || c.Name != st.Active {
				continue
			}
			e, peer := exits[i], c.Peer
			out = append(out, apiway.Way{Exit: e.Name, Dial: func(ctx context.Context, host string) (net.Conn, error) {
				cert, err := tls.X509KeyPair([]byte(e.ID.CertPEM), []byte(e.ID.KeyPEM))
				if err != nil {
					return nil, err
				}
				return control.Open(ctx, net.JoinHostPort(peer, strconv.Itoa(speed.Port)), cert, apiway.Op, apiway.Ask{Host: host})
			}})
		}
	}
	return out
}

func (m *Manager) tellDNS(c dnsfo.Change) {
	to, from := strings.Join(c.To, " "), strings.Join(c.From, " ")
	ev := notify.Event{Kind: "dns", To: to, From: from, Detail: c.Name,
		Text: fmt.Sprintf("DNS: %s (%s) now points at %s", c.Name, c.Type, to), TextFa: fmt.Sprintf("DNS: %s (%s) حالا به %s اشاره می‌کند", c.Name, c.Type, to)}
	switch {
	case c.Err != "" && strings.Contains(c.Err, dnsfo.ErrPerson.Error()):
		ev.Text = fmt.Sprintf("DNS: set %s (%s) to %s by hand, then confirm it in the panel", c.Name, c.Type, to)
		ev.TextFa = fmt.Sprintf("DNS: رکورد %s (%s) را خودتان روی %s بگذارید و در پنل تأیید کنید", c.Name, c.Type, to)
	case c.Err != "":
		ev.Text = fmt.Sprintf("DNS: %s (%s) should move to %s, but it failed: %s. It is tried again.", c.Name, c.Type, to, c.Err)
		ev.TextFa = fmt.Sprintf("DNS: %s (%s) باید به %s برود ولی نشد: %s. دوباره تلاش می‌شود.", c.Name, c.Type, to, c.Err)
	}
	m.Note.Send(ev)
}

// DNSStatus reports the state of the records, empty when there are none.
func (m *Manager) DNSStatus() []dnsfo.Status { return m.dns.Status() }

// oldStatus is the first record in the form that /api/dns and the overview had
// while there was only one, nil without a record.
func oldStatus(l []dnsfo.Status) *dnsfo.Status {
	if len(l) == 0 {
		return nil
	}
	s := l[0]
	if len(l) > 1 && l[1].Key == s.Key {
		s.AAAA = &l[1]
	}
	return &s
}

// dnsView is the state for the overview, nil when it is off.
func (m *Manager) dnsView() any {
	if s := oldStatus(m.DNSStatus()); s != nil {
		return s
	}
	return nil
}

// targetUp is the health check of the DNS failover. This server cannot dial its
// own forwarded ports (their rules apply to packets that arrive from outside), so
// for its own address it looks at the state of the port and its tunnels instead.
func (m *Manager) targetUp(ctx context.Context, target string, r config.DNSRecord) bool {
	if !m.isSelf(target) {
		if r.Check.Kind == "tunnel" {
			if m.remote == nil {
				return false
			}
			up, _ := m.remote(target)
			return up
		}
		return dnsfo.Probe(ctx, target, r)
	}
	if k := r.Check.Kind; k == "tunnel" || k == "icmp" {
		return m.anyExitUp()
	}
	port, v6 := dnsfo.Port(r.Check), strings.Contains(target, ":")
	for _, f := range m.Client().Forwards {
		rs, err := forward.ParsePorts(f.Ports)
		if err != nil || f.Proto == "udp" || !inRanges(rs, port) || v6 && !f.V6() || !v6 && !f.V4() {
			continue
		}
		// an exit that is changing carriers gets the usual timeout
		for end := time.Now().Add(dnsfo.Timeout(r.Check)); ; {
			m.lmu.Lock()
			rt, closed := m.fwdRoute[f.ID], m.fwdClosed[f.ID]
			m.lmu.Unlock()
			if closed == "" && rt.Open(v6) {
				return true
			}
			if closed != "" || time.Now().After(end) || ctx.Err() != nil {
				return false
			}
			time.Sleep(200 * time.Millisecond)
		}
	}
	return dnsfo.Probe(ctx, target, r)
}

func (m *Manager) anyExitUp() bool {
	for _, st := range m.States() {
		for _, c := range st.Carriers {
			if c.Up && c.Name == st.Active {
				return true
			}
		}
	}
	return false
}

// isSelf reports whether target is one of this server's addresses. Behind a
// provider's NAT the public one is on no interface, but the exits know it.
func (m *Manager) isSelf(target string) bool {
	ip := net.ParseIP(target)
	if ip == nil {
		return false
	}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.Equal(ip) {
			return true
		}
	}
	for _, e := range m.Client().Exits {
		if ip.Equal(net.ParseIP(e.ID.PublicIP)) || ip.Equal(net.ParseIP(e.ID.PublicIP6)) {
			return true
		}
	}
	return false
}

// remoteByIP finds the watched server with this address and says whether it has
// an exit that works.
func (s *Server) remoteByIP(ip string) (up, known bool) {
	s.remotes.mu.Lock()
	defer s.remotes.mu.Unlock()
	for _, r := range s.panelCfg().Remotes {
		u, err := url.Parse(r.URL)
		if err != nil {
			continue
		}
		v := s.remotes.view[r.Name]
		if sameIP(u.Hostname(), ip) || sameIP(v.IP, ip) {
			known = true
			if v.OK && v.ExitsUp > 0 && time.Since(time.Unix(v.Checked, 0)) < 2*time.Minute {
				return true, true
			}
		}
	}
	return false, known
}

func sameIP(a, b string) bool {
	x := net.ParseIP(a)
	return x != nil && x.Equal(net.ParseIP(b))
}

// ---- the plan ----------------------------------------------------------------------

// dnsPlanView is the plan without secrets.
type dnsPlanView struct {
	Rev       string             `json:"rev"`
	Providers []dnsProviderView  `json:"providers"`
	Records   []config.DNSRecord `json:"records"`
	Askers    []string           `json:"askers"`
}

type dnsProviderView struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	URL    string `json:"url,omitempty"`
	Pin    string `json:"pin,omitempty"`
	Direct bool   `json:"direct,omitempty"`
}

// planRev changes with everything in the plan, the secrets too.
func planRev(p *config.DNSPlan) string {
	b, _ := json.Marshal(p)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:8])
}

// viewPlan shows addresses of webhooks to administrators only: some services put
// a secret in them.
func viewPlan(p *config.DNSPlan, admin bool) dnsPlanView {
	v := dnsPlanView{Rev: planRev(p), Providers: []dnsProviderView{}, Records: []config.DNSRecord{}, Askers: []string{}}
	if p == nil {
		return v
	}
	for _, x := range p.Providers {
		w := dnsProviderView{Name: x.Name, Kind: x.Kind, URL: x.URL, Pin: x.Pin, Direct: x.Direct}
		if u, err := url.Parse(x.URL); err != nil || !admin && x.URL != "" {
			w.URL, w.Pin = "", ""
			if err == nil {
				w.URL = u.Scheme + "://" + u.Host
			}
		}
		v.Providers = append(v.Providers, w)
	}
	v.Records = append(v.Records, p.Records...)
	for _, a := range p.Askers {
		v.Askers = append(v.Askers, a.Name)
	}
	return v
}

var errStale = errors.New("somebody changed the DNS settings in the meantime; open them again")

// SetDNSPlan checks, saves and uses a new plan. Empty secrets mean the ones that
// are there under the same name.
func (m *Manager) SetDNSPlan(rev string, p config.DNSPlan) error {
	m.dnsMu.Lock()
	defer m.dnsMu.Unlock()
	c := m.Client()
	old := c.DNSPlan()
	if rev != planRev(old) {
		return errStale
	}
	if old != nil {
		keepSecrets(old, &p)
	}
	if err := p.Check(); err != nil {
		return err
	}
	for _, r := range p.Records {
		if r.Check.Kind != "tunnel" || r.Asker != "" {
			continue
		}
		for _, t := range r.Targets {
			if m.isSelf(t.IP) {
				continue
			}
			if m.remote != nil {
				if _, known := m.remote(t.IP); known {
					continue
				}
			}
			return fmt.Errorf("record %s: the tunnels of %s can only be seen if that server's panel is on the page Servers", r.Name, t.IP)
		}
	}
	np := &p
	if len(p.Providers)+len(p.Records)+len(p.Askers) == 0 {
		np = nil
	}
	if err := m.Update(func(c *config.Client) error { c.Names, c.DNS = np, nil; return nil }); err != nil {
		return err
	}
	if m.dnsOn { // otherwise startDNS does it in a moment
		m.useDNS()
	}
	return nil
}

func keepSecrets(old, p *config.DNSPlan) {
	for i := range p.Providers {
		x := &p.Providers[i]
		// a token goes only to the service it was given for
		if o, ok := old.Provider(x.Name); ok && x.Token == "" && o.Kind == x.Kind {
			x.Token = o.Token
		}
	}
	for i := range p.Askers {
		a := &p.Askers[i]
		for _, o := range old.Askers {
			if a.Secret == "" && o.Name == a.Name {
				a.Secret = o.Secret
			}
		}
	}
}

// dnsRoutes serves the page of the DNS failover. Changes are for administrators,
// see tokenAllowed.
func (s *Server) dnsRoutes(api *http.ServeMux) {
	m := s.M
	m.remote = s.remoteByIP
	api.HandleFunc("GET /api/dns", func(w http.ResponseWriter, r *http.Request) {
		st, c := m.DNSStatus(), m.Client()
		out := map[string]any{"enabled": false, "plan": viewPlan(c.DNSPlan(), caller(r).Role == "admin"), "state": st, "history": m.dns.History(), "way": m.dnsWay.Last()}
		if o := oldStatus(st); o != nil {
			out["enabled"], out["status"] = true, o
		}
		jsonOut(w, 200, out)
	})
	api.HandleFunc("POST /api/dns", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Rev string `json:"rev"`
			config.DNSPlan
		}
		if !decode(w, r, &q, 256<<10) {
			return
		}
		if err := m.SetDNSPlan(q.Rev, q.DNSPlan); errors.Is(err, errStale) {
			errOut(w, 409, err)
		} else {
			reply(w, err)
		}
	})
	// tries an account or a webhook before or after it is saved
	api.HandleFunc("POST /api/dns/test", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			config.DNSProvider
			Zone string `json:"zone"`
		}
		if !decode(w, r, &q, 16<<10) {
			return
		}
		one := config.DNSPlan{Providers: []config.DNSProvider{q.DNSProvider}}
		c := m.Client()
		if old := c.DNSPlan(); old != nil {
			keepSecrets(old, &one)
		}
		if err := one.Check(); err != nil {
			errOut(w, 400, err)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 50*time.Second)
		defer cancel()
		err := m.dns.Try(ctx, one.Providers[0], strings.ToLower(strings.TrimSpace(q.Zone)))
		if e := (errUnpinned{}); errors.As(err, &e) {
			jsonOut(w, 400, map[string]any{"error": e.Error(), "pin": e.pin})
			return
		}
		if err != nil {
			msg := err.Error()
			if t := one.Providers[0].Token; t != "" {
				msg = strings.ReplaceAll(msg, t, "***")
			}
			errOut(w, 400, errors.New(msg))
			return
		}
		out := map[string]any{"ok": true}
		if k := q.Kind; k != "webhook" && k != "manual" && !q.Direct {
			out["way"] = m.dnsWay.Last()
		}
		jsonOut(w, 200, out)
	})
	act := func(path string, fn func(key, typ, ip string) error) {
		api.HandleFunc("POST /api/dns/"+path, func(w http.ResponseWriter, r *http.Request) {
			var q struct{ Key, Type, IP string }
			if !decode(w, r, &q, 4096) {
				return
			}
			reply(w, fn(q.Key, q.Type, q.IP))
		})
	}
	act("move", m.dns.Move)
	act("done", func(k, t, _ string) error { return m.dns.Done(k, t) })
	api.HandleFunc("POST /api/dns/key", func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 32)
		rand.Read(b)
		jsonOut(w, 200, map[string]any{"key": hex.EncodeToString(b)})
	})
}

// dnsHook takes the signed messages of other servers (dnsfo.Order). It needs no
// login: the signature is the key, and it opens nothing but the records that name
// the server that signed.
func (s *Server) dnsHook(w http.ResponseWriter, r *http.Request) {
	c := s.M.Client()
	p := c.DNSPlan()
	if p == nil || len(p.Askers) == 0 {
		http.NotFound(w, r)
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if s.locked(ip) > 0 {
		errOut(w, 429, errors.New("too many bad signatures"))
		return
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<10))
	if err != nil {
		errOut(w, 413, errors.New("too long"))
		return
	}
	who, o, err := dnsfo.Verify(b, r.Header.Get(dnsfo.SignHeader), p.Askers, time.Now())
	if err != nil {
		if errors.Is(err, dnsfo.ErrSignature) {
			s.failed(ip)
		}
		errOut(w, 403, err)
		return
	}
	code := 200
	switch o.Event {
	case "dns-test":
	case "dns":
		ctx, cancel := context.WithTimeout(r.Context(), 50*time.Second)
		defer cancel()
		if err = s.M.dns.Obey(ctx, who, o); err != nil {
			code = 502
		}
	default:
		code, err = 400, errors.New("unknown event")
	}
	if o.Event != "dns-test" {
		s.audit.add(AuditEntry{T: time.Now().Unix(), Who: "dns:" + who, IP: ip, Action: "dns " + o.Type + " " + config.SafeName(o.Name), Status: code})
	}
	if err != nil {
		errOut(w, code, err)
		return
	}
	jsonOut(w, 200, okJSON)
}
