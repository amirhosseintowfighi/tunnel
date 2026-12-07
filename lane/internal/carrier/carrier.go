// Package carrier turns a config.Carrier into a running client or server
// transport bound to a TUN device.
package carrier

import (
	"context"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/flynn/noise"

	"lane/internal/config"
	"lane/internal/facade"
	"lane/internal/link"
	"lane/internal/ops"
	"lane/internal/rakhsh"
	"lane/internal/secure"
	"lane/internal/shim"
	"lane/internal/speed"
	"lane/internal/tun"
	"lane/internal/web"
)

const MTU = 1200

type Logf = func(string, ...any)

// Addrs returns the server and client tunnel IPs of a /30.
func Addrs(subnet string) (server, client string, err error) {
	p, err := netip.ParsePrefix(subnet)
	if err != nil {
		return "", "", err
	}
	b := p.Masked().Addr()
	return b.Next().String(), b.Next().Next().String(), nil
}

func DevName(prefix string, idx int, short string) string {
	return fmt.Sprintf("%s%d%s", prefix, idx, short)
}

// Handle is a running client carrier.
type Handle struct {
	Dev    string
	Peer   string // exit-side tunnel IP
	Local  string // entry-side tunnel IP
	cancel context.CancelFunc
	Done   chan struct{}
}

func (h *Handle) Stop() { h.cancel(); <-h.Done }

func clientWire(c config.Carrier, host string) (func() (net.PacketConn, net.Addr, error), error) {
	switch c.Wire {
	case "udp", "dns":
		port := c.Port
		if c.Wire == "dns" && port == 0 {
			port = 53
		}
		ra, err := net.ResolveUDPAddr("udp", net.JoinHostPort(host, fmt.Sprint(port)))
		if err != nil {
			return nil, err
		}
		return func() (net.PacketConn, net.Addr, error) {
			pc, err := net.ListenPacket("udp", ":0")
			if err != nil {
				return nil, nil, err
			}
			if c.Wire == "dns" {
				return &shim.Conn{PacketConn: pc, F: &facade.DNS{}}, ra, nil
			}
			return pc, ra, nil
		}, nil
	case "icmp":
		ra, err := net.ResolveIPAddr("ip4", host)
		if err != nil {
			return nil, err
		}
		return func() (net.PacketConn, net.Addr, error) {
			pc, err := net.ListenPacket("ip4:icmp", "0.0.0.0")
			if err != nil {
				return nil, nil, err
			}
			return &shim.Conn{PacketConn: pc, F: &facade.ICMP{ID: c.ICMPID}}, ra, nil
		}, nil
	}
	return nil, fmt.Errorf("unknown wire %q", c.Wire)
}

