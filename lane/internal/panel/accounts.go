package panel

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lane/internal/config"
)

var nameRe = regexp.MustCompile(`^[A-Za-z0-9._-]{2,32}$`)

func (s *Server) accountRoutes(api *http.ServeMux) {
	m := s.M
	// the caller's own account
	api.HandleFunc("GET /api/me", func(w http.ResponseWriter, r *http.Request) {
		c := caller(r)
		a, _ := s.account(c.Name)
		jsonOut(w, 200, map[string]any{"name": c.Name, "role": c.Role, "two_step": a.totp != "", "recovery_left": len(a.recovery),
			"idle_minutes": int(s.idle().Minutes())})
	})
	api.HandleFunc("POST /api/me/password", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Old, New string }
		if !decode(w, r, &req, 4096) {
			return
		}
		c := caller(r)
		a, ok := s.account(c.Name)
		if !ok || bcrypt.CompareHashAndPassword([]byte(a.passHash), []byte(req.Old)) != nil {
			errOut(w, 400, errors.New("the current password is wrong"))
			return
		}
		h, err := hashPassword(req.New)
		if err != nil {
			errOut(w, 400, err)
			return
		}
		err = s.editAccount(c.Name, func(_ *string, _ *[]string, ph *string) error { *ph = h; return nil })
		if err == nil {
			s.dropSessionsOf(c.Name) // the panel asks to log in again
		}
		reply(w, err)
	})
	api.HandleFunc("POST /api/me/2fa/start", func(w http.ResponseWriter, r *http.Request) {
		c := caller(r)
		sec := newTOTPSecret()
		host := "FastLane"
		if n := m.Sys.Last().Host; n != "" {
			host = "FastLane " + n
		}
		u := fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s&digits=6&period=30", url.PathEscape(host), url.PathEscape(c.Name), sec, url.QueryEscape(host))
		jsonOut(w, 200, map[string]string{"secret": sec, "uri": u})
	})
	api.HandleFunc("POST /api/me/2fa/enable", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Secret, Code string }
		if !decode(w, r, &req, 4096) {
			return
		}
		if a, _ := s.account(caller(r).Name); a.totp != "" {
			errOut(w, 400, errors.New("two-step sign-in is on already; turn it off first (this asks for the password)"))
			return
		}
		if len(req.Secret) < 16 || !totpCheck(req.Secret, strings.TrimSpace(req.Code), time.Now()) {
			errOut(w, 400, errors.New("the code does not match: check the phone's clock and try the next code"))
			return
		}
		plain := newRecoveryCodes()
		var hashed []string
		err := s.editPanel(func(p *config.Panel) error { hashed = hashCodes(p, plain); return nil })
		if err == nil {
			err = s.editAccount(caller(r).Name, func(t *string, rec *[]string, _ *string) error {
				*t, *rec = strings.ToUpper(req.Secret), hashed
				return nil
			})
		}
		if err != nil {
			errOut(w, 400, err)
			return
		}
		m.logf("[panel] two-step login turned on for %s", caller(r).Name)
		jsonOut(w, 200, map[string]any{"ok": true, "recovery": plain})
	})
	api.HandleFunc("POST /api/me/2fa/disable", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Pass string }
		if !decode(w, r, &req, 4096) {
			return
		}
		c := caller(r)
		a, _ := s.account(c.Name)
		if bcrypt.CompareHashAndPassword([]byte(a.passHash), []byte(req.Pass)) != nil {
			errOut(w, 400, errors.New("wrong password"))
			return
		}
		m.logf("[panel] two-step login turned off for %s", c.Name)
		reply(w, s.editAccount(c.Name, func(t *string, rec *[]string, _ *string) error { *t, *rec = "", nil; return nil }))
	})

	// other accounts (admins only)
	adminOnly := func(w http.ResponseWriter, r *http.Request) bool {
		if caller(r).Role != "admin" {
			errOut(w, 403, errors.New("only an admin can manage accounts"))
			return false
		}
		return true
	}
	api.HandleFunc("GET /api/users", func(w http.ResponseWriter, r *http.Request) {
		if !adminOnly(w, r) {
			return
		}
		p := s.panelCfg()
		out := []map[string]any{{"name": p.User, "role": "admin", "main": true, "two_step": p.TOTP != ""}}
		for _, u := range p.Users {
			out = append(out, map[string]any{"name": u.Name, "role": u.Role, "two_step": u.TOTP != "", "created": u.Created})
		}
		jsonOut(w, 200, out)
	})
	api.HandleFunc("POST /api/users", func(w http.ResponseWriter, r *http.Request) {
		if !adminOnly(w, r) {
			return
		}
		var req struct{ Name, Pass, Role string }
		if !decode(w, r, &req, 4096) {
			return
		}
		if !nameRe.MatchString(req.Name) {
			errOut(w, 400, errors.New("name: 2-32 letters, digits, dot, dash or underscore"))
			return
		}
		if req.Role != "admin" && req.Role != "viewer" {
			errOut(w, 400, errors.New("role must be admin or viewer"))
			return
		}
		h, err := hashPassword(req.Pass)
		if err != nil {
			errOut(w, 400, err)
			return
		}
		reply(w, s.editPanel(func(p *config.Panel) error {
			if req.Name == p.User {
				return errors.New("this name is taken")
			}
			for _, u := range p.Users {
				if u.Name == req.Name {
					return errors.New("this name is taken")
				}
			}
			if len(p.Users) >= 20 {
				return errors.New("20 accounts at most")
			}
			p.Users = append(p.Users, config.User{Name: req.Name, PassHash: h, Role: req.Role, Created: time.Now().Unix()})
			return nil
		}))
	})
	api.HandleFunc("POST /api/users/remove", func(w http.ResponseWriter, r *http.Request) {
		if !adminOnly(w, r) {
			return
		}
		var req struct{ Name string }
		if !decode(w, r, &req, 1024) {
			return
		}
		err := s.editPanel(func(p *config.Panel) error {
			for i, u := range p.Users {
				if u.Name == req.Name {
					p.Users = append(p.Users[:i], p.Users[i+1:]...)
					return nil
				}
			}
			return errors.New("no such account (the main account cannot be removed)")
		})
		if err == nil {
			s.dropSessionsOf(req.Name)
		}
		reply(w, err)
	})
	api.HandleFunc("POST /api/users/reset-2fa", func(w http.ResponseWriter, r *http.Request) {
		if !adminOnly(w, r) {
			return
		}
		var req struct{ Name string }
		if !decode(w, r, &req, 1024) {
			return
		}
		reply(w, s.editAccount(req.Name, func(t *string, rec *[]string, _ *string) error { *t, *rec = "", nil; return nil }))
	})
	api.HandleFunc("GET /api/audit", func(w http.ResponseWriter, r *http.Request) {
		if !adminOnly(w, r) {
			return
		}
		n, _ := strconv.Atoi(r.URL.Query().Get("n"))
		if n <= 0 || n > 2000 {
			n = 300
		}
		jsonOut(w, 200, s.audit.last(n))
	})
	api.HandleFunc("POST /api/settings/idle", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Minutes int }
		if !decode(w, r, &req, 1024) {
			return
		}
		if req.Minutes < 5 || req.Minutes > 1440 {
			errOut(w, 400, errors.New("5 to 1440 minutes"))
			return
		}
		reply(w, s.editPanel(func(p *config.Panel) error { p.IdleMinutes = req.Minutes; return nil }))
	})
}

