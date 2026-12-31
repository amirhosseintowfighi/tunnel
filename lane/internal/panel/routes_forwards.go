package panel

import (
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"lane/internal/config"
)

// forwardRoutes serves the forwarded ports.
func (s *Server) forwardRoutes(api *http.ServeMux) {
	m := s.M
	api.HandleFunc("GET /api/forwards", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, 200, m.Forwards()) })
	api.HandleFunc("POST /api/forwards", func(w http.ResponseWriter, r *http.Request) {
		f, ok := s.forwardIn(w, r)
		if !ok {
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
		if f, ok := s.forwardIn(w, r); ok {
			reply(w, m.UpdateForward(f))
		}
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
}

// forwardIn reads a forward. To send on IP protocols is the decision of a person
// who saw the warning, not of a program with a token.
func (s *Server) forwardIn(w http.ResponseWriter, r *http.Request) (config.Forward, bool) {
	var q struct {
		config.Forward
		Accept bool `json:"accept_ip_protos"`
	}
	if !decode(w, r, &q, 16<<10) {
		return q.Forward, false
	}
	if s.M.needsRawAsk(q.Forward) {
		if caller(r).Role == "token" {
			errOut(w, 403, errors.New("a token cannot forward IP protocols: do it in the panel"))
			return q.Forward, false
		}
		if !q.Accept {
			errOut(w, 400, errRawAsk)
			return q.Forward, false
		}
	}
	return q.Forward, true
}
