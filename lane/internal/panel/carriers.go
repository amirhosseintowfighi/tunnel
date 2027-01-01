package panel

// Managing the carriers of an exit from here, see package manage: the exit tries
// a change next to what runs, this side looks whether it works and confirms. If
// it does not, both sides stay with what they had.

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"slices"
	"strconv"
	"sync"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/control"
	"lane/internal/manage"
	"lane/internal/pathtest"
	"lane/internal/speed"
	"lane/internal/sup"
)

// CarrierJob is a change on its way, or how the last one ended.
type CarrierJob struct {
	What  string      `json:"what"`
	By    string      `json:"by"`
	At    int64       `json:"at"`
	Phase string      `json:"phase"`           // asking | starting | testing | confirming | done | failed | undone
	Until int64       `json:"until,omitempty"` // the exit goes back then by itself
	Error string      `json:"error,omitempty"`
	Tried *sup.CState `json:"tried,omitempty"`
	stop  context.CancelFunc
}

func (j CarrierJob) over() bool {
	return j.Phase == "done" || j.Phase == "failed" || j.Phase == "undone"
}

type carrierJobs struct {
	mu   sync.Mutex
	last map[string]*CarrierJob
	auto map[string]*autoState
	call func(ctx context.Context, e config.Exit, peer, op string, in, out any) error
	rate func(s *sup.Sup, name string) (sup.CState, bool)
}

func newCarrierJobs() carrierJobs {
	return carrierJobs{last: map[string]*CarrierJob{}, auto: map[string]*autoState{}, call: callManage, rate: rateTrial}
}

func callManage(ctx context.Context, e config.Exit, peer, op string, in, out any) error {
	cert, err := tls.X509KeyPair([]byte(e.ID.CertPEM), []byte(e.ID.KeyPEM))
	if err != nil {
		return err
	}
	return control.Call(ctx, net.JoinHostPort(peer, strconv.Itoa(speed.Port)), cert, "carriers."+op, in, out)
}

func rateTrial(s *sup.Sup, name string) (sup.CState, bool) {
	h, st, ok := s.Look(name)
	if !ok || h == nil {
		return st, false
	}
	st = sup.Rate(h, st)
	s.Rated(name, st)
	return st, true
}

var errNoWay = errors.New("no encrypted tunnel to the exit works now, and the exit takes changes only through one")

// ways lists the exit's tunnels that a request may take, the one in use first
// and those in last at the end.
func (m *Manager) ways(exit string, last ...string) (peers []string) {
	st, _ := m.state(exit)
	var first, rest, end []string
	for _, c := range st.Carriers {
		switch {
		case !c.Up || c.Peer == "" || c.Link() || c.Risk == config.RiskPlain:
		case slices.Contains(last, c.Name):
			end = append(end, c.Peer)
		case c.Name == st.Active:
			first = append(first, c.Peer)
		default:
			rest = append(rest, c.Peer)
		}
	}
	return slices.Concat(first, rest, end)
}

// askExit asks through one tunnel after the other until there is an answer. A
// request that changes something must bear being asked twice.
func (m *Manager) askExit(ctx context.Context, exit, op string, in, out any, last ...string) error {
	e, ok := m.exitCfg(exit)
	if !ok {
		return fmt.Errorf("no exit %q", exit)
	}
	err := errNoWay
	for _, p := range m.ways(exit, last...) {
		c, cancel := context.WithTimeout(ctx, 10*time.Second)
		err = m.cj.call(c, e, p, op, in, out)
		cancel()
		var said control.Refused
		if err == nil || errors.As(err, &said) || ctx.Err() != nil {
			break
		}
	}
	if errors.Is(err, control.ErrOld) || errors.Is(err, control.ErrUnknown) {
		return errors.New("the exit runs an older FastLane: update it first")
	}
	return err
}

// CarrierView is what the page of an exit shows. It holds no keys.
type CarrierView struct {
	On       bool               `json:"on"`
	Error    string             `json:"error,omitempty"` // the exit could not be asked
	Version  string             `json:"version,omitempty"`
	Carriers []CarrierRow       `json:"carriers"`
	Kinds    []Kind             `json:"kinds,omitempty"`
	History  []manage.Past      `json:"history,omitempty"`
	Pending  string             `json:"pending,omitempty"`
	Last     *manage.Outcome    `json:"last,omitempty"`
	Differs  bool               `json:"differs,omitempty"` // this server uses another list
	EntryIP  bool               `json:"entry_ip"`
	EntryIP6 bool               `json:"entry_ip6"`
	Auto     config.AutoTunnels `json:"auto"`
	AutoNote string             `json:"auto_note,omitempty"`
	Job      *CarrierJob        `json:"job,omitempty"`
}

