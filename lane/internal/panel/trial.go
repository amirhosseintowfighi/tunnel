package panel

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/sup"
)

// Trying things before they count: an invite before its exit is added, and a
// new invite for an exit that is in use.

// Probe is the measurement of an invite that is not (yet) one of the exits.
type Probe struct {
	ID    string       `json:"id"`
	Host  string       `json:"host"`
	Phase string       `json:"phase"` // starting | measuring | done | cancelled
	Rows  []sup.CState `json:"rows"`
	Good  int          `json:"good"`
	Weak  int          `json:"weak"`

	cancel context.CancelFunc
	done   chan struct{}
}

type trials struct {
	mu    sync.Mutex
	probe *Probe
	swap  sync.Mutex // one replacement at a time
}

// swapWait is how long a new invite has to bring up a carrier.
var swapWait = 40 * time.Second

// indexFree says why exit number idx cannot be used by an exit called name.
func (m *Manager) indexFree(idx int, name string) error {
	for _, x := range m.Client().Exits {
		if x.Index == idx && x.Name != name {
			return fmt.Errorf("exit number %d already used by %q: create the other exit with a different number", idx, x.Name)
		}
	}
	return nil
}

// StartProbe measures every carrier of an invite. Nothing is saved, and the
// exits in use are not touched.
func (m *Manager) StartProbe(e config.Exit) (string, error) {
	if err := m.indexFree(e.Index, ""); err != nil {
		return "", err
	}
	e.Name, e.Approved = "test", nil
	b := make([]byte, 6)
	rand.Read(b)
	ctx, cancel := context.WithCancel(m.context())
	p := &Probe{ID: hex.EncodeToString(b), Host: e.Host, Phase: "starting", cancel: cancel, done: make(chan struct{})}
	for _, c := range e.Carriers {
		p.Rows = append(p.Rows, sup.NewState(e, c))
	}
	m.trial.mu.Lock()
	defer m.trial.mu.Unlock()
	if old := m.trial.probe; old != nil && old.Phase != "done" && old.Phase != "cancelled" {
		cancel()
		return "", errBusy
	}
	m.trial.probe = p
	go m.runProbe(ctx, p, e)
	return p.ID, nil
}

func (m *Manager) runProbe(ctx context.Context, p *Probe, e config.Exit) {
	defer close(p.done)
	defer p.cancel()
	set := func(fn func()) { m.trial.mu.Lock(); fn(); m.trial.mu.Unlock() }
	hs := make([]*carrier.Handle, len(e.Carriers))
	var wg sync.WaitGroup
	for i, c := range e.Carriers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h, st := sup.Bring(ctx, e, c, func(string, ...any) {})
			hs[i] = h
			st.Note = config.Redact(st.Note)
			set(func() { p.Rows[i] = st })
		}()
	}
	wg.Wait()
	set(func() { p.Phase = "measuring" })
	for i := range hs { // one after the other: they share the line
		if ctx.Err() == nil {
			st := sup.Rate(hs[i], p.Rows[i])
			set(func() {
				p.Rows[i] = st
				if st.Link() {
					return
				}
				switch st.Verdict {
				case sup.Good:
					p.Good++
				case sup.Weak:
					p.Weak++
				}
			})
		}
	}
	for _, h := range hs {
		if h != nil {
			wg.Add(1)
			go func() { defer wg.Done(); h.Stop() }()
		}
	}
	wg.Wait()
	set(func() {
		p.Phase = "done"
		if ctx.Err() != nil {
			p.Phase = "cancelled"
		}
	})
}

// GetProbe returns a copy of a probe.
func (m *Manager) GetProbe(id string) (Probe, bool) {
	m.trial.mu.Lock()
	defer m.trial.mu.Unlock()
	if m.trial.probe == nil || m.trial.probe.ID != id {
		return Probe{}, false
	}
	p := *m.trial.probe
	p.Rows = append([]sup.CState(nil), p.Rows...)
	return p, true
}

// StopProbe ends a running probe and waits until its tunnels are gone, so that
// an exit with the same number can start.
func (m *Manager) StopProbe() {
	m.trial.mu.Lock()
	p := m.trial.probe
	m.trial.mu.Unlock()
	if p != nil {
		p.cancel()
		<-p.done
	}
}

// ReplaceInvite gives an exit the keys, address and carriers of a new invite
// and keeps the rest: name, routing, limits, ports. If none of the new
// carriers comes up, the old invite is put back.
func (m *Manager) ReplaceInvite(name string, e config.Exit) error {
	if !m.trial.swap.TryLock() {
		return errors.New("another invite is being tried")
	}
	defer m.trial.swap.Unlock()
	if err := m.indexFree(e.Index, name); err != nil {
		return err
	}
	m.StopProbe()
	var old config.Exit
	_, err := m.editExit(name, func(x *config.Exit) error {
		old = *x
		n := old
		n.Host, n.Index, n.ID, n.Carriers = e.Host, e.Index, e.ID, e.Carriers
		if n.Ways = e.Ways; n.Ways == nil {
			n.Ways = config.WaysOf(old.Ways, e.Carriers)
		}
		n.Approved = nil
		for _, c := range n.Carriers { // the same kind of risk under the same name stays accepted
			if a, ok := old.Approved[c.Name]; ok && old.Approved.Allow(c) && c.Risk() != "" {
				if n.Approved == nil {
					n.Approved = config.Approvals{}
				}
				n.Approved[c.Name] = a
			}
		}
		*x = n
		return nil
	})
	if err != nil {
		return err
	}
	m.logf("[panel] trying the new invite of exit %s", name)
	m.applyExit(name)
	if old.Disabled || m.quotaClosed(name) {
		return nil // it does not run: nothing to try
	}
	ctx := m.context()
	for end := time.Now().Add(swapWait); time.Now().Before(end) && ctx.Err() == nil; time.Sleep(500 * time.Millisecond) {
		if st, ok := m.state(name); ok && st.Active != "" {
			m.applyForwards()
			m.logf("[panel] exit %s uses its new invite", name)
			return nil
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	_, err = m.editExit(name, func(x *config.Exit) error {
		x.Host, x.Index, x.ID, x.Carriers, x.Approved, x.Ways = old.Host, old.Index, old.ID, old.Carriers, old.Approved, old.Ways
		return nil
	})
	m.applyExit(name)
	m.logf("[panel] exit %s: no carrier of the new invite came up; the old one is back", name)
	return errors.Join(errors.New("no carrier of the new invite came up; the old one is back in use"), err)
}

// Stuck names an exit whose supervisor hangs, for the watchdog.
func (m *Manager) Stuck() string {
	m.mu.Lock()
	var ss []*sup.Sup
	for _, r := range m.runs {
		ss = append(ss, r.s)
	}
	m.mu.Unlock()
	for _, s := range ss {
		if d := s.Stuck(time.Now()); d > 0 {
			return fmt.Sprintf("the supervisor of exit %s has not moved for %s", s.Name(), d.Round(time.Second))
		}
	}
	return ""
}
