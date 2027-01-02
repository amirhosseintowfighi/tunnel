package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"lane/internal/config"
	"lane/internal/dnsfo"
	"lane/internal/panel"
	"lane/internal/safehttp"
	"lane/internal/ui"
)

// askDNS asks for one record; everything else is in the panel. It returns nil if
// nothing came of it.
func askDNS(host string) *config.DNSPlan {
	p := config.DNSProvider{Name: "cloudflare", Kind: "cloudflare"}
	if ui.Choose("Where is the DNS of the domain?", []string{"Cloudflare", "ArvanCloud"}, 0) == 1 {
		p = config.DNSProvider{Name: "arvancloud", Kind: "arvancloud"}
		ui.Info("create an API key for a machine user that may change the DNS of this domain only (panel.arvancloud.ir)")
	} else {
		ui.Info("create an API token scoped to Zone.DNS:Edit for just this zone (dash.cloudflare.com > My Profile > API Tokens)")
	}
	p.Token = ui.AskSecret("API token")
	r := config.DNSRecord{Provider: p.Name}
	r.Zone = ui.Ask("Zone (the domain in that account, e.g. example.com)", "")
	r.Name = ui.Ask("Record to steer (the full name users connect to, e.g. tunnel.example.com)", "")
	for _, ip := range splitList(ui.Ask("Candidate server IPs, highest priority first, comma separated (IPv6 ones get an AAAA record)", host)) {
		r.Targets = append(r.Targets, config.DNSTarget{IP: ip})
	}
	r.Check.Port = ui.AskInt("TCP port to health-check on each server", 443, 1, 65535)
	plan := &config.DNSPlan{Providers: []config.DNSProvider{p}, Records: []config.DNSRecord{r}}
	if err := plan.Check(); err != nil {
		ui.Warn("%v; nothing was saved for the DNS, set it up in the panel", err)
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := func(bool) *http.Client {
		return &http.Client{Timeout: 15 * time.Second, CheckRedirect: safehttp.Redirects(0)}
	}
	x, err := dnsfo.Open(plan.Providers[0], dnsfo.Clients{Account: client})
	if err == nil {
		err = x.Check(ctx, plan.Records[0].Zone)
	}
	if err != nil {
		ui.Warn("%s", strings.ReplaceAll(err.Error(), p.Token, "***"))
		if !ui.Confirm("Save it anyway?", true) {
			return nil
		}
	} else {
		ui.OK("the token works; zone %s found", plan.Records[0].Zone)
	}
	return plan
}

// cmdDNS shows the records of the DNS failover and what changed.
func cmdDNS(args []string) {
	fs := flag.NewFlagSet("dns", flag.ExitOnError)
	n := fs.Int("n", 10, "lines of history")
	fs.Parse(args)
	l, hist, err := dnsfo.Peek(filepath.Join(panel.DataDir, panel.DNSState))
	if err != nil {
		die("%v", err)
	}
	if len(l) == 0 {
		fmt.Println("no DNS record is looked after here (panel: DNS)")
		return
	}
	for _, s := range l {
		holds := strings.Join(s.Holds, ", ")
		if holds == "" {
			holds = "not known yet"
		}
		if s.Hold != "" {
			holds += " (chosen by hand)"
		}
		fmt.Printf("%s%s%s  %s  %s\n", ui.Bold, s.Key, ui.Reset, s.Type, holds)
		for _, t := range s.Targets {
			word := "not checked yet"
			if t.Known {
				word = map[bool]string{true: "up", false: "DOWN"}[t.Up] + " since " + t.Since.Local().Format("2006-01-02 15:04")
			}
			fmt.Printf("    %-40s %s\n", t.IP, word)
		}
	}
	for i, c := range hist {
		if i == 0 {
			fmt.Println("\nhistory:")
		}
		if i >= *n {
			break
		}
		fmt.Printf("  %s  %s %s  %s -> %s  %s", c.At.Local().Format("2006-01-02 15:04:05"), c.Name, c.Type, strings.Join(c.From, " "), strings.Join(c.To, " "), c.Why)
		if c.By != "" {
			fmt.Printf(" (%s)", c.By)
		}
		if c.Err != "" {
			fmt.Printf("  FAILED: %s", c.Err)
		}
		fmt.Println()
	}
}