type CarrierRow struct {
	Name      string `json:"name"`
	Proto     string `json:"proto"`
	Wire      string `json:"wire,omitempty"`
	Port      int    `json:"port,omitempty"`
	Direction string `json:"direction,omitempty"`
	Transport string `json:"transport,omitempty"`
	CDN       string `json:"cdn,omitempty"`
	SNI       string `json:"sni,omitempty"`
	Off       bool   `json:"off,omitempty"`
	Risk      string `json:"risk,omitempty"`
	Approved  bool   `json:"approved"`
	Note      string `json:"note,omitempty"`
	// An engine that can go over a link, the one it uses ("" = none) and how.
	CanRide bool   `json:"can_ride,omitempty"`
	Over    string `json:"over,omitempty"`
	Path    string `json:"path,omitempty"`
}

// Kind is something that can be added.
type Kind struct {
	Name      string `json:"name"`
	Port      int    `json:"port,omitempty"` // the usual one; 0 = it has none, or no choice
	Random    bool   `json:"random,omitempty"`
	Risk      string `json:"risk,omitempty"`
	NeedsSNI  bool   `json:"needs_sni,omitempty"`
	HasPath   bool   `json:"has_path,omitempty"` // a path and a Host header can be chosen
	NeedsIP   bool   `json:"needs_ip,omitempty"`
	NeedsV6   bool   `json:"needs_v6,omitempty"`
	NeedsFake bool   `json:"needs_fake,omitempty"`
	Reverse   bool   `json:"reverse,omitempty"` // the exit can also be the one that connects
	Via       []Via  `json:"via,omitempty"`     // the transports, the usual one first
	Link      bool   `json:"link,omitempty"`    // it only carries engines, see config.Way
	Why       string `json:"why,omitempty"`     // it cannot run on the exit
}

// Via is a transport that both servers know.
type Via struct {
	Name     string `json:"name"`
	UDP      bool   `json:"udp,omitempty"`
	CDN      bool   `json:"cdn,omitempty"`
	NeedsSNI bool   `json:"needs_sni,omitempty"`
}

func vias(t config.Template, known []string) (l []Via) {
	for _, x := range config.Transports[t.Proto] {
		if x.Name == "" || slices.Contains(known, x.Name) {
			l = append(l, Via{Name: x.Name, UDP: x.UDP, CDN: x.CDN, NeedsSNI: carrier.NeedsSite(t, x.Name, "")})
		}
	}
	if len(l) < 2 {
		return nil
	}
	return l
}

func kindRisk(t config.Template) string {
	return config.Carrier{Proto: t.Proto, Wire: t.Wire, Secret: "x", Sealed: true}.Risk()
}

func (m *Manager) Carriers(ctx context.Context, exit string) (CarrierView, error) {
	e, ok := m.exitCfg(exit)
	if !ok {
		return CarrierView{}, fmt.Errorf("no exit %q", exit)
	}
	v := CarrierView{Auto: autoOf(e), Carriers: []CarrierRow{}}
	m.cj.mu.Lock()
	if j := m.cj.last[exit]; j != nil {
		c := *j
		v.Job = &c
	}
	if a := m.cj.auto[exit]; a != nil {
		v.AutoNote = a.note
	}
	m.cj.mu.Unlock()
	var l manage.List
	if err := m.askExit(ctx, exit, "list", struct{}{}, &l); err != nil {
		v.Error = err.Error()
		for _, c := range e.Carriers { // what is known here
			v.Carriers = append(v.Carriers, row(c, e.Approved.Allow(c), "", e.Ways[c.Name]))
		}
		return v, nil
	}
	v.On, v.Version, v.History, v.Pending, v.Last, v.EntryIP, v.EntryIP6 = l.On, l.Version, l.History, l.Pending, l.Last, l.EntryIP, l.EntryIP6
	if !l.On {
		return v, nil
	}
	for _, c := range l.Carriers {
		v.Carriers = append(v.Carriers, row(c.Carrier, c.Approved, c.Note, e.Ways[c.Name]))
	}
	v.Differs = l.Pending == "" && !sameCarriers(used(l), e.Carriers)
	for _, t := range config.Catalog {
		k := Kind{Name: t.Name, Random: t.RandomPort, Risk: kindRisk(t), NeedsSNI: carrier.NeedsSite(t, "", ""), Link: t.Proto == config.LinkProto, HasPath: config.Carrier{Proto: t.Proto, Wire: t.Wire}.IsWSS(), NeedsIP: t.NeedsEntryIP, NeedsV6: t.NeedsV6, NeedsFake: t.Wire == "spoof"}
		if t.Wire != "dns" {
			k.Port = t.Port
		}
		i := slices.IndexFunc(l.Offers, func(o manage.Offer) bool { return o.Name == t.Name })
		if i < 0 {
			continue // an older exit does not have it
		}
		k.Why, k.Reverse = l.Offers[i].Why, l.Offers[i].Reverse
		k.Via = vias(t, l.Offers[i].Transports)
		v.Kinds = append(v.Kinds, k)
	}
	return v, nil
}

