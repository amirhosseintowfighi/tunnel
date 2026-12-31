// Package realip lets the services on an exit see the address of the real
// client instead of the entry's tunnel address, where the exit's administrator
// allows it. The entry then sends the client's own address through the tunnel,
// and the exit
//
//   - accepts such packets only from an entry that asked for it with a signed
//     request, only to its own address in that tunnel, and never with a source
//     that is private or its own;
//   - sends the answers back into the tunnel they came from, not out of its
//     default route;
//   - for the ports the entry names, ends the connection itself and opens one to
//     the service with a PROXY protocol v2 header.
//
// Packets with any other source address are dropped on the exit, whether this
// is on or not: an entry hides its clients behind its tunnel address otherwise.
package realip

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"lane/internal/six"
)

// Mark is the top byte of the connection mark of a connection that keeps its
// client's address, on the entry and on the exit.
const (
	Mark     = 0x47000000
	MarkMask = 0xff000000
)

// Table is the exit's nftables table.
const Table = "fastlane_real"

const (
	tableBase = 7700 // routing table of a tunnel: this plus its number
	prefBase  = 9000 // and the priority of its rule
	keepFor   = 2 * time.Minute
)

// Private is the nftables set of the sources that are never passed on: no
// client on the internet has them, and services tend to trust them.
const Private = "{ 0.0.0.0/8, 10.0.0.0/8, 100.64.0.0/10, 127.0.0.0/8, 169.254.0.0/16, 172.16.0.0/12, 192.168.0.0/16, 224.0.0.0/3 }"

// Request is what an entry asks for, for the tunnel the request came through.
type Request struct {
	Want  bool     `json:"want"`
	Proxy []string `json:"proxy,omitempty"` // ports of the exit ("443", "2053-2056") that get the PROXY header
	Six   bool     `json:"six,omitempty"`   // also for clients with IPv6
}

// Answer says what the exit does now.
type Answer struct {
	On    bool     `json:"on"`    // the administrator of the exit allows it
	Ready bool     `json:"ready"` // this tunnel passes client addresses
	Proxy []string `json:"proxy,omitempty"`
	Why   string   `json:"why,omitempty"`
	Six   bool     `json:"six,omitempty"`  // the same for clients with IPv6
	Boot  string   `json:"boot,omitempty"` // changes when the exit restarts and has forgotten the requests
}

// Dev is a tunnel of the exit.
type Dev struct {
	Name, Addr, Peer string // interface, the exit's address on it, the entry's
	N                int    // number of the /30 in the exit's /24
	NoSource         string // why this carrier cannot pass other addresses ("" = it can)
	IPsec            bool   // what comes out of it was decrypted by the kernel
	v6               bool   // the link for IPv6 over a tunnel, see six
}

// six is the link for IPv6 over the tunnel d. The tunnel's own packets around it
// have the entry's address, so a carrier that replaces addresses does no harm.
func (d Dev) six() Dev {
	return Dev{Name: six.Name(d.Name), Addr: six.Addr(d.Addr), Peer: six.Addr(d.Peer), N: d.N, IPsec: d.IPsec, v6: true}
}

type wish struct {
	at    time.Time
	proxy []string
}

type devState struct {
	Dev
	want  map[string]wish // by the entry's pin
	proxy []string        // what the rules hold now
	port  int             // of the local listener
	stop  func()          // ends it and its connections
}

// Exit is the exit's side. It outlives a reload of the configuration.
type Exit struct {
	logf func(string, ...any)
	run  func(stdin, name string, arg ...string) error
	boot string
	own  func(v6 bool) string // this server's own address, for services on every address
	six  sixOps

	mu       sync.Mutex
	on       bool
	index    int
	reserved []int
	devs     map[string]*devState
	links    map[string]*link // for IPv6, by the tunnel's interface
}

