package main

import (
	"bufio"
	"flag"
	"fmt"
	"net/netip"
	"os"
	"strings"
	"time"

	"lane/internal/raw"
	"lane/internal/ui"
)

// cmdSpoofScan finds which forged source addresses a path passes, so an
// operator can set up the spoof carrier. It needs two servers: start `recv` on
// one, then `send` on the other, then swap roles to test the reverse path.
func cmdSpoofScan(args []string) {
	if len(args) == 0 {
		die("usage: fastlane spoof-scan send|recv [flags]")
	}
	mode := raw.SpoofICMP
	protoName := func(s string) {
		switch s {
		case "icmp":
			mode = raw.SpoofICMP
		case "tcp":
			mode = raw.TCP
		case "udp":
			mode = raw.SpoofUDP
		default:
			die("proto must be icmp, tcp or udp")
		}
	}
	switch args[0] {
	case "send":
		fs := flag.NewFlagSet("send", flag.ExitOnError)
		to := fs.String("to", "", "receiver's real IP (the other server)")
		ipsArg := fs.String("ips", "", "candidate source addresses: IP, a.b.c.d-a.b.c.e, CIDR, or a @file of lines")
		proto := fs.String("proto", "icmp", "icmp | tcp | udp")
		port := fs.Int("port", 443, "tcp/udp port")
		tries := fs.Int("tries", 5, "probes per source address")
		fs.Parse(args[1:])
		protoName(*proto)
		if *to == "" || *ipsArg == "" {
			die("spoof-scan send needs -to and -ips")
		}
		dst, err := netip.ParseAddr(*to)
		if err != nil {
			die("bad -to: %v", err)
		}
		srcs, err := loadSources(*ipsArg)
		if err != nil {
			die("%v", err)
		}
		ui.Info("sending %d probes from each of %d source addresses to %s (%s)", *tries, len(srcs), *to, *proto)
		if err := raw.ScanSend(dst, srcs, mode, uint16(*port), *tries, 5*time.Millisecond); err != nil {
			die("send: %v (need root / CAP_NET_RAW, and an egress that allows source spoofing)", err)
		}
		ui.OK("done; read the list on the receiver")
	case "recv":
		fs := flag.NewFlagSet("recv", flag.ExitOnError)
		proto := fs.String("proto", "icmp", "icmp | tcp | udp (match the sender)")
		secs := fs.Int("secs", 30, "how long to listen")
		tries := fs.Int("tries", 5, "probes per source the sender used (for the loss %)")
		fs.Parse(args[1:])
		protoName(*proto)
		ui.Info("listening %ds for spoofed %s probes... start the sender now", *secs, *proto)
		res, err := raw.ScanRecv(mode, time.Duration(*secs)*time.Second, *tries)
		if err != nil {
			die("recv: %v (need root / CAP_NET_RAW)", err)
		}
		if len(res) == 0 {
			ui.Warn("no spoofed probes arrived: this path does not pass forged sources for %s", *proto)
			return
		}
		fmt.Printf("\n%-18s %-8s %s\n", "source address", "arrived", "loss")
		for _, r := range res {
			fmt.Printf("%-18s %-8s %.0f%%\n", r.Source, fmt.Sprintf("%d/%d", r.Got, *tries), r.Loss)
		}
		ui.Info("use a low-loss address here as the OTHER server's spoof source (spoof_exit if you ran recv on the exit)")
	default:
		die("usage: fastlane spoof-scan send|recv [flags]")
	}
}

// loadSources reads an -ips argument: "@path" for a file of lines, else a
// single IP / range / CIDR spec.
func loadSources(arg string) ([]netip.Addr, error) {
	if strings.HasPrefix(arg, "@") {
		f, err := os.Open(arg[1:])
		if err != nil {
			return nil, err
		}
		defer f.Close()
		var out []netip.Addr
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			part, err := raw.ParseIPList(line)
			if err != nil {
				return nil, err
			}
			out = append(out, part...)
		}
		return out, sc.Err()
	}
	return raw.ParseIPList(arg)
}
