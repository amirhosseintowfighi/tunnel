package carrier

// Carriers made of kernel interfaces: golden-gre, vxlan, gre, 6to4, 4in6.

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"lane/internal/config"
	"lane/internal/ipsec"
	"lane/internal/ops"
)

// Preflight tells why a carrier cannot run on this machine, before anything is
// set up: missing kernel modules and programs. nil means nothing is known to
// be missing. It needs root.
func Preflight(proto, wire string) error {
	if _, err := os.Stat("/dev/net/tun"); err != nil {
		return errors.New("there is no /dev/net/tun: enable TUN/TAP in the control panel of the VPS, or run: modprobe tun")
	}
	if proto == config.LinkProto {
		if _, err := exec.LookPath("nft"); err != nil {
			return errors.New("nftables is missing, and a link needs its rules")
		}
		if proto = wire; wire == "wss" {
			return nil
		}
	}
	switch proto {
	case "vxlan", "gre":
		return ops.CanLink(proto)
	case "4in6":
		return ops.CanLink("ip6gre")
	case "6to4":
		if err := ops.CanLink("sit"); err != nil {
			return err
		}
		return ops.CanLink("ip6gre")
	case "ipsec":
		return ipsec.Check(ipsec.OS{}, wire)
	case "golden-gre":
		if _, err := FindBin("golden-gre-relay"); err != nil {
			return errors.New("Golden-GRE is not installed (it ships in the FastLane release; reinstall with install.sh)")
		}
		if !ops.HasModule("fou") {
			return ops.MissingModule("fou")
		}
		return ops.CanLink("gre")
	case "khaymali":
		_, err := FindBin("khaymali")
		return err
	case "lightway":
		_, err := FindBin("lightway-server")
		return err
	}
	return nil
}

// shellConf writes names and values for a file that a shell reads with ".".
// Every value is quoted: whatever is in it, nothing of it is run.
func shellConf(kv ...string) string {
	var b strings.Builder
	b.WriteString(ops.GoldenGREMark + "\n")
	for i := 0; i+1 < len(kv); i += 2 {
		b.WriteString(kv[i] + "=" + ops.ShellQuote(kv[i+1]) + "\n")
	}
	return b.String()
}

// goldenName is fl and the number on the entry, fs and the number on the exit: a
// server that is both must not write one over the other.
func goldenName(dev string, idx int) string { return fmt.Sprintf("%.2s%d", dev, idx) }

// Golden-GRE is configured through its own files and scripts
// (/etc/golden-gre/<name>.conf, golden-gre-up.sh / -relay.sh / -down.sh).
func goldenGRE(ctx context.Context, idx int, dev, local, remote, tunCIDR, facade string, greKey int, secret string, lg Logf) error {
	name := goldenName(dev, idx)
	up, err := FindBin("golden-gre-up.sh")
	if err != nil {
		return errors.New("Golden-GRE is not installed (it ships in the FastLane release; reinstall with install.sh)")
	}
	relay, err := FindBin("golden-gre-relay.sh")
	if err != nil {
		return err
	}
	down, _ := FindBin("golden-gre-down.sh")
	relayBin, err := FindBin("golden-gre-relay")
	if err != nil {
		return err
	}
	if local, err = ipv4(local); err != nil {
		return fmt.Errorf("golden-gre local address: %w", err)
	}
	if remote, err = ipv4(remote); err != nil {
		return fmt.Errorf("golden-gre remote address: %w", err)
	}
	keyfile := "/etc/golden-gre/" + name + ".key"
	k, err := hex.DecodeString(secret)
	if err != nil || len(k) != 32 {
		return errors.New("golden-gre: bad shared key")
	}
	if err := writeFile(keyfile, string(k), 0o600); err != nil {
		return err
	}
	vars := []string{"DEV", dev, "LOCAL_PUB", local, "REMOTE_PUB", remote, "TUN_ADDR", tunCIDR, "FACADE", facade}
	if facade == "icmp" {
		vars = append(vars, "ICMP_TYPE", "8")
	}
	conf := shellConf(append(vars, "DNS_PORT", "5300", "GRE_KEY", fmt.Sprint(greKey), "RELAY_PORT", fmt.Sprint(5600+idx),
		"FOU_PORT", fmt.Sprint(5900+idx), "KEYFILE", keyfile, "MTU", "1380")...)
	if err := writeFile("/etc/golden-gre/"+name+".conf", conf, 0o600); err != nil {
		return err
	}
	pre := func() {
		if out, err := exec.Command(up, name).CombinedOutput(); err != nil {
			lg("golden-gre-up: %v %s", err, strings.TrimSpace(string(out)))
		}
		// The script drops every echo reply to the peer, so that the kernel
		// does not answer the relay's requests. On the exit that also drops
		// what the other ICMP carriers send, and there the kernel's answers
		// are already off (see prepareExit).
		if facade == "icmp" && strings.HasPrefix(dev, "fs") {
			ops.Run("iptables", "-D", "OUTPUT", "-s", local, "-d", remote, "-p", "icmp", "--icmp-type", "0", "-m", "comment", "--comment", "golden-gre:"+name, "-j", "DROP")
		}
	}
	post := func() {
		if down != "" {
			exec.Command(down, name).Run()
		}
	}
	spawn(ctx, func() { supervise(ctx, lg, []string{"GOLDEN_GRE_RELAY=" + relayBin}, pre, post, relay, name) })
	return nil
}

