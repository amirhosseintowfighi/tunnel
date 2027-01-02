package main

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/ops"
	"lane/internal/panel"
	"lane/internal/raw"
	"lane/internal/realip"
	"lane/internal/steady"
	"lane/internal/ui"
)

const unitPath = "/etc/systemd/system/fastlane.service"

// Everything install.sh and FastLane itself put on a server, apart from the
// config, which is asked about separately because it holds the keys.
var installedPaths = []string{
	"/usr/local/lib/fastlane",
	"/usr/local/share/doc/fastlane",
	statusDir,
	panel.DataDir, // traffic history, backups, audit log, certificates
}

// cmdUninstall: fastlane uninstall [-c config] [-y] [-keep-config]
func cmdUninstall(args []string) {
	fs := flag.NewFlagSet("uninstall", flag.ExitOnError)
	cp := fs.String("c", defaultConfig, "config file")
	yes := fs.Bool("y", false, "don't ask: remove everything, config included")
	keep := fs.Bool("keep-config", false, "keep the config file (with -y)")
	fs.Parse(args)
	ui.Banner()
	uninstall(*cp, *yes, *keep)
}

func uninstall(cfgPath string, yes, keepCfg bool) {
	if !ops.IsRoot() {
		die("uninstall needs root: sudo fastlane uninstall")
	}
	f, _ := config.Load(cfgPath)
	exe, _ := os.Executable()
	cfgDir := filepath.Dir(cfgPath)

	ui.Step(1, 3, "What will be removed")
	present := func(p string) bool { _, err := os.Stat(p); return err == nil }
	if present(unitPath) {
		ui.Info("service      fastlane.service (stopped and disabled)")
	}
	if present(nodeUnitPath) {
		ui.Info("service      fastlane-node.service (this server leaves its panel)")
	}
	for _, p := range append([]string{exe}, installedPaths...) {
		if p != "" && present(p) {
			ui.Info("files        %s", p)
		}
	}
	for _, p := range goldenFiles(goldenDir) {
		ui.Info("files        %s", p)
	}
	ui.Info("network      FastLane's NAT tables, routing rules and leftover tunnel interfaces")
	if icmpExit(f) {
		ui.Info("ping         this server answers ping again")
	}
	if present(cfgPath) {
		ui.Info("config       %s (asked below; it holds the tunnel keys)", cfgPath)
	}
	if !yes && !ui.Confirm("Remove FastLane from this server?", false) {
		ui.Info("nothing removed")
		return
	}
	delCfg := present(cfgPath) && !keepCfg
	if !yes && present(cfgPath) {
		delCfg = ui.Confirm("Also delete the config "+cfgPath+"? (no = keep it to reinstall later)", true)
	}

	ui.Step(2, 3, "Stopping")
	if present(unitPath) {
		if err := dropUnit(unitPath); err != nil {
			die("%v\nnothing was removed", err)
		}
		ui.OK("service stopped and removed")
	}
	if err := dropNode(); err != nil {
		ui.Warn("the agent: %v", err)
	}
	// a FastLane started by hand (fastlane run) instead of the service
	if out, err := exec.Command("pgrep", "-x", "fastlane").Output(); err == nil {
		for _, pid := range strings.Fields(string(out)) {
			if pid != strconv.Itoa(os.Getpid()) {
				exec.Command("kill", pid).Run()
			}
		}
	}
	for _, p := range []string{"lightway-server", "lightway-client", "khaymali", "golden-gre-relay", "xray", "frpc", "frps", "backhaul"} {
		exec.Command("pkill", "-f", "/usr/local/lib/fastlane/bin/"+p).Run()
	}
	time.Sleep(time.Second)

	ui.Step(3, 3, "Cleaning up")
	for _, t := range []string{"fastlane_exit", realip.Table, "fastlane_entry", "fastlane_fwd", "fastlane_limits"} {
		for _, kind := range []string{"ip", "ip6", "inet"} {
			if _, err := ops.Run("nft", "delete", "table", kind, t); err == nil {
				ui.OK("removed nft table %s", t)
			}
		}
	}
	raw.Cleanup()
	realip.Cleanup()
	carrier.CleanLinks()
	steady.Cleanup()
	if f != nil && f.Client != nil {
		for _, e := range f.Client.Exits {
			ops.ClearPolicy(100 + e.Index)
		}
	}
	if n := removeLinks(ourLinks(f)); n > 0 {
		ui.OK("removed %d leftover tunnel interface(s)", n)
	}
	if icmpExit(f) {
		ops.Sysctl("net.ipv4.icmp_echo_ignore_all", "0")
		ui.OK("this server answers ping again")
	}
	for _, p := range installedPaths {
		if present(p) && os.RemoveAll(p) == nil {
			ui.OK("removed %s", p)
		}
	}
	for _, p := range goldenFiles(goldenDir) {
		if os.Remove(p) == nil {
			ui.OK("removed %s", p)
		}
	}
	os.Remove(goldenDir) // only if nothing of anybody else is in it
	if delCfg {
		for _, p := range []string{cfgPath, cfgPath + ".bak", cfgPath + ".replaced"} {
			for _, f := range config.Files(p) {
				os.Remove(f)
			}
		}
		panel.ForbidTerminal(cfgPath)
		if cfgDir == filepath.Dir(defaultConfig) {
			os.RemoveAll(cfgDir)
		}
		ui.OK("removed the config")
	} else if present(cfgPath) {
		ui.Info("kept %s", cfgPath)
	}
	os.Remove(exe + ".prev") // kept by the last update
	if exe != "" && os.Remove(exe) == nil {
		ui.OK("removed %s", exe)
	}
	ui.OK("FastLane is uninstalled")
	ui.Info("the network tuning (socket buffers, BBR) is not saved to disk; a reboot restores the old values")
}

