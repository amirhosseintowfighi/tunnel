package forward

// Protocols without ports, like GRE and ESP. A packet of one of them says
// nothing but its addresses, so the network it comes from decides where it goes:
// such a forward always names its clients' networks, and packets from elsewhere
// are treated as if it did not exist.

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"lane/internal/config"
	"lane/internal/ct"
	"lane/internal/realip"
)

const (
	protoICMP   = 1
	protoICMPv6 = 58

	// L2TP is a choice in the panel for what a VPN with L2TP over IPsec needs.
	L2TP      = "l2tp-ipsec"
	l2tpPorts = "500,1701,4500"
)

// ipProtos are the protocols that can be sent on, with their names. A protocol
// that servers use among themselves on one network has no place here.
var ipProtos = []struct {
	n    uint8
	name string
}{
	{protoICMP, "icmp"}, {4, "ipip"}, {41, "6in4"}, {47, "gre"}, {50, "esp"}, {51, "ah"}, {protoICMPv6, "icmpv6"},
	{97, "etherip"}, {108, "ipcomp"}, {115, "l2tpv3"}, {132, "sctp"}, {136, "udplite"}, {137, "mpls"},
}

// protoNum reads a name or number of ipProtos.
func protoNum(s string) (uint8, bool) {
	for _, p := range ipProtos {
		if s == p.name || s == strconv.Itoa(int(p.n)) {
			return p.n, true
		}
	}
	return 0, false
}

// Norm writes the protocols of f in one way: the choice L2TP in full, a number
// that has a name by its name.
func Norm(f *config.Forward) {
	if f.Proto == L2TP {
		f.Proto, f.Ports, f.To, f.IPProtos = "udp", l2tpPorts, 0, []string{"esp"}
	}
	for i, s := range f.IPProtos {
		s = strings.ToLower(strings.TrimSpace(s))
		for _, p := range ipProtos {
			if s == strconv.Itoa(int(p.n)) {
				s = p.name
			}
		}
		f.IPProtos[i] = s
	}
}

// Name is how lists and messages call f.
func Name(f config.Forward) string {
	if len(f.IPProtos) == 0 {
		return f.Ports
	}
	s := strings.Join(f.IPProtos, "+")
	if f.Ports != "" {
		s = f.Ports + "+" + s
	}
	return s
}

func validateRaw(f config.Forward) error {
	if len(f.IPProtos) == 0 {
		if f.Proto == "ip" {
			return errors.New("choose at least one IP protocol")
		}
		return nil
	}
	if f.Proto == "ip" && f.Ports != "" {
		return errors.New("IP protocols have no ports: leave the ports empty")
	}
	if len(f.IPProtos) > len(ipProtos) {
		return errors.New("too many IP protocols")
	}
	seen := map[uint8]bool{}
	for _, s := range f.IPProtos {
		n, ok := protoNum(s)
		switch {
		case !ok:
			return fmt.Errorf("IP protocol %.20q cannot be forwarded", s)
		case seen[n]:
			return fmt.Errorf("IP protocol %s is there twice", s)
		case n == protoICMP && !f.V4() || n == protoICMPv6 && !f.V6():
			return fmt.Errorf("%s: the port does not listen on that kind of address", s)
		}
		seen[n] = true
	}
	if f.ClientIP == "proxy_v2" {
		return errors.New("the PROXY protocol works with TCP only")
	}
	if len(f.AllowFrom) == 0 {
		return errors.New("IP protocols are only forwarded from networks that you name: fill in the allowed networks")
	}
	for _, s := range f.AllowFrom {
		p, err := netip.ParsePrefix(s)
		if err != nil {
			return err
		}
		if least := map[bool]int{true: 8, false: 16}[p.Addr().Is4()]; p.Bits() < least {
			return fmt.Errorf("allowed network %s is too large for IP protocols (/%d at most)", s, least)
		}
	}
	if f.To != 0 || slices.ContainsFunc(f.Members, func(m config.Member) bool { return m.Port != 0 }) {
		return errors.New("a different destination port does not work together with IP protocols")
	}
	if f.Mode == "balance" || f.Mode == "least" {
		return errors.New("IP protocols need a pool that keeps a client on one exit: failover, sticky or latency")
	}
	return nil
}

// rawOverlap reports whether a and b want the same protocol from the same clients.
func rawOverlap(a, b config.Forward) bool {
	same := slices.ContainsFunc(a.IPProtos, func(x string) bool {
		n, _ := protoNum(x)
		return slices.ContainsFunc(b.IPProtos, func(y string) bool { m, _ := protoNum(y); return m == n })
	})
	return same && slices.ContainsFunc(a.AllowFrom, func(x string) bool {
		p, err := netip.ParsePrefix(x)
		return err == nil && slices.ContainsFunc(b.AllowFrom, func(y string) bool {
			q, err := netip.ParsePrefix(y)
			return err == nil && p.Overlaps(q)
		})
	})
}

