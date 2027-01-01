package panel

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"lane/internal/config"
	"lane/internal/control"
	"lane/internal/forward"
	"lane/internal/ops"
	"lane/internal/realip"
	"lane/internal/six"
	"lane/internal/speed"
	"lane/internal/sup"
)

// IPv6 through the tunnels, for the ports and networks that ask for it. For each
// tunnel that is up, the exit is asked to open its end of the link, this server
// opens its own, and the same question then goes over the link itself. Only an
// answer that came that way counts: a port takes clients with IPv6 when their
// packets are known to arrive.

const (
	sixEvery  = 10 * time.Second
	sixActive = 3 * time.Second // the tunnel in use, for the same reason as realActive
)

type sixState struct {
	at    time.Time
	req   string
	dev   string
	ans   realip.SixAnswer
	err   error
	tries int // how often in a row it failed
}

func (s sixState) ok() bool { return s.err == nil && s.ans.Ready }

type sixLinks struct {
	mu      sync.Mutex
	st      map[string]sixState // by the exit's name and tunnel address, as realIPs
	busy    map[string]bool
	changed bool
	nat     bool // the entry's own rules are loaded
	natErr  string
	open    func(ctx context.Context, e config.Exit, c sup.CState, q realip.SixRequest, again bool) (realip.SixAnswer, error)
	shut    func(ctx context.Context, e config.Exit, c sup.CState)
	route   func(table int, dev, dev6 string, froms, tos []string) error
}

func newSixLinks() sixLinks {
	return sixLinks{st: map[string]sixState{}, busy: map[string]bool{}, open: openSix, shut: shutSix, route: ops.PolicyRoute}
}

func askSix(ctx context.Context, e config.Exit, at string, q realip.SixRequest) (realip.SixAnswer, error) {
	var a realip.SixAnswer
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	cert, err := tls.X509KeyPair([]byte(e.ID.CertPEM), []byte(e.ID.KeyPEM))
	if err != nil {
		return a, err
	}
	err = control.Call(ctx, net.JoinHostPort(at, strconv.Itoa(speed.Port)), cert, "ipv6", q, &a)
	return a, err
}

var errNoSix = errors.New("no answer over IPv6")

// openSix brings the link of one tunnel up and tries it. again: it worked the
// last time, so the way over IPv4 is not needed first.
func openSix(ctx context.Context, e config.Exit, c sup.CState, q realip.SixRequest, again bool) (realip.SixAnswer, error) {
	// longer than one packet: a tunnel that loses the pieces of a full one must
	// not pass for a good one
	long := q
	long.Pad = strings.Repeat("x", 3000)
	over := func() (realip.SixAnswer, error) {
		if ctx.Err() != nil {
			return realip.SixAnswer{}, ctx.Err()
		}
		if err := six.Up(c.Dev, c.Local, c.Peer); err != nil {
			return realip.SixAnswer{}, err
		}
		return askSix(ctx, e, six.Addr(c.Peer), long)
	}
	if again {
		if a, err := over(); err == nil {
			return a, nil
		}
	}
	a, err := askSix(ctx, e, c.Peer, q)
	if err != nil || !a.Ready {
		return a, err
	}
	// the exit opens its port on the new link within a second or two
	for i := 0; ; i++ {
		b, err := over()
		if err == nil {
			return b, nil
		}
		if i == 3 || ctx.Err() != nil {
			return a, fmt.Errorf("%w: %v", errNoSix, err)
		}
		time.Sleep(700 * time.Millisecond)
	}
}

func shutSix(ctx context.Context, e config.Exit, c sup.CState) {
	askSix(ctx, e, c.Peer, realip.SixRequest{})
	six.Down(c.Dev)
}

// sixWants is what each exit is asked for, from the ports and routed networks.
func sixWants(c config.Client) map[string]realip.SixRequest {
	out := map[string]realip.SixRequest{}
	for _, e := range c.Exits {
		if ops.HasV6(e.Sources, e.Dests) {
			out[e.Name] = realip.SixRequest{Want: true, Route: true}
		}
	}
	for _, f := range c.Forwards {
		if !f.V6() || f.Off {
			continue
		}
		for _, e := range exitsOf(f) {
			q := out[e]
			q.Want = true
			for _, p := range forward.DestPorts(f, e) {
				for _, proto := range []string{"tcp", "udp"} {
					if f.Proto == proto || f.Proto == "both" {
						q.Ports = append(q.Ports, proto+" "+p)
					}
				}
			}
			slices.Sort(q.Ports)
			q.Ports = slices.Compact(q.Ports)
			out[e] = q
		}
	}
	for n, q := range out {
		if len(q.Ports) > 256 { // only a hint depends on them
			q.Ports = q.Ports[:256]
			out[n] = q
		}
	}
	return out
}

