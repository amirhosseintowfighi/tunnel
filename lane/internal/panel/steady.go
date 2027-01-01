package panel

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"slices"
	"strconv"
	"sync"
	"time"

	"lane/internal/config"
	"lane/internal/control"
	"lane/internal/forward"
	"lane/internal/speed"
	"lane/internal/steady"
	"lane/internal/sup"
)

// Open connections outlive a change of the carrier, see package steady. The exit
// is asked right after a change, once more soon after, since a request through
// the carrier before may have been late, and then now and then.
const (
	steadyAgain = 2 * time.Second
	steadyEvery = 30 * time.Second
	steadyOld   = 5 * time.Minute // an exit that does not know the request
)

type steadyState struct {
	index int
	ans   steady.Answer // of the last time it agreed
	ok    bool
	devs  []string

	way    string // the carrier that was asked through, and since when it is in use
	next   time.Time
	asked  int // answers since the way changed
	cancel context.CancelFunc
	said   string
}

type steadies struct {
	mu    sync.Mutex
	st    map[string]*steadyState // by the exit's name
	dirty bool                    // the rules must be loaded
	moved bool                    // the forwards must look again
	kick  chan struct{}

	call    func(ctx context.Context, e config.Exit, peer string) (steady.Answer, error)
	load    func([]steady.Peer) error
	route   func(exit, dev, via string) error
	unroute func(exit string)
}

func newSteadies() steadies {
	return steadies{st: map[string]*steadyState{}, kick: make(chan struct{}, 1), call: askSteady, load: steady.Load, route: steady.Route, unroute: steady.Unroute}
}

func askSteady(ctx context.Context, e config.Exit, peer string) (steady.Answer, error) {
	var a steady.Answer
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	cert, err := tls.X509KeyPair([]byte(e.ID.CertPEM), []byte(e.ID.KeyPEM))
	if err != nil {
		return a, err
	}
	err = control.Call(ctx, net.JoinHostPort(peer, strconv.Itoa(speed.Port)), cert, steady.Op, struct{}{}, &a)
	if err == nil && a != (steady.Answer{}) && !a.Valid(e.Index) {
		err = errors.New("the exit gave addresses that are not its own")
	}
	return a, err
}

// carries says whether the carrier of that name can take the addresses.
func carries(e config.Exit, name string) bool {
	return slices.ContainsFunc(e.Carriers, func(c config.Carrier) bool { return c.Name == name && c.NoClientAddress() == "" })
}

// syncSteady follows the carriers in use. It does not wait for an exit.
func (m *Manager) syncSteady(ctx context.Context, states []sup.State, now time.Time) {
	s := &m.steady
	s.mu.Lock()
	defer s.mu.Unlock()
	exits := map[string]config.Exit{}
	for _, e := range m.Client().Exits {
		exits[e.Name] = e
	}
	seen := map[string]bool{}
	for _, st := range states {
		e, ok := exits[st.Exit]
		if !ok {
			continue
		}
		seen[st.Exit] = true
		if st.Active == "" || st.ActiveDev == "" || !carries(e, st.Active) {
			continue
		}
		x := s.st[st.Exit]
		if x == nil {
			x = &steadyState{index: e.Index}
			s.st[st.Exit] = x
		}
		var devs []string
		for _, c := range st.Carriers {
			if c.Dev != "" && !c.Link() && carries(e, c.Name) {
				devs = append(devs, c.Dev)
			}
		}
		slices.Sort(devs)
		if !slices.Equal(devs, x.devs) {
			x.devs, s.dirty = devs, s.dirty || x.ok
		}
		if way := st.ActiveDev + " " + st.Since.String(); way != x.way {
			if x.cancel != nil {
				x.cancel()
				x.cancel = nil
			}
			x.way, x.asked, x.next = way, 0, time.Time{}
			if x.ok {
				if err := s.route(x.ans.Exit, st.ActiveDev, st.Peer); err != nil {
					m.logf("[%s] route to the exit: %v", st.Exit, err)
				}
			}
		}
		if x.cancel != nil || now.Before(x.next) {
			continue
		}
		cctx, cancel := context.WithCancel(ctx)
		x.cancel = cancel
		go m.asked(cctx, cancel, e, x, x.way, st)
	}
	for n, x := range s.st {
		if seen[n] {
			continue
		}
		if x.cancel != nil {
			x.cancel()
		}
		if x.ok {
			s.unroute(x.ans.Exit)
			s.dirty = true
		}
		delete(s.st, n)
	}
	s.reload(m.logf)
}

