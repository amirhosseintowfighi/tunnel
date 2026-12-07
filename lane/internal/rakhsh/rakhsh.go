// Package rakhsh is the PXCloud-Rakhsh-style transport stack:
//
//	TUN <-> length-framed IP packets <-> KCP (stream mode) + Reed-Solomon FEC <-> DTLS 1.2 (pion) <-> UDP
//
// Both ends authenticate with self-signed ECDSA certificates and pin each
// other's SHA-256 certificate fingerprint (no CA, no lease/licence logic).
package rakhsh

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

	"lane/internal/tun"
	"lane/internal/web"
)

const (
	DataShards   = 10
	ParityShards = 3
	KCPMTU       = 1200 // + 8 FEC + DTLS record overhead stays under 1500
)

// GenCert writes <prefix>.crt / <prefix>.key and returns the pin.
func GenCert(prefix string) (string, error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", err
	}
	t := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: "rakhsh"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(5, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, t, t, &k.PublicKey, k)
	if err != nil {
		return "", err
	}
	kb, _ := x509.MarshalECPrivateKey(k)
	if err = os.WriteFile(prefix+".crt", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		return "", err
	}
	if err = os.WriteFile(prefix+".key", pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb}), 0o600); err != nil {
		return "", err
	}
	s := sha256.Sum256(der)
	return hex.EncodeToString(s[:]), nil
}

func Pin(c tls.Certificate) string {
	s := sha256.Sum256(c.Certificate[0])
	return hex.EncodeToString(s[:])
}

func pinCheck(allowed map[string]bool) func([][]byte, [][]*x509.Certificate) error {
	return func(raw [][]byte, _ [][]*x509.Certificate) error {
		if len(raw) == 0 {
			return errors.New("no certificate")
		}
		s := sha256.Sum256(raw[0])
		if !allowed[hex.EncodeToString(s[:])] {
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

func tune(s *kcp.UDPSession) {
	s.SetStreamMode(true)
	s.SetNoDelay(1, 20, 2, 1) // turbo: nodelay, 20 ms tick, fast resend after 2 dupacks, no congestion window
	s.SetWindowSize(1024, 1024)
	s.SetMtu(KCPMTU)
	s.SetWriteDelay(false)
	s.SetACKNoDelay(true)
}

// RunClient connects (and reconnects) until ctx ends.
func RunClient(ctx context.Context, server *net.UDPAddr, cert tls.Certificate, serverPin string, dev tun.Device, logf func(string, ...any)) error {
	cfg := &dtls.Config{
		Certificates: []tls.Certificate{cert}, InsecureSkipVerify: true,
		VerifyPeerCertificate: pinCheck(map[string]bool{serverPin: true}),
		ExtendedMasterSecret:  dtls.RequireExtendedMasterSecret,
	}
	for ctx.Err() == nil {
		err := func() error {
			dc, err := dtls.Dial("udp", server, cfg)
			if err != nil {
				return err
			}
			defer dc.Close()
			ks, err := kcp.NewConn3(1, server, nil, DataShards, ParityShards, pc{dc, server})
			if err != nil {
				return err
			}
			defer ks.Close()
			tune(ks)
			logf("rakhsh session up (DTLS+KCP+FEC %d/%d)", DataShards, ParityShards)
			return web.Pump(ctx, ks, newReader(ks), dev)
		}()
		logf("session ended: %v", err)
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
	return ctx.Err()
}

// RunServer accepts DTLS peers whose cert pin is in allowed; the latest peer wins.
func RunServer(ctx context.Context, laddr *net.UDPAddr, cert tls.Certificate, allowed []string, dev tun.Device, logf func(string, ...any)) error {
	m := map[string]bool{}
	for _, a := range allowed {
		m[a] = true
	}
	l, err := dtls.Listen("udp", laddr, &dtls.Config{
		Certificates: []tls.Certificate{cert}, ClientAuth: dtls.RequireAnyClientCert,
		VerifyPeerCertificate: pinCheck(m), ExtendedMasterSecret: dtls.RequireExtendedMasterSecret,
	})
	if err != nil {
		return err
	}
	go func() { <-ctx.Done(); l.Close() }()
	var mu sync.Mutex
	var cancelPrev context.CancelFunc
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		go func() {
			ra := c.RemoteAddr()
			kl, err := kcp.ServeConn(nil, DataShards, ParityShards, pc{c, ra})
			if err != nil {
				c.Close()
				return
			}
			ks, err := kl.AcceptKCP()
			if err != nil {
				c.Close()
				return
			}
			tune(ks)
			cctx, cancel := context.WithCancel(ctx)
			mu.Lock()
			if cancelPrev != nil {
				cancelPrev()
			}
			cancelPrev = cancel
			mu.Unlock()
			logf("rakhsh session up from %s", ra)
			err = web.Pump(cctx, ks, newReader(ks), dev)
			logf("session ended: %v", err)
			ks.Close()
			kl.Close()
			c.Close()
		}()
	}
}
