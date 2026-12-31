// Package forward sends ports of the entry server through an exit's tunnel
// (nftables DNAT to the exit's address on the active carrier) and enforces
// each port's plan in the kernel: traffic counters, speed cap, open
// connections and concurrent client IPs. Quota and expiry are checked by the
// caller every few seconds and close the port in the ruleset.
package forward

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"lane/internal/fsafe"

	"lane/internal/config"
	"lane/internal/realip"
)

const Table = "fastlane_fwd"

// markBase tags connections of forward id with markBase|id.
const markBase = 0x46000000

// GB is what the panel calls a gigabyte.
const GB = 1 << 30

// LimitKB turns Mbit/s into the value of an nftables "limit rate ... kbytes/second"
// rule. nft counts a kbyte as 1024 bytes, and its byte limiter measurably lets
// about 11.5% more through than asked (5, 20 and 100 Mbit/s alike), so the value
// is scaled down to land on the rate the user set.
func LimitKB(mbit float64) int { return max(int(mbit*1e6/8/1024/1.115), 1) }

// Usage is a forward's traffic. Rx is what clients downloaded, Tx what they uploaded.
type Usage struct {
	Rx     int64  `json:"rx"`
	Tx     int64  `json:"tx"`
	PRx    int64  `json:"period_rx"`
	PTx    int64  `json:"period_tx"`
	Since  int64  `json:"since"`
	Closed string `json:"closed,omitempty"`
}

type Engine struct {
	mu    sync.Mutex
	path  string
	last  map[string]int64
	Usage map[int]*Usage
	seen  map[int]map[string]int64 // forward -> client ip -> last time a connection was open
	run   func(script string) error
}

func New(path string) *Engine {
	e := &Engine{path: path, last: map[string]int64{}, Usage: map[int]*Usage{}, seen: map[int]map[string]int64{}, run: nftScript}
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &e.Usage)
	}
	return e
}

func nftScript(s string) error {
	c := exec.Command("nft", "-f", "-")
	c.Stdin = strings.NewReader(s)
	if out, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("nft: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Save writes the usage counters.
func (e *Engine) Save() error {
	e.mu.Lock()
	b, _ := json.MarshalIndent(e.Usage, "", " ")
	e.mu.Unlock()
	os.MkdirAll(filepath.Dir(e.path), 0o755)
	return fsafe.Write(e.path, b, 0o600)
}

// U returns a copy of a forward's usage.
func (e *Engine) U(id int) Usage {
	e.mu.Lock()
	defer e.mu.Unlock()
	if u := e.Usage[id]; u != nil {
		return *u
	}
	return Usage{}
}

func (e *Engine) usage(id int) *Usage {
	u := e.Usage[id]
	if u == nil {
		u = &Usage{Since: time.Now().Unix()}
		e.Usage[id] = u
	}
	return u
}

// ResetCounters zeroes a forward's statistics (not the buyer's period).
func (e *Engine) ResetCounters(id int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	u := e.usage(id)
	u.Rx, u.Tx, u.Since = 0, 0, time.Now().Unix()
}

// NewPeriod starts a fresh quota period.
func (e *Engine) NewPeriod(id int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	u := e.usage(id)
	u.PRx, u.PTx = 0, 0
}

// Forget drops a removed forward's counters.
func (e *Engine) Forget(id int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.Usage, id)
	delete(e.seen, id)
}

// ---- ports -----------------------------------------------------------------

type Range struct{ Lo, Hi int }

// ParsePorts accepts "443", "2053-2056" and "8080,8443,9000-9010".
func ParsePorts(s string) ([]Range, error) {
	s = strings.ReplaceAll(strings.TrimSpace(s), " ", "")
	if s == "" {
		return nil, errors.New("no port given")
	}
	var out []Range
	for _, p := range strings.Split(s, ",") {
		lo, hi, isRange := strings.Cut(p, "-")
		a, err1 := strconv.Atoi(lo)
		b := a
		var err2 error
		if isRange {
			b, err2 = strconv.Atoi(hi)
		}
		if err1 != nil || err2 != nil || a < 1 || b > 65535 || b < a {
			return nil, fmt.Errorf("bad port %q (use 443, 2053-2056 or 8080,8443)", p)
		}
		if b-a >= 2000 {
			return nil, fmt.Errorf("port range %q is too large (2000 ports at most)", p)
		}
		out = append(out, Range{a, b})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Lo < out[j].Lo })
	for i := 1; i < len(out); i++ {
		if out[i].Lo <= out[i-1].Hi {
			return nil, errors.New("ports overlap")
		}
	}
	return out, nil
}

