package carrier

// Carriers that send framed packets over a TCP stream made by a helper program: xray, frp, backhaul.

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"time"

	"lane/internal/addon"
	"lane/internal/config"
	"lane/internal/secure"
	"lane/internal/tun"
	"lane/internal/web"
	"lane/internal/xray"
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
