// Package carrier turns a config.Carrier into a running client or exit-side
// transport bound to a layer-3 device.
package carrier

import (
	"context"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/flynn/noise"

	"lane/internal/config"
	"lane/internal/facade"
	"lane/internal/link"
	"lane/internal/ops"
	"lane/internal/rakhsh"
	"lane/internal/sayeh"
	"lane/internal/secure"
	"lane/internal/shim"
	"lane/internal/speed"
	"lane/internal/sshcarrier"
	"lane/internal/tun"
	"lane/internal/web"
)

const MTU = 1200

type Logf = func(string, ...any)

// Addrs returns the exit and entry tunnel IPs of a /30.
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

func proto(c config.Carrier) string {
	if c.Proto == "rakhsh" { // old name of the FastLane stack
		return "fastlane"
	}
	return c.Proto
}

func sayehParams(p *config.SayehParams) sayeh.Params {
	if p == nil {
		return sayeh.Params{}
	}
	return sayeh.Params{Jc: p.Jc, Jmin: p.Jmin, Jmax: p.Jmax, S1: p.S1, S2: p.S2, H1: p.H1, H2: p.H2, H3: p.H3, H4: p.H4}
}

// Handle is a running client carrier.
type Handle struct {
	Name   string
	Dev    string
	Peer   string // exit-side tunnel IP
	Local  string // entry-side tunnel IP
	cancel context.CancelFunc
	Done   chan struct{}
}

func (h *Handle) Stop() {
	h.cancel()
	select {
	case <-h.Done:
	case <-time.After(10 * time.Second):
	}
}

// ---- client wires ------------------------------------------------------------

type dialer func() (net.PacketConn, net.Addr, error)