// DestPorts are the ports of an exit that f sends connections to.
func DestPorts(f config.Forward, exit string) []string {
	for _, m := range f.Members {
		if m.Exit == exit && m.Port > 0 {
			return []string{strconv.Itoa(m.Port)}
		}
	}
	if f.To > 0 {
		return []string{strconv.Itoa(f.To)}
	}
	rs, _ := ParsePorts(f.Ports)
	var out []string
	for _, r := range rs {
		s := strconv.Itoa(r.Lo)
		if r.Hi > r.Lo {
			s += "-" + strconv.Itoa(r.Hi)
		}
		out = append(out, s)
	}
	return out
}

func expr(rs []Range) string {
	var p []string
	for _, r := range rs {
		if r.Lo == r.Hi {
			p = append(p, strconv.Itoa(r.Lo))
		} else {
			p = append(p, fmt.Sprintf("%d-%d", r.Lo, r.Hi))
		}
	}
	if len(p) == 1 {
		return p[0]
	}
	return "{ " + strings.Join(p, ", ") + " }"
}

func protos(p string) []string {
	switch p {
	case "tcp", "udp":
		return []string{p}
	}
	return []string{"tcp", "udp"}
}

// Overlaps reports whether two forwards claim the same port and protocol.
func Overlaps(a, b config.Forward) bool {
	pa, _ := ParsePorts(a.Ports)
	pb, _ := ParsePorts(b.Ports)
	shared := false
	for _, x := range protos(a.Proto) {
		for _, y := range protos(b.Proto) {
			shared = shared || x == y
		}
	}
	if !shared {
		return false
	}
	for _, x := range pa {
		for _, y := range pb {
			if x.Lo <= y.Hi && y.Lo <= x.Hi {
				return true
			}
		}
	}
	return false
}

