package panel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/notify"
	"lane/internal/six"
)

// Pools: one port of this server served by several exits. The kernel spreads
// new connections (nftables numgen/jhash maps); this file decides which exits
// may take them, from tunnel health, an optional service check through the
// tunnel, latency, connection counts and the members' settings.

const (
	checkFall = 3 // failed service checks in a row that take a member out
	checkRise = 3 // passed checks in a row that bring it back
)

type memberHealth struct {
	ok           bool // service check (true when there is none)
	fails, rises int
	why          string
	last         time.Time
}

type poolState struct {
	health  map[string]*memberHealth
	active  string         // failover and latency: the member in use
	faster  map[string]int // latency: checks in a row a member was clearly faster
	conns   map[string]int // open connections per exit
	full    map[string]bool
	lastChk time.Time
}

type pools struct {
	mu sync.Mutex
	st map[int]*poolState
}

func (p *pools) get(id int) *poolState {
	if p.st == nil {
		p.st = map[int]*poolState{}
	}
	s := p.st[id]
	if s == nil {
		s = &poolState{health: map[string]*memberHealth{}, faster: map[string]int{}, conns: map[string]int{}, full: map[string]bool{}}
		p.st[id] = s
	}
	return s
}

// MemberView is a pool member with its live state, for the panel.
type MemberView struct {
	config.Member
	State string  `json:"state"` // active, ready, standby, drain, full, down
	Why   string  `json:"why,omitempty"`
	Conns int     `json:"conns"`
	Share float64 `json:"share"` // part of new connections it gets now (0..1)
	RTT   float64 `json:"rtt_ms"`
	// HidesIP: this exit does not see the clients' own addresses, and why.
	HidesIP string `json:"hides_ip,omitempty"`
}

// exitPeer gives an exit's tunnel address on its active carrier, or "" when
// no carrier works (or the exit is off or out of traffic).
func (m *Manager) exitPeers() (map[string]string, map[string]float64) {
	peers, rtt := map[string]string{}, map[string]float64{}
	for _, s := range m.States() {
		if s.Peer == "" || m.quotaClosed(s.Exit) {
			continue
		}
		for _, c := range s.Carriers {
			if c.Name == s.Active && c.Up {
				peers[s.Exit] = s.Peer
				rtt[s.Exit] = c.RTTms
			}
		}
	}
	return peers, rtt
}

func weight(mb config.Member) int {
	if mb.Weight <= 0 {
		return 1
	}
	return mb.Weight
}

