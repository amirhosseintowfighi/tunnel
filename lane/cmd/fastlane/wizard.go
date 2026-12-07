package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"lane/internal/config"
	"lane/internal/ops"
	"lane/internal/rakhsh"
	"lane/internal/secure"
	"lane/internal/ui"
)

func wizard(args []string) {
	fs, cp := cfgFlag("setup", args)
	fs.Parse(args)
	ui.Banner()
	if !ops.IsRoot() {
		ui.Warn("not running as root - config will be written but TUN/route steps need root")
	}
	existing, _ := config.Load(*cp)
	if existing != nil {
		ui.Info("found %s (role: %s)", *cp, existing.Role)
	}
	m := ui.Choose("What do you want to set up?", []string{
		"Exit server   - foreign VPS that serves tunnels (run this first)",
		"Entry         - Iran-side server that tunnels to one or more exits",
		"Tester        - just measure which carriers work from here (for someone inside Iran)",
	}, 0)
	switch m {
	case 0:
		wizardExit(*cp, existing)
	case 1:
		wizardEntry(*cp, existing)
	case 2:
		wizardTester()
	}
}

func randHex(n int) string { b := make([]byte, n); rand.Read(b); return hex.EncodeToString(b) }

func newIdentity(name string) (config.Identity, error) {
	c, k, pin, err := rakhsh.CertPEM("cdn-" + name)
	if err != nil {
		return config.Identity{}, err
	}
	nk, err := secure.GenerateKey()
	if err != nil {
		return config.Identity{}, err
	}
	return config.Identity{Name: name, CertPEM: string(c), KeyPEM: string(k), RakhshPin: pin,
		NoisePriv: hex.EncodeToString(nk.Private), NoisePub: hex.EncodeToString(nk.Public)}, nil
}

func subnetFor(index, slot int) string {
	return netip.PrefixFrom(netip.AddrFrom4([4]byte{10, 77, byte(index), byte(4 * slot)}), 30).String()
}

func detectIP() string {
	out, err := ops.Run("ip", "-4", "route", "get", "1.1.1.1")
	if err != nil {
		return ""
	}
	f := strings.Fields(out)
	for i, w := range f {
		if w == "src" && i+1 < len(f) {
			return f[i+1]
		}
	}
	return ""
}

// ---- exit -------------------------------------------------------------------

func wizardExit(path string, existing *config.File) {
	const total = 6
	ui.Step(1, total, "Identity of this exit")
	host := ui.Ask("Public IP or hostname clients will connect to", detectIP())
	idx := ui.AskInt("Exit number (1-99). Tunnel IPs become 10.77.<number>.x; each exit you add to one entry needs its own number", 1, 1, 99)

	ui.Step(2, total, "Carriers (transports) to offer")
	ui.Info("Offer several: the entry measures them and switches by itself when one gets blocked.")
	var items []string
	var def []int
	for i, t := range config.Catalog {
		tag := ""
		if t.Recommended {
			tag = ui.Green + " (recommended)" + ui.Reset
			def = append(def, i)
		}
		items = append(items, fmt.Sprintf("%s%-12s%s %s%s", ui.Bold, t.Name, ui.Reset, t.Desc, tag))
	}
	items = append(items, ui.Bold+"custom"+ui.Reset+"       your own L3 tunnel (Golden-GRE, WireGuard, ...) started by command")
	sel := ui.MultiChoose("Carriers", items, def)

	s := &config.Server{Host: host, Index: idx, Bind: "0.0.0.0", NAT: true}
	slot := 0
	for _, i := range sel {
		if i == len(config.Catalog) {
			c := ui.Ask("custom carrier name", "gre-golden")
			cc := config.ServerCarrier{Carrier: config.Carrier{Name: c, Proto: "exec", Short: "cx" + fmt.Sprint(slot), Subnet: subnetFor(idx, slot)}}
			ui.Info("placeholders: {dev} {server} {peer} {local}. The tool must create a layer-3 device.")
			cc.ServerCmd = ui.Ask("command to run on THIS exit (empty if you start it yourself)", "")
			cc.ClientCmd = ui.Ask("command the ENTRY runs", "")
			cc.Dev = ui.Ask("device name the tool creates on the entry", "gre-fl"+fmt.Sprint(idx))
			cc.PeerIP = ui.Ask("exit-side tunnel IP the entry can ping/speed-test", "")
			s.Carriers = append(s.Carriers, cc)
			slot++
			continue
		}
		t := config.Catalog[i]
		c := config.ServerCarrier{Carrier: config.Carrier{Name: t.Name, Short: t.Short, Proto: t.Proto, Wire: t.Wire, Port: t.Port, Subnet: subnetFor(idx, slot)}}
		if t.Wire == "udp" || t.Proto == "web" {
			c.Port = ui.AskInt(t.Name+" port", t.Port, 1, 65535)
		}
		switch t.Proto {
		case "rakhsh":
			crt, key, pin, err := rakhsh.CertPEM("cdn-" + host)
			if err != nil {
				die("%v", err)
			}
			c.CertPEM, c.KeyPEM, c.ServerPin = string(crt), string(key), pin
		case "noise":
			k, err := secure.GenerateKey()
			if err != nil {
				die("%v", err)
			}
			c.NoisePriv, c.ServerPub = hex.EncodeToString(k.Private), hex.EncodeToString(k.Public)
		case "web":
			sni := ui.Ask("SNI / site name shown to scanners", "www.example.com")
			crt, key, pin, err := rakhsh.CertPEM(sni)
			if err != nil {
				die("%v", err)
			}
			c.CertPEM, c.KeyPEM, c.ServerPin, c.SNI, c.Secret = string(crt), string(key), pin, sni, randHex(16)
		}
		if t.Wire == "icmp" {
			c.ICMPID = uint16(0x5200 + len(s.Carriers))
		}
		s.Carriers = append(s.Carriers, c)
		slot++
	}
	ui.OK("%d carriers configured", len(s.Carriers))

	ui.Step(3, total, "Internet access for clients")
	s.NAT = ui.Confirm("Let tunnel clients reach the internet through this server (NAT)?", true)
	if s.NAT {
		s.OutIface = ui.Ask("Outgoing interface", ops.DefaultIface())
	}

	ui.Step(4, total, "First client")
	cname := ui.Ask("Name of the first client (e.g. the Iran server)", "entry")
	id, err := newIdentity(cname)
	if err != nil {
		die("%v", err)
	}
	s.Clients = append(s.Clients, id)

	ui.Step(5, total, "Saving")
	f := &config.File{Role: "exit", Server: s}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		die("%v", err)
	}
	if err := f.Save(path); err != nil {
		die("%v", err)
	}
	ui.OK("wrote %s (mode 600)", path)
	for _, c := range s.Carriers {
		if c.Wire == "icmp" {
			ui.Warn("ICMP carrier: this host will stop answering ping (icmp_echo_ignore_all=1 is set when FastLane runs)")
			break
		}
	}
	printPorts(s)

	ui.Step(6, total, "Start it")
	if ui.Confirm("Install and start the systemd service now?", true) {
		installService(path)
	} else {
		ui.Info("start manually with: fastlane run -c %s", path)
	}
	printInvite(s, id)
}

