package panel

import (
	"errors"
	"net/http"
)

// jobRoutes serves speed tests, the doctor and other jobs.
func (s *Server) jobRoutes(api *http.ServeMux) {
	m := s.M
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
}
