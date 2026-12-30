package ipsec

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// nsSys runs commands in a network namespace.
type nsSys struct{ ns string }

func (n nsSys) Run(c Cmd) error {
	c.Args = append([]string{"ip", "netns", "exec", n.ns}, c.Args...)
	return OS{}.Run(c)
}

func sh(t *testing.T, line string) string {
	t.Helper()
	out, err := exec.Command("sh", "-c", line).CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v %s", line, err, out)
	}
	return string(out)
}

// inNS runs f in the namespace; sockets opened there stay there.
func inNS(t *testing.T, ns string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		runtime.LockOSThread() // and never unlocked: the thread ends with us
		h, err := os.Open("/run/netns/" + ns)
		if err != nil {
			t.Error(err)
			return
		}
		defer h.Close()
		sysSetns := map[string]uintptr{"amd64": 308, "arm64": 268}[runtime.GOARCH]
		if _, _, e := syscall.RawSyscall(sysSetns, h.Fd(), syscall.CLONE_NEWNET, 0); e != 0 {
			t.Error(e)
			return
		}
		f()
	}()
	<-done
}

type logs struct {
	sync.Mutex
	l []string
}

func (l *logs) add(f string, a ...any) {
	l.Lock()
	defer l.Unlock()
	l.l = append(l.l, fmt.Sprintf(f, a...))
}

func (l *logs) String() string { l.Lock(); defer l.Unlock(); return strings.Join(l.l, "\n") }

// Real packets through a real kernel, between two namespaces.
func TestKernel(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	for i, name := range []string{WireESP, WireUDP, WireFOU, WireMOI, "nat"} {
		wire, nat := name, name == "nat" // the entry is behind a NAT
		if nat {
			wire = WireUDP
		}
		t.Run(name, func(t *testing.T) {
			if err := Check(OS{}, wire); err != nil {
				t.Skipf("this kernel cannot: %v", err)
			}
			defer func(a, b time.Duration) { renew, overlap = a, b }(renew, overlap)
			renew, overlap = 3*time.Second, 2*time.Second
			a, b := fmt.Sprintf("ipsa%d", i), fmt.Sprintf("ipsb%d", i)
			for _, n := range []string{a, b} {
				exec.Command("ip", "netns", "del", n).Run()
				sh(t, "ip netns add "+n+" && ip -n "+n+" link set lo up")
				t.Cleanup(func() { exec.Command("ip", "netns", "del", n).Run() })
			}
			sh(t, fmt.Sprintf("ip -n %s link add v0 type veth peer name v0 netns %s && ip -n %s addr add 10.9.0.1/24 dev v0 && ip -n %s addr add 10.9.0.2/24 dev v0 && ip -n %s link set v0 up && ip -n %s link set v0 up", a, b, a, b, a, b))
			entryIP := "10.9.0.1"
			if nat {
				entryIP = "10.8.0.1"
				r := "ipsr"
				exec.Command("ip", "netns", "del", r).Run()
				t.Cleanup(func() { exec.Command("ip", "netns", "del", r).Run() })
				sh(t, "ip netns add "+r+" && ip -n "+a+" link del v0 && ip -n "+a+" link add v0 type veth peer name in netns "+r+" && ip -n "+b+" link add v0 type veth peer name out netns "+r+
					" && ip -n "+a+" addr add 10.8.0.1/24 dev v0 && ip -n "+a+" link set v0 up && ip -n "+a+" route add default via 10.8.0.2"+
					" && ip -n "+b+" addr add 10.9.0.2/24 dev v0 && ip -n "+b+" link set v0 up"+
					" && ip -n "+r+" addr add 10.8.0.2/24 dev in && ip -n "+r+" addr add 10.9.0.1/24 dev out && ip -n "+r+" link set in up && ip -n "+r+" link set out up"+
					" && ip netns exec "+r+" sysctl -qw net.ipv4.ip_forward=1 && ip netns exec "+r+" nft 'add table ip n; add chain ip n p { type nat hook postrouting priority 100; }; add rule ip n p oifname out masquerade random'")
			}
			psk := sha256.Sum256([]byte("test"))
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var lg logs
			var wg sync.WaitGroup
			begin := func(dev, ns, addr, local string, f func(context.Context, Config) (func(), error)) {
				inNS(t, ns, func() {
					run, err := f(ctx, Config{Dev: dev, Addr: addr, Subnet: "10.77.3.8/30", Wire: wire, Port: 4500, PSK: psk[:], MTU: 1200, Bind: "0.0.0.0",
						Exit: netip.MustParseAddr("10.9.0.2"), Local: func(netip.Addr) (string, error) { return local, nil }, Logf: lg.add, Sys: nsSys{ns}})
					if err != nil {
						t.Error(err)
						return
					}
					wg.Go(run)
				})
			}
			begin("fsipx", b, "10.77.3.9/30", "10.9.0.2", Exit)
			begin("fl1ipx", a, "10.77.3.10/30", entryIP, Entry)
			if t.Failed() {
				return
			}
			for end := time.Now().Add(40 * time.Second); strings.Count(lg.String(), "is up") < 2; time.Sleep(50 * time.Millisecond) {
				if time.Now().After(end) {
					t.Fatalf("not up:\n%s\n%s", lg.String(), sh(t, "ip -n "+a+" xfrm state | grep -v aead; ip -n "+b+" -s xfrm policy"))
				}
			}
			spi := func() string { return sh(t, "ip -n "+a+" xfrm policy list dir out | grep -o 'spi 0x[0-9a-f]*'") }
			first := spi()
			// 8 s with several changes of keys: not one packet may be lost
			out, err := exec.Command("ip", "netns", "exec", a, "ping", "-i", "0.02", "-c", "400", "-W", "2", "-q", "10.77.3.9").CombinedOutput()
			if err != nil || !strings.Contains(string(out), " 0% packet loss") {
				t.Errorf("%v %s\n%s\n%s", err, out, lg.String(), sh(t, "ip netns exec "+b+" cat /proc/net/xfrm_stat | grep -v '\\s0$'; ip -n "+b+" addr; ip -n "+b+" -s link"))
			}
			if spi() == first {
				t.Error("the keys were not changed")
			}
			if n := strings.Count(sh(t, "ip -n "+a+" xfrm state"), "proto esp"); n < 2 || n > 6 {
				t.Errorf("%d states", n)
			}
			cancel()
			wg.Wait()
			for _, n := range []string{a, b} { // links by our names: the kernel adds some of its own (sit0, tunl0)
				left := sh(t, fmt.Sprintf("ip -n %s xfrm state; ip -n %s xfrm policy; ip -n %s -o link | grep ': f[ls]' || true; ip -n %s fou show 2>/dev/null; ip -n %s -f mpls route 2>/dev/null; ip -n %s route | grep 198.18 || true", n, n, n, n, n, n))
				if strings.TrimSpace(left) != "" {
					t.Errorf("left behind in %s:\n%s", n, left)
				}
			}
			t.Log(slices.Compact(strings.Split(lg.String(), "\n")))
		})
	}
}