func clientWire(c config.Carrier, host string) (dialer, error) {
	switch c.Wire {
	case "raw-tcp", "spoof":
		return rawWire(c, host)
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
			pc, err := ops.ListenPacket("udp", ":0")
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
			pc, err := ops.ListenPacket("ip4:icmp", "0.0.0.0")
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
	h := &Handle{Name: c.Name, Dev: DevName("fl", e.Index, c.Short), Peer: srvIP, Local: cliIP, cancel: cancel, Done: make(chan struct{})}
	lg := func(f string, a ...any) { logf("["+e.Name+"/"+c.Name+"] "+f, a...) }
	fail := func(err error) (*Handle, error) { cancel(); return nil, err }
	finish := func() { go func() { <-ctx.Done(); time.Sleep(200 * time.Millisecond); close(h.Done) }() }

	switch proto(c) {
	case "lightway":
		if err := lightwayClient(ctx, e, c, h.Dev, srvIP, cliIP, lg); err != nil {
			return fail(err)
		}
		finish()
		return h, nil
	case "khaymali":
		if err := khaymaliClient(ctx, e, c, h.Dev, srvIP, cliIP, lg); err != nil {
			return fail(err)
		}
		finish()
		return h, nil
	case "golden-gre":
		h.Dev = fmt.Sprintf("gre%d%d", 50+e.Index%40, c.GREKey%10)
		local := e.ID.PublicIP
		if local == "" {
			local = localSrcFor(e.Host)
		}
		if err := goldenGRE(ctx, fmt.Sprintf("fl%d", e.Index), h.Dev, local, e.Host, cliIP+"/30", c.Wire, c.GREKey, c.Secret, lg); err != nil {
			return fail(err)
		}
		finish()
		return h, nil
	case "vxlan", "gre":
		id := c.VNI
		if proto(c) == "gre" {
			id = c.GREKey
		}
		if err := kernelLink(ctx, proto(c), h.Dev, "", e.Host, c.Port, id, cliIP+"/30", lg); err != nil {
			return fail(err)
		}
		finish()
		return h, nil
	case "6to4":
		local := e.ID.PublicIP
		if local == "" {
			local = localSrcFor(e.Host)
		}
		if err := sixToFour(ctx, h.Dev, local, e.Host, cliIP+"/30", c.GREKey, true, lg); err != nil {
			return fail(err)
		}
		finish()
		return h, nil
	case "4in6":
		if err := fourInSix(ctx, h.Dev, e.ID.PublicIP6, c.RemoteV6, cliIP+"/30", lg); err != nil {
			return fail(err)
		}
		finish()
		return h, nil
	case "sayeh":
		dial, err := clientWire(c, e.Host)
		if err != nil {
			return fail(err)
		}
		addr, err := endpointFor(c, e.Host)
		if err != nil {
			return fail(err)
		}
		b := &sayeh.Bind{P: sayehParams(c.Sayeh), Listen: func() (net.PacketConn, error) { pc, _, err := dial(); return pc, err }, ToAddr: toAddr(c.Wire)}
		d, err := sayeh.Start(h.Dev, MTU, b, e.ID.SayehPriv, []sayeh.Peer{{PublicKey: c.ServerPub, Endpoint: addr, AllowedIP: "0.0.0.0/0", Keepalive: 15}}, lg)
		if err != nil {
			return fail(err)
		}
		if err := ops.SetupTun(h.Dev, cliIP+"/30", MTU); err != nil {
			d.Close()
			return fail(err)
		}
		go func() { <-ctx.Done(); d.Close(); close(h.Done) }()
		return h, nil
	}

	// in-process carriers on our own TUN
	dev, err := tun.Open(h.Dev)
	if err != nil {
		return fail(err)
	}
	if err = ops.SetupTun(h.Dev, cliIP+"/30", MTU); err != nil {
		dev.Close()
		return fail(err)
	}
	go func() {
		defer close(h.Done)
		defer dev.Close()
		switch proto(c) {
		case "fastlane":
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
					sleepCtx(ctx, 2*time.Second)
					continue
				}
				l := link.New(link.Config{Static: noise.DHKey{Private: priv, Public: pub}, PeerPub: spub, Conn: w, Remote: addr,
					Facades: []facade.Facade{facade.Raw{}}, Dev: dev, MaxPad: 32, MaxFrame: MTU, Logf: lg})
				runCtx, rc := context.WithCancel(ctx)
				go func() { <-runCtx.Done(); w.Close() }()
				err = l.RunNoClose(runCtx)
				rc()
				if ctx.Err() == nil {
					lg("noise link ended: %v", err)
				}
				sleepCtx(ctx, 2*time.Second)
			}
		case "web":
			for ctx.Err() == nil {
				err := web.Dial(ctx, net.JoinHostPort(e.Host, fmt.Sprint(c.Port)), c.SNI, c.ServerPin, []byte(c.Secret), dev)
				if ctx.Err() == nil {
					lg("web ended: %v", err)
				}
				sleepCtx(ctx, 2*time.Second)
			}
		case "ssh":
			err := sshcarrier.Dial(ctx, net.JoinHostPort(e.Host, fmt.Sprint(c.Port)), e.ID.SSHKey, c.ServerPin, c.SSHPool, dev, lg)
			if ctx.Err() == nil {
				lg("ssh ended: %v", err)
			}
		case "xray":
			if err := xrayClient(ctx, e, c, dev, e.Index, lg); err != nil {
				lg("xray: %v", err)
				return
			}
			<-ctx.Done()
		case "frp":
			if err := frpClient(ctx, e, c, dev, e.Index, lg); err != nil && ctx.Err() == nil {
				lg("frp: %v", err)
			}
		case "backhaul":
			if err := backhaulClient(ctx, e, c, dev, e.Index, lg); err != nil && ctx.Err() == nil {
				lg("backhaul: %v", err)
			}
		default:
			lg("unknown proto %q", c.Proto)
		}
	}()
	return h, nil
}

func sleepCtx(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

func toAddr(wire string) func(netip.AddrPort) net.Addr {
	if wire == "icmp" {
		return func(ap netip.AddrPort) net.Addr { return &net.IPAddr{IP: ap.Addr().AsSlice()} }
	}
	return func(ap netip.AddrPort) net.Addr { return net.UDPAddrFromAddrPort(ap) }
}

func endpointFor(c config.Carrier, host string) (string, error) {
	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		return "", fmt.Errorf("resolve %s: %v", host, err)
	}
	var ip net.IP
	for _, x := range ips {
		if x.To4() != nil {
			ip = x
			break
		}
	}
	if ip == nil {
		ip = ips[0]
	}
	port := c.Port
	switch {
	case c.Wire == "icmp":
		port = 1
	case c.Wire == "dns" && port == 0:
		port = 53
	}
	return net.JoinHostPort(ip.String(), fmt.Sprint(port)), nil
}

