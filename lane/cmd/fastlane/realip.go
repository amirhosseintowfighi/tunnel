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

// cmdRealIP shows or sets whether this exit takes the clients' own addresses.
func cmdRealIP(args []string) {
	want := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		want, args = args[0], args[1:]
	}
	fs := flag.NewFlagSet("real-ip", flag.ExitOnError)
	cp := fs.String("c", defaultConfig, "config file")
	yes := fs.Bool("y", false, "do not ask")
	fs.Parse(args)
	f, err := config.Load(*cp)
	if err != nil {
		die("%v", err)
	}
	if f.Server == nil {
		die("run this on the exit: there you decide it. On the entry, choose it for each port in the panel")
	}
	switch want {
	case "":
		fmt.Printf("clients' own addresses: %s\n", map[bool]string{true: "allowed", false: "off"}[f.Server.RealIP])
		return
	case "on", "off":
	default:
		die("usage: fastlane real-ip [on|off] [-y] [-c config]")
	}
	on := want == "on"
	if on == f.Server.RealIP {
		ui.Info("it is %s already", want)
		return
	}
	if on && !*yes {
		ui.Warn("%s", realIPText)
		if !ui.Confirm("Allow it?", false) {
			return
		}
	}
	f.Server.RealIP = on
	if err := f.Save(*cp); err != nil {
		die("%v", err)
	}
	ui.OK("saved: %s", want)
	if on {
		ui.Info("now choose it for a port in the entry's panel (Ports, Edit)")
	}
	applyConfig(f, *cp)
}
