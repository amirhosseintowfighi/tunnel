package raw

import (
	"fmt"
	"net/netip"
	"os/exec"
	"strings"
)

// Prepare applies the host settings a raw carrier needs and returns an undo
// function. It is best-effort: a missing nft or sysctl is not fatal, because
// some of the protections only reduce noise.
//
//   - raw-TCP: the kernel owns no socket for the captured flow, so it answers
//     the peer's segments with RST; an nft rule drops outbound RST to the peer.
//   - spoof: inbound packets carry a forged source, so reverse-path filtering
//     is turned off, and the kernel's ICMP "port unreachable" to the forged
//     source is dropped.
func Prepare(mode Mode, peerReal netip.Addr) func() {
	table := "fastlane_raw"
	run := func(args ...string) { exec.Command("nft", args...).Run() }
	sysctl := func(k, v string) { exec.Command("sysctl", "-qw", k+"="+v).Run() }

	exec.Command("nft", "delete", "table", "ip", table).Run()
	run("add", "table", "ip", table)
	run("add", "chain", "ip", table, "out", "{ type filter hook output priority -5 ; policy accept ; }")

	switch mode {
	case TCP:
		// drop the RST the kernel would send to the peer for our captured flow
		run("add", "rule", "ip", table, "out", "ip", "daddr", peerReal.String(),
			"tcp", "flags", "&", "rst", "==", "rst", "drop")
	case SpoofUDP, SpoofICMP:
		// accept inbound packets whose source is forged
		for _, k := range sysctlKeys() {
			sysctl(k, "0")
		}
		// drop the ICMP unreachable the kernel sends back to the forged source
		run("add", "rule", "ip", table, "out", "ip", "daddr", peerReal.String(),
			"icmp", "type", "destination-unreachable", "drop")
	}
	return func() { exec.Command("nft", "delete", "table", "ip", table).Run() }
}

func sysctlKeys() []string {
	// turn reverse-path filtering off on every interface
	keys := []string{"net.ipv4.conf.all.rp_filter", "net.ipv4.conf.default.rp_filter"}
	out, err := exec.Command("sh", "-c", "ls /proc/sys/net/ipv4/conf").Output()
	if err == nil {
		for _, iface := range strings.Fields(string(out)) {
			keys = append(keys, fmt.Sprintf("net.ipv4.conf.%s.rp_filter", iface))
		}
	}
	return keys
}
