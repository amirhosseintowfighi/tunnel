package main

import (
	"cmp"
	"flag"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"

	"lane/internal/config"
	"lane/internal/ops"
	"lane/internal/ui"
)

// askRisky shows the warning of every kind of risky carrier in list and returns
// the names of those the administrator accepts.
func askRisky(list []config.Carrier) []string {
	var ok []string
	for _, r := range []string{config.RiskPlain, config.RiskRaw, config.RiskSpoof} {
		var names []string
		for _, c := range list {
			if c.Risk() == r {
				names = append(names, c.Name)
			}
		}
		if len(names) == 0 {
			continue
		}
		fmt.Println()
		ui.Warn("%s%s%s", ui.Bold, strings.Join(names, ", "), ui.Reset)
		ui.Warn("%s", config.RiskText(r, "en"))
		ui.Warn("%s", config.RiskText(r, "fa"))
		if ui.Confirm("I read this and accept it: use "+strings.Join(names, ", ")+"?", false) {
			ok = append(ok, names...)
		}
	}
	return ok
}

// cmdCarriers lists the carriers and approves, revokes or seals them.
func cmdCarriers(args []string) {
	cmd := "list"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	var names []string
	for len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		names, args = append(names, args[0]), args[1:]
	}
	fs := flag.NewFlagSet("carriers", flag.ExitOnError)
	cp := fs.String("c", defaultConfig, "config file")
	only := fs.String("exit", "", "(entry) only this exit")
	fs.Parse(args)
	f, err := config.Load(*cp)
	if err != nil {
		die("%v", err)
	}
	if cmd == "way" {
		cmdWay(f, *cp, *only, names)
		return
	}
	// one group on an exit, one per exit on an entry
	type group struct {
		title string
		cs    []*config.Carrier
		ap    *config.Approvals
		ways  map[string]config.Way
	}
	var groups []group
	if f.Server != nil {
		g := group{title: "this exit", ap: &f.Server.Approved, ways: f.Server.Ways}
		for i := range f.Server.Carriers {
			g.cs = append(g.cs, &f.Server.Carriers[i].Carrier)
		}
		groups = append(groups, g)
	}
	if f.Client != nil {
		for i := range f.Client.Exits {
			e := &f.Client.Exits[i]
			if *only != "" && *only != e.Name {
				continue
			}
			g := group{title: "exit " + e.Name, ap: &e.Approved, ways: e.Ways}
			for j := range e.Carriers {
				g.cs = append(g.cs, &e.Carriers[j])
			}
			groups = append(groups, g)
		}
	}
	if len(groups) == 0 {
		die("nothing found in %s", *cp)
	}
	if cmd == "list" {
		for _, g := range groups {
			ways := g.ways
			fmt.Printf("\n%s%s%s\n", ui.Bold, g.title, ui.Reset)
			rows := [][]string{{"carrier", "risk", "state"}}
			for _, c := range g.cs {
				state := ui.Green + "allowed" + ui.Reset
				switch {
				case c.Off:
					state = "turned off from the entry's panel"
				case c.IsLink():
					state = "a link: it only carries engines"
				case ways[c.Name].Over != "":
					w := ways[c.Name]
					state += " - over " + w.Over + " (" + cmp.Or(w.Path, "auto") + ")"
				case c.Risk() == "":
				case !g.ap.Allow(*c):
					state = ui.Red + "off: needs approval" + ui.Reset
				case g.ap.Unconfirmed(*c):
					state = ui.Yel + "runs because it did before; please confirm" + ui.Reset
				default:
					a := (*g.ap)[c.Name]
					state = fmt.Sprintf("approved %s (%s)", time.Unix(a.At, 0).Format("2006-01-02"), a.By)
				}
				rows = append(rows, []string{c.Name, map[string]string{"": "-", config.RiskPlain: "not encrypted", config.RiskRaw: "hand-made packets", config.RiskSpoof: "forged source"}[c.Risk()], state})
			}
			ui.Table(rows)
		}
		fmt.Println()
		return
	}
	if len(names) == 0 {
		die("usage: fastlane carriers [approve|revoke|seal NAME...] [-exit NAME] [-c config]")
	}
	found, changed := map[string]bool{}, false
	var ask []config.Carrier
	for _, g := range groups {
		for _, c := range g.cs {
			if !slices.Contains(names, c.Name) {
				continue
			}
			found[c.Name] = true
			switch cmd {
			case "approve":
				if c.Risk() != "" && !slices.ContainsFunc(ask, func(x config.Carrier) bool { return x.Name == c.Name && x.Risk() == c.Risk() }) {
					ask = append(ask, *c)
				}
			case "revoke":
				*g.ap, changed = g.ap.Set(*c, false, ""), true
			case "seal":
				if c.Proto != "frp" && c.Proto != "backhaul" {
					die("%s: only frp and backhaul carriers are sealed", c.Name)
				}
				c.Sealed, c.Wrapped, changed = true, c.Proto == "backhaul", true
			default:
				die("unknown command %q: approve, revoke or seal", cmd)
			}
		}
	}
	for _, n := range names {
		if !found[n] {
			die("no carrier %q", n)
		}
	}
	if cmd == "approve" {
		if len(ask) == 0 {
			ui.OK("nothing to approve: %s carries no such risk", strings.Join(names, ", "))
			return
		}
		ok := askRisky(ask)
		for _, g := range groups {
			for _, c := range g.cs {
				if slices.Contains(ok, c.Name) {
					*g.ap, changed = g.ap.Set(*c, true, "command"), true
				}
			}
		}
	}
	if !changed {
		ui.Info("nothing changed")
		return
	}
	if err := f.Save(*cp); err != nil {
		die("%v", err)
	}
	ui.OK("saved")
	if cmd == "seal" {
		ui.Warn("run the same command on the other server: both ends must agree")
	}
	applyConfig(f, *cp)
}

// applyConfig makes a running service use the config that was just written.
func applyConfig(f *config.File, path string) {
	how := "restart"
	if f.Role == "exit" {
		how = "reload"
	}
	apply(how, path)
}

func apply(how, path string) {
	if path != defaultConfig || !ops.IsRoot() || exec.Command("systemctl", "is-active", "-q", "fastlane").Run() != nil {
		ui.Info("to use it: systemctl %s fastlane", how)
		return
	}
	if out, err := exec.Command("systemctl", how, "fastlane").CombinedOutput(); err != nil {
		ui.Warn("systemctl %s fastlane: %v %s", how, err, strings.TrimSpace(string(out)))
		return
	}
	ui.OK("service: %s done", how)
}

// warnRisky says at every start which carriers run without a decision.
func warnRisky(f *config.File, logf func(string, ...any)) {
	say := func(where string, a config.Approvals, c config.Carrier) {
		if a.Unconfirmed(c) {
			logf("WARNING: %s/%s: %s Confirm or turn it off: fastlane carriers", where, c.Name, config.RiskText(c.Risk(), "en"))
		}
	}
	if f.Server != nil {
		for _, c := range f.Server.Carriers {
			say("exit", f.Server.Approved, c.Carrier)
		}
	}
	if f.Client != nil {
		for _, e := range f.Client.Exits {
			for _, c := range e.Carriers {
				say(e.Name, e.Approved, c)
			}
		}
	}
}
