package panel

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"lane/internal/safehttp"

	"golang.org/x/crypto/bcrypt"

	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/notify"
)

// settingsRoutes serves the settings and the panel itself.
func (s *Server) settingsRoutes(api *http.ServeMux) {
	m := s.M
	api.HandleFunc("POST /api/settings", func(w http.ResponseWriter, r *http.Request) {
		var req SettingsReq
		if !decode(w, r, &req, 4096) {
			return
		}
		reply(w, m.ApplySettings(req))
	})
	api.HandleFunc("GET /api/settings/panel", func(w http.ResponseWriter, r *http.Request) {
		p := s.panelCfg()
		jsonOut(w, 200, map[string]any{"user": p.User, "listen": p.Listen, "path": p.Path, "lang": or(p.Lang, "fa"), "tls": p.CertPEM != "", "fingerprint": fingerprint(p.CertPEM), "domain": p.Domain, "acme_email": p.ACMEEmail})
	})
	api.HandleFunc("POST /api/settings/password", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Old, New string }
		if !decode(w, r, &req, 4096) {
			return
		}
		p := s.panelCfg()
		if bcrypt.CompareHashAndPassword([]byte(p.PassHash), []byte(req.Old)) != nil {
			errOut(w, 400, errors.New("current password is wrong"))
			return
		}
		h, err := hashPassword(req.New)
		if err != nil {
			errOut(w, 400, err)
			return
		}
		err = s.editPanel(func(p *config.Panel) error { p.PassHash = h; return nil })
		if err == nil {
			s.dropSessionsOf(p.User)
			m.logf("[panel] password changed")
		}
		reply(w, err)
	})
	api.HandleFunc("POST /api/settings/domain", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain, Email string
			Force         bool
		}
		if !decode(w, r, &req, 1024) {
			return
		}
		dom := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(req.Domain), "."))
		if dom != "" {
			if !domainRe.MatchString(dom) {
				errOut(w, 400, errors.New("a domain looks like panel.example.com"))
				return
			}
			if err := checkDomain(r.Context(), dom, localIPs()); err != nil && !req.Force {
				jsonOut(w, 400, map[string]any{"error": err.Error(), "can_force": true})
				return
			}
		}
		err := s.editPanel(func(p *config.Panel) error { p.Domain, p.ACMEEmail = dom, strings.TrimSpace(req.Email); return nil })
		if err != nil {
			errOut(w, 400, err)
			return
		}
		m.logf("[panel] domain set to %q: restarting the panel", dom)
		jsonOut(w, 200, map[string]any{"ok": true, "restart": true})
		go restartSoon()
	})
	api.HandleFunc("POST /api/settings/user", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ User string }
		if !decode(w, r, &req, 1024) {
			return
		}
		u := strings.TrimSpace(req.User)
		if len(u) < 3 || len(u) > 32 || strings.ContainsAny(u, " \t\"'<>") {
			errOut(w, 400, errors.New("username must be 3 to 32 characters without spaces"))
			return
		}
		var old string
		err := s.editPanel(func(p *config.Panel) error {
			for _, x := range p.Users {
				if x.Name == u {
					return errors.New("this name is taken")
				}
			}
			old, p.User = p.User, u
			return nil
		})
		if err == nil {
			s.renameSessions(old, u)
		}
		reply(w, err)
	})
	api.HandleFunc("POST /api/settings/lang", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Lang string }
		if !decode(w, r, &req, 1024) {
			return
		}
		if req.Lang != "fa" && req.Lang != "en" {
			errOut(w, 400, errors.New("fa or en"))
			return
		}
		reply(w, s.editPanel(func(p *config.Panel) error { p.Lang = req.Lang; return nil }))
	})
	api.HandleFunc("POST /api/settings/access", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Port int
			Path string
		}
		if !decode(w, r, &req, 1024) {
			return
		}
		if req.Port < 1024 || req.Port > 65535 || req.Port == speedPort {
			errOut(w, 400, errors.New("port must be between 1024 and 65535"))
			return
		}
		path := "/" + strings.Trim(req.Path, "/ ")
		if path == "/" {
			path = ""
		} else if len(path) < 5 || len(path) > 64 || strings.ContainsAny(path[1:], "/?#% \"'<>") {
			errOut(w, 400, errors.New("secret path: 4 to 63 letters or digits"))
			return
		}
		for _, f := range m.Client().Forwards {
			if rs, _ := forward.ParsePorts(f.Ports); inRanges(rs, req.Port) {
				errOut(w, 400, fmt.Errorf("port %d is forwarded", req.Port))
				return
			}
		}
		cur := s.panelCfg()
		host, oldPort, _ := net.SplitHostPort(cur.Listen)
		if oldPort != strconv.Itoa(req.Port) {
			l, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(req.Port)))
			if err != nil {
				errOut(w, 400, fmt.Errorf("port %d is in use", req.Port))
				return
			}
			l.Close()
		}
		err := s.editPanel(func(p *config.Panel) error {
			p.Listen, p.Path = net.JoinHostPort(host, strconv.Itoa(req.Port)), path
			return nil
		})
		if err != nil {
			errOut(w, 400, err)
			return
		}
		m.logf("[panel] address changed to port %d, path %q: restarting", req.Port, path)
		jsonOut(w, 200, map[string]any{"ok": true, "restart": oldPort != strconv.Itoa(req.Port)})
		if oldPort != strconv.Itoa(req.Port) {
			go restartSoon()
		}
	})
}

