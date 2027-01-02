package panel

import (
	"context"
	"crypto/tls"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"lane/internal/config"
	"lane/internal/six"
	"lane/internal/sup"
)

//go:embed web
var webFS embed.FS

const cookieName = "fl_session"

type Server struct {
	M       *Manager
	Logs    *Ring
	Cfg     config.Panel // used when the config has no panel section (tests)
	Version string

	mu       sync.Mutex
	sessions map[string]*session
	locks    map[string]*lock
	steps    map[string]int64 // newest two-step code each account signed in with
	tickets  map[string]termTicket
	terms    atomic.Int32 // open web terminals
	audit    *auditLog
	paths    chan struct{} // the path test that runs
	bot      *tgBot
	remotes  remotes
	fleet    fleetState
	nodes    nodeState
	health   healthState
	latest   latest
	inner    func(http.ResponseWriter, *http.Request, who) // the API as an account, after sign-in

	handlerOnce sync.Once
	handler     http.Handler
}

func (s *Server) panelCfg() config.Panel {
	s.M.mu.Lock()
	defer s.M.mu.Unlock()
	if p := s.M.f.Client.Panel; p != nil {
		return clonePanel(*p)
	}
	return s.Cfg
}

func (s *Server) editPanel(fn func(p *config.Panel) error) error {
	return s.M.Update(func(c *config.Client) error {
		if c.Panel == nil {
			p := s.Cfg
			c.Panel = &p
		}
		return fn(c.Panel)
	})
}

func jsonOut(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(lists(v))
}

// lists makes empty lists of nil ones, which JSON would write as null: the pages
// read their length.
func lists(v any) any {
	if m, ok := v.(map[string]any); ok {
		out := make(map[string]any, len(m))
		for k, x := range m {
			out[k] = lists(x)
		}
		return out
	}
	if r := reflect.ValueOf(v); r.Kind() == reflect.Slice && r.IsNil() && r.Type().Elem().Kind() != reflect.Uint8 {
		return reflect.MakeSlice(r.Type(), 0, 0).Interface()
	}
	return v
}

func errOut(w http.ResponseWriter, code int, err error) {
	jsonOut(w, code, map[string]string{"error": err.Error()})
}

var okJSON = map[string]bool{"ok": true}

func decode(w http.ResponseWriter, r *http.Request, v any, limit int64) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(v); err != nil && err != io.EOF {
		errOut(w, 400, errors.New("bad request"))
		return false
	}
	return true
}

// body reads a small JSON request, for handlers that return their error.
func body(r *http.Request, v any) error {
	if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(v) != nil {
		return errors.New("bad request")
	}
	return nil
}

func reply(w http.ResponseWriter, err error) {
	if err != nil {
		errOut(w, 400, err)
		return
	}
	jsonOut(w, 200, okJSON)
}

// ---- API tokens -----------------------------------------------------------------

// tokenScope returns the scope of a valid bearer token ("" = none).
func (s *Server) tokenScope(r *http.Request) (string, string, bool) {
	a := r.Header.Get("Authorization")
	if !strings.HasPrefix(a, "Bearer ") {
		return "", "", false
	}
	tok := strings.TrimSpace(strings.TrimPrefix(a, "Bearer "))
	var scope, name string
	s.M.Update(func(c *config.Client) error {
		if c.Panel == nil {
			return errors.New("no panel")
		}
		for i, t := range c.Panel.Tokens {
			if hashOf(t.Hash, c.Panel.Pepper, tok) {
				scope, name = t.Scope, t.Name
				if s.M.f.Schema >= config.SchemaSecrets && !strings.HasPrefix(t.Hash, hashV2) {
					c.Panel.Tokens[i].Hash, c.Panel.Tokens[i].LastUsed = newHash(c.Panel, tok), time.Now().Unix()
					return nil
				}
				if time.Now().Unix()-t.LastUsed > 60 {
					c.Panel.Tokens[i].LastUsed = time.Now().Unix()
					return nil
				}
				return errors.New("unchanged") // skip the save
			}
		}
		return errors.New("no token")
	})
	return scope, name, scope != ""
}

