// Package six carries IPv6 through a tunnel that knows only IPv4.
//
// Every carrier already carries any IPv4 packet between its two tunnel
// addresses, so IPv6 travels as the kernel's own 6in4 link (sit) between them.
// No carrier needs to know, and one that carries IPv4 carries IPv6. The link is
// tied to the tunnel's interface: without the tunnel its packets go nowhere,
// never out of the server unprotected.
//
// The addresses are made from the tunnel's: 10.77.1.2 is fd66:6c61:7374::a4d:102.
package six

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"lane/internal/ops"
)

// MTU is the smallest that IPv6 allows. It is more than a tunnel takes in one
// piece, so a full packet travels in two; MSS keeps TCP below that.
const (
	MTU = 1280
	MSS = 1120 // 1200 of the tunnel, less 20 (IPv4), 40 (IPv6) and 20 (TCP)
)

// Net holds the addresses of all tunnels.
var Net = netip.MustParsePrefix("fd66:6c61:7374::/96")

// Private is the nftables set of the sources that are never passed on as a
// client's own: no client on the internet has them. 2000::/3 is everything that
// the internet uses; the parts of it that can hide an IPv4 address (6to4,
// Teredo) stay out.
const Private = "{ ::-1fff:ffff:ffff:ffff:ffff:ffff:ffff:ffff, 2001::/32, 2002::/16, 4000::-ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff }"

// Addr is the IPv6 address that goes with a tunnel's IPv4 address ("" = not one).
func Addr(v4 string) string {
	a, err := netip.ParseAddr(v4)
	if err != nil || !a.Is4() {
		return ""
	}
	b, q := Net.Addr().As16(), a.As4()
	copy(b[12:], q[:])
	return netip.AddrFrom16(b).String()
}

// Subnet is the part of Net that belongs to the exit with that number.
func Subnet(index int) string {
	b := Net.Addr().As16()
	binary.BigEndian.PutUint32(b[12:], 10<<24|77<<16|uint32(index&0xff)<<8)
	return netip.PrefixFrom(netip.AddrFrom16(b), 120).String()
}

// Name is the link's interface for a tunnel's: fl1kh -> fl6-1kh, fskh -> fs6-kh.
func Name(dev string) string {
	if len(dev) < 3 {
		return ""
	}
	return dev[:2] + "6-" + dev[2:]
}

var ours = regexp.MustCompile(`^f[ls]6-[a-z0-9]+$`)

// Links lists the links that are there now.
func Links() []string {
	d, _ := filepath.Glob("/sys/class/net/f[ls]6-*")
	var out []string
	for _, p := range d {
		if n := filepath.Base(p); ours.MatchString(n) {
			out = append(out, n)
		}
	}
	return out
}

// Supported says whether this kernel has IPv6 at all.
func Supported() bool {
	_, err := os.Stat("/proc/sys/net/ipv6")
	return err == nil
}

func number(path string) int {
	b, _ := os.ReadFile(path)
	n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return n
}

// Up makes the link over dev, or leaves the one that is right already.
func Up(dev, local, remote string) error {
	if !Supported() {
		return fmt.Errorf("the kernel of this server has no IPv6")
	}
	name, addr := Name(dev), Addr(local)
	parent, err := net.InterfaceByName(dev)
	if err != nil {
		return err
	}
	if name == "" || addr == "" || Addr(remote) == "" {
		return fmt.Errorf("bad tunnel %s %s %s", dev, local, remote)
	}
	// A tunnel that was made anew has another number; a link to the old one is dead.
	if i, err := net.InterfaceByName(name); err == nil && i.Flags&net.FlagUp != 0 &&
		number("/sys/class/net/"+name+"/iflink") == parent.Index && has(i, addr) && other(name) == remote {
		return nil
	}
	Down(dev)
	if _, err := ops.Run("ip", "link", "add", name, "type", "sit", "local", local, "remote", remote, "dev", dev, "ttl", "inherit", "nopmtudisc"); err != nil {
		return ops.ExplainLink("sit", err)
	}
	err = func() error {
		// many servers have IPv6 switched off; this link needs it
		os.WriteFile("/proc/sys/net/ipv6/conf/"+name+"/disable_ipv6", []byte("0"), 0o644)
		if _, err := ops.Run("ip", "link", "set", name, "mtu", strconv.Itoa(MTU), "up"); err != nil {
			return err
		}
		_, err := ops.Run("ip", "addr", "add", addr+"/126", "dev", name, "nodad")
		return err
	}()
	if err != nil {
		Down(dev)
	}
	return err
}

// other is the IPv4 address at the other end of a link.
func other(name string) string {
	b, _ := hex.DecodeString(strings.ReplaceAll(strings.TrimSpace(read("/sys/class/net/"+name+"/broadcast")), ":", ""))
	a, _ := netip.AddrFromSlice(b)
	return a.String()
}

func has(i *net.Interface, addr string) bool {
	as, _ := i.Addrs()
	for _, a := range as {
		if strings.HasPrefix(a.String(), addr+"/") {
			return true
		}
	}
	return false
}

// Down removes the link over dev.
func Down(dev string) {
	if n := Name(dev); n != "" {
		if _, err := os.Stat("/sys/class/net/" + n); err == nil {
			exec.Command("ip", "link", "del", n).Run()
		}
	}
}

// Cleanup removes every link, also those of a run that was killed.
func Cleanup() {
	for _, n := range Links() {
		exec.Command("ip", "link", "del", n).Run()
	}
}

// Forward lets the kernel pass IPv6 packets on. By itself that would make it
// ignore router advertisements, which is where many servers have their own IPv6
// route from: those interfaces are told to go on listening first.
func Forward() error { return forwardIn("/proc/sys/net/ipv6/conf") }

func forwardIn(conf string) error {
	if strings.TrimSpace(read(conf+"/all/forwarding")) == "1" {
		return nil
	}
	fs, _ := filepath.Glob(conf + "/*/accept_ra")
	for _, f := range fs {
		if strings.TrimSpace(read(f)) == "1" {
			if err := os.WriteFile(f, []byte("2"), 0o644); err != nil {
				return err
			}
		}
	}
	return os.WriteFile(conf+"/all/forwarding", []byte("1"), 0o644)
}

func read(f string) string { b, _ := os.ReadFile(f); return string(b) }

// Outside says whether this server reaches the IPv6 internet, by its routes.
// Nothing is sent.
func Outside() bool {
	c, err := net.Dial("udp6", "[2001:4860::1]:9")
	if err != nil {
		return false
	}
	defer c.Close()
	a := c.LocalAddr().(*net.UDPAddr).AddrPort().Addr()
	return a.IsGlobalUnicast() && !a.IsPrivate()
}
