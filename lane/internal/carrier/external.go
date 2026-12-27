package carrier

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lane/internal/addon"
	"lane/internal/config"
	"lane/internal/ops"
	"lane/internal/raw"
	"lane/internal/secure"
	"lane/internal/tun"
	"lane/internal/web"
	"lane/internal/xray"
)

// RunDir holds generated configs for external programs.
var RunDir = "/run/fastlane"

// BinDirs are searched (in addition to PATH) for external programs.
var BinDirs = []string{"/usr/local/lib/fastlane/bin", "/usr/local/bin", "/usr/local/sbin"}

func FindBin(name string) (string, error) {
	if p, err := exec.LookPath(name); err == nil {
		return p, nil
	}
	for _, d := range BinDirs {
		p := filepath.Join(d, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("%s is not installed (looked in PATH and %s)", name, strings.Join(BinDirs, ", "))
}

// supervise runs argv until ctx ends, restarting it if it exits. pre/post run
// around every start (post also on shutdown). It returns when ctx ends.
func supervise(ctx context.Context, lg Logf, env []string, pre, post func(), argv ...string) {
	for ctx.Err() == nil {
		if pre != nil {
			pre()
		}
		cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
		cmd.Env = append(os.Environ(), env...)
		var tail tailBuf
		cmd.Stdout, cmd.Stderr = &tail, &tail
		cmd.WaitDelay = 3 * time.Second
		err := cmd.Run()
		if post != nil {
			post()
		}
		if ctx.Err() != nil {
			return
		}
		lg("%s exited: %v %s", filepath.Base(argv[0]), err, tail.String())
		select {
		case <-ctx.Done():
		case <-time.After(3 * time.Second):
		}
	}
}

type tailBuf struct{ b []byte }

func (t *tailBuf) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if len(t.b) > 600 {
		t.b = t.b[len(t.b)-600:]
	}
	return len(p), nil
}
func (t *tailBuf) String() string { return strings.TrimSpace(string(t.b)) }

func writeFile(path, data string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(data), mode)
}

func localSrc6For(host string) string {
	out, err := ops.Run("ip", "-6", "route", "get", host)
	if err != nil {
		return ""
	}
	f := strings.Fields(out)
	for i, w := range f {
		if w == "src" && i+1 < len(f) {
			return f[i+1]
		}
	}
	return ""
}

func localSrcFor(host string) string {
	out, err := ops.Run("ip", "-4", "route", "get", host)
	if err != nil {
		return ""
	}
	f := strings.Fields(out)
	for i, w := range f {
		if w == "src" && i+1 < len(f) {
			return f[i+1]
		}
	}
	return ""
}

// v4Ends returns the two outer IPv4 addresses of a kernel tunnel: this
// server's own (mine is its public address or name, which counts only if it is
// really on an interface; behind NAT the private one must be used) and peer's.
func v4Ends(mine, peer string) (local, remote string, err error) {
	if remote, err = endpointHost(peer); err != nil {
		return "", "", err
	}
	if mine != "" {
		if ip, err := endpointHost(mine); err == nil && isLocalIP(ip) {
			return ip, remote, nil
		}
	}
	if local = localSrcFor(remote); local == "" {
		return "", "", fmt.Errorf("no route to %s", remote)
	}
	return local, remote, nil
}

func isLocalIP(ip string) bool {
	as, _ := net.InterfaceAddrs()
	for _, a := range as {
		if n, ok := a.(*net.IPNet); ok && n.IP.String() == ip {
			return true
		}
	}
	return false
}

func ipv4(s string) (string, error) {
	ip := net.ParseIP(s)
	if ip == nil || ip.To4() == nil {
		return "", fmt.Errorf("%q is not an IPv4 address", s)
	}
	return ip.String(), nil
}

// ---- lightway ------------------------------------------------------------

