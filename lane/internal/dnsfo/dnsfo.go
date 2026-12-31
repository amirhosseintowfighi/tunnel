// Package dnsfo keeps a Cloudflare DNS record pointed at a healthy server.
//
// Given a record (tunnel.example.com) and an ordered list of candidate
// targets (the IPs of your entry servers), it health-checks each one and
// makes sure the record resolves to one that is up. When the
// current target goes down it fails over to the first healthy one, and stays
// there while that one works: moving the record back as soon as an earlier
// target recovers would only cut users off a second time. This is the
// "automatic DNS replacement in Cloudflare" feature: users keep using one
// domain and always land on a server that answers.
package dnsfo

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"sync"
	"time"

	"lane/internal/cloudflare"
	"lane/internal/config"
)

// HealthFunc reports whether a target (IP or host) is up. The default dials
// TCP; tests inject their own.
type HealthFunc func(ctx context.Context, target string, port int, timeout time.Duration) bool

// Status is the last known state, for the panel.
type Status struct {
	Enabled   bool      `json:"enabled"`
	Record    string    `json:"record"`
	Current   string    `json:"current"` // the target the record points at now
	Healthy   []string  `json:"healthy"` // targets that passed the last check
	Down      []string  `json:"down"`    // targets that failed the last check
	LastRun   time.Time `json:"last_run"`
	LastError string    `json:"last_error,omitempty"`
	Changes   int       `json:"changes"`        // times the record has been repointed
	AAAA      *Status   `json:"aaaa,omitempty"` // the record of the same name for IPv6
}

// Manager runs the failover loop.
type Manager struct {
	cfg    config.CloudflareDNS
	cf     *cloudflare.Client
	zoneID string
	health HealthFunc

	six *Manager // the AAAA record next to an A record

	mu sync.Mutex
	st Status
}

// New builds a manager. health may be nil (defaults to a TCP dial).
func New(cfg config.CloudflareDNS, health HealthFunc) *Manager {
	if health == nil {
		health = TCPHealth
	}
	m := &Manager{
		cf:     cloudflare.New(cfg.Token),
		health: health,
		st:     Status{Enabled: true, Record: cfg.Record},
	}
	four, six := split(cfg)
	if len(six) > 0 && len(four) > 0 {
		c6 := cfg
		c6.Type, c6.Targets, c6.Targets6 = "AAAA", six, nil
		m.six = New(c6, health)
	} else if len(six) > 0 {
		cfg.Type, four = "AAAA", six
	}
	cfg.Targets, cfg.Targets6 = four, nil
	m.cfg = cfg
	return m
}

// split sorts the targets by the record they belong to: an IPv6 address among
// the others can only be meant for an AAAA record.
func split(cfg config.CloudflareDNS) (four, six []string) {
	for _, t := range append(slices.Clone(cfg.Targets), cfg.Targets6...) {
		a, err := netip.ParseAddr(t)
		if err == nil {
			t = a.Unmap().String() // as Cloudflare writes it, to compare with
		}
		if cfg.Type == "AAAA" || err == nil && a.Unmap().Is6() {
			six = append(six, t)
		} else {
			four = append(four, t)
		}
	}
	return four, six
}

// TCPHealth reports whether target accepts a TCP connection on port.
func TCPHealth(ctx context.Context, target string, port int, timeout time.Duration) bool {
	d := net.Dialer{Timeout: timeout}
	c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(target, fmt.Sprint(port)))
	if err != nil {
		return false
	}
	c.Close()
	return true
}

// Status returns a copy of the last known state.
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.st
	if m.six != nil {
		s6 := m.six.Status()
		st.AAAA = &s6
	}
	return st
}

// Run reconciles on a ticker until ctx ends.
func (m *Manager) Run(ctx context.Context, lg func(string, ...any)) {
	interval := time.Duration(m.cfg.IntervalSec) * time.Second
	if interval < 10*time.Second {
		interval = 30 * time.Second
	}
	// Resolve the zone once (retry on the ticker if it fails).
	t := time.NewTimer(0)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if err := m.Reconcile(ctx); err != nil && lg != nil && ctx.Err() == nil {
			lg("dns-failover: %v", err)
		}
		t.Reset(interval)
	}
}

// Reconcile runs one health check + repoint cycle. It is the unit the loop
// calls and the tests drive directly. The records of IPv4 and IPv6 follow the
// health of their own targets: a server may be reachable by one only.
func (m *Manager) Reconcile(ctx context.Context) error {
	if m.six == nil {
		return m.reconcile(ctx)
	}
	var err6 error
	done := make(chan struct{})
	go func() { defer close(done); err6 = m.six.reconcile(ctx) }()
	err := m.reconcile(ctx)
	<-done
	if err6 != nil {
		err6 = fmt.Errorf("AAAA: %w", err6)
	}
	return errors.Join(err, err6)
}

func (m *Manager) reconcile(ctx context.Context) error {
	cfg := m.cfg
	port := cfg.CheckPort
	if port == 0 {
		port = 443
	}
	timeout := 5 * time.Second

	up := make([]bool, len(cfg.Targets))
	var wg sync.WaitGroup
	for i, tgt := range cfg.Targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// one lost SYN is not an outage: a target is down after two failures
			up[i] = m.health(ctx, tgt, port, timeout) || m.health(ctx, tgt, port, timeout)
		}()
	}
	wg.Wait()
	if ctx.Err() != nil {
		return ctx.Err() // stopping: the checks were cut short and say nothing
	}
	var healthy, down []string
	for i, tgt := range cfg.Targets {
		if up[i] {
			healthy = append(healthy, tgt)
		} else {
			down = append(down, tgt)
		}
	}

	m.setStatus(func(s *Status) {
		s.Healthy, s.Down, s.LastRun, s.LastError = healthy, down, time.Now(), ""
	})

	if len(healthy) == 0 {
		err := fmt.Errorf("every target is down (%v); leaving the record unchanged", cfg.Targets)
		m.setStatus(func(s *Status) { s.LastError = err.Error() })
		return err
	}

	if m.zoneID == "" {
		id, err := m.cf.ZoneID(ctx, cfg.Zone)
		if err != nil {
			m.setStatus(func(s *Status) { s.LastError = err.Error() })
			return err
		}
		m.zoneID = id
	}

	recType := cfg.Type
	if recType == "" {
		recType = "A"
	}

	// Keep the current target if it is still healthy (avoid needless flaps);
	// otherwise pick the highest-priority healthy one.
	want := healthy[0]
	cur, ok, err := m.cf.FindRecord(ctx, m.zoneID, recType, cfg.Record)
	if err != nil {
		m.setStatus(func(s *Status) { s.LastError = err.Error() })
		return err
	}
	if ok && contains(healthy, cur.Content) {
		want = cur.Content
	}

	changed := !ok || cur.Content != want
	if _, err := m.cf.SetRecord(ctx, m.zoneID, recType, cfg.Record, want, cfg.TTL, cfg.Proxied); err != nil {
		m.setStatus(func(s *Status) { s.LastError = err.Error() })
		return err
	}
	m.setStatus(func(s *Status) {
		s.Current = want
		if changed {
			s.Changes++
		}
	})
	return nil
}

func (m *Manager) setStatus(fn func(*Status)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	fn(&m.st)
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
