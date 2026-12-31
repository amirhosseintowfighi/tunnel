package main

import (
	"fmt"
	mrand "math/rand/v2"
	"net"
	"slices"
	"strconv"
	"strings"

	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/ops"
	"lane/internal/ui"
)

// askReverse asks who opens the connections, if a chosen carrier leaves a
// choice, and whether to choose a transport for each of them.
func askReverse(sel []int) (reverse, transports bool) {
	var names []string
	for _, i := range sel {
		if t := config.Catalog[i]; config.CanReverse(t.Proto) {
			names = append(names, t.Name)
		}
	}
	if len(names) == 0 {
		return false, false
	}
	n := ui.Choose("Who opens the connections of "+strings.Join(names, ", ")+"?", []string{
		"the entry connects to this server (usual)",
		"this server connects to the entry - for when the entry cannot reach this one; the entry needs an open TCP port and a public address",
		"the entry connects, and choose for each how it travels (WebSocket, KCP, QUIC, gRPC, through a CDN...)",
		"this server connects, and choose for each how it travels",
	}, 0)
	return n%2 == 1, n > 1
}

// askEntryPort asks for a port of the entry. This server cannot see what is
// free there: ports that customers use belong to the entry already.
func askEntryPort(name string, have []config.ServerCarrier) int {
	for {
		p := ui.AskInt(name+": TCP port on the ENTRY (Iran) server, not one it forwards", 20000+mrand.IntN(40000), 1, 65535)
		who := ""
		for _, c := range have {
			if c.Reversed() && c.Port == p {
				who = c.Name
			}
		}
		if who == "" {
			return p
		}
		ui.Fail("port %d is already used by %s: choose another one", p, who)
	}
}

// entryPortsFree looks whether this server can open the ports that an exit's
// reversed carriers need.
func entryPortsFree(c *config.Client, e config.Exit) error {
	taken := c.ReversePorts("")
	for _, x := range e.Carriers {
		if !x.Reversed() {
			continue
		}
		who := ""
		if o := taken[x.Port]; o != "" {
			who = "exit " + o
		}
		for _, f := range c.Forwards {
			rs, _ := forward.ParsePorts(f.Ports)
			for _, r := range rs {
				if x.Port >= r.Lo && x.Port <= r.Hi {
					who = "the forwarded port " + forward.Name(f)
				}
			}
		}
		if c.Panel != nil {
			if _, p, _ := net.SplitHostPort(c.Panel.Listen); p == strconv.Itoa(x.Port) {
				who = "the panel"
			}
		}
		if who == "" {
			if l := ops.PortUsers(strconv.Itoa(x.Port)); len(l) > 0 {
				who = l[0].Name
			}
		}
		if who != "" {
			return fmt.Errorf("the exit connects to TCP %d of this server for %s, but %s has that port: set up the exit with another one", x.Port, x.Name, who)
		}
		ui.Info("%s: the exit connects to this server; open TCP %d in its firewall", x.Name, x.Port)
	}
	return nil
}

// checkDoor looks at the port that this entry opens for a reversed carrier.
func checkDoor(l *findings, exit string, c config.Carrier) {
	port := strconv.Itoa(c.Port)
	switch u := ops.PortUsers(port); {
	case len(u) == 0:
		l.warn("ports", "journalctl -u fastlane | grep "+c.Name, "%s/%s: the exit should connect to TCP %s here, but nothing listens on it now", exit, c.Name, port)
	case !slices.ContainsFunc(u, func(x ops.PortUser) bool { return x.Name == "fastlane" }):
		l.bad("ports", portAdvice, "%s/%s: the exit should connect to TCP %s here, but %s has it", exit, c.Name, port, u[0].Name)
	default:
		l.ok("ports", "%s/%s waits for the exit on TCP %s (this server's firewall must let it in)", exit, c.Name, port)
	}
}