func row(c config.Carrier, approved bool, note string, w config.Way) CarrierRow {
	return CarrierRow{Name: c.Name, Proto: c.Proto, Wire: c.Wire, Port: c.Port, Direction: c.Direction, Transport: c.Transport, CDN: c.CDN, SNI: c.SNI, Off: c.Off, Risk: c.Risk(), Approved: approved, Note: note, CanRide: c.CanRide() == nil, Over: w.Over, Path: w.Path}
}

// used is what of the exit's list belongs into the config here.
func used(l manage.List) (out []config.Carrier) {
	for _, c := range l.Carriers {
		if !c.Off {
			out = append(out, c.Carrier)
		}
	}
	return out
}

func sameCarrier(a, b config.Carrier) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

func sameCarriers(a, b []config.Carrier) bool {
	return len(a) == len(b) && !slices.ContainsFunc(a, func(x config.Carrier) bool {
		return !slices.ContainsFunc(b, func(y config.Carrier) bool { return sameCarrier(x, y) })
	})
}

// begin takes the exit's lock: one change at a time.
func (m *Manager) begin(exit, what, by string) (*CarrierJob, context.Context, error) {
	m.cj.mu.Lock()
	defer m.cj.mu.Unlock()
	if j := m.cj.last[exit]; j != nil && !j.over() {
		return nil, nil, errors.New("another change of this exit is running: " + j.What)
	}
	ctx, cancel := context.WithCancel(m.context())
	j := &CarrierJob{What: what, By: by, At: time.Now().Unix(), Phase: "asking", stop: cancel}
	m.cj.last[exit] = j
	return j, ctx, nil
}

func (m *Manager) phase(j *CarrierJob, f func()) { m.cj.mu.Lock(); f(); m.cj.mu.Unlock() }

// ChangeCarriers starts a change; Carriers tells how it goes.
func (m *Manager) ChangeCarriers(exit string, c manage.Change, by string) error {
	if _, err := m.Sup(exit); err != nil {
		return err
	}
	what := c.Kind + " " + c.Name + c.Back
	if c.New != nil {
		what = c.Kind + " " + c.New.Template
	}
	j, ctx, err := m.begin(exit, what, by)
	if err != nil {
		return err
	}
	go func() {
		defer j.stop()
		m.finish(exit, j, m.change(ctx, exit, c, j, by))
	}()
	return nil
}

func (m *Manager) finish(exit string, j *CarrierJob, err error) {
	m.phase(j, func() {
		j.Until = 0
		switch {
		case err == nil:
			j.Phase = "done"
		case errors.Is(err, context.Canceled):
			j.Phase = "undone"
		default:
			j.Phase, j.Error = "failed", config.Redact(err.Error())
		}
	})
	m.logf("[panel] exit %s, tunnels: %s (%s): %s %s", exit, j.What, j.By, j.Phase, j.Error)
}

// StopChange takes back a change that is not confirmed yet.
func (m *Manager) StopChange(exit string) error {
	m.cj.mu.Lock()
	defer m.cj.mu.Unlock()
	j := m.cj.last[exit]
	if j == nil || j.over() || j.Phase == "confirming" {
		return errors.New("no change is on trial")
	}
	j.stop()
	return nil
}

