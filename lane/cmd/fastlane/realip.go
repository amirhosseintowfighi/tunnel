package main

import (
	"flag"
	"fmt"
	"strings"

	"lane/internal/config"
	"lane/internal/ui"
)

const realIPText = `The entry may then send connections with the client's own address to the services on this
exit. They see who connects, and so do their logs and limits. But you trust the entry for it:
it could claim any public address. Do not allow it if somebody else runs the entry and a
service here gives an address special rights. Private addresses and this server's own are
always refused, and only services on this server are reached this way.`

const manageText = `The entry may then add, change and remove the tunnels of this exit from its panel. It can only
choose from FastLane's own kinds of tunnel: it gets no shell and writes no files. Each change is
tried first and taken back by itself if the entry does not confirm it. But whoever controls the
entry can then open ports for FastLane here and turn on tunnels that need an approval. Do not
allow it if somebody else runs the entry.`

// cmdRealIP shows or sets whether this exit takes the clients' own addresses.
func cmdRealIP(args []string) {
	exitSwitch("real-ip", "clients' own addresses", realIPText, "now choose it for a port in the entry's panel (Ports, Edit)",
		func(s *config.Server) *bool { return &s.RealIP }, args)
}

// cmdManage shows or sets whether the entry may change this exit's carriers.
func cmdManage(args []string) {
	exitSwitch("manage", "changes of the tunnels from the entry's panel", manageText, "now open the exit in the entry's panel (Exits, Manage)",
		func(s *config.Server) *bool { return &s.Manage }, args)
}

// exitSwitch is a command for something that an exit has to allow.
func exitSwitch(name, what, text, next string, field func(*config.Server) *bool, args []string) {
	want := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		want, args = args[0], args[1:]
	}
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	cp := fs.String("c", defaultConfig, "config file")
	yes := fs.Bool("y", false, "do not ask")
	fs.Parse(args)
	f, err := config.Load(*cp)
	if err != nil {
		die("%v", err)
	}
	if f.Server == nil {
		die("run this on the exit: there you decide it. The entry uses it from its panel")
	}
	v := field(f.Server)
	switch want {
	case "":
		fmt.Printf("%s: %s\n", what, map[bool]string{true: "allowed", false: "off"}[*v])
		return
	case "on", "off":
	default:
		die("usage: fastlane %s [on|off] [-y] [-c config]", name)
	}
	on := want == "on"
	if on == *v {
		ui.Info("it is %s already", want)
		return
	}
	if on && !*yes {
		ui.Warn("%s", text)
		if !ui.Confirm("Allow it?", false) {
			return
		}
	}
	*v = on
	if err := f.Save(*cp); err != nil {
		die("%v", err)
	}
	ui.OK("saved: %s", want)
	if on {
		ui.Info("%s", next)
	}
	applyConfig(f, *cp)
}
