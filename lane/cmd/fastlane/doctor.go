package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/health"
	"lane/internal/ops"
	"lane/internal/six"
	"lane/internal/sup"
	"lane/internal/ui"
)

type findings []health.Finding

func (l *findings) add(level, check, fix, f string, a ...any) {
	*l = append(*l, health.Finding{Check: check, Level: level, Text: fmt.Sprintf(f, a...), Fix: fix})
}
func (l *findings) ok(check, f string, a ...any)        { l.add("ok", check, "", f, a...) }
func (l *findings) warn(check, fix, f string, a ...any) { l.add("warn", check, fix, f, a...) }
func (l *findings) bad(check, fix, f string, a ...any)  { l.add("bad", check, fix, f, a...) }

// repairable marks the last finding: "fastlane repair" can do it. The words
// after the action are what it works on.
func (l findings) repairable(action string) {
	f := &l[len(l)-1]
	f.Repair, f.Arg, _ = strings.Cut(action, " ")
}

func (l findings) count(level string) (n int) {
	for _, f := range l {
		if f.Level == level {
			n++
		}
	}
	return n
}

// cmdDoctor checks this server and says what is wrong and how to repair it. It
// changes nothing. The exit code is 1 if something is broken.
func cmdDoctor(args []string) {
	fs, cp := cfgFlag("doctor", args)
	asJSON := fs.Bool("json", false, "print JSON")
	fs.Parse(args)
	if !ops.IsRoot() {
		die("doctor needs root: sudo fastlane doctor")
	}
	l, role := examine(*cp)
	bad, warn := l.count("bad"), l.count("warn")
	if *asJSON {
		b, _ := json.MarshalIndent(health.Report{Version: version, Role: role, Bad: bad, Warn: warn, Checks: l}, "", "  ")
		fmt.Println(string(b))
	} else {
		l.print()
		if n := len(health.Plan(l, nil)); n > 0 {
			ui.Info("fastlane repair can do %d of these; it asks first", n)
		}
	}
	if bad > 0 {
		os.Exit(1)
	}
}

// examine runs every check.
func examine(path string) (l findings, role string) {
	f, err := config.Load(path)
	switch {
	case os.IsNotExist(err):
		l.bad("config", "fastlane setup", "%v", err)
	case err != nil:
		_, e := config.Load(path + ".bak")
		st, e2 := os.Stat(path + ".bak")
		if e != nil || e2 != nil {
			l.bad("config", "fastlane restore FILE, with a backup", "%v", err)
			break
		}
		l.bad("config", "fastlane restore-config, or fastlane restore FILE with a backup", "%v (there is a good copy of %s; what was changed since then is not in it)", err, st.ModTime().Format("2006-01-02 15:04"))
		l.repairable("config")
	default:
		role = f.Role
		l.ok("config", "%s: this server is an %s", path, f.Role)
		checkConfig(&l, f, path)
	}
	active := checkService(&l)
	checkSystem(&l)
	if f != nil && err == nil {
		checkCarriers(&l, f)
		st, _ := sup.ReadStatus(statusDir)
		if f.Server != nil {
			checkExit(&l, f.Server, active)
		}
		if f.Client != nil {
			checkEntry(&l, f.Client, st, active, time.Now())
		}
		if active {
			checkNet(&l, f, st)
		}
	}
	return l, role
}

func (l findings) print() {
	fmt.Println()
	for _, x := range l {
		say := map[string]func(string, ...any){"ok": ui.OK, "warn": ui.Warn, "bad": ui.Fail}[x.Level]
		say("%-10s %s", x.Check, x.Text)
		if x.Fix != "" {
			ui.Info("             -> %s", x.Fix)
		}
	}
	fmt.Printf("\n  %d broken, %d to look at, %d fine\n\n", l.count("bad"), l.count("warn"), l.count("ok"))
}

func checkConfig(l *findings, f *config.File, path string) {
	for _, p := range config.Files(path) {
		st, err := os.Stat(p)
		if err == nil && st.Mode().Perm()&0o077 != 0 {
			l.bad("config", "chmod 600 "+p, "%s can be read by other users (mode %o)", p, st.Mode().Perm())
			l.repairable("perms " + p)
		}
	}
	if f.Schema < config.SchemaSecrets {
		l.warn("config", "it happens by itself 10 minutes after the service starts", "the keys and passwords are still in the config itself, not in a file of their own")
	}
}