func printPorts(s *config.Server) {
	ui.Info("open these in your firewall / provider panel:")
	for _, c := range s.Carriers {
		switch {
		case c.Wire == "icmp":
			ui.Info("  %-12s ICMP echo (no port)", c.Name)
		case c.Proto == "web":
			ui.Info("  %-12s TCP %d", c.Name, c.Port)
		case c.Proto == "exec":
			ui.Info("  %-12s (whatever your tool uses)", c.Name)
		default:
			p := c.Port
			if c.Wire == "dns" && p == 0 {
				p = 53
			}
			ui.Info("  %-12s UDP %d", c.Name, p)
		}
	}
}

func inviteFor(s *config.Server, id config.Identity) string {
	e := config.Exit{Name: s.Host, Host: s.Host, Index: s.Index, ID: id}
	for _, c := range s.Carriers {
		e.Carriers = append(e.Carriers, c.Carrier)
	}
	return config.EncodeInvite(e)
}

func printInvite(s *config.Server, id config.Identity) {
	fmt.Printf("\n%s%sInvite for client %q%s %s(contains private keys - send it over a secure channel)%s\n\n%s\n\n", ui.Bold, ui.Green, id.Name, ui.Reset, ui.Dim, ui.Reset, inviteFor(s, id))
	ui.Info("On the Iran side run: fastlane setup  -> Entry   (or: sudo fastlane probe --invite 'FL1:...')")
	ui.Info("Note: one client at a time per exit; a tester should use its own exit instance.")
}

func cmdInvite(args []string) {
	fs, cp := cfgFlag("invite", args)
	fs.Parse(args)
	if fs.NArg() < 1 {
		die("usage: fastlane invite NAME [-c config]")
	}
	f, err := config.Load(*cp)
	if err != nil || f.Server == nil {
		die("this must run on an exit: %v", err)
	}
	id, err := newIdentity(fs.Arg(0))
	if err != nil {
		die("%v", err)
	}
	f.Server.Clients = append(f.Server.Clients, id)
	if err := f.Save(*cp); err != nil {
		die("%v", err)
	}
	if out, err := exec.Command("systemctl", "reload", "fastlane").CombinedOutput(); err != nil {
		ui.Warn("could not reload service (%v %s) - restart fastlane to accept the new client", err, strings.TrimSpace(string(out)))
	} else {
		ui.OK("service reloaded")
	}
	printInvite(f.Server, id)
}

