package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"lane/internal/config"
	"lane/internal/fsafe"
	"lane/internal/node"
	"lane/internal/ops"
	"lane/internal/panel"
	"lane/internal/ui"
)

const (
	nodePath     = "/etc/fastlane/node.json" // which panel this server belongs to
	nodeMemory   = panel.DataDir + "/node.json"
	nodeSock     = statusDir + "/node.sock" // from the agent to the running entry
	nodeUnitPath = "/etc/systemd/system/fastlane-node.service"
)

// nodeUnit is a service apart from the tunnels: it lives on while those are
// updated, and a server without tunnels can have it. It has to install programs
// and restart services, so it keeps more rights than the other one.
func nodeUnit(exe, cfg string) string {
	return fmt.Sprintf(`[Unit]
Description=FastLane agent: this server is looked after from another panel
After=network-online.target
Wants=network-online.target
ConditionPathExists=%s

[Service]
ExecStart=%s node run -c %s
Restart=always
RestartSec=5

NoNewPrivileges=yes
PrivateTmp=yes
ProtectHome=read-only
ProtectClock=yes
ProtectHostname=yes
ProtectKernelLogs=yes
RestrictRealtime=yes
RestrictSUIDSGID=yes
LockPersonality=yes
SystemCallArchitectures=native
RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6 AF_NETLINK AF_PACKET
KeyringMode=private

[Install]
WantedBy=multi-user.target
`, nodePath, exe, cfg)
}

const nodeUsage = `usage:
  fastlane node join [-allow update,backup,tunnels,move|all|none] [-replace]   asks for the token that the panel shows
  fastlane node status                  which panel looks after this server, and what it may do
  fastlane node allow GROUP,...|all|none
  fastlane node move HOST:PORT ...      the same panel has another address now
  fastlane node leave                   belong to no panel any more`

func cmdNode(args []string) {
	words, rest := leading(args)
	if len(words) == 0 {
		words = []string{"status"}
	}
	fs := flag.NewFlagSet("node", flag.ExitOnError)
	fs.Usage = func() { fmt.Println(nodeUsage) }
	cp := fs.String("c", defaultConfig, "config file of the tunnels")
	allow := fs.String("allow", "?", "(join) what the panel may do here")
	tf := fs.String("token-file", "", "(join) read the token from this file instead of asking")
	replace := fs.Bool("replace", false, "(join) leave the panel it belongs to now")
	yes := fs.Bool("y", false, "do not ask")
	fs.Parse(rest)
	words = append(words, fs.Args()...)
	if !ops.IsRoot() {
		die("fastlane node needs root")
	}
	switch cmd, words := words[0], words[1:]; cmd {
	case "run":
		nodeRun(*cp)
	case "join":
		nodeJoin(*cp, *tf, *allow, *replace, *yes)
	case "status":
		nodeStatus()
	case "allow":
		if len(words) == 0 {
			die("%s", nodeUsage)
		}
		l, err := nodeGroups(strings.Join(words, ","))
		if err != nil {
			die("%v", err)
		}
		if err := node.Edit(nodePath, func(id *node.Identity) error { id.Allow = l; return nil }); err != nil {
			die("%v", noNode(err))
		}
		printAllow(l)
	case "move":
		if err := node.CheckAddrs(words); err != nil {
			die("%v", err)
		}
		if err := node.Edit(nodePath, func(id *node.Identity) error { id.Addrs = words; return nil }); err != nil {
			die("%v", noNode(err))
		}
		ui.OK("the panel is looked for at %s; it has to prove that it is the same one", strings.Join(words, ", "))
		nodeStatus()
	case "leave":
		if _, err := node.Load(nodePath); err != nil {
			die("%v", noNode(err))
		}
		if !*yes && !ui.Confirm("This server will belong to no panel; its tunnels stay as they are. Go on?", false) {
			return
		}
		if err := dropNode(); err != nil {
			die("%v", err)
		}
		ui.OK("done; remove it in the panel too")
	default:
		die("%s", nodeUsage)
	}
}

func noNode(err error) error {
	if os.IsNotExist(err) {
		return errors.New("this server belongs to no panel: fastlane node join")
	}
	return err
}

func nodeGroups(s string) ([]string, error) {
	l := []string{}
	switch s {
	case "all":
		return slices.Clone(node.Groups), nil
	case "none", "":
		return l, nil
	}
	for _, g := range strings.Split(s, ",") {
		if g = strings.TrimSpace(g); !slices.Contains(node.Groups, g) {
			return nil, fmt.Errorf("there is no %q; there are: %s, all, none", g, strings.Join(node.Groups, ", "))
		}
		if !slices.Contains(l, g) {
			l = append(l, g)
		}
	}
	return l, nil
}

func printAllow(l []string) {
	ui.Info("the panel may: %s", node.Explain(node.Look))
	for _, g := range node.Groups {
		if slices.Contains(l, g) {
			ui.Info("the panel may: %s (%s)", node.Explain(g), g)
		} else {
			ui.Info("it may not:    %s (%s)", node.Explain(g), g)
		}
	}
}