// Validate checks one forward on its own.
func Validate(f config.Forward, reserved []int) error {
	rs, err := ParsePorts(f.Ports)
	if err != nil {
		return err
	}
	if f.Proto != "tcp" && f.Proto != "udp" && f.Proto != "both" {
		return errors.New("protocol must be tcp, udp or both")
	}
	switch f.ClientIP {
	case "", "preserve":
	case "proxy_v2":
		if f.Proto != "tcp" {
			return errors.New("the PROXY protocol works with TCP only")
		}
	default:
		return errors.New("client address must be empty (hidden), preserve or proxy_v2")
	}
	if len(f.AllowFrom) > 64 {
		return errors.New("64 allowed networks at most")
	}
	for i, s := range f.AllowFrom {
		p, err := netip.ParsePrefix(s)
		if err != nil || !p.Addr().Is4() || p != p.Masked() {
			return fmt.Errorf("bad allowed network %.60q (use 203.0.113.0/24)", s)
		}
		for _, o := range f.AllowFrom[:i] { // nft refuses a set with overlaps
			if netip.MustParsePrefix(o).Overlaps(p) {
				return fmt.Errorf("allowed networks %s and %s overlap", o, s)
			}
		}
	}
	if f.To < 0 || f.To > 65535 {
		return errors.New("bad destination port")
	}
	if f.To != 0 && (len(rs) != 1 || rs[0].Lo != rs[0].Hi) {
		return errors.New("a different destination port works only with a single port")
	}
	for _, r := range rs {
		for _, p := range reserved {
			if p >= r.Lo && p <= r.Hi {
				return fmt.Errorf("port %d is used by FastLane itself (SSH, panel or a carrier)", p)
			}
		}
	}
	if f.Mode != "" {
		switch f.Mode {
		case "failover", "balance", "sticky", "latency", "least":
		default:
			return errors.New("pool mode must be failover, balance, sticky, latency or least")
		}
		if len(f.Members) == 0 {
			return errors.New("a pool needs at least one exit")
		}
		if len(f.Members) > 16 {
			return errors.New("16 exits per pool at most")
		}
		single := len(rs) == 1 && rs[0].Lo == rs[0].Hi
		seen := map[string]bool{}
		for _, m := range f.Members {
			if m.Exit == "" || seen[m.Exit] {
				return errors.New("each exit can be in a pool once")
			}
			seen[m.Exit] = true
			if m.Weight < 0 || m.Weight > 100 || m.MaxConns < 0 || m.MaxConns > 1e7 || m.Priority < 0 || m.Priority > 99 {
				return errors.New("weight 0-100, priority 0-99, connection limit 0-10000000")
			}
			if m.Port < 0 || m.Port > 65535 || (m.Port > 0 && !single) {
				return errors.New("a member's own port works only with a single port")
			}
		}
		if f.Check != "" && f.Check != "tcp" {
			return errors.New("service check must be tcp or off")
		}
		if f.CheckEvery < 0 || f.CheckEvery > 600 {
			return errors.New("check interval: 1-600 seconds")
		}
	} else if f.Exit == "" {
		return errors.New("choose an exit")
	}
	if p := f.Plan; p != nil {
		if p.QuotaGB < 0 || p.RateMbit < 0 || p.MaxConns < 0 || p.MaxIPs < 0 || p.ResetDays < 0 {
			return errors.New("plan limits cannot be negative")
		}
		// numbers nft cannot take would stop the rules of every port
		if p.QuotaGB > 1e9 || p.RateMbit > 1e6 || p.MaxConns > 1e7 || p.MaxIPs > 1e6 || p.ResetDays > 3650 {
			return errors.New("plan limits: at most 1000000 Mbit/s, 10000000 connections, 1000000 addresses, 3650 days")
		}
		if len(p.Customer) > 100 {
			return errors.New("customer note is too long (100 characters at most)")
		}
	}
	return nil
}

// Closed says why a forward does not pass traffic now ("" = open).
func Closed(f config.Forward, u Usage, now time.Time) string {
	if f.Off {
		return "off"
	}
	p := f.Plan
	if p == nil {
		return ""
	}
	switch {
	case p.Paused:
		return "paused"
	case p.Expires > 0 && now.Unix() >= p.Expires:
		return "expired"
	case p.QuotaGB > 0 && float64(u.PRx+u.PTx) >= p.QuotaGB*GB:
		return "quota"
	}
	return ""
}

// PeriodEnd returns when the plan's current period ends (0 = with the plan).
func PeriodEnd(p *config.Plan) int64 {
	if p == nil || p.ResetDays <= 0 || p.PeriodFrom == 0 {
		return 0
	}
	return p.PeriodFrom + int64(p.ResetDays)*86400
}

// ---- ruleset ---------------------------------------------------------------

// Route says where a forward's traffic goes right now.
type Route struct {
	Exit string // the exit actually used (may be a backup)
	Peer string // its tunnel address on the active carrier ("" = no working tunnel)
	// A pool spreads new connections over several targets; when it has more
	// than one, Exit and Peer are those of the first.
	Targets []Target
	Sticky  bool // a client (source IP) always lands on the same target
	// Real holds the tunnel addresses above whose exit takes the clients' own
	// addresses now; towards the others they stay hidden (see config.Forward.ClientIP).
	Real []string
}

// Target is one place a pool sends connections.
type Target struct {
	Exit   string `json:"exit"`
	Peer   string `json:"peer"`
	Port   int    `json:"port,omitempty"` // 0 = the port the client used
	Weight int    `json:"weight"`
}

