package panel

import (
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"

	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/notify"
	"lane/internal/sup"
)

// ---- forwards ----------------------------------------------------------------

// reservedPorts are ports a forward may never take.
func (m *Manager) reservedPorts() []int {
	r := m.baseReserved()
	for p := range m.f.Client.ReversePorts("") {
		r = append(r, p)
	}
	return r
}

const speedPort = 7777

func (m *Manager) checkForward(f config.Forward, skipID int) error {
	if f.Mode != "" && len(f.Members) > 0 {
		f.Exit = f.Members[0].Exit
	}
	if err := forward.Validate(f, m.reservedPorts()); err != nil {
		return err
	}
	names := map[string]bool{}
	for _, e := range m.f.Client.Exits {
		names[e.Name] = true
	}
	if !names[f.Exit] {
		return fmt.Errorf("no exit %q", f.Exit)
	}
	for _, b := range f.Backups {
		if !names[b] || b == f.Exit {
			return fmt.Errorf("bad backup exit %q", b)
		}
	}
	for _, mb := range f.Members {
		if !names[mb.Exit] {
			return fmt.Errorf("no exit %q", mb.Exit)
		}
	}
	for _, o := range m.f.Client.Forwards {
		if o.ID != skipID && forward.Overlaps(o, f) {
			return fmt.Errorf("port %s is already forwarded (%s)", forward.Name(o), o.Exit)
		}
	}
	return nil
}

// AddForward creates a forward and returns its id.
func (m *Manager) AddForward(f config.Forward) (int, error) {
	forward.Norm(&f)
	normClientIP(&f)
	if err := m.askReal(f); err != nil {
		return 0, err
	}
	m.mu.Lock()
	f.Ports = strings.ReplaceAll(f.Ports, " ", "")
	if f.Proto == "" {
		f.Proto = "tcp"
	}
	normPool(&f)
	if err := m.checkForward(f, 0); err != nil {
		m.mu.Unlock()
		return 0, err
	}
	id := 1
	for _, o := range m.f.Client.Forwards {
		id = max(id, o.ID+1)
	}
	f.ID = id
	if f.Plan != nil && f.Plan.PeriodFrom == 0 {
		f.Plan.PeriodFrom = time.Now().Unix()
	}
	m.f.Client.Forwards = append(m.f.Client.Forwards, f)
	err := m.save()
	m.mu.Unlock()
	if err != nil {
		return 0, err
	}
	m.Fwd.ResetCounters(id)
	m.Fwd.NewPeriod(id)
	m.logf("[panel] port %s/%s forwarded through %s", f.Proto, forward.Name(f), f.Exit)
	return id, m.applyForwards()
}

// UpdateForward replaces a forward's settings (its plan is kept unless given).
func (m *Manager) UpdateForward(f config.Forward) error {
	forward.Norm(&f)
	normClientIP(&f)
	for _, o := range m.Client().Forwards {
		if o.ID == f.ID && (o.ClientIP != f.ClientIP || !slices.Equal(exitsOf(o), exitsOf(f))) {
			if err := m.askReal(f); err != nil {
				return err
			}
		}
	}
	m.mu.Lock()
	f.Ports = strings.ReplaceAll(f.Ports, " ", "")
	normPool(&f)
	i := m.fwdIndex(f.ID)
	if i < 0 {
		m.mu.Unlock()
		return fmt.Errorf("no forward %d", f.ID)
	}
	if err := m.checkForward(f, f.ID); err != nil {
		m.mu.Unlock()
		return err
	}
	if f.Plan == nil {
		f.Plan = m.f.Client.Forwards[i].Plan
	}
	m.f.Client.Forwards[i] = f
	err := m.save()
	m.mu.Unlock()
	if err != nil {
		return err
	}
	return m.applyForwards()
}

// normClientIP accepts the defaults under their own names too.
func normClientIP(f *config.Forward) {
	if f.ClientIP == "tunnel" {
		f.ClientIP = ""
	}
	if f.Listen == "ipv4" {
		f.Listen = ""
	}
	for i, s := range f.AllowFrom {
		s = strings.TrimSpace(s)
		if a, err := netip.ParseAddr(s); err == nil && a.Zone() == "" {
			a = a.Unmap()
			s = netip.PrefixFrom(a, a.BitLen()).String()
		}
		f.AllowFrom[i] = s
	}
}

