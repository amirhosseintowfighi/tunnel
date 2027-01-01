package carrier

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"lane/internal/config"
	"lane/internal/fsafe"
	"lane/internal/ops"
	"lane/internal/web"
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
	return fsafe.Write(path, []byte(data), mode)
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

// OwnIP is the address of this server that its clients reach (host is its public
// address or name), "" if there is none.
func OwnIP(host string) string {
	ip, _, err := v4Ends(host, "1.1.1.1")
	if err != nil {
		return ""
	}
	return ip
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

func khaymaliServer(ctx context.Context, sc config.ServerCarrier, bind, dev, srvIP, cliIP string, clients []config.Identity, lg Logf) error {
	bin, err := FindBin("khaymali")
	if err != nil {
		return err
	}
	args := []string{bin, "exit", "--listen", net.JoinHostPort(bind, fmt.Sprint(sc.Port)), "--tun", dev, "--tun-cidr", srvIP + "/30", "--allow-private"}
	for _, c := range clients {
		args = append(args, "--allow", c.NoisePub)
	}
	spawn(ctx, func() { supervise(ctx, lg, []string{"KHAYMALI_KEY=" + sc.NoisePriv}, nil, nil, args...) })
	spawn(ctx, func() { nudge(ctx, cliIP) })
	return nil
}

// nudge sends a small packet into the tunnel now and then. When a session of
// khaymali ends, its exit keeps the device open until the next packet leaves
// through it, and refuses the entry's new session until then.
func nudge(ctx context.Context, peer string) {
	for ctx.Err() == nil {
		if c, err := net.Dial("udp4", net.JoinHostPort(peer, "9")); err == nil { // discard
			c.Write([]byte{0})
			c.Close()
		}
		sleepCtx(ctx, 3*time.Second)
	}
}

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
	pipeDoorPort  = 29500 // where a helper program listens that does not face the internet itself
	pipeAskPort   = 29501 // where frps asks what it may open
	pipeWayPort   = 29502 // where an engine connects to if it can go through a link, see relay
)