// ---- entry ------------------------------------------------------------------

func wizardEntry(path string, existing *config.File) {
	const total = 5
	f := existing
	if f == nil || f.Role != "entry" {
		f = &config.File{Role: "entry", Client: &config.Client{Strategy: "fastest", CheckEvery: "10s", ReevalEvery: "3h", Hysteresis: 1.3}}
	}
	c := f.Client

	ui.Step(1, total, "Exit invite")
	var e config.Exit
	for {
		inv := ui.Ask("Paste the invite (FL1:...) from the exit server", "")
		var err error
		if e, err = config.DecodeInvite(inv); err != nil {
			ui.Fail("%v", err)
			continue
		}
		clash := false
		for _, x := range c.Exits {
			if x.Index == e.Index {
				ui.Fail("exit number %d is already used by %q - create the other exit with a different number", e.Index, x.Name)
				clash = true
			}
		}
		if !clash {
			break
		}
	}
	e.Name = ui.Ask("Local name for this exit (e.g. de, nl, us)", strings.NewReplacer(".", "-").Replace(e.Host))
	ui.OK("exit %s (%s), %d carriers: %s", e.Name, e.Host, len(e.Carriers), carrierNames(e))

	ui.Step(2, total, "Which traffic should use this exit?")
	ui.Info("Policy routing sends matching traffic through whichever carrier is currently active.")
	switch ui.Choose("Select", []string{
		"Traffic from certain clients/subnets (e.g. your WireGuard/OpenVPN users: 10.8.0.0/24)",
		"Traffic to certain destinations",
		"Nothing automatic - I will route manually (interface name is shown in `fastlane status`)",
	}, 0) {
	case 0:
		e.Sources = splitList(ui.Ask("Source CIDR(s), comma separated", "10.8.0.0/24"))
	case 1:
		e.Dests = splitList(ui.Ask("Destination CIDR(s), comma separated", ""))
	}
	ui.Info("Several exits = several locations: give each exit its own source subnet (e.g. one WireGuard subnet per country).")

	ui.Step(3, total, "Failover behaviour")
	if ui.Choose("Strategy", []string{
		"fastest - pick the carrier with the best measured throughput (recommended)",
		"ordered - always the first working carrier in the invite's order",
	}, 0) == 1 {
		c.Strategy = "ordered"
	} else {
		c.Strategy = "fastest"
	}
	c.ReevalEvery = ui.Ask("Re-test all carriers every", c.ReevalEvery)

	ui.Step(4, total, "Saving")
	c.Exits = append(c.Exits, e)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		die("%v", err)
	}
	if err := f.Save(path); err != nil {
		die("%v", err)
	}
	ui.OK("wrote %s", path)

	ui.Step(5, total, "Test and start")
	if ui.Confirm("Measure all carriers right now?", true) {
		cmdProbe([]string{"-c", path, "-exit", e.Name, "-out", "/tmp/fastlane-report.json"})
	}
	if ui.Confirm("Install and start the systemd service?", true) {
		installService(path)
		ui.Info("watch it with: fastlane status")
	}
}

func carrierNames(e config.Exit) string {
	var n []string
	for _, c := range e.Carriers {
		n = append(n, c.Name)
	}
	return strings.Join(n, ", ")
}

func splitList(s string) []string {
	var o []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			o = append(o, p)
		}
	}
	return o
}

// ---- tester -----------------------------------------------------------------

func wizardTester() {
	ui.Step(1, 2, "Invite")
	inv := ui.Ask("Paste the invite (FL1:...) you were given", "")
	isp := ui.Ask("Your ISP and city (goes into the report)", "")
	ui.Step(2, 2, "Measuring")
	cmdProbe([]string{"--invite", inv, "--isp", isp, "--out", "fastlane-report.json"})
}

// ---- systemd ----------------------------------------------------------------

func cmdService(args []string) {
	fs, cp := cfgFlag("service", args)
	fs.Parse(args)
	installService(*cp)
}

func installService(path string) {
	exe, _ := os.Executable()
	unit := fmt.Sprintf(`[Unit]
Description=FastLane tunnel manager
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=%s run -c %s
ExecReload=/bin/kill -HUP $MAINPID
Restart=always
RestartSec=3
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
`, exe, path)
	if err := os.WriteFile("/etc/systemd/system/fastlane.service", []byte(unit), 0o644); err != nil {
		ui.Fail("cannot write unit: %v", err)
		return
	}
	for _, a := range [][]string{{"daemon-reload"}, {"enable", "--now", "fastlane"}} {
		if out, err := exec.Command("systemctl", a...).CombinedOutput(); err != nil {
			ui.Fail("systemctl %s: %v %s", strings.Join(a, " "), err, strings.TrimSpace(string(out)))
			return
		}
	}
	ui.OK("fastlane.service installed and started (journalctl -u fastlane -f)")
}