// icmpExit reports whether this server is an exit with an ICMP carrier, the
// only case in which FastLane turned off answering ping.
func icmpExit(f *config.File) bool {
	if f == nil || f.Server == nil {
		return false
	}
	for _, c := range f.Server.Carriers {
		if c.Wire == "icmp" {
			return true
		}
	}
	return false
}

// dropUnit stops the service for good and removes its unit. A service that goes
// on would put back what is removed after this.
func dropUnit(path string) error {
	err := systemctl("disable", "--now", "fastlane")
	if systemctl("is-active", "--quiet", "fastlane") == nil {
		if err == nil {
			err = errors.New("it still runs")
		}
		return fmt.Errorf("the service does not stop: %w", err)
	}
	systemctl("reset-failed", "fastlane")
	if err := os.Remove(path); err != nil {
		return err
	}
	systemctl("daemon-reload")
	return nil
}

const goldenDir = "/etc/golden-gre"

var goldenName = regexp.MustCompile(`^f[ls][0-9]+\.conf$`)

// goldenFiles are the files in dir that FastLane wrote for its golden-gre
// carriers. Tunnels of Golden-GRE itself have theirs in the same place.
func goldenFiles(dir string) (l []string) {
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		p := filepath.Join(dir, e.Name())
		if b, err := os.ReadFile(p); err != nil || !goldenName.MatchString(e.Name()) || !strings.HasPrefix(string(b), ops.GoldenGREMark+"\n") {
			continue
		}
		l = append(l, p)
		if key := strings.TrimSuffix(p, ".conf") + ".key"; fileExists(key) {
			l = append(l, key)
		}
	}
	return l
}

func fileExists(p string) bool { _, err := os.Lstat(p); return err == nil }

// ourLinks matches FastLane's interfaces: fl, the number of the exit and the
// short name of a carrier on the entry; fs and the short name on the exit; some
// have a second one that ends in s or u (gre5xx-8xx on exits before 1.2).
func ourLinks(f *config.File) *regexp.Regexp {
	short := map[string]bool{}
	for _, t := range config.Catalog {
		short[t.Short] = true
	}
	if f != nil && f.Server != nil {
		for _, c := range f.Server.Carriers {
			short[c.Short] = true
		}
	}
	if f != nil && f.Client != nil {
		for _, e := range f.Client.Exits {
			for _, c := range e.Carriers {
				short[c.Short] = true
			}
		}
	}
	var l []string
	for s := range short {
		l = append(l, regexp.QuoteMeta(s))
	}
	return regexp.MustCompile(`^(fl[0-9]+|fs)(` + strings.Join(l, "|") + `)[su]?$|^f[ls]6-[a-z0-9]+$|^gre[5-8][0-9][0-9]$|^flcheck[a-z0-9]*$`)
}

func removeLinks(ours *regexp.Regexp) int {
	ifs, err := net.Interfaces()
	if err != nil {
		return 0
	}
	n := 0
	for _, i := range ifs {
		if ours.MatchString(i.Name) {
			if _, err := ops.Run("ip", "link", "del", i.Name); err == nil {
				n++
			}
		}
	}
	return n
}