func command(stdin, name string, arg ...string) error {
	c := exec.Command(name, arg...)
	c.Stdin = strings.NewReader(stdin)
	if out, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %v: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// ownAddr is the address the kernel uses towards the internet. Nothing is sent.
func ownAddr(v6 bool) string {
	network, to := "udp4", "192.0.2.1:9"
	if v6 {
		network, to = "udp6", "[2001:4860::1]:9"
	}
	c, err := net.Dial(network, to)
	if err != nil {
		return ""
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP.String()
}

func New(logf func(string, ...any)) *Exit {
	return &Exit{logf: logf, boot: rand.Text(), run: command, own: ownAddr, six: kernelSix, devs: map[string]*devState{}, links: map[string]*link{}}
}

// Cleanup removes the routes and rules of an exit that was killed.
func Cleanup() {
	for _, fam := range []string{"-4", "-6"} {
		exec.Command("nft", "delete", "table", nftFamily(fam == "-6"), Table).Run()
		out, _ := exec.Command("ip", fam, "rule", "show").Output()
		for _, n := range staleRules(string(out)) {
			exec.Command("ip", fam, "rule", "del", "pref", strconv.Itoa(prefBase+n)).Run()
			exec.Command("ip", fam, "route", "flush", "table", strconv.Itoa(tableBase+n)).Run()
		}
	}
	exec.Command("nft", "delete", "table", "ip6", natTable).Run()
	six.Cleanup()
}

func nftFamily(v6 bool) string {
	if v6 {
		return "ip6"
	}
	return "ip"
}

// staleRules finds the numbers of our rules in the output of "ip rule show".
func staleRules(out string) []int {
	var ns []int
	for _, l := range strings.Split(out, "\n") {
		var pref, mark, table int
		if _, err := fmt.Sscanf(l, "%d:\tfrom all fwmark 0x%x lookup %d", &pref, &mark, &table); err != nil {
			continue
		}
		if n := pref - prefBase; n >= 0 && n < 64 && mark == Mark|(n+1) && table == tableBase+n {
			ns = append(ns, n)
		}
	}
	return ns
}

// Configure sets what the config says and loads the rules. reserved are ports
// that never get a PROXY header.
func (x *Exit) Configure(on bool, index int, reserved ...int) error {
	x.mu.Lock()
	defer x.mu.Unlock()
	if index != x.index {
		x.reset()
		x.dropLinks()
	}
	x.on, x.index, x.reserved = on, index, reserved
	if !on {
		x.reset()
	}
	return x.load(time.Now())
}

func (x *Exit) reset() {
	for _, d := range x.devs {
		x.unroute(d)
	}
	x.devs = map[string]*devState{}
}

// Close removes the rules and ends the connections with a PROXY header.
func (x *Exit) Close() {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.reset()
	x.dropLinks()
	x.run("", "nft", "delete", "table", "ip", Table)
}

// Handle answers the entry with that pin, which asked through d.
func (x *Exit) Handle(d Dev, pin string, in json.RawMessage) (Answer, error) {
	a, err := x.handle(d, pin, in)
	a.Boot = x.boot
	return a, err
}

func (x *Exit) handle(d Dev, pin string, in json.RawMessage) (Answer, error) {
	var q Request
	if err := json.Unmarshal(in, &q); err != nil {
		return Answer{}, errors.New("bad request")
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if !x.on {
		return Answer{Why: "off"}, nil
	}
	a := Answer{On: true, Why: d.NoSource}
	ports, err := cleanPorts(q.Proxy, x.reserved)
	if err != nil {
		return a, err
	}
	if d.NoSource == "" {
		if a.Proxy, err = x.pass(d, pin, q.Want, ports); err != nil {
			return a, err
		}
		a.Ready = q.Want
	}
	if six := d.six(); q.Six && q.Want && x.links[d.Name] != nil {
		p, err := x.pass(six, pin, true, ports)
		if err != nil {
			x.logf("real client addresses over IPv6: %v", err) // IPv4 works without it
		} else {
			a.Six = true
			if a.Proxy == nil {
				a.Proxy = p
			}
		}
	} else if x.devs[six.Name] != nil {
		if _, err := x.pass(six, pin, false, nil); err != nil {
			return a, err
		}
	}
	return a, nil
}

// pass begins or ends to take the clients' own addresses from d, for one entry.
// It returns the ports that get a PROXY header.
func (x *Exit) pass(d Dev, pin string, want bool, ports []string) ([]string, error) {
	now := time.Now()
	st := x.devs[d.Name]
	if st == nil {
		st = &devState{Dev: d, want: map[string]wish{}}
	}
	st.Dev = d
	if want {
		st.want[pin] = wish{now, ports}
	} else {
		delete(st.want, pin)
	}
	if len(st.want) == 0 {
		if x.devs[d.Name] != nil {
			delete(x.devs, d.Name)
			x.unroute(st)
			return nil, x.load(now)
		}
		return nil, nil
	}
	x.devs[d.Name] = st
	// Every time: an interface that was made anew has lost its route.
	if err := x.route(st); err != nil {
		return nil, err
	}
	if len(ports) > 0 && st.port == 0 {
		ctx, stop := context.WithCancel(context.Background())
		var err error
		if st.port, err = listen(ctx, st.Addr); err != nil {
			stop()
			return nil, err
		}
		st.stop = stop
	}
	if !slices.Equal(st.proxy, st.union(now)) || st.proxy == nil {
		if err := x.load(now); err != nil {
			return nil, err
		}
	}
	return st.proxy, nil
}

// union is every port that an entry asked for lately.
func (d *devState) union(now time.Time) []string {
	out := []string{}
	for pin, w := range d.want {
		if now.Sub(w.at) > keepFor {
			delete(d.want, pin)
			continue
		}
		out = append(out, w.proxy...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// cleanPorts checks the ports an entry asks for. Reserved ones are left out, and
// the entry sees that in the answer: one bad port must not stop the others.
func cleanPorts(in []string, reserved []int) ([]string, error) {
	if len(in) > 256 {
		return nil, errors.New("too many ports")
	}
	var out []string
	for _, s := range in {
		lo, hi, isRange := strings.Cut(s, "-")
		a, err := strconv.ParseUint(lo, 10, 16)
		b := a
		if err == nil && isRange {
			b, err = strconv.ParseUint(hi, 10, 16)
		}
		if err != nil || a == 0 || b < a {
			return nil, fmt.Errorf("bad port %.20q", s)
		}
		if slices.ContainsFunc(reserved, func(r int) bool { return uint64(r) >= a && uint64(r) <= b }) {
			continue
		}
		if s = strconv.Itoa(int(a)); b > a {
			s += "-" + strconv.Itoa(int(b))
		}
		out = append(out, s)
	}
	return out, nil
}

func (d Dev) mark() string  { return fmt.Sprintf("0x%08x", Mark|(d.N+1)) }
func (d Dev) table() string { return strconv.Itoa(tableBase + d.N) }

func (d Dev) fam() string {
	if d.v6 {
		return "-6"
	}
	return "-4"
}

func (x *Exit) route(d *devState) error {
	t, fam := d.table(), d.fam()
	// The address of a client is not reachable through the tunnel by the main
	// table, which a strict check would refuse. Loose is only for this tunnel;
	// the rules check the source instead. (IPv6 has no such check.)
	if !d.v6 {
		x.run("", "sysctl", "-qw", "net.ipv4.conf."+d.Name+".rp_filter=2")
	}
	if err := x.run("", "ip", fam, "route", "replace", "default", "via", d.Peer, "dev", d.Name, "onlink", "table", t); err != nil {
		return err
	}
	// without the tunnel the answers must not leave by the default route
	x.run("", "ip", fam, "route", "replace", "unreachable", "default", "metric", "4000000", "table", t)
	err := x.run("", "ip", fam, "rule", "add", "pref", strconv.Itoa(prefBase+d.N), "fwmark", d.mark(), "lookup", t)
	if err != nil && !strings.Contains(err.Error(), "File exists") {
		return err
	}
	return nil
}

func (x *Exit) unroute(d *devState) {
	if d.stop != nil {
		d.stop()
	}
	x.run("", "ip", d.fam(), "rule", "del", "pref", strconv.Itoa(prefBase+d.N))
	x.run("", "ip", d.fam(), "route", "flush", "table", d.table())
}

// load puts the rules in place. A kernel or nft without "socket wildcard" gets
// them without the one rule that needs it.
func (x *Exit) load(now time.Time) error {
	if err := x.loadFamily(now, false); err != nil {
		return err
	}
	if len(x.links) == 0 { // nor does the kernel need to know IPv6
		return nil
	}
	return x.loadFamily(now, true)
}

func (x *Exit) loadFamily(now time.Time, v6 bool) error {
	var devs []*devState
	for _, d := range x.devs {
		if d.v6 == v6 {
			devs = append(devs, d)
		}
	}
	slices.SortFunc(devs, func(a, b *devState) int { return a.N - b.N })
	for _, d := range devs {
		d.proxy = nil
	}
	own := x.own(v6)
	ports := map[string][]string{}
	for _, d := range devs {
		ports[d.Name] = d.union(now)
	}
	err := x.run(render(v6, x.index, devs, ports, own), "nft", "-f", "-")
	if err != nil && own != "" && len(devs) > 0 {
		if err = x.run(render(v6, x.index, devs, ports, ""), "nft", "-f", "-"); err == nil {
			x.logf("real client addresses: UDP services on this exit must listen on the tunnel's address (this kernel cannot tell)")
		}
	}
	if err != nil {
		return err
	}
	for _, d := range devs {
		d.proxy = ports[d.Name]
	}
	return nil
}

func render(v6 bool, index int, devs []*devState, proxy map[string][]string, own string) string {
	var in, nat, udp strings.Builder
	ip, private := nftFamily(v6), Private
	entries := fmt.Sprintf("{ 10.77.%[1]d.0/24, 10.178.%[1]d.0/24 }", index)
	// ipsec-fou has a tunnel of its own below ESP, which arrives there with an
	// address made for that. Whoever sends it needs the keys.
	below := "  ip saddr 198.18.0.0/15 meta l4proto esp return\n"
	if v6 {
		private, entries, below = six.Private, six.Subnet(index), ""
	}
	for _, d := range devs {
		to := fmt.Sprintf("iifname %q %s daddr %s", d.Name, ip, d.Addr)
		fmt.Fprintf(&in, "  %s %s saddr != %s fib saddr type != local ct mark set %s return\n", to, ip, private, d.mark())
		// What the kernel decrypted from a packet that came this way belongs to
		// an IPsec service of this server, which decides about its addresses.
		if !d.IPsec {
			fmt.Fprintf(&in, "  iifname %q meta secpath exists return\n", d.Name)
		}
		if p := proxy[d.Name]; len(p) > 0 && d.port > 0 {
			fmt.Fprintf(&nat, "  %s tcp dport { %s } dnat to %s\n", to, strings.Join(merge(p), ", "), net.JoinHostPort(d.Addr, strconv.Itoa(d.port)))
		}
		// A UDP service that listens on every address answers from the
		// server's own one; the client would not know it. This way the kernel
		// puts the right one back.
		if own != "" {
			fmt.Fprintf(&udp, "  %s ct mark %s meta l4proto udp socket wildcard 1 dnat to %s\n", to, d.mark(), own)
		}
	}
	reply := fmt.Sprintf("ct mark & 0x%08x == 0x%08x ct direction reply meta mark set ct mark", uint32(MarkMask), Mark)
	return fmt.Sprintf(`table %[9]s %[1]s {}
delete table %[9]s %[1]s
table %[9]s %[1]s {
 chain in {
  %[9]s saddr %[2]s return
%[10]s%[3]s  drop
 }
 chain pre {
  type filter hook prerouting priority mangle; policy accept;
  iifname "fs*" jump in
  iifname != "fs*" %[4]s
 }
 chain out {
  type route hook output priority mangle; policy accept;
  %[4]s
 }
 # The mark has done its work once the route is found. A tunnel of the kernel
 # (vxlan) would find the route of the packet around it with the same mark: into
 # itself.
 chain post {
  type filter hook postrouting priority mangle; policy accept;
  oifname "fs*" meta mark & 0x%08[7]x == 0x%08[8]x meta mark set 0
 }
 chain to_proxy {
  type nat hook prerouting priority dstnat - 5; policy accept;
%[5]s }
 chain to_own {
  type nat hook prerouting priority dstnat + 10; policy accept;
%[6]s }
}
`, Table, entries, in.String(), reply, nat.String(), udp.String(), uint32(MarkMask), Mark, ip, below)
}

// merge joins ranges that overlap, which nft refuses in a set.
func merge(p []string) []string {
	type r struct{ lo, hi int }
	var rs []r
	for _, s := range p {
		lo, hi, ok := strings.Cut(s, "-")
		a, _ := strconv.Atoi(lo)
		b := a
		if ok {
			b, _ = strconv.Atoi(hi)
		}
		rs = append(rs, r{a, b})
	}
	slices.SortFunc(rs, func(a, b r) int { return a.lo - b.lo })
	var out []r
	for _, x := range rs {
		if n := len(out); n > 0 && x.lo <= out[n-1].hi+1 {
			out[n-1].hi = max(out[n-1].hi, x.hi)
		} else {
			out = append(out, x)
		}
	}
	var s []string
	for _, x := range out {
		if x.lo == x.hi {
			s = append(s, strconv.Itoa(x.lo))
		} else {
			s = append(s, fmt.Sprintf("%d-%d", x.lo, x.hi))
		}
	}
	return s
}

// DevOf describes the tunnel with that /30.
func DevOf(name, addr, peer, noSource string) (Dev, error) {
	a, err := netip.ParseAddr(addr)
	if err != nil || !a.Is4() {
		return Dev{}, fmt.Errorf("bad tunnel address %q", addr)
	}
	return Dev{Name: name, Addr: addr, Peer: peer, N: int(a.As4()[3]) / 4, NoSource: noSource}, nil
}
