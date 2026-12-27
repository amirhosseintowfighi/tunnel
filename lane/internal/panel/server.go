package panel

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"embed"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/notify"
	"lane/internal/ops"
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
	bot      *tgBot
	remotes  remotes
	inner    func(http.ResponseWriter, *http.Request, who) // the API as an account, after sign-in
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
	for _, p := range []string{"/api/settings", "/api/backup", "/api/tokens", "/api/telegram", "/api/update", "/api/system", "/api/logout", "/api/users", "/api/me", "/api/audit", "/api/servers", "/api/term"} {
		if strings.HasPrefix(path, p) {
			return false
		}
	}
	if method == http.MethodGet {
		return true
	}
	if strings.HasPrefix(path, "/api/exits/") && strings.HasSuffix(path, "/approve") {
		return false // the decision of a person
	}
	switch scope {
	case "full":
		return true
	case "ports":
		return strings.HasPrefix(path, "/api/forwards") || path == "/api/traffic/reset"
	}
	return false
}

// ---- handler --------------------------------------------------------------------

// Handler returns the panel's HTTP handler.
func (s *Server) Handler() http.Handler {
	if s.sessions == nil {
		s.sessions, s.locks = map[string]*session{}, map[string]*lock{}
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

	// the panel may live under a secret path
	h := http.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	a, err := s.checkLogin(req.User, req.Pass, req.Code)
	if err == errNeedCode {
		jsonOut(w, 401, map[string]any{"error": err.Error(), "need_code": true})
		return
	}
	if err != nil {
		s.failed(ip)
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

func (s *Server) routes(api *http.ServeMux) {
	m := s.M
	s.accountRoutes(api)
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
	api.HandleFunc("GET /api/dns", func(w http.ResponseWriter, r *http.Request) {
		if st, ok := m.DNSStatus(); ok {
			jsonOut(w, 200, map[string]any{"enabled": true, "status": st})
		} else {
			jsonOut(w, 200, map[string]any{"enabled": false})
		}
	})
	// kept for older scripts
	api.HandleFunc("GET /api/risks", func(w http.ResponseWriter, r *http.Request) {
		out := map[string]map[string]string{}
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
		jsonOut(w, 200, map[string]any{
			"version": s.Version, "node": m.Sys.Last(), "exits": m.Exits(), "forwards": m.Forwards(),
			"settings": s.settingsView(), "events": m.Note.Recent(), "now": time.Now().Unix(),
			"user": caller(r).Name, "role": caller(r).Role, "lang": or(p.Lang, "fa"), "service_uptime": int64(time.Since(m.start).Seconds()),
			"terminal": s.terminalOn(), "dns": m.dnsView(),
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

	// exits
	exitAct := func(path string, fn func(name string, w http.ResponseWriter, r *http.Request) error) {
		api.HandleFunc("POST /api/exits/{name}/"+path, func(w http.ResponseWriter, r *http.Request) { reply(w, fn(r.PathValue("name"), w, r)) })
	}
	exitAct("pin", func(n string, w http.ResponseWriter, r *http.Request) error {
		var req struct{ Carrier string }
		if err := body(r, &req); err != nil {
			return err
		}
		sp, err := m.Sup(n)
		if err == nil {
			err = sp.Pin(req.Carrier)
		}
		return err
	})
	exitAct("test", func(n string, w http.ResponseWriter, r *http.Request) error {
		sp, err := m.Sup(n)
		if err == nil {
			sp.TestNow()
		}
		return err
	})
	exitAct("routing", func(n string, w http.ResponseWriter, r *http.Request) error {
		var req struct{ Sources, Dests string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req) != nil {
			return errors.New("bad request")
		}
		src, err1 := cidrs(req.Sources)
		dst, err2 := cidrs(req.Dests)
		if err := errors.Join(err1, err2); err != nil {
			return err
		}
		return m.SetRouting(n, src, dst)
	})
	exitAct("enable", func(n string, w http.ResponseWriter, r *http.Request) error {
		var req struct{ On bool }
		if !decode(w, r, &req, 1024) {
			return nil
		}
		return m.SetEnabled(n, req.On)
	})
	exitAct("restart", func(n string, w http.ResponseWriter, r *http.Request) error { return m.Restart(n) })
	exitAct("label", func(n string, w http.ResponseWriter, r *http.Request) error {
		var req struct{ Label string }
		if err := body(r, &req); err != nil {
			return err
		}
		return m.SetLabel(n, req.Label)
	})
	exitAct("approve", func(n string, w http.ResponseWriter, r *http.Request) error {
		var req struct {
			Carrier string
			On      bool
			Accept  bool // the warning was shown and accepted
		}
		if err := body(r, &req); err != nil {
			return err
		}
		if req.On && !req.Accept {
			return errors.New("the warning has to be accepted")
		}
		return m.Approve(n, req.Carrier, req.On, "panel:"+caller(r).Name)
	})
	exitAct("limits", func(n string, w http.ResponseWriter, r *http.Request) error {
		var req struct {
			Rate  float64 `json:"rate_mbit"`
			Quota float64 `json:"quota_gb"`
		}
		if err := body(r, &req); err != nil {
			return err
		}
		return m.SetLimits(n, req.Rate, req.Quota)
	})
	api.HandleFunc("DELETE /api/exits/{name}", func(w http.ResponseWriter, r *http.Request) { reply(w, m.RemoveExit(r.PathValue("name"))) })
	api.HandleFunc("POST /api/exits", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Invite, Name, Label, Sources, Dests string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(&req) != nil {
			errOut(w, 400, errors.New("bad request"))
			return
		}
		e, err := config.DecodeInvite(req.Invite)
		if err != nil {
			errOut(w, 400, err)
			return
		}
		if req.Name != "" {
			e.Name = req.Name
		}
		e.Label = strings.TrimSpace(req.Label)
		if e.Sources, err = cidrs(req.Sources); err == nil {
			e.Dests, err = cidrs(req.Dests)
		}
		if err == nil {
			err = m.AddExit(e)
		}
		reply(w, err)
	})

	// forwards
	api.HandleFunc("GET /api/forwards", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, 200, m.Forwards()) })
	api.HandleFunc("POST /api/forwards", func(w http.ResponseWriter, r *http.Request) {
		var f config.Forward
		if !decode(w, r, &f, 16<<10) {
			return
		}
		id, err := m.AddForward(f)
		if err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, map[string]any{"ok": true, "id": id})
	})
	api.HandleFunc("POST /api/forwards/update", func(w http.ResponseWriter, r *http.Request) {
		var f config.Forward
		if !decode(w, r, &f, 16<<10) {
			return
		}
		reply(w, m.UpdateForward(f))
	})
	api.HandleFunc("POST /api/forwards/remove", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ ID int }
		if !decode(w, r, &req, 1024) {
			return
		}
		reply(w, m.RemoveForward(req.ID))
	})
	api.HandleFunc("POST /api/forwards/order", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ IDs []int }
		if !decode(w, r, &req, 64<<10) {
			return
		}
		reply(w, m.ReorderForwards(req.IDs))
	})
	api.HandleFunc("POST /api/forwards/plan", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID      int
			Plan    *config.Plan
			Restart bool
		}
		if !decode(w, r, &req, 8192) {
			return
		}
		reply(w, m.SetPlan(req.ID, req.Plan, req.Restart))
	})
	api.HandleFunc("POST /api/forwards/renew", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID, Days int
			Reset    bool
		}
		if !decode(w, r, &req, 1024) {
			return
		}
		reply(w, m.Renew(req.ID, req.Days, req.Reset))
	})
	api.HandleFunc("POST /api/forwards/failback", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ ID int }
		if !decode(w, r, &req, 1024) {
			return
		}
		reply(w, m.Failback(req.ID))
	})
	api.HandleFunc("POST /api/forwards/member", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     int
			Member config.Member
		}
		if !decode(w, r, &req, 4096) {
			return
		}
		reply(w, m.SetMember(req.ID, req.Member))
	})
	api.HandleFunc("GET /api/forwards/clients", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.URL.Query().Get("id"))
		open, list := m.Fwd.Clients(id)
		jsonOut(w, 200, map[string]any{"conns": open, "clients": list})
	})
	api.HandleFunc("GET /api/forwards/history", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.URL.Query().Get("id"))
		key := fmt.Sprintf("port.%d", id)
		rx, tx := m.Met.Days(key+".rx", 62, time.Now()), m.Met.Days(key+".tx", 62, time.Now())
		if r.URL.Query().Get("format") == "csv" {
			w.Header().Set("Content-Type", "text/csv")
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=port-%d.csv", id))
			cw := csv.NewWriter(w)
			cw.Write([]string{"day", "download_bytes", "upload_bytes"})
			for i := range rx {
				cw.Write([]string{rx[i].Day, fmt.Sprint(rx[i].Bytes), fmt.Sprint(tx[i].Bytes)})
			}
			cw.Flush()
			return
		}
		jsonOut(w, 200, map[string]any{"rx": rx, "tx": tx})
	})
	api.HandleFunc("GET /api/ports/random", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, 200, map[string]int{"port": s.freePort(r.URL.Query().Get("proto"))})
	})

	// jobs
	api.HandleFunc("POST /api/jobs", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Kind, Exit, Carrier string
			Secs, Streams       int
		}
		if !decode(w, r, &req, 2048) {
			return
		}
		var id string
		var err error
		if req.Kind == "compare" {
			id, err = m.StartCompare(req.Exit, req.Secs)
		} else {
			id, err = m.StartTest(req.Exit, req.Carrier, req.Secs, req.Streams)
		}
		if err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, map[string]string{"id": id})
	})
	api.HandleFunc("POST /api/doctor", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Exit string
			Secs int
		}
		if !decode(w, r, &req, 1024) {
			return
		}
		id, err := m.StartDoctor(req.Exit, req.Secs)
		if err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, map[string]string{"id": id})
	})
	api.HandleFunc("GET /api/doctor/{id}", func(w http.ResponseWriter, r *http.Request) {
		j, ok := m.docs.get(r.PathValue("id"))
		if !ok {
			errOut(w, 404, errors.New("no such check"))
			return
		}
		jsonOut(w, 200, j)
	})
	api.HandleFunc("POST /api/doctor/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		m.docs.mu.Lock()
		if j, ok := m.docs.jobs[r.PathValue("id")]; ok {
			j.cancel()
		}
		m.docs.mu.Unlock()
		jsonOut(w, 200, okJSON)
	})
	api.HandleFunc("GET /api/jobs", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, 200, m.Jobs.List()) })
	api.HandleFunc("GET /api/jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		j, ok := m.Jobs.Get(r.PathValue("id"))
		if !ok {
			errOut(w, 404, errors.New("no such job"))
			return
		}
		jsonOut(w, 200, j)
	})
	api.HandleFunc("POST /api/jobs/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		m.Jobs.Cancel(r.PathValue("id"))
		jsonOut(w, 200, okJSON)
	})

	// settings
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

	// tokens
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
			if !strings.HasPrefix(req.URL, "https://") && !strings.HasPrefix(req.URL, "http://") {
				return errors.New("address must start with https://")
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

	// telegram
	api.HandleFunc("GET /api/telegram", func(w http.ResponseWriter, r *http.Request) {
		t := s.panelCfg().Telegram
		if t == nil {
			t = &config.Telegram{}
		}
		users := t.Users
		if users == nil {
			users = []config.TGUser{}
		}
		out := map[string]any{"chat_id": t.ChatID, "lang": or(t.Lang, "fa"), "has_token": t.BotToken != "", "bot": t.Bot, "route": or(t.Route, "auto"), "users": users}
		if s.bot != nil {
			out["status"] = s.bot.status()
		}
		jsonOut(w, 200, out)
	})
	api.HandleFunc("POST /api/telegram", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Token string `json:"bot_token"`
			Chat  string `json:"chat_id"`
			Lang  string
			Off   bool
			Bot   bool
			Route string
		}
		if !decode(w, r, &req, 4096) {
			return
		}
		err := s.editPanel(func(p *config.Panel) error {
			if req.Off {
				p.Telegram = nil
				return nil
			}
			tok := strings.TrimSpace(req.Token)
			if tok == "" && p.Telegram != nil {
				tok = p.Telegram.BotToken
			}
			if !strings.Contains(tok, ":") || (strings.TrimSpace(req.Chat) == "" && !req.Bot) {
				return errors.New("bot token (from @BotFather) and chat id are needed")
			}
			if req.Route != "" && req.Route != "auto" && req.Route != "direct" && req.Route != "tunnel" {
				return errors.New("route: auto, direct or tunnel")
			}
			var users []config.TGUser
			if p.Telegram != nil {
				users = p.Telegram.Users
			}
			p.Telegram = &config.Telegram{BotToken: tok, ChatID: strings.TrimSpace(req.Chat), Lang: or(req.Lang, "fa"), Bot: req.Bot, Route: req.Route, Users: users}
			return nil
		})
		if err == nil {
			m.configureNotify()
		}
		reply(w, err)
	})
	api.HandleFunc("POST /api/telegram/pair", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Role string }
		if !decode(w, r, &req, 1024) {
			return
		}
		t := s.panelCfg().Telegram
		if t == nil || !t.Bot || s.bot == nil {
			errOut(w, 400, errors.New("turn the bot on first"))
			return
		}
		if req.Role != "admin" && req.Role != "viewer" {
			errOut(w, 400, errors.New("role must be admin or viewer"))
			return
		}
		code := s.bot.newCode(req.Role)
		out := map[string]any{"code": code, "expires": time.Now().Add(15 * time.Minute).Unix()}
		if u := s.bot.status()["username"].(string); u != "" {
			out["link"] = "https://t.me/" + u + "?start=" + code
		}
		jsonOut(w, 200, out)
	})
	api.HandleFunc("POST /api/telegram/users/remove", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ ID int64 }
		if !decode(w, r, &req, 1024) {
			return
		}
		err := s.editPanel(func(p *config.Panel) error {
			if p.Telegram == nil {
				return errors.New("telegram is not set up")
			}
			for i, u := range p.Telegram.Users {
				if u.ID == req.ID {
					p.Telegram.Users = append(p.Telegram.Users[:i], p.Telegram.Users[i+1:]...)
					return nil
				}
			}
			return errors.New("no such Telegram account")
		})
		if err == nil {
			m.configureNotify()
		}
		reply(w, err)
	})
	api.HandleFunc("POST /api/telegram/test", func(w http.ResponseWriter, r *http.Request) {
		t := s.panelCfg().Telegram
		if t == nil {
			errOut(w, 400, errors.New("telegram is not set up"))
			return
		}
		nt := notify.Telegram{Token: t.BotToken, Chat: t.ChatID, Lang: t.Lang}
		if t.Bot {
			for _, u := range t.Users {
				if !u.Muted {
					nt.Extra = append(nt.Extra, strconv.FormatInt(u.ID, 10))
				}
			}
		}
		if nt.Chat == "" && len(nt.Extra) == 0 {
			errOut(w, 400, errors.New("no chat to send to: set a chat id or pair an account"))
			return
		}
		reply(w, m.Note.TestTelegram(nt))
	})

	// backup
	s.backupRoutes(api)
	s.remoteRoutes(api)
	api.HandleFunc("POST /api/backup/restore", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Backup int         `json:"fastlane_backup"`
			Config config.File `json:"config"`
		}
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<20))
		if err != nil {
			errOut(w, 400, err)
			return
		}
		if isEncrypted(raw) {
			if raw, err = decryptBackup(raw, r.Header.Get("X-Backup-Pass")); err != nil {
				errOut(w, 400, err)
				return
			}
		}
		if json.Unmarshal(raw, &req) != nil || req.Backup != 1 {
			errOut(w, 400, errors.New("not a FastLane backup file"))
			return
		}
		f := req.Config
		f.Migrate()
		f.Schema = m.File().Schema // as this server keeps it
		if err := f.Complete(); err != nil {
			errOut(w, 400, err)
			return
		}
		if f.Role != "entry" || f.Client == nil {
			errOut(w, 400, errors.New("this backup is not of an Iran (entry) server"))
			return
		}
		if f.Client.Panel == nil || f.Client.Panel.PassHash == "" {
			cur := s.panelCfg()
			f.Client.Panel = &cur
		}
		if err := f.Save(m.path); err != nil {
			errOut(w, 500, err)
			return
		}
		m.logf("[panel] backup restored: restarting")
		jsonOut(w, 200, map[string]any{"ok": true, "restart": true})
		go restartSoon()
	})

	// system
	api.HandleFunc("POST /api/system/boost", func(w http.ResponseWriter, r *http.Request) {
		done := ops.TuneNetwork()
		m.logf("[panel] network tuning: %v", done)
		jsonOut(w, 200, map[string]any{"ok": true, "changed": done})
	})
	api.HandleFunc("POST /api/system/restart", func(w http.ResponseWriter, r *http.Request) {
		m.logf("[panel] service restart requested")
		jsonOut(w, 200, okJSON)
		go restartSoon()
	})
	api.HandleFunc("POST /api/update/apply", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Version string }
		if !decode(w, r, &req, 1024) {
			return
		}
		if req.Version != "" && vparts(req.Version) == nil {
			errOut(w, 400, errors.New("version looks like v1.2.3"))
			return
		}
		reply(w, s.startUpdate(req.Version))
	})
	api.HandleFunc("GET /api/update/log", func(w http.ResponseWriter, r *http.Request) {
		b, _ := os.ReadFile(filepath.Join(m.dataDir, "update.log"))
		lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
		if len(lines) > 60 {
			lines = lines[len(lines)-60:]
		}
		if len(b) == 0 {
			lines = []string{}
		}
		jsonOut(w, 200, map[string]any{"lines": lines, "version": s.Version})
	})
	api.HandleFunc("GET /api/update", func(w http.ResponseWriter, r *http.Request) {
		latest, url, err := latestRelease(r.Context())
		res := map[string]any{"current": s.Version, "latest": latest, "url": url}
		if err != nil {
			res["error"] = err.Error()
		}
		res["available"] = err == nil && latest != "" && newer(latest, s.Version)
		jsonOut(w, 200, res)
	})
}