// LightwayPKI makes a CA and a server certificate for name; returns PEMs.
func LightwayPKI(name string) (caPEM, certPEM, keyPEM string, err error) {
	ck, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return
	}
	ca := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: name + " CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(10, 0, 0), IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &ck.PublicKey, ck)
	if err != nil {
		return
	}
	caCert, _ := x509.ParseCertificate(caDER)
	sk, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return
	}
	srv := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano() + 1), Subject: pkix.Name{CommonName: name}, DNSNames: []string{name},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(10, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	sDER, err := x509.CreateCertificate(rand.Reader, srv, caCert, &sk.PublicKey, ck)
	if err != nil {
		return
	}
	kb, _ := x509.MarshalECPrivateKey(sk)
	// lightway (wolfSSL) reads PKCS#8 or SEC1; use PKCS#8 for portability
	k8, err := x509.MarshalPKCS8PrivateKey(sk)
	if err == nil {
		kb = k8
	}
	typ := "PRIVATE KEY"
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})),
		string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: sDER})),
		string(pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: kb})), nil
}

func pinOfPEM(p string) string {
	b, _ := pem.Decode([]byte(p))
	if b == nil {
		return ""
	}
	s := sha256.Sum256(b.Bytes)
	return hex.EncodeToString(s[:])
}

func lightwayClient(ctx context.Context, e config.Exit, c config.Carrier, dev, srvIP, cliIP string, lg Logf) error {
	bin, err := FindBin("lightway-client")
	if err != nil {
		return err
	}
	dir := filepath.Join(RunDir, dev)
	ca := filepath.Join(dir, "ca.crt")
	cfg := filepath.Join(dir, "client.yaml")
	mode := "udp"
	if c.Wire == "tcp" {
		mode = "tcp"
	}
	if err := writeFile(ca, c.CACert, 0o600); err != nil {
		return err
	}
	y := fmt.Sprintf(`server: %q
mode: %s
ca_cert: %q
tun_name: %s
tun_local_ip: %s
tun_peer_ip: %s
tun_dns_ip: %s
server_dn: %s
user: %s
password: %q
outside_mtu: 1500
cipher: aes256
keepalive_interval: 10s
keepalive_timeout: 30s
keepalive_continuous: true
enable_pmtud: false
route_mode: noexec
dns_config_mode: noexec
log_level: warn
`, net.JoinHostPort(e.Host, fmt.Sprint(c.Port)), mode, ca, dev, cliIP, srvIP, srvIP, c.SNI, c.LWUser, c.LWPass)
	if err := writeFile(cfg, y, 0o600); err != nil {
		return err
	}
	spawn(ctx, func() { supervise(ctx, lg, nil, nil, nil, bin, "-c", cfg) })
	spawn(ctx, func() { keepMTU(ctx, dev, 1200) })
	return nil
}

