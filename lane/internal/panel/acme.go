package panel

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/acme/autocert"

	"lane/internal/config"
)

// acmeCerts serves a Let's Encrypt certificate for the panel's domain and
// the self-signed one for anything else (the bare IP address). Certificates
// are issued with the HTTP-01 challenge, so port 80 must reach this server.
func (s *Server) acmeCerts(ctx context.Context, p config.Panel, self *tls.Certificate) func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	dom := strings.ToLower(p.Domain)
	mgr := &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		HostPolicy: autocert.HostWhitelist(dom),
		Cache:      autocert.DirCache(filepath.Join(s.M.dataDir, "acme")),
		Email:      p.ACMEEmail,
	}
	srv := &http.Server{Addr: ":80", Handler: mgr.HTTPHandler(http.NotFoundHandler()), ReadHeaderTimeout: 10 * time.Second}
	go func() { <-ctx.Done(); srv.Close() }()
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.M.logf("[panel] let's encrypt: port 80 is not free (%v); the certificate cannot be issued or renewed", err)
		}
	}()
	var mu sync.Mutex
	var lastErr time.Time
	return func(h *tls.ClientHelloInfo) (*tls.Certificate, error) {
		if strings.ToLower(strings.TrimSuffix(h.ServerName, ".")) != dom {
			return self, nil
		}
		c, err := mgr.GetCertificate(h)
		if err != nil {
			mu.Lock()
			if time.Since(lastErr) > 10*time.Minute {
				lastErr = time.Now()
				s.M.logf("[panel] let's encrypt for %s: %v", dom, err)
			}
			mu.Unlock()
			return self, nil
		}
		return c, nil
	}
}

// checkDomain makes sure the name points at this server before asking Let's Encrypt.
func checkDomain(ctx context.Context, dom string, mine []string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupHost(ctx, dom)
	if err != nil {
		return errors.New(dom + " does not resolve: add an A record for this server first")
	}
	for _, ip := range ips {
		for _, m := range mine {
			if ip == m {
				return nil
			}
		}
	}
	return errors.New(dom + " points to " + strings.Join(ips, ", ") + ", not to this server (" + strings.Join(mine, ", ") + ")")
}

var domainRe = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

// localIPs lists this server's global addresses.
func localIPs() []string {
	var out []string
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.IsGlobalUnicast() {
			out = append(out, n.IP.String())
		}
	}
	return out
}
