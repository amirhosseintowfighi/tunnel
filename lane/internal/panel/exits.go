package panel

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/notify"
)

// AddExit validates an invite-derived exit, stores it and starts it.
func (m *Manager) AddExit(e config.Exit) error {
	if !config.NameRe.MatchString(e.Name) {
		return errors.New("invalid exit name: use letters, digits, dot, dash or underscore (40 at most)")
	}
	m.StopProbe()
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
	if err := checkReversed(*m.f.Client, m.baseReserved(), e.Name, e.Carriers); err != nil {
		m.mu.Unlock()
		return err
	}
	m.f.Client.Exits = append(m.f.Client.Exits, e)
	err := m.save()
	m.mu.Unlock()
	if err != nil {
		return err
	}
	m.applyExit(e.Name)
	m.resync()
	m.logf("[panel] exit %s added", e.Name)
	return nil
}

func (m *Manager) RemoveExit(name string) error {
	m.mu.Lock()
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
	for _, f := range m.f.Client.Forwards {
		if f.Exit == name {
			m.mu.Unlock()
			return fmt.Errorf("ports %s still go through %s: move or remove them first", forward.Name(f), name)
		}
	}
	m.f.Client.Exits = append(m.f.Client.Exits[:idx], m.f.Client.Exits[idx+1:]...)
	for i := range m.f.Client.Forwards {
		f := &m.f.Client.Forwards[i]
		f.Backups = without(f.Backups, name)
		f.Members = slices.DeleteFunc(slices.Clone(f.Members), func(x config.Member) bool { return x.Exit == name })
	}
	err := m.save()
	m.mu.Unlock()
	m.applyExit(name) // it is not in the config any more: this stops it
	m.lmu.Lock()
	delete(m.lv, name)
	m.lmu.Unlock()
	m.Met.Reset("exit." + name)
	m.Bench.Forget(name)
	m.resync()
	m.applyForwards()
	m.logf("[panel] exit %s removed", name)
	return err
}

func without(l []string, x string) []string {
	var o []string
	for _, v := range l {
		if v != x {
			o = append(o, v)
		}
	}
	return o
}

func (m *Manager) editExit(name string, fn func(e *config.Exit) error) (config.Exit, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.f.Client.Exits {
		if m.f.Client.Exits[i].Name == name {
			if err := fn(&m.f.Client.Exits[i]); err != nil {
				return config.Exit{}, err
			}
			return m.f.Client.Exits[i], m.save()
		}
	}
	return config.Exit{}, fmt.Errorf("no exit %q", name)
}

// SetRouting changes which traffic uses an exit (restarts its supervisor).
func (m *Manager) SetRouting(name string, sources, dests []string) error {
	_, err := m.editExit(name, func(e *config.Exit) error { e.Sources, e.Dests = sources, dests; return nil })
	if err != nil {
		return err
	}
	m.applyExit(name)
	return nil
}

// SetEnabled turns an exit on or off; its settings stay.
func (m *Manager) SetEnabled(name string, on bool) error {
	_, err := m.editExit(name, func(e *config.Exit) error { e.Disabled = !on; return nil })
	if err != nil {
		return err
	}
	m.applyExit(name)
	m.resync()
	m.applyForwards()
	word := map[bool]string{true: "on", false: "off"}[on]
	m.logf("[panel] exit %s turned %s", name, word)
	m.Note.Send(notify.Event{Kind: "exit", Exit: name, To: word, Text: "Exit " + name + " turned " + word + " from the panel", TextFa: "خروجی " + name + map[bool]string{true: " روشن شد", false: " خاموش شد"}[on]})
	return nil
}

// Restart stops and starts all of an exit's carriers.
func (m *Manager) Restart(name string) error {
	e, ok := m.exitCfg(name)
	if !ok {
		return fmt.Errorf("no exit %q", name)
	}
	if e.Disabled {
		return errors.New("the exit is off")
	}
	if m.quotaClosed(name) {
		return errors.New("the exit used its monthly quota; raise the quota to open it")
	}
	m.applyExit(name)
	m.logf("[panel] exit %s restarted", name)
	return nil
}

// SetLabel sets an exit's display name.
func (m *Manager) SetLabel(name, label string) error {
	label = strings.TrimSpace(label)
	if len([]rune(label)) > 40 {
		return errors.New("name is too long (40 characters at most)")
	}
	_, err := m.editExit(name, func(e *config.Exit) error { e.Label = label; return nil })
	return err
}

// Approve accepts the warning of a risky carrier, or turns the carrier off.
func (m *Manager) Approve(name, carrier string, on bool, by string) error {
	was, now := false, false
	_, err := m.editExit(name, func(e *config.Exit) error {
		for _, c := range e.Carriers {
			if c.Name == carrier && c.Risk() != "" {
				was = e.Approved.Allow(c)
				e.Approved = e.Approved.Set(c, on, by)
				now = e.Approved.Allow(c)
				return nil
			}
		}
		return fmt.Errorf("no carrier %q that needs an approval", carrier)
	})
	if err != nil {
		return err
	}
	m.logf("[panel] carrier %s of exit %s %s (%s)", carrier, name, map[bool]string{true: "approved", false: "turned off"}[on], by)
	if was != now {
		m.applyExit(name)
		return nil
	}
	if s, err := m.Sup(name); err == nil {
		s.Confirmed(carrier)
	}
	return nil
}

// SetLimits sets an exit's speed cap and monthly quota.
func (m *Manager) SetLimits(name string, rate, quota float64) error {
	if rate < 0 || quota < 0 || rate > 100000 || quota > 1e7 {
		return errors.New("bad limits")
	}
	_, err := m.editExit(name, func(e *config.Exit) error { e.RateMbit, e.QuotaGB = rate, quota; return nil })
	if err != nil {
		return err
	}
	m.lmu.Lock()
	m.limitsSig = ""
	m.lmu.Unlock()
	m.applyLimits()
	m.checkExitQuota(time.Now())
	return nil
}
