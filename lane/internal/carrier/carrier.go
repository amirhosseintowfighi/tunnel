// Package carrier turns a config.Carrier into a running client or exit-side
// transport bound to a layer-3 device.
package carrier

import (
	"context"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"lane/internal/apiway"
	"net"
	"net/netip"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/flynn/noise"

	"lane/internal/config"
	"lane/internal/control"
	"lane/internal/dgram"
	"lane/internal/facade"
	"lane/internal/link"
	"lane/internal/ops"
	"lane/internal/realip"
	"lane/internal/sayeh"
	"lane/internal/secure"
	"lane/internal/shim"
	"lane/internal/six"
	"lane/internal/speed"
	"lane/internal/sshcarrier"
	"lane/internal/steady"
	"lane/internal/tun"
	"lane/internal/web"
)

const MTU = 1200

const kernelMTU = 1400 // of gre and vxlan

type Logf = func(string, ...any)

// spawn runs f in a goroutine that the carrier waits for when it stops, so a
// restart (or a config reload) never races with the previous run's cleanup.
type bgKey struct{}

func withBG(ctx context.Context, wg *sync.WaitGroup) context.Context {
	return context.WithValue(ctx, bgKey{}, wg)
}

func spawn(ctx context.Context, f func()) {
	wg, _ := ctx.Value(bgKey{}).(*sync.WaitGroup)
	if wg == nil {
		go f()
		return
	}
	wg.Add(1)
	go func() { defer wg.Done(); f() }()
}

// waitFor waits until wg is done, at most d.
func waitFor(wg *sync.WaitGroup, d time.Duration) {
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(d):
	}
}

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
	way    atomic.Pointer[relay] // an engine that can go through a link
}

func (h *Handle) Stop() {
	h.cancel()
	select {
	case <-h.Done:
	case <-time.After(10 * time.Second):
	}
}

// ErrNotApproved is why a risky carrier does not run (see config.Carrier.Risk).
var ErrNotApproved = errors.New("it needs your approval first: fastlane carriers")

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
			ops.OnlyICMP(pc, c.ICMPID)
			return &shim.Conn{PacketConn: pc, F: &facade.ICMP{ID: c.ICMPID}}, ra, nil
		}, nil
	}
	return nil, fmt.Errorf("unknown wire %q", c.Wire)
}

