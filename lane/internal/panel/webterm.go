//go:build linux

package panel

import (
	"errors"
	"net/http"
	"net/url"

	"golang.org/x/net/websocket"

	"lane/internal/webterm"
)

// termWS serves the admin web terminal over a WebSocket. It is reached only
// through the authenticated /api/ wrapper; here it additionally requires the
// terminal to be enabled, an admin caller, and a same-origin request (so a
// malicious page cannot hijack the session's cookie into a shell).
func (s *Server) termWS() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.panelCfg().Terminal {
			errOut(w, 403, errors.New("the web terminal is turned off"))
			return
		}
		if caller(r).Role != "admin" {
			errOut(w, 403, errors.New("only an admin may open the terminal"))
			return
		}
		srv := websocket.Server{
			Handshake: func(_ *websocket.Config, req *http.Request) error {
				origin := req.Header.Get("Origin")
				if origin == "" {
					return nil // non-browser client that already passed session auth
				}
				u, err := url.Parse(origin)
				if err != nil || u.Host != req.Host {
					return errors.New("cross-origin websocket refused")
				}
				return nil
			},
			Handler: webterm.Handler(s.M.logf, func(typed bool) bool {
				if !s.panelCfg().Terminal {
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
