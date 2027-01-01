package panel

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"lane/internal/config"
	"lane/internal/control"
	"lane/internal/forward"
	"lane/internal/realip"
	"lane/internal/speed"
	"lane/internal/sup"
)

// The clients' own addresses: some ports want the exit to see them. The exit is
// asked for it through each of its tunnels, again and again, since it forgets
// when it restarts. Until it agrees, a port with "preserve" works as before,
// with the entry's address, and one with "proxy_v2" stays closed: a service that
// waits for a PROXY header cannot do anything with a connection without one.

const realEvery = 10 * time.Second

// The tunnel in use is asked more often: an exit that restarted drops the
// clients of a port until it is asked again.
const realActive = 2 * time.Second

type realState struct {
	at  time.Time
	req string // what was asked
	ans realip.Answer
	err error
}

type realIPs struct {
	mu      sync.Mutex
	st      map[string]realState // by the exit's name and tunnel address
	busy    map[string]bool      // being asked right now
	changed bool
	call    func(ctx context.Context, e config.Exit, peer string, q realip.Request) (realip.Answer, error)
}

func realKey(exit, peer string) string { return exit + " " + peer }

func callExit(ctx context.Context, e config.Exit, peer string, q realip.Request) (realip.Answer, error) {
	var a realip.Answer
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	cert, err := tls.X509KeyPair([]byte(e.ID.CertPEM), []byte(e.ID.KeyPEM))
	if err != nil {
		return a, err
	}
	err = control.Call(ctx, net.JoinHostPort(peer, strconv.Itoa(speed.Port)), cert, "real-ip", q, &a)
	return a, err
}

// exitsOf lists the exits a forward may use.
func exitsOf(f config.Forward) []string {
	if f.Mode != "" {
		var out []string
		for _, m := range f.Members {
			out = append(out, m.Exit)
		}
		return out
	}
	return append([]string{f.Exit}, f.Backups...)
}

// realWants is what each exit is asked for, from the forwards.
func realWants(fs []config.Forward) map[string]realip.Request {
	out := map[string]realip.Request{}
	for _, f := range fs {
		if f.ClientIP == "" || f.Off {
			continue
		}
		for _, e := range exitsOf(f) {
			q := out[e]
			q.Want = true
			q.Six = q.Six || f.V6()
			if f.ClientIP == "proxy_v2" {
				q.Proxy = append(q.Proxy, forward.DestPorts(f, e)...)
				slices.Sort(q.Proxy)
				q.Proxy = slices.Compact(q.Proxy)
			}
			out[e] = q
		}
	}
	return out
}

// realReady says whether the exit at peer does what f asks for, and if not, why.
func (m *Manager) realReady(f config.Forward, exit, peer string) (bool, string) {
	if f.ClientIP == "" {
		return false, ""
	}
	m.real.mu.Lock()
	s, ok := m.real.st[realKey(exit, peer)]
	m.real.mu.Unlock()
	switch {
	case !ok:
		return false, "not asked yet"
	case errors.Is(s.err, control.ErrOld):
		return false, "old"
	case s.err != nil:
		return false, s.err.Error()
	case !s.ans.On:
		return false, "off"
	case !s.ans.Ready:
		return false, s.ans.Why
	}
	if f.ClientIP == "proxy_v2" {
		for _, p := range forward.DestPorts(f, exit) {
			if !slices.Contains(s.ans.Proxy, p) {
				return false, noHeader(p)
			}
		}
	}
	return true, ""
}

// realReady6 is realReady for the clients with IPv6 of a port that is ready.
func (m *Manager) realReady6(exit, peer string) bool {
	m.real.mu.Lock()
	defer m.real.mu.Unlock()
	return m.real.st[realKey(exit, peer)].ans.Six
}

func noHeader(port string) string { return "gives no PROXY header on its port " + port }

// realText explains the short words of realReady.
func realText(exit, why string) error {
	switch why {
	case "off":
		return fmt.Errorf("exit %s does not allow it yet: run there  sudo fastlane real-ip on", exit)
	case "old":
		return fmt.Errorf("exit %s runs an older FastLane: update it first", exit)
	}
	return fmt.Errorf("exit %s: %s", exit, why)
}

