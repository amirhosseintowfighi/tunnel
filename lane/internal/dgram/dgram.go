// Package dgram is the transport stack of the "fastlane" carriers:
//
//	TUN <-> IP packets + adaptive Reed-Solomon FEC <-> DTLS 1.2 (pion) <-> datagram socket
//
// Towards a peer older than v1.1.1 the packets go through a KCP stream instead.
//
// The datagram socket is any net.PacketConn, so the same stack runs over raw
// UDP, a DNS facade or ICMP echo (see internal/shim). Both ends authenticate
// with self-signed ECDSA certificates and pin the peer's SHA-256 fingerprint.
package dgram

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"os"
	"sync"
	"time"

	"github.com/pion/dtls/v3"
	"github.com/xtaci/kcp-go/v5"

	"lane/internal/shim"
	"lane/internal/tun"
	"lane/internal/web"
)

const (
	DataShards   = 10
	ParityShards = 3
	KCPMTU       = 1150 // + FEC 8 + DTLS ~40 + facade (<=~110) stays under 1500
)

var popts = web.PumpOpts{Keepalive: 5 * time.Second, Idle: 25 * time.Second}

// CertPEM generates a self-signed identity and returns PEM cert, PEM key and pin.
func CertPEM(cn string) (crt, key []byte, pin string, err error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return
	}
	t := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: cn}, DNSNames: []string{cn},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(10, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, t, t, &k.PublicKey, k)
	if err != nil {
		return
	}
	kb, _ := x509.MarshalECPrivateKey(k)
	s := sha256.Sum256(der)
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb}), hex.EncodeToString(s[:]), nil
}

// GenCert writes <prefix>.crt / <prefix>.key and returns the pin.
func GenCert(prefix string) (string, error) {
	c, k, pin, err := CertPEM("fastlane")
	if err != nil {
		return "", err
	}
	if err = os.WriteFile(prefix+".crt", c, 0o644); err != nil {
		return "", err
	}
	return pin, os.WriteFile(prefix+".key", k, 0o600)
}

func Pin(c tls.Certificate) string {
	s := sha256.Sum256(c.Certificate[0])
	return hex.EncodeToString(s[:])
}

func pinCheck(ok func(pin string) bool) func([][]byte, [][]*x509.Certificate) error {
	return func(raw [][]byte, _ [][]*x509.Certificate) error {
		if len(raw) == 0 {
			return errors.New("no certificate")
		}
		s := sha256.Sum256(raw[0])
		if !ok(hex.EncodeToString(s[:])) {
			return errors.New("certificate pin not allowed")
		}
		return nil
	}
}

// pc adapts a connected net.Conn (a DTLS session) to the PacketConn kcp-go wants.
type pc struct {
	net.Conn
	addr net.Addr
}

func (p pc) ReadFrom(b []byte) (int, net.Addr, error) {
	n, err := p.Conn.Read(b)
	return n, p.addr, err
}
func (p pc) WriteTo(b []byte, _ net.Addr) (int, error) { return p.Conn.Write(b) }

type noClose struct{ net.PacketConn }

func (noClose) Close() error { return nil }

func tune(s *kcp.UDPSession) {
	s.SetStreamMode(true)
	s.SetNoDelay(1, 20, 2, 1) // turbo: nodelay, 20 ms tick, fast resend after 2 dupacks, no congestion window
	s.SetWindowSize(1024, 1024)
	s.SetMtu(KCPMTU)
	s.SetWriteDelay(false)
	s.SetACKNoDelay(true)
}

// replayWindow lets packets arrive this far out of order. The DTLS default of
// 64 is less than one burst on a fast link.
const replayWindow = 8192

func protocols(old bool) []string {
	if old {
		return nil
	}
	return []string{alpnDatagram}
}

func isDatagram(c *dtls.Conn) bool {
	st, ok := c.ConnectionState()
	return ok && st.NegotiatedProtocol == alpnDatagram
}

type ClientOpts struct {
	Cert      tls.Certificate
	ServerPin string
	// Dial returns a fresh datagram socket and the server address for each (re)connect.
	Dial func() (net.PacketConn, net.Addr, error)
	Dev  tun.Device
	Logf func(string, ...any)
	old  bool // tests: act like a version without datagram mode
}

