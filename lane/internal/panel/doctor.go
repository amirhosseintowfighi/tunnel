package panel

// The doctor checks one exit end to end and says, in plain words, what is
// wrong: stability (loss and jitter of pings through the tunnel over a
// while), the largest packet that passes the tunnel, the exit's clock, the
// forwarded services on the exit, and the route to the exit's public address.

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net"
	"sort"
	"strconv"
	"sync"
	"syscall"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"

	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/speed"
)

type DocPing struct {
	Sent    int       `json:"sent"`
	Recv    int       `json:"recv"`
	Loss    float64   `json:"loss_pct"`
	Min     float64   `json:"min_ms"`
	Avg     float64   `json:"avg_ms"`
	Max     float64   `json:"max_ms"`
	Jitter  float64   `json:"jitter_ms"`
	Samples []float64 `json:"samples"` // ms, -1 = lost
	Every   int       `json:"every_ms"`
}

type DocPort struct {
	Port  int     `json:"port"`
	Label string  `json:"label,omitempty"`
	State string  `json:"state"` // open | refused | timeout
	Ms    float64 `json:"ms,omitempty"`
}

type DocHop struct {
	TTL int     `json:"ttl"`
	IP  string  `json:"ip,omitempty"`
	Ms  float64 `json:"ms,omitempty"`
}

type Verdict struct {
	Level string `json:"level"` // ok | warn | bad
	En    string `json:"en"`
	Fa    string `json:"fa"`
}

type DocJob struct {
	ID       string    `json:"id"`
	Exit     string    `json:"exit"`
	Peer     string    `json:"peer"`
	Carrier  string    `json:"carrier"`
	Secs     int       `json:"secs"`
	Phase    string    `json:"phase"` // ping | mtu | clock | ports | route | done | error
	Started  int64     `json:"started"`
	Ping     DocPing   `json:"ping"`
	MTU      int       `json:"mtu"` // largest IP packet that went through (0 = unknown)
	DriftMs  *float64  `json:"drift_ms,omitempty"`
	ClockErr string    `json:"clock_error,omitempty"`
	Ports    []DocPort `json:"ports"`
	Host     string    `json:"host,omitempty"`
	Route    []DocHop  `json:"route"`
	Verdicts []Verdict `json:"verdicts"`
	Error    string    `json:"error,omitempty"`
	cancel   context.CancelFunc
}

type doctors struct {
	mu   sync.Mutex
	jobs map[string]*DocJob
}

func (d *doctors) get(id string) (DocJob, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	j, ok := d.jobs[id]
	if !ok {
		return DocJob{}, false
	}
	c := *j
	c.Ping.Samples = append([]float64(nil), j.Ping.Samples...)
	c.Ports = append([]DocPort(nil), j.Ports...)
	c.Route = append([]DocHop(nil), j.Route...)
	return c, true
}

func (d *doctors) set(j *DocJob, fn func(j *DocJob)) {
	d.mu.Lock()
	fn(j)
	d.mu.Unlock()
}

// StartDoctor begins a check of exit for secs seconds of pinging.
func (m *Manager) StartDoctor(exit string, secs int) (string, error) {
	if secs < 5 || secs > 600 {
		secs = 20
	}
	var peer, carrier, host string
	for _, s := range m.States() {
		if s.Exit == exit {
			peer, carrier, host = s.Peer, s.Active, s.Host
		}
	}
	if peer == "" {
		return "", fmt.Errorf("%s has no working tunnel now", exit)
	}
	b := make([]byte, 6)
	rand.Read(b)
	ctx, cancel := context.WithCancel(m.context())
	j := &DocJob{ID: hex.EncodeToString(b), Exit: exit, Peer: peer, Carrier: carrier, Secs: secs, Phase: "ping", Started: time.Now().Unix(), cancel: cancel,
		Ports: []DocPort{}, Route: []DocHop{}, Verdicts: []Verdict{}}
	m.docs.mu.Lock()
	if m.docs.jobs == nil {
		m.docs.jobs = map[string]*DocJob{}
	}
	for id, o := range m.docs.jobs {
		if time.Since(time.Unix(o.Started, 0)) > time.Hour {
			delete(m.docs.jobs, id)
		}
	}
	m.docs.jobs[j.ID] = j
	m.docs.mu.Unlock()
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	go m.runDoctor(ctx, j, host)
	return j.ID, nil
}

