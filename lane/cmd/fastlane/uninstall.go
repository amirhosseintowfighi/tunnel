package main

import (
	"flag"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"lane/internal/config"
	"lane/internal/ops"
	"lane/internal/panel"
	"lane/internal/raw"
	"lane/internal/ui"
)

const unitPath = "/etc/systemd/system/fastlane.service"

// Everything install.sh and FastLane itself put on a server, apart from the
// config, which is asked about separately because it holds the keys.
var installedPaths = []string{
	"/usr/local/lib/fastlane",
	"/usr/local/share/doc/fastlane",
	"/etc/golden-gre",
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
	for _, p := range append([]string{exe}, installedPaths...) {
		if p != "" && present(p) {
			ui.Info("files        %s", p)
		}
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
		for _, a := range [][]string{{"disable", "--now", "fastlane"}, {"reset-failed", "fastlane"}} {
			exec.Command("systemctl", a...).Run()
		}
		os.Remove(unitPath)
		exec.Command("systemctl", "daemon-reload").Run()
		ui.OK("service stopped and removed")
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
	for _, t := range []string{"fastlane_exit", "fastlane_entry", "fastlane_fwd", "fastlane_limits"} {
		if _, err := ops.Run("nft", "delete", "table", "ip", t); err == nil {
			ui.OK("removed nft table %s", t)
		}
	}
	raw.Cleanup()
	if f != nil && f.Client != nil {
		for _, e := range f.Client.Exits {
			ops.ClearPolicy(100 + e.Index)
		}
	}
	if n := removeLinks(); n > 0 {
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

// FastLane's interfaces: fl* on the entry, fs* on the exit (gre5xx-8xx
// there with versions before 1.2).
var ourLink = regexp.MustCompile(`^(fl|fs)[a-z0-9]*$|^gre[5-8][0-9][0-9]$`)

func removeLinks() int {
	ifs, err := net.Interfaces()
	if err != nil {
		return 0
	}
	n := 0
	for _, i := range ifs {
		if ourLink.MatchString(i.Name) && !strings.HasPrefix(i.Name, "flannel") {
			if _, err := ops.Run("ip", "link", "del", i.Name); err == nil {
				n++
			}
		}
	}
	return n
}