func inRanges(rs []forward.Range, p int) bool {
	for _, r := range rs {
		if p >= r.Lo && p <= r.Hi {
			return true
		}
	}
	return false
}

// freePort picks a random high port nothing listens on and no forward uses.
func (s *Server) freePort(proto string) int {
	used := s.M.reservedPorts()
	for _, f := range s.M.Client().Forwards {
		rs, _ := forward.ParsePorts(f.Ports)
		for _, r := range rs {
			for p := r.Lo; p <= r.Hi; p++ {
				used = append(used, p)
			}
		}
	}
	for i := 0; i < 200; i++ {
		var b [2]byte
		rand.Read(b[:])
		p := 20000 + (int(b[0])<<8|int(b[1]))%40000
		bad := false
		for _, u := range used {
			bad = bad || u == p
		}
		if bad {
			continue
		}
		if proto != "udp" {
			l, err := net.Listen("tcp", fmt.Sprintf(":%d", p))
			if err != nil {
				continue
			}
			l.Close()
		}
		if proto != "tcp" {
			l, err := net.ListenPacket("udp", fmt.Sprintf(":%d", p))
			if err != nil {
				continue
			}
			l.Close()
		}
		return p
	}
	return 0
}

// restartSoon ends the service after the reply is sent; systemd starts it again.
func restartSoon() {
	time.Sleep(700 * time.Millisecond)
	syscall.Kill(os.Getpid(), syscall.SIGTERM)
}

