package ops

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// TuneNetwork applies kernel settings that matter on long, lossy links such as
// Iran <-> Europe. It only raises limits (never lowers what an admin set) and
// returns what it changed. Settings are not persisted; FastLane applies them
// at every start. Disable with "no_tune": true in the config.
//
//   - BBR congestion control (+ fq pacing): TCP over a lossy path keeps its
//     speed instead of halving on every random loss. Helps web-tls, khaymali
//     and the speed tests.
//   - big socket buffer limits: lets tunnels (also Lightway / khaymali, which
//     set their own buffers) keep enough data in flight at 100+ ms RTT.
//   - more memory for all TCP connections together, so that many busy ones do
//     not hold each other back.
//   - TCP MTU probing: recovers from paths that silently drop large packets.
func TuneNetwork() []string {
	var done []string
	raise := func(k string, want int) {
		if cur, err := readInt(k); err == nil && cur >= want {
			return
		}
		if Sysctl(k, strconv.Itoa(want)) == nil {
			done = append(done, k+"="+strconv.Itoa(want))
		}
	}
	raise("net.core.rmem_max", 16<<20)
	raise("net.core.wmem_max", 16<<20)
	raise("net.core.netdev_max_backlog", 16384)
	tcpBuf := tcpBuffer(memTotal())
	for _, k := range []string{"net.ipv4.tcp_rmem", "net.ipv4.tcp_wmem"} {
		if f := strings.Fields(readStr(k)); len(f) == 3 {
			if mx, _ := strconv.Atoi(f[2]); mx < tcpBuf {
				v := f[0] + " " + f[1] + " " + strconv.Itoa(tcpBuf)
				if Sysctl(k, v) == nil {
					done = append(done, k+"="+v)
				}
			}
		}
	}
	// The buffers of all connections together. Near this limit (by default about
	// 6% of the memory) the kernel stops opening windows and every connection
	// crawls at 64 KB per round trip.
	if f := strings.Fields(readStr("net.ipv4.tcp_mem")); len(f) == 3 {
		want := tcpPages(memTotal(), os.Getpagesize())
		if mid, _ := strconv.Atoi(f[1]); mid > 0 && mid < want[1] {
			v := fmt.Sprintf("%d %d %d", want[0], want[1], want[2])
			if Sysctl("net.ipv4.tcp_mem", v) == nil {
				done = append(done, "net.ipv4.tcp_mem="+v)
			}
		}
	}
	// Unsent data waits in the tunnel's own short queue instead of megabytes of
	// socket buffer: that keeps the ping of the TCP carriers low under load.
	if v, err := strconv.ParseUint(readStr("net.ipv4.tcp_notsent_lowat"), 10, 64); err == nil && v > 131072 && Sysctl("net.ipv4.tcp_notsent_lowat", "131072") == nil {
		done = append(done, "net.ipv4.tcp_notsent_lowat=131072")
	}
	if readStr("net.ipv4.tcp_mtu_probing") == "0" && Sysctl("net.ipv4.tcp_mtu_probing", "1") == nil {
		done = append(done, "net.ipv4.tcp_mtu_probing=1")
	}
	if readStr("net.ipv4.tcp_congestion_control") != "bbr" {
		if !strings.Contains(readStr("net.ipv4.tcp_available_congestion_control"), "bbr") {
			Run("modprobe", "tcp_bbr")
		}
		if strings.Contains(readStr("net.ipv4.tcp_available_congestion_control"), "bbr") {
			Sysctl("net.core.default_qdisc", "fq")
			if Sysctl("net.ipv4.tcp_congestion_control", "bbr") == nil {
				done = append(done, "net.ipv4.tcp_congestion_control=bbr")
			}
		}
	}
	return done
}

// tcpBuffer is how far one TCP connection's buffer may grow. About half of it
// is window: at 100 ms, 16 MB carry 0.6 Gbit/s and 64 MB carry 2.5 Gbit/s. The
// kernel uses it only for connections that are that fast; small servers get less.
func tcpBuffer(mem int) int { return min(max(mem/32, 16<<20), 64<<20) }

// tcpPages is tcp_mem: an eighth, a sixth and a quarter of the memory.
func tcpPages(mem, page int) [3]int {
	n := mem / page
	return [3]int{n / 8, n / 6, n / 4}
}

// MemoryLimit is how much memory FastLane should stay below: a sixth of the
// server's, so that a small server under full load does not run out.
func MemoryLimit() int64 { return int64(memoryLimit(memTotal())) }

func memoryLimit(mem int) int { return min(max(mem/6, 128<<20), 1<<30) }

// memTotal is the server's memory in bytes, 0 if unknown.
func memTotal() int {
	b, _ := os.ReadFile("/proc/meminfo")
	f := strings.Fields(string(b))
	if len(f) < 2 || f[0] != "MemTotal:" {
		return 0
	}
	kb, _ := strconv.Atoi(f[1])
	return kb << 10
}

func sysctlPath(k string) string { return "/proc/sys/" + strings.ReplaceAll(k, ".", "/") }

func readStr(k string) string {
	b, err := os.ReadFile(sysctlPath(k))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readInt(k string) (int, error) { return strconv.Atoi(readStr(k)) }