func randToken(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

const settle = 4 * time.Second // from an answer until the exit did what it said

func (m *Manager) change(ctx context.Context, exit string, c manage.Change, j *CarrierJob, by string) error {
	s, err := m.Sup(exit)
	if err != nil {
		return err
	}
	var l manage.List
	if err := m.askExit(ctx, exit, "list", struct{}{}, &l, c.Name); err != nil {
		return err
	}
	if !l.On {
		return errors.New("the exit does not allow changes from here yet: run there  sudo fastlane manage on")
	}
	if c.Version == "" {
		c.Version = l.Version
	}
	e, _ := m.exitCfg(exit)
	if n := c.New; n != nil {
		if n.EntryIP == "" {
			n.EntryIP = e.ID.PublicIP
		}
		if n.Transport != "" && !slices.ContainsFunc(l.Offers, func(o manage.Offer) bool { return o.Name == n.Template && slices.Contains(o.Transports, n.Transport) }) {
			return errors.New("the exit does not know the transport " + n.Transport + " of " + n.Template + "; is its FastLane older?")
		}
		if n.Direction != "" {
			if !slices.ContainsFunc(l.Offers, func(o manage.Offer) bool { return o.Name == n.Template && o.Reverse }) {
				return errors.New("the exit cannot open the connections of " + n.Template + " itself; is its FastLane older?")
			}
			if n.Port, err = m.entryPort(n.Port); err != nil {
				return err
			}
		}
	}
	var p manage.Prepared
	if err := m.askExit(ctx, exit, "prepare", c, &p, c.Name); err != nil {
		return err
	}
	end := time.Now().Add(time.Duration(p.Secs) * time.Second)
	m.phase(j, func() { j.Phase, j.Until = "starting", end.Unix() })
	type ref struct {
		ID string `json:"id"`
	}
	var start []string
	for _, x := range p.Start {
		start = append(start, x.Name)
	}
	// From here on the exit goes back by itself; undo only makes it sooner.
	undo := func(err error) error {
		s.Remove(start)
		u, cancel := context.WithTimeout(m.context(), 8*time.Second)
		defer cancel()
		var o manage.Outcome
		m.askExit(u, exit, "undo", ref{p.ID}, &o, append(start, p.Hold...)...)
		return err
	}
	if c.New != nil && c.New.EntryIP != "" && (e.ID.PublicIP == "" || c.New.Direction != "") {
		e.ID.PublicIP = c.New.EntryIP
	}
	if err := m.checkReversed(exit, p.Start); err != nil {
		return undo(err)
	}
	for _, x := range p.Start {
		if x.Risk() != "" && !e.Approved.Allow(x) {
			if c.Kind != "back" && c.Kind != "on" && (c.New == nil || c.New.Accept != x.Risk()) {
				return undo(errors.New(x.Name + " needs the warning to be accepted"))
			}
			e.Approved = e.Approved.Set(x, true, by)
		}
	}
	tctx, cancel := context.WithDeadline(ctx, end.Add(-6*time.Second)) // the rest is for the confirmation
	defer cancel()
	wait := func(d time.Duration) bool {
		select {
		case <-tctx.Done():
			return false
		case <-time.After(d):
			return true
		}
	}
	failed := func(why string) error {
		if ctx.Err() != nil {
			return undo(context.Canceled)
		}
		return undo(errors.New(why))
	}
	if !wait(settle) {
		return failed("the time was too short")
	}
	if len(p.Start) == 0 {
		// is the exit still reachable without what goes?
		m.phase(j, func() { j.Phase = "testing" })
		for {
			gone := false
			st, _ := m.state(exit)
			for _, x := range st.Carriers {
				if x.Up && !x.Link() && x.Risk != config.RiskPlain && !slices.Contains(p.Gone, x.Name) {
					gone = m.cj.call(tctx, e, x.Peer, "list", struct{}{}, &l) == nil
				}
				if gone {
					break
				}
			}
			if gone {
				break
			}
			if !wait(time.Second) {
				return failed("no other encrypted tunnel works without it")
			}
		}
	} else {
		if err := s.Add(e, p.Start, true); err != nil {
			return undo(err)
		}
		for _, n := range start {
			for {
				if now, _ := m.Sup(exit); now != s {
					return failed("the exit was restarted here")
				}
				h, st, _ := s.Look(n)
				m.phase(j, func() { j.Tried = &st })
				if h != nil {
					break
				}
				if !wait(500 * time.Millisecond) {
					return failed(n + " did not come up: " + m.whyDown(exit, n, st.Note))
				}
			}
		}
		m.phase(j, func() { j.Phase = "testing" })
		for _, n := range start {
			st, ok := m.cj.rate(s, n)
			m.phase(j, func() { j.Tried = &st })
			if tctx.Err() != nil {
				return failed("the test took too long")
			}
			if v := st.Rating(); !ok || v == "down" || v == "cut" {
				return failed(fmt.Sprintf("%s came up, but moves no data: %s", n, st.Note))
			}
		}
	}
	m.phase(j, func() { j.Phase = "confirming" })
	sure, err := m.confirm(e, exit, p.ID, end, ref{p.ID}, append(p.Gone, p.Hold...))
	if err != nil {
		return undo(err)
	}
	var keep []config.Carrier
	for _, x := range p.After {
		if !x.Off {
			keep = append(keep, x)
		}
	}
	if !sure {
		// The exit has one list or the other. Knowing both, this side works with either.
		keep = union(keep, m.carriersOf(exit))
	}
	if err := m.storeCarriers(exit, keep, e.Approved, e.ID.PublicIP); err != nil {
		return err
	}
	s.Accept(start)
	if !sure {
		return errors.New("the exit did not answer the confirmation: both the old and the new tunnels are kept here; load the exit's list once it answers")
	}
	s.Remove(p.Gone)
	m.applyForwards()
	return nil
}

// whyDown asks the exit why a carrier on trial does not run; if it does run
// there, what was seen here has to do.
func (m *Manager) whyDown(exit, name, here string) string {
	ctx, cancel := context.WithTimeout(m.context(), 5*time.Second)
	defer cancel()
	var l manage.List
	if m.askExit(ctx, exit, "list", struct{}{}, &l) == nil {
		for _, c := range l.Carriers {
			if c.Name == name && c.Note != "" {
				return "on the exit: " + c.Note
			}
		}
	}
	if here == "" {
		return "no answer through it; a firewall on the exit, or it is blocked on the way"
	}
	return here
}

// confirm tells the exit that the change works. sure is false if it is unknown
// whether that arrived.
func (m *Manager) confirm(e config.Exit, exit, id string, end time.Time, in any, last []string) (sure bool, err error) {
	ctx, cancel := context.WithDeadline(m.context(), end.Add(20*time.Second))
	defer cancel()
	for {
		var o manage.Outcome
		err := m.askExit(ctx, exit, "confirm", in, &o, last...)
		var said control.Refused
		if err == nil {
			return true, nil
		}
		if errors.As(err, &said) {
			return true, err
		}
		select {
		case <-ctx.Done():
			return false, nil
		case <-time.After(time.Second):
		}
	}
}

func union(a, b []config.Carrier) []config.Carrier {
	for _, x := range b {
		if !slices.ContainsFunc(a, func(y config.Carrier) bool { return y.Name == x.Name || y.Subnet == x.Subnet }) {
			a = append(a, x)
		}
	}
	return a
}

func (m *Manager) carriersOf(exit string) []config.Carrier {
	e, _ := m.exitCfg(exit)
	return e.Carriers
}

func (m *Manager) storeCarriers(exit string, l []config.Carrier, a config.Approvals, ip string) error {
	_, err := m.editExit(exit, func(x *config.Exit) error {
		n := *x
		n.Carriers, n.ID.PublicIP = l, ip
		n.Approved, n.Ways = nil, config.WaysOf(x.Ways, l)
		for _, c := range l {
			if ap, ok := a[c.Name]; ok && c.Risk() != "" {
				if n.Approved == nil {
					n.Approved = config.Approvals{}
				}
				n.Approved[c.Name] = ap
			}
		}
		if err := n.CheckInvite(); err != nil {
			return err
		}
		*x = n
		return nil
	})
	return err
}

// SyncCarriers takes over the list of the exit, after it was changed there. What
// both have keeps running; a risky carrier waits for its approval.
func (m *Manager) SyncCarriers(exit, by string) error {
	j, ctx, err := m.begin(exit, "take over the list of the exit", by)
	if err != nil {
		return err
	}
	defer j.stop()
	err = m.sync(ctx, exit)
	m.finish(exit, j, err)
	return err
}

func (m *Manager) sync(ctx context.Context, exit string) error {
	s, err := m.Sup(exit)
	if err != nil {
		return err
	}
	var l manage.List
	if err := m.askExit(ctx, exit, "list", struct{}{}, &l); err != nil {
		return err
	}
	switch {
	case !l.On:
		return errors.New("the exit does not allow it yet: run there  sudo fastlane manage on")
	case l.Pending != "":
		return errors.New("a change is on trial on the exit: " + l.Pending)
	}
	e, _ := m.exitCfg(exit)
	want := used(l)
	var add []config.Carrier
	var drop []string
	for _, c := range e.Carriers {
		if !slices.ContainsFunc(want, func(x config.Carrier) bool { return sameCarrier(x, c) }) {
			drop = append(drop, c.Name)
		}
	}
	for _, c := range want {
		if !slices.ContainsFunc(e.Carriers, func(x config.Carrier) bool { return sameCarrier(x, c) }) {
			add = append(add, c)
		}
	}
	if err := m.checkReversed(exit, want); err != nil {
		return err
	}
	if err := m.storeCarriers(exit, want, e.Approved, e.ID.PublicIP); err != nil {
		return err
	}
	e, _ = m.exitCfg(exit)
	s.Remove(drop)
	if err := s.Add(e, add, false); err != nil {
		return err
	}
	m.applyForwards()
	return nil
}

// PathResult is one row of a path test.
type PathResult struct {
	Kind    string          `json:"kind"`
	Port    int             `json:"port,omitempty"`
	Reverse bool            `json:"reverse,omitempty"`
	Verdict string          `json:"verdict"` // see pathtest.Verdict; "used" if a program has the port
	Used    string          `json:"used,omitempty"`
	Seen    int             `json:"seen"`
	Result  pathtest.Result `json:"result"`
}

// PathTest sends packets of one kind between this server and the exit, next to
// the tunnels, and counts on both sides.
func (m *Manager) PathTest(ctx context.Context, exit, kind string, port int, reverse bool) (PathResult, error) {
	r := PathResult{Kind: kind, Port: port, Reverse: reverse}
	if err := pathtest.Check(kind, port); err != nil {
		return r, err
	}
	e, ok := m.exitCfg(exit)
	if !ok {
		return r, fmt.Errorf("no exit %q", exit)
	}
	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	q := manage.ProbeRequest{Kind: kind, Port: port, Token: randToken(pathtest.TokenLen)}
	token, _ := hex.DecodeString(q.Token)
	ask := func(do string) (a manage.ProbeAnswer, err error) {
		q.Do = do
		err = m.askExit(ctx, exit, "probe", q, &a)
		return a, err
	}
	if reverse {
		l, err := pathtest.Listen(ctx, kind, "0.0.0.0", port, token)
		if err != nil {
			return r, fmt.Errorf("this server cannot listen for it: %w", err)
		}
		defer l.Close()
		if _, err := ask("send"); err != nil {
			return r, err
		}
		for {
			select {
			case <-ctx.Done():
				return r, ctx.Err()
			case <-time.After(time.Second):
			}
			a, err := ask("result")
			if err != nil {
				return r, err
			}
			if a.Result != nil {
				r.Result, r.Seen = *a.Result, l.Seen()
				r.Verdict = pathtest.Verdict(kind, r.Result, r.Seen)
				return r, nil
			}
		}
	}
	a, err := ask("listen")
	if err != nil {
		return r, err
	}
	if a.Used != "" {
		r.Used, r.Verdict = a.Used, "used"
		if kind == "tcp" { // whether it can be reached at all
			r.Result = pathtest.Send(ctx, kind, e.Host, port, nil)
			if r.Result.Back == 0 {
				r.Verdict = pathtest.Verdict(kind, r.Result, 0)
			}
		}
		return r, nil
	}
	r.Result = pathtest.Send(ctx, kind, e.Host, port, token)
	if a, err = ask("result"); err != nil {
		return r, err
	}
	r.Seen = a.Seen
	r.Verdict = pathtest.Verdict(kind, r.Result, r.Seen)
	return r, nil
}
