package main

import (
	"context"
	"fmt"
	"runtime"
	"slices"

	"lane/internal/addon"
	"lane/internal/ops"
	"lane/internal/ui"
)

// cmdAddon manages the programs behind the xray, frp and backhaul carriers.
func cmdAddon(args []string) {
	var names []string
	for n := range addon.Catalog {
		names = append(names, n)
	}
	slices.Sort(names)
	cmd := "list"
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	if cmd != "list" && !ops.IsRoot() {
		die("run as root")
	}
	switch cmd {
	case "list":
		for _, n := range names {
			p := addon.Catalog[n]
			fmt.Printf("%-9s %s\n  %s\n  sha256 %s\n", n, p.Version, p.URL[runtime.GOARCH], p.Sum[runtime.GOARCH])
		}
	case "fetch":
		if len(args) == 0 {
			args = names
		}
		for _, n := range args {
			p, err := addon.Ensure(context.Background(), n, nil)
			if err != nil {
				die("%v", err)
			}
			ui.OK("%s: %s", n, p)
		}
	case "install":
		if len(args) == 0 {
			die("usage: fastlane addon install FILE...")
		}
		for _, f := range args {
			got, err := addon.InstallFile(f)
			if err != nil {
				die("%v", err)
			}
			ui.OK("installed %v from %s", got, f)
		}
	default:
		die("usage: fastlane addon list | fetch [NAME...] | install FILE...")
	}
}