// StartClient brings up one carrier towards an exit and returns immediately.
func StartClient(parent context.Context, e config.Exit, c config.Carrier, logf Logf) (*Handle, error) {
	if err := c.Check(); err != nil {
		return nil, err
	}
	if !e.Approved.Allow(c) {
		return nil, ErrNotApproved
	}
	srvIP, cliIP, err := Addrs(c.Subnet)
	if err != nil {
		return nil, err
	}
	bg := &sync.WaitGroup{}
	ctx, cancel := context.WithCancel(withBG(parent, bg))
	h := &Handle{Name: c.Name, Dev: DevName("fl", e.Index, c.Short), Peer: srvIP, Local: cliIP, cancel: cancel, Done: make(chan struct{})}
	lg := func(f string, a ...any) { logf("["+e.Name+"/"+c.Name+"] "+f, a...) }
	fail := func(err error) (*Handle, error) { cancel(); waitFor(bg, 5*time.Second); return nil, err }
	finish := func() { go func() { <-ctx.Done(); waitFor(bg, 8*time.Second); close(h.Done) }() }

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
		if err := Preflight(proto(c), c.Wire); err != nil {
			return fail(err)
		}
		local, remote, err := v4Ends(e.ID.PublicIP, e.Host)
		if err != nil {
			return fail(err)
		}
		if err := goldenGRE(ctx, e.Index, h.Dev, local, remote, cliIP+"/30", c.Wire, c.GREKey, c.Secret, lg); err != nil {
			return fail(err)
		}
		finish()
		return h, nil
	case "vxlan", "gre":
		id := c.VNI
		if proto(c) == "gre" {
			id = c.GREKey
		}
		_, remote, err := v4Ends("", e.Host)
		if err != nil {
			return fail(err)
		}
		if err := kernelLink(ctx, proto(c), h.Dev, "", remote, c.Port, id, cliIP+"/30", kernelMTU, lg); err != nil {
			return fail(err)
		}
		finish()
		return h, nil
	case "6to4":
		local, remote, err := v4Ends(e.ID.PublicIP, e.Host)
		if err != nil {
			return fail(err)
		}
		if err := sixToFour(ctx, h.Dev, local, remote, cliIP+"/30", c.GREKey, true, lg); err != nil {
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
	case config.LinkProto:
		if err := guard(ctx, h.Dev, func() error { return loadGuard(h.Dev, c.Wire, srvIP, nil) }); err != nil {
			return fail(err)
		}
		if c.Wire == "wss" {
			break
		}
		mine, other := e.ID.PublicIP, e.Host
		if c.Wire == "4in6" {
			mine, other = e.ID.PublicIP6, c.RemoteV6
		}
		if err := greLink(ctx, c, h.Dev, mine, other, cliIP+"/30", true, lg); err != nil {
			return fail(err)
		}
		finish()
		return h, nil
	case "ipsec":
		if err := ipsecClient(ctx, e, c, h.Dev, cliIP+"/30", lg); err != nil {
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
	mtu := MTU
	if c.IsLink() {
		mtu = linkMTU(c.Wire)
	}
	if err = ops.SetupTun(h.Dev, cliIP+"/30", mtu); err != nil {
		dev.Close()
		return fail(err)
	}
	go func() {
		defer close(h.Done)
		defer waitFor(bg, 8*time.Second)
		defer cancel()
		defer dev.Close()
		if c.Reversed() {
			if err := reverseEntry(ctx, e, c, dev, lg); err != nil && ctx.Err() == nil {
				lg("%v", err)
			}
			return
		}
		var to target // of an engine
		if config.CanReverse(c.Proto) {
			if to, err = startWay(ctx, e, c, h, lg); err != nil {
				lg("%v", err)
				return
			}
		}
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
			dgram.RunClient(ctx, dgram.ClientOpts{Cert: cert, ServerPin: c.ServerPin, Dial: dial, Dev: dev, Logf: lg})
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
			web.Dial(ctx, net.JoinHostPort(e.Host, fmt.Sprint(c.Port)), c.SNI, c.ServerPin, []byte(c.Secret), dev, lg)
		case "wss", config.LinkProto:
			wss(c).Dial(ctx, net.JoinHostPort(e.Host, fmt.Sprint(c.Port)), dev, lg)
		case "ssh":
			err := sshcarrier.Dial(ctx, net.JoinHostPort(e.Host, fmt.Sprint(c.Port)), e.ID.SSHKey, c.ServerPin, c.SSHPool, dev, lg)
			if ctx.Err() == nil {
				lg("ssh ended: %v", err)
			}
		case "xray":
			if err := xrayClient(ctx, e, c, to, dev, lg); err != nil && ctx.Err() == nil {
				lg("xray: %v", err)
			}
		case "frp":
			if err := frpClient(ctx, e, c, to, dev, lg); err != nil && ctx.Err() == nil {
				lg("frp: %v", err)
			}
		case "backhaul":
			if err := backhaulClient(ctx, e, c, to, dev, lg); err != nil && ctx.Err() == nil {
				lg("backhaul: %v", err)
			}
		default:
			lg("unknown proto %q", c.Proto)
		}
	}()
	return h, nil
}

func wss(c config.Carrier) web.WSS {
	return web.WSS{SNI: c.SNI, Host: c.HTTPHost, Path: c.Path, Pin: c.ServerPin, Secret: []byte(c.Secret)}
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

// requests answers what the entry asks for inside the tunnel of a carrier. Once
// the entry wants IPv6, it asks at the address of that too, until ctx ends.
func (x *exitServer) requests(ctx context.Context, c config.Carrier, dev, srvIP, cliIP string) func(byte, net.Conn) bool {
	handle := func(from net.Addr, pin, op string, in json.RawMessage) (any, error) {
		d, err := realip.DevOf(dev, srvIP, cliIP, c.NoClientAddress())
		d.IPsec = c.Proto == "ipsec"
		if err != nil {
			return nil, err
		}
		switch op {
		case "real-ip":
			return x.real.Handle(d, pin, in)
		case "ipv6":
			// A carrier that replaces the entry's address with one of its own
			// choice (lightway): that is where the answers must go.
			if a, ok := from.(*net.TCPAddr); ok && d.NoSource != "" {
				d.Peer = ""
				if v4 := a.IP.To4(); v4 != nil {
					d.Peer = v4.String()
				}
			}
			return x.real.Handle6(d, pin, in, x.s.NAT)
		case apiway.Op:
			return apiway.Serve(ctx, pin, in)
		}
		if x.ask != nil {
			if out, known, err := x.ask(c, pin, op, in); known {
				return out, err
			}
		}
		return nil, errors.New(string(control.ErrUnknown))
	}
	answer := func(at string) func(byte, net.Conn) bool {
		return func(op byte, conn net.Conn) bool {
			if op != control.Byte || x.real == nil {
				return false
			}
			control.Serve(conn, at, x.allowPin, func(pin, op string, in json.RawMessage) (any, error) { return handle(conn.RemoteAddr(), pin, op, in) })
			return true
		}
	}
	six6, first := six.Addr(srvIP), answer(srvIP)
	var once sync.Once
	return func(op byte, conn net.Conn) bool {
		done := first(op, conn)
		if done && slices.Contains(six.Links(), six.Name(dev)) {
			once.Do(func() {
				spawn(ctx, func() { serveSix(ctx, net.JoinHostPort(six6, fmt.Sprint(speed.Port)), answer(six6)) })
			})
		}
		return done
	}
}

// serveSix answers requests only: what else the port does is there on IPv4.
func serveSix(ctx context.Context, addr string, answer func(byte, net.Conn) bool) {
	slots := make(chan struct{}, 16)
	for ctx.Err() == nil {
		l, err := net.Listen("tcp6", addr)
		if err != nil { // the link is not there now
			sleepCtx(ctx, time.Second)
			continue
		}
		stop := context.AfterFunc(ctx, func() { l.Close() })
		for {
			c, err := l.Accept()
			if err != nil {
				break
			}
			select {
			case slots <- struct{}{}:
			default:
				c.Close()
				continue
			}
			go func() {
				defer func() { c.Close(); <-slots }()
				c.SetDeadline(time.Now().Add(10 * time.Second))
				var b [2]byte // the request and its version
				if _, err := io.ReadFull(c, b[:]); err == nil {
					answer(b[0], c)
				}
			}()
		}
		stop()
		l.Close()
	}
}

func (x *exitServer) allowPin(pin string) bool {
	for _, c := range x.s.Clients {
		if c.CertPin == pin {
			return true
		}
	}
	return false
}

func (x *exitServer) allowPub(pub []byte) bool {
	h := hex.EncodeToString(pub)
	for _, c := range x.s.Clients {
		if c.NoisePub == h {
			return true
		}
	}
	return false
}

// dnsShare is one UDP/53 (or other DNS port) socket shared by the noise,
// fastlane and sayeh DNS carriers; the first byte of the unwrapped payload
// tells them apart.
type dnsShare struct {
	pc    net.PacketConn
	parts []*shim.Part // 0 noise, 1 dtls, 2 sayeh
	used  int          // carriers on it; the last one closes it
}

// listenUDP opens a UDP port of the exit. On most Ubuntu and Debian servers
// systemd-resolved holds port 53 of 127.0.0.53, which makes the port "in use"
// for a socket on all addresses; the server's own address is still free.
func (x *exitServer) listenUDP(port int) (net.PacketConn, error) {
	pc, err := ops.ListenPacket("udp4", net.JoinHostPort(x.bind, fmt.Sprint(port)))
	if errors.Is(err, syscall.EADDRINUSE) && x.bind == "0.0.0.0" {
		if ip := OwnIP(x.s.Host); ip != "" {
			if pc, e := ops.ListenPacket("udp4", net.JoinHostPort(ip, fmt.Sprint(port))); e == nil {
				return pc, nil
			}
		}
	}
	return pc, err
}

func (x *exitServer) shared(port, part int) (net.PacketConn, error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.shares == nil {
		return nil, net.ErrClosed
	}
	sp := x.shares[port]
	if sp == nil || sp.parts[part].Dead() {
		pc, err := x.listenUDP(port)
		if err != nil {
			return nil, err
		}
		sp = &dnsShare{pc: pc, parts: shim.SplitN(&shim.Conn{PacketConn: pc, F: &facade.DNS{}, Reply: true}, 3, func(b byte) int {
			switch {
			case b < 10:
				return 0
			case b >= 20 && b <= 25:
				return 1
			case sayeh.FirstByteIsSayeh(b):
				return 2
			}
			return -1
		})}
		x.shares[port] = sp
	}
	sp.parts[part] = sp.parts[part].Reopen()
	sp.used++
	return &sharePart{Part: sp.parts[part], release: func() {
		x.mu.Lock()
		defer x.mu.Unlock()
		if sp.used--; sp.used == 0 {
			sp.pc.Close()
			if x.shares[port] == sp {
				delete(x.shares, port)
			}
		}
	}}, nil
}

// sharePart is a carrier's part of a shared socket.
type sharePart struct {
	*shim.Part
	once    sync.Once
	release func()
}

func (p *sharePart) Close() error {
	p.Part.Close()
	p.once.Do(p.release)
	return nil
}

func (x *exitServer) closeShares() {
	x.mu.Lock()
	defer x.mu.Unlock()
	for _, sp := range x.shares {
		sp.pc.Close()
	}
	x.shares = nil
}

// wire opens the datagram socket of a carrier; it is closed when ctx ends.
func (x *exitServer) wire(ctx context.Context, sc config.ServerCarrier, part int) (net.PacketConn, error) {
	var pc net.PacketConn
	var err error
	switch sc.Wire {
	case "raw-tcp", "spoof":
		entry, _ := x.entry()
		pc, err = rawServerConn(sc.Carrier, entry)
	case "udp":
		pc, err = x.listenUDP(sc.Port)
	case "dns":
		port := sc.Port
		if port == 0 {
			port = 53
		}
		pc, err = x.shared(port, part)
	case "icmp":
		pc, err = ops.ListenPacket("ip4:icmp", x.bind)
		if err == nil {
			ops.OnlyICMP(pc, sc.ICMPID)
			pc = &shim.Conn{PacketConn: pc, F: &facade.ICMP{ID: sc.ICMPID}, Reply: true}
		}
	default:
		err = fmt.Errorf("unknown wire %q", sc.Wire)
	}
	if err != nil {
		return nil, err
	}
	if proto(sc.Carrier) != "fastlane" { // it closes the wire itself, after its goodbye
		spawn(ctx, func() { <-ctx.Done(); pc.Close() })
	}
	return pc, nil
}

// listen opens a TCP port of the exit.
func (x *exitServer) listen(ctx context.Context, port int, lg Logf) (net.Listener, error) {
	l, err := x.listenTCP(ctx, port, lg)
	if err == nil {
		spawn(ctx, func() { <-ctx.Done(); l.Close() })
	}
	return l, err
}

// listenTCP: as with listenUDP, a program that has the port on a local address
// only (a proxy on 127.0.0.1:443) is not in the way.
func (x *exitServer) listenTCP(ctx context.Context, port int, lg Logf) (net.Listener, error) {
	l, err := ops.ListenTCP(ctx, net.JoinHostPort(x.bind, fmt.Sprint(port)))
	if errors.Is(err, syscall.EADDRINUSE) && x.bind == "0.0.0.0" {
		if ip := OwnIP(x.s.Host); ip != "" {
			if own, e := net.Listen("tcp", net.JoinHostPort(ip, fmt.Sprint(port))); e == nil {
				lg("%v; using only %s", err, own.Addr())
				return own, nil
			}
		}
	}
	return l, err
}

// bindFor finds the address for a program that opens the carrier's port itself
// (xray, frp, backhaul, khaymali, lightway): the usual one, or this server's
// own if a local program is in the way. It opens the port and lets it go again;
// if that fails, the error names the program that has it, which these programs
// would not say.
func (x *exitServer) bindFor(ctx context.Context, sc config.ServerCarrier, lg Logf) (string, error) {
	var at net.Addr
	if sc.Proto == "lightway" && sc.Wire != "tcp" || sc.Via().UDP {
		pc, err := x.listenUDP(sc.Port)
		if err != nil {
			return "", err
		}
		at = pc.LocalAddr()
		pc.Close()
	} else {
		l, err := x.listenTCP(ctx, sc.Port, lg)
		if err != nil {
			return "", err
		}
		at = l.Addr()
		l.Close()
	}
	host, _, err := net.SplitHostPort(at.String())
	if ip := net.ParseIP(host); err != nil || ip == nil || ip.IsUnspecified() {
		return x.bind, nil
	}
	return host, nil
}

// run starts one carrier and blocks until it fails or ctx ends.
func (x *exitServer) run(ctx context.Context, sc config.ServerCarrier, lg Logf) error {
	srvIP, cliIP, err := Addrs(sc.Subnet)
	if err != nil {
		return err
	}
	devName := "fs" + sc.Short
	p := proto(sc.Carrier)
	speedServer := func() {
		spawn(ctx, func() {
			speed.ServeWhenReady(ctx, net.JoinHostPort(srvIP, fmt.Sprint(speed.Port)), x.requests(ctx, sc.Carrier, devName, srvIP, cliIP))
		})
	}
	entryIP, entryIP6 := x.entry()
	needEntry := func() error {
		if entryIP == "" {
			return fmt.Errorf("%s needs the entry's public IP (set it in the wizard)", p)
		}
		return nil
	}

	bind := x.bind
	if sc.Reversed() {
		if err := sc.Check(); err != nil {
			return err
		}
		if err := needEntry(); err != nil {
			return err
		}
		p = "" // no port of its own
	}
	switch p {
	case "xray", "frp", "backhaul", "khaymali", "lightway":
		if bind, err = x.bindFor(ctx, sc, lg); err != nil {
			return err
		}
	}
	external := true
	switch p {
	case "lightway":
		err = lightwayServer(ctx, sc, bind, devName, srvIP, cliIP, lg)
	case "khaymali":
		err = khaymaliServer(ctx, sc, bind, devName, srvIP, cliIP, x.s.Clients, lg)
	case "golden-gre", "6to4", "vxlan", "gre":
		if err = needEntry(); err != nil {
			break
		}
		var local, remote string
		if local, remote, err = v4Ends(x.s.Host, entryIP); err != nil {
			break
		}
		switch p {
		case "golden-gre":
			if err = Preflight(p, sc.Wire); err != nil {
				break
			}
			err = goldenGRE(ctx, x.s.Index, devName, local, remote, srvIP+"/30", sc.Wire, sc.GREKey, sc.Secret, lg)
		case "6to4":
			err = sixToFour(ctx, devName, local, remote, srvIP+"/30", sc.GREKey, false, lg)
		case "vxlan":
			err = kernelLink(ctx, p, devName, "", remote, sc.Port, sc.VNI, srvIP+"/30", kernelMTU, lg)
		case "gre":
			err = kernelLink(ctx, p, devName, "", remote, sc.Port, sc.GREKey, srvIP+"/30", kernelMTU, lg)
		}
	case "4in6":
		err = fourInSix(ctx, devName, sc.RemoteV6, entryIP6, srvIP+"/30", lg)
	case config.LinkProto:
		if err = x.guardLink(ctx, sc.Carrier, devName, cliIP); err != nil {
			return err
		}
		if sc.Wire != "wss" {
			return x.serveLink(ctx, sc, devName, srvIP, lg)
		}
		external = false
	case "ipsec":
		err = ipsecServer(ctx, sc.Carrier, x.s.Host, x.bind, devName, srvIP+"/30", lg)
	default:
		external = false
	}
	if external {
		if err != nil {
			return err
		}
		speedServer()
		<-ctx.Done()
		return ctx.Err()
	}

	if p == "sayeh" {
		w, err := x.wire(ctx, sc, 2)
		if err != nil {
			return err
		}
		var peers []sayeh.Peer
		_, own := steady.Addrs(x.s)
		for _, c := range x.s.Clients {
			if c.SayehPub != "" {
				allowed := cliIP + "/32"
				if a := own[c.CertPin]; a != "" {
					allowed += "," + a + "/32"
				}
				if x.s.RealIP {
					allowed = "0.0.0.0/0" // the rules of realip check the sources
				}
				peers = append(peers, sayeh.Peer{PublicKey: c.SayehPub, AllowedIP: allowed})
			}
		}
		opened := false
		b := &sayeh.Bind{P: sayehParams(sc.Sayeh), ToAddr: toAddr(sc.Wire), Listen: func() (net.PacketConn, error) {
			if opened {
				return nil, errors.New("sayeh exit socket cannot be reopened")
			}
			opened = true
			return w, nil
		}}
		d, err := sayeh.Start(devName, MTU, b, sc.SayehPriv, peers, lg)
		if err != nil {
			return err
		}
		defer d.Close()
		if err := ops.SetupTun(devName, srvIP+"/30", MTU); err != nil {
			return err
		}
		speedServer()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-d.Wait():
			return errors.New("the WireGuard device closed")
		}
	}

	dev, err := tun.Open(devName)
	if err != nil {
		return err
	}
	defer dev.Close()
	if sc.IsLink() {
		if err = ops.SetupTun(devName, srvIP+"/30", linkMTU(sc.Wire)); err != nil {
			return err
		}
		spawn(ctx, func() { speed.ServeEcho(ctx, at(srvIP, speed.Port)) })
	} else {
		if err = ops.SetupTun(devName, srvIP+"/30", MTU); err != nil {
			return err
		}
		speedServer()
	}
	if sc.Reversed() {
		return reverseExit(ctx, sc, entryIP, dev, lg)
	}
	switch p {
	case "fastlane":
		w, err := x.wire(ctx, sc, 1)
		if err != nil {
			return err
		}
		cert, err := tls.X509KeyPair([]byte(sc.CertPEM), []byte(sc.KeyPEM))
		if err != nil {
			w.Close()
			return err
		}
		return dgram.RunServer(ctx, dgram.ServerOpts{Cert: cert, Allow: x.allowPin, Conn: w, Dev: dev, Logf: lg})
	case "noise":
		w, err := x.wire(ctx, sc, 0)
		if err != nil {
			return err
		}
		priv, err := hex.DecodeString(sc.NoisePriv)
		if err != nil {
			return fmt.Errorf("noise key: %w", err)
		}
		pub, err := secure.PublicFromPrivate(priv)
		if err != nil {
			return fmt.Errorf("noise key: %w", err)
		}
		l := link.New(link.Config{Server: true, Static: noise.DHKey{Private: priv, Public: pub}, Allow: x.allowPub, Conn: w,
			Facades: []facade.Facade{facade.Raw{}}, Dev: dev, MaxPad: 32, MaxFrame: MTU, Logf: lg})
		return l.RunNoClose(ctx)
	case "web", "wss", config.LinkProto:
		cert, err := tls.X509KeyPair([]byte(sc.CertPEM), []byte(sc.KeyPEM))
		if err != nil {
			return err
		}
		l, err := x.listen(ctx, sc.Port, lg)
		if err != nil {
			return err
		}
		if sc.IsWSS() {
			return wss(sc.Carrier).Serve(ctx, l, cert, dev, lg)
		}
		return web.Serve(ctx, l, cert, []byte(sc.Secret), dev, lg)
	case "ssh":
		l, err := x.listen(ctx, sc.Port, lg)
		if err != nil {
			return err
		}
		var authKeys []string
		for _, cl := range x.s.Clients {
			if cl.SSHPub != "" {
				authKeys = append(authKeys, cl.SSHPub)
			}
		}
		return sshcarrier.Serve(ctx, l, sc.SSHHostKey, authKeys, dev, lg)
	case "xray":
		return xrayServer(ctx, sc, bind, dev, lg)
	case "frp":
		return frpServer(ctx, sc, bind, entryIP, dev, lg)
	case "backhaul":
		return backhaulServer(ctx, sc, bind, entryIP, dev, lg)
	}
	return errors.New("unknown proto " + sc.Proto)
}