// syncReal asks the exits, those whose last answer is old or was to another
// question, and reports whether an answer changed.
func (m *Manager) syncReal(ctx context.Context, states []sup.State, wants map[string]realip.Request, now time.Time) bool {
	m.real.mu.Lock()
	idle := len(wants) == 0 && len(m.real.st) == 0 && !m.real.changed
	m.real.mu.Unlock()
	if idle {
		return false
	}
	exits := map[string]config.Exit{}
	for _, e := range m.Client().Exits {
		exits[e.Name] = e
	}
	type job struct {
		key string
		e   config.Exit
		p   string
		q   realip.Request
	}
	var jobs []job
	seen := map[string]bool{}
	m.real.mu.Lock()
	for _, st := range states {
		q := wants[st.Exit]
		for _, c := range st.Carriers {
			if !c.Up || c.Peer == "" || c.Link() {
				continue
			}
			k := realKey(st.Exit, c.Peer)
			old, asked := m.real.st[k]
			if !q.Want && !asked {
				continue // it never was asked for
			}
			seen[k] = true
			if m.real.busy[k] {
				continue
			}
			every := realEvery
			if c.Name == st.Active {
				every = realActive
			}
			if !asked || old.req != fmt.Sprint(q) || now.Sub(old.at) >= every {
				m.real.busy[k] = true
				jobs = append(jobs, job{k, exits[st.Exit], c.Peer, q})
			}
		}
	}
	changed := m.real.changed // by an answer since the last time
	m.real.changed = false
	for k := range m.real.st {
		if !seen[k] { // the tunnel is down: what the exit said may be forgotten there
			delete(m.real.st, k)
			changed = true
		}
	}
	m.real.mu.Unlock()
	// Nothing waits here: a tunnel that hangs must not hold up the others.
	for _, j := range jobs {
		go func() {
			a, err := m.real.call(ctx, j.e, j.p, j.q)
			m.real.mu.Lock()
			defer m.real.mu.Unlock()
			delete(m.real.busy, j.key)
			old := m.real.st[j.key]
			if a.Boot != "" && a.Boot != old.ans.Boot && !old.at.IsZero() {
				for k, s := range m.real.st { // it forgot the other tunnels too
					if strings.HasPrefix(k, realKey(j.e.Name, "")) {
						s.at = time.Time{}
						m.real.st[k] = s
					}
				}
			}
			if !j.q.Want && err == nil {
				delete(m.real.st, j.key) // taken back
				m.real.changed = true
				return
			}
			if old.at.IsZero() || fmt.Sprint(old.ans, old.err) != fmt.Sprint(a, err) {
				m.real.changed = true
			}
			m.real.st[j.key] = realState{now, fmt.Sprint(j.q), a, err}
		}()
	}
	return changed
}

func (m *Manager) realLoop(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			if m.syncReal(ctx, m.States(), realWants(m.Client().Forwards), now) && m.poolsChanged() {
				m.applyForwards()
			}
		}
	}
}

// askReal checks a new choice before it is saved: each exit with a working
// tunnel must take the clients' addresses. One that is down cannot be asked.
func (m *Manager) askReal(f config.Forward) error {
	if f.ClientIP == "" || forward.Validate(f, nil) != nil { // refused later, with a better reason
		return nil
	}
	peers, _ := m.exitPeers()
	for _, e := range m.Client().Exits {
		if peers[e.Name] == "" || !slices.Contains(exitsOf(f), e.Name) {
			continue
		}
		// what is in use now goes on: only the question is new
		q := realWants(append(m.Client().Forwards, f))[e.Name]
		a, err := m.real.call(m.context(), e, peers[e.Name], q)
		switch {
		case errors.Is(err, control.ErrOld):
			return realText(e.Name, "old")
		case err != nil:
			return realText(e.Name, err.Error())
		case !a.On:
			return realText(e.Name, "off")
		case f.ClientIP == "proxy_v2" && a.Ready:
			for _, p := range forward.DestPorts(f, e.Name) {
				if !slices.Contains(a.Proxy, p) {
					return realText(e.Name, noHeader(p))
				}
			}
		}
	}
	return nil
}