// metrics serves Prometheus text to any API token (Authorization: Bearer).
func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.tokenScope(r); !ok {
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, "an API token is required", http.StatusUnauthorized)
		return
	}
	m := s.M
	var b strings.Builder
	g := func(name, help string) { fmt.Fprintf(&b, "# HELP %s %s\n# TYPE %s gauge\n", name, help, name) }
	c := func(name, help string) { fmt.Fprintf(&b, "# HELP %s %s\n# TYPE %s counter\n", name, help, name) }
	n := m.Sys.Last()
	g("fastlane_cpu_percent", "CPU use of the server.")
	fmt.Fprintf(&b, "fastlane_cpu_percent %g\n", n.CPU)
	g("fastlane_memory_used_bytes", "Memory in use.")
	fmt.Fprintf(&b, "fastlane_memory_used_bytes %d\n", n.MemUsed)
	g("fastlane_load1", "Load average over 1 minute.")
	fmt.Fprintf(&b, "fastlane_load1 %g\n", n.Load[0])
	exits := m.Exits()
	g("fastlane_exit_up", "1 when the exit has a working tunnel.")
	for _, e := range exits {
		fmt.Fprintf(&b, "fastlane_exit_up{exit=%q,carrier=%q} %d\n", e.Name, e.Active, b2i(e.Health == "ok" || e.Health == "degraded"))
	}
	g("fastlane_exit_rate_bits", "Current traffic of each exit in bit/s.")
	for _, e := range exits {
		fmt.Fprintf(&b, "fastlane_exit_rate_bits{exit=%q,dir=\"rx\"} %g\nfastlane_exit_rate_bits{exit=%q,dir=\"tx\"} %g\n", e.Name, e.RxBps, e.Name, e.TxBps)
	}
	g("fastlane_carrier_rtt_ms", "Round trip time of each carrier.")
	for _, e := range exits {
		for _, cr := range e.Carriers {
			fmt.Fprintf(&b, "fastlane_carrier_rtt_ms{exit=%q,carrier=%q,up=\"%v\"} %g\n", e.Name, cr.Name, cr.Up, cr.RTTms)
		}
	}
	fs := m.Forwards()
	sort.Slice(fs, func(i, j int) bool { return fs[i].ID < fs[j].ID })
	c("fastlane_port_bytes_total", "Bytes through each forwarded port since it was counted.")
	for _, f := range fs {
		fmt.Fprintf(&b, "fastlane_port_bytes_total{port=%q,dir=\"rx\"} %d\nfastlane_port_bytes_total{port=%q,dir=\"tx\"} %d\n", f.Ports, f.Rx, f.Ports, f.Tx)
	}
	g("fastlane_port_open", "1 when the port passes traffic.")
	for _, f := range fs {
		fmt.Fprintf(&b, "fastlane_port_open{port=%q} %d\n", f.Ports, b2i(f.Closed == ""))
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	w.Write([]byte(b.String()))
}

func b2i(v bool) int {
	if v {
		return 1
	}
	return 0
}
