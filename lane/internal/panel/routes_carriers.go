package panel

import (
	"errors"
	"net/http"

	"lane/internal/config"
	"lane/internal/manage"
)

// carrierRoutes serves the management of an exit's tunnels. Only a person who is
// an administrator may use what changes something, see tokenAllowed.
func (s *Server) carrierRoutes(api *http.ServeMux) {
	m := s.M
	post := func(path string, fn func(exit string, w http.ResponseWriter, r *http.Request) error) {
		api.HandleFunc("POST /api/exits/{name}/carriers"+path, func(w http.ResponseWriter, r *http.Request) { reply(w, fn(r.PathValue("name"), w, r)) })
	}
	by := func(r *http.Request) string { return "panel:" + caller(r).Name }
	api.HandleFunc("GET /api/exits/{name}/carriers", func(w http.ResponseWriter, r *http.Request) {
		v, err := m.Carriers(r.Context(), r.PathValue("name"))
		if err != nil {
			errOut(w, 404, err)
			return
		}
		jsonOut(w, 200, v)
	})
	post("", func(n string, w http.ResponseWriter, r *http.Request) error {
		var c manage.Change
		if err := body(r, &c); err != nil {
			return err
		}
		return m.ChangeCarriers(n, c, by(r))
	})
	post("/stop", func(n string, w http.ResponseWriter, r *http.Request) error { return m.StopChange(n) })
	post("/sync", func(n string, w http.ResponseWriter, r *http.Request) error { return m.SyncCarriers(n, by(r)) })
	post("/way", func(n string, w http.ResponseWriter, r *http.Request) error {
		var q struct {
			Name string `json:"name"`
			config.Way
		}
		if err := body(r, &q); err != nil {
			return err
		}
		return m.SetWay(n, q.Name, q.Way, by(r))
	})
	post("/auto", func(n string, w http.ResponseWriter, r *http.Request) error {
		var a config.AutoTunnels
		if err := body(r, &a); err != nil {
			return err
		}
		return m.SetAuto(n, a)
	})
	api.HandleFunc("POST /api/exits/{name}/carriers/path", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Kind    string
			Port    int
			Reverse bool
		}
		err := body(r, &q)
		if err == nil {
			select {
			case s.paths <- struct{}{}:
				defer func() { <-s.paths }()
			default:
				err = errors.New("a path test is running")
			}
		}
		var p PathResult
		if err == nil {
			p, err = m.PathTest(r.Context(), r.PathValue("name"), q.Kind, q.Port, q.Reverse)
		}
		if err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, p)
	})
}