func kernelLink(ctx context.Context, proto, dev, local, remote string, port, id int, cidr string, mtu int, lg Logf) error {
	var err error
	if remote, err = ipv4(remote); err != nil {
		return err
	}
	if local == "" {
		local = localSrcFor(remote)
	}
	ops.Run("ip", "link", "del", dev)
	switch proto {
	case "vxlan":
		_, err = ops.Run("ip", "link", "add", dev, "type", "vxlan", "id", fmt.Sprint(id), "remote", remote, "local", local, "dstport", fmt.Sprint(port), "nolearning")
	case "gre":
		_, err = ops.Run("ip", "link", "add", dev, "type", "gre", "remote", remote, "local", local, "key", fmt.Sprint(id), "ttl", "64")
	}
	if err != nil {
		return ops.ExplainLink(proto, err)
	}
	if err = ops.SetupTun(dev, cidr, mtu); err != nil {
		return err
	}
	spawn(ctx, func() { <-ctx.Done(); ops.Run("ip", "link", "del", dev) })
	return nil
}

// ula returns the two private IPv6 /64 endpoints 6to4 uses for GRE key k.
func ula(k int) (exit6, entry6 string) {
	return fmt.Sprintf("fd77:%x::1", k&0xffff), fmt.Sprintf("fd77:%x::2", k&0xffff)
}

// sixToFour carries GRE over a private IPv6 /64 that itself rides inside IPv4
// protocol 41 (a sit tunnel), for paths that drop protocol 47 but pass 41.
// The ip6gre device keeps the inner IPv4 /30, so the stack above is unchanged.
func sixToFour(ctx context.Context, dev, localV4, remoteV4, cidr string, greKey int, entrySide bool, lg Logf) error {
	var err error
	if localV4, err = ipv4(localV4); err != nil {
		return err
	}
	if remoteV4, err = ipv4(remoteV4); err != nil {
		return err
	}
	sit := dev + "s"
	exit6, entry6 := ula(greKey)
	local6, remote6 := exit6, entry6
	if entrySide {
		local6, remote6 = entry6, exit6
	}
	ops.Run("ip", "link", "del", dev)
	ops.Run("ip", "link", "del", sit)
	if _, err = ops.Run("ip", "link", "add", sit, "type", "sit", "local", localV4, "remote", remoteV4, "ttl", "64"); err != nil {
		return ops.ExplainLink("sit", err)
	}
	if _, err = ops.Run("ip", "addr", "add", local6+"/64", "dev", sit); err != nil {
		return err
	}
	if _, err = ops.Run("ip", "link", "set", sit, "up"); err != nil {
		return err
	}
	if _, err = ops.Run("ip", "link", "add", dev, "type", "ip6gre", "local", local6, "remote", remote6, "ttl", "64", "encaplimit", "none"); err != nil {
		return ops.ExplainLink("ip6gre", err)
	}
	if err = ops.SetupTun(dev, cidr, 1280); err != nil {
		return err
	}
	noGSO(dev)
	spawn(ctx, func() { <-ctx.Done(); ops.Run("ip", "link", "del", dev); ops.Run("ip", "link", "del", sit) })
	return nil
}

// noGSO makes the kernel hand dev single packets. Several virtual network cards
// mangle large segments that sit inside two tunnel headers: pings pass, data
// does not.
func noGSO(dev string) { ops.Run("ip", "link", "set", dev, "gso_max_segs", "1") }

// fourInSix carries GRE (ip6gre) directly between the two servers' public IPv6
// addresses, for when the IPv4 path is blocked or slow but IPv6 works.
func fourInSix(ctx context.Context, dev, local6, remote6, cidr string, lg Logf) error {
	if local6 == "" || remote6 == "" {
		return errors.New("4in6 needs both servers' public IPv6 addresses")
	}
	ops.Run("ip", "link", "del", dev)
	if _, err := ops.Run("ip", "link", "add", dev, "type", "ip6gre", "local", local6, "remote", remote6, "ttl", "64", "encaplimit", "none"); err != nil {
		return ops.ExplainLink("ip6gre", err)
	}
	if err := ops.SetupTun(dev, cidr, 1280); err != nil {
		return err
	}
	noGSO(dev)
	spawn(ctx, func() { <-ctx.Done(); ops.Run("ip", "link", "del", dev) })
	return nil
}
