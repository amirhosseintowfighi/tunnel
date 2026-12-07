// Package panel holds the entry-side runtime (one supervisor per exit) and the
// web panel that controls it.
package panel

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"lane/internal/config"
	"lane/internal/sup"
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

type runner struct {
	s      *sup.Sup
	cancel context.CancelFunc
	done   chan struct{}
}

type Manager struct {
	path, statusDir string
	logf            func(string, ...any)

	mu   sync.Mutex
	ctx  context.Context
	f    *config.File
	runs map[string]*runner
}

func NewManager(path, statusDir string, f *config.File, logf func(string, ...any)) *Manager {
	return &Manager{path: path, statusDir: statusDir, f: f, logf: logf, runs: map[string]*runner{}}
}

func (m *Manager) Start(ctx context.Context) {
	m.mu.Lock()
	m.ctx = ctx
	exits := append([]config.Exit(nil), m.f.Client.Exits...)
	m.mu.Unlock()
	for _, e := range exits {
		m.startExit(e)
	}
}

func (m *Manager) startExit(e config.Exit) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := sup.New(*m.f.Client, e, m.statusDir, m.logf)
	ctx, cancel := context.WithCancel(m.ctx)
	r := &runner{s: s, cancel: cancel, done: make(chan struct{})}
	m.runs[e.Name] = r
	go func() { defer close(r.done); s.Run(ctx) }()
}

// Wait blocks until every supervisor has stopped.
func (m *Manager) Wait() {
	for {
		m.mu.Lock()
		var r *runner
		for _, x := range m.runs {
			r = x
			break
		}
		m.mu.Unlock()
		if r == nil {
			return
		}
		<-r.done
		m.mu.Lock()
		for k, x := range m.runs {
			if x == r {
				delete(m.runs, k)
			}
		}
		m.mu.Unlock()
	}
}

func (m *Manager) Sup(name string) (*sup.Sup, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.runs[name]
	if !ok {
		return nil, fmt.Errorf("no exit %q", name)
	}
	return r.s, nil
}

func (m *Manager) States() []sup.State {
	m.mu.Lock()
	var ss []*sup.Sup
	for _, e := range m.f.Client.Exits {
		if r, ok := m.runs[e.Name]; ok {
			ss = append(ss, r.s)
		}
	}
	m.mu.Unlock()
	out := make([]sup.State, 0, len(ss))
	for _, s := range ss {
		out = append(out, s.Snapshot())
	}
	return out
}

func (m *Manager) Client() config.Client {
	m.mu.Lock()
	defer m.mu.Unlock()
	return *m.f.Client
}

func (m *Manager) save() error { return m.f.Save(m.path) }

// AddExit validates an invite-derived exit, stores it and starts it.
func (m *Manager) AddExit(e config.Exit) error {
	if e.Name == "" || strings.ContainsAny(e.Name, "/ \t") {
		return errors.New("invalid exit name")
	}
	m.mu.Lock()
	for _, x := range m.f.Client.Exits {
		if x.Name == e.Name {
			m.mu.Unlock()
			return fmt.Errorf("exit name %q already used", e.Name)
		}
		if x.Index == e.Index {
			m.mu.Unlock()
			return fmt.Errorf("exit number %d already used by %q: create the other exit with a different number", e.Index, x.Name)
		}
	}
	m.f.Client.Exits = append(m.f.Client.Exits, e)
	err := m.save()
	m.mu.Unlock()
	if err != nil {
		return err
	}
	m.startExit(e)
	m.resync()
	m.logf("[panel] exit %s added", e.Name)
	return nil
}