// tokenRoutes serves API tokens and the webhook.
func (s *Server) tokenRoutes(api *http.ServeMux) {
	m := s.M
	api.HandleFunc("GET /api/tokens", func(w http.ResponseWriter, r *http.Request) {
		ts := s.panelCfg().Tokens
		out := make([]map[string]any, 0, len(ts))
		for _, t := range ts {
			out = append(out, map[string]any{"name": t.Name, "scope": t.Scope, "created": t.Created, "last_used": t.LastUsed})
		}
		jsonOut(w, 200, out)
	})
	api.HandleFunc("POST /api/tokens", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Name, Scope string }
		if !decode(w, r, &req, 1024) {
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" || len(req.Name) > 40 || (req.Scope != "read" && req.Scope != "ports" && req.Scope != "full") {
			errOut(w, 400, errors.New("give a name (40 characters at most) and a scope: read, ports or full"))
			return
		}
		b := make([]byte, 24)
		rand.Read(b)
		tok := "fl_" + base64.RawURLEncoding.EncodeToString(b)
		err := s.editPanel(func(p *config.Panel) error {
			for _, t := range p.Tokens {
				if t.Name == req.Name {
					return errors.New("a token with this name exists")
				}
			}
			if len(p.Tokens) >= 50 {
				return errors.New("50 tokens at most")
			}
			p.Tokens = append(p.Tokens, config.Token{Name: req.Name, Hash: newHash(p, tok), Scope: req.Scope, Created: time.Now().Unix()})
			return nil
		})
		if err != nil {
			errOut(w, 400, err)
			return
		}
		m.logf("[panel] API token %q created (%s)", req.Name, req.Scope)
		jsonOut(w, 200, map[string]string{"token": tok})
	})
	api.HandleFunc("POST /api/tokens/remove", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Name string }
		if !decode(w, r, &req, 1024) {
			return
		}
		reply(w, s.editPanel(func(p *config.Panel) error {
			var keep []config.Token
			for _, t := range p.Tokens {
				if t.Name != req.Name {
					keep = append(keep, t)
				}
			}
			p.Tokens = keep
			return nil
		}))
	})

	// webhook
	api.HandleFunc("GET /api/settings/webhook", func(w http.ResponseWriter, r *http.Request) {
		h := s.panelCfg().Webhook
		if h == nil {
			h = &config.Webhook{}
		}
		jsonOut(w, 200, map[string]any{"url": h.URL, "has_secret": h.Secret != ""})
	})
	api.HandleFunc("POST /api/settings/webhook", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ URL, Secret string }
		if !decode(w, r, &req, 4096) {
			return
		}
		err := s.editPanel(func(p *config.Panel) error {
			if req.URL == "" {
				p.Webhook = nil
				return nil
			}
			u, err := url.Parse(req.URL)
			if err != nil {
				return errors.New("bad address")
			}
			if err := safehttp.Check(u); err != nil && (p.Webhook == nil || p.Webhook.URL != req.URL) { // an old one may stay
				return err
			}
			sec := req.Secret
			if sec == "" && p.Webhook != nil {
				sec = p.Webhook.Secret
			}
			if len(sec) < 16 {
				return errors.New("signing secret: 16 characters at least")
			}
			p.Webhook = &config.Webhook{URL: req.URL, Secret: sec}
			return nil
		})
		if err == nil {
			m.configureNotify()
		}
		reply(w, err)
	})
	api.HandleFunc("POST /api/settings/webhook/test", func(w http.ResponseWriter, r *http.Request) {
		h := s.panelCfg().Webhook
		if h == nil {
			errOut(w, 400, errors.New("no webhook set"))
			return
		}
		reply(w, m.Note.TestWebhook(notify.Webhook{URL: h.URL, Secret: h.Secret}))
	})
}
