// Package steady keeps open connections alive when the traffic moves to another
// carrier. Every carrier has addresses of its own, and a connection that is
// translated to one of them ends with it. So each side gets one more address
// that belongs to no carrier: the entry hides its clients behind its own, and
// sends what is for the exit itself to the exit's. When the carrier changes, the
// entry changes its route and asks the exit, with a signed request through the
// new carrier, to send the answers there.
package steady

import (
	"fmt"
	"hash/fnv"
	"net/netip"
	"os/exec"
	"strings"

	"lane/internal/config"
)

// Op is the name of the request.
const Op = "steady"

// Answer is what the exit says: the two addresses, "" = it has none to give.
type Answer struct {
	Entry string `json:"entry,omitempty"`
	Exit  string `json:"exit,omitempty"`
}

// The last 32 addresses of the exit's /24. Carriers get theirs from the start.
const (
	first   = 224
	exitEnd = 254
	spare   = exitEnd - first - 1 // entries that can have one
)

const (
	proto = "77"          // marks our routes, so that they can be found again
	label = "lo:fastlane" // and our address
)

func addr(index, last int) string { return fmt.Sprintf("10.77.%d.%d", index, last) }

// Addrs gives the exit's address and those of its entries, by their pins. An
// entry keeps its address when others come and go, but for rare collisions.
func Addrs(s config.Server) (exit string, entries map[string]string) {
	entries = map[string]string{}
	last := netip.MustParsePrefix(addr(s.Index, first) + "/27")
	for _, c := range s.Carriers {
		if p, err := netip.ParsePrefix(c.Subnet); err == nil && p.Overlaps(last) {
			return "", entries // more than 56 carriers
		}
	}
	taken := map[int]bool{}
	for _, c := range s.Clients {
		if c.CertPin == "" || len(taken) == spare || entries[c.CertPin] != "" {
			continue
		}
		h := fnv.New32a()
		h.Write([]byte(c.CertPin))
		n := int(h.Sum32() % spare)
		for taken[n] {
			n = (n + 1) % spare
		}
		taken[n] = true
		entries[c.CertPin] = addr(s.Index, first+1+n)
	}
	return addr(s.Index, exitEnd), entries
}

// Valid says whether an answer holds addresses that this exit may give.
func (a Answer) Valid(index int) bool {
	last := netip.MustParsePrefix(addr(index, first) + "/27")
	for _, s := range []string{a.Entry, a.Exit} {
		if p, err := netip.ParseAddr(s); err != nil || !last.Contains(p) {
			return false
		}
	}
	return a.Entry != a.Exit
}

// Runner runs a command; replaced in tests.
type Runner func(stdin, name string, arg ...string) error

func command(stdin, name string, arg ...string) error {
	c := exec.Command(name, arg...)
	c.Stdin = strings.NewReader(stdin)
	if out, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %v: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// route sends what is for to into dev. While dev is away it is dropped: it must
// not leave by the default route, and an error would end the connections.
func route(run Runner, to, dev, via, src string) error {
	run("", "ip", "-4", "route", "replace", "blackhole", to+"/32", "metric", "4000000", "proto", proto)
	arg := []string{"-4", "route", "replace", to + "/32", "via", via, "dev", dev, "onlink", "proto", proto}
	if src != "" {
		arg = append(arg, "src", src)
	}
	return run("", "ip", arg...)
}

func unroute(run Runner, to string) {
	for range 2 { // the route and the one behind it
		run("", "ip", "-4", "route", "del", to+"/32", "proto", proto)
	}
}

// Cleanup removes what a run that was killed left behind.
func Cleanup() { cleanup(command) }

func cleanup(run Runner) {
	run("", "ip", "-4", "route", "flush", "proto", proto)
	run("", "ip", "-4", "addr", "flush", "dev", "lo", "label", label)
	run("", "nft", "delete", "table", "ip", Table)
}
