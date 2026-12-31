package carrier

// Reversed carriers: the entry listens and the exit connects, for paths on which
// the entry cannot reach the exit. Only the outer connection turns around.
// Inside, the exit keeps the first tunnel address and answers requests and speed
// tests, so everything above a carrier is the same in both directions.
//
// The entry decides what the exit may do there. The program that faces the exit
// can open exactly one thing, the hand-off on loopback that FastLane dials
// itself, and what comes out of it has to prove, again, to know the secret.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"

	"lane/internal/addon"
	"lane/internal/config"
	"lane/internal/ops"
	"lane/internal/tun"
	"lane/internal/web"
	"lane/internal/xray"
)

func at(ip string, port int) string { return net.JoinHostPort(ip, fmt.Sprint(port)) }

// reverseEntry runs the entry's side of a reversed carrier until ctx ends.
func reverseEntry(ctx context.Context, e config.Exit, c config.Carrier, dev tun.Device, lg Logf) error {
	exit, entry, err := pipeAddrs(c.Subnet)
	if err != nil {
		return err
	}
	name, args := c.Proto, []string{"-c"}
	switch c.Proto {
	case "frp":
		name = "frps"
	case "xray":
		args = []string{"run", "-c"}
	}
	bin, err := addon.Ensure(ctx, name, lg)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	l, err := entryListen(ctx, c.Port, e.ID.PublicIP)
	if err != nil {
		return fmt.Errorf("port %d of this server: %w", c.Port, err)
	}
	door, err := lockOf(c, "", c.TLSCert, c.TLSKey)
	if err != nil {
		l.Close()
		return err
	}
	var cfg, file string
	switch c.Proto {
	case "frp":
		h, err := net.Listen("tcp", at(entry, pipeAskPort))
		if err != nil {
			return err
		}
		spawn(ctx, func() { frpRules(ctx, h, c.Name, lg) })
		cfg, file = frpEntryConfig(c, entry), "frps.toml"
	case "backhaul":
		cfg, file = backhaulServerConfig(c, at(entry, pipeDoorPort), at(entry, pipeEntryPort), at(exit, pipeExitPort)), "backhaul.toml"
	case "xray":
		cfg, file = xray.ReverseEntryConfig(xrayKeys(c, c.Xray.PrivateKey, c.TLSCert, c.TLSKey), entry, pipeDoorPort, pipeEntryPort), "xray.json"
	}
	path := filepath.Join(RunDir, DevName("fl", e.Index, c.Short), file)
	if err := writeFile(path, cfg, 0o600); err != nil {
		return err
	}
	spawn(ctx, func() { supervise(ctx, lg, nil, nil, nil, append(append([]string{bin}, args...), path)...) })
	var failed atomic.Value
	spawn(ctx, func() {
		defer cancel()
		if err := serveGate(ctx, l, at(entry, pipeDoorPort), door, e.Host, lg); err != nil && ctx.Err() == nil {
			failed.Store(err)
		}
	})
	pipeDial(ctx, at(entry, pipeEntryPort), pipeKey(c), dev, lg)
	if err, ok := failed.Load().(error); ok {
		return err
	}
	return nil
}

// entryListen opens the public port, on this server's own address alone if a
// local program has it on another one.
func entryListen(ctx context.Context, port int, own string) (net.Listener, error) {
	l, err := ops.ListenTCP(ctx, at("0.0.0.0", port))
	if errors.Is(err, syscall.EADDRINUSE) {
		if ip := OwnIP(own); ip != "" {
			if one, e := net.Listen("tcp", at(ip, port)); e == nil {
				return one, nil
			}
		}
	}
	return l, err
}