// StartClient brings up one carrier towards an exit and returns immediately.
func StartClient(parent context.Context, e config.Exit, c config.Carrier, logf Logf) (*Handle, error) {
	srvIP, cliIP, err := Addrs(c.Subnet)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(parent)
	h := &Handle{Peer: srvIP, Local: cliIP, cancel: cancel, Done: make(chan struct{})}
	lg := func(f string, a ...any) { logf("["+e.Name+"/"+c.Name+"] "+f, a...) }

	if c.Proto == "exec" {
		h.Dev = c.Dev
		if c.PeerIP != "" {
			h.Peer = c.PeerIP
		}
		cmdline := strings.NewReplacer("{dev}", c.Dev, "{server}", e.Host, "{peer}", h.Peer, "{local}", cliIP).Replace(c.ClientCmd)
		cmd := exec.CommandContext(ctx, "sh", "-c", cmdline)
		if err := cmd.Start(); err != nil {
			cancel()
			return nil, err
		}
		go func() { cmd.Wait(); close(h.Done) }()
		return h, nil
	}

	h.Dev = DevName("fl", e.Index, c.Short)
	dev, err := tun.Open(h.Dev)
	if err != nil {
		cancel()
		return nil, err
	}
	if err = ops.SetupTun(h.Dev, cliIP+"/30", MTU); err != nil {
		cancel()
		dev.Close()
		return nil, err
	}
	go func() {
		defer close(h.Done)
		defer dev.Close()
		switch c.Proto {
		case "rakhsh":
			dial, err := clientWire(c, e.Host)
			if err != nil {
				lg("%v", err)
				return
			}
			cert, err := tls.X509KeyPair([]byte(e.ID.CertPEM), []byte(e.ID.KeyPEM))
			if err != nil {
				lg("%v", err)
				return
			}
			rakhsh.RunClient(ctx, rakhsh.ClientOpts{Cert: cert, ServerPin: c.ServerPin, Dial: dial, Dev: dev, Logf: lg})
		case "noise":
			dial, err := clientWire(c, e.Host)
			if err != nil {
				lg("%v", err)
				return
			}
			priv, _ := hex.DecodeString(e.ID.NoisePriv)
			pub, _ := hex.DecodeString(e.ID.NoisePub)
			spub, _ := hex.DecodeString(c.ServerPub)
			for ctx.Err() == nil {
				w, addr, err := dial()
				if err != nil {
					time.Sleep(2 * time.Second)
					continue
				}
				l := link.New(link.Config{Static: noise.DHKey{Private: priv, Public: pub}, PeerPub: spub, Conn: w, Remote: addr,
					Facades: []facade.Facade{facade.Raw{}}, Dev: dev, MaxPad: 32, MaxFrame: MTU, Logf: lg})
				runCtx, rc := context.WithCancel(ctx)
				go func() { <-runCtx.Done(); w.Close() }()
				// noise Run closes the device on exit; give it a no-close view
				l2 := l
				_ = l2
				err = l.RunNoClose(runCtx)
				rc()
				lg("noise link ended: %v", err)
				time.Sleep(2 * time.Second)
			}
		case "web":
			for ctx.Err() == nil {
				err := web.Dial(ctx, net.JoinHostPort(e.Host, fmt.Sprint(c.Port)), c.SNI, c.ServerPin, []byte(c.Secret), dev)
				lg("web ended: %v", err)
				select {
				case <-ctx.Done():
				case <-time.After(2 * time.Second):
				}
			}
		}
	}()
	return h, nil
}

// ---- server ----------------------------------------------------------------

type wires struct {
	mu sync.Mutex
	m  map[string]net.PacketConn
}

func (w *wires) get(key string, mk func() (net.PacketConn, error)) (net.PacketConn, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if p, ok := w.m[key]; ok {
		return p, nil
	}
	p, err := mk()
	if err == nil {
		w.m[key] = p
	}
	return p, err
}