func (m *Manager) fwdIndex(id int) int {
	for i, f := range m.f.Client.Forwards {
		if f.ID == id {
			return i
		}
	}
	return -1
}

func (m *Manager) RemoveForward(id int) error {
	m.mu.Lock()
	i := m.fwdIndex(id)
	if i < 0 {
		m.mu.Unlock()
		return fmt.Errorf("no forward %d", id)
	}
	f := m.f.Client.Forwards[i]
	m.f.Client.Forwards = append(m.f.Client.Forwards[:i], m.f.Client.Forwards[i+1:]...)
	err := m.save()
	m.mu.Unlock()
	if err != nil {
		return err
	}
	m.Fwd.Forget(id)
	m.Met.Reset(fmt.Sprintf("port.%d", id))
	m.logf("[panel] forward %s/%s removed", f.Proto, forward.Name(f))
	return m.applyForwards()
}

// ReorderForwards sets the display order.
func (m *Manager) ReorderForwards(ids []int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(ids) != len(m.f.Client.Forwards) {
		return errors.New("send every forward id")
	}
	var out []config.Forward
	for _, id := range ids {
		i := m.fwdIndex(id)
		if i < 0 {
			return fmt.Errorf("no forward %d", id)
		}
		out = append(out, m.f.Client.Forwards[i])
	}
	m.f.Client.Forwards = out
	return m.save()
}

// SetPlan sells a forward (nil removes every limit). restart begins a new period.
func (m *Manager) SetPlan(id int, p *config.Plan, restart bool) error {
	m.mu.Lock()
	i := m.fwdIndex(id)
	if i < 0 {
		m.mu.Unlock()
		return fmt.Errorf("no forward %d", id)
	}
	f := m.f.Client.Forwards[i]
	old := f.Plan
	if p != nil {
		if old != nil && !restart {
			p.PeriodFrom = old.PeriodFrom
		}
		if p.PeriodFrom == 0 || restart {
			p.PeriodFrom = time.Now().Unix()
		}
	}
	f.Plan = p
	if err := forward.Validate(f, nil); err != nil {
		m.mu.Unlock()
		return err
	}
	m.f.Client.Forwards[i] = f
	err := m.save()
	m.mu.Unlock()
	if err != nil {
		return err
	}
	if restart || old == nil {
		m.Fwd.NewPeriod(id)
	}
	m.Note.Send(notify.Event{Kind: "changed", Exit: f.Exit, Detail: "plan " + forward.Name(f), Text: "Plan of port " + forward.Name(f) + " changed", TextFa: "پلن پورت " + forward.Name(f) + " تغییر کرد"})
	return m.applyForwards()
}

// Renew adds days to a plan (from today if it already ended); reset starts a
// fresh period with the full quota.
func (m *Manager) Renew(id, days int, reset bool) error {
	if days < 0 || days > 3650 {
		return errors.New("days must be between 0 and 3650")
	}
	m.mu.Lock()
	i := m.fwdIndex(id)
	if i < 0 || m.f.Client.Forwards[i].Plan == nil {
		m.mu.Unlock()
		return errors.New("this port has no plan to renew")
	}
	p := *m.f.Client.Forwards[i].Plan
	now := time.Now().Unix()
	if days > 0 {
		base := p.Expires
		if base < now {
			base = now
		}
		p.Expires = base + int64(days)*86400
	}
	p.Paused = false
	if reset {
		p.PeriodFrom = now
	}
	m.f.Client.Forwards[i].Plan = &p
	f := m.f.Client.Forwards[i]
	err := m.save()
	m.mu.Unlock()
	if err != nil {
		return err
	}
	if reset {
		m.Fwd.NewPeriod(id)
	}
	m.Note.Send(notify.Event{Kind: "changed", Exit: f.Exit, Detail: "renew " + forward.Name(f), Text: fmt.Sprintf("Port %s renewed (%d days)", forward.Name(f), days), TextFa: fmt.Sprintf("پورت %s تمدید شد (%d روز)", forward.Name(f), days)})
	return m.applyForwards()
}

