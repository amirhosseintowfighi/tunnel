package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"lane/internal/sniscan"
	"lane/internal/ui"
)

// a small built-in list of hosts that are usually good Reality disguises:
// large foreign CDNs and static endpoints with TLS 1.3 + h2.
var defaultSNIs = []string{
	"www.microsoft.com", "dl.google.com", "www.apple.com", "www.cloudflare.com",
	"www.amazon.com", "aws.amazon.com", "www.bing.com", "www.wikipedia.org",
	"fonts.gstatic.com", "www.samsung.com", "www.nvidia.com", "www.intel.com",
	"download.docker.com", "registry.npmjs.org", "www.gstatic.com", "cdn.jsdelivr.net",
}

// cmdSNIScan tests candidate hostnames for use as the xray carrier's Reality
// disguise SNI and prints the ones that qualify.
func cmdSNIScan(args []string) {
	fs := flag.NewFlagSet("sni-scan", flag.ExitOnError)
	file := fs.String("f", "", "file of candidate hosts, one per line (# comments allowed)")
	timeout := fs.Duration("timeout", 6*time.Second, "per-host timeout")
	parallel := fs.Int("p", 16, "hosts to probe at once")
	okOnly := fs.Bool("ok", false, "print only suitable hosts (one per line, for scripting)")
	fs.Parse(args)

	hosts := append([]string(nil), fs.Args()...)
	if *file != "" {
		fromFile, err := readHostFile(*file)
		if err != nil {
			die("%v", err)
		}
		hosts = append(hosts, fromFile...)
	}
	if len(hosts) == 0 {
		hosts = defaultSNIs
		if !*okOnly {
			ui.Info("no hosts given; scanning the built-in candidate list")
		}
	}

	ctx, cancel := sigctx()
	defer cancel()
	res := sniscan.Scan(ctx, hosts, *timeout, *parallel)

	if *okOnly {
		for _, r := range res {
			if r.OK {
				fmt.Println(r.Host)
			}
		}
		return
	}

	fmt.Printf("\n%-26s %-16s %-6s %s\n", "host", "ip", "rtt", "verdict")
	good := 0
	for _, r := range res {
		if r.OK {
			good++
			fmt.Printf("%-26s %-16s %-6s OK  TLS1.3 h2  %s  exp %s\n",
				r.Host, r.IP, r.RTT.Round(time.Millisecond), r.Issuer, r.Expiry.Format("2006-01"))
		} else {
			fmt.Printf("%-26s %-16s %-6s --  %s\n",
				r.Host, r.IP, r.RTT.Round(time.Millisecond), r.Reason)
		}
	}
	ui.Info("%d of %d hosts are suitable Reality SNIs", good, len(res))
	if good > 0 {
		ui.Info("pick one that is reachable from Iran and unrelated to you, then set it as the xray carrier's disguise site")
	}
}

func readHostFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if line == "" {
			continue
		}
		// accept "https://host/..." and "host:443" too
		line = strings.TrimPrefix(line, "https://")
		line = strings.TrimPrefix(line, "http://")
		if i := strings.IndexAny(line, "/:"); i >= 0 {
			line = line[:i]
		}
		out = append(out, line)
	}
	return out, sc.Err()
}