// tokenAllowed: what a token with scope may do. No token reaches the
// panel's own settings, backups, tokens, notifications or updates.
func tokenAllowed(scope, method, path string) bool {
	for _, p := range []string{"/api/settings", "/api/backup", "/api/tokens", "/api/telegram", "/api/update", "/api/system", "/api/logout", "/api/users", "/api/me", "/api/audit", "/api/servers", "/api/fleet", "/api/nodes", "/api/term", "/api/health", "/api/alerts"} {
		if strings.HasPrefix(path, p) {
			return false
		}
	}
	if method == http.MethodGet {
		return true
	}
	if strings.HasPrefix(path, "/api/exits/") && (strings.HasSuffix(path, "/approve") || strings.Contains(path, "/carriers")) {
		return false // the decision of a person
	}
	if strings.HasPrefix(path, "/api/dns") {
		return false // it decides where every user goes
	}
	switch scope {
	case "full":
		return true
	case "ports":
		return strings.HasPrefix(path, "/api/forwards") || strings.HasPrefix(path, "/api/profiles") || path == "/api/traffic/reset"
	}
	return false
}

// ---- handler --------------------------------------------------------------------

// Handler returns the panel's HTTP handler, the same one every time.
func (s *Server) Handler() http.Handler {
	s.handlerOnce.Do(func() { s.handler = s.newHandler() })
	return s.handler
}

func (s *Server) newHandler() http.Handler {
	if s.sessions == nil {
		s.sessions, s.locks = map[string]*session{}, map[string]*lock{}
		s.paths = make(chan struct{}, 1)
	}
	if s.audit == nil {
		s.audit = &auditLog{path: filepath.Join(s.M.dataDir, "audit.log")}
	}
	static, _ := fs.Sub(webFS, "web")
	files := http.FileServer(http.FS(static))
	root := http.NewServeMux()
	root.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		b, _ := fs.ReadFile(static, "index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(b)
	})
	root.Handle("GET /assets/", files)
	root.HandleFunc("POST /api/login", s.login)

	api := http.NewServeMux()
	s.routes(api)
	serve := func(w http.ResponseWriter, r *http.Request, c who) {
		r = r.WithContext(context.WithValue(r.Context(), whoKey{}, c))
		if r.Method == http.MethodGet {
			api.ServeHTTP(w, r)
			return
		}
		sw := &statusWriter{ResponseWriter: w, code: 200}
		api.ServeHTTP(sw, r)
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		name := c.Name
		if c.Role == "token" {
			name = "token:" + c.Name
		}
		s.audit.add(AuditEntry{T: time.Now().Unix(), Who: name, IP: ip, Action: r.Method + " " + r.URL.Path, Status: sw.code})
	}
	s.inner = func(w http.ResponseWriter, r *http.Request, c who) {
		if c.Role == "viewer" && !viewerAllowed(r.Method, r.URL.Path) {
			errOut(w, 403, errors.New("this account can only look"))
			return
		}
		serve(w, r, c)
	}
	root.Handle("/api/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if scope, name, ok := s.tokenScope(r); ok {
			if !tokenAllowed(scope, r.Method, r.URL.Path) {
				errOut(w, 403, errors.New("this token may not do that"))
				return
			}
			serve(w, r, who{Name: name, Role: "token", Scope: scope})
			return
		}
		if r.Header.Get("Authorization") != "" {
			errOut(w, 401, errors.New("invalid token"))
			return
		}
		ss, ok := s.session(r)
		if !ok {
			errOut(w, 401, errors.New("login required"))
			return
		}
		// CSRF: state-changing requests must carry a custom header (not settable cross-site without CORS)
		if r.Method != http.MethodGet && r.Header.Get("X-FastLane") != "1" {
			errOut(w, 403, errors.New("missing X-FastLane header"))
			return
		}
		s.inner(w, r, who{Name: ss.user, Role: ss.role})
	}))
	root.HandleFunc("GET /metrics", s.metrics)
	root.HandleFunc("POST /hook/dns", s.dnsHook)

	// the panel may live under a secret path
	h := http.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.center().Mine(r.TLS) { // one of our servers, not a browser
			s.center().ServeHTTP(w, r)
			return
		}
		if s.fleet.serveBlob(w, r) {
			return
		}
		base := strings.TrimRight(s.panelCfg().Path, "/")
		if base == "" {
			root.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == base {
			http.Redirect(w, r, base+"/", http.StatusFound)
			return
		}
		if !strings.HasPrefix(r.URL.Path, base+"/") {
			http.NotFound(w, r)
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = strings.TrimPrefix(r.URL.Path, base)
		root.ServeHTTP(w, r2)
	}))
	return securityHeaders(h)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if d := s.locked(ip); d > 0 {
		errOut(w, 429, fmt.Errorf("too many failed logins, wait %d minutes", int(d.Minutes())+1))
		return
	}
	var req struct{ User, Pass, Code string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req) != nil {
		errOut(w, 400, errors.New("bad request"))
		return
	}
	var a account
	err := s.guess(r.Context(), ip, func() (err error) { a, err = s.checkLogin(req.User, req.Pass, req.Code); return err })
	if st := guessStatus(err, 0); st != 0 {
		errOut(w, st, err)
		return
	}
	if err == errNeedCode {
		jsonOut(w, 401, map[string]any{"error": err.Error(), "need_code": true})
		return
	}
	if err != nil {
		time.Sleep(time.Second)
		s.M.logf("[panel] failed login from %s", ip)
		s.audit.add(AuditEntry{T: time.Now().Unix(), Who: req.User, IP: ip, Action: "login", Status: 401, Detail: err.Error()})
		errOut(w, 401, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: s.newSessionFor(a.name, a.role), Path: "/", HttpOnly: true,
		Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode, MaxAge: 12 * 3600})
	s.M.logf("[panel] login of %s from %s", a.name, ip)
	s.audit.add(AuditEntry{T: time.Now().Unix(), Who: a.name, IP: ip, Action: "login", Status: 200})
	jsonOut(w, 200, okJSON)
}