// rawRules are the rules that lead to the chain of f. The packets of the tunnels
// themselves are not touched: those inside them, and those that an exit sends to
// this server for a tunnel that is made of the same protocol.
func (fam family) rawRules(f config.Forward, only string, exits []string) (out []string) {
	from := fam.allowed(f.AllowFrom)
	if len(from) == 0 {
		return nil
	}
	head := fmt.Sprintf(`%siifname != "fl*" %s saddr { %s } `, only, fam.ip, strings.Join(from, ", "))
	var own []string
	for _, s := range exits {
		if a, err := netip.ParseAddr(s); err == nil && a.Is4() == (fam.ip == "ip") {
			own = append(own, a.String())
		}
	}
	if len(own) > 0 {
		slices.Sort(own)
		head += fmt.Sprintf("%s saddr != { %s } ", fam.ip, strings.Join(slices.Compact(own), ", "))
	}
	head += "fib daddr type local "
	var nums []string
	for _, s := range f.IPProtos {
		switch n, ok := protoNum(s); {
		case !ok:
		case n == protoICMP || n == protoICMPv6:
			// Only pings. The rest of ICMP belongs to other connections, and
			// IPv6 finds its neighbours with it.
			if (n == protoICMP) == (fam.ip == "ip") {
				out = append(out, fmt.Sprintf("%smeta l4proto %d %s type echo-request jump r_%d", head, n, map[bool]string{true: "icmp", false: "icmpv6"}[n == protoICMP], f.ID))
			}
		default:
			nums = append(nums, strconv.Itoa(int(n)))
		}
	}
	if len(nums) > 0 {
		out = append(out, fmt.Sprintf("%smeta l4proto { %s } jump r_%d", head, strings.Join(nums, ", "), f.ID))
	}
	return out
}

// Stale picks the connections without TCP that no longer go where the rules say:
// to a tunnel that is down or an exit that the forward does not use, from a client
// that is no longer allowed, or of a forward that was removed. The kernel looks at
// the rules only for the first packet, and for a VPN that may have been days ago.
// up holds, by forward, the tunnel addresses that work; forwards that are closed
// or have no way now are left out of it, and theirs stay.
func Stale(fs []ct.Flow, forwards []config.Forward, routes map[int]Route, up map[int][]string) (out []ct.Flow) {
	byID := map[int]config.Forward{}
	for _, f := range forwards {
		byID[f.ID] = f
	}
	for _, c := range fs {
		if c.Proto == 0 || c.Proto == 6 || !c.Peer.IsValid() {
			continue
		}
		id, peer := int(c.Mark&0xffffff), c.Peer.String()
		f, ok := byID[id]
		peers, open := up[id]
		r := routes[id]
		mark := uint32(markBase)
		if f.ClientIP != "" {
			mark = realip.Mark
		}
		// the exit may have agreed to clients' addresses, or taken that back
		own := slices.Contains(r.Real, peer) || slices.Contains(r.Real6, peer)
		other := f.ClientIP != "" && c.As.IsValid() && passed(c.Src) && (peer == r.Peer || peer == r.Peer6 || own) && own != (c.As == c.Src)
		switch {
		case !ok, !allows(f, c.Src), c.Mark&^0xffffff != mark, open && !slices.Contains(peers, peer), other:
			out = append(out, c)
		}
	}
	return out
}

// passed reports whether the rules let the exit see a, see Render.
func passed(a netip.Addr) bool {
	if a.Is6() {
		return v6Global.Contains(a) && !slices.ContainsFunc(v6Not, func(p netip.Prefix) bool { return p.Contains(a) })
	}
	return !slices.ContainsFunc(strings.Split(strings.Trim(realip.Private, "{ }"), ", "), func(s string) bool {
		p, err := netip.ParsePrefix(s)
		return err == nil && p.Contains(a)
	})
}

var (
	v6Global = netip.MustParsePrefix("2000::/3")
	v6Not    = []netip.Prefix{netip.MustParsePrefix("2001::/32"), netip.MustParsePrefix("2002::/16")}
)

// allows reports whether the allowed networks of f hold a; none hold everyone.
func allows(f config.Forward, a netip.Addr) bool {
	return len(f.AllowFrom) == 0 || slices.ContainsFunc(f.AllowFrom, func(s string) bool {
		p, err := netip.ParsePrefix(s)
		return err == nil && p.Contains(a)
	})
}

// Missed picks, from the connections that are not ours, those that came to this
// server itself before there was a forward for them. Only forwards with IP
// protocols are looked at: their clients send without a pause and from one port.
func Missed(fs []ct.Flow, forwards []config.Forward, routes map[int]Route, up map[int][]string) (out []ct.Flow) {
	local := map[netip.Addr]bool{}
	as, _ := net.InterfaceAddrs()
	for _, a := range as {
		if p, err := netip.ParsePrefix(a.String()); err == nil {
			local[p.Addr().Unmap()] = true
		}
	}
	for _, c := range fs {
		if c.Mark != 0 || c.Dst != c.Peer || !local[c.Dst] || local[c.Src] {
			continue
		}
		if slices.ContainsFunc(forwards, func(f config.Forward) bool {
			return len(f.IPProtos) > 0 && len(up[f.ID]) > 0 && allows(f, c.Src) && !slices.Contains(routes[f.ID].Exits, c.Src.String()) && takes(f, c)
		}) {
			out = append(out, c)
		}
	}
	return out
}

// takes reports whether c is of a protocol or port of f.
func takes(f config.Forward, c ct.Flow) bool {
	if c.Src.Is4() && !f.V4() || c.Src.Is6() && !f.V6() {
		return false
	}
	if c.Proto == 17 {
		rs, _ := portsOf(f)
		return slices.Contains(protos(f.Proto), "udp") && slices.ContainsFunc(rs, func(r Range) bool { return int(c.Port) >= r.Lo && int(c.Port) <= r.Hi })
	}
	return slices.ContainsFunc(f.IPProtos, func(s string) bool { n, ok := protoNum(s); return ok && n == c.Proto })
}

// Reroute makes those connections start anew.
func Reroute(forwards []config.Forward, routes map[int]Route, up map[int][]string) (int, error) {
	l := Stale(flows(), forwards, routes, up)
	if slices.ContainsFunc(forwards, func(f config.Forward) bool { return len(f.IPProtos) > 0 }) {
		l = append(l, Missed(ct.Marked(0, 0xffffffff), forwards, routes, up)...)
	}
	if len(l) == 0 {
		return 0, nil
	}
	return ct.Forget(l)
}