func latestRelease(ctx context.Context) (string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/repos/amirhosseintowfighi/tunnel/releases/latest", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", errors.New("GitHub is not reachable from this server")
	}
	defer r.Body.Close()
	var j struct {
		Tag string `json:"tag_name"`
		URL string `json:"html_url"`
	}
	if r.StatusCode != 200 || json.NewDecoder(r.Body).Decode(&j) != nil {
		return "", "", fmt.Errorf("GitHub answered %d", r.StatusCode)
	}
	return j.Tag, j.URL, nil
}

// newer reports whether version a (v1.2.3) is newer than b.
func newer(a, b string) bool {
	pa, pb := vparts(a), vparts(b)
	if pa == nil || pb == nil {
		return false // dev builds never nag
	}
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func vparts(v string) []int {
	f := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(f) < 3 {
		return nil
	}
	out := make([]int, 3)
	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(strings.SplitN(f[i], "-", 2)[0])
		if err != nil {
			return nil
		}
		out[i] = n
	}
	return out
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

func cidrs(s string) ([]string, error) {
	var out []string
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' }) {
		if _, _, err := net.ParseCIDR(p); err != nil {
			return nil, errors.New("not a CIDR: " + p)
		}
		out = append(out, p)
	}
	return out, nil
}

func or(a, b string) string {
	if a == "" {
		return b
	}
	return a
}
func orInt(a, b int) int {
	if a <= 0 {
		return b
	}
	return a
}