// routes decides where each forward goes: its exit, or the first backup with
// a working tunnel.
func (m *Manager) routes() map[int]forward.Route {
	states := map[string]sup.State{}
	for _, s := range m.States() {
		states[s.Exit] = s
	}
	working := func(n string) (string, bool) {
		s, ok := states[n]
		if !ok || s.Peer == "" {
			return "", false
		}
		for _, c := range s.Carriers {
			if c.Name == s.Active && c.Up {
				return s.Peer, true
			}
		}
		return "", false
	}
	out := map[int]forward.Route{}
	peers, rtt := m.exitPeers()
	views, whys := map[int][]MemberView{}, map[int]string{}
	whys6, notes6 := map[int]string{}, map[int]string{}
	defer func() {
		for _, f := range m.Client().Forwards {
			r := out[f.ID]
			m.toSteady(f, &r, states)
			out[f.ID] = r
		}
		var exits []string
		for _, f := range m.Client().Forwards {
			if r, ok := out[f.ID]; ok && len(f.IPProtos) > 0 {
				if exits == nil {
					exits = m.exitAddrs()
				}
				r.Exits = exits
				out[f.ID] = r
			}
		}
		m.lmu.Lock()
		m.poolView, m.realWhy = views, whys
		m.sixWhy, m.sixNote = whys6, notes6
		m.lmu.Unlock()
	}()
	for _, f := range m.Client().Forwards {
		if f.Mode != "" && len(f.Members) > 0 {
			out[f.ID], views[f.ID] = m.poolRoute(f, peers, rtt)
			whys6[f.ID], notes6[f.ID] = m.poolSix(f, out[f.ID], peers)
			for _, mb := range views[f.ID] {
				if mb.HidesIP != "" {
					whys[f.ID] = mb.HidesIP
				}
			}
			continue
		}
		r := forward.Route{Exit: f.Exit}
		var why string
		for _, n := range append([]string{f.Exit}, f.Backups...) {
			if p, ok := working(n); ok {
				real, w := m.realReady(f, n, p)
				if why == "" {
					why = w
				}
				if !real && f.ClientIP == "proxy_v2" {
					continue
				}
				r = forward.Route{Exit: n, Peer: p}
				if real {
					r.Real, why = []string{p}, ""
				}
				if r.Peer6, whys6[f.ID] = m.peer6(f, n, p); r.Peer6 != "" {
					if real && m.realReady6(n, p) {
						r.Real6 = []string{r.Peer6}
					}
					notes6[f.ID] = strings.Join(m.sixDeaf(f, n, p), ", ")
				}
				break
			}
		}
		whys[f.ID] = why
		out[f.ID] = r
	}
	return out
}

func (m *Manager) closedNow(now time.Time) map[int]string {
	out := map[int]string{}
	for _, f := range m.Client().Forwards {
		out[f.ID] = forward.Closed(f, m.Fwd.U(f.ID), now)
	}
	return out
}

// applyForwards re-renders the forwarding rules when routes or states changed.
func (m *Manager) applyForwards() error {
	m.applyMu.Lock()
	defer m.applyMu.Unlock()
	fs := m.Client().Forwards
	rt := m.routes()
	cl := m.closedNow(time.Now())
	m.lmu.Lock()
	m.fwdRoute, m.fwdClosed = rt, cl
	m.lmu.Unlock()
	err := m.Fwd.Apply(fs, rt, cl)
	if err != nil {
		m.logf("[panel] forwarding rules: %v", err)
	} else {
		m.reroute(fs, rt, cl)
	}
	return err
}

// normPool keeps a pool's Exit field (used for statistics and older clients)
// on its first member, and drops pool fields from single-exit forwards.
func normPool(f *config.Forward) {
	if f.Mode == "" {
		f.Members, f.Check, f.CheckEvery, f.ManualFailback = nil, "", 0, false
		return
	}
	f.Backups = nil
	if len(f.Members) > 0 {
		f.Exit = f.Members[0].Exit
	}
}
