package carrier

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"

	"lane/internal/config"
	"lane/internal/ops"
	"lane/internal/secure"
	"lane/internal/web"
)

// lock is what stands between the internet and a helper program: Accept on the
// side with the public port, Dial on the other one.
type lock interface {
	Dial(ctx context.Context, c net.Conn) (net.Conn, error)
	Accept(c net.Conn) (net.Conn, error)
	tells() bool // a refusal is worth a line in the log
}

type noiseLock []byte

func (k noiseLock) Dial(_ context.Context, c net.Conn) (net.Conn, error) {
	return secure.NewStream(c, k, true)
}
func (k noiseLock) Accept(c net.Conn) (net.Conn, error) { return secure.NewStream(c, k, false) }
func (noiseLock) tells() bool                           { return true }

type siteLock struct{ web.Front }

func (siteLock) tells() bool { return false } // every scanner looks at a web site

// front reports whether FastLane speaks HTTP for the helper program of c.
func front(c config.Carrier) bool {
	return c.Proto == "frp" && c.Transport == "ws" || (c.Proto == "frp" || c.Proto == "backhaul") && c.Via().TLS
}

// lockOf is the lock of a carrier, nil if its program faces the internet
// itself. host is the other server for the dialing side; crt and key are for
// the listening one.
func lockOf(c config.Carrier, host, crt, key string) (lock, error) {
	switch {
	case front(c):
		f := web.Front{Host: host, Secret: []byte(c.Token + "|front|" + c.Subnet)}
		if c.Proto == "frp" {
			f.Program = "/~!frp"
		}
		if c.Via().TLS {
			f.Host, f.Pin = c.SNI, c.ServerPin
			if crt != "" || host == "" {
				p, err := tls.X509KeyPair([]byte(crt), []byte(key))
				if err != nil {
					return nil, fmt.Errorf("the certificate of %s: %w", c.Name, err)
				}
				f.Cert = &p
			}
		}
		return siteLock{f}, nil
	case c.Wrapped:
		return noiseLock(wrapKey(c)), nil
	}
	return nil, nil
}

// openDoor listens on the public address of an exit and passes on to door who
// opens the lock. The context that it returns ends with the listener.
func openDoor(ctx context.Context, sc config.ServerCarrier, public, door, peer string, lg Logf) (context.Context, context.CancelFunc, error) {
	lk, err := lockOf(sc.Carrier, "", sc.CertPEM, sc.KeyPEM)
	if err != nil {
		return nil, nil, err
	}
	l, err := ops.ListenTCP(ctx, public)
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	spawn(ctx, func() {
		defer cancel()
		if err := serveGate(ctx, l, door, lk, peer, lg); err != nil && ctx.Err() == nil {
			lg("%v", err)
		}
	})
	return ctx, cancel, nil
}