// poolRoute decides where a pool's new connections go now.
func (m *Manager) poolRoute(f config.Forward, peers map[string]string, rtt map[string]float64) (forward.Route, []MemberView) {
	m.pool.mu.Lock()
	defer m.pool.mu.Unlock()
	st := m.pool.get(f.ID)
	views := make([]MemberView, len(f.Members))
	healthy := func(i int) bool {
		mb := f.Members[i]
		if peers[mb.Exit] == "" {
			views[i].State, views[i].Why = "down", "no working tunnel"
			return false
		}
		if real, why := m.realReady(f, mb.Exit, peers[mb.Exit]); f.ClientIP != "" && !real {
			views[i].HidesIP = why
			if f.ClientIP == "proxy_v2" {
				views[i].State, views[i].Why = "down", "no PROXY header: "+why
				return false
			}
		}
		if f.Check != "" {
			h := st.health[mb.Exit]
			if h == nil || !h.ok {
				views[i].State = "down"
				if h != nil {
					views[i].Why = h.why
				} else {
					views[i].Why = "not checked yet"
				}
				return false
			}
		}
		return true
	}
	var normal, standby, crowded []int
	for i, mb := range f.Members {
		views[i] = MemberView{Member: mb, Conns: st.conns[mb.Exit], RTT: rtt[mb.Exit]}
		if !healthy(i) {
			continue
		}
		switch {
		case mb.Drain:
			views[i].State = "drain"
		case st.full[mb.Exit]:
			views[i].State = "full"
			crowded = append(crowded, i)
		case mb.Standby:
			views[i].State = "standby"
			standby = append(standby, i)
		default:
			views[i].State = "ready"
			normal = append(normal, i)
		}
	}
	cand := normal
	if len(cand) == 0 {
		cand = standby
	}
	if len(cand) == 0 {
		cand = crowded // everyone is full: serve rather than refuse
	}
	route := forward.Route{Exit: f.Members[0].Exit}
	if len(cand) == 0 {
		st.active = ""
		return route, views
	}
	pick := func(i int) {
		st.active = f.Members[i].Exit
		cand = []int{i}
	}
	inCand := func(exit string) int {
		for _, i := range cand {
			if f.Members[i].Exit == exit {
				return i
			}
		}
		return -1
	}
	switch f.Mode {
	case "failover":
		sort.SliceStable(cand, func(a, b int) bool { return f.Members[cand[a]].Priority < f.Members[cand[b]].Priority })
		if i := inCand(st.active); f.ManualFailback && i >= 0 {
			pick(i)
		} else {
			pick(cand[0])
		}
	case "latency":
		best := cand[0]
		for _, i := range cand {
			if rtt[f.Members[i].Exit] < rtt[f.Members[best].Exit] {
				best = i
			}
		}
		cur := inCand(st.active)
		if cur < 0 {
			pick(best)
			break
		}
		// move only when another member was clearly faster (20% and 10 ms) for 10 checks in a row
		b, c := rtt[f.Members[best].Exit], rtt[f.Members[cur].Exit]
		bx := f.Members[best].Exit
		if best != cur && c-b >= 10 && b <= c*0.8 {
			st.faster[bx]++
		} else {
			st.faster = map[string]int{}
		}
		if st.faster[bx] >= 10 {
			st.faster = map[string]int{}
			pick(best)
		} else {
			pick(cur)
		}
	case "least":
		best := cand[0]
		load := func(i int) float64 { return float64(st.conns[f.Members[i].Exit]) / float64(weight(f.Members[i])) }
		for _, i := range cand {
			if load(i) < load(best) {
				best = i
			}
		}
		var ties []int
		for _, i := range cand {
			if load(i) == load(best) {
				ties = append(ties, i)
			}
		}
		cand = ties
	}
	total := 0
	for _, i := range cand {
		total += weight(f.Members[i])
	}
	for _, i := range cand {
		mb := f.Members[i]
		p6, _ := m.peer6(f, mb.Exit, peers[mb.Exit])
		route.Targets = append(route.Targets, forward.Target{Exit: mb.Exit, Peer: peers[mb.Exit], Peer6: p6, Port: mb.Port, Weight: weight(mb)})
		if f.ClientIP != "" && views[i].HidesIP == "" {
			route.Real = append(route.Real, peers[mb.Exit])
			if p6 != "" && m.realReady6(mb.Exit, peers[mb.Exit]) {
				route.Real6 = append(route.Real6, p6)
			}
		}
		views[i].Share = float64(weight(mb)) / float64(total)
		if views[i].State == "ready" || views[i].State == "standby" || views[i].State == "full" {
			views[i].State = "active"
		}
	}
	route.Exit, route.Peer = route.Targets[0].Exit, route.Targets[0].Peer
	route.Sticky = f.Mode == "sticky"
	return route, views
}

// serviceCheck connects through the tunnel to the service behind a member.
// A refused, reset or at once closed connection fails; one that stays open
// (TLS servers wait for the client) or sends data passes.
func serviceCheck(ctx context.Context, addr string) error {
	d := net.Dialer{Timeout: 3 * time.Second}
	c, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		var se *os.SyscallError
		if errors.As(err, &se) && errors.Is(se.Err, syscall.ECONNREFUSED) {
			return errors.New("connection refused")
		}
		return errors.New("no answer")
	}
	defer c.Close()
	c.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	var b [1]byte
	_, err = c.Read(b[:])
	var ne net.Error
	switch {
	case err == nil, errors.As(err, &ne) && ne.Timeout():
		return nil
	case errors.Is(err, io.EOF):
		return errors.New("closed at once (service down?)")
	default:
		return errors.New("reset")
	}
}

func checkPort(f config.Forward, mb config.Member) int {
	if mb.Port > 0 {
		return mb.Port
	}
	if f.To > 0 {
		return f.To
	}
	rs, err := forward.ParsePorts(f.Ports)
	if err != nil || len(rs) == 0 {
		return 0
	}
	return rs[0].Lo
}

// poolLoop runs the service checks and connection counts, and re-applies the
// rules when the pools' targets change.
func (m *Manager) poolLoop(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	n := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		n++
		var pools []config.Forward
		for _, f := range m.Client().Forwards {
			if f.Mode != "" && !f.Off {
				pools = append(pools, f)
			}
		}
		if len(pools) == 0 {
			continue
		}
		peers, _ := m.exitPeers()
		m.runChecks(ctx, pools, peers)
		if n%2 == 0 {
			m.countConns(pools)
		}
		if m.poolsChanged() {
			m.applyForwards()
		}
	}
}

func (m *Manager) runChecks(ctx context.Context, pools []config.Forward, peers map[string]string) {
	now := time.Now()
	var wg sync.WaitGroup
	for _, f := range pools {
		if f.Check != "tcp" {
			continue
		}
		every := time.Duration(max(f.CheckEvery, 1)) * time.Second
		if f.CheckEvery == 0 {
			every = 5 * time.Second
		}
		m.pool.mu.Lock()
		st := m.pool.get(f.ID)
		due := now.Sub(st.lastChk) >= every
		if due {
			st.lastChk = now
		}
		m.pool.mu.Unlock()
		if !due {
			continue
		}
		for _, mb := range f.Members {
			peer := peers[mb.Exit]
			port := checkPort(f, mb)
			wg.Add(1)
			go func(f config.Forward, exit, peer string, port int) {
				defer wg.Done()
				err := errors.New("no working tunnel")
				if peer != "" && port > 0 {
					err = serviceCheck(ctx, net.JoinHostPort(peer, strconv.Itoa(port)))
				}
				m.recordCheck(f, exit, err)
			}(f, mb.Exit, peer, port)
		}
	}
	wg.Wait()
}