// sixReady gives the exit's IPv6 address in the tunnel with that address, or ""
// and why there is none.
func (m *Manager) sixReady(f config.Forward, exit, peer string) (string, string) {
	if !f.V6() {
		return "", ""
	}
	m.six.mu.Lock()
	s, ok := m.six.st[realKey(exit, peer)]
	natErr := m.six.natErr
	m.six.mu.Unlock()
	switch {
	case natErr != "":
		return "", "rules: " + natErr
	case !ok:
		return "", "not asked yet"
	case errors.Is(s.err, control.ErrOld):
		return "", "old"
	case errors.Is(s.err, errNoSix):
		return "", "no answer"
	case s.err != nil:
		return "", s.err.Error()
	case !s.ans.Ready:
		return "", "exit: " + s.ans.Why
	}
	return six.Addr(peer), ""
}

// sixDeaf says which ports of f have no service on the exit's IPv6 address.
func (m *Manager) sixDeaf(f config.Forward, exit, peer string) (out []string) {
	m.six.mu.Lock()
	defer m.six.mu.Unlock()
	for _, p := range forward.DestPorts(f, exit) {
		for _, d := range m.six.st[realKey(exit, peer)].ans.Deaf {
			if proto, port, _ := strings.Cut(d, " "); port == p && (f.Proto == proto || f.Proto == "both" && proto == "tcp") {
				out = append(out, d)
			}
		}
	}
	return out
}

// syncSix keeps the links as they are wanted and reports whether one changed.
func (m *Manager) syncSix(ctx context.Context, states []sup.State, c config.Client, now time.Time) bool {
	x := &m.six
	wants := sixWants(c)
	x.mu.Lock()
	defer x.mu.Unlock()
	if len(wants) == 0 && len(x.st) == 0 && !x.changed {
		return false
	}
	if len(wants) > 0 && !x.nat {
		if err := sixRules(); err != nil {
			if x.natErr != err.Error() { // tried again every second, said once
				x.natErr = err.Error()
				m.logf("[panel] IPv6: %v", err)
			}
			return false
		}
		x.nat, x.natErr = true, ""
	}
	exits := map[string]config.Exit{}
	for _, e := range c.Exits {
		exits[e.Name] = e
	}
	seen := map[string]bool{}
	for _, st := range states {
		q := wants[st.Exit]
		e := exits[st.Exit]
		for _, cs := range st.Carriers {
			if !cs.Up || cs.Link() || cs.Peer == "" || cs.Dev == "" || cs.Local == "" {
				continue
			}
			k := realKey(st.Exit, cs.Peer)
			old, asked := x.st[k]
			if !q.Want && !asked {
				continue
			}
			seen[k] = true
			if x.busy[k] {
				continue
			}
			if !q.Want {
				x.busy[k] = true
				m.sixBusy.Add(1)
				go func() {
					defer m.sixBusy.Done()
					x.shut(ctx, e, cs)
					x.mu.Lock()
					defer x.mu.Unlock()
					delete(x.busy, k)
					delete(x.st, k)
					x.changed = true
				}()
				continue
			}
			every := sixEvery
			if cs.Name == st.Active {
				every = sixActive
			}
			if old.tries > 0 { // it may never work: ask less and less often
				every = min(every*time.Duration(old.tries), time.Minute)
			}
			sig := fmt.Sprint(q)
			if asked && old.req == sig && now.Sub(old.at) < every {
				continue
			}
			x.busy[k] = true
			m.sixBusy.Add(1)
			go func() {
				defer m.sixBusy.Done()
				a, err := x.open(ctx, e, cs, q, old.ok())
				if ctx.Err() != nil {
					return
				}
				x.mu.Lock()
				defer x.mu.Unlock()
				delete(x.busy, k)
				s := sixState{at: now, req: sig, dev: cs.Dev, ans: a, err: err}
				if !s.ok() {
					s.tries = old.tries + 1
				}
				if !asked || fmt.Sprint(old.ans.Ready, old.ans.Why, old.ans.Out, old.ans.Deaf, old.err) != fmt.Sprint(a.Ready, a.Why, a.Out, a.Deaf, err) {
					x.changed = true
				}
				x.st[k] = s
			}()
		}
	}
	changed := x.changed
	x.changed = false
	for k := range x.st {
		if !seen[k] && !x.busy[k] {
			delete(x.st, k)
			changed = true
		}
	}
	return changed
}

