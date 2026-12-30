package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/ops"
	"lane/internal/sup"
	"lane/internal/ui"
)

// finding is one line of the doctor: ok, warn or bad.
type finding struct {
	Check string `json:"check"`
	Level string `json:"level"`
	Text  string `json:"text"`
	Fix   string `json:"fix,omitempty"`
}

type findings []finding

func (l *findings) ok(check, f string, a ...any) {
	*l = append(*l, finding{check, "ok", fmt.Sprintf(f, a...), ""})
}
func (l *findings) warn(check, fix, f string, a ...any) {
	*l = append(*l, finding{check, "warn", fmt.Sprintf(f, a...), fix})
}
func (l *findings) bad(check, fix, f string, a ...any) {
	*l = append(*l, finding{check, "bad", fmt.Sprintf(f, a...), fix})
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
	var l findings
	role := ""
	f, err := config.Load(*cp)
	if err != nil {
		l.bad("config", "fastlane setup", "%v", err)
	} else {
		role = f.Role
		l.ok("config", "%s: this server is an %s", *cp, f.Role)
		checkConfig(&l, f, *cp)
	}
	active := checkService(&l)
	checkSystem(&l)
	if f != nil {
		checkCarriers(&l, f)
		if f.Server != nil {
			checkExit(&l, f.Server, active)
		}
		if f.Client != nil {
			st, _ := sup.ReadStatus(statusDir)
			checkEntry(&l, f.Client, st, active, time.Now())
		}
	}
	bad, warn := l.count("bad"), l.count("warn")
	if *asJSON {
		b, _ := json.MarshalIndent(map[string]any{"version": version, "role": role, "bad": bad, "warn": warn, "checks": l}, "", "  ")
		fmt.Println(string(b))
	} else {
		fmt.Println()
		for _, x := range l {
			say := map[string]func(string, ...any){"ok": ui.OK, "warn": ui.Warn, "bad": ui.Fail}[x.Level]
			say("%-10s %s", x.Check, x.Text)
			if x.Fix != "" {
				ui.Info("             -> %s", x.Fix)
			}
		}
		fmt.Printf("\n  %d broken, %d to look at, %d fine\n\n", bad, warn, l.count("ok"))
	}
	if bad > 0 {
		os.Exit(1)
	}
}

func checkConfig(l *findings, f *config.File, path string) {
	for _, p := range config.Files(path) {
		st, err := os.Stat(p)
		if err == nil && st.Mode().Perm()&0o077 != 0 {
			l.bad("config", "chmod 600 "+p, "%s can be read by other users (mode %o)", p, st.Mode().Perm())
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
		return false
	}
	if !strings.Contains(string(unit), "ProtectSystem=") || !strings.Contains(string(unit), "NotifyAccess=") || !strings.Contains(string(unit), "SystemCallFilter=") {
		l.warn("service", "fastlane service", "the unit is of an older version: without its protections or without the watchdog")
	}
	out, _ := exec.Command("systemctl", "show", "fastlane", "-p", "ActiveState,NRestarts,UnitFileState").Output()
	v := map[string]string{}
	for _, line := range strings.Fields(string(out)) {
		k, x, _ := strings.Cut(line, "=")
		v[k] = x
	}
	if v["ActiveState"] != "active" {
		l.bad("service", "systemctl start fastlane; journalctl -u fastlane -n 50", "the service is %s", v["ActiveState"])
	} else {
		l.ok("service", "the service runs")
	}
	if v["UnitFileState"] != "enabled" {
		l.warn("service", "systemctl enable fastlane", "it will not start after a reboot")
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
		}
	}
	if f, err := os.OpenFile("/dev/net/tun", os.O_RDWR, 0); err != nil {
		l.bad("system", "turn on TUN/TAP in the provider's panel, or: modprobe tun", "no tunnel devices: %v", err)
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
		l.warn("system", "timedatectl set-ntp true", "the clock is not kept in time: TLS carriers and two-step codes fail when it is off")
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
		if !a.Allow(c) || done[c.Proto+c.Wire] {
			return
		}
		done[c.Proto+c.Wire] = true
		if err := carrier.Preflight(c.Proto, c.Wire); err != nil {
			l.warn("carriers", "", "%s%s cannot run on this server: %v", where, c.Name, err)
		}
	}
	if f.Server != nil {
		for _, c := range f.Server.Carriers {
			look("", c.Carrier, f.Server.Approved)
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
	return strings.HasPrefix(portKey(c, c.Port), "tcp ") && c.Wire != "raw-tcp" && c.Port != 0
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
		if !tcpPort(c.Carrier) || !s.Approved.Allow(c.Carrier) {
			continue
		}
		addr := net.JoinHostPort(host, fmt.Sprint(c.Port))
		if !active {
			if ln, err := net.Listen("tcp", addr); err != nil {
				l.bad("ports", "ss -tlnp 'sport = :"+fmt.Sprint(c.Port)+"'", "%s needs TCP %d, which another program has", c.Name, c.Port)
			} else {
				ln.Close()
			}
			continue
		}
		if conn, err := net.DialTimeout("tcp", addr, 2*time.Second); err != nil {
			l.bad("ports", "journalctl -u fastlane | grep "+c.Name, "%s does not answer on TCP %d", c.Name, c.Port)
		} else {
			conn.Close()
			l.ok("ports", "%s answers on TCP %d (the provider's firewall must let it in, too)", c.Name, c.Port)
		}
	}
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
			continue
		}
		up, use := 0, ""
		for _, x := range st.Carriers {
			if r := x.Rating(); r == sup.Good || r == sup.Weak {
				up++
			}
			if x.Name == st.Active {
				use = x.Rating()
			}
		}
		switch use {
		case sup.Good:
			l.ok("exits", "%s: %s is in use, %d of %d carriers work", e.Name, st.Active, up, len(st.Carriers))
		case sup.Weak, sup.Cut:
			l.warn("exits", "fastlane status", "%s: %s is in use but %s, %d of %d carriers work", e.Name, st.Active, use, up, len(st.Carriers))
		default:
			l.bad("exits", "check that the exit runs and that its ports are open: fastlane doctor on the exit", "%s: no carrier works", e.Name)
		}
	}
	if p := c.Panel; p != nil && p.Listen != "" && active {
		h, port, _ := net.SplitHostPort(p.Listen)
		if ip := net.ParseIP(h); ip == nil || ip.IsUnspecified() {
			h = "127.0.0.1"
		}
		if conn, err := net.DialTimeout("tcp", net.JoinHostPort(h, port), 2*time.Second); err != nil {
			l.bad("panel", "journalctl -u fastlane | grep panel", "the panel does not answer on %s", p.Listen)
		} else {
			conn.Close()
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
