package panel

// What forwards of IP protocols (GRE, ESP, ping) need besides the rules, see
// package forward.

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"sync"
	"time"

	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/six"
	"lane/internal/sup"
)

var errRawAsk = errors.New("IP protocols have no ports and often no password: accept the warning first (accept_ip_protos)")

// needsRawAsk reports whether f sends on an IP protocol, or takes it from a
// network, that nobody accepted the warning for.
func (m *Manager) needsRawAsk(f config.Forward) bool {
	forward.Norm(&f)
	normClientIP(&f)
	for _, o := range m.Client().Forwards {
		if o.ID == f.ID && f.ID != 0 {
			has := func(old []string) func(string) bool { return func(s string) bool { return !slices.Contains(old, s) } }
			return slices.ContainsFunc(f.IPProtos, has(o.IPProtos)) || len(f.IPProtos) > 0 && slices.ContainsFunc(f.AllowFrom, has(o.AllowFrom))
		}
	}
	return len(f.IPProtos) > 0
}

// exitNames remembers the addresses of exits that are given by name.
type exitNames struct {
	mu   sync.Mutex
	m    map[string][]string
	at   map[string]time.Time
	look func(context.Context, string) ([]netip.Addr, error)
}

const nameFor = 5 * time.Minute

// of gives the addresses of host. The first time it waits for the answer, later
// it gives the last one and asks again on the side.
func (x *exitNames) of(host string) []string {
	if a, err := netip.ParseAddr(host); err == nil {
		return []string{a.Unmap().String()}
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.m == nil {
		x.m, x.at = map[string][]string{}, map[string]time.Time{}
	}
	if x.look == nil {
		x.look = func(ctx context.Context, h string) ([]netip.Addr, error) {
			return net.DefaultResolver.LookupNetIP(ctx, "ip", h)
		}
	}
	ask := func(d time.Duration) []string {
		ctx, cancel := context.WithTimeout(context.Background(), d)
		defer cancel()
		as, err := x.look(ctx, host)
		if err != nil {
			return nil
		}
		var out []string
		for _, a := range as {
			out = append(out, a.Unmap().String())
		}
		slices.Sort(out)
		return out
	}
	at, known := x.at[host]
	if time.Since(at) < nameFor {
		return x.m[host]
	}
	x.at[host] = time.Now()
	if !known {
		x.m[host] = ask(3 * time.Second)
		return x.m[host]
	}
	go func() {
		if l := ask(10 * time.Second); l != nil {
			x.mu.Lock()
			x.m[host] = l
			x.mu.Unlock()
		}
	}()
	return x.m[host]
}

// exitAddrs are the public addresses of every exit.
func (m *Manager) exitAddrs() (out []string) {
	for _, e := range m.Client().Exits {
		out = append(out, m.names.of(e.Host)...)
		for _, c := range e.Carriers {
			for _, s := range []string{c.SpoofExit, c.RemoteV6} {
				if s != "" {
					out = append(out, s)
				}
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// reroute gives the connections that hang on a dead tunnel a new way. Called
// after the rules changed.
func (m *Manager) reroute(fs []config.Forward, rt map[int]forward.Route, closed map[int]string) {
	n, err := forward.Reroute(fs, rt, upPeers(fs, m.States(), rt, closed, m.steadyIn))
	if err != nil {
		m.logf("[panel] UDP and VPN connections: %v", err)
	} else if n > 0 {
		m.logf("[panel] %d UDP or VPN connections follow the new rules", n)
	}
}

func upPeers(fs []config.Forward, states []sup.State, rt map[int]forward.Route, closed map[int]string, own func(sup.State) string) map[int][]string {
	up := map[int][]string{}
	for _, f := range fs {
		if f.Proto == "tcp" || closed[f.ID] != "" || !rt[f.ID].Open(false) && !rt[f.ID].Open(true) {
			continue
		}
		for _, st := range states {
			if !slices.Contains(exitsOf(f), st.Exit) {
				continue
			}
			// it is reached through any carrier that works, and through none it is not
			works := slices.ContainsFunc(st.Carriers, func(c sup.CState) bool { return c.Up && !c.Link() })
			if a := own(st); a != "" && works {
				up[f.ID] = append(up[f.ID], a)
			}
			for _, c := range st.Carriers {
				if c.Up && c.Peer != "" && !c.Link() {
					up[f.ID] = append(up[f.ID], c.Peer, six.Addr(c.Peer))
				}
			}
		}
	}
	return up
}