// checkService reports whether the service runs.
func checkService(l *findings) bool {
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		l.warn("service", "", "systemd does not run here: the service cannot be checked")
		return len(runningExits()) > 0
	}
	unit, err := os.ReadFile(unitPath)
	if err != nil {
		l.bad("service", "fastlane service", "the service is not installed")
		l.repairable("unit")
		return false
	}
	if !strings.Contains(string(unit), "ProtectSystem=") || !strings.Contains(string(unit), "NotifyAccess=") || !strings.Contains(string(unit), "SystemCallFilter=") {
		l.warn("service", "fastlane service", "the unit is of an older version: without its protections or without the watchdog")
		l.repairable("unit")
	}
	out, _ := exec.Command("systemctl", "show", "fastlane", "-p", "ActiveState,NRestarts,UnitFileState").Output()
	v := map[string]string{}
	for _, line := range strings.Fields(string(out)) {
		k, x, _ := strings.Cut(line, "=")
		v[k] = x
	}
	if v["ActiveState"] != "active" {
		l.bad("service", "systemctl start fastlane; journalctl -u fastlane -n 50", "the service is %s", v["ActiveState"])
		l.repairable("restart")
	} else {
		l.ok("service", "the service runs")
	}
	if v["UnitFileState"] != "enabled" {
		l.warn("service", "systemctl enable fastlane", "it will not start after a reboot")
		l.repairable("enable")
	}
	if n := v["NRestarts"]; n != "" && n != "0" {
		l.warn("service", "journalctl -u fastlane | grep -B20 'Main process exited'", "it was restarted %s times after a failure", n)
	}
	return v["ActiveState"] == "active"
}

func checkSystem(l *findings) {
	for _, t := range [][2]string{{"ip", "iproute2"}, {"nft", "nftables"}} {
		if _, err := exec.LookPath(t[0]); err != nil {
			l.bad("system", "apt install "+t[1], "the %s command is missing", t[0])
			if _, err := exec.LookPath("apt-get"); err == nil {
				l.repairable("packages " + t[1])
			}
		}
	}
	if f, err := os.OpenFile("/dev/net/tun", os.O_RDWR, 0); err != nil {
		l.bad("system", "turn on TUN/TAP in the provider's panel, or: modprobe tun", "no tunnel devices: %v", err)
		var no ops.NoModule
		if errors.As(ops.MissingModule("tun"), &no) && no.CanLoad {
			l.repairable("module tun")
		}
	} else {
		f.Close()
		l.ok("system", "tunnel devices work")
	}
	var st syscall.Statfs_t
	if syscall.Statfs("/var", &st) == nil {
		if mb := st.Bavail * uint64(st.Bsize) >> 20; mb < 200 {
			l.warn("system", "journalctl --vacuum-size=100M; apt clean", "only %d MB are free on the disk", mb)
		}
	}
	if out, err := exec.Command("timedatectl", "show", "-p", "NTPSynchronized", "--value").Output(); err == nil && strings.TrimSpace(string(out)) == "no" {
		const text = "the clock is not kept in time: TLS carriers and two-step codes fail when it is off"
		if ops.Container() {
			l.warn("system", "this server is a container and has its clock from the host: compare it with `date -u`, and tell the provider if it is off", text)
		} else {
			l.warn("system", "timedatectl set-ntp true", text)
			l.repairable("clock")
		}
	}
}

func checkCarriers(l *findings, f *config.File) {
	done := map[string]bool{}
	look := func(where string, c config.Carrier, a config.Approvals) {
		if a.Unconfirmed(c) {
			l.warn("carriers", "fastlane carriers", "%s%s runs without a decision about its risk", where, c.Name)
		}
		if (c.Proto == "frp" || c.Proto == "backhaul") && !c.Sealed {
			l.warn("carriers", "fastlane carriers seal "+c.Name+"  (on both servers)", "%s%s was made before v1.3.0 and is not encrypted by FastLane", where, c.Name)
		}
		if c.Proto == "backhaul" && c.Sealed && !c.Wrapped {
			l.warn("carriers", "fastlane carriers seal "+c.Name+"  (on both servers)", "%s%s was made by an earlier version: Backhaul sends its token in plain text, so somebody on the path could get into the tunnel", where, c.Name)
		}
		if !a.Allow(c) || done[c.Proto+c.Wire] {
			return
		}
		done[c.Proto+c.Wire] = true
		if err := carrier.Preflight(c.Proto, c.Wire); err != nil {
			l.warn("carriers", "", "%s%s cannot run on this server: %v", where, c.Name, err)
			var no ops.NoModule
			if errors.As(err, &no) && no.CanLoad {
				l.repairable("module " + no.Module)
			}
		}
	}
	if f.Server != nil {
		for _, c := range f.Server.Carriers {
			if !c.Off {
				look("", c.Carrier, f.Server.Approved)
			}
		}
	}
	if f.Client != nil {
		for _, e := range f.Client.Exits {
			for _, c := range e.Carriers {
				look(e.Name+"/", c, e.Approved)
			}
		}
	}
}

// tcpPort reports whether a carrier of an exit listens on a TCP port.
func tcpPort(c config.Carrier) bool {
	return !c.Reversed() && strings.HasPrefix(carrier.PortKey(c, c.Port), "tcp ") && c.Wire != "raw-tcp" && c.Port != 0
}

