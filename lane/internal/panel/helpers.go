package panel

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"lane/internal/forward"
	"lane/internal/safehttp"
)

func inRanges(rs []forward.Range, p int) bool {
	for _, r := range rs {
		if p >= r.Lo && p <= r.Hi {
			return true
		}
	}
	return false
}

// freePort picks a random high port nothing listens on and no forward uses.
func (s *Server) freePort(proto string) int {
	used := s.M.reservedPorts()
	for _, f := range s.M.Client().Forwards {
		rs, _ := forward.ParsePorts(f.Ports)
		for _, r := range rs {
			for p := r.Lo; p <= r.Hi; p++ {
				used = append(used, p)
			}
		}
	}
	for i := 0; i < 200; i++ {
		var b [2]byte
		rand.Read(b[:])
		p := 20000 + (int(b[0])<<8|int(b[1]))%40000
		bad := false
		for _, u := range used {
			bad = bad || u == p
		}
		if bad {
			continue
		}
		if proto != "udp" {
			l, err := net.Listen("tcp", fmt.Sprintf(":%d", p))
			if err != nil {
				continue
			}
			l.Close()
		}
		if proto != "tcp" {
			l, err := net.ListenPacket("udp", fmt.Sprintf(":%d", p))
			if err != nil {
				continue
			}
			l.Close()
		}
		return p
	}
	return 0
}

// restartSoon ends the service after the reply is sent; systemd starts it again.
func restartSoon() {
	time.Sleep(700 * time.Millisecond)
	syscall.Kill(os.Getpid(), syscall.SIGTERM)
}

func latestRelease(ctx context.Context) (string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/repos/amirhosseintowfighi/tunnel/releases/latest", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	r, err := (&http.Client{CheckRedirect: safehttp.Redirects(3)}).Do(req)
	if err != nil {
		return "", "", errors.New("GitHub is not reachable from this server")
	}
	defer r.Body.Close()
	var j struct {
		Tag string `json:"tag_name"`
	}
	if r.StatusCode != 200 || json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&j) != nil {
		return "", "", fmt.Errorf("GitHub answered %d", r.StatusCode)
	}
	if vparts(j.Tag) == nil { // it is shown, and may be installed
		return "", "", errors.New("GitHub's answer has no version")
	}
	return j.Tag, "https://github.com/amirhosseintowfighi/tunnel/releases/tag/" + j.Tag, nil
}

// newer reports whether version a (v1.2.3) is newer than b.
func newer(a, b string) bool {
	pa, pb := vparts(a), vparts(b)
	if pa == nil || pb == nil {
		return false // dev builds never nag
	}
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func vparts(v string) []int {
	f := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(f) < 3 {
		return nil
	}
	out := make([]int, 3)
	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(strings.SplitN(f[i], "-", 2)[0])
		if err != nil {
			return nil
		}
		out[i] = n
	}
	return out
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

// orF is a, or b when a was not set (0, or below the smallest value allowed).
func orF(a, least, b float64) float64 {
	if a <= 0 || a < least {
		return b
	}
	return a
}

// startUpdate runs "fastlane update" outside the service, so restarting the
// service does not stop it; it rolls back by itself if the new version fails.
func (s *Server) startUpdate(version string) error {
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	logPath := filepath.Join(s.M.dataDir, "update.log")
	os.WriteFile(logPath, nil, 0o600)
	args := []string{"update", "-y", "-log", logPath}
	if version != "" {
		args = append(args, "-version", version)
	}
	if p, err := exec.LookPath("systemd-run"); err == nil {
		unit := fmt.Sprintf("fastlane-update-%d", time.Now().Unix())
		out, err := exec.Command(p, append([]string{"--unit", unit, "--collect", "--quiet", bin}, args...)...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("systemd-run: %v %s", err, strings.TrimSpace(string(out)))
		}
	} else {
		cmd := exec.Command(bin, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if err := cmd.Start(); err != nil {
			return err
		}
		go cmd.Wait()
	}
	s.M.logf("[panel] update started (%s)", or(version, "latest"))
	return nil
}
