package main

import (
	mrand "math/rand/v2"
	"net"

	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lane/internal/carrier"
	"lane/internal/cloudflare"
	"lane/internal/config"
	"lane/internal/dgram"
	"lane/internal/ops"
	"lane/internal/sayeh"
	"lane/internal/secure"
	"lane/internal/sshcarrier"
	"lane/internal/sup"
	"lane/internal/ui"
	"lane/internal/web"
	"lane/internal/xray"
)

func wizard(args []string) {
	fs, cp := cfgFlag("setup", args)
	fs.Parse(args)
	ui.Banner()
	if !ops.IsRoot() {
		ui.Warn("not running as root - config will be written but TUN/route steps need root")
	}
	existing, err := config.Load(*cp)
	if err != nil && !os.IsNotExist(err) {
		die("%v (move the file away to start anew)", err)
	}
	if existing != nil {
		ui.Info("found %s (role: %s)", *cp, existing.Role)
	}
	m := ui.Choose("What do you want to set up?", []string{
		"Exit server   - foreign VPS that serves tunnels (run this first)",
		"Entry         - Iran-side server that tunnels to one or more exits",
		"Tester        - just measure which carriers work from here (for someone inside Iran)",
		"Uninstall     - remove FastLane from this server",
	}, 0)
	switch m {
	case 0:
		wizardExit(*cp, existing)
	case 1:
		wizardEntry(*cp, existing)
	case 2:
		wizardTester()
	case 3:
		uninstall(*cp, false, false)
	}
}

func randHex(n int) string { b := make([]byte, n); rand.Read(b); return hex.EncodeToString(b) }

