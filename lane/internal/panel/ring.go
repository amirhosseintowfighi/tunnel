package panel

import (
	"strings"
	"sync"
	"time"
)

// Ring keeps the last N log lines for the panel.
type Ring struct {
	mu    sync.Mutex
	lines []string
	n     int
}

func NewRing(n int) *Ring { return &Ring{n: n} }

func (r *Ring) Add(s string) {
	r.mu.Lock()
	r.lines = append(r.lines, time.Now().Format("15:04:05 ")+strings.TrimRight(s, "\n"))
	if len(r.lines) > r.n {
		r.lines = r.lines[len(r.lines)-r.n:]
	}
	r.mu.Unlock()
}

func (r *Ring) Lines() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.lines...)
}
