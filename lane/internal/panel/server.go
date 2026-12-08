package panel

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lane/internal/sup"

	"lane/internal/config"
)

//go:embed index.html
var indexHTML []byte

const cookieName = "fl_session"

type Server struct {
	M    *Manager
	Logs *Ring
	Cfg  config.Panel

	mu       sync.Mutex
	sessions map[string]time.Time
	fails    map[string][]time.Time
}

func (s *Server) newSession() string {
	b := make([]byte, 24)
	rand.Read(b)
	t := hex.EncodeToString(b)
	s.mu.Lock()
	s.sessions[t] = time.Now().Add(12 * time.Hour)
	s.mu.Unlock()
	return t
}

func (s *Server) authed(r *http.Request) bool {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	exp, ok := s.sessions[c.Value]
	if !ok || time.Now().After(exp) {
		delete(s.sessions, c.Value)
		return false
	}
	return true
}

// throttled reports whether ip had >= 5 failed logins in the last 10 minutes.
func (s *Server) throttled(ip string, fail bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	var keep []time.Time
	for _, t := range s.fails[ip] {
		if time.Since(t) < 10*time.Minute {
			keep = append(keep, t)
		}
	}
	if fail {
		keep = append(keep, time.Now())
	}
	s.fails[ip] = keep
	return len(keep) >= 5
}

func jsonOut(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func errOut(w http.ResponseWriter, code int, err error) {
	jsonOut(w, code, map[string]string{"error": err.Error()})
}

// Handler returns the panel's HTTP handler.
func (s *Server) Handler() http.Handler {
	if s.sessions == nil {
		s.sessions, s.fails = map[string]time.Time{}, map[string][]time.Time{}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(indexHTML)
	})
	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		if s.throttled(ip, false) {
			errOut(w, 429, errors.New("too many failed logins, wait 10 minutes"))
			return
		}
		var req struct{ User, Pass string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req) != nil {
			errOut(w, 400, errors.New("bad request"))
			return
		}
		userOK := subtle.ConstantTimeCompare([]byte(req.User), []byte(s.Cfg.User)) == 1
		passOK := bcrypt.CompareHashAndPassword([]byte(s.Cfg.PassHash), []byte(req.Pass)) == nil
		if !userOK || !passOK {
			s.throttled(ip, true)
			time.Sleep(time.Second)
			s.M.logf("[panel] failed login from %s", ip)
			errOut(w, 401, errors.New("wrong username or password"))
			return
		}
		http.SetCookie(w, &http.Cookie{Name: cookieName, Value: s.newSession(), Path: "/", HttpOnly: true,
			Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode, MaxAge: 12 * 3600})
		s.M.logf("[panel] login from %s", ip)
		jsonOut(w, 200, map[string]bool{"ok": true})
	})

	api := http.NewServeMux()
	api.HandleFunc("POST /api/logout", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(cookieName); err == nil {
			s.mu.Lock()
			delete(s.sessions, c.Value)
			s.mu.Unlock()
		}
		http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1})
		jsonOut(w, 200, map[string]bool{"ok": true})
	})
	api.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		c := s.M.Client()
		jsonOut(w, 200, map[string]any{
			"exits": s.M.States(),
			"settings": SettingsReq{CheckEvery: or(c.CheckEvery, "10s"), SpeedEvery: or(c.SpeedEvery, "1m"),
				SpeedTest: c.SpeedTest == nil || *c.SpeedTest, BudgetGB: orF(c.SpeedBudget, sup.DefaultBudgetGB),
				SpeedBytes: orInt(c.SpeedBytes, 2<<20), Hysteresis: orF(c.Hysteresis, 1.2), Strategy: or(c.Strategy, "fastest")},
			"now": time.Now(),
		})
	})
	api.HandleFunc("GET /api/logs", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, 200, s.Logs.Lines())
	})
	api.HandleFunc("POST /api/exits/{name}/pin", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Carrier string }
		json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req)
		sp, err := s.M.Sup(r.PathValue("name"))
		if err == nil {
			err = sp.Pin(req.Carrier)
		}
		if err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, map[string]bool{"ok": true})
	})
	api.HandleFunc("POST /api/exits/{name}/test", func(w http.ResponseWriter, r *http.Request) {
		sp, err := s.M.Sup(r.PathValue("name"))
		if err != nil {
			errOut(w, 404, err)
			return
		}
		sp.TestNow()
		jsonOut(w, 200, map[string]bool{"ok": true})
	})
	api.HandleFunc("POST /api/exits/{name}/routing", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Sources, Dests string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req) != nil {
			errOut(w, 400, errors.New("bad request"))
			return
		}
		src, err1 := cidrs(req.Sources)
		dst, err2 := cidrs(req.Dests)
		if err := errors.Join(err1, err2); err != nil {
			errOut(w, 400, err)
			return
		}
		if err := s.M.SetRouting(r.PathValue("name"), src, dst); err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, map[string]bool{"ok": true})
	})
	api.HandleFunc("DELETE /api/exits/{name}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.M.RemoveExit(r.PathValue("name")); err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, map[string]bool{"ok": true})
	})
	api.HandleFunc("POST /api/exits", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Invite, Name, Sources, Dests string }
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
		if e.Sources, err = cidrs(req.Sources); err == nil {
			e.Dests, err = cidrs(req.Dests)
		}
		if err == nil {
			err = s.M.AddExit(e)
		}
		if err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, map[string]bool{"ok": true})
	})
	api.HandleFunc("POST /api/settings", func(w http.ResponseWriter, r *http.Request) {
		var req SettingsReq
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req) != nil {
			errOut(w, 400, errors.New("bad request"))
			return
		}
		if err := s.M.ApplySettings(req); err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, map[string]bool{"ok": true})
	})
	mux.Handle("/api/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.authed(r) {
			errOut(w, 401, errors.New("login required"))
			return
		}
		// CSRF: state-changing requests must carry a custom header (not settable cross-site without CORS)
		if r.Method != http.MethodGet && r.Header.Get("X-FastLane") != "1" {
			errOut(w, 403, errors.New("missing X-FastLane header"))
			return
		}
		api.ServeHTTP(w, r)
	}))
	return securityHeaders(mux)
}

func securityHeaders(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:")
		w.Header().Set("Cache-Control", "no-store")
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
func orF(a, b float64) float64 {
	if a <= 1 {
		return b
	}
	return a
}

// Serve runs the panel until ctx ends (TLS when a certificate is configured).
func (s *Server) Serve(ctx context.Context) error {
	srv := &http.Server{Addr: s.Cfg.Listen, Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() { <-ctx.Done(); srv.Close() }()
	if s.Cfg.CertPEM != "" {
		cert, err := tls.X509KeyPair([]byte(s.Cfg.CertPEM), []byte(s.Cfg.KeyPEM))
		if err != nil {
			return err
		}
		l, err := net.Listen("tcp", s.Cfg.Listen)
		if err != nil {
			return err
		}
		tc := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12, NextProtos: []string{"h2", "http/1.1"}}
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
