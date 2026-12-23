package raw

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"

	"golang.org/x/sys/unix"
)

var tableSeq atomic.Uint32

// Prepare applies the host settings a raw carrier needs and returns an undo
// function. It is best-effort: a missing nft or sysctl is not fatal, because
// some of the protections only reduce noise.
//
//   - raw-TCP: the kernel owns no socket for the captured flow, so it answers
//     the peer's segments with RST; an nft rule drops those (and only those:
//     the server's other TCP services still reset normally).
//   - spoof: inbound packets carry a forged source, so reverse-path filtering
//     is turned off, and the kernel's ICMP "port unreachable" to the forged
//     source is dropped.
//
// Every carrier has its own table, so stopping one leaves the others alone.
func Prepare(cfg Config) func() {
	table := tableName(cfg)
	exec.Command("nft", "delete", "table", "ip", table).Run()
	cmd := exec.Command("nft", "-f", "-")
	cmd.Stdin = strings.NewReader(ruleset(table, cfg))
	cmd.Run()
	if cfg.Mode != TCP {
		// accept inbound packets whose source is forged
		for _, k := range rpFilters() {
			os.WriteFile(k, []byte("0"), 0o644)
		}
	}
	return func() { exec.Command("nft", "delete", "table", "ip", table).Run() }
}

func tableName(cfg Config) string {
	// the pid and a counter keep a restarted carrier apart from the run it replaces
	return fmt.Sprintf("fastlane_raw_%d_%d", os.Getpid(), tableSeq.Add(1))
}

func ruleset(table string, cfg Config) string {
	lport, pport := strconv.Itoa(int(cfg.LocalPort)), strconv.Itoa(int(cfg.PeerPort))
	var rule string
	switch cfg.Mode {
	case TCP:
		rule = fmt.Sprintf("ip daddr %s tcp sport %s tcp dport %s tcp flags & rst == rst drop", cfg.PeerReal, lport, pport)
	default:
		rule = fmt.Sprintf("ip daddr %s icmp type destination-unreachable drop", cfg.PeerSpoof)
	}
	return fmt.Sprintf("table ip %s {\n chain out { type filter hook output priority -5; policy accept;\n %s\n }\n}\n", table, rule)
}

// Cleanup removes the tables of runs that ended without undoing them.
func Cleanup() {
	out, err := exec.Command("nft", "list", "tables", "ip").Output()
	if err != nil {
		return
	}
	for _, l := range strings.Split(string(out), "\n") {
		f := strings.Fields(l)
		if len(f) != 3 || !strings.HasPrefix(f[2], "fastlane_raw") {
			continue
		}
		if p := strings.Split(f[2], "_"); len(p) == 4 {
			if pid, err := strconv.Atoi(p[2]); err == nil && unix.Kill(pid, 0) == nil && pid != os.Getpid() {
				continue // another FastLane is running with it
			}
		}
		exec.Command("nft", "delete", "table", "ip", f[2]).Run()
	}
}

// rpFilters lists the reverse-path filter switch of every interface. The files
// are written directly because an interface name may contain a dot, which the
// sysctl command would take for a separator.
func rpFilters() []string {
	const base = "/proc/sys/net/ipv4/conf"
	var keys []string
	ents, _ := os.ReadDir(base)
	for _, e := range ents {
		keys = append(keys, base+"/"+e.Name()+"/rp_filter")
	}
	return keys
}
