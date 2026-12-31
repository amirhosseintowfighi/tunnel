package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/health"
	"lane/internal/ops"
	"lane/internal/six"
	"lane/internal/sup"
	"lane/internal/ui"
)

// repairLog keeps what was done; the panel shows its end.
var repairLog = "/var/lib/fastlane/repair.log"

const repairLogMax = 256 << 10

// cmdRepair does what the doctor recommends, as far as it can be done without a
// decision of a person: a fixed list of actions (internal/health), and only
// those that a finding calls for. It stops no other program, deletes nothing and
// opens no firewall.
func cmdRepair(args []string) {
	fs, cp := cfgFlag("repair", args)
	yes := fs.Bool("y", false, "do not ask")
	only := fs.String("only", "", "only these repairs, separated by commas")
	dry := fs.Bool("dry-run", false, "only say what would be done")
	by := fs.String("by", "command", "who asked, for the log")
	fs.Parse(args)
	if !ops.IsRoot() {
		die("repair needs root: sudo fastlane repair")
	}
	var ids []string
	if *only != "" {
		ids = strings.Split(*only, ",")
		if err := health.Check(ids); err != nil {
			var all []string
			for _, a := range health.Actions {
				all = append(all, a.ID)
			}
			die("%v; there are: %s", err, strings.Join(all, ", "))
		}
	}
	l, _ := examine(*cp)
	plan := health.Plan(l, ids)
	if len(plan) == 0 {
		ui.OK("there is nothing that I can repair")
		if l.count("bad") > 0 {
			ui.Info("what is broken needs a person: fastlane doctor")
		}
		if *yes { // the panel waits for the end
			repairSession(*by, nil, nil, *cp)
		}
		return
	}
	for _, a := range plan {
		ui.Info("%-11s %s%s", a.ID, a.Text, map[bool]string{true: "  (cuts the tunnels for some seconds)"}[a.Cuts])
		for _, f := range l {
			if f.Repair == a.ID {
				ui.Info("            because: %s", f.Text)
			}
		}
	}
	if *dry || !*yes && !ui.Confirm("Do this now?", false) {
		return
	}
	if !repairSession(*by, plan, l, *cp) {
		os.Exit(1)
	}
}

// repairSession does the plan, one session at a time, and writes it down.
func repairSession(by string, plan []health.Action, l findings, cfg string) bool {
	os.MkdirAll(filepath.Dir(repairLog), 0o755)
	if st, err := os.Stat(repairLog); err == nil && st.Size() > repairLogMax {
		os.Rename(repairLog, repairLog+".old")
	}
	var w io.Writer = io.Discard
	if f, err := os.OpenFile(repairLog, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
		defer f.Close()
		if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
			ui.Fail("another repair is running")
			return false
		}
		w = config.RedactWriter(f)
	}
	logf := func(f string, a ...any) {
		line := time.Now().UTC().Format("2006-01-02 15:04:05 ") + fmt.Sprintf(f, a...)
		fmt.Println("  " + line)
		fmt.Fprintln(w, line)
	}
	var ids []string
	for _, a := range plan {
		ids = append(ids, a.ID)
	}
	logf("BEGIN by %s: %s", strings.Join(strings.Fields(by), " "), strings.Join(ids, ", "))
	good := doRepairs(plan, l, cfg, logf)
	if len(plan) > 0 {
		time.Sleep(settle)
		now, _ := examine(cfg)
		good = leftOver(l, now, logf) && good
	}
	logf("END %s", map[bool]string{true: "ok", false: "not everything is repaired"}[good])
	return good
}

// leftOver writes down what is still broken, and reports whether the repairs did
// their work. What no repair was for, like an exit that is down, is not held
// against them.
func leftOver(before, now findings, logf func(string, ...any)) bool {
	good := true
	for _, f := range now {
		if f.Level != "bad" {
			continue
		}
		if f.Repair == "" && slices.Contains(before, f) {
			logf("needs a person: %s: %s", f.Check, f.Text)
			continue
		}
		logf("still broken: %s: %s", f.Check, f.Text)
		good = false
	}
	return good
}