// keepMTU sets dev's MTU whenever an external program (re)creates it.
func keepMTU(ctx context.Context, dev string, mtu int) {
	for ctx.Err() == nil {
		if out, err := ops.Run("ip", "-o", "link", "show", "dev", dev); err == nil && !strings.Contains(out, fmt.Sprintf(" mtu %d ", mtu)) {
			ops.Run("ip", "link", "set", dev, "mtu", fmt.Sprint(mtu))
		}
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
}

func lightwayServer(ctx context.Context, sc config.ServerCarrier, bind, dev, srvIP, cliIP string, lg Logf) error {
	bin, err := FindBin("lightway-server")
	if err != nil {
		return err
	}
	dir := filepath.Join(RunDir, dev)
	crt, key, db := filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key"), filepath.Join(dir, "lwpasswd")
	h, err := bcrypt.GenerateFromPassword([]byte(sc.LWPass), 10)
	if err != nil {
		return err
	}
	for p, d := range map[string]string{crt: sc.LWCert, key: sc.LWKey, db: sc.LWUser + ":" + string(h) + "\n"} {
		if err := writeFile(p, d, 0o600); err != nil {
			return err
		}
	}
	mode := "udp"
	if sc.Wire == "tcp" {
		mode = "tcp"
	}
	// Lightway allocates client addresses from its own pool and translates them;
	// the /30 addresses are what the client sees. The exit-side /30 address is
	// added to the device so the speed/probe service is reachable.
	p3 := strings.Split(strings.Split(sc.Subnet, "/")[0], ".")
	pool := fmt.Sprintf("10.178.%s.0/24", p3[2])
	poolGW := fmt.Sprintf("10.178.%s.1", p3[2])
	spawn(ctx, func() {
		for ctx.Err() == nil {
			if out, err := ops.Run("ip", "-4", "-o", "addr", "show", "dev", dev); err == nil {
				if !strings.Contains(out, " "+srvIP+"/") {
					ops.Run("ip", "addr", "add", srvIP+"/32", "dev", dev)
				}
				if !strings.Contains(out, " "+poolGW+"/") {
					ops.Run("ip", "addr", "add", poolGW+"/24", "dev", dev)
					ops.Run("ip", "link", "set", dev, "mtu", "1200", "up")
				}
			}
			select {
			case <-ctx.Done():
			case <-time.After(2 * time.Second):
			}
		}
	})
	y := fmt.Sprintf(`bind_address: %s
mode: %s
server_cert: %q
server_key: %q
tun_name: %s
ip_pool: %s
tun_ip: %s
lightway_server_ip: %s
lightway_client_ip: %s
lightway_dns_ip: %s
log_level: warn
enable_pqc: false
enable_expresslane: false
key_update_interval: 15m
user_db: %q
udp_buffer_size: 15 MiB
`, net.JoinHostPort(bind, fmt.Sprint(sc.Port)), mode, crt, key, dev, pool, poolGW, srvIP, cliIP, srvIP, db)
	cfg := filepath.Join(dir, "server.yaml")
	if err := writeFile(cfg, y, 0o600); err != nil {
		return err
	}
	spawn(ctx, func() { supervise(ctx, lg, nil, nil, nil, bin, "-c", cfg) })
	return nil
}

// ---- khaymali ------------------------------------------------------------

func khaymaliClient(ctx context.Context, e config.Exit, c config.Carrier, dev, srvIP, cliIP string, lg Logf) error {
	bin, err := FindBin("khaymali")
	if err != nil {
		return err
	}
	go supervise(ctx, lg, []string{"KHAYMALI_KEY=" + e.ID.NoisePriv}, nil, nil, bin, "tun",
		"--exit", net.JoinHostPort(e.Host, fmt.Sprint(c.Port)), "--exit-pub", c.ServerPub,
		"--tun", dev, "--cidr", cliIP+"/30", "--peer-ip", srvIP, "--allow-private")
	return nil
}

func khaymaliServer(ctx context.Context, sc config.ServerCarrier, bind, dev, srvIP string, clients []config.Identity, lg Logf) error {
	bin, err := FindBin("khaymali")
	if err != nil {
		return err
	}
	args := []string{bin, "exit", "--listen", net.JoinHostPort(bind, fmt.Sprint(sc.Port)), "--tun", dev, "--tun-cidr", srvIP + "/30", "--allow-private"}
	for _, c := range clients {
		args = append(args, "--allow", c.NoisePub)
	}
	spawn(ctx, func() { supervise(ctx, lg, []string{"KHAYMALI_KEY=" + sc.NoisePriv}, nil, nil, args...) })
	return nil
}

// Preflight tells why a carrier cannot run on this machine, before anything is
// set up: missing kernel modules and programs. nil means nothing is known to
// be missing. It needs root.
func Preflight(proto string) error {
	if _, err := os.Stat("/dev/net/tun"); err != nil {
		return errors.New("there is no /dev/net/tun: enable TUN/TAP in the control panel of the VPS, or run: modprobe tun")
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

// ---- golden-gre ------------------------------------------------------------

// Golden-GRE is configured through its own files and scripts
// (/etc/golden-gre/<name>.conf, golden-gre-up.sh / -relay.sh / -down.sh).
func goldenGRE(ctx context.Context, idx int, dev, local, remote, tunCIDR, facade string, greKey int, secret string, lg Logf) error {
	name := fmt.Sprintf("fl%d", idx)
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
	icmpType := ""
	if facade == "icmp" {
		icmpType = "ICMP_TYPE=8\n"
	}
	conf := fmt.Sprintf("# generated by FastLane\nDEV=%s\nLOCAL_PUB=%s\nREMOTE_PUB=%s\nTUN_ADDR=%s\nFACADE=%s\n%sDNS_PORT=5300\nGRE_KEY=%d\nRELAY_PORT=%d\nFOU_PORT=%d\nKEYFILE=%s\nMTU=1380\n",
		dev, local, remote, tunCIDR, facade, icmpType, greKey, 5600+idx, 5900+idx, keyfile)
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

// ---- kernel vxlan / gre ------------------------------------------------------

func kernelLink(ctx context.Context, proto, dev, local, remote string, port, id int, cidr string, lg Logf) error {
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
	if err = ops.SetupTun(dev, cidr, 1400); err != nil {
		return err
	}
	spawn(ctx, func() { <-ctx.Done(); ops.Run("ip", "link", "del", dev) })
	return nil
}

// ---- raw-tcp / spoof -------------------------------------------------------

// endpointHost resolves host to its first IPv4 string.
func endpointHost(host string) (string, error) {
	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		return "", fmt.Errorf("resolve %s: %v", host, err)
	}
	for _, x := range ips {
		if x.To4() != nil {
			return x.To4().String(), nil
		}
	}
	return "", fmt.Errorf("%s has no IPv4 address", host)
}

// rawConfig builds the raw.Config for one end. local/peer are the two real
// IPv4 addresses; entrySide is true on the Iran entry.
func rawConfig(c config.Carrier, local, peer netip.Addr, entrySide bool) (raw.Config, error) {
	cfg := raw.Config{LocalReal: local, PeerReal: peer, LocalPort: uint16(c.Port), PeerPort: uint16(c.Port), ICMPID: c.ICMPID}
	switch c.Wire {
	case "raw-tcp":
		cfg.Mode = raw.TCP
	case "spoof":
		cfg.Mode = raw.SpoofUDP
		if c.SpoofEntry == "" || c.SpoofExit == "" {
			return cfg, errors.New("spoof carrier needs spoof_entry and spoof_exit addresses")
		}
		es, err := netip.ParseAddr(c.SpoofEntry)
		if err != nil {
			return cfg, fmt.Errorf("bad spoof_entry: %w", err)
		}
		xs, err := netip.ParseAddr(c.SpoofExit)
		if err != nil {
			return cfg, fmt.Errorf("bad spoof_exit: %w", err)
		}
		if entrySide {
			cfg.LocalSpoof, cfg.PeerSpoof = es, xs
		} else {
			cfg.LocalSpoof, cfg.PeerSpoof = xs, es
		}
	default:
		return cfg, fmt.Errorf("unknown raw wire %q", c.Wire)
	}
	return cfg, nil
}

// rawPC closes the firewall settings when the PacketConn is closed.
type rawPC struct {
	*raw.Conn
	undo func()
}

func (p *rawPC) Close() error { p.undo(); return p.Conn.Close() }

// rawWire is the client-side dialer for a raw carrier.
func rawWire(c config.Carrier, host string) (dialer, error) {
	peerStr, err := endpointHost(host)
	if err != nil {
		return nil, err
	}
	peer, err := netip.ParseAddr(peerStr)
	if err != nil {
		return nil, fmt.Errorf("raw carrier needs an IPv4 exit address: %w", err)
	}
	local, err := netip.ParseAddr(localSrcFor(peerStr))
	if err != nil {
		return nil, fmt.Errorf("raw carrier could not find this host's address toward %s", peerStr)
	}
	cfg, err := rawConfig(c, local, peer, true)
	if err != nil {
		return nil, err
	}
	return func() (net.PacketConn, net.Addr, error) {
		rc, err := raw.Open(cfg)
		if err != nil {
			return nil, nil, err
		}
		undo := raw.Prepare(cfg)
		return &rawPC{Conn: rc, undo: undo}, rc.LocalAddr(), nil
	}, nil
}

// rawServerConn is the exit-side PacketConn for a raw carrier.
func rawServerConn(c config.Carrier, entryIP string) (net.PacketConn, error) {
	peer, err := netip.ParseAddr(entryIP)
	if err != nil {
		return nil, fmt.Errorf("raw carrier needs the entry's IPv4 address: %w", err)
	}
	local, err := netip.ParseAddr(localSrcFor(entryIP))
	if err != nil {
		return nil, fmt.Errorf("raw carrier could not find this host's address toward %s", entryIP)
	}
	cfg, err := rawConfig(c, local, peer, false)
	if err != nil {
		return nil, err
	}
	rc, err := raw.Open(cfg)
	if err != nil {
		return nil, err
	}
	undo := raw.Prepare(cfg)
	return &rawPC{Conn: rc, undo: undo}, nil
}

// ---- 6to4 / 4in6 (IPv6-carried GRE) ---------------------------------------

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

// ---- stream pipe (framed packets over a TCP stream) ------------------------
//
// Xray protects what it carries (Reality); frp does not check the other server
// and Backhaul's TCP transport does not encrypt, so for those two FastLane puts
// a Noise session of its own around the frames (config.Carrier.Sealed).

var pipeOpts = web.PumpOpts{Keepalive: 5 * time.Second, Idle: 30 * time.Second}

// The two ends of the local hand-off. Every carrier has its own loopback
// addresses, taken from its tunnel subnet (10.77.i.n -> 127.77.i.n), so any
// number of stream carriers and exits can run on one server.
const (
	pipeExitPort  = 28000
	pipeEntryPort = 29000
)

func pipeAddrs(subnet string) (exit, entry string, err error) {
	srv, cli, err := Addrs(subnet)
	if err != nil {
		return "", "", err
	}
	a, b := net.ParseIP(srv).To4(), net.ParseIP(cli).To4()
	if a == nil || b == nil {
		return "", "", fmt.Errorf("%s is not an IPv4 subnet", subnet)
	}
	a[0], b[0] = 127, 127
	return a.String(), b.String(), nil
}

// pipeServe accepts TCP connections on addr and pumps each to dev. Used as the
// local hand-off point for an external transport (Xray, FRP, Backhaul). Only
// the connections of the newest pool are used (see web.Pools).
func pipeServe(ctx context.Context, addr string, key []byte, dev tun.Device, lg Logf) error {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	spawn(ctx, func() { <-ctx.Done(); l.Close() })
	pools := web.NewPools(ctx, dev, pipeOpts)
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		spawn(ctx, func() {
			c, err := sealPipe(c, key, false)
			if err != nil {
				return
			}
			pools.Serve(c, bufio.NewReader(c))
		})
	}
}

// pipeDial keeps a pool of connections to addr and pumps them to dev until ctx
// ends. The external program carries each over a TCP connection of its own.
func pipeDial(ctx context.Context, addr string, key []byte, dev tun.Device, lg Logf) {
	d := net.Dialer{Timeout: 10 * time.Second}
	web.DialPool(ctx, web.PoolSize, func(ctx context.Context) (net.Conn, *bufio.Reader, error) {
		c, err := d.DialContext(ctx, "tcp", addr)
		if err != nil {
			return nil, nil, err
		}
		if c, err = sealPipe(c, key, true); err != nil {
			return nil, nil, err
		}
		return c, bufio.NewReader(c), nil
	}, dev, pipeOpts, nil)
}

// pipeKey is the secret of a sealed carrier, nil for one that is not.
func pipeKey(c config.Carrier) []byte {
	if !c.Sealed {
		return nil
	}
	if len(c.Token) < 16 {
		return []byte{} // refused by secure.NewStream
	}
	return []byte(c.Token + "|" + c.Subnet)
}

// sealPipe wraps c in a Noise session if there is a key; on failure c is closed.
func sealPipe(c net.Conn, key []byte, dialer bool) (net.Conn, error) {
	if key == nil {
		return c, nil
	}
	s, err := secure.NewStream(c, key, dialer)
	if err != nil {
		c.Close()
		return nil, err
	}
	return s, nil
}

// ---- xray (VLESS / Reality) ------------------------------------------------

// xrayClient runs Xray-core as a Reality outbound to the exit and bridges the
// FastLane TUN into its local inbound. It blocks until ctx ends.
func xrayClient(ctx context.Context, e config.Exit, c config.Carrier, dev tun.Device, lg Logf) error {
	if c.Xray == nil {
		return errors.New("xray carrier is missing its Reality parameters")
	}
	_, local, err := pipeAddrs(c.Subnet)
	if err != nil {
		return err
	}
	bin, err := addon.Ensure(ctx, "xray", lg)
	if err != nil {
		return err
	}
	cfg := xray.ClientConfig(xrayKeys(c.Xray, ""), e.Host, c.Port, local, pipeEntryPort)
	path := filepath.Join(RunDir, DevName("fl", e.Index, c.Short), "xray.json")
	if err := writeFile(path, cfg, 0o600); err != nil {
		return err
	}
	spawn(ctx, func() { supervise(ctx, lg, nil, nil, nil, bin, "run", "-c", path) })
	pipeDial(ctx, net.JoinHostPort(local, fmt.Sprint(pipeEntryPort)), nil, dev, lg)
	return nil
}

// xrayServer runs Xray-core's Reality inbound and bridges it to the FastLane TUN.
func xrayServer(ctx context.Context, sc config.ServerCarrier, bind string, dev tun.Device, lg Logf) error {
	if sc.Xray == nil || sc.XrayPriv == "" {
		return errors.New("xray carrier is missing its Reality key")
	}
	local, _, err := pipeAddrs(sc.Subnet)
	if err != nil {
		return err
	}
	bin, err := addon.Ensure(ctx, "xray", lg)
	if err != nil {
		return err
	}
	cfg := xray.ServerConfig(xrayKeys(sc.Xray, sc.XrayPriv), bind, sc.Port, local, pipeExitPort)
	path := filepath.Join(RunDir, "fs"+sc.Short, "xray.json")
	if err := writeFile(path, cfg, 0o600); err != nil {
		return err
	}
	spawn(ctx, func() { supervise(ctx, lg, nil, nil, nil, bin, "run", "-c", path) })
	return pipeServe(ctx, net.JoinHostPort(local, fmt.Sprint(pipeExitPort)), nil, dev, lg)
}

func xrayKeys(p *config.XrayParams, priv string) xray.Keys {
	return xray.Keys{UUID: p.UUID, PublicKey: p.PublicKey, PrivateKey: priv, ShortID: p.ShortID, SNI: p.SNI}
}

// ---- frp (fast reverse proxy) ----------------------------------------------
//
// frp carries one TCP stream between the two servers. The exit runs frps and
// the entry runs frpc, so the control connection goes entry -> exit like every
// other FastLane carrier. The entry registers its local FastLane listener
// (pipeServe) as a tcp proxy; frps exposes it on the exit's loopback
// (proxyBindAddr) where the exit's pipeDial reaches it. FastLane frames flow in
// both directions over a pool of connections; frp's own multiplexing is off, or
// all of them would share one TCP connection again.

func frpClient(ctx context.Context, e config.Exit, c config.Carrier, dev tun.Device, lg Logf) error {
	_, local, err := pipeAddrs(c.Subnet)
	if err != nil {
		return err
	}
	bin, err := addon.Ensure(ctx, "frpc", lg)
	if err != nil {
		return err
	}
	cfg := fmt.Sprintf(`serverAddr = %q
serverPort = %d
loginFailExit = false
auth.method = "token"
auth.token = %q
log.to = "console"
log.level = "warn"
transport.tcpMux = false
transport.poolCount = 4

[[proxies]]
name = "fastlane-%s"
type = "tcp"
localIP = %q
localPort = %d
remotePort = %d
`, e.Host, c.Port, c.Token, c.Name, local, pipeEntryPort, pipeExitPort)
	path := filepath.Join(RunDir, DevName("fl", e.Index, c.Short), "frpc.toml")
	if err := writeFile(path, cfg, 0o600); err != nil {
		return err
	}
	spawn(ctx, func() { supervise(ctx, lg, nil, nil, nil, bin, "-c", path) })
	return pipeServe(ctx, net.JoinHostPort(local, fmt.Sprint(pipeEntryPort)), pipeKey(c), dev, lg)
}

func frpServer(ctx context.Context, sc config.ServerCarrier, bind string, dev tun.Device, lg Logf) error {
	remote, _, err := pipeAddrs(sc.Subnet)
	if err != nil {
		return err
	}
	bin, err := addon.Ensure(ctx, "frps", lg)
	if err != nil {
		return err
	}
	cfg := fmt.Sprintf(`bindAddr = %q
bindPort = %d
proxyBindAddr = %q
auth.method = "token"
auth.token = %q
log.to = "console"
log.level = "warn"
transport.tcpMux = false
transport.maxPoolCount = 8
`, bind, sc.Port, remote, sc.Token)
	path := filepath.Join(RunDir, "fs"+sc.Short, "frps.toml")
	if err := writeFile(path, cfg, 0o600); err != nil {
		return err
	}
	spawn(ctx, func() { supervise(ctx, lg, nil, nil, nil, bin, "-c", path) })
	pipeDial(ctx, net.JoinHostPort(remote, fmt.Sprint(pipeExitPort)), pipeKey(sc.Carrier), dev, lg) // blocks until ctx ends
	return nil
}

// ---- backhaul --------------------------------------------------------------
//
// Backhaul is wired exactly like frp: the exit is the backhaul server, the
// entry the backhaul client. The server opens a port on its own loopback and
// maps it to the entry-side FastLane listener; the exit's pipeDial drives
// traffic into it.

func backhaulClient(ctx context.Context, e config.Exit, c config.Carrier, dev tun.Device, lg Logf) error {
	_, local, err := pipeAddrs(c.Subnet)
	if err != nil {
		return err
	}
	bin, err := addon.Ensure(ctx, "backhaul", lg)
	if err != nil {
		return err
	}
	cfg := fmt.Sprintf(`[client]
remote_addr = %q
transport = "tcp"
token = %q
connection_pool = 8
web_port = 0
log_level = "warn"
`, net.JoinHostPort(e.Host, fmt.Sprint(c.Port)), c.Token)
	path := filepath.Join(RunDir, DevName("fl", e.Index, c.Short), "backhaul.toml")
	if err := writeFile(path, cfg, 0o600); err != nil {
		return err
	}
	spawn(ctx, func() { supervise(ctx, lg, nil, nil, nil, bin, "-c", path) })
	return pipeServe(ctx, net.JoinHostPort(local, fmt.Sprint(pipeEntryPort)), pipeKey(c), dev, lg)
}

func backhaulServer(ctx context.Context, sc config.ServerCarrier, bind string, dev tun.Device, lg Logf) error {
	remote, local, err := pipeAddrs(sc.Subnet)
	if err != nil {
		return err
	}
	bin, err := addon.Ensure(ctx, "backhaul", lg)
	if err != nil {
		return err
	}
	cfg := fmt.Sprintf(`[server]
bind_addr = %q
transport = "tcp"
token = %q
web_port = 0
log_level = "warn"
ports = [
    "%s:%d=%s:%d"
]
`, net.JoinHostPort(bind, fmt.Sprint(sc.Port)), sc.Token, remote, pipeExitPort, local, pipeEntryPort)
	path := filepath.Join(RunDir, "fs"+sc.Short, "backhaul.toml")
	if err := writeFile(path, cfg, 0o600); err != nil {
		return err
	}
	spawn(ctx, func() { supervise(ctx, lg, nil, nil, nil, bin, "-c", path) })
	pipeDial(ctx, net.JoinHostPort(remote, fmt.Sprint(pipeExitPort)), pipeKey(sc.Carrier), dev, lg) // blocks until ctx ends
	return nil
}
