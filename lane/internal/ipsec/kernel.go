package ipsec

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/fnv"
	"net/netip"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"lane/internal/ops"
)

// The ways the encrypted packets travel.
const (
	WireESP = "esp" // IP protocol 50
	WireUDP = "udp" // ESP in UDP, on the port of the handshake
	WireFOU = "fou" // ESP in GRE in UDP (foo-over-udp), on the port after it
	WireMOI = "moi" // ESP in MPLS in IP (IP protocol 137)
)

// Cmd is a program with its arguments and what it reads. Keys are only ever in
// what it reads: every user of the server can see arguments.
type Cmd struct {
	Args []string
	In   string
}

// ip runs one line of ip(8).
func ip(line string) Cmd { return Cmd{[]string{"ip", "-batch", "-"}, line + "\n"} }

func mpls(line string) Cmd { return Cmd{[]string{"ip", "-f", "mpls", "-batch", "-"}, line + "\n"} }

// A System runs commands (tests have one of their own).
type System interface{ Run(Cmd) error }

// OS is the real one.
type OS struct{}

func (OS) Run(c Cmd) error {
	x := exec.Command(c.Args[0], c.Args[1:]...)
	x.Stdin = strings.NewReader(c.In)
	var out bytes.Buffer
	x.Stdout, x.Stderr = &out, &out
	if err := x.Run(); err != nil {
		what := strings.TrimSpace(out.String())
		for _, w := range strings.Fields(c.In) { // ip(8) repeats a word it does not understand
			if strings.HasPrefix(w, "0x") && len(w) > 20 {
				what = strings.ReplaceAll(what, w, "***")
			}
		}
		return fmt.Errorf("%s: %s", c.name(), what)
	}
	return nil
}

// name says which command it was, without what follows.
func (c Cmd) name() string {
	f := strings.Fields(c.In)
	if len(f) == 0 {
		return strings.Join(c.Args, " ")
	}
	return "ip " + strings.Join(f[:min(3, len(f))], " ")
}

// tx is a change of several steps, which is undone completely or not at all.
type tx struct {
	sys  System
	undo []func()
}

func (t *tx) do(c Cmd, undo ...Cmd) error {
	if err := t.sys.Run(c); err != nil {
		return err
	}
	for _, u := range undo {
		t.later(func() { t.sys.Run(u) })
	}
	return nil
}

func (t *tx) later(f func()) { t.undo = append(t.undo, f) }

func (t *tx) rollback() {
	for _, f := range slices.Backward(t.undo) {
		f()
	}
	t.undo = nil
}

// kernel is what one carrier has in the kernel.
type kernel struct {
	sys   System
	dev   string
	wire  string
	id    uint32 // of the interface, and of all that belongs to it
	base  tx     // device and policies
	under tx     // the tunnel below ESP (fou, moi)
	peer  path   // that it leads to
	in    netip.Addr
	out   netip.Addr // inner endpoints of that tunnel: ours, theirs
	port  int        // of FOU
	label int        // of MPLS, and the GRE key: the same on both sides

	sas map[sessionID][]Cmd // how to delete each session's states
}

// path is where the other side is.
type path struct {
	local, remote netip.Addr
	lport, rport  uint16 // of the handshake, which ESP in UDP shares
}

func newKernel(sys System, dev, wire, subnet string, port int, entry bool) (*kernel, error) {
	p, err := netip.ParsePrefix(subnet)
	if err != nil || !p.Addr().Is4() {
		return nil, fmt.Errorf("bad subnet %q", subnet)
	}
	h := fnv.New32a()
	h.Write([]byte(dev))
	a := p.Masked().Addr().As4()
	k := &kernel{sys: sys, dev: dev, wire: wire, id: h.Sum32() | 1, port: port + 1, sas: map[sessionID][]Cmd{},
		// The /30 of the carrier is unique on both servers, so what is made from it is, too.
		// 198.18.0.0/15 is meant for tests between two machines and never routed.
		in: netip.AddrFrom4([4]byte{198, 18, a[2], a[3] + 1}), out: netip.AddrFrom4([4]byte{198, 18, a[2], a[3] + 2}),
		label: 1000 + int(a[2])<<6 + int(a[3])>>2}
	if entry {
		k.in, k.out = k.out, k.in
	}
	k.base.sys, k.under.sys = sys, sys
	return k, nil
}

func (k *kernel) policy(verb, dir, tmpl string) Cmd {
	return ip(fmt.Sprintf("xfrm policy %s dir %s src 0.0.0.0/0 dst 0.0.0.0/0 if_id %d%s", verb, dir, k.id, tmpl))
}

func (k *kernel) tmpl(src, dst netip.Addr, spi uint32) string {
	s := fmt.Sprintf(" tmpl src %s dst %s proto esp", src, dst)
	if spi != 0 {
		s += fmt.Sprintf(" spi 0x%08x", spi)
	}
	return s + fmt.Sprintf(" reqid %d mode tunnel", k.id)
}