// reverseExit runs the exit's side: a program that connects to the entry. It
// returns with an error when the entry is out of reach.
func reverseExit(ctx context.Context, sc config.ServerCarrier, host string, dev tun.Device, lg Logf) error {
	exit, _, err := pipeAddrs(sc.Subnet)
	if err != nil {
		return err
	}
	c := sc.Carrier
	name, args := c.Proto, []string{"-c"}
	switch c.Proto {
	case "frp":
		name = "frpc"
	case "xray":
		args = []string{"run", "-c"}
	}
	bin, err := addon.Ensure(ctx, name, lg)
	if err != nil {
		return err
	}
	to := at(host, c.Port)
	door, err := lockOf(c, host, "", "")
	if err != nil {
		return err
	}
	if err := reach(ctx, to, door); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var cfg, file string
	switch c.Proto {
	case "frp":
		f, to := c, host
		if door != nil {
			if err := wrapDial(ctx, at(exit, pipeDoorPort), at(host, c.Port), door); err != nil {
				return err
			}
			to, f.Port = exit, pipeDoorPort
		}
		cfg, file = frpExitConfig(f, to, exit), "frpc.toml"
	case "backhaul":
		if err := wrapDial(ctx, at(exit, pipeDoorPort), to, door); err != nil {
			return err
		}
		cfg, file = backhaulClientConfig(c, at(exit, pipeDoorPort)), "backhaul.toml"
	case "xray":
		cfg, file = xray.ReverseExitConfig(xrayKeys(c, "", "", ""), host, c.Port, web.PoolSize, exit, pipeExitPort), "xray.json"
	}
	path := filepath.Join(RunDir, "fs"+c.Short, file)
	if err := writeFile(path, cfg, 0o600); err != nil {
		return err
	}
	spawn(ctx, func() { supervise(ctx, lg, nil, nil, nil, append(append([]string{bin}, args...), path)...) })
	var open atomic.Int32
	gone := make(chan error, 1)
	spawn(ctx, func() {
		// The programs wait longer and longer between their tries. Instead, they
		// are started again as soon as the entry is back.
		for misses := 0; ; {
			sleepCtx(ctx, reachEvery)
			if ctx.Err() != nil {
				return
			}
			if open.Load() > 0 {
				misses = 0
				continue
			}
			err := reach(ctx, to, door)
			if err == nil {
				misses = 0
				continue
			}
			if misses++; misses == 2 {
				gone <- err
				cancel()
				return
			}
		}
	})
	err = pipeServeN(ctx, at(exit, pipeExitPort), pipeKey(c), dev, &open)
	select {
	case err = <-gone:
	default:
	}
	return err
}

const reachEvery = 3 * time.Second

// reach tells whether the entry takes connections, and with a lock whether it is
// the entry of this carrier.
func reach(ctx context.Context, to string, lk lock) error {
	c, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", to)
	if err != nil {
		return fmt.Errorf("the entry does not answer on TCP %s: is this tunnel on there, and the port open in its firewall? (%w)", to, err)
	}
	defer c.Close()
	if lk != nil {
		if _, err := lk.Dial(ctx, c); err != nil {
			return fmt.Errorf("what answers on TCP %s is not the entry of this tunnel, or it has another invite (%w)", to, err)
		}
	}
	return nil
}

func frpEntryConfig(c config.Carrier, entry string) string {
	return fmt.Sprintf(`bindAddr = %q
bindPort = %d
proxyBindAddr = %q
auth.method = "token"
auth.token = %q
log.to = "console"
log.level = "warn"
detailedErrorsToClient = false
transport.tcpMux = %t
transport.maxPoolCount = 8
maxPortsPerClient = 1
allowPorts = [{ single = %d }]

[[httpPlugins]]
name = "fastlane"
addr = %q
path = "/"
ops = ["NewProxy"]
`, entry, pipeDoorPort, entry, c.Token, c.Transport == "tcpmux", pipeEntryPort, at(entry, pipeAskPort))
}

func frpExitConfig(c config.Carrier, host, exit string) string {
	return fmt.Sprintf(`serverAddr = %q
serverPort = %d
loginFailExit = false
auth.method = "token"
auth.token = %q
log.to = "console"
log.level = "warn"
transport.tcpMux = %t
transport.poolCount = 4
%s
[[proxies]]
name = %q
type = "tcp"
localIP = %q
localPort = %d
remotePort = %d
`, host, c.Port, c.Token, c.Transport == "tcpmux", frpProtocol(c), frpName(c.Name), exit, pipeExitPort, pipeEntryPort)
}

func frpName(carrier string) string { return "fastlane-" + carrier }

// frpAllowed looks at what a client of frps wants to open. frps itself checks
// only the port of tcp and udp proxies: with the other kinds, two holders of a
// stolen token could meet here and use this server as a relay.
func frpAllowed(name string, r []byte) bool {
	var q struct {
		Op      string `json:"op"`
		Content struct {
			Name  string `json:"proxy_name"`
			Type  string `json:"proxy_type"`
			Port  int    `json:"remote_port"`
			Group string `json:"group"`
		} `json:"content"`
	}
	c := &q.Content
	return json.Unmarshal(r, &q) == nil && q.Op == "NewProxy" && c.Type == "tcp" && c.Name == frpName(name) && c.Port == pipeEntryPort && c.Group == ""
}

// frpRules answers frps, which asks before it opens anything and opens nothing
// without an answer.
func frpRules(ctx context.Context, l net.Listener, name string, lg Logf) {
	s := &http.Server{ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var b json.RawMessage
			json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&b)
			w.Header().Set("Content-Type", "application/json")
			if frpAllowed(name, b) {
				w.Write([]byte(`{"reject":false,"unchange":true}`))
				return
			}
			lg("refused what an frp client asked for: only the hand-off of this carrier may be opened")
			w.Write([]byte(`{"reject":true,"reject_reason":"not allowed"}`))
		})}
	stop := context.AfterFunc(ctx, func() { s.Close() })
	defer stop()
	s.Serve(l)
}