func (m *Manager) runDoctor(ctx context.Context, j *DocJob, host string) {
	defer j.cancel()
	d := &m.docs
	conn, err := icmpConn()
	if err != nil {
		d.set(j, func(j *DocJob) { j.Phase, j.Error = "error", "ICMP needs root: "+err.Error() })
		return
	}
	defer conn.Close()

	// 1. stability
	every := 250 * time.Millisecond
	n := int(time.Duration(j.Secs) * time.Second / every)
	d.set(j, func(j *DocJob) { j.Ping.Every = int(every / time.Millisecond) })
	id := randID()
	tk := time.NewTicker(every)
	for i := 0; i < n && ctx.Err() == nil; i++ {
		ms := ping(conn, j.Peer, id, uint16(i), 56, time.Second)
		d.set(j, func(j *DocJob) { j.Ping.Samples = append(j.Ping.Samples, ms) })
		<-tk.C
	}
	tk.Stop()
	d.set(j, func(j *DocJob) { j.Ping = pingStats(j.Ping); j.Phase = "mtu" })

	// 2. largest packet through the tunnel (DF set; header 28 bytes)
	lo, hi := 0, 1500
	if ping(conn, j.Peer, id, 60000, 1200-28, 1500*time.Millisecond) >= 0 {
		lo = 1200
	} else if ping(conn, j.Peer, id, 60001, 576-28, 1500*time.Millisecond) >= 0 {
		lo, hi = 576, 1200
	} else {
		hi = 0
	}
	seq := uint16(60002)
	for lo > 0 && hi-lo > 4 && ctx.Err() == nil {
		mid := (lo + hi) / 2
		ok := false
		for try := 0; try < 2 && !ok; try++ {
			ok = ping(conn, j.Peer, id, seq, mid-28, 1200*time.Millisecond) >= 0
			seq++
		}
		if ok {
			lo = mid
		} else {
			hi = mid
		}
	}
	d.set(j, func(j *DocJob) { j.MTU = lo; j.Phase = "clock" })

	// 3. the exit's clock
	off, _, err := speed.ClockOffset(j.Peer)
	d.set(j, func(j *DocJob) {
		if err != nil {
			j.ClockErr = err.Error()
		} else {
			v := float64(off.Microseconds()) / 1000
			j.DriftMs = &v
		}
		j.Phase = "ports"
	})

	// 4. forwarded services on the exit, reached through the tunnel
	var ports []DocPort
	seen := map[int]bool{}
	for _, f := range m.Client().Forwards {
		if f.Exit != j.Exit && !hasMember(f, j.Exit) {
			continue
		}
		if f.Proto == "udp" {
			continue
		}
		rs, _ := forward.ParsePorts(f.Ports)
		if len(rs) == 0 {
			continue
		}
		p := rs[0].Lo
		if f.To > 0 {
			p = f.To
		}
		if !seen[p] && len(ports) < 12 {
			seen[p] = true
			ports = append(ports, DocPort{Port: p, Label: f.Label})
		}
	}
	var wg sync.WaitGroup
	for i := range ports {
		wg.Add(1)
		go func(p *DocPort) {
			defer wg.Done()
			t0 := time.Now()
			c, err := net.DialTimeout("tcp", net.JoinHostPort(j.Peer, strconv.Itoa(p.Port)), 3*time.Second)
			switch {
			case err == nil:
				c.Close()
				p.State, p.Ms = "open", float64(time.Since(t0).Microseconds())/1000
			case errors.Is(err, syscall.ECONNREFUSED):
				p.State = "refused"
			default:
				p.State = "timeout"
			}
		}(&ports[i])
	}
	wg.Wait()
	d.set(j, func(j *DocJob) { j.Ports = append(j.Ports, ports...); j.Phase = "route"; j.Host = host })

	// 5. route to the exit's public address
	if ip := net.ParseIP(host); ip != nil && ip.To4() != nil && ctx.Err() == nil {
		hops := traceroute(conn, ip.To4(), 24)
		d.set(j, func(j *DocJob) { j.Route = hops })
	}
	d.set(j, func(j *DocJob) { j.Verdicts = verdicts(j); j.Phase = "done" })
}