// settle is how long the service gets to set itself up before the last look.
var settle = 5 * time.Second

func doRepairs(plan []health.Action, l findings, cfg string, logf func(string, ...any)) bool {
	good, restarted := true, false
	for _, a := range plan {
		if a.ID == "restart" && restarted {
			continue // another repair did that
		}
		for _, arg := range health.Args(l, a.ID) {
			logf("%s %s", a.ID, arg)
			if err := repairs[a.ID](cfg, arg, logf); err != nil {
				logf("%s FAILED: %v", a.ID, err)
				good = false
				continue
			}
			restarted = restarted || a.Cuts
		}
	}
	return good
}

func run(name string, args ...string) error { _, err := runOut(name, args...); return err }

// The tests have programs of their own.
var runOut = func(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive", "LC_ALL=C")
	out, err := cmd.CombinedOutput()
	if err != nil {
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		return string(out), fmt.Errorf("%s: %v: %s", name, err, strings.Join(lines[max(0, len(lines)-3):], " / "))
	}
	return string(out), nil
}

var pkgRe = regexp.MustCompile(`^[a-z0-9][a-z0-9.+-]*$`)

func aptInstall(pkg string, logf func(string, ...any)) error {
	if !pkgRe.MatchString(pkg) {
		return errors.New("not a package name")
	}
	logf("apt-get install %s", pkg)
	args := []string{"-o", "DPkg::Lock::Timeout=60", "install", "-y", "--no-install-recommends", pkg}
	if run("apt-get", args...) == nil {
		return nil
	}
	if err := run("apt-get", "-o", "DPkg::Lock::Timeout=60", "update"); err != nil {
		return err
	}
	return run("apt-get", args...)
}

