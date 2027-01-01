package panel

// Adding a tunnel by itself. When no tunnel of an exit has worked well for some
// minutes, the next kind of the administrator's list is looked at with a path
// test and then tried, like a change by hand: the exit takes it back if it is
// not confirmed. It never takes away a tunnel that somebody else made, so it
// cannot lock anybody out, and while the exit cannot be reached it only waits.
// Which of the tunnels carries the traffic is decided in package sup.

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/manage"
	"lane/internal/notify"
	"lane/internal/sup"
)

const (
	autoCalm  = 2 * time.Minute // so long a tunnel must be good again before the count of bad minutes restarts
	autoRetry = 6 * time.Hour   // before a kind that did not work is tried again
	autoSecs  = 90
)

func autoOf(e config.Exit) config.AutoTunnels {
	a := config.AutoTunnels{List: []string{}}
	if e.Auto != nil {
		a = *e.Auto
	}
	if a.MaxHour == 0 {
		a.MaxHour = 2
	}
	if a.RestMin == 0 {
		a.RestMin = 15
	}
	if a.BadMin == 0 {
		a.BadMin = 5
	}
	return a
}

// limitMoves makes the choice between working tunnels calmer, too.
func limitMoves(e config.Exit) func(*sup.Settings) {
	return func(s *sup.Settings) {
		s.MinStay, s.MaxMoves = 0, 0
		if a := autoOf(e); a.On {
			s.MinStay, s.MaxMoves = time.Duration(a.RestMin)*time.Minute, a.MaxHour
		}
	}
}

// parseAuto reads "NAME" or "NAME:PORT".
func parseAuto(s string) (t config.Template, port int, err error) {
	name, p, has := strings.Cut(s, ":")
	t, ok := carrier.Template(name)
	if !ok {
		return t, 0, fmt.Errorf("there is no tunnel type %.40q", name)
	}
	if has {
		if port, err = strconv.Atoi(p); err != nil {
			return t, 0, fmt.Errorf("bad port in %.60q", s)
		}
	}
	return t, port, nil
}

// SetAuto changes the automatic choice of an exit.
func (m *Manager) SetAuto(exit string, a config.AutoTunnels) error {
	a.SNI = strings.ToLower(strings.TrimSpace(a.SNI))
	if len(a.List) > 12 || a.On && len(a.List) == 0 {
		return errors.New("choose 1 to 12 kinds of tunnels")
	}
	if a.MaxHour < 1 || a.MaxHour > 6 || a.RestMin < 5 || a.RestMin > 240 || a.BadMin < 2 || a.BadMin > 60 {
		return errors.New("limits: 1 to 6 changes an hour, 5 to 240 minutes between them, 2 to 60 bad minutes before one")
	}
	seen := map[string]bool{}
	for _, x := range a.List {
		t, port, err := parseAuto(x)
		if err != nil {
			return err
		}
		if seen[x] {
			return errors.New(x + " is in the list twice")
		}
		seen[x] = true
		if t.Proto == config.LinkProto {
			return errors.New(t.Name + " only carries engines: it is no tunnel of its own")
		}
		if kindRisk(t) != "" || t.NeedsV6 {
			return errors.New(t.Name + " needs a person's decision: add it by hand")
		}
		if err := carrier.CheckSpec(carrier.Spec{Template: t.Name, Port: port, SNI: a.SNI}); err != nil {
			return err
		}
	}
	e, err := m.editExit(exit, func(e *config.Exit) error {
		a.LastAdded = autoOf(*e).LastAdded
		e.Auto = &a
		return nil
	})
	if err != nil {
		return err
	}
	m.cj.mu.Lock()
	delete(m.cj.auto, exit)
	m.cj.mu.Unlock()
	if s, err := m.Sup(exit); err == nil {
		s.SetSettings(limitMoves(e))
	}
	return nil
}

// autoState is what the automatic choice of one exit remembers.
type autoState struct {
	bad, calm time.Time            // since when no tunnel is good, since when one is again
	tries     []time.Time          // changes that were begun
	failed    map[string]time.Time // by the entry in the list
	note      string
}

// step decides what to do now: "" = nothing.
func (a *autoState) step(now time.Time, c config.AutoTunnels, good, reachable bool) string {
	rest := time.Duration(c.RestMin) * time.Minute
	a.tries = slices.DeleteFunc(a.tries, func(t time.Time) bool { return now.Sub(t) >= max(time.Hour, rest) })
	if good {
		if a.calm.IsZero() {
			a.calm = now
		}
		if now.Sub(a.calm) >= autoCalm {
			a.bad = time.Time{}
		}
		a.note = "ok"
		return ""
	}
	a.calm = time.Time{}
	if a.bad.IsZero() {
		a.bad = now
	}
	hour := 0
	for _, t := range a.tries {
		if now.Sub(t) < time.Hour {
			hour++
		}
	}
	switch {
	case !reachable:
		a.note = "unreachable"
		return ""
	case now.Sub(a.bad) < time.Duration(c.BadMin)*time.Minute:
		a.note = "watching"
		return ""
	case len(a.tries) > 0 && now.Sub(a.tries[len(a.tries)-1]) < rest:
		a.note = "resting"
		return ""
	case hour >= c.MaxHour:
		a.note = "limit"
		return ""
	}
	for _, x := range c.List {
		if t, ok := a.failed[x]; !ok || now.Sub(t) >= autoRetry {
			return x
		}
	}
	a.note = "exhausted"
	return ""
}

