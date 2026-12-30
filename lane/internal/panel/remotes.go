package panel

// Servers: watch other FastLane panels from this one. Each is reached with
// an API token of that panel. A certificate that a public CA vouches for is
// accepted as usual. Panels mostly have self-signed ones: then the admin
// compares the fingerprint when adding the server, and only that certificate is
// accepted. The token is never sent before the certificate is known to be right.

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"time"

	"lane/internal/config"
	"lane/internal/notify"
	"lane/internal/safehttp"
)

type RemoteView struct {
	Name     string   `json:"name"`
	URL      string   `json:"url"`
	OK       bool     `json:"ok"`
	Error    string   `json:"error,omitempty"`
	Checked  int64    `json:"checked"`
	Version  string   `json:"version,omitempty"`
	Host     string   `json:"host,omitempty"`
	IP       string   `json:"ip,omitempty"`
	CPU      float64  `json:"cpu"`
	MemUsed  float64  `json:"mem_used"`
	MemTotal float64  `json:"mem_total"`
	Uptime   int64    `json:"uptime"`
	RxBps    float64  `json:"rx_bps"`
	TxBps    float64  `json:"tx_bps"`
	Today    RT       `json:"today"`
	ExitsUp  int      `json:"exits_up"`
	Exits    int      `json:"exits"`
	Ports    int      `json:"ports"`
	Closed   int      `json:"ports_closed"`
	Down     []string `json:"down,omitempty"` // exits that are down
}

type remotes struct {
	mu   sync.Mutex
	view map[string]RemoteView
}

func pinOf(c *x509.Certificate) string {
	h := sha256.Sum256(c.Raw)
	return hex.EncodeToString(h[:])
}

// fingerprint is what another panel shows when this one is added there.
func fingerprint(certPEM string) string {
	b, _ := pem.Decode([]byte(certPEM))
	if b == nil {
		return ""
	}
	h := sha256.Sum256(b.Bytes)
	return hex.EncodeToString(h[:])
}

// errUnpinned: the panel's certificate is one nobody vouches for.
type errUnpinned struct{ pin string }

func (e errUnpinned) Error() string {
	return "this panel's certificate is not known yet; its fingerprint is " + e.pin
}

// remoteClient trusts public CAs and, failing that, only the pinned
// certificate. InsecureSkipVerify only replaces Go's check by the one below,
// which runs before anything is sent.
func remoteClient(host, pin string) *http.Client {
	tc := &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12,
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return errors.New("no certificate")
			}
			leaf := cs.PeerCertificates[0]
			inter := x509.NewCertPool()
			for _, c := range cs.PeerCertificates[1:] {
				inter.AddCert(c)
			}
			if _, err := leaf.Verify(x509.VerifyOptions{DNSName: host, Intermediates: inter}); err == nil {
				return nil
			}
			if pin == "" {
				return errUnpinned{pinOf(leaf)}
			}
			if pinOf(leaf) == pin {
				return nil
			}
			return errors.New("the server's certificate changed; remove and add it again if that was expected")
		}}
	return &http.Client{Timeout: 10 * time.Second, CheckRedirect: safehttp.Redirects(3), Transport: &http.Transport{TLSClientConfig: tc, Proxy: nil, TLSHandshakeTimeout: 8 * time.Second}}
}