// dnatExpr builds the "dnat ..." statement of a route.
func dnatExpr(rt Route, to int) string {
	ts := rt.Targets
	if len(ts) <= 1 {
		peer, port := rt.Peer, to
		if len(ts) == 1 {
			peer = ts[0].Peer
			if ts[0].Port > 0 {
				port = ts[0].Port
			}
		}
		if port > 0 {
			return fmt.Sprintf("dnat to %s:%d", peer, port)
		}
		return "dnat to " + peer
	}
	withPort := to > 0
	for _, t := range ts {
		if t.Port > 0 {
			withPort = true
		}
	}
	total := 0
	var elems []string
	for _, t := range ts {
		w := max(t.Weight, 1)
		r := strconv.Itoa(total)
		if w > 1 {
			r += "-" + strconv.Itoa(total+w-1)
		}
		total += w
		if withPort {
			p := t.Port
			if p == 0 {
				p = to
			}
			elems = append(elems, fmt.Sprintf("%s : %s . %d", r, t.Peer, p))
		} else {
			elems = append(elems, fmt.Sprintf("%s : %s", r, t.Peer))
		}
	}
	sel := fmt.Sprintf("numgen random mod %d", total)
	if rt.Sticky {
		sel = fmt.Sprintf("jhash ip saddr mod %d seed 0x464c", total)
	}
	if withPort {
		return fmt.Sprintf("dnat ip to %s map { %s }", sel, strings.Join(elems, ", "))
	}
	return fmt.Sprintf("dnat to %s map { %s }", sel, strings.Join(elems, ", "))
}

// Render builds the nftables ruleset. closed gives each forward's state.
func Render(fs []config.Forward, routes map[int]Route, closed map[int]string) string {
	var b strings.Builder
	b.WriteString("table ip " + Table + " {\n")
	var pre, filt, nat []string
	for _, f := range fs {
		rs, err := ParsePorts(f.Ports)
		if err != nil {
			continue
		}
		id := f.ID
		mark := fmt.Sprintf("0x%08x", markBase|id)
		if f.ClientIP != "" {
			mark = fmt.Sprintf("0x%08x", realip.Mark|id)
		}
		fmt.Fprintf(&b, " counter up_%d {}\n counter down_%d {}\n", id, id)
		p := f.Plan
		if p != nil && p.MaxIPs > 0 {
			fmt.Fprintf(&b, " set ips_%d { type ipv4_addr; size %d; flags dynamic,timeout; timeout 5m; }\n", id, p.MaxIPs)
		}
		l4 := "meta l4proto { tcp, udp }"
		if f.Proto != "both" {
			l4 = "meta l4proto " + f.Proto
		}
		pre = append(pre, fmt.Sprintf("fib daddr type local %s th dport %s jump r_%d", l4, expr(rs), id))

		var ch []string
		rt := routes[id]
		switch {
		case closed[id] != "":
			ch = append(ch, "drop")
		case rt.Peer == "" && len(rt.Targets) == 0:
			ch = append(ch, "drop") // no working tunnel: refuse rather than answer locally
		default:
			if len(f.AllowFrom) > 0 {
				ch = append(ch, fmt.Sprintf("ip saddr != { %s } drop", strings.Join(f.AllowFrom, ", ")))
			}
			if p != nil && p.MaxConns > 0 {
				ch = append(ch, fmt.Sprintf("ct count over %d drop", p.MaxConns))
			}
			to := f.To
			if to == 0 && len(rt.Targets) > 1 && len(rs) == 1 && rs[0].Lo == rs[0].Hi {
				to = rs[0].Lo
			}
			ips := ""
			if p != nil && p.MaxIPs > 0 {
				ips = fmt.Sprintf("update @ips_%d { ip saddr } ", id)
			}
			ch = append(ch, fmt.Sprintf("%s %sct mark set %s %s", l4, ips, mark, dnatExpr(rt, to)))
			if ips != "" {
				ch = append(ch, "drop")
			}
		}
		fmt.Fprintf(&b, " chain r_%d {\n  %s\n }\n", id, strings.Join(ch, "\n  "))

		filt = append(filt,
			fmt.Sprintf("ct mark %s ct direction original counter name up_%d", mark, id),
			fmt.Sprintf("ct mark %s ct direction reply counter name down_%d", mark, id))
		if p != nil && p.MaxIPs > 0 {
			filt = append(filt, fmt.Sprintf("ct mark %s ct direction original update @ips_%d { ip saddr }", mark, id))
		}
		if p != nil && p.RateMbit > 0 {
			kb := LimitKB(p.RateMbit)
			burst := max(kb/8, 32)
			for _, dir := range []string{"original", "reply"} {
				filt = append(filt, fmt.Sprintf("ct mark %s ct direction %s limit rate over %d kbytes/second burst %d kbytes drop", mark, dir, kb, burst))
			}
		}
		if f.ClientIP != "" && len(rt.Real) > 0 {
			nat = append(nat, fmt.Sprintf("ct mark %s ip daddr { %s } ip saddr != %s accept", mark, strings.Join(rt.Real, ", "), realip.Private))
		}
		if closed[id] != "" {
			filt = append(filt, fmt.Sprintf("ct mark %s drop", mark)) // also cut connections already open
		}
	}
	fmt.Fprintf(&b, " chain pre {\n  type nat hook prerouting priority dstnat - 5; policy accept;\n  %s\n }\n", strings.Join(pre, "\n  "))
	fmt.Fprintf(&b, " chain filt {\n  type filter hook forward priority filter - 5; policy accept;\n  %s\n }\n", strings.Join(filt, "\n  "))
	nat = append(nat, fmt.Sprintf("ct mark & 0xff000000 == { 0x%08x, 0x%08x } masquerade", markBase, realip.Mark))
	fmt.Fprintf(&b, " chain outnat {\n  type nat hook postrouting priority srcnat + 5; policy accept;\n  %s\n }\n", strings.Join(nat, "\n  "))
	b.WriteString("}\n")
	return b.String()
}