var repairs = map[string]func(cfg, arg string, logf func(string, ...any)) error{
	"packages": func(_, pkg string, logf func(string, ...any)) error { return aptInstall(pkg, logf) },
	"module": func(_, m string, logf func(string, ...any)) error {
		var no ops.NoModule
		if errors.As(ops.MissingModule(m), &no) && no.Package != "" {
			if err := aptInstall(no.Package, logf); err != nil {
				return err
			}
		}
		return run("modprobe", m)
	},
	"config": func(cfg, _ string, logf func(string, ...any)) error {
		old, err := config.Load(cfg + ".bak")
		if err != nil {
			return err
		}
		// The broken files are kept as they are. A damaged key or secrets file
		// would stop the save, so they leave their place.
		mark := ".broken-" + time.Now().UTC().Format("20060102-150405")
		var moved []string
		undo := func() {
			for _, p := range moved {
				os.Rename(p+mark, p)
			}
		}
		for _, p := range config.Files(cfg) {
			if err := os.Rename(p, p+mark); os.IsNotExist(err) {
				continue
			} else if err != nil {
				undo()
				return err
			}
			os.Chmod(p+mark, 0o600)
			moved = append(moved, p)
			logf("kept %s", p+mark)
		}
		if err := old.Save(cfg); err != nil {
			undo()
			return err
		}
		return restartService(logf)
	},
	"perms": func(cfg, p string, _ func(string, ...any)) error {
		if !slices.Contains(config.Files(cfg), p) {
			return errors.New("not a config file")
		}
		return os.Chmod(p, 0o600)
	},
	"clock": func(_, _ string, logf func(string, ...any)) error {
		if out, err := runOut("timedatectl", "show", "-p", "CanNTP", "--value"); err == nil && strings.TrimSpace(out) == "no" {
			if err := aptInstall("systemd-timesyncd", logf); err != nil {
				return err
			}
		}
		return run("timedatectl", "set-ntp", "true")
	},
	"panel-port": func(cfg, _ string, logf func(string, ...any)) error {
		// the running service would write its own copy of the config over this
		if err := systemctl("stop", "fastlane"); err != nil {
			return err
		}
		port, err := movePanel(cfg)
		if e := restartService(logf); err == nil {
			err = e
		}
		if err == nil {
			logf("the panel is on port %s now; the rest of its address is the same. Let it in at the provider's firewall", port)
		}
		return err
	},
	"unit": func(cfg, _ string, _ func(string, ...any)) error { return putService(serviceConfigOr(cfg)) },
	"enable": func(_, _ string, _ func(string, ...any)) error {
		return systemctl("enable", "fastlane")
	},
	"forwarding": func(_, _ string, _ func(string, ...any)) error {
		return ops.Sysctl("net.ipv4.ip_forward", "1")
	},
	"nat": func(cfg, _ string, _ func(string, ...any)) error {
		f, err := config.Load(cfg)
		if err != nil {
			return err
		}
		if f.Client != nil && len(f.Client.Exits) > 0 {
			err = entryNAT()
		}
		if f.Server != nil && f.Server.NAT {
			err = errors.Join(err, exitNAT(f.Server))
		}
		return err
	},
	"route": func(cfg, name string, _ func(string, ...any)) error {
		f, err := config.Load(cfg)
		if err != nil {
			return err
		}
		states, err := sup.ReadStatus(statusDir)
		if err != nil {
			return err
		}
		for _, e := range f.Client.Exits {
			for _, st := range states {
				if e.Name == name && st.Exit == name && st.ActiveDev != "" {
					link := six.Name(st.ActiveDev)
					if !slices.Contains(six.Links(), link) {
						link = ""
					}
					return ops.PolicyRoute(ops.Table(e.Index), st.ActiveDev, link, e.Sources, e.Dests)
				}
			}
		}
		return errors.New("no carrier of it is in use now")
	},
	"restart": func(_, _ string, logf func(string, ...any)) error { return restartService(logf) },
}

func restartService(logf func(string, ...any)) error {
	logf("restarting the service")
	systemctl("reset-failed", "fastlane") // it may have given up
	if err := systemctl("restart", "fastlane"); err != nil {
		return err
	}
	return healthy()
}

// serviceConfigOr keeps the config of an existing unit.
func serviceConfigOr(cfg string) string {
	if _, err := os.Stat(unitPath); err == nil {
		return serviceConfig()
	}
	return cfg
}

// panelPorts are tried first: a CDN and most firewalls know them.
var panelPorts = []int{2244, 8443, 2053, 2083, 2087, 2096}

// movePanel gives the panel a port that is free here and not forwarded.
func movePanel(cfg string) (string, error) {
	f, err := config.Load(cfg)
	if err != nil {
		return "", err
	}
	if f.Client == nil || f.Client.Panel == nil {
		return "", errors.New("there is no panel")
	}
	p := f.Client.Panel
	host, old, err := net.SplitHostPort(p.Listen)
	if err != nil {
		return "", err
	}
	taken := func(port int) bool {
		for _, x := range f.Client.Forwards {
			rs, _ := forward.ParsePorts(x.Ports)
			for _, r := range rs {
				if port >= r.Lo && port <= r.Hi {
					return true
				}
			}
		}
		l, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
		if err != nil {
			return true
		}
		l.Close()
		return strconv.Itoa(port) == old
	}
	list := slices.Clone(panelPorts)
	for port := 20443; port < 20543; port++ {
		list = append(list, port)
	}
	for _, port := range list {
		if taken(port) {
			continue
		}
		if err := f.Save(cfg + ".bak"); err != nil {
			return "", err
		}
		p.Listen = net.JoinHostPort(host, strconv.Itoa(port))
		return strconv.Itoa(port), f.Save(cfg)
	}
	return "", errors.New("no free port found")
}