// asked asks one exit and takes over its answer.
func (m *Manager) asked(ctx context.Context, cancel func(), e config.Exit, x *steadyState, way string, st sup.State) {
	defer cancel()
	s := &m.steady
	a, err := s.call(ctx, e, st.Peer)
	s.mu.Lock()
	defer s.mu.Unlock()
	if x.way != way || s.st[e.Name] != x {
		return // there is another carrier meanwhile
	}
	x.cancel = nil
	say := func(msg string) {
		if msg != x.said {
			x.said = msg
			m.logf("[%s] %s", e.Name, msg)
		}
	}
	old := errors.Is(err, control.ErrOld) || errors.Is(err, control.ErrUnknown)
	if err != nil && !old {
		// what it agreed to is still true, it only could not be reached
		x.next = time.Now().Add(time.Second)
		if ctx.Err() == nil && !x.ok {
			say("asking the exit to keep connections open: " + err.Error())
		}
		return
	}
	x.next = time.Now().Add(steadyEvery)
	if x.asked++; x.asked == 1 {
		x.next = time.Now().Add(steadyAgain)
	}
	ok := err == nil && a.Entry != ""
	switch {
	case old:
		x.next = time.Now().Add(steadyOld)
		say("open connections end when the tunnel changes: update FastLane on the exit to keep them")
	case !ok:
		say("open connections end when the tunnel changes: the exit has no address to spare")
	default:
		say("open connections go on when the tunnel changes")
	}
	if ok == x.ok && a == x.ans {
		return
	}
	if x.ok {
		s.unroute(x.ans.Exit)
	}
	if ok {
		if err := s.route(a.Exit, st.ActiveDev, st.Peer); err != nil {
			m.logf("[%s] route to the exit: %v", e.Name, err)
			ok, a = false, steady.Answer{}
		}
	}
	x.ok, x.ans = ok, a
	s.dirty = true
	s.reload(m.logf)
}

// reload loads the rules if they changed. Called with mu held.
func (s *steadies) reload(logf func(string, ...any)) {
	if !s.dirty {
		return
	}
	var ps []steady.Peer
	for _, x := range s.st {
		if x.ok {
			ps = append(ps, steady.Peer{Index: x.index, Answer: x.ans, Devs: x.devs})
		}
	}
	slices.SortFunc(ps, func(a, b steady.Peer) int { return a.Index - b.Index })
	if err := s.load(ps); err != nil {
		logf("keeping connections open: %v", err)
	}
	s.dirty, s.moved = false, true
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// steadyPeer is the exit's own address, if what goes there outlives the carrier.
func (m *Manager) steadyPeer(exit string) string {
	m.steady.mu.Lock()
	defer m.steady.mu.Unlock()
	if x := m.steady.st[exit]; x != nil && x.ok {
		return x.ans.Exit
	}
	return ""
}

// steadyIn is that address if the carrier in use can take it.
func (m *Manager) steadyIn(st sup.State) string {
	if e, ok := m.exitCfg(st.Exit); ok && carries(e, st.Active) {
		return m.steadyPeer(st.Exit)
	}
	return ""
}

// toSteady sends a forward to the exits' own addresses where that can be:
// not when the exit sees the clients' addresses, for which it answers through
// the tunnel they came from, nor whole IP protocols, whose connections are moved
// one by one.
func (m *Manager) toSteady(f config.Forward, r *forward.Route, states map[string]sup.State) {
	if f.ClientIP != "" || len(f.IPProtos) > 0 {
		return
	}
	own := func(exit, peer string) string {
		if a := m.steadyIn(states[exit]); a != "" && peer != "" {
			return a
		}
		return peer
	}
	r.Peer = own(r.Exit, r.Peer)
	for i, t := range r.Targets {
		r.Targets[i].Peer = own(t.Exit, t.Peer)
	}
}

func (m *Manager) steadyLoop(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-m.steady.kick:
		case now := <-t.C:
			m.syncSteady(ctx, m.States(), now)
		}
		m.steady.mu.Lock()
		moved := m.steady.moved
		m.steady.moved = false
		m.steady.mu.Unlock()
		if moved && m.poolsChanged() {
			m.applyForwards()
		}
	}
}
