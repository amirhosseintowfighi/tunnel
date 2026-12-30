package panel

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"lane/internal/config"
)

// exitRoutes serves the exits.
func (s *Server) exitRoutes(api *http.ServeMux) {
	m := s.M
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
	// like pin, but only if the carrier works; otherwise all stays as it was
	exitAct("switch", func(n string, w http.ResponseWriter, r *http.Request) error {
		var req struct{ Carrier string }
		if err := body(r, &req); err != nil {
			return err
		}
		sp, err := m.Sup(n)
		if err == nil {
			err = sp.Switch(m.context(), req.Carrier)
		}
		return err
	})
	exitAct("invite", func(n string, w http.ResponseWriter, r *http.Request) error {
		e, err := inviteIn(w, r)
		if err != nil {
			return err
		}
		return m.ReplaceInvite(n, e)
	})
	api.HandleFunc("POST /api/probe", func(w http.ResponseWriter, r *http.Request) {
		e, err := inviteIn(w, r)
		var id string
		if err == nil {
			id, err = m.StartProbe(e)
		}
		if err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, map[string]string{"id": id})
	})
	api.HandleFunc("GET /api/probe/{id}", func(w http.ResponseWriter, r *http.Request) {
		p, ok := m.GetProbe(r.PathValue("id"))
		if !ok {
			errOut(w, 404, errors.New("no such probe"))
			return
		}
		jsonOut(w, 200, p)
	})
	api.HandleFunc("POST /api/probe/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := m.GetProbe(r.PathValue("id")); ok {
			m.StopProbe()
		}
		jsonOut(w, 200, okJSON)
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
	exitAct("country", func(n string, w http.ResponseWriter, r *http.Request) error {
		var req struct{ Country string }
		if err := body(r, &req); err != nil {
			return err
		}
		return m.SetCountry(n, req.Country)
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
}

// inviteIn reads {"invite": "FL2:..."}.
func inviteIn(w http.ResponseWriter, r *http.Request) (config.Exit, error) {
	var req struct{ Invite string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(&req) != nil {
		return config.Exit{}, errors.New("bad request")
	}
	return config.DecodeInvite(req.Invite)
}