func (m *Manager) recordCheck(f config.Forward, exit string, err error) {
	m.pool.mu.Lock()
	st := m.pool.get(f.ID)
	h := st.health[exit]
	first := h == nil
	if first {
		h = &memberHealth{}
		st.health[exit] = h
	}
	h.last = time.Now()
	was := h.ok
	if err == nil {
		h.fails, h.why = 0, ""
		h.rises++
		if first || h.rises >= checkRise {
			h.ok = true
		}
	} else {
		h.rises = 0
		h.fails++
		h.why = err.Error()
		if first || h.fails >= checkFall {
			h.ok = false
		}
	}
	now := h.ok
	m.pool.mu.Unlock()
	if !first && was != now {
		word, fa := "back", "برگشت"
		if !now {
			word, fa = "out: "+err.Error(), "خارج شد: "+err.Error()
		}
		m.logf("[pool %s] %s %s", forward.Name(f), exit, word)
		m.Note.Send(notify.Event{Kind: "pool", Exit: exit, Detail: forward.Name(f), To: map[bool]string{true: "up", false: "down"}[now],
			Text: fmt.Sprintf("Pool %s: exit %s %s", forward.Name(f), exit, word), TextFa: fmt.Sprintf("پول %s: خروجی %s %s", forward.Name(f), exit, fa)})
	}
}

func (m *Manager) countConns(pools []config.Forward) {
	need := false
	for _, f := range pools {
		if f.Mode == "least" {
			need = true
		}
		for _, mb := range f.Members {
			if mb.MaxConns > 0 {
				need = true
			}
		}
	}
	if !need {
		return
	}
	pc := forward.PeerConns()
	peers, _ := m.exitPeers()
	m.pool.mu.Lock()
	defer m.pool.mu.Unlock()
	for _, f := range pools {
		st := m.pool.get(f.ID)
		for _, mb := range f.Members {
			n := 0
			if p := peers[mb.Exit]; p != "" {
				n = pc[f.ID][p] + pc[f.ID][six.Addr(p)] + pc[f.ID][m.steadyPeer(mb.Exit)]
			}
			st.conns[mb.Exit] = n
			switch {
			case mb.MaxConns > 0 && n >= mb.MaxConns:
				st.full[mb.Exit] = true
			case mb.MaxConns <= 0 || n < mb.MaxConns*9/10:
				st.full[mb.Exit] = false
			}
		}
	}
}

// poolsChanged says whether any pool would now send connections elsewhere.
func (m *Manager) poolsChanged() bool {
	rt := m.routes()
	m.lmu.Lock()
	defer m.lmu.Unlock()
	for id, r := range rt {
		if routeSig(r) != routeSig(m.fwdRoute[id]) {
			return true
		}
	}
	return false
}

func routeSig(r forward.Route) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s|%s|%v|%v|%s|%v|%v|", r.Exit, r.Peer, r.Sticky, r.Real, r.Peer6, r.Real6, r.Exits)
	for _, t := range r.Targets {
		fmt.Fprintf(&b, "%s,%s,%s,%d,%d;", t.Exit, t.Peer, t.Peer6, t.Port, t.Weight)
	}
	return b.String()
}

// Failback sends a failover pool back to its first member (manual failback).
func (m *Manager) Failback(id int) error {
	m.mu.Lock()
	i := m.fwdIndex(id)
	m.mu.Unlock()
	if i < 0 {
		return errors.New("no such port")
	}
	m.pool.mu.Lock()
	m.pool.get(id).active = ""
	m.pool.mu.Unlock()
	return m.applyForwards()
}

// SetMember changes one member of a pool (drain, standby, weight...).
func (m *Manager) SetMember(id int, mb config.Member) error {
	err := m.Update(func(c *config.Client) error {
		for i := range c.Forwards {
			if c.Forwards[i].ID != id {
				continue
			}
			for j := range c.Forwards[i].Members {
				if c.Forwards[i].Members[j].Exit == mb.Exit {
					f := c.Forwards[i]
					f.Members = append([]config.Member(nil), f.Members...)
					f.Members[j] = mb
					if err := forward.Validate(f, nil); err != nil {
						return err
					}
					c.Forwards[i] = f
					return nil
				}
			}
			return errors.New("this exit is not in the pool")
		}
		return errors.New("no such port")
	})
	if err != nil {
		return err
	}
	return m.applyForwards()
}
