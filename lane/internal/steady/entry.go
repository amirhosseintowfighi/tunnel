package steady

import (
	"fmt"
	"slices"
	"strings"

	"lane/internal/realip"
)

// Table is the entry's nftables table.
const Table = "fastlane_steady"

// Peer is what the entry does for one exit.
type Peer struct {
	Index int
	Answer
	Devs []string // its carriers that can carry the address
}

// Render makes the rules that hide the clients behind the entry's address. They
// come before the masquerading, which stays for everything else.
func Render(ps []Peer) string {
	var b strings.Builder
	fmt.Fprintf(&b, "table ip %[1]s {}\ndelete table ip %[1]s\ntable ip %[1]s {\n chain post { type nat hook postrouting priority 99; policy accept;\n", Table)
	for _, p := range ps {
		if len(p.Devs) == 0 {
			continue
		}
		d := slices.Clone(p.Devs)
		slices.Sort(d)
		fmt.Fprintf(&b, "  oifname { \"%s\" } ip saddr != 10.77.%d.0/24 ct mark & 0x%08x != 0x%08x snat to %s\n",
			strings.Join(d, "\", \""), p.Index, uint32(realip.MarkMask), realip.Mark, p.Entry)
	}
	b.WriteString(" }\n}\n")
	return b.String()
}

// Load puts the rules in place, in one step.
func Load(ps []Peer) error { return command(Render(ps), "nft", "-f", "-") }

// Route sends what is for the exit's address through the carrier in use.
func Route(exit, dev, via string) error { return route(command, exit, dev, via, "") }

// Unroute takes that back.
func Unroute(exit string) { unroute(command, exit) }