// orF is a, or b when a was not set (0, or below the smallest value allowed).
func orF(a, least, b float64) float64 {
	if a <= 0 || a < least {
		return b
	}
	return a
}

// Serve runs the panel until ctx ends (TLS when a certificate is configured).
func (s *Server) Serve(ctx context.Context) error {
	p := s.panelCfg()
	srv := &http.Server{Addr: p.Listen, Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	s.startBot()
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

// startUpdate runs "fastlane update" outside the service, so restarting the
// service does not stop it; it rolls back by itself if the new version fails.
func (s *Server) startUpdate(version string) error {
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	logPath := filepath.Join(s.M.dataDir, "update.log")
	os.WriteFile(logPath, nil, 0o600)
	args := []string{"update", "-y", "-log", logPath}
	if version != "" {
		args = append(args, "-version", version)
	}
	if p, err := exec.LookPath("systemd-run"); err == nil {
		unit := fmt.Sprintf("fastlane-update-%d", time.Now().Unix())
		out, err := exec.Command(p, append([]string{"--unit", unit, "--collect", "--quiet", bin}, args...)...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("systemd-run: %v %s", err, strings.TrimSpace(string(out)))
		}
	} else {
		cmd := exec.Command(bin, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if err := cmd.Start(); err != nil {
			return err
		}
		go cmd.Wait()
	}
	s.M.logf("[panel] update started (%s)", or(version, "latest"))
	return nil
}