// ---- exit server ----------------------------------------------------------------

// RunServer starts every carrier of the exit and blocks until ctx ends or a
// carrier fails fatally.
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
	// One UDP/53 (or other DNS port) socket is shared by the noise, fastlane and
	// sayeh DNS carriers; the first byte of the unwrapped payload tells them apart.
	type dnsShare struct{ noise, dtls, sayeh net.PacketConn }
	shares := map[int]*dnsShare{}
	var smu sync.Mutex
	shared := func(port int) (*dnsShare, error) {
		smu.Lock()
		defer smu.Unlock()
		if sp, ok := shares[port]; ok {
			return sp, nil
		}
		pc, err := ops.ListenPacket("udp", net.JoinHostPort(bind, fmt.Sprint(port)))
		if err != nil {
			return nil, err
		}
		go func() { <-ctx.Done(); pc.Close() }()
		parts := shim.SplitN(&shim.Conn{PacketConn: pc, F: &facade.DNS{}, Reply: true}, 3, func(b byte) int {
			switch {
			case b < 10:
				return 0
			case b >= 20 && b <= 25:
				return 1
			case sayeh.FirstByteIsSayeh(b):
				return 2
			}
			return -1
		})
		sp := &dnsShare{parts[0], parts[1], parts[2]}
		shares[port] = sp
		return sp, nil
	}
	wire := func(sc config.ServerCarrier, which func(*dnsShare) net.PacketConn) (net.PacketConn, error) {
		switch sc.Wire {
		case "udp":
			pc, err := ops.ListenPacket("udp", net.JoinHostPort(bind, fmt.Sprint(sc.Port)))
			if err == nil {
				go func() { <-ctx.Done(); pc.Close() }()
			}
			return pc, err
		case "dns":
			port := sc.Port
			if port == 0 {
				port = 53
			}
			sp, err := shared(port)
			if err != nil {
				return nil, err
			}
			return which(sp), nil
		case "icmp":
			pc, err := ops.ListenPacket("ip4:icmp", bind)
			if err != nil {
				return nil, err
			}
			go func() { <-ctx.Done(); pc.Close() }()
			return &shim.Conn{PacketConn: pc, F: &facade.ICMP{ID: sc.ICMPID}, Reply: true}, nil
		}
		return nil, fmt.Errorf("unknown wire %q", sc.Wire)
	}

	errc := make(chan error, len(s.Carriers))
	started := 0
	for _, sc := range s.Carriers {
		lg := func(f string, a ...any) { logf("[exit/"+sc.Name+"] "+f, a...) }
		srvIP, cliIP, err := Addrs(sc.Subnet)
		if err != nil {
			return err
		}
		devName := "fs" + sc.Short
		p := proto(sc.Carrier)
		entryIP := ""
		if len(s.Clients) > 0 {
			entryIP = s.Clients[0].PublicIP
		}
		external := true
		switch p {
		case "lightway":
			err = lightwayServer(ctx, sc, bind, devName, srvIP, cliIP, lg)
		case "khaymali":
			err = khaymaliServer(ctx, sc, bind, devName, srvIP, s.Clients, lg)
		case "golden-gre":
			devName = fmt.Sprintf("gre%d%d", 50+s.Index%40, sc.GREKey%10)
			if entryIP == "" {
				err = errors.New("golden-gre needs the entry's public IP (set it in the wizard)")
				break
			}
			err = goldenGRE(ctx, fmt.Sprintf("fl%d", s.Index), devName, s.Host, entryIP, srvIP+"/30", sc.Wire, sc.GREKey, sc.Secret, lg)
		case "vxlan", "gre":
			if entryIP == "" {
				err = fmt.Errorf("%s needs the entry's public IP (set it in the wizard)", p)
				break
			}
			id := sc.VNI
			if p == "gre" {
				id = sc.GREKey
			}
			err = kernelLink(ctx, p, devName, "", entryIP, sc.Port, id, srvIP+"/30", lg)
		case "6to4":
			if entryIP == "" {
				err = errors.New("6to4 needs the entry's public IP (set it in the wizard)")
				break
			}
			err = sixToFour(ctx, devName, s.Host, entryIP, srvIP+"/30", sc.GREKey, false, lg)
		case "4in6":
			entry6 := ""
			if len(s.Clients) > 0 {
				entry6 = s.Clients[0].PublicIP6
			}
			err = fourInSix(ctx, devName, sc.RemoteV6, entry6, srvIP+"/30", lg)
		default:
			external = false
		}
		if external {
			if err != nil {
				lg("not started: %v", err)
				continue
			}
			started++
			go speed.ServeWhenReady(ctx, net.JoinHostPort(srvIP, fmt.Sprint(speed.Port)))
			continue
		}

		if p == "sayeh" {
			w, err := wire(sc, func(d *dnsShare) net.PacketConn { return d.sayeh })
			if err != nil {
				lg("not started: %v", err)
				continue
			}
			var peers []sayeh.Peer
			for _, c := range s.Clients {
				if c.SayehPub != "" {
					peers = append(peers, sayeh.Peer{PublicKey: c.SayehPub, AllowedIP: cliIP + "/32"})
				}
			}
			once := false
			b := &sayeh.Bind{P: sayehParams(sc.Sayeh), ToAddr: toAddr(sc.Wire), Listen: func() (net.PacketConn, error) {
				if once {
					return nil, errors.New("sayeh exit socket cannot be reopened")
				}
				once = true
				return w, nil
			}}
			d, err := sayeh.Start(devName, MTU, b, sc.SayehPriv, peers, lg)
			if err != nil {
				lg("not started: %v", err)
				continue
			}
			if err := ops.SetupTun(devName, srvIP+"/30", MTU); err != nil {
				d.Close()
				lg("not started: %v", err)
				continue
			}
			go func() { <-ctx.Done(); d.Close() }()
			go speed.ServeWhenReady(ctx, net.JoinHostPort(srvIP, fmt.Sprint(speed.Port)))
			started++
			continue
		}

		dev, err := tun.Open(devName)
		if err != nil {
			lg("not started: %v", err)
			continue
		}
		if err = ops.SetupTun(devName, srvIP+"/30", MTU); err != nil {
			dev.Close()
			lg("not started: %v", err)
			continue
		}
		go speed.ServeWhenReady(ctx, net.JoinHostPort(srvIP, fmt.Sprint(speed.Port)))
		started++
		go func() {
			defer dev.Close()
			switch p {
			case "fastlane", "noise":
				var w net.PacketConn
				var err error
				if sc.Wire == "raw-tcp" || sc.Wire == "spoof" {
					w, err = rawServerConn(sc.Carrier, entryIP)
				} else {
					w, err = wire(sc, func(d *dnsShare) net.PacketConn {
						if p == "noise" {
							return d.noise
						}
						return d.dtls
					})
				}
				if err != nil {
					errc <- fmt.Errorf("%s: %w", sc.Name, err)
					return
				}
				if p == "fastlane" {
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
			case "ssh":
				l, err := net.Listen("tcp", net.JoinHostPort(bind, fmt.Sprint(sc.Port)))
				if err != nil {
					errc <- err
					return
				}
				var authKeys []string
				for _, cl := range s.Clients {
					if cl.SSHPub != "" {
						authKeys = append(authKeys, cl.SSHPub)
					}
				}
				errc <- sshcarrier.Serve(ctx, l, sc.SSHHostKey, authKeys, dev, lg)
			case "xray":
				errc <- xrayServer(ctx, sc, bind, dev, s.Index, lg)
			case "frp":
				errc <- frpServer(ctx, sc, bind, dev, s.Index, lg)
			case "backhaul":
				errc <- backhaulServer(ctx, sc, bind, dev, s.Index, lg)
			default:
				errc <- errors.New("unknown proto " + sc.Proto)
			}
		}()
	}
	if started == 0 {
		return errors.New("no carrier could be started")
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errc:
		return err
	}
}