// Apply loads the ruleset (keeping counted traffic) or removes it when there
// are no forwards.
func (e *Engine) Apply(fs []config.Forward, routes map[int]Route, closed map[int]string) error {
	e.Poll()
	e.mu.Lock()
	defer e.mu.Unlock()
	e.last = map[string]int64{}
	if len(fs) == 0 {
		exec.Command("nft", "delete", "table", "ip", Table).Run()
		return nil
	}
	os.WriteFile("/proc/sys/net/netfilter/nf_conntrack_acct", []byte("1"), 0o644)
	os.WriteFile("/proc/sys/net/ipv4/ip_forward", []byte("1"), 0o644)
	script := "table ip " + Table + " {}\ndelete table ip " + Table + "\n" + Render(fs, routes, closed)
	return e.run(script)
}

// Remove deletes the ruleset.
func Remove() { exec.Command("nft", "delete", "table", "ip", Table).Run() }

// Poll reads the kernel counters and adds what is new to each forward's
// usage. It returns the bytes added per forward (rx, tx).
func (e *Engine) Poll() map[int][2]int64 {
	out, err := exec.Command("nft", "-j", "list", "counters", "table", "ip", Table).Output()
	if err != nil {
		return nil
	}
	var doc struct {
		Nftables []struct {
			Counter *struct {
				Name  string `json:"name"`
				Bytes int64  `json:"bytes"`
			} `json:"counter"`
		} `json:"nftables"`
	}
	if json.Unmarshal(out, &doc) != nil {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	add := map[int][2]int64{}
	for _, x := range doc.Nftables {
		c := x.Counter
		if c == nil {
			continue
		}
		dir, ids, ok := strings.Cut(c.Name, "_")
		id, err := strconv.Atoi(ids)
		if !ok || err != nil {
			continue
		}
		d := c.Bytes - e.last[c.Name]
		if d < 0 {
			d = c.Bytes
		}
		e.last[c.Name] = c.Bytes
		if d == 0 {
			continue
		}
		u := e.usage(id)
		a := add[id]
		if dir == "down" {
			u.Rx += d
			u.PRx += d
			a[0] += d
		} else {
			u.Tx += d
			u.PTx += d
			a[1] += d
		}
		add[id] = a
	}
	return add
}

// ---- clients ---------------------------------------------------------------

// Client is one IP using a forward.
type Client struct {
	IP    string `json:"ip"`
	Conns int    `json:"conns"`
	Rx    int64  `json:"rx"` // of the connections open now
	Tx    int64  `json:"tx"`
	Last  int64  `json:"last"` // last time it had a connection open (24 h window)
}

// Clients lists the IPs using a forward now and in the last 24 hours. It also
// refreshes the 24-hour memory, so the caller should run it periodically.
func (e *Engine) Clients(id int) (open int, list []Client) {
	all := conntrack()
	now := time.Now().Unix()
	e.mu.Lock()
	defer e.mu.Unlock()
	for fid, m := range all {
		s := e.seen[fid]
		if s == nil {
			s = map[string]int64{}
			e.seen[fid] = s
		}
		for ip := range m {
			s[ip] = now
		}
	}
	cur := all[id]
	byIP := map[string]*Client{}
	for ip, c := range cur {
		x := *c
		x.Last = now
		byIP[ip] = &x
		open += c.Conns
	}
	for ip, t := range e.seen[id] {
		if now-t > 86400 {
			delete(e.seen[id], ip)
			continue
		}
		if byIP[ip] == nil {
			byIP[ip] = &Client{IP: ip, Last: t}
		}
	}
	for _, c := range byIP {
		list = append(list, *c)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Conns != list[j].Conns {
			return list[i].Conns > list[j].Conns
		}
		return list[i].Last > list[j].Last
	})
	return open, list
}

