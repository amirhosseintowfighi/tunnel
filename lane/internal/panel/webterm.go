//go:build linux

package panel

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/net/websocket"

	"lane/internal/webterm"
)

const (
	termTicketLife = 30 * time.Second
	termMax        = 2 // sessions at once
)

type termTicket struct {
	user string
	exp  time.Time
}

var errTermOff = errors.New("the web terminal is off; root can turn it on on the server: fastlane terminal on")

func (s *Server) auditTerm(r *http.Request, user string, status int, detail string) {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	s.audit.add(AuditEntry{T: time.Now().Unix(), Who: user, IP: ip, Action: "terminal", Status: status, Detail: detail})
	s.M.logf("[panel] web terminal: %s (%s from %s)", detail, user, ip)
}

// termTicketFor gives out the ticket that opens one terminal. A session cookie
// is not enough: the password and a fresh two-step code are asked every time.
func (s *Server) termTicketFor(w http.ResponseWriter, r *http.Request) {
	c := caller(r)
	if !s.terminalOn() {
		errOut(w, 403, errTermOff)
		return
	}
	if c.Role != "admin" {
		errOut(w, 403, errors.New("only an admin may open the terminal"))
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if s.locked(ip) > 0 {
		errOut(w, 429, errors.New("too many failed attempts, wait a while"))
		return
	}
	var req struct{ Pass, Code string }
	if !decode(w, r, &req, 4096) {
		return
	}
	a, ok := s.account(c.Name)
	if !ok || a.totp == "" {
		errOut(w, 403, errors.New("turn on two-step sign-in for your account first"))
		return
	}
	if err := s.guess(r.Context(), ip, func() error { _, err := s.checkLogin(c.Name, req.Pass, req.Code); return err }); err != nil {
		if err != errNeedCode {
			time.Sleep(time.Second)
		}
		s.auditTerm(r, c.Name, 403, "refused: "+err.Error())
		errOut(w, guessStatus(err, 403), err)
		return
	}
	b := make([]byte, 24)
	rand.Read(b)
	t := hex.EncodeToString(b)
	s.mu.Lock()
	if s.tickets == nil {
		s.tickets = map[string]termTicket{}
	}
	for k, v := range s.tickets {
		if time.Now().After(v.exp) {
			delete(s.tickets, k)
		}
	}
	s.tickets[t] = termTicket{c.Name, time.Now().Add(termTicketLife)}
	s.mu.Unlock()
	jsonOut(w, 200, map[string]string{"ticket": t})
}

// useTicket takes a ticket, which works once.
func (s *Server) useTicket(t, user string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	k, ok := s.tickets[t]
	delete(s.tickets, t)
	return ok && k.user == user && time.Now().Before(k.exp)
}

// termWS serves the terminal over a WebSocket. It is reached only through the
// authenticated /api/ wrapper; it also needs the terminal to be allowed, an
// admin, a request from the panel's own page, and a ticket.
func (s *Server) termWS() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := caller(r)
		if !s.terminalOn() {
			errOut(w, 403, errTermOff)
			return
		}
		if c.Role != "admin" {
			errOut(w, 403, errors.New("only an admin may open the terminal"))
			return
		}
		if u, err := url.Parse(r.Header.Get("Origin")); err != nil || u.Host == "" || u.Host != r.Host {
			errOut(w, 403, errors.New("cross-origin websocket refused"))
			return
		}
		if !s.useTicket(r.URL.Query().Get("ticket"), c.Name) {
			s.auditTerm(r, c.Name, 403, "refused: no valid ticket")
			errOut(w, 403, errors.New("enter your password and code first"))
			return
		}
		if s.terms.Add(1) > termMax {
			s.terms.Add(-1)
			errOut(w, 429, errors.New("two terminals are open already"))
			return
		}
		defer s.terms.Add(-1)
		start := time.Now()
		s.auditTerm(r, c.Name, 200, "opened")
		defer func() {
			s.auditTerm(r, c.Name, 200, "closed after "+time.Since(start).Round(time.Second).String())
		}()
		srv := websocket.Server{
			Handshake: func(*websocket.Config, *http.Request) error { return nil }, // the origin was checked above
			Handler: webterm.Handler(s.M.logf, func(typed bool) bool {
				if !s.terminalOn() {
					return false
				}
				// typing counts as activity, an open but unused terminal does not
				r := r.Clone(r.Context())
				if r.Header.Del("X-FastLane-Poll"); !typed {
					r.Header.Set("X-FastLane-Poll", "1")
				}
				ss, ok := s.session(r)
				return ok && ss.role == "admin"
			}),
		}
		srv.ServeHTTP(w, r)
	})
}