// fetchRemote reads the other panel's overview.
func fetchRemote(ctx context.Context, r config.Remote) (RemoteView, error) {
	v := RemoteView{Name: r.Name, URL: r.URL, Checked: time.Now().Unix()}
	u, err := url.Parse(r.URL)
	if err != nil || u.Host == "" {
		return v, errors.New("bad address")
	}
	if ip, _ := netip.ParseAddr(u.Hostname()); u.Scheme != "https" && !ip.IsLoopback() {
		return v, errors.New("only https:// is allowed: the token would cross the network in the clear")
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", strings.TrimRight(r.URL, "/")+"/api/overview", nil)
	req.Header.Set("Authorization", "Bearer "+r.Token)
	res, err := remoteClient(u.Hostname(), r.Pin).Do(req)
	if err != nil {
		if e := (errUnpinned{}); errors.As(err, &e) {
			return v, e
		}
		msg := err.Error()
		if i := strings.LastIndex(msg, ": "); i > 0 && strings.Contains(msg, "certificate changed") {
			msg = msg[i+2:]
		}
		return v, errors.New(msg)
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		return v, errors.New("the token was refused")
	}
	if res.StatusCode != 200 {
		return v, fmt.Errorf("HTTP %d (is the address the panel's, with its secret path?)", res.StatusCode)
	}
	var o struct {
		Version string `json:"version"`
		Node    struct {
			Host     string  `json:"host"`
			IP       string  `json:"ip"`
			CPU      float64 `json:"cpu"`
			MemUsed  float64 `json:"mem_used"`
			MemTotal float64 `json:"mem_total"`
			Uptime   int64   `json:"uptime"`
			RxBps    float64 `json:"rx_bps"`
			TxBps    float64 `json:"tx_bps"`
		} `json:"node"`
		Exits []struct {
			Name     string `json:"name"`
			Health   string `json:"health"`
			Disabled bool   `json:"disabled"`
		} `json:"exits"`
		Forwards []struct {
			Closed string `json:"closed"`
		} `json:"forwards"`
		NicToday RT `json:"nic_today"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&o); err != nil {
		return v, errors.New("this does not look like a FastLane panel")
	}
	n := o.Node
	v.OK, v.Version, v.Host, v.IP, v.CPU, v.MemUsed, v.MemTotal, v.Uptime, v.RxBps, v.TxBps, v.Today =
		true, o.Version, n.Host, n.IP, n.CPU, n.MemUsed, n.MemTotal, n.Uptime, n.RxBps, n.TxBps, o.NicToday
	for _, e := range o.Exits {
		if e.Disabled {
			continue
		}
		v.Exits++
		if e.Health == "ok" || e.Health == "degraded" {
			v.ExitsUp++
		} else {
			v.Down = append(v.Down, e.Name)
		}
	}
	v.Ports = len(o.Forwards)
	for _, f := range o.Forwards {
		if f.Closed != "" {
			v.Closed++
		}
	}
	return v, nil
}

func (s *Server) remoteLoop(ctx context.Context) {
	prev := map[string]bool{}
	for {
		rs := s.panelCfg().Remotes
		var wg sync.WaitGroup
		for _, r := range rs {
			wg.Add(1)
			go func(r config.Remote) {
				defer wg.Done()
				cctx, cancel := context.WithTimeout(ctx, 12*time.Second)
				v, err := fetchRemote(cctx, r)
				cancel()
				if err != nil {
					v.Error = err.Error()
				}
				s.remotes.mu.Lock()
				if s.remotes.view == nil {
					s.remotes.view = map[string]RemoteView{}
				}
				s.remotes.view[r.Name] = v
				was, known := prev[r.Name]
				prev[r.Name] = v.OK
				s.remotes.mu.Unlock()
				if known && was != v.OK {
					to, fa := "up", "دوباره در دسترس است"
					if !v.OK {
						to, fa = "down", "در دسترس نیست: "+v.Error
					}
					s.M.Note.Send(notify.Event{Kind: "server", Exit: r.Name, To: to,
						Text:   fmt.Sprintf("server %s is %s", r.Name, map[bool]string{true: "reachable again", false: "unreachable: " + v.Error}[v.OK]),
						TextFa: "سرور " + r.Name + " " + fa})
				}
			}(r)
		}
		wg.Wait()
		select {
		case <-ctx.Done():
			return
		case <-time.After(20 * time.Second):
		}
	}
}

func (s *Server) remoteRoutes(api *http.ServeMux) {
	api.HandleFunc("GET /api/servers", func(w http.ResponseWriter, r *http.Request) {
		out := []RemoteView{}
		s.remotes.mu.Lock()
		for _, rc := range s.panelCfg().Remotes {
			v, ok := s.remotes.view[rc.Name]
			if !ok {
				v = RemoteView{Name: rc.Name, URL: rc.URL}
			}
			out = append(out, v)
		}
		s.remotes.mu.Unlock()
		jsonOut(w, 200, out)
	})
	api.HandleFunc("POST /api/servers", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Name, URL, Token, Pin string }
		if !decode(w, r, &req, 4096) {
			return
		}
		req.Name, req.URL, req.Token = strings.TrimSpace(req.Name), strings.TrimSpace(req.URL), strings.TrimSpace(req.Token)
		if !nameRe.MatchString(req.Name) {
			errOut(w, 400, errors.New("name: 2-32 letters, digits, dot, dash or underscore"))
			return
		}
		u, err := url.Parse(req.URL)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			errOut(w, 400, errors.New("the address looks like https://1.2.3.4:2244/secret-path/"))
			return
		}
		if !strings.HasPrefix(req.Token, "fl_") {
			errOut(w, 400, errors.New("paste an API token of that panel (Settings, API and tokens)"))
			return
		}
		rc := config.Remote{Name: req.Name, URL: strings.TrimRight(req.URL, "/") + "/", Token: req.Token,
			Pin: strings.ToLower(strings.NewReplacer(":", "", " ", "").Replace(req.Pin))}
		v, err := fetchRemote(r.Context(), rc)
		if e := (errUnpinned{}); errors.As(err, &e) {
			jsonOut(w, 409, map[string]string{"error": e.Error(), "pin": e.pin})
			return
		}
		if err != nil {
			errOut(w, 400, fmt.Errorf("cannot reach that panel: %v", err))
			return
		}
		err = s.editPanel(func(p *config.Panel) error {
			for _, x := range p.Remotes {
				if x.Name == rc.Name {
					return errors.New("this name is taken")
				}
			}
			if len(p.Remotes) >= 50 {
				return errors.New("50 servers at most")
			}
			p.Remotes = append(p.Remotes, rc)
			return nil
		})
		if err != nil {
			errOut(w, 400, err)
			return
		}
		s.remotes.mu.Lock()
		if s.remotes.view == nil {
			s.remotes.view = map[string]RemoteView{}
		}
		s.remotes.view[rc.Name] = v
		s.remotes.mu.Unlock()
		jsonOut(w, 200, v)
	})
	api.HandleFunc("POST /api/servers/remove", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Name string }
		if !decode(w, r, &req, 1024) {
			return
		}
		reply(w, s.editPanel(func(p *config.Panel) error {
			for i, x := range p.Remotes {
				if x.Name == req.Name {
					p.Remotes = append(p.Remotes[:i], p.Remotes[i+1:]...)
					return nil
				}
			}
			return errors.New("no such server")
		}))
	})
}