// up makes the device. Until there is a session it drops what is sent to it.
func (k *kernel) up(cidr string, mtu int) (err error) {
	k.clear()
	defer func() {
		if err != nil {
			k.base.rollback()
		}
	}()
	if err := k.base.do(ip(fmt.Sprintf("link add %s type xfrm if_id %d", k.dev, k.id)), ip("link del "+k.dev)); err != nil {
		return ops.ExplainLink("xfrm", err)
	}
	any := netip.IPv4Unspecified()
	for _, dir := range []string{"in", "fwd"} { // what comes out of the device was encrypted for it
		if err := k.base.do(k.policy("update", dir, k.tmpl(any, any, 0)), k.policy("delete", dir, "")); err != nil {
			return err
		}
	}
	for _, l := range []string{"addr add " + cidr + " dev " + k.dev, fmt.Sprintf("link set %s mtu %d up", k.dev, mtu)} {
		if err := k.base.do(ip(l)); err != nil {
			return err
		}
	}
	k.base.later(func() { k.sys.Run(k.policy("delete", "out", "")) })
	return nil
}

// clear removes what a killed process left behind.
func (k *kernel) clear() {
	for _, dir := range []string{"in", "fwd", "out"} {
		k.sys.Run(k.policy("delete", dir, ""))
	}
	k.sys.Run(ip(fmt.Sprintf("xfrm state deleteall reqid %d", k.id)))
	k.sys.Run(ip("link del " + k.dev))
	if k.wire == WireFOU || k.wire == WireMOI {
		k.sys.Run(ip("link del " + k.dev + "u"))
	}
}

func (k *kernel) down() {
	k.base.rollback()
	k.sys.Run(ip(fmt.Sprintf("xfrm state deleteall reqid %d", k.id)))
	k.under.rollback()
}

// ends returns the addresses that ESP runs between.
func (k *kernel) ends(p path) (local, remote netip.Addr) {
	if k.wire == WireFOU || k.wire == WireMOI {
		return k.in, k.out
	}
	return p.local, p.remote
}

// fouPorts counts the users of each FOU port: two exits may have the same.
var fouPorts = struct {
	sync.Mutex
	n map[fouKey]int
}{n: map[fouKey]int{}}

type fouKey struct {
	sys  System
	port int
}

func (k *kernel) fouPort() error {
	key := fouKey{k.sys, k.port}
	fouPorts.Lock()
	defer fouPorts.Unlock()
	if fouPorts.n[key] == 0 {
		k.sys.Run(ip(fmt.Sprintf("fou del port %d", k.port))) // of a killed process
		if err := k.sys.Run(ip(fmt.Sprintf("fou add port %d ipproto 47", k.port))); err != nil {
			return fmt.Errorf("UDP port %d for FOU: %w", k.port, err)
		}
	}
	fouPorts.n[key]++
	k.under.later(func() {
		fouPorts.Lock()
		defer fouPorts.Unlock()
		if fouPorts.n[key]--; fouPorts.n[key] == 0 {
			k.sys.Run(ip(fmt.Sprintf("fou del port %d", k.port)))
		}
	})
	return nil
}

// below makes the tunnel that ESP runs in, where the wire has one.
func (k *kernel) below(p path) (err error) {
	same := len(k.under.undo) > 0 && k.peer.local == p.local && k.peer.remote == p.remote
	if same || k.wire != WireFOU && k.wire != WireMOI {
		return nil
	}
	k.under.rollback()
	defer func() {
		if err != nil {
			k.under.rollback()
		}
	}()
	dev, t := k.dev+"u", &k.under
	// The kernel has one IPIP tunnel between two addresses, but GRE tunnels with
	// different keys: FOU and MPLS to the same exit must not both be IPIP.
	kind := map[string]string{WireFOU: "gre", WireMOI: "ipip"}[k.wire]
	add := fmt.Sprintf("link add %s type %s local %s remote %s ttl 64", dev, kind, p.local, p.remote)
	var after []Cmd
	if k.wire == WireFOU {
		t.sys.Run(Cmd{Args: []string{"modprobe", "-q", "fou"}})
		if err := k.fouPort(); err != nil {
			return err
		}
		add += fmt.Sprintf(" key %d encap fou encap-sport %d encap-dport %d", k.label, k.port, k.port)
		after = []Cmd{ip(fmt.Sprintf("addr add %s peer %s dev %s", k.in, k.out, dev)), ip("link set " + dev + " up")}
	} else {
		for _, m := range []string{"mpls_router", "mpls_iptunnel"} {
			t.sys.Run(Cmd{Args: []string{"modprobe", "-q", m}})
		}
		add += " mode mplsip"
		after = []Cmd{ip(fmt.Sprintf("addr add %s/32 dev %s", k.in, dev)), ip("link set " + dev + " up"),
			{Args: []string{"sysctl", "-qw", "net.mpls.platform_labels=1048575"}},
			{Args: []string{"sysctl", "-qw", "net.mpls.conf." + dev + ".input=1"}},
			// what the label is taken off comes in through lo, from an address that is not there
			{Args: []string{"sysctl", "-qw", "net.ipv4.conf.lo.rp_filter=2"}},
			ip(fmt.Sprintf("route replace %s/32 encap mpls %d dev %s src %s", k.out, k.label, dev, k.in))}
	}
	if err := t.do(ip(add), ip("link del "+dev)); err != nil {
		if strings.Contains(err.Error(), "File exists") {
			return fmt.Errorf("there is already an IPIP tunnel to %s on this server: %w", p.remote, err)
		}
		return ops.ExplainLink(kind, err)
	}
	for _, c := range after {
		if err := t.do(c); err != nil {
			return err
		}
	}
	if k.wire == WireMOI {
		if err := t.do(mpls(fmt.Sprintf("route replace %d dev lo", k.label)), mpls(fmt.Sprintf("route del %d", k.label))); err != nil {
			return err
		}
	}
	k.peer = p
	return nil
}