func checkExit(l *findings, s *config.Server, active bool) {
	if len(s.Clients) == 0 {
		l.warn("clients", "fastlane invite NAME", "no client may connect")
	} else {
		l.ok("clients", "%d may connect", len(s.Clients))
	}
	host := "127.0.0.1"
	if ip := net.ParseIP(s.Bind); ip != nil && !ip.IsUnspecified() {
		host = s.Bind
	} else if ip := carrier.OwnIP(s.Host); ip != "" { // another program may have the port on 127.0.0.1
		host = ip
	}
	for _, c := range s.Carriers {
		if c.Off || !tcpPort(c.Carrier) || !s.Approved.Allow(c.Carrier) {
			continue
		}
		addr, port := net.JoinHostPort(host, fmt.Sprint(c.Port)), fmt.Sprint(c.Port)
		if !active {
			if ln, err := net.Listen("tcp", addr); err != nil {
				l.bad("ports", portAdvice, "%s needs TCP %s, which %s", c.Name, port, portHolder(port))
			} else {
				ln.Close()
			}
			continue
		}
		conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
		if err == nil {
			conn.Close()
		}
		switch who := foreign(ops.PortUsers(port), host); {
		case who != "": // it answers, but is not ours
			l.bad("ports", portAdvice, "%s needs TCP %s, which %s has", c.Name, port, who)
		case err != nil:
			l.bad("ports", "journalctl -u fastlane | grep "+c.Name, "%s does not answer on TCP %s", c.Name, port)
			l.repairable("restart")
		default:
			l.ok("ports", "%s answers on TCP %s (the provider's firewall must let it in, too)", c.Name, port)
		}
	}
}

// No program is stopped to free a port, and a carrier's port is not changed
// behind the back of those who have the invite.
const portAdvice = "let that program listen on 127.0.0.1 or another port (docs: Port 443 is taken), or give the carrier another port with fastlane setup"

func portHolder(port string) string {
	if u := ops.PortUsers(port); len(u) > 0 {
		return u[0].Name + " has"
	}
	return "another program has"
}

// ours are the programs that FastLane itself runs.
var ours = []string{"fastlane", "xray", "frps", "backhaul", "khaymali", "lightway-server"}

// foreign names the program that has the port at addr while none of ours does.
func foreign(l []ops.PortUser, addr string) (who string) {
	for _, u := range l {
		h, _, _ := net.SplitHostPort(u.Addr)
		h, _, _ = strings.Cut(h, "%")
		ip := net.ParseIP(h)
		if h != "*" && (ip == nil || !ip.IsUnspecified() && h != addr) {
			continue // on another address: not in the way
		}
		if slices.Contains(ours, u.Name) {
			return ""
		}
		who = u.Name
	}
	return who
}

func checkEntry(l *findings, c *config.Client, states []sup.State, active bool, now time.Time) {
	if len(c.Exits) == 0 {
		l.warn("exits", "fastlane setup, or add one in the panel", "there is no exit yet")
	}
	for _, e := range c.Exits {
		if e.Disabled || !active {
			continue
		}
		var st *sup.State
		for i := range states {
			if states[i].Exit == e.Name {
				st = &states[i]
			}
		}
		switch {
		case st == nil:
			l.warn("exits", "wait a minute and look again", "%s: nothing is known yet (or its monthly quota is used up)", e.Name)
			continue
		case now.Sub(st.Updated) > 3*time.Minute:
			l.bad("exits", "systemctl restart fastlane", "%s: its supervisor has not reported for %s", e.Name, now.Sub(st.Updated).Round(time.Second))
			l.repairable("restart")
			continue
		}
		up, links, use := 0, 0, ""
		for _, x := range st.Carriers {
			if x.Link() {
				links++
				continue
			}
			if r := x.Rating(); r == sup.Good || r == sup.Weak {
				up++
			}
			if x.Name == st.Active {
				use = x.Rating()
			}
		}
		switch use {
		case sup.Good:
			l.ok("exits", "%s: %s is in use, %d of %d carriers work", e.Name, st.Active, up, len(st.Carriers)-links)
		case sup.Weak, sup.Cut:
			l.warn("exits", "fastlane status", "%s: %s is in use but %s, %d of %d carriers work", e.Name, st.Active, use, up, len(st.Carriers)-links)
		default:
			l.bad("exits", "check that the exit runs and that its ports are open: fastlane doctor on the exit", "%s: no carrier works", e.Name)
		}
	}
	for _, e := range c.Exits {
		for _, x := range e.Carriers {
			if active && x.Reversed() && !x.Off && !e.Disabled {
				checkDoor(l, e.Name, x)
			}
		}
	}
	if p := c.Panel; p != nil && p.Listen != "" && active {
		h, port, _ := net.SplitHostPort(p.Listen)
		if ip := net.ParseIP(h); ip == nil || ip.IsUnspecified() {
			h = "127.0.0.1"
		}
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(h, port), 2*time.Second)
		if err == nil {
			conn.Close()
		}
		switch who := foreign(ops.PortUsers(port), h); {
		case who != "":
			l.bad("panel", "stop that program, or change the panel's port", "%s has the panel's port %s", who, port)
			l.repairable("panel-port")
		case err != nil:
			l.bad("panel", "journalctl -u fastlane | grep panel", "the panel does not answer on %s", p.Listen)
			l.repairable("restart")
		default:
			l.ok("panel", "the panel answers on %s", p.Listen)
		}
		if p.CertPEM == "" && h != "127.0.0.1" {
			l.bad("panel", "turn on HTTPS in the panel's settings", "the panel is open to the network without HTTPS")
		}
	}
	if len(c.Exits) > 0 {
		for _, e := range c.Exits {
			if net.ParseIP(e.Host) == nil {
				if _, err := net.LookupHost(e.Host); err != nil {
					l.bad("exits", "use the exit's IP address, or repair DNS on this server", "%s: %v", e.Name, err)
				}
			}
		}
	}
}