func nodeJoin(cfg, file, allow string, replace, yes bool) {
	if old, err := node.Load(nodePath); err == nil && !replace {
		die("this server belongs to a panel already, as %s (at %s). To change that: fastlane node join -replace", old.Name, strings.Join(old.Addrs, ", "))
	}
	var raw string
	if file != "" {
		b, err := os.ReadFile(file)
		if err != nil {
			die("%v", err)
		}
		raw = string(b)
	} else { // never an argument: every user of the server could read it in the process list
		raw = ui.AskSecret("Token from the panel (Servers, Add without SSH)")
	}
	tok, err := node.ReadToken(raw)
	if err != nil {
		die("%v", err)
	}
	ui.Info("panel at %s; this server will be called %s", strings.Join(tok.Addrs, ", "), tok.Name)
	var l []string
	if allow != "?" {
		if l, err = nodeGroups(allow); err != nil {
			die("%v", err)
		}
	} else {
		ui.Info("the panel may always %s. What else?", node.Explain(node.Look))
		for _, g := range node.Groups {
			if ui.Confirm("  "+node.Explain(g)+"?", slices.Contains(tok.Want, g)) {
				l = append(l, g)
			}
		}
	}
	if !yes && !ui.Confirm("Join this panel? Whoever controls it can then do that here as root", true) {
		ui.Info("nothing changed")
		return
	}
	n := &nodeOps{cfg: cfg, sock: nodeSock}
	ctx, stop := sigctx()
	defer stop()
	id, err := node.Join(ctx, tok, l, n.status(ctx))
	if err != nil {
		die("%v", err)
	}
	if replace { // the old panel does not get the results of its commands any more
		os.Remove(nodeMemory)
	}
	if err := id.Save(nodePath); err != nil {
		die("%v", err)
	}
	ui.OK("joined as %s", id.Name)
	printAllow(l)
	if err := putNodeUnit(cfg); err != nil {
		ui.Fail("%v", err)
		ui.Info("without the service: fastlane node run")
		os.Exit(1)
	}
	ui.OK("fastlane-node.service runs (journalctl -u fastlane-node -f)")
}

func putNodeUnit(cfg string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if p, err := filepath.Abs(cfg); err == nil {
		cfg = p
	}
	if err := fsafe.Write(nodeUnitPath, []byte(nodeUnit(exe, cfg)), 0o644); err != nil {
		return err
	}
	for _, a := range [][]string{{"daemon-reload"}, {"enable", "fastlane-node"}, {"restart", "fastlane-node"}} {
		if err := systemctl(a...); err != nil {
			return err
		}
	}
	return nil
}

// dropNode removes the agent and what it knows.
func dropNode() error {
	if _, err := os.Stat(nodeUnitPath); err == nil {
		if err := systemctl("disable", "--now", "fastlane-node"); err != nil {
			return err
		}
		if err := os.Remove(nodeUnitPath); err != nil {
			return err
		}
		systemctl("daemon-reload")
	}
	for _, p := range []string{nodePath, nodePath + ".lock", nodeMemory, nodeMemory + ".run"} {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func nodeStatus() {
	id, err := node.Load(nodePath)
	if os.IsNotExist(err) {
		ui.Info("this server belongs to no panel")
		os.Exit(1)
	}
	if err != nil {
		die("%v", err)
	}
	ui.Info("name %s, panel at %s", id.Name, strings.Join(id.Addrs, ", "))
	printAllow(id.Allow)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	addr, err := node.Ping(ctx, id)
	switch {
	case errors.As(err, &node.Refused{}):
		die("%s answers, but this server is not known there any more; join again with a new token", addr)
	case err != nil:
		die("the panel does not answer (the tunnels work on without it): %v", err)
	}
	ui.OK("the panel answers at %s", addr)
	if exec.Command("systemctl", "is-active", "-q", "fastlane-node").Run() != nil {
		die("but the agent does not run: systemctl status fastlane-node")
	}
}

func nodeRun(cfg string) {
	if _, err := node.Load(nodePath); err != nil {
		die("%v", noNode(err))
	}
	if err := os.MkdirAll(filepath.Dir(nodeMemory), 0o755); err != nil {
		die("%v", err)
	}
	one, err := os.OpenFile(nodeMemory+".run", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		die("%v", err)
	}
	defer one.Close()
	if syscall.Flock(int(one.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		die("another agent runs already")
	}
	config.Load(cfg) // so that its secrets are kept out of the log
	ctx, stop := sigctx()
	defer stop()
	n := &nodeOps{cfg: cfg, sock: nodeSock}
	a := &node.Agent{Path: nodePath, Memory: nodeMemory, Version: version, Status: n.status, Do: n.do, Stale: replaced(),
		Logf: func(f string, a ...any) { log.Print(config.Redact(fmt.Sprintf(f, a...))) }}
	switch err := a.Run(ctx); {
	case errors.Is(err, node.ErrLeft):
		log.Print(err)
		if err := dropNodeLate(); err != nil {
			log.Print(err)
		}
	case err != nil && !errors.Is(err, node.ErrStale):
		die("%v", err)
	case err != nil:
		log.Print(err)
	}
}

// dropNodeLate removes the unit from inside of it, so it does not wait for its
// own end. The condition of the unit keeps it from starting once more.
func dropNodeLate() error {
	if _, err := os.Stat(nodeUnitPath); err != nil {
		return nil
	}
	return systemctl("disable", "fastlane-node")
}

// replaced says whether the file of this program is another one now.
func replaced() func() bool {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	first, err := os.Stat(exe)
	if err != nil {
		return nil
	}
	return func() bool {
		now, err := os.Stat(exe)
		return err == nil && !os.SameFile(first, now)
	}
}