func (a *autoState) fail(x string, now time.Time) {
	if a.failed == nil {
		a.failed = map[string]time.Time{}
	}
	a.failed[x] = now
}

func (m *Manager) autoLoop(ctx context.Context) {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			for _, e := range m.Client().Exits {
				if a := autoOf(e); a.On && !e.Disabled {
					m.autoTick(ctx, e, a, time.Now())
				}
			}
		}
	}
}

// autoTick looks at one exit and tries at most one kind of tunnel.
func (m *Manager) autoTick(ctx context.Context, e config.Exit, c config.AutoTunnels, now time.Time) {
	st, ok := m.state(e.Name)
	if !ok || st.Pinned != "" { // a person chose
		return
	}
	good := slices.ContainsFunc(st.Carriers, func(x sup.CState) bool { return !x.Trial && !x.Link() && !x.Shaky && x.Rating() == sup.Good })
	m.cj.mu.Lock()
	if j := m.cj.last[e.Name]; j != nil && !j.over() {
		m.cj.mu.Unlock()
		return
	}
	a := m.cj.auto[e.Name]
	if a == nil {
		a = &autoState{}
		m.cj.auto[e.Name] = a
	}
	do := a.step(now, c, good, len(m.ways(e.Name)) > 0)
	m.cj.mu.Unlock()
	if do == "" {
		return
	}
	note := func(f func()) { m.cj.mu.Lock(); f(); m.cj.mu.Unlock() }
	t, port, err := parseAuto(do)
	if err != nil {
		note(func() { a.fail(do, now) })
		return
	}
	probe := port
	if probe == 0 && !t.RandomPort {
		probe = t.Port
	}
	if kind := probeKind(t); probe != 0 || kind != "tcp" && kind != "udp" {
		r, err := m.PathTest(ctx, e.Name, kind, probe, false)
		if err == nil && slices.Contains([]string{"blocked", "noanswer", "small", "cut"}, r.Verdict) {
			m.logf("[panel] exit %s: %s is not tried, its path test says %s", e.Name, do, r.Verdict)
			note(func() { a.fail(do, now); a.note = "path" })
			return
		}
	}
	note(func() { a.tries = append(a.tries, now); a.note = "trying" })
	ch := manage.Change{Kind: "add", Secs: autoSecs, New: &manage.New{Spec: carrier.Spec{Template: t.Name, Port: port, SNI: c.SNI}}}
	if !carrier.NeedsSite(t, "", "") {
		ch.New.SNI = ""
	}
	if i := slices.IndexFunc(st.Carriers, func(x sup.CState) bool { return x.Name == c.LastAdded }); c.LastAdded != "" && i >= 0 {
		ch.Kind, ch.Name = "replace", c.LastAdded
	}
	before := m.carriersOf(e.Name)
	j, jctx, err := m.begin(e.Name, ch.Kind+" "+do, "auto")
	if err != nil {
		return
	}
	err = m.change(jctx, e.Name, ch, j, "auto")
	j.stop()
	m.finish(e.Name, j, err)
	if err != nil {
		note(func() { a.fail(do, now) })
		m.Note.Send(notify.Event{Kind: "changed", Exit: e.Name, Detail: do, To: "failed",
			Text:   "Exit " + e.Name + ": no tunnel works well, and " + do + " did not help: " + config.Redact(err.Error()),
			TextFa: "خروجی " + e.Name + ": هیچ تانلی خوب کار نمی‌کند و " + do + " هم کمکی نکرد: " + config.Redact(err.Error())})
		return
	}
	for _, x := range m.carriersOf(e.Name) {
		if !slices.ContainsFunc(before, func(y config.Carrier) bool { return y.Name == x.Name }) {
			m.editExit(e.Name, func(e *config.Exit) error {
				if e.Auto != nil {
					n := *e.Auto
					n.LastAdded = x.Name
					e.Auto = &n
				}
				return nil
			})
		}
	}
	m.Note.Send(notify.Event{Kind: "changed", Exit: e.Name, Detail: do, To: "added",
		Text:   "Exit " + e.Name + ": no tunnel worked well, so " + do + " was added",
		TextFa: "خروجی " + e.Name + ": هیچ تانلی خوب کار نمی‌کرد و " + do + " اضافه شد"})
}

// probeKind is the path test that fits a kind of tunnel.
func probeKind(t config.Template) string {
	switch {
	case t.Wire == "icmp":
		return "icmp"
	case t.Proto == "gre", t.Proto == config.LinkProto && t.Wire == "gre":
		return "gre"
	case t.Proto == "6to4", t.Proto == config.LinkProto && t.Wire == "6to4":
		return "ip41"
	case t.Wire == "esp":
		return "esp"
	}
	kind, _, _ := strings.Cut(carrier.PortKey(config.Carrier{Proto: t.Proto, Wire: t.Wire}, 0), " ")
	return kind
}