// Remember updates the 24-hour client memory of every forward.
func (e *Engine) Remember() { e.Clients(-1) }

// ours says whether a connection mark is one of a forward (-1 = no mark).
func ours(mark int64) bool {
	return mark >= 0 && (mark&^0xffffff == markBase || mark&^0xffffff == realip.Mark)
}

// conntrack reads /proc/net/nf_conntrack and groups connections by forward.
func conntrack() map[int]map[string]*Client {
	out := map[int]map[string]*Client{}
	f, err := os.Open("/proc/net/nf_conntrack")
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		var src string
		var bytes []int64
		mark := int64(-1)
		for _, w := range strings.Fields(sc.Text()) {
			k, v, ok := strings.Cut(w, "=")
			if !ok {
				continue
			}
			switch k {
			case "src":
				if src == "" {
					src = v
				}
			case "bytes":
				n, _ := strconv.ParseInt(v, 10, 64)
				bytes = append(bytes, n)
			case "mark":
				mark, _ = strconv.ParseInt(v, 10, 64)
			}
		}
		if !ours(mark) || src == "" {
			continue
		}
		id := int(mark & 0xffffff)
		m := out[id]
		if m == nil {
			m = map[string]*Client{}
			out[id] = m
		}
		c := m[src]
		if c == nil {
			c = &Client{IP: src}
			m[src] = c
		}
		c.Conns++
		if len(bytes) == 2 {
			c.Tx += bytes[0]
			c.Rx += bytes[1]
		}
	}
	return out
}

// PeerConns counts the open connections of each forward by the address they
// were sent to (the exit's tunnel address).
func PeerConns() map[int]map[string]int {
	out := map[int]map[string]int{}
	f, err := os.Open("/proc/net/nf_conntrack")
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if strings.Contains(line, "TIME_WAIT") || strings.Contains(line, "CLOSE") {
			continue
		}
		var srcs []string
		mark := int64(-1)
		for _, w := range strings.Fields(line) {
			k, v, ok := strings.Cut(w, "=")
			if !ok {
				continue
			}
			switch k {
			case "src":
				srcs = append(srcs, v)
			case "mark":
				mark, _ = strconv.ParseInt(v, 10, 64)
			}
		}
		if !ours(mark) || len(srcs) < 2 {
			continue
		}
		id := int(mark & 0xffffff)
		if out[id] == nil {
			out[id] = map[string]int{}
		}
		out[id][srcs[1]]++
	}
	return out
}
