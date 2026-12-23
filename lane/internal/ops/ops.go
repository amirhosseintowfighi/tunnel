// Package ops wraps the handful of ip/nft/ping/sysctl calls FastLane needs.
package ops

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

func Run(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s %s: %v: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// SetupTun addresses and raises a TUN device.
func SetupTun(dev, cidr string, mtu int) error {
	_, _ = Run("ip", "addr", "flush", "dev", dev)
	if _, err := Run("ip", "addr", "add", cidr, "dev", dev); err != nil {
		return err
	}
	_, err := Run("ip", "link", "set", dev, "mtu", strconv.Itoa(mtu), "up")
	return err
}

func Sysctl(k, v string) error { _, err := Run("sysctl", "-qw", k+"="+v); return err }

// PolicyRoute makes traffic matching sel (from/to CIDR) use table T, whose
// default route points at dev.
func PolicyRoute(table int, dev string, froms, tos []string) error {
	t := strconv.Itoa(table)
	if _, err := Run("ip", "route", "replace", "default", "dev", dev, "table", t); err != nil {
		return err
	}
	// If the carrier's device goes away, its route goes with it. Without this
	// the traffic would leave directly, from this server's own address.
	_, _ = Run("ip", "route", "replace", "unreachable", "default", "metric", "4000000", "table", t)
	for i, sel := range append(prefix("from", froms), prefix("to", tos)...) {
		// On a carrier switch the rules are already there: only the route
		// above changes, so no packet slips past the tunnel meanwhile.
		args := append([]string{"rule", "add", "pref", strconv.Itoa(rulePref(table, i))}, strings.Fields(sel)...)
		if out, err := Run("ip", append(args, "lookup", t)...); err != nil && !strings.Contains(out, "File exists") {
			return err
		}
	}
	return nil
}

// rulePref gives every table (100 + exit number, up to 199) a block of 100
// rule priorities of its own, all before the main table's 32766.
func rulePref(table, i int) int { return 10000 + (table-100)*100 + min(i, 99) }

func prefix(p string, v []string) []string {
	var o []string
	for _, x := range v {
		o = append(o, p+" "+x)
	}
	return o
}

func ClearPolicy(table int) {
	t := strconv.Itoa(table)
	for i := 0; i < 1000; i++ {
		if _, err := Run("ip", "rule", "del", "lookup", t); err != nil {
			break
		}
	}
	_, _ = Run("ip", "route", "flush", "table", t)
}

// Masquerade installs a nat rule: packets leaving via an interface matching
// oif (nft wildcard like "fl*") or from saddr get masqueraded.
func Masquerade(name, saddr, oifExpr string) error {
	_, _ = Run("nft", "delete", "table", "ip", name)
	rule := fmt.Sprintf("table ip %s {\n chain post { type nat hook postrouting priority 100; policy accept;\n %s\n }\n}\n", name, oifExpr)
	_ = saddr
	cmd := exec.Command("nft", "-f", "-")
	cmd.Stdin = strings.NewReader(rule)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("nft: %v: %s", err, out)
	}
	return nil
}

func DefaultIface() string {
	out, _ := Run("ip", "-4", "route", "show", "default")
	f := strings.Fields(out)
	for i, w := range f {
		if w == "dev" && i+1 < len(f) {
			return f[i+1]
		}
	}
	return ""
}

type PingResult struct {
	Sent, Recv int
	Loss       float64 // percent
	AvgMs      float64
}

var reLoss = regexp.MustCompile(`(\d+) packets transmitted, (\d+) (?:packets )?received`)
var reRTT = regexp.MustCompile(`= [\d.]+/([\d.]+)/`)

// Ping sends n echo requests out of dev to dst.
func Ping(dev, dst string, n int) PingResult {
	out, _ := Run("ping", "-n", "-c", strconv.Itoa(n), "-i", "0.25", "-W", "2", "-I", dev, dst)
	var r PingResult
	if m := reLoss.FindStringSubmatch(out); m != nil {
		r.Sent, _ = strconv.Atoi(m[1])
		r.Recv, _ = strconv.Atoi(m[2])
	}
	if r.Sent > 0 {
		r.Loss = 100 * float64(r.Sent-r.Recv) / float64(r.Sent)
	} else {
		r.Loss = 100
	}
	if m := reRTT.FindStringSubmatch(out); m != nil {
		r.AvgMs, _ = strconv.ParseFloat(m[1], 64)
	}
	return r
}

func IsRoot() bool { return os.Geteuid() == 0 }