func newIdentity(name string) (config.Identity, error) {
	c, k, pin, err := dgram.CertPEM("cdn-" + name)
	if err != nil {
		return config.Identity{}, err
	}
	nk, err := secure.GenerateKey()
	if err != nil {
		return config.Identity{}, err
	}
	sp, spub := sayeh.GenKey()
	sshKey, sshPub, err := sshcarrier.GenClientKey()
	if err != nil {
		return config.Identity{}, err
	}
	return config.Identity{Name: name, CertPEM: string(c), KeyPEM: string(k), CertPin: pin,
		NoisePriv: hex.EncodeToString(nk.Private), NoisePub: hex.EncodeToString(nk.Public), SayehPriv: sp, SayehPub: spub,
		SSHKey: sshKey, SSHPub: sshPub}, nil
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
	host := ui.Ask("Public IPv4 or hostname clients will connect to", detectIP())
	idx := ui.AskInt("Exit number (1-99). Tunnel IPs become 10.77.<number>.x; every exit used by one entry needs its own number", 1, 1, 99)

	ui.Step(2, total, "Carriers (tunnel types) to offer")
	ui.Info("Offer several: the entry keeps all of them up, measures them every minute and uses the fastest.")
	var items []string
	var def []int
	for i, t := range config.Catalog {
		tag := ""
		if t.Recommended {
			tag = ui.Green + " (recommended)" + ui.Reset
			def = append(def, i)
		}
		if t.NeedsBinary != "" {
			if _, err := carrier.FindBin(strings.Fields(t.NeedsBinary)[0]); err != nil {
				tag += ui.Yel + " [needs " + t.NeedsBinary + "]" + ui.Reset
			}
		}
		items = append(items, fmt.Sprintf("%s%-14s%s %s%s", ui.Bold, t.Name, ui.Reset, t.Desc, tag))
	}
	sel := ui.MultiChoose("Carriers", items, def)

	var risky []config.Carrier
	for _, i := range sel {
		if c := (config.Carrier{Name: config.Catalog[i].Name, Proto: config.Catalog[i].Proto, Wire: config.Catalog[i].Wire, Sealed: true, Secret: "made below"}); c.Risk() != "" {
			risky = append(risky, c)
		}
	}
	accepted := askRisky(risky)
	sel = slices.DeleteFunc(sel, func(i int) bool {
		out := slices.ContainsFunc(risky, func(c config.Carrier) bool { return c.Name == config.Catalog[i].Name }) && !slices.Contains(accepted, config.Catalog[i].Name)
		if out {
			ui.Info("%s left out", config.Catalog[i].Name)
		}
		return out
	})
	if ops.IsRoot() {
		sel = slices.DeleteFunc(sel, func(i int) bool {
			t := config.Catalog[i]
			err := carrier.Preflight(t.Proto, t.Wire)
			if err == nil {
				return false
			}
			ui.Fail("%s cannot run on this server: %v", t.Name, err)
			return !ui.Confirm("Offer "+t.Name+" anyway?", false)
		})
	}
	if len(sel) == 0 {
		die("no carrier is left")
	}

	s := &config.Server{Host: host, Index: idx, Bind: "0.0.0.0", NAT: true}
	needEntryIP := false
	needV6 := false
	taken := map[string]string{} // "tcp 443" -> the carrier that has it
	for slot, i := range sel {
		t := config.Catalog[i]
		c := config.ServerCarrier{Carrier: config.Carrier{Name: t.Name, Short: t.Short, Proto: t.Proto, Wire: t.Wire, Port: t.Port, Subnet: subnetFor(idx, slot)}}
		if t.Port != 0 && t.Wire != "dns" {
			def := t.Port
			if t.RandomPort {
				def = 20000 + mrand.IntN(40000)
			}
			for _, alt := range []int{8443, 2053, 2083, 2087, 2096} {
				if taken[portKey(c.Carrier, def)] == "" {
					break
				}
				def = alt
			}
			for {
				c.Port = ui.AskInt(t.Name+" port", def, 1, 65535-extraPorts(c.Carrier))
				who := ""
				for _, p := range portsOf(c.Carrier) {
					if who = taken[portKey(c.Carrier, p)]; who != "" {
						break
					}
				}
				if who == "" {
					break
				}
				ui.Fail("port %d is already used by %s: choose another one", c.Port, who)
			}
		}
		for _, p := range portsOf(c.Carrier) {
			taken[portKey(c.Carrier, p)] = t.Name
		}
		if t.NeedsEntryIP {
			needEntryIP = true
		}
		if t.NeedsV6 {
			needV6 = true
		}
		if err := fillCarrierSecrets(&c, host, idx); err != nil {
			die("%s: %v", t.Name, err)
		}
		if t.Wire == "icmp" {
			c.ICMPID = uint16(0x5200 + slot)
		}
		s.Carriers = append(s.Carriers, c)
		if slices.Contains(accepted, c.Name) {
			s.Approved = s.Approved.Set(c.Carrier, true, "setup")
		}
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
	if needEntryIP {
		ui.Info("GRE / VXLAN / Golden-GRE / 6to4 / 4in6 are stateless: this exit must know the entry's public address.")
		id.PublicIP = ui.Ask("Public IPv4 of the entry (Iran) server", "")
	}
	if needV6 {
		ui.Info("4in6 travels over IPv6: this exit must know the entry's public IPv6.")
		id.PublicIP6 = ui.Ask("Public IPv6 of the entry (Iran) server", "")
	}
	s.Clients = append(s.Clients, id)

	ui.Step(5, total, "Saving")
	f := config.New("exit")
	f.Server = s
	backupConfig(path)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		die("%v", err)
	}
	if err := f.Save(path); err != nil {
		die("%v", err)
	}
	ui.OK("wrote %s (mode 600)", path)
	for _, c := range s.Carriers {
		if c.Wire == "icmp" {
			ui.Warn("ICMP carriers: this host's public address stops answering ping while FastLane runs (pings through the tunnels are still answered)")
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

// portKey names the port a carrier occupies: raw-TCP and the TCP carriers must
// not share one, nor may two UDP ones.
func portKey(c config.Carrier, port int) string {
	switch {
	case c.Wire == "tcp", c.Wire == "raw-tcp":
		return fmt.Sprint("tcp ", port)
	case c.Wire == "udp" || c.Wire == "dns" || c.Wire == "spoof":
		return fmt.Sprint("udp ", port)
	}
	switch c.Proto {
	case "web", "ssh", "xray", "frp", "backhaul", "khaymali":
		return fmt.Sprint("tcp ", port)
	}
	return fmt.Sprint("udp ", port)
}

// backupConfig keeps the config that is about to be replaced as path.bak: it
// holds the keys of every client.
func backupConfig(path string) {
	f, err := config.Load(path)
	if os.IsNotExist(err) {
		return
	}
	if err == nil {
		err = f.Save(path + ".bak")
	}
	if err != nil {
		die("cannot keep a copy of the current config: %v", err)
	}
	ui.Warn("the previous config was kept as %s.bak (to go back: fastlane restore-config)", path)
}

// fillCarrierSecrets generates the keys/certificates a carrier needs on the exit.
func fillCarrierSecrets(c *config.ServerCarrier, host string, idx int) error {
	switch c.Proto {
	case "fastlane", "rakhsh":
		crt, key, pin, err := dgram.CertPEM("cdn-" + host)
		if err != nil {
			return err
		}
		c.CertPEM, c.KeyPEM, c.ServerPin = string(crt), string(key), pin
	case "noise", "khaymali":
		k, err := secure.GenerateKey()
		if err != nil {
			return err
		}
		c.NoisePriv, c.ServerPub = hex.EncodeToString(k.Private), hex.EncodeToString(k.Public)
	case "sayeh":
		priv, pub := sayeh.GenKey()
		p := sayeh.RandomParams()
		c.SayehPriv, c.ServerPub = priv, pub
		c.Sayeh = &config.SayehParams{Jc: p.Jc, Jmin: p.Jmin, Jmax: p.Jmax, S1: p.S1, S2: p.S2, H1: p.H1, H2: p.H2, H3: p.H3, H4: p.H4}
	case "web":
		sni := ui.Ask("SNI / site name shown to scanners", "www.example.com")
		crt, key, pin, err := dgram.CertPEM(sni)
		if err != nil {
			return err
		}
		c.CertPEM, c.KeyPEM, c.ServerPin, c.SNI, c.Secret = string(crt), string(key), pin, sni, randHex(16)
	case "lightway":
		c.SNI = "lw-" + randHex(4) + ".fastlane"
		ca, crt, key, err := carrier.LightwayPKI(c.SNI)
		if err != nil {
			return err
		}
		c.CACert, c.LWCert, c.LWKey, c.LWUser, c.LWPass = ca, crt, key, "fastlane", randHex(16)
	case "ipsec":
		c.Secret = randHex(32)
	case "golden-gre":
		c.Secret, c.GREKey = randHex(32), 41+idx
	case "vxlan":
		c.VNI = 4200 + idx
	case "gre":
		c.GREKey = 4100 + idx
	case "6to4":
		c.GREKey = 60 + idx
	case "4in6":
		c.GREKey = 60 + idx
		c.RemoteV6 = ui.Ask("Public IPv6 of this (exit) server", "")
	case "ssh":
		hk, pin, err := sshcarrier.GenHostKey()
		if err != nil {
			return err
		}
		c.SSHHostKey, c.ServerPin = hk, pin
		if c.SSHPool == 0 {
			c.SSHPool = web.PoolSize
		}
	case "xray":
		ui.Info("tip: find a good disguise site with  fastlane sni-scan  (needs TLS 1.3 + h2, reachable from Iran, unrelated to you)")
		sni := ui.Ask("Reality disguise site (a real HTTPS site that is reachable and unrelated to you)", "www.microsoft.com")
		k, err := xray.GenKeys(sni)
		if err != nil {
			return err
		}
		c.Xray = &config.XrayParams{UUID: k.UUID, PublicKey: k.PublicKey, ShortID: k.ShortID, SNI: k.SNI}
		c.XrayPriv = k.PrivateKey
	case "frp", "backhaul":
		tok := make([]byte, 18)
		if _, err := rand.Read(tok); err != nil {
			return err
		}
		c.Token, c.Sealed = hex.EncodeToString(tok), true
	}
	if c.Wire == "spoof" {
		ui.Info("Spoof forges the source address of every packet. Each server needs a source address the path's firewall lets through; find working ones with: fastlane spoof-scan")
		c.SpoofEntry = ui.Ask("Forged source address the Iran (entry) server stamps on its packets", "")
		c.SpoofExit = ui.Ask("Forged source address this (exit) server stamps on its packets", host)
	}
	return nil
}

func printPorts(s *config.Server) {
	ui.Info("open these in your firewall / provider panel:")
	for _, c := range s.Carriers {
		switch {
		case c.Wire == "icmp":
			ui.Info("  %-12s ICMP echo (no port)", c.Name)
		case c.Proto == "web":
			ui.Info("  %-12s TCP %d", c.Name, c.Port)
		case c.Proto == "golden-gre":
			ui.Info("  %-12s ICMP echo (Golden-GRE relay) + its loopback ports", c.Name)
		case c.Proto == "ipsec" && c.Wire == "esp":
			ui.Info("  %-12s UDP %d and IP protocol 50 (ESP)", c.Name, c.Port)
		case c.Proto == "ipsec" && c.Wire == "fou":
			ui.Info("  %-12s UDP %d and %d", c.Name, c.Port, c.Port+1)
		case c.Proto == "ipsec" && c.Wire == "moi":
			ui.Info("  %-12s UDP %d and IP protocol 137 (MPLS)", c.Name, c.Port)
		case c.Proto == "gre":
			ui.Info("  %-12s IP protocol 47", c.Name)
		case c.Proto == "6to4":
			ui.Info("  %-12s IP protocol 41", c.Name)
		case c.Proto == "4in6":
			ui.Info("  %-12s IP protocol 47 over IPv6", c.Name)
		case c.Proto == "khaymali", c.Proto == "lightway" && c.Wire == "tcp":
			ui.Info("  %-12s TCP %d", c.Name, c.Port)
		case c.Proto == "ssh":
			ui.Info("  %-12s TCP %d (SSH)", c.Name, c.Port)
		case c.Proto == "xray":
			ui.Info("  %-12s TCP %d (Xray/Reality)", c.Name, c.Port)
		case c.Proto == "frp":
			ui.Info("  %-12s TCP %d (frp)", c.Name, c.Port)
		case c.Proto == "backhaul":
			ui.Info("  %-12s TCP %d (Backhaul)", c.Name, c.Port)
		case c.Wire == "raw-tcp":
			ui.Info("  %-12s raw TCP %d (allow TCP; no listening socket)", c.Name, c.Port)
		case c.Wire == "spoof":
			ui.Info("  %-12s spoofed UDP %d from %s (allow UDP; needs source-spoofing egress)", c.Name, c.Port, c.SpoofExit)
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
	ui.Info("On the Iran side run: fastlane setup  -> Entry   (or: sudo fastlane probe --invite 'FL2:...')")
	ui.Info("Note: one client at a time per exit; a tester should use its own exit instance.")
}

// ---- entry ------------------------------------------------------------------

func wizardEntry(path string, existing *config.File) {
	const total = 7
	f := existing
	if f == nil || f.Role != "entry" {
		f = config.New("entry")
		f.Client = &config.Client{Strategy: "fastest", CheckEvery: "10s", SpeedEvery: "1m", SpeedBytes: 2 << 20, SpeedBudget: sup.DefaultBudgetGB, Hysteresis: 1.2}
	}
	c := f.Client

	ui.Step(1, total, "Exit invite")
	var e config.Exit
	for {
		inv := ui.AskLong("Paste the invite (FL2:...) from the exit server, or the path of a file holding it")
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
	for {
		e.Name = ui.Ask("Local name for this exit (e.g. de, nl, us)", config.SafeName(e.Host))
		if !config.NameRe.MatchString(e.Name) {
			ui.Fail("use letters, digits, dot, dash or underscore (40 at most)")
			continue
		}
		used := false
		for _, x := range c.Exits {
			used = used || x.Name == e.Name
		}
		if !used {
			break
		}
		ui.Fail("there is already an exit called %q", e.Name)
	}
	ui.OK("exit %s (%s), %d carriers: %s", e.Name, e.Host, len(e.Carriers), carrierNames(e))
	accepted := askRisky(e.Carriers)
	for _, c := range e.Carriers {
		if err := carrier.Preflight(c.Proto, c.Wire); err != nil && ops.IsRoot() {
			ui.Warn("%s cannot run on this server: %v", c.Name, err)
		}
		switch {
		case slices.Contains(accepted, c.Name):
			e.Approved = e.Approved.Set(c, true, "setup")
		case c.Risk() != "":
			ui.Info("%s stays off; to use it later: fastlane carriers approve %s", c.Name, c.Name)
		}
	}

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
	on := ui.Confirm("Speed-test the carriers automatically and use the fastest? (off = choose by latency)", c.SpeedTest == nil || *c.SpeedTest)
	c.SpeedTest = &on
	if on {
		if c.SpeedEvery == "" {
			c.SpeedEvery = "1m"
		}
		c.SpeedEvery = ui.Ask("Speed-test every", c.SpeedEvery)
		if c.SpeedBudget <= 0 {
			c.SpeedBudget = sup.DefaultBudgetGB
		}
		c.SpeedBudget = float64(ui.AskInt("Max speed-test traffic per day, GB (all exits together)", max(int(c.SpeedBudget), 1), 1, 10000))
		ui.Info("Each round tests the active carrier plus as many others as the budget allows; you can change this or turn tests off in the panel.")
	}

	ui.Step(4, total, "Web panel")
	if c.Panel == nil && ui.Confirm("Enable the web panel to manage tunnels from a browser?", true) {
		p, pass, err := newPanel(ui.Ask("Panel address (IP:port)", "0.0.0.0:2244"))
		if err != nil {
			die("%v", err)
		}
		c.Panel = p
		panelPass = pass
	}

	ui.Step(5, total, "Cloudflare DNS failover (optional)")
	if c.DNS == nil && ui.Confirm("Keep a Cloudflare DNS record pointed at a healthy server automatically?", false) {
		d := &config.CloudflareDNS{Type: "A", CheckPort: 443, IntervalSec: 30, TTL: 60}
		ui.Info("create an API token scoped to Zone.DNS:Edit for just this zone (dash.cloudflare.com > My Profile > API Tokens)")
		d.Token = ui.Ask("Cloudflare API token", "")
		d.Zone = ui.Ask("Zone (the domain in your Cloudflare account, e.g. example.com)", "")
		d.Record = ui.Ask("Record to steer (the full name users connect to, e.g. tunnel.example.com)", "")
		d.Targets = splitList(ui.Ask("Candidate server IPs, highest priority first, comma separated (IPv6 ones get an AAAA record)", e.Host))
		d.CheckPort = ui.AskInt("TCP port to health-check on each server", 443, 1, 65535)
		if cf := cloudflareCheck(d); cf != "" {
			ui.Warn("%s", cf)
			if !ui.Confirm("Save it anyway?", true) {
				d = nil
			}
		} else {
			ui.OK("token works; zone %s found", d.Zone)
		}
		c.DNS = d
	}

	ui.Step(6, total, "Test, then save")
	if ui.Confirm("Measure all carriers right now, before anything is saved?", true) {
		if !ops.IsRoot() {
			ui.Warn("measuring needs root")
		} else if measure([]config.Exit{e}, "", "/tmp/fastlane-report.json", !f.NoTune) == 0 {
			ui.Warn("no carrier works. Does the exit run (fastlane doctor there), and does its provider's firewall let the ports in?")
			if !ui.Confirm("Add the exit anyway?", true) {
				die("nothing was saved")
			}
		}
	}
	c.Exits = append(c.Exits, e)
	if existing != nil && existing.Role != "entry" {
		backupConfig(path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		die("%v", err)
	}
	if err := f.Save(path); err != nil {
		die("%v", err)
	}
	ui.OK("wrote %s", path)

	if panelPass != "" {
		fmt.Printf("\n  %sPanel:%s https://%s   user %s%s%s   password %s%s%s\n  %s(self-signed certificate: the browser will warn once; change the password with: fastlane panel-passwd)%s\n",
			ui.Bold, ui.Reset, panelHost(c.Panel.Listen), ui.Bold, c.Panel.User, ui.Reset, ui.Bold, panelPass, ui.Reset, ui.Dim, ui.Reset)
	}

	ui.Step(7, total, "Start it")
	if ui.Confirm("Install and start the systemd service?", true) {
		installService(path)
		ui.Info("watch it with: fastlane status")
	}
}

// cloudflareCheck returns "" if the token can resolve the zone, else a reason.
func cloudflareCheck(d *config.CloudflareDNS) string {
	if d.Token == "" || d.Zone == "" {
		return "token and zone are required"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := cloudflare.New(d.Token).Check(ctx, d.Zone); err != nil {
		return err.Error()
	}
	return ""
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
	inv := ui.AskLong("Paste the invite (FL2:...) you were given, or the path of a file holding it")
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

var panelPass string

func newPanel(listen string) (*config.Panel, string, error) {
	pass := randHex(8)
	h, err := bcrypt.GenerateFromPassword([]byte(pass), 12)
	if err != nil {
		return nil, "", err
	}
	host, _, _ := net.SplitHostPort(listen)
	if host == "" || host == "0.0.0.0" {
		host = detectIP()
	}
	crt, key, _, err := dgram.CertPEM(host)
	if err != nil {
		return nil, "", err
	}
	return &config.Panel{Listen: listen, User: "admin", PassHash: string(h), CertPEM: string(crt), KeyPEM: string(key)}, pass, nil
}

func panelHost(listen string) string {
	host, port, _ := net.SplitHostPort(listen)
	if host == "" || host == "0.0.0.0" {
		host = detectIP()
	}
	return net.JoinHostPort(host, port)
}

// cmdRestoreConfig goes back to the config that setup replaced.
func cmdRestoreConfig(args []string) {
	fs, cp := cfgFlag("restore-config", args)
	fs.Parse(args)
	old, err := config.Load(*cp + ".bak")
	if err != nil {
		die("%v", err)
	}
	backup := *cp + ".replaced"
	if cur, err := config.Load(*cp); err == nil {
		if err := cur.Save(backup); err != nil {
			die("%v", err)
		}
		ui.Info("the current config was kept as %s", backup)
	}
	if err := old.Save(*cp); err != nil {
		die("%v", err)
	}
	ui.OK("restored %s; restart to use it: systemctl restart fastlane", *cp)
}

// cmdPanelPasswd sets a new panel password (and enables the panel if needed).
func cmdPanelPasswd(args []string) {
	fs, cp := cfgFlag("panel-passwd", args)
	fs.Parse(args)
	f, err := config.Load(*cp)
	if err != nil || f.Client == nil {
		die("needs an entry config: %v", err)
	}
	if f.Client.Panel == nil {
		p, _, err := newPanel(ui.Ask("Panel address (IP:port)", "0.0.0.0:2244"))
		if err != nil {
			die("%v", err)
		}
		f.Client.Panel = p
	}
	pass, shown := ui.AskSecret("New password (empty = generate one)"), "as entered"
	if pass == "" {
		pass = randHex(8)
		shown = pass
	}
	if len(pass) < 8 {
		die("use at least 8 characters")
	}
	h, err := bcrypt.GenerateFromPassword([]byte(pass), 12)
	if err != nil {
		die("%v", err)
	}
	f.Client.Panel.PassHash = string(h)
	if err := f.Save(*cp); err != nil {
		die("%v", err)
	}
	ui.OK("panel: https://%s  user %s  password %s", panelHost(f.Client.Panel.Listen), f.Client.Panel.User, shown)
	ui.Info("restart to apply: systemctl restart fastlane")
}

// extraPorts is how many ports after its own c uses.
func extraPorts(c config.Carrier) int {
	if c.Proto == "ipsec" && c.Wire == "fou" {
		return 1
	}
	return 0
}

func portsOf(c config.Carrier) (p []int) {
	for i := 0; c.Port != 0 && i <= extraPorts(c); i++ {
		p = append(p, c.Port+i)
	}
	return p
}