// state is the command that adds one security association.
func (k *kernel) state(src, dst netip.Addr, spi uint32, key saKeys, sport, dport uint16, life time.Duration) Cmd {
	l := fmt.Sprintf("xfrm state add src %s dst %s proto esp spi 0x%08x reqid %d mode tunnel replay-window 1024 flag esn aead rfc4106(gcm(aes)) 0x%s 128 if_id %d",
		src, dst, spi, k.id, hex.EncodeToString(key[:]), k.id)
	if k.wire == WireUDP {
		l += fmt.Sprintf(" encap espinudp %d %d 0.0.0.0", sport, dport)
	}
	// gone by itself if this process is killed and never comes back
	return ip(l + fmt.Sprintf(" limit time-hard %d", int(life.Seconds())))
}

// add puts both associations of s into the kernel. The device does not send with
// them before use is called. If a step fails, nothing of s is left.
func (k *kernel) add(s *session, p path, life time.Duration) error {
	if err := k.below(p); err != nil {
		return err
	}
	local, remote := k.ends(p)
	del := func(src, dst netip.Addr, spi uint32) Cmd {
		return ip(fmt.Sprintf("xfrm state delete src %s dst %s proto esp spi 0x%08x", src, dst, spi))
	}
	in, out := del(remote, local, s.inSPI), del(local, remote, s.outSPI)
	t := tx{sys: k.sys}
	err := t.do(k.state(remote, local, s.inSPI, s.inKey, p.rport, p.lport, life), in)
	if err == nil {
		err = t.do(k.state(local, remote, s.outSPI, s.outKey, p.lport, p.rport, life), out)
	}
	if err != nil {
		t.rollback()
		return explainESP(err)
	}
	k.sas[s.id] = []Cmd{out, in}
	return nil
}

// use makes the device send with s, in one step.
func (k *kernel) use(s *session, p path) error {
	local, remote := k.ends(p)
	return k.sys.Run(k.policy("update", "out", k.tmpl(local, remote, s.outSPI)))
}

func (k *kernel) remove(id sessionID) {
	for _, c := range k.sas[id] {
		k.sys.Run(c)
	}
	delete(k.sas, id)
}

func explainESP(err error) error {
	switch s := err.Error(); {
	case strings.Contains(s, "Requested type not found"), strings.Contains(s, "Protocol not supported"):
		return ops.MissingModule("esp4")
	case strings.Contains(s, "Requested AEAD algorithm not found"), strings.Contains(s, "Function not implemented"), strings.Contains(s, "No such file"):
		return ops.MissingModule("gcm")
	case strings.Contains(s, "Requested mode not found"):
		return ops.MissingModule("xfrm4_tunnel")
	}
	return err
}

// Check says why wire cannot run here, before anything is set up.
func Check(sys System, wire string) error {
	if err := ops.CanLink("xfrm"); err != nil {
		return err
	}
	k, err := newKernel(sys, "flcheck0", WireESP, "10.77.0.0/30", 0, true)
	if err != nil {
		return err
	}
	var s session
	s.inSPI, s.outSPI = newSPI(), newSPI()
	p := path{local: netip.MustParseAddr("192.0.2.1"), remote: netip.MustParseAddr("192.0.2.2")}
	if err := k.add(&s, p, time.Minute); err != nil {
		return err
	}
	k.remove(s.id)
	kind, mods := "", []string(nil)
	switch wire {
	case WireESP, WireUDP:
		return nil
	case WireFOU:
		kind, mods = "gre", []string{"fou"}
	case WireMOI:
		kind, mods = "ipip", []string{"mpls_router", "mpls_iptunnel"}
	default:
		return errors.New("unknown wire " + wire)
	}
	for _, m := range mods {
		if !ops.HasModule(m) {
			return ops.MissingModule(m)
		}
	}
	return ops.CanLink(kind)
}
