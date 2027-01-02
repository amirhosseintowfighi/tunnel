package panel

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"lane/internal/config"
	"lane/internal/health"
	"lane/internal/node"
	"lane/internal/update"
)

func (s *Server) nodeRoutes(api *http.ServeMux) {
	c := s.center()
	jobs := s.nodes.jobs
	api.HandleFunc("GET /api/nodes", func(w http.ResponseWriter, r *http.Request) {
		p := s.panelCfg()
		n := config.NodeCenter{}
		if p.Nodes != nil {
			n = *p.Nodes
		}
		v := s.Version
		if vparts(v) == nil {
			v = ""
		}
		s.nodes.mu.Lock()
		bad := s.nodes.err
		s.nodes.mu.Unlock()
		groups := []map[string]string{}
		for _, g := range node.Groups {
			groups = append(groups, map[string]string{"id": g, "text": node.Explain(g)})
		}
		host := net.ParseIP(hostOf(p.Listen))
		jsonOut(w, 200, map[string]any{"nodes": s.nodeViews(), "jobs": jobs.List(), "addrs": n.Addrs, "listen": n.Listen, "listen_error": bad,
			"reachable": n.Listen != "" || p.CertPEM != "" && (host == nil || !host.IsLoopback()), // from other servers
			"version":   v, "can_update": update.Signed() || s.fleet.mirror != nil, "groups": groups})
	})
	api.HandleFunc("POST /api/nodes/center", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Addrs  []string
			Listen string
		}
		if !decode(w, r, &req, 4096) {
			return
		}
		err := node.CheckAddrs(req.Addrs)
		if req.Listen = strings.TrimSpace(req.Listen); err == nil && req.Listen != "" {
			_, p, e := net.SplitHostPort(req.Listen)
			_, pp, _ := net.SplitHostPort(s.panelCfg().Listen)
			if e != nil || node.CheckAddrs([]string{net.JoinHostPort("127.0.0.1", p)}) != nil {
				err = errors.New("the port of its own looks like 0.0.0.0:2245")
			} else if p == pp {
				err = errors.New("this is the port of the panel: leave it empty to use that one")
			}
		}
		if err == nil {
			err = c.Edit(func(n *config.NodeCenter) error { n.Addrs, n.Listen = req.Addrs, req.Listen; return nil })
		}
		if err == nil {
			select {
			case s.nodes.listen <- struct{}{}:
			default:
			}
		}
		reply(w, err)
	})
	api.HandleFunc("POST /api/nodes/token", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name    string
			Want    []string
			Minutes int
		}
		if !decode(w, r, &req, 4096) {
			return
		}
		if req.Minutes == 0 {
			req.Minutes = 60
		}
		if !nameRe.MatchString(req.Name) {
			errOut(w, 400, errors.New("name: 2-32 letters, digits, dot, dash or underscore"))
			return
		}
		tok, err := c.NewToken(req.Name, req.Want, time.Duration(req.Minutes)*time.Minute)
		if err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, map[string]any{"token": tok, "minutes": req.Minutes})
	})
	api.HandleFunc("POST /api/nodes/jobs", func(w http.ResponseWriter, r *http.Request) {
		var req node.JobIn
		if !decode(w, r, &req, 32<<10) {
			return
		}
		j, err := jobs.Start(req, caller(r).Name)
		if err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, j)
	})
	api.HandleFunc("POST /api/nodes/export", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Pass string }
		if !decode(w, r, &req, 1024) {
			return
		}
		b, err := exportCenter(s.panelCfg().Nodes, req.Pass)
		if err != nil {
			errOut(w, 400, err)
			return
		}
		sendFile(w, "fastlane-center.json.enc", b)
	})
	api.HandleFunc("POST /api/nodes/import", func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			errOut(w, 400, err)
			return
		}
		reply(w, s.importCenter(raw, r.Header.Get("X-Backup-Pass"), strings.Fields(strings.ReplaceAll(r.Header.Get("X-Addrs"), ",", " "))))
	})
	act := func(path string, fn func(w http.ResponseWriter, r *http.Request, name string) error) {
		api.HandleFunc("POST /api/nodes/{name}/"+path, func(w http.ResponseWriter, r *http.Request) {
			if err := fn(w, r, r.PathValue("name")); err != nil {
				errOut(w, 400, err)
			}
		})
	}
	// call asks the server and waits for the answer.
	call := func(r *http.Request, name, op string, in, out any, d time.Duration) error {
		if jobs.Busy(name) && node.GroupOf(op) != node.Look {
			return errTask
		}
		ctx, cancel := context.WithTimeout(r.Context(), d+5*time.Second)
		defer cancel()
		return c.Call(ctx, name, op, in, out, caller(r).Name, d)
	}
	api.HandleFunc("POST /api/nodes/{name}/remove", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Force bool }
		if !decode(w, r, &req, 1024) {
			return
		}
		err := s.RemoveNode(r.Context(), r.PathValue("name"), caller(r).Name, req.Force)
		if e := (errUnreached{}); errors.As(err, &e) {
			jsonOut(w, 409, map[string]any{"error": "the server was not told: " + e.Error(), "unreached": true})
			return
		}
		reply(w, err)
	})
	act("revoke", func(w http.ResponseWriter, r *http.Request, name string) error {
		if jobs.Busy(name) {
			return errTask
		}
		reply(w, c.Revoke(name))
		return nil
	})
	act("rotate", func(w http.ResponseWriter, r *http.Request, name string) error {
		reply(w, call(r, name, node.OpRotate, struct{}{}, nil, 30*time.Second))
		return nil
	})
	act("logs", func(w http.ResponseWriter, r *http.Request, name string) error {
		var req struct{ Lines int }
		if err := body(r, &req); err != nil {
			return err
		}
		var o node.Text
		if err := call(r, name, node.OpLogs, node.LogsIn{Lines: req.Lines}, &o, 30*time.Second); err != nil {
			return err
		}
		jsonOut(w, 200, map[string]string{"text": config.Redact(o.Text)})
		return nil
	})
	act("doctor", func(w http.ResponseWriter, r *http.Request, name string) error {
		var o struct{ Report health.Report }
		if err := call(r, name, node.OpDoctor, struct{}{}, &o, time.Minute); err != nil {
			return err
		}
		if len(o.Report.Checks) > 300 {
			o.Report.Checks = o.Report.Checks[:300]
		}
		for i := range o.Report.Checks {
			x := &o.Report.Checks[i]
			x.Text, x.Fix = config.Redact(x.Text), config.Redact(x.Fix)
		}
		jsonOut(w, 200, map[string]any{"report": o.Report})
		return nil
	})
	act("backup", func(w http.ResponseWriter, r *http.Request, name string) error {
		var req struct{ Pass string }
		if err := body(r, &req); err != nil {
			return err
		}
		var o node.Archive
		if err := call(r, name, node.OpBackup, node.BackupIn{Pass: req.Pass}, &o, time.Minute); err != nil {
			return err
		}
		sendFile(w, "fastlane-"+name+"-"+time.Now().Format("20060102-150405")+".json.enc", o.Data)
		return nil
	})
	act("restore", func(w http.ResponseWriter, r *http.Request, name string) error {
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, node.MaxArchive))
		if err != nil {
			return err
		}
		reply(w, call(r, name, node.OpRestore, node.RestoreIn{Pass: r.Header.Get("X-Backup-Pass"), Data: raw}, nil, 3*time.Minute))
		return nil
	})
	act("move", func(w http.ResponseWriter, r *http.Request, name string) error {
		var req struct{ Token string }
		if !decode(w, r, &req, 32<<10) {
			return nil
		}
		reply(w, call(r, name, node.OpMove, node.TokenIn{Token: req.Token}, nil, 2*time.Minute))
		return nil
	})
}

func sendFile(w http.ResponseWriter, name string, b []byte) {
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Write(b)
}
