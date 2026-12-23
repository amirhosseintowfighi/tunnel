package ops

import (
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
	for _, k := range []string{"net.ipv4.tcp_rmem", "net.ipv4.tcp_wmem"} {
		if f := strings.Fields(readStr(k)); len(f) == 3 {
			if mx, _ := strconv.Atoi(f[2]); mx < 16<<20 {
				v := f[0] + " " + f[1] + " " + strconv.Itoa(16<<20)
				if Sysctl(k, v) == nil {
					done = append(done, k+"="+v)
				}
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

func sysctlPath(k string) string { return "/proc/sys/" + strings.ReplaceAll(k, ".", "/") }

func readStr(k string) string {
	b, err := os.ReadFile(sysctlPath(k))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readInt(k string) (int, error) { return strconv.Atoi(readStr(k)) }
