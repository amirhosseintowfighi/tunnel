package carrier

// Links: carriers that take no traffic of their own, only the connections of
// engines (see config.Way). Nobody proves who they are on a GRE tunnel, so a
// link lets through what the public address lets through as well, and no more.

import (
	"context"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"

	"lane/internal/config"
	"lane/internal/ops"
	"lane/internal/speed"
)

const guardPrefix = "fastlane_link_"

// Packets of a link, whole. GRE in 1500 would leave 1472; the rest is for paths
// that take away some themselves (PPPoE, another tunnel).
func linkMTU(wire string) int {
	switch wire {
	case "gre":
		return 1380
	case "wss":
		return 1360
	}
	return 1280 // what 6to4 and 4in6 have
}

// guardRules is the firewall of a link. dev is its device and peer the other
// end; ports are the engines that listen here, none on the entry.
func guardRules(dev, wire, peer string, ports []int) string {
	t, mss := guardPrefix+dev, linkMTU(wire)-40
	var b strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	w("table inet %[1]s {}\ndelete table inet %[1]s\ntable inet %[1]s {", t)
	w(" chain in { type filter hook input priority -10; policy accept;")
	if wire == "6to4" { // the device in between carries GRE only
		w("  iifname \"%ss\" meta l4proto != 47 drop", dev)
	}
	w("  iifname != \"%s\" accept", dev)
	w("  ip saddr != %s drop", peer)
	w("  tcp flags syn tcp option maxseg size > %[1]d tcp option maxseg size set %[1]d", mss)
	w("  ct state established,related accept")
	if len(ports) > 0 {
		p := slices.Clone(ports)
		slices.Sort(p)
		w("  meta nfproto ipv4 tcp dport { %s } accept", strings.Trim(strings.ReplaceAll(fmt.Sprint(slices.Compact(p)), " ", ", "), "[]"))
	}
	w("  drop\n }")
	w(" chain out { type filter hook output priority -10; policy accept;")
	w("  oifname != \"%s\" accept", dev)
	w("  ip daddr != %s drop", peer)
	w("  meta nfproto ipv6 drop")
	w("  tcp flags syn tcp option maxseg size > %[1]d tcp option maxseg size set %[1]d", mss)
	w("  meta l4proto { tcp, icmp } accept\n  drop\n }")
	w(" chain through { type filter hook forward priority -10; policy accept;")
	w("  iifname { \"%[1]s\", \"%[1]ss\" } drop\n  oifname { \"%[1]s\", \"%[1]ss\" } drop\n }\n}", dev)
	return b.String()
}

func loadGuard(dev, wire, peer string, ports []int) error {
	c := exec.Command("nft", "-f", "-")
	c.Stdin = strings.NewReader(guardRules(dev, wire, peer, ports))
	if out, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("the firewall rules of the link do not load: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// CleanLinks removes the rules that links of a killed run left behind.
func CleanLinks() {
	out, err := exec.Command("nft", "list", "tables", "inet").Output()
	if err != nil {
		return
	}
	for _, l := range strings.Split(string(out), "\n") {
		if f := strings.Fields(l); len(f) == 3 && strings.HasPrefix(f[2], guardPrefix) {
			ops.Run("nft", "delete", "table", "inet", f[2])
		}
	}
}

// guard keeps the firewall of a link in place until ctx ends, and takes the
// device away before the rules go.
func guard(ctx context.Context, dev string, load func() error) error {
	if err := load(); err != nil {
		return err
	}
	spawn(ctx, func() {
		<-ctx.Done()
		ops.Run("ip", "link", "del", dev)
		ops.Run("nft", "delete", "table", "inet", guardPrefix+dev)
	})
	return nil
}

// greLink makes the device of a link that the kernel carries. mine and other
// are the public addresses of both ends, IPv6 ones for 4in6.
func greLink(ctx context.Context, c config.Carrier, dev, mine, other, cidr string, entrySide bool, lg Logf) error {
	switch c.Wire {
	case "gre":
		_, remote, err := v4Ends("", other)
		if err != nil {
			return err
		}
		return kernelLink(ctx, "gre", dev, "", remote, 0, c.GREKey, cidr, linkMTU("gre"), lg)
	case "6to4":
		local, remote, err := v4Ends(mine, other)
		if err != nil {
			return err
		}
		return sixToFour(ctx, dev, local, remote, cidr, c.GREKey, entrySide, lg)
	case "4in6":
		return fourInSix(ctx, dev, mine, other, cidr, lg)
	}
	return fmt.Errorf("unknown link %q", c.Wire)
}

// serveLink runs the exit's side of a link of the kernel until ctx ends.
func (x *exitServer) serveLink(ctx context.Context, sc config.ServerCarrier, dev, srvIP string, lg Logf) error {
	mine, other := x.s.Host, ""
	if other, _ = x.entry(); sc.Wire == "4in6" {
		mine = sc.RemoteV6
		_, other = x.entry()
	}
	if other == "" {
		return fmt.Errorf("%s needs the entry's public address (set it in the wizard)", sc.Name)
	}
	if err := greLink(ctx, sc.Carrier, dev, mine, other, srvIP+"/30", false, lg); err != nil {
		return err
	}
	spawn(ctx, func() { speed.ServeEcho(ctx, at(srvIP, speed.Port)) })
	<-ctx.Done()
	return ctx.Err()
}

// enginePorts are the ports that a link of an exit lets through.
func enginePorts(l []config.Carrier) []int {
	p := []int{speed.Port}
	for _, c := range l {
		if c.CanRide() == nil {
			p = append(p, c.Port)
		}
	}
	return p
}

// guardLink sets up the rules of a link of an exit.
func (x *exitServer) guardLink(ctx context.Context, c config.Carrier, dev, peer string) error {
	return guard(ctx, dev, func() error {
		x.guards.Lock() // or ports that relink has just added would be lost
		defer x.guards.Unlock()
		return loadGuard(dev, c.Wire, peer, x.ports)
	})
}

// relink tells the links of an exit which engines run now. Called with mu held.
func (l *Live) relink() {
	var all []config.Carrier
	for _, r := range l.runs {
		all = append(all, r.c)
	}
	ports := enginePorts(all)
	l.x.guards.Lock()
	defer l.x.guards.Unlock()
	l.x.ports = ports
	for _, c := range all {
		if !c.IsLink() {
			continue
		}
		if _, cliIP, err := Addrs(c.Subnet); err == nil {
			if err := loadGuard("fs"+c.Short, c.Wire, cliIP, ports); err != nil {
				l.logf("[exit/%s] %v", c.Name, err)
			}
		}
	}
}

// linkUp reports whether an engine can be reached through a link: full packets
// pass, and its port answers.
func linkUp(ctx context.Context, local, peer string, port int, full bool) error {
	if full {
		if err := speed.Check(ctx, local, peer, 4*time.Second); err != nil {
			return err
		}
	}
	c, err := dialFrom(ctx, local, at(peer, port), 2*time.Second)
	if err != nil {
		return err
	}
	return c.Close()
}
