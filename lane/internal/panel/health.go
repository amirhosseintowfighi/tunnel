package panel

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"lane/internal/config"
	"lane/internal/health"
)

// The doctor of the command line, for the page. Its unit takes rights from the
// service that a repair needs, and some repairs restart the service: so both run
// as "fastlane doctor" and "fastlane repair" outside of it. What the browser
// sends is only which of the known repairs to do.

type healthState struct {
	mu   sync.Mutex
	last health.Report
	at   time.Time

	run func(ctx context.Context, wait bool, args ...string) ([]byte, error) // tests
}

const healthFresh = 15 * time.Second

// outside runs this program outside of the service.
func outside(ctx context.Context, wait bool, args ...string) ([]byte, error) {
	bin, err := os.Executable()
	if err != nil {
		return nil, err
	}
	argv := append([]string{bin}, args...)
	if p, err := exec.LookPath("systemd-run"); err == nil && dirExists("/run/systemd/system") {
		pre := []string{p, "--quiet", "--collect"}
		if wait {
			pre = append(pre, "--wait", "--pipe")
		} else {
			pre = append(pre, "--unit", fmt.Sprintf("fastlane-repair-%d", time.Now().UnixNano()))
		}
		argv = append(pre, argv...)
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	if wait || argv[0] != bin {
		return cmd.Output()
	}
	cmd = exec.Command(argv[0], argv[1:]...) // lives on without this service
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go cmd.Wait()
	return nil, nil
}

func dirExists(p string) bool { st, err := os.Stat(p); return err == nil && st.IsDir() }

func (s *Server) outside(ctx context.Context, wait bool, args ...string) ([]byte, error) {
	if s.health.run != nil {
		return s.health.run(ctx, wait, args...)
	}
	return outside(ctx, wait, args...)
}

// checkHealth asks the doctor, at most every few seconds.
func (s *Server) checkHealth(ctx context.Context, fresh bool) (health.Report, time.Time, error) {
	s.health.mu.Lock() // one at a time
	defer s.health.mu.Unlock()
	keep := healthFresh
	if fresh {
		keep = 3 * time.Second
	}
	if time.Since(s.health.at) < keep {
		return s.health.last, s.health.at, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	out, err := s.outside(ctx, true, "doctor", "-json", "-c", s.M.path)
	r, bad := health.Parse(out) // it exits with 1 when something is broken
	if bad != nil {
		if err == nil {
			err = bad
		}
		return r, time.Time{}, fmt.Errorf("the check did not run: %v", err)
	}
	for i := range r.Checks {
		r.Checks[i].Text, r.Checks[i].Fix = config.Redact(r.Checks[i].Text), config.Redact(r.Checks[i].Fix)
	}
	s.health.last, s.health.at = r, time.Now()
	return r, s.health.at, nil
}

// repairLines returns the last repair session from its log.
func (s *Server) repairLines(now time.Time) (lines []string, running bool) {
	p := filepath.Join(s.M.dataDir, "repair.log")
	b, err := os.ReadFile(p)
	if err != nil {
		return []string{}, false
	}
	all := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	for i := len(all) - 1; i >= 0; i-- {
		if logWord(all[i]) == "BEGIN" {
			all = all[i:]
			break
		}
	}
	if len(all) > 200 {
		all = all[len(all)-200:]
	}
	st, err := os.Stat(p)
	return all, logWord(all[len(all)-1]) != "END" && err == nil && now.Sub(st.ModTime()) < 10*time.Minute
}

// logWord is the first word after the date and time.
func logWord(line string) string {
	f := strings.SplitN(line, " ", 4)
	if len(f) < 3 {
		return ""
	}
	return f[2]
}

func (s *Server) healthRoutes(api *http.ServeMux) {
	api.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		rep, at, err := s.checkHealth(r.Context(), r.URL.Query().Get("fresh") == "1")
		if err != nil {
			errOut(w, 500, err)
			return
		}
		type act struct {
			ID   string `json:"id"`
			Text string `json:"text"`
			Cuts bool   `json:"cuts"`
		}
		plan := []act{}
		for _, a := range health.Plan(rep.Checks, nil) {
			plan = append(plan, act(a))
		}
		jsonOut(w, 200, map[string]any{"report": rep, "repairs": plan, "at": at.Unix()})
	})
	api.HandleFunc("GET /api/health/log", func(w http.ResponseWriter, r *http.Request) {
		lines, running := s.repairLines(time.Now())
		jsonOut(w, 200, map[string]any{"lines": lines, "running": running})
	})
	api.HandleFunc("POST /api/health/repair", func(w http.ResponseWriter, r *http.Request) {
		c := caller(r)
		if c.Role != "admin" {
			errOut(w, 403, errors.New("only an admin may repair"))
			return
		}
		var req struct {
			Repairs []string
			Accept  bool // what will be done was shown and confirmed
		}
		if !decode(w, r, &req, 2048) {
			return
		}
		err := health.Check(req.Repairs)
		if err == nil && !req.Accept {
			err = errors.New("the repair has to be confirmed")
		}
		if err == nil {
			if _, running := s.repairLines(time.Now()); running {
				err = errors.New("another repair is running")
			}
		}
		if err != nil {
			errOut(w, 400, err)
			return
		}
		ids := strings.Join(req.Repairs, ",")
		if _, err := s.outside(context.Background(), false, "repair", "-y", "-only", ids, "-by", "panel:"+c.Name, "-c", s.M.path); err != nil {
			errOut(w, 500, fmt.Errorf("the repair did not start: %v", err))
			return
		}
		s.health.mu.Lock()
		s.health.at = time.Time{}
		s.health.mu.Unlock()
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		s.audit.add(AuditEntry{T: time.Now().Unix(), Who: c.Name, IP: ip, Action: "repair", Status: 200, Detail: ids})
		s.M.logf("[panel] repair started: %s", ids)
		jsonOut(w, 200, okJSON)
	})
}