func (m *Manager) RemoveExit(name string) error {
	m.mu.Lock()
	r, ok := m.runs[name]
	idx := -1
	for i, x := range m.f.Client.Exits {
		if x.Name == name {
			idx = i
		}
	}
	if idx < 0 {
		m.mu.Unlock()
		return fmt.Errorf("no exit %q", name)
	}
	m.f.Client.Exits = append(m.f.Client.Exits[:idx], m.f.Client.Exits[idx+1:]...)
	err := m.save()
	delete(m.runs, name)
	m.mu.Unlock()
	if ok {
		r.cancel()
		<-r.done
	}
	m.resync()
	m.logf("[panel] exit %s removed", name)
	return err
}

// SetRouting changes which traffic uses an exit (restarts its supervisor).
func (m *Manager) SetRouting(name string, sources, dests []string) error {
	m.mu.Lock()
	var e *config.Exit
	for i := range m.f.Client.Exits {
		if m.f.Client.Exits[i].Name == name {
			e = &m.f.Client.Exits[i]
		}
	}
	if e == nil {
		m.mu.Unlock()
		return fmt.Errorf("no exit %q", name)
	}
	e.Sources, e.Dests = sources, dests
	ec := *e
	err := m.save()
	r := m.runs[name]
	delete(m.runs, name)
	m.mu.Unlock()
	if err != nil {
		return err
	}
	if r != nil {
		r.cancel()
		<-r.done
	}
	m.startExit(ec)
	return nil
}

type SettingsReq struct {
	CheckEvery string  `json:"check_every"`
	SpeedTest  bool    `json:"speed_test"`
	SpeedEvery string  `json:"speed_every"`
	SpeedBytes int     `json:"speed_bytes"`
	BudgetGB   float64 `json:"speed_budget_gb"`
	Hysteresis float64 `json:"hysteresis"`
	Strategy   string  `json:"strategy"`
}

// resync pushes the settings to every supervisor (the daily speed budget is
// shared by the exits, so it changes when exits are added or removed).
func (m *Manager) resync() {
	m.mu.Lock()
	set := sup.SettingsFrom(*m.f.Client)
	var ss []*sup.Sup
	for _, x := range m.runs {
		ss = append(ss, x.s)
	}
	m.mu.Unlock()
	for _, s := range ss {
		s.SetSettings(func(x *sup.Settings) { *x = set })
	}
}

func (m *Manager) ApplySettings(r SettingsReq) error {
	c, err := time.ParseDuration(r.CheckEvery)
	if err != nil || c < 3*time.Second {
		return errors.New("check interval must be a duration >= 3s (e.g. 10s)")
	}
	sp, err := time.ParseDuration(r.SpeedEvery)
	if err != nil || sp < 30*time.Second {
		return errors.New("speed interval must be a duration >= 30s (e.g. 1m)")
	}
	if r.SpeedBytes < 256<<10 || r.SpeedBytes > 100<<20 {
		return errors.New("speed test size must be between 256 KB and 100 MB")
	}
	if r.BudgetGB < 0.1 || r.BudgetGB > 10000 {
		return errors.New("daily speed-test budget must be between 0.1 and 10000 GB")
	}
	if r.Hysteresis < 1 || r.Hysteresis > 5 {
		return errors.New("hysteresis must be between 1.0 and 5.0")
	}
	if r.Strategy != "fastest" && r.Strategy != "ordered" {
		return errors.New("strategy must be fastest or ordered")
	}
	m.mu.Lock()
	cl := m.f.Client
	cl.CheckEvery, cl.SpeedEvery, cl.SpeedBytes, cl.Hysteresis, cl.Strategy = r.CheckEvery, r.SpeedEvery, r.SpeedBytes, r.Hysteresis, r.Strategy
	on := r.SpeedTest
	cl.SpeedTest, cl.SpeedBudget = &on, r.BudgetGB
	err = m.save()
	m.mu.Unlock()
	m.resync()
	m.logf("[panel] settings changed: check %s, speed test %v every %s (%d bytes, budget %g GB/day), hysteresis %.2f, %s",
		r.CheckEvery, r.SpeedTest, r.SpeedEvery, r.SpeedBytes, r.BudgetGB, r.Hysteresis, r.Strategy)
	return err
}
