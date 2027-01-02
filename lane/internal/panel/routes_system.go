package panel

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"lane/internal/backup"
	"lane/internal/config"
	"lane/internal/ops"
)

// systemRoutes serves backup, updates and the server.
func (s *Server) systemRoutes(api *http.ServeMux) {
	m := s.M
	s.backupRoutes(api)
	s.remoteRoutes(api)
	s.fleetRoutes(api)
	s.nodeRoutes(api)
	api.HandleFunc("POST /api/backup/restore", func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<20))
		if err != nil {
			errOut(w, 400, err)
			return
		}
		f, err := backup.Open(raw, r.Header.Get("X-Backup-Pass"), m.File().Schema)
		if err == nil && f.Role != "entry" {
			err = errors.New("this backup is not of an Iran (entry) server")
		}
		if err != nil {
			errOut(w, 400, err)
			return
		}
		if f.Client.Panel == nil || f.Client.Panel.PassHash == "" {
			p := s.panelCfg()
			f.Client.Panel = &p
		}
		if err := saveRestored(m, f); err != nil {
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
		s.latest.set(latest)
		res := map[string]any{"current": s.Version, "latest": latest, "url": url}
		if err != nil {
			res["error"] = err.Error()
		}
		res["available"] = err == nil && latest != "" && newer(latest, s.Version)
		jsonOut(w, 200, res)
	})
}

// saveRestored puts f in the place of the config, and keeps that one for
// "fastlane restore-config": with f nobody may be able to sign in any more.
func saveRestored(m *Manager, f *config.File) error {
	cur := m.File()
	if err := cur.Save(m.path + ".bak"); err != nil {
		return fmt.Errorf("cannot keep a copy of the current config: %w", err)
	}
	return f.Save(m.path)
}
