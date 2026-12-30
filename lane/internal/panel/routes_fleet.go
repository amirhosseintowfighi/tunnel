package panel

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"lane/internal/config"
	"lane/internal/fleet"
	"lane/internal/update"
)

func (s *Server) fleetRoutes(api *http.ServeMux) {
	api.HandleFunc("GET /api/fleet", func(w http.ResponseWriter, r *http.Request) {
		v := s.Version
		if vparts(v) == nil {
			v = ""
		}
		jsonOut(w, 200, map[string]any{"servers": s.fleetViews(), "version": v, "can_install": update.Signed() || s.fleet.release != nil})
	})
	// the line for authorized_keys, for those who put it there themselves
	api.HandleFunc("POST /api/fleet/key", func(w http.ResponseWriter, r *http.Request) {
		key, err := s.fleetKey()
		if err == nil {
			key, err = fleet.AuthorizedLine(key)
		}
		if err != nil {
			errOut(w, 500, err)
			return
		}
		jsonOut(w, 200, map[string]string{"line": key})
	})
	// Without a confirmed host key the answer is that key, and nothing was sent.
	api.HandleFunc("POST /api/fleet", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name, Addr, User, Password string
			HostKey                    string `json:"host_key"` // the one that was shown and confirmed
			Known                      string // fingerprint or known_hosts line that the admin has
		}
		if !decode(w, r, &req, 32<<10) {
			return
		}
		h := config.FleetHost{Name: strings.TrimSpace(req.Name), User: or(strings.TrimSpace(req.User), "root"), Known: strings.TrimSpace(req.HostKey)}
		var err error
		switch h.Addr, err = sshAddr(req.Addr); {
		case !nameRe.MatchString(h.Name):
			err = errors.New("name: 2-32 letters, digits, dot, dash or underscore")
		case !userRe.MatchString(h.User):
			err = errors.New("bad user name")
		}
		if err != nil {
			errOut(w, 400, err)
			return
		}
		done, err := s.fleet.login()
		if err != nil {
			errOut(w, 429, err)
			return
		}
		defer done()
		ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
		defer cancel()
		if h.Known == "" {
			line, err := fleet.Scan(ctx, h.Addr)
			if err != nil {
				errOut(w, 400, err)
				return
			}
			if strings.TrimSpace(req.Known) == "" {
				fp, _ := fleet.Fingerprint(line)
				jsonOut(w, 409, map[string]string{"error": "compare the host key before you go on", "host_key": line, "fingerprint": fp})
				return
			}
			if !fleet.SameKey(req.Known, line) {
				errOut(w, 400, errors.New("the server has another host key than the one you gave: nothing was sent"))
				return
			}
			h.Known = line
		}
		reply(w, s.AddFleet(ctx, h, req.Password))
	})
	api.HandleFunc("POST /api/fleet/{name}/remove", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Force bool }
		if !decode(w, r, &req, 1024) {
			return
		}
		err := s.RemoveFleet(r.Context(), r.PathValue("name"), req.Force)
		if e := (errUnreached{}); errors.As(err, &e) {
			jsonOut(w, 409, map[string]any{"error": "the server cannot be reached, so the panel's key is still on it: " + e.Error(), "unreached": true})
			return
		}
		reply(w, err)
	})
	api.HandleFunc("POST /api/fleet/{name}/move", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Addr string }
		if !decode(w, r, &req, 1024) {
			return
		}
		addr, err := sshAddr(req.Addr)
		if err != nil {
			errOut(w, 400, err)
			return
		}
		done, err := s.fleet.login()
		if err != nil {
			errOut(w, 429, err)
			return
		}
		defer done()
		ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
		defer cancel()
		exits, err := s.MoveFleet(ctx, r.PathValue("name"), addr)
		if err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, map[string]any{"ok": true, "exits": exits})
	})
	api.HandleFunc("POST /api/fleet/{name}/task", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Kind, Version string }
		if !decode(w, r, &req, 1024) {
			return
		}
		t, err := s.StartFleet(r.PathValue("name"), req.Kind, req.Version, caller(r).Name)
		if err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, t)
	})
}