// RunClient connects (and reconnects) until ctx ends.
func RunClient(ctx context.Context, o ClientOpts) error {
	cfg := &dtls.Config{
		Certificates: []tls.Certificate{o.Cert}, InsecureSkipVerify: true,
		VerifyPeerCertificate: pinCheck(func(p string) bool { return p == o.ServerPin }),
		ExtendedMasterSecret:  dtls.RequireExtendedMasterSecret,
		SupportedProtocols:    protocols(o.old), ReplayProtectionWindow: replayWindow,
	}
	for ctx.Err() == nil {
		err := func() error {
			w, addr, err := o.Dial()
			if err != nil {
				return err
			}
			defer w.Close()
			peer := shim.Dialed(w, addr)
			dc, err := dtls.Client(peer, addr, cfg)
			if err != nil {
				return err
			}
			defer dc.Close()
			hctx, hc := context.WithTimeout(ctx, 15*time.Second)
			err = dc.HandshakeContext(hctx)
			hc()
			if err != nil {
				return err
			}
			if isDatagram(dc) {
				s, err := newSession(dc, peer, o.Dev, true)
				if err != nil {
					return err
				}
				o.Logf("session up (DTLS + FEC, datagrams)")
				return s.run(ctx, dc)
			}
			ks, err := kcp.NewConn3(1, addr, nil, DataShards, ParityShards, pc{dc, addr})
			if err != nil {
				return err
			}
			defer ks.Close()
			tune(ks)
			o.Logf("session up (DTLS+KCP+FEC %d/%d)", DataShards, ParityShards)
			return web.Pump(ctx, ks, newReader(ks), o.Dev, popts)
		}()
		o.Logf("session ended: %v", err)
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
	return ctx.Err()
}

type ServerOpts struct {
	Cert  tls.Certificate
	Allow func(pin string) bool
	Conn  net.PacketConn
	Dev   tun.Device
	Logf  func(string, ...any)
	OnUp  func()
	old   bool // tests
}

// RunServer accepts DTLS peers whose cert pin Allow approves; the latest peer wins.
func RunServer(ctx context.Context, o ServerOpts) error {
	cfg := &dtls.Config{
		Certificates: []tls.Certificate{o.Cert}, ClientAuth: dtls.RequireAnyClientCert,
		VerifyPeerCertificate: pinCheck(o.Allow), ExtendedMasterSecret: dtls.RequireExtendedMasterSecret,
		SupportedProtocols: protocols(o.old), ReplayProtectionWindow: replayWindow,
	}
	l := shim.NewListener(o.Conn)
	var cancelPrev context.CancelFunc
	var mu sync.Mutex
	var open sync.WaitGroup // sessions whose entry has to be told of the end
	var stopped bool
	begin := func() bool {
		mu.Lock()
		defer mu.Unlock()
		if !stopped {
			open.Add(1)
		}
		return !stopped
	}
	go func() {
		<-ctx.Done()
		mu.Lock()
		stopped = true
		mu.Unlock()
		// the goodbyes go through the socket, so they come first
		told := make(chan struct{})
		go func() { open.Wait(); close(told) }()
		select {
		case <-told:
		case <-time.After(time.Second):
		}
		l.Close()
	}()
	for {
		peer, err := l.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		go func() {
			ra := peer.RemoteAddr()
			defer peer.Close()
			c, err := dtls.Server(peer, ra, cfg)
			if err != nil { // a failed handshake from a stranger is not fatal
				return
			}
			hctx, hc := context.WithTimeout(ctx, 15*time.Second)
			err = c.HandshakeContext(hctx)
			hc()
			if err != nil {
				c.Close()
				return
			}
			if !begin() {
				c.Close()
				return
			}
			defer open.Done()
			newest := func() context.Context { // ends the session before this one
				cctx, cancel := context.WithCancel(ctx)
				mu.Lock()
				defer mu.Unlock()
				if cancelPrev != nil {
					cancelPrev()
				}
				cancelPrev = cancel
				return cctx
			}
			if isDatagram(c) {
				defer c.Close()
				s, err := newSession(c, peer, o.Dev, false)
				if err != nil {
					o.Logf("session failed: %v", err)
					return
				}
				o.Logf("session up from %s", ra)
				if o.OnUp != nil {
					o.OnUp()
				}
				err = s.run(newest(), c)
				o.Logf("session ended: %v", err)
				return
			}
			kl, err := kcp.ServeConn(nil, DataShards, ParityShards, noClose{pc{c, ra}})
			if err != nil {
				c.Close()
				return
			}
			// a peer that finished DTLS but never speaks KCP must not be kept
			guard := time.AfterFunc(30*time.Second, func() { kl.Close(); c.Close() })
			ks, err := kl.AcceptKCP()
			guard.Stop()
			if err != nil {
				kl.Close()
				c.Close()
				return
			}
			tune(ks)
			cctx := newest()
			o.Logf("session up from %s", ra)
			if o.OnUp != nil {
				o.OnUp()
			}
			err = web.Pump(cctx, ks, newReader(ks), o.Dev, popts)
			o.Logf("session ended: %v", err)
			ks.Close()
			kl.Close()
			c.Close()
		}()
	}
}