// sixRoutes points the routed IPv6 networks at the link of the tunnel in use.
// done remembers what was set, by exit.
func (m *Manager) sixRoutes(states []sup.State, c config.Client, done map[string]string) {
	for _, st := range states {
		for _, e := range c.Exits {
			if e.Name != st.Exit || !ops.HasV6(e.Sources, e.Dests) || st.ActiveDev == "" {
				continue
			}
			m.six.mu.Lock()
			s := m.six.st[realKey(st.Exit, st.Peer)]
			m.six.mu.Unlock()
			if !s.ok() || !s.ans.Out {
				delete(done, e.Name)
				continue
			}
			i, err := net.InterfaceByName(six.Name(st.ActiveDev))
			if err != nil {
				continue
			}
			// an interface made anew has another number and lost its route
			if sig := fmt.Sprint(i.Name, i.Index, e.Sources, e.Dests); done[e.Name] != sig {
				if err := m.six.route(ops.Table(e.Index), st.ActiveDev, i.Name, e.Sources, e.Dests); err != nil {
					m.logf("[%s] IPv6 routes: %v", e.Name, err)
					continue
				}
				done[e.Name] = sig
			}
		}
	}
}

func (m *Manager) sixLoop(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	done := map[string]string{}
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			c, states := m.Client(), m.States()
			if m.syncSix(ctx, states, c, now) && m.poolsChanged() {
				m.applyForwards()
			}
			m.sixRoutes(states, c, done)
		}
	}
}

// sixRules hides every IPv6 address behind the link's, as entryNAT does for
// IPv4, and keeps TCP to segments that a tunnel takes in one piece.
func sixRules() error {
	if !six.Supported() {
		return errors.New("the kernel of this server has no IPv6")
	}
	if err := six.Forward(); err != nil {
		return err
	}
	c := exec.Command("nft", "-f", "-")
	c.Stdin = strings.NewReader(entryRules())
	if out, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("nft: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func entryRules() string {
	return fmt.Sprintf(`table ip6 fastlane_entry {}
delete table ip6 fastlane_entry
table ip6 fastlane_entry {
 chain post { type nat hook postrouting priority 100; policy accept;
  oifname "fl6-*" ct mark & 0x%08x != 0x%08x masquerade
 }
 chain segments { type filter hook forward priority mangle; policy accept;
  oifname "fl6-*" tcp flags syn tcp option maxseg size > %[3]d tcp option maxseg size set %[3]d
  iifname "fl6-*" tcp flags syn tcp option maxseg size > %[3]d tcp option maxseg size set %[3]d
 }
}
`, uint32(realip.MarkMask), realip.Mark, six.MSS)
}

// peer6 is where the clients with IPv6 of f go when it uses the exit at peer.
// With a PROXY header there is no place before the exit writes it for them too.
func (m *Manager) peer6(f config.Forward, exit, peer string) (string, string) {
	p, why := m.sixReady(f, exit, peer)
	if p != "" && f.ClientIP == "proxy_v2" && !m.realReady6(exit, peer) {
		return "", "no PROXY header yet"
	}
	return p, why
}

// poolSix says why clients with IPv6 cannot use a pool now, or what they miss.
func (m *Manager) poolSix(f config.Forward, r forward.Route, peers map[string]string) (why, note string) {
	if !f.V6() {
		return "", ""
	}
	for _, t := range r.Targets {
		if t.Peer6 != "" {
			why = ""
			if d := m.sixDeaf(f, t.Exit, peers[t.Exit]); len(d) > 0 {
				note = t.Exit + ": " + strings.Join(d, ", ")
			}
			break
		}
		if _, w := m.peer6(f, t.Exit, peers[t.Exit]); why == "" {
			why = w
		}
	}
	return why, note
}
