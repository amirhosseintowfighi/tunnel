package main

import (
	"flag"
	"os"
	"time"

	"lane/internal/config"
	"lane/internal/ops"
	"lane/internal/panel"
	"lane/internal/ui"
)

// cmdTerminal allows or forbids the panel's web terminal. Only this command
// can allow it: taking over the panel must not be enough to get a root shell.
func cmdTerminal(args []string) {
	cmd := "status"
	if len(args) > 0 && args[0][:min(1, len(args[0]))] != "-" {
		cmd, args = args[0], args[1:]
	}
	fs := flag.NewFlagSet("terminal", flag.ExitOnError)
	cp := fs.String("c", defaultConfig, "config file")
	d := fs.Duration("for", 24*time.Hour, "how long it stays on (0 = until it is turned off)")
	fs.Parse(args)
	if !ops.IsRoot() {
		die("run as root")
	}
	f, err := config.Load(*cp)
	if err != nil {
		die("%v", err)
	}
	if f.Client == nil || f.Client.Panel == nil {
		die("the web terminal is part of the panel, which runs on the entry server")
	}
	switch cmd {
	case "on":
		if *d < 0 {
			die("-for cannot be negative")
		}
		if err := panel.AllowTerminal(*cp, *d); err != nil {
			die("%v", err)
		}
		ui.Warn("whoever signs in to the panel as an admin with two-step sign-in now gets a root shell")
	case "off":
		if err := panel.ForbidTerminal(*cp); err != nil {
			die("%v", err)
		}
	case "status":
	default:
		die("usage: fastlane terminal on [-for 24h] | off | status")
	}
	on, until := panel.TerminalAllowed(*cp)
	switch {
	case !on:
		ui.OK("the web terminal is off")
	case until == 0:
		ui.OK("the web terminal is on until: fastlane terminal off")
	default:
		ui.OK("the web terminal is on until %s", time.Unix(until, 0).Format("2006-01-02 15:04"))
	}
	if cmd == "status" && !on {
		os.Exit(1)
	}
}