// checkNet looks at what the service set up in the kernel and another program
// may have removed: a firewall that loads its rules anew takes ours away.
func checkNet(l *findings, f *config.File, states []sup.State) {
	n := len(*l)
	forwards, table := false, ""
	if f.Server != nil && f.Server.NAT {
		forwards, table = true, "fastlane_exit"
	}
	if f.Client != nil && len(f.Client.Exits) > 0 {
		forwards, table = true, "fastlane_entry"
	}
	if b, err := os.ReadFile("/proc/sys/net/ipv4/ip_forward"); forwards && err == nil && strings.TrimSpace(string(b)) == "0" {
		l.bad("routes", "sysctl -w net.ipv4.ip_forward=1", "the kernel does not forward packets")
		l.repairable("forwarding")
	}
	hasTable := func(t string) bool {
		_, err := ops.Run("nft", "list", "table", "ip", t)
		if err != nil && t == forward.Table { // with a port that listens on IPv6
			_, err = ops.Run("nft", "list", "table", "inet", t)
		}
		return err == nil
	}
	if _, err := exec.LookPath("nft"); err == nil && table != "" {
		if !hasTable(table) {
			l.bad("routes", "systemctl restart fastlane", "the address translation rule is gone (another firewall removed it?)")
			l.repairable("nat")
		}
		if f.Client != nil && len(f.Client.Forwards) > 0 && !hasTable(forward.Table) {
			l.bad("routes", "systemctl restart fastlane", "the rules of the forwarded ports are gone (another firewall removed them?)")
			l.repairable("restart")
		}
	}
	if f.Client != nil {
		for _, e := range f.Client.Exits {
			for _, st := range states {
				if st.Exit != e.Name || e.Disabled || st.ActiveDev == "" || len(e.Sources)+len(e.Dests) == 0 {
					continue
				}
				table := fmt.Sprint(ops.Table(e.Index))
				routes, _ := ops.Run("ip", "-4", "route", "show", "table", table)
				rules, _ := ops.Run("ip", "-4", "rule", "show")
				rules6 := ""
				if ops.HasV6(e.Sources, e.Dests) {
					routes6, _ := ops.Run("ip", "-6", "route", "show", "table", table)
					rules6, _ = ops.Run("ip", "-6", "rule", "show")
					if link := six.Name(st.ActiveDev); !strings.Contains(routes6, "default dev "+link+" ") {
						l.warn("routes", "update FastLane on the exit; it needs IPv6 internet of its own", "%s: IPv6 does not go through its tunnel now, those networks have no way out", e.Name)
					}
				}
				if !routed(routes, rules+"\n"+rules6, e, st.ActiveDev) {
					l.bad("routes", "systemctl restart fastlane", "%s: the routes into its tunnel are gone", e.Name)
					l.repairable("route " + e.Name)
				}
			}
		}
	}
	if len(*l) == n && forwards {
		l.ok("routes", "forwarding and routes are in place")
	}
}

// routed reports whether the exit's table leads into dev and every rule is there.
func routed(routes, rules string, e config.Exit, dev string) bool {
	if !strings.Contains(routes+"\n", "default dev "+dev+" ") && !strings.Contains(routes+"\n", "default dev "+dev+"\n") {
		return false
	}
	n := 0
	for _, line := range strings.Split(rules, "\n") {
		if strings.HasSuffix(strings.TrimSpace(line), "lookup "+fmt.Sprint(ops.Table(e.Index))) {
			n++
		}
	}
	return n >= len(e.Sources)+len(e.Dests)
}
