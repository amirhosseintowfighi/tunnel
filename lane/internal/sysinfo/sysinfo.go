// Package sysinfo reads what the panel shows about this server: CPU (overall
// and the busiest core), memory, load, uptime, BBR and the traffic of the main
// network card and of any interface.
package sysinfo

import (
	"bufio"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Snapshot struct {
	Host     string     `json:"host"`
	IP       string     `json:"ip"`
	Cores    int        `json:"cores"`
	CPU      float64    `json:"cpu"`      // percent, all cores
	TopCore  float64    `json:"top_core"` // percent, the busiest core
	MemUsed  int64      `json:"mem_used"`
	MemTotal int64      `json:"mem_total"`
	Load     [3]float64 `json:"load"`
	Uptime   int64      `json:"uptime"` // seconds
	BBR      bool       `json:"bbr"`
	Iface    string     `json:"iface"`
	RxBytes  int64      `json:"rx_bytes"` // main card, since boot
	TxBytes  int64      `json:"tx_bytes"`
	RxRate   float64    `json:"rx_bps"` // bits/s over the last sample
	TxRate   float64    `json:"tx_bps"`
	Kernel   string     `json:"kernel"`
}

// Sampler keeps the previous counters so rates and CPU use can be computed.
type Sampler struct {
	mu      sync.Mutex
	cpu     [][2]uint64 // per line of /proc/stat: busy, total
	rx, tx  int64
	at      time.Time
	last    Snapshot
	ifaceFn func() string
}

func NewSampler(iface func() string) *Sampler { return &Sampler{ifaceFn: iface} }

// Sample reads everything once and returns the new snapshot.
func (s *Sampler) Sample() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	var o Snapshot
	o.Host, _ = os.Hostname()
	o.Cores = runtime.NumCPU()
	o.Kernel = strings.TrimSpace(read("/proc/sys/kernel/osrelease"))
	o.BBR = strings.TrimSpace(read("/proc/sys/net/ipv4/tcp_congestion_control")) == "bbr"
	if f := strings.Fields(read("/proc/uptime")); len(f) > 0 {
		v, _ := strconv.ParseFloat(f[0], 64)
		o.Uptime = int64(v)
	}
	if f := strings.Fields(read("/proc/loadavg")); len(f) >= 3 {
		for i := 0; i < 3; i++ {
			o.Load[i], _ = strconv.ParseFloat(f[i], 64)
		}
	}
	o.MemTotal, o.MemUsed = mem()

	cur := cpuTimes()
	if len(cur) > 0 && len(s.cpu) == len(cur) {
		pct := func(i int) float64 {
			// iowait may go backwards, so the differences can be negative
			db, dt := float64(int64(cur[i][0]-s.cpu[i][0])), float64(int64(cur[i][1]-s.cpu[i][1]))
			if dt <= 0 {
				return 0
			}
			return min(max(100*db/dt, 0), 100)
		}
		o.CPU = pct(0)
		for i := 1; i < len(cur); i++ {
			o.TopCore = max(o.TopCore, pct(i))
		}
	}
	s.cpu = cur

	if s.ifaceFn != nil {
		o.Iface = s.ifaceFn()
	}
	if o.Iface != "" {
		o.IP = IfaceIP(o.Iface)
		o.RxBytes, o.TxBytes = DevBytes(o.Iface)
		if !s.at.IsZero() && o.RxBytes >= s.rx && o.TxBytes >= s.tx {
			dt := now.Sub(s.at).Seconds()
			if dt > 0 {
				o.RxRate = float64(o.RxBytes-s.rx) * 8 / dt
				o.TxRate = float64(o.TxBytes-s.tx) * 8 / dt
			}
		}
		s.rx, s.tx = o.RxBytes, o.TxBytes
	}
	s.at = now
	s.last = o
	return o
}

// Last returns the latest snapshot without reading anything.
func (s *Sampler) Last() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.last
}

func read(p string) string { b, _ := os.ReadFile(p); return string(b) }

func cpuTimes() [][2]uint64 {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return nil
	}
	defer f.Close()
	var out [][2]uint64
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := sc.Text()
		if !strings.HasPrefix(l, "cpu") {
			break
		}
		fs := strings.Fields(l)[1:]
		var total, idle uint64
		for i, x := range fs {
			v, _ := strconv.ParseUint(x, 10, 64)
			if i >= 8 { // guest time is already counted in user/nice
				break
			}
			total += v
			if i == 3 || i == 4 { // idle, iowait
				idle += v
			}
		}
		out = append(out, [2]uint64{total - idle, total})
	}
	return out
}

func mem() (total, used int64) {
	var avail int64
	for _, l := range strings.Split(read("/proc/meminfo"), "\n") {
		f := strings.Fields(l)
		if len(f) < 2 {
			continue
		}
		v, _ := strconv.ParseInt(f[1], 10, 64)
		switch f[0] {
		case "MemTotal:":
			total = v << 10
		case "MemAvailable:":
			avail = v << 10
		}
	}
	return total, total - avail
}

// DevBytes returns an interface's received and sent bytes (0, 0 if missing).
func DevBytes(dev string) (rx, tx int64) {
	if dev == "" || dev == "." || dev == ".." || strings.Contains(dev, "/") {
		return 0, 0
	}
	p := "/sys/class/net/" + dev + "/statistics/"
	rx, _ = strconv.ParseInt(strings.TrimSpace(read(p+"rx_bytes")), 10, 64)
	tx, _ = strconv.ParseInt(strings.TrimSpace(read(p+"tx_bytes")), 10, 64)
	return rx, tx
}

// IfaceIP returns the first IPv4 address of an interface.
func IfaceIP(dev string) string {
	ifc, err := net.InterfaceByName(dev)
	if err != nil {
		return ""
	}
	as, _ := ifc.Addrs()
	for _, a := range as {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
			return n.IP.String()
		}
	}
	return ""
}