func hasMember(f config.Forward, exit string) bool {
	for _, mb := range f.Members {
		if mb.Exit == exit {
			return true
		}
	}
	return false
}

func randID() int {
	var b [2]byte
	rand.Read(b[:])
	return int(binary.BigEndian.Uint16(b[:]))
}

// icmpConn is a raw ICMP socket that refuses to fragment (for the MTU test).
func icmpConn() (*icmp.PacketConn, error) {
	c, err := icmp.ListenPacket("ip4:icmp", "0.0.0.0")
	if err != nil {
		return nil, err
	}
	if ipc, ok := c.IPv4PacketConn().PacketConn.(*net.IPConn); ok {
		if rc, err := ipc.SyscallConn(); err == nil {
			rc.Control(func(fd uintptr) {
				syscall.SetsockoptInt(int(fd), syscall.IPPROTO_IP, syscall.IP_MTU_DISCOVER, syscall.IP_PMTUDISC_DO)
			})
		}
	}
	return c, nil
}

// ping sends one echo request with size bytes of data and returns the round
// trip in ms, or -1.
func ping(c *icmp.PacketConn, peer string, id int, seq uint16, size int, wait time.Duration) float64 {
	if size < 0 {
		size = 0
	}
	data := make([]byte, size)
	msg := icmp.Message{Type: ipv4.ICMPTypeEcho, Body: &icmp.Echo{ID: id, Seq: int(seq), Data: data}}
	b, _ := msg.Marshal(nil)
	t0 := time.Now()
	if _, err := c.WriteTo(b, &net.IPAddr{IP: net.ParseIP(peer)}); err != nil {
		return -1
	}
	buf := make([]byte, 2048)
	end := t0.Add(wait)
	for {
		c.SetReadDeadline(end)
		n, from, err := c.ReadFrom(buf)
		if err != nil {
			return -1
		}
		if a, ok := from.(*net.IPAddr); !ok || a.IP.String() != peer {
			continue
		}
		m, err := icmp.ParseMessage(1, buf[:n])
		if err != nil || m.Type != ipv4.ICMPTypeEchoReply {
			continue
		}
		if e, ok := m.Body.(*icmp.Echo); ok && e.ID == id && e.Seq == int(seq) {
			return float64(time.Since(t0).Microseconds()) / 1000
		}
	}
}