type whoKey struct{}

func caller(r *http.Request) who {
	c, _ := r.Context().Value(whoKey{}).(who)
	return c
}

func (s *Server) settingsView() SettingsReq {
	c := s.M.Client()
	return SettingsReq{CheckEvery: or(c.CheckEvery, "10s"), SpeedEvery: or(c.SpeedEvery, "1m"),
		SpeedTest: c.SpeedTest == nil || *c.SpeedTest, BudgetGB: orF(c.SpeedBudget, 0, sup.DefaultBudgetGB),
		SpeedBytes: orInt(c.SpeedBytes, 2<<20), Hysteresis: orF(c.Hysteresis, 1, 1.2), Strategy: or(c.Strategy, "fastest")}
}

var ranges = map[string]time.Duration{"1h": time.Hour, "6h": 6 * time.Hour, "24h": 24 * time.Hour, "7d": 7 * 24 * time.Hour,
	"30d": 30 * 24 * time.Hour, "90d": 90 * 24 * time.Hour, "all": 0}

// routes registers the API; Handler has checked session, role and CSRF header.
func (s *Server) routes(api *http.ServeMux) {
	m := s.M
	s.accountRoutes(api)
	s.healthRoutes(api)
	s.alertRoutes(api)
	s.benchRoutes(api)
	api.HandleFunc("POST /api/logout", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(cookieName); err == nil {
			s.mu.Lock()
			delete(s.sessions, c.Value)
			s.mu.Unlock()
		}
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		s.audit.add(AuditEntry{T: time.Now().Unix(), Who: caller(r).Name, IP: ip, Action: "logout", Status: 200})
		http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1})
		jsonOut(w, 200, okJSON)
	})
	api.Handle("GET /api/term", s.termWS())
	api.HandleFunc("POST /api/terminal/ticket", s.termTicketFor)
	api.HandleFunc("POST /api/terminal", func(w http.ResponseWriter, r *http.Request) {
		if caller(r).Role != "admin" {
			errOut(w, 403, errors.New("only an admin may change the web terminal"))
			return
		}
		var req struct{ On bool }
		if !decode(w, r, &req, 1024) {
			return
		}
		if req.On {
			errOut(w, 403, errors.New("the web terminal can only be turned on on the server itself: fastlane terminal on"))
			return
		}
		if err := ForbidTerminal(m.path); err != nil {
			errOut(w, 500, err)
			return
		}
		s.auditTerm(r, caller(r).Name, 200, "turned off")
		jsonOut(w, 200, okJSON)
	})
	s.dnsRoutes(api)
	// kept for older scripts
	api.HandleFunc("GET /api/risks", func(w http.ResponseWriter, r *http.Request) {
		out := map[string]map[string]string{}
		out["link"] = map[string]string{"fa": config.LinkText("fa"), "en": config.LinkText("en")}
		for _, k := range []string{config.RiskPlain, config.RiskRaw, config.RiskSpoof} {
			out[k] = map[string]string{"fa": config.RiskText(k, "fa"), "en": config.RiskText(k, "en")}
		}
		jsonOut(w, 200, out)
	})
	api.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, 200, map[string]any{"exits": m.States(), "settings": s.settingsView(), "now": time.Now()})
	})
	api.HandleFunc("GET /api/overview", func(w http.ResponseWriter, r *http.Request) {
		p := s.panelCfg()
		_, cpu := m.Met.Query("cpu", time.Hour, time.Now())
		_, rtt := m.Met.Query("rtt", time.Hour, time.Now())
		exits, fwds := m.Exits(), m.Forwards()
		jsonOut(w, 200, map[string]any{
			"version": s.Version, "node": m.Sys.Last(), "exits": exits, "forwards": fwds,
			"alerts":   alertCount(s.alerts(caller(r).Role == "admin", exits, fwds, time.Now())),
			"settings": s.settingsView(), "events": m.Note.Recent(), "now": time.Now().Unix(),
			"user": caller(r).Name, "role": caller(r).Role, "lang": or(p.Lang, "fa"), "service_uptime": int64(time.Since(m.start).Seconds()),
			"terminal": s.terminalOn(), "dns": m.dnsView(), "has_v6": six.Outside(),
			"cpu_hour": cpu, "rtt_hour": rtt, "nic_today": m.sum("nic", time.Now(), time.Now()),
			"nic_month": m.sum("nic", monthStart(time.Now()), time.Now()),
		})
	})
	api.HandleFunc("GET /api/logs", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, 200, s.Logs.Lines()) })
	api.HandleFunc("GET /api/events", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, 200, m.Note.Recent()) })

	// history
	api.HandleFunc("GET /api/history", func(w http.ResponseWriter, r *http.Request) {
		rng, ok := ranges[r.URL.Query().Get("range")]
		if !ok {
			rng = 24 * time.Hour
		}
		out := map[string]any{}
		for _, k := range strings.Split(r.URL.Query().Get("keys"), ",") {
			if k == "" || len(k) > 80 {
				continue
			}
			step, pts := m.Met.Query(k, rng, time.Now())
			out[k] = map[string]any{"step": step, "points": pts}
		}
		jsonOut(w, 200, out)
	})
	api.HandleFunc("GET /api/days", func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.URL.Query().Get("n"))
		if n < 1 || n > 1100 {
			n = 30
		}
		k := r.URL.Query().Get("key")
		jsonOut(w, 200, map[string]any{"rx": m.Met.Days(k+".rx", n, time.Now()), "tx": m.Met.Days(k+".tx", n, time.Now())})
	})
	api.HandleFunc("POST /api/traffic/reset", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ What string }
		if !decode(w, r, &req, 1024) {
			return
		}
		if req.What != "all" && !strings.HasPrefix(req.What, "exit.") && !strings.HasPrefix(req.What, "port.") && req.What != "nic" {
			errOut(w, 400, errors.New("reset what? all, nic, exit.NAME or port.ID"))
			return
		}
		m.ResetTraffic(req.What)
		jsonOut(w, 200, okJSON)
	})
	s.exitRoutes(api)
	s.carrierRoutes(api)
	s.forwardRoutes(api)
	s.profileRoutes(api)
	s.jobRoutes(api)
	s.settingsRoutes(api)
	s.tokenRoutes(api)
	s.telegramRoutes(api)
	s.systemRoutes(api)
}

func securityHeaders(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'")
		if strings.Contains(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "no-store")
		}
		h.ServeHTTP(w, r)
	})
}

// Serve runs the panel until ctx ends (TLS when a certificate is configured).
func (s *Server) Serve(ctx context.Context) error {
	p := s.panelCfg()
	srv := &http.Server{Addr: p.Listen, Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	s.startBot()
	go s.nodeLoop(ctx)
	go s.nodeListen(ctx)
	go func() { <-ctx.Done(); srv.Close() }()
	if p.CertPEM != "" {
		cert, err := tls.X509KeyPair([]byte(p.CertPEM), []byte(p.KeyPEM))
		if err != nil {
			return err
		}
		l, err := net.Listen("tcp", p.Listen)
		if err != nil {
			return err
		}
		tc := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12, NextProtos: []string{"h2", "http/1.1"}}
		if p.Domain != "" {
			tc.GetCertificate = s.acmeCerts(ctx, p, &cert)
		}
		tc.GetCertificate = s.fleet.certFor(tc.GetCertificate)
		tc.GetConfigForClient = s.center().TLS
		srv.TLSConfig = tc
		err = srv.Serve(newSniffListener(l, tc))
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
	err := srv.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
