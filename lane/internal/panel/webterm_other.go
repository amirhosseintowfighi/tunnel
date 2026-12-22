//go:build !linux

package panel

import (
	"errors"
	"net/http"
)

// termWS is unavailable off Linux (the PTY backend is Linux-only).
func (s *Server) termWS() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		errOut(w, 501, errors.New("the web terminal is only available on Linux"))
	})
}