// traceroute sends an echo with every TTL at once and collects who answers.
func traceroute(c *icmp.PacketConn, dst net.IP, max int) []DocHop {
	id := randID()
	p := c.IPv4PacketConn()
	sent := map[int]time.Time{}
	for ttl := 1; ttl <= max; ttl++ {
		p.SetTTL(ttl)
		msg := icmp.Message{Type: ipv4.ICMPTypeEcho, Body: &icmp.Echo{ID: id, Seq: 50000 + ttl, Data: []byte("fastlane-route")}}
		b, _ := msg.Marshal(nil)
		sent[ttl] = time.Now()
		c.WriteTo(b, &net.IPAddr{IP: dst})
		time.Sleep(15 * time.Millisecond)
	}
	p.SetTTL(64)
	hops := map[int]DocHop{}
	reached := max + 1
	buf := make([]byte, 2048)
	end := time.Now().Add(2500 * time.Millisecond)
	for time.Now().Before(end) {
		c.SetReadDeadline(end)
		n, from, err := c.ReadFrom(buf)
		if err != nil {
			break
		}
		a, ok := from.(*net.IPAddr)
		if !ok {
			continue
		}
		m, err := icmp.ParseMessage(1, buf[:n])
		if err != nil {
			continue
		}
		var e *icmp.Echo
		switch m.Type {
		case ipv4.ICMPTypeTimeExceeded:
			te, ok := m.Body.(*icmp.TimeExceeded)
			if !ok || len(te.Data) < 28 {
				continue
			}
			ihl := int(te.Data[0]&0x0f) * 4
			if len(te.Data) < ihl+8 {
				continue
			}
			inner, err := icmp.ParseMessage(1, te.Data[ihl:])
			if err != nil {
				// only the first 8 bytes may be quoted
				if binary.BigEndian.Uint16(te.Data[ihl+4:]) == uint16(id) {
					e = &icmp.Echo{ID: id, Seq: int(binary.BigEndian.Uint16(te.Data[ihl+6:]))}
				}
			} else if ie, ok := inner.Body.(*icmp.Echo); ok {
				e = ie
			}
		case ipv4.ICMPTypeEchoReply:
			e, _ = m.Body.(*icmp.Echo)
		}
		if e == nil || e.ID != id || e.Seq <= 50000 || e.Seq > 50000+max {
			continue
		}
		ttl := e.Seq - 50000
		if _, dup := hops[ttl]; dup {
			continue
		}
		hops[ttl] = DocHop{TTL: ttl, IP: a.IP.String(), Ms: float64(time.Since(sent[ttl]).Microseconds()) / 1000}
		if m.Type == ipv4.ICMPTypeEchoReply && ttl < reached {
			reached = ttl
		}
	}
	var out []DocHop
	for ttl := 1; ttl <= max && ttl <= reached; ttl++ {
		if h, ok := hops[ttl]; ok {
			out = append(out, h)
		} else {
			out = append(out, DocHop{TTL: ttl})
		}
	}
	// drop the unanswered tail when the destination never replied
	for len(out) > 0 && out[len(out)-1].IP == "" {
		out = out[:len(out)-1]
	}
	return out
}

func pingStats(p DocPing) DocPing {
	var ok []float64
	for _, s := range p.Samples {
		if s >= 0 {
			ok = append(ok, s)
		}
	}
	p.Sent, p.Recv = len(p.Samples), len(ok)
	if p.Sent > 0 {
		p.Loss = 100 * float64(p.Sent-p.Recv) / float64(p.Sent)
	}
	if len(ok) == 0 {
		return p
	}
	s := append([]float64(nil), ok...)
	sort.Float64s(s)
	p.Min, p.Max = s[0], s[len(s)-1]
	for _, v := range ok {
		p.Avg += v
	}
	p.Avg /= float64(len(ok))
	for i := 1; i < len(ok); i++ {
		p.Jitter += math.Abs(ok[i] - ok[i-1])
	}
	if len(ok) > 1 {
		p.Jitter /= float64(len(ok) - 1)
	}
	r := func(v float64) float64 { return math.Round(v*10) / 10 }
	p.Loss, p.Min, p.Avg, p.Max, p.Jitter = r(p.Loss), r(p.Min), r(p.Avg), r(p.Max), r(p.Jitter)
	return p
}

