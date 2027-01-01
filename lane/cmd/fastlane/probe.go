package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/ops"
	"lane/internal/sup"
	"lane/internal/ui"
)

type report struct {
	Time    time.Time    `json:"time"`
	ISP     string       `json:"isp,omitempty"`
	Exit    string       `json:"exit"`
	Host    string       `json:"host"`
	Results []sup.CState `json:"results"`
}

// runningExits lists the exits a FastLane on this host is serving right now
// (it rewrites their status files every few seconds).
func runningExits() []sup.State {
	st, _ := sup.ReadStatus(statusDir)
	return slices.DeleteFunc(st, func(s sup.State) bool { return time.Since(s.Updated) > 3*time.Minute })
}

// cmdProbe measures every carrier once. It is what the tester inside Iran runs.
func cmdProbe(args []string) {
	fs, cp := cfgFlag("probe", args)
	inv := fs.String("invite", "", "FL2:... invite (no config needed)")
	isp := fs.String("isp", "", "your ISP / city, for the report")
	out := fs.String("out", "fastlane-report.json", "report file")
	only := fs.String("exit", "", "only this exit (entry config)")
	risky := fs.Bool("allow-risky", false, "also try the carriers that need an approval (asks first)")
	fs.Parse(args)
	if !ops.IsRoot() {
		die("probe needs root (creates TUN devices)")
	}
	var exits []config.Exit
	if *inv != "" {
		e, err := config.DecodeInvite(*inv)
		if err != nil {
			die("%v", err)
		}
		exits = []config.Exit{e}
	} else {
		f, err := config.Load(*cp)
		if err != nil || f.Client == nil {
			die("need --invite or an entry config: %v", err)
		}
		for _, e := range f.Client.Exits {
			if *only == "" || *only == e.Name {
				exits = append(exits, e)
			}
		}
	}
	for i := range exits {
		e := &exits[i]
		var wait []config.Carrier
		for _, c := range e.Carriers {
			if !e.Approved.Allow(c) {
				wait = append(wait, c)
			}
		}
		if *risky {
			ok := askRisky(wait)
			for _, c := range wait {
				if slices.Contains(ok, c.Name) {
					e.Approved = e.Approved.Set(c, true, "probe") // for this run only
				}
			}
		} else if len(wait) > 0 {
			ui.Info("%d carriers of %s need an approval and are left out (see -allow-risky and `fastlane carriers`)", len(wait), e.Name)
		}
	}
	// The running service owns the tunnels: a second set to the same exit would
	// take its interfaces and addresses.
	for _, s := range runningExits() {
		for _, e := range exits {
			if s.Host == e.Host && *inv != "" || s.Exit == e.Name && *inv == "" {
				die("the FastLane service is running with exit %s: its measurements are in the panel and in `fastlane status`.\nTo probe anyway, stop it first: systemctl stop fastlane", s.Exit)
			}
		}
	}
	f, err := config.Load(*cp)
	measure(exits, *isp, *out, err != nil || !f.NoTune)
}

// measure probes the exits, writes the report and returns how many carriers
// are of use (good or weak).
func measure(exits []config.Exit, isp, out string, tune bool) (use int) {
	ctx, stop := sigctx()
	defer stop()
	if tune {
		ops.TuneNetwork() // measure what the service will reach
	}
	quiet := func(string, ...any) {}
	if os.Getenv("FASTLANE_DEBUG") != "" {
		quiet = log.Printf
	}
	for _, e := range exits {
		ui.Banner()
		fmt.Printf("  Probing exit %s%s%s (%s): %d carriers, this takes about %d seconds\n\n", ui.Bold, e.Name, ui.Reset, e.Host, len(e.Carriers), 25+len(e.Carriers)*5)
		rep := report{Time: time.Now(), ISP: isp, Exit: e.Name, Host: e.Host}
		type r struct {
			h  *carrier.Handle
			st sup.CState
		}
		res := make([]r, len(e.Carriers))
		var wg sync.WaitGroup
		fmt.Printf("  %sbringing up %d carriers in parallel…%s\n", ui.Dim, len(e.Carriers), ui.Reset)
		for i, c := range e.Carriers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				res[i].h, res[i].st = sup.Bring(ctx, e, c, quiet)
			}()
		}
		wg.Wait()
		good, weak, cut := 0, 0, 0
		for i, c := range e.Carriers {
			st := sup.Rate(res[i].h, res[i].st)
			if res[i].h != nil && !c.IsLink() { // the engines may need their link until the end
				res[i].h.Stop()
			}
			rep.Results = append(rep.Results, st)
			nums := fmt.Sprintf("rtt %.0f ms  loss %.0f%%  down %.1f Mbit/s  up %.1f Mbit/s", st.RTTms, st.LossPct, st.DownMbps, st.UpMbps)
			switch st.Verdict {
			case sup.Good:
				if c.IsLink() {
					fmt.Printf("  %s✔%s %-14s rtt %.0f ms  loss %.0f%%  - a link for engines\n", ui.Green, ui.Reset, c.Name, st.RTTms, st.LossPct)
					break
				}
				good++
				fmt.Printf("  %s✔%s %-14s %s\n", ui.Green, ui.Reset, c.Name, nums)
			case sup.Weak:
				weak++
				fmt.Printf("  %s!%s %-14s %s  - weak\n", ui.Yel, ui.Reset, c.Name, nums)
			case sup.Cut:
				cut++
				fmt.Printf("  %s✘%s %-14s %s  - connects, but almost no traffic gets through\n", ui.Red, ui.Reset, c.Name, nums)
			default:
				fmt.Printf("  %s✘%s %-14s %s\n", ui.Red, ui.Reset, c.Name, oneLine(st.Note, 160))
			}
		}
		for i, c := range e.Carriers {
			if res[i].h != nil && c.IsLink() {
				res[i].h.Stop()
			}
		}
		fmt.Printf("\n  %d of %d carriers are good", good, len(e.Carriers)-links(e.Carriers))
		if weak > 0 {
			fmt.Printf(", %d weak", weak)
		}
		if cut > 0 {
			fmt.Printf(", %d connect but are cut (a filter on the path, most likely)", cut)
		}
		fmt.Println()
		b, _ := json.MarshalIndent(rep, "", "  ")
		out := out
		if len(exits) > 1 { // one file each: the last one must not replace the others
			ext := filepath.Ext(out)
			out = strings.TrimSuffix(out, ext) + "-" + e.Name + ext
		}
		if err := os.WriteFile(out, b, 0o644); err != nil {
			die("%v", err)
		}
		fmt.Printf("\n  Report written to %s%s%s (contains measurements only, no keys) - please send it back.\n\n", ui.Bold, out, ui.Reset)
		use += good + weak
	}
	return use
}

func links(l []config.Carrier) (n int) {
	for _, c := range l {
		if c.IsLink() {
			n++
		}
	}
	return n
}