// RunServer starts every carrier of the exit and blocks until ctx ends.
func RunServer(ctx context.Context, s config.Server, logf Logf) error {
	bind := s.Bind
	if bind == "" {
		bind = "0.0.0.0"
	}
	allowPin := func(pin string) bool {
		for _, c := range s.Clients {
			if c.RakhshPin == pin {
				return true
			}
		}
		return false
	}
	allowPub := func(pub []byte) bool {
		h := hex.EncodeToString(pub)
		for _, c := range s.Clients {
			if c.NoisePub == h {
				return true
			}
		}
		return false
	}
	// shared sockets: one UDP/53 socket carries both rakhsh-dns and noise-dns
	type split struct{ noise, dtls net.PacketConn }
	dnsSplit := map[int]*split{}
	var wmu sync.Mutex
	sharedDNS := func(port int) (*split, error) {
		wmu.Lock()
		defer wmu.Unlock()
		if sp, ok := dnsSplit[port]; ok {
			return sp, nil
		}
		pc, err := net.ListenPacket("udp", net.JoinHostPort(bind, fmt.Sprint(port)))
		if err != nil {
			return nil, err
		}
		n, d := shim.Split(&shim.Conn{PacketConn: pc, F: &facade.DNS{}, Reply: true}, func(b byte) bool { return b < 10 })
		sp := &split{n, d}
		dnsSplit[port] = sp
		return sp, nil
	}
	errc := make(chan error, len(s.Carriers))
	started := 0
	for _, sc := range s.Carriers {
		sc := sc
		lg := func(f string, a ...any) { logf("[exit/"+sc.Name+"] "+f, a...) }
		srvIP, cliIP, err := Addrs(sc.Subnet)
		if err != nil {
			return err
		}
		_ = cliIP
		if sc.Proto == "exec" {
			if sc.ServerCmd == "" {
				continue
			}
			started++
			if sc.PeerIP != "" {
				go speed.Serve(ctx, net.JoinHostPort(sc.PeerIP, fmt.Sprint(speed.Port)))
			}
			go func() { errc <- superviseCmd(ctx, sc.ServerCmd, lg) }()
			continue
		}
		devName := "fs" + sc.Short
		dev, err := tun.Open(devName)
		if err != nil {
			return fmt.Errorf("%s: %w", sc.Name, err)
		}
		if err = ops.SetupTun(devName, srvIP+"/30", MTU); err != nil {
			return err
		}
		go speed.Serve(ctx, net.JoinHostPort(srvIP, fmt.Sprint(speed.Port)))
		started++
		go func() {
			switch sc.Proto {
			case "rakhsh", "noise":
				var w net.PacketConn
				var err error
				switch sc.Wire {
				case "udp":
					w, err = net.ListenPacket("udp", net.JoinHostPort(bind, fmt.Sprint(sc.Port)))
				case "dns":
					var sp *split
					port := sc.Port
					if port == 0 {
						port = 53
					}
					if sp, err = sharedDNS(port); err == nil {
						w = sp.dtls
						if sc.Proto == "noise" {
							w = sp.noise
						}
					}
				case "icmp":
					var pc net.PacketConn
					if pc, err = net.ListenPacket("ip4:icmp", bind); err == nil {
						w = &shim.Conn{PacketConn: pc, F: &facade.ICMP{ID: sc.ICMPID}, Reply: true}
					}
				default:
					err = fmt.Errorf("unknown wire %q", sc.Wire)
				}
				if err != nil {
					errc <- fmt.Errorf("%s: %w", sc.Name, err)
					return
				}
				if sc.Proto == "rakhsh" {
					cert, err := tls.X509KeyPair([]byte(sc.CertPEM), []byte(sc.KeyPEM))
					if err != nil {
						errc <- err
						return
					}
					errc <- rakhsh.RunServer(ctx, rakhsh.ServerOpts{Cert: cert, Allow: allowPin, Conn: w, Dev: dev, Logf: lg})
					return
				}
				priv, _ := hex.DecodeString(sc.NoisePriv)
				pub, _ := secure.PublicFromPrivate(priv)
				l := link.New(link.Config{Server: true, Static: noise.DHKey{Private: priv, Public: pub}, Allow: allowPub, Conn: w,
					Facades: []facade.Facade{facade.Raw{}}, Dev: dev, MaxPad: 32, MaxFrame: MTU, Logf: lg})
				errc <- l.RunNoClose(ctx)
			case "web":
				cert, err := tls.X509KeyPair([]byte(sc.CertPEM), []byte(sc.KeyPEM))
				if err != nil {
					errc <- err
					return
				}
				l, err := net.Listen("tcp", net.JoinHostPort(bind, fmt.Sprint(sc.Port)))
				if err != nil {
					errc <- err
					return
				}
				errc <- web.Serve(ctx, l, cert, []byte(sc.Secret), dev, lg)
			default:
				errc <- errors.New("unknown proto " + sc.Proto)
			}
		}()
	}
	if started == 0 {
		return errors.New("no carriers configured")
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errc:
		return err
	}
}

func superviseCmd(ctx context.Context, cmdline string, lg Logf) error {
	for ctx.Err() == nil {
		cmd := exec.CommandContext(ctx, "sh", "-c", cmdline)
		err := cmd.Run()
		lg("external command ended: %v", err)
		select {
		case <-ctx.Done():
		case <-time.After(3 * time.Second):
		}
	}
	return ctx.Err()
}