func verdicts(j *DocJob) []Verdict {
	var v []Verdict
	add := func(level, en, fa string) { v = append(v, Verdict{level, en, fa}) }
	p := j.Ping
	switch {
	case p.Recv == 0:
		add("bad", "No ping came back through the tunnel. The tunnel is up for the supervisor but drops ICMP; check the exit's firewall or try another carrier.",
			"هیچ پینگی از داخل تانل برنگشت. تانل از نظر ناظر وصل است ولی ICMP را رد نمی‌کند؛ فایروال خارج را بررسی کنید یا کریر دیگری را امتحان کنید.")
	case p.Loss >= 10:
		add("bad", fmt.Sprintf("%.0f%% of pings were lost. Users will see stalls; switch carrier or check the exit's uplink.", p.Loss),
			fmt.Sprintf("%.0f٪ پینگ‌ها گم شد. کاربران قطع و وصل می‌بینند؛ کریر را عوض کنید یا اینترنت خارج را بررسی کنید.", p.Loss))
	case p.Loss >= 2:
		add("warn", fmt.Sprintf("%.1f%% packet loss: noticeable on calls and games.", p.Loss), fmt.Sprintf("%.1f٪ افت بسته: در تماس و بازی حس می‌شود.", p.Loss))
	default:
		add("ok", fmt.Sprintf("Stable: %.1f%% loss, %.0f ms average.", p.Loss, p.Avg), fmt.Sprintf("پایدار: %.1f٪ افت، میانگین %.0f میلی‌ثانیه.", p.Loss, p.Avg))
	}
	if p.Recv > 1 && p.Jitter >= 30 {
		add("warn", fmt.Sprintf("Jitter is high (%.0f ms): the route is congested or the carrier is being shaped.", p.Jitter),
			fmt.Sprintf("جیتر زیاد است (%.0f میلی‌ثانیه): مسیر شلوغ است یا کریر محدود می‌شود.", p.Jitter))
	}
	switch {
	case j.MTU == 0 && p.Recv > 0:
		add("warn", "Even 576-byte packets did not pass with Don't Fragment set; large transfers may hang.", "حتی بسته‌ی ۵۷۶ بایتی بدون قطعه‌شدن رد نشد؛ انتقال‌های بزرگ ممکن است گیر کنند.")
	case j.MTU > 0 && j.MTU < 1200: // FastLane's own tunnels use 1200
		add("warn", fmt.Sprintf("The tunnel carries at most %d-byte packets. Lower the MTU of clients or the carrier (e.g. to %d).", j.MTU, j.MTU),
			fmt.Sprintf("تانل حداکثر بسته‌ی %d بایتی را رد می‌کند. MTU کلاینت‌ها یا کریر را کم کنید (مثلاً %d).", j.MTU, j.MTU))
	case j.MTU > 0:
		add("ok", fmt.Sprintf("Packets up to %d bytes pass the tunnel.", j.MTU), fmt.Sprintf("بسته تا %d بایت از تانل رد می‌شود.", j.MTU))
	}
	if j.DriftMs != nil {
		d := math.Abs(*j.DriftMs)
		switch {
		case d >= 30000:
			add("bad", fmt.Sprintf("The clocks differ by %.0f s. TLS carriers and two-step codes can fail; run timedatectl set-ntp true on both servers.", d/1000),
				fmt.Sprintf("ساعت دو سرور %.0f ثانیه فرق دارد. کریرهای TLS و کدهای دو مرحله‌ای ممکن است خطا بدهند؛ روی هر دو timedatectl set-ntp true بزنید.", d/1000))
		case d >= 2000:
			add("warn", fmt.Sprintf("The clocks differ by %.1f s; turn on NTP (timedatectl set-ntp true).", d/1000),
				fmt.Sprintf("ساعت دو سرور %.1f ثانیه فرق دارد؛ NTP را روشن کنید (timedatectl set-ntp true).", d/1000))
		default:
			add("ok", "The clocks agree.", "ساعت دو سرور یکی است.")
		}
	}
	for _, pt := range j.Ports {
		switch pt.State {
		case "refused":
			add("bad", fmt.Sprintf("Port %d: nothing listens on the exit. Start the service there (or fix the destination port).", pt.Port),
				fmt.Sprintf("پورت %d: سرویسی روی خارج گوش نمی‌دهد. سرویس را آن‌جا روشن کنید (یا پورت مقصد را درست کنید).", pt.Port))
		case "timeout":
			add("warn", fmt.Sprintf("Port %d: no answer through the tunnel; a firewall on the exit may drop it.", pt.Port),
				fmt.Sprintf("پورت %d: از داخل تانل جوابی نیامد؛ شاید فایروال خارج آن را می‌اندازد.", pt.Port))
		}
	}
	return v
}
