package panel

import (
	"fmt"
	mrand "math/rand/v2"
	"net"
	"strconv"

	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/ops"
)

// The ports that this server opens for reversed carriers. They must not be ones
// that customers use: a forwarded port goes to an exit before anything here
// sees its connections.

// portHolder says what of the config has a port of this server ("" = nothing).
// exit's own reversed carriers count too, except the one called except.
func portHolder(c config.Client, reserved []int, port int, exit, except string) string {
	for _, p := range reserved {
		if p == port {
			return "this server itself"
		}
	}
	for _, f := range c.Forwards {
		if rs, err := forward.ParsePorts(f.Ports); err == nil && inRanges(rs, port) {
			return "the forwarded port " + forward.Name(f)
		}
	}
	for _, e := range c.Exits {
		for _, x := range e.Carriers {
			if x.Reversed() && !x.Off && x.Port == port && (e.Name != exit || x.Name != except) {
				return "the tunnel " + x.Name + " of exit " + e.Name
			}
		}
	}
	return ""
}

// checkReversed refuses reversed carriers of an exit whose port is taken here.
func checkReversed(c config.Client, reserved []int, exit string, l []config.Carrier) error {
	seen := map[int]string{}
	for _, x := range l {
		if !x.Reversed() || x.Off {
			continue
		}
		who := portHolder(c, reserved, x.Port, exit, x.Name)
		if o := seen[x.Port]; o != "" {
			who = "the tunnel " + o
		}
		if who != "" {
			return fmt.Errorf("the exit connects to port %d of this server for %s, but %s has it: choose another port", x.Port, x.Name, who)
		}
		seen[x.Port] = x.Name
	}
	return nil
}

// baseReserved are the ports of the server itself. Called with mu held.
func (m *Manager) baseReserved() []int {
	r := []int{22, speedPort}
	if p := m.f.Client.Panel; p != nil {
		if n := listenPort(p.Listen); n != 0 {
			r = append(r, n)
		}
	}
	return r
}

func (m *Manager) checkReversed(exit string, l []config.Carrier) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return checkReversed(*m.f.Client, m.baseReserved(), exit, l)
}

// entryPort chooses the port for a new reversed carrier, or checks want.
func (m *Manager) entryPort(want int) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	free := func(p int) error {
		who := portHolder(*m.f.Client, m.baseReserved(), p, "", "")
		if who == "" {
			if l := ops.PortUsers(strconv.Itoa(p)); len(l) > 0 {
				who = "the program " + l[0].Name
			}
		}
		if who != "" {
			return fmt.Errorf("port %d of this server is not free: %s has it", p, who)
		}
		return nil
	}
	if want != 0 {
		return want, free(want)
	}
	var err error
	for range 20 {
		p := mrand.IntN(40000) + 20000
		if err = free(p); err == nil {
			return p, nil
		}
	}
	return 0, err
}

// listenPort is the port of an address like "0.0.0.0:2244", 0 if it has none.
func listenPort(addr string) int {
	_, p, _ := net.SplitHostPort(addr)
	n, _ := strconv.Atoi(p)
	return n
}
