// Package web is the Sepand-style TCP/TLS lane: a Chrome-fingerprinted TLS
// client talks HTTP/1.1 to a server that serves an ordinary-looking site to
// everyone and switches to a raw packet stream only for a request carrying a
// valid time-bound HMAC cookie. The client pins the server certificate.
package web

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	utls "github.com/refraction-networking/utls"

	"lane/internal/tun"
)

var popts = PumpOpts{Keepalive: 5 * time.Second, Idle: 25 * time.Second}

// handshakeTimeout bounds the TLS handshake and the HTTP answer.
var handshakeTimeout = 15 * time.Second

const Path = "/api/v2/sync"

func token(secret []byte, ts int64) string {
	m := hmac.New(sha256.New, secret)
	fmt.Fprintf(m, "lane-web|%d", ts)
	return fmt.Sprintf("%d.%s", ts, hex.EncodeToString(m.Sum(nil)[:16]))
}

func checkToken(secret []byte, tok string) bool {
	i := strings.IndexByte(tok, '.')
	if i < 0 {
		return false
	}
	ts, err := strconv.ParseInt(tok[:i], 10, 64)
	if err != nil {
		return false
	}
	if d := time.Since(time.Unix(ts, 0)); d > 2*time.Minute || d < -2*time.Minute {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(token(secret, ts)), []byte(tok)) == 1
}

// NewCert makes a throw-away self-signed cert and returns it with its SHA-256 pin.
func NewCert(host string) (tls.Certificate, string, error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	t := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: host},
		DNSNames: []string{host}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(1, 0, 0),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, t, t, &k.PublicKey, k)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	sum := sha256.Sum256(der)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: k}, hex.EncodeToString(sum[:]), nil
}

// PumpOpts tunes Pump. Zero values disable keepalive/idle handling.
type PumpOpts struct{ Keepalive, Idle time.Duration }

// Pump moves length-prefixed IP packets between the stream and the device.
// A zero-length frame is a keepalive.
func Pump(ctx context.Context, c net.Conn, br *bufio.Reader, dev tun.Device, o ...PumpOpts) error {
	var opt PumpOpts
	if len(o) > 0 {
		opt = o[0]
	}
	errc := make(chan error, 3)
	var in <-chan []byte
	if pk, ok := dev.(tun.Packeter); ok {
		in = pk.Packets()
	} else {
		ch := make(chan []byte, 64)
		go func() {
			buf := make([]byte, 65536)
			for {
				n, err := dev.Read(buf)
				if err != nil {
					close(ch)
					return
				}
				ch <- append([]byte(nil), buf[:n]...)
			}
		}()
		in = ch
	}
	var ka <-chan time.Time
	if opt.Keepalive > 0 {
		t := time.NewTicker(opt.Keepalive)
		defer t.Stop()
		ka = t.C
	}
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		for {
			var f []byte
			select {
			case <-stop:
				return
			case <-ka:
				f = []byte{0, 0}
			case p, ok := <-in:
				if !ok {
					errc <- io.EOF
					return
				}
				f = make([]byte, 2+len(p))
				binary.BigEndian.PutUint16(f, uint16(len(p)))
				copy(f[2:], p)
			}
			if _, err := c.Write(f); err != nil {
				errc <- err
				return
			}
		}
	}()
	go func() {
		var h [2]byte
		buf := make([]byte, 65536)
		for {
			if opt.Idle > 0 {
				if d, ok := c.(interface{ SetReadDeadline(time.Time) error }); ok {
					d.SetReadDeadline(time.Now().Add(opt.Idle))
				}
			}
			if _, err := io.ReadFull(br, h[:]); err != nil {
				errc <- err
				return
			}
			n := int(binary.BigEndian.Uint16(h[:]))
			if n == 0 {
				continue
			}
			if _, err := io.ReadFull(br, buf[:n]); err != nil {
				errc <- err
				return
			}
			dev.Write(buf[:n])
		}
	}()
	select {
	case <-ctx.Done():
		c.Close()
		return ctx.Err()
	case err := <-errc:
		c.Close()
		return err
	}
}

// Latest hands out session contexts of which only the newest stays alive: when
// the other side reconnects, the session it left behind must stop at once, or
// it keeps taking packets off the shared device and sending them nowhere.
type Latest struct {
	ctx  context.Context
	mu   sync.Mutex
	prev context.CancelFunc
}

func NewLatest(ctx context.Context) *Latest { return &Latest{ctx: ctx} }

// Next ends the previous session and returns the context of a new one.
func (l *Latest) Next() (context.Context, context.CancelFunc) {
	c, cancel := context.WithCancel(l.ctx)
	l.mu.Lock()
	if l.prev != nil {
		l.prev()
	}
	l.prev = cancel
	l.mu.Unlock()
	return c, cancel
}

const decoy = `<!doctype html><html><head><title>Welcome to nginx!</title></head><body><h1>Welcome to nginx!</h1><p>If you see this page, the nginx web server is successfully installed and working.</p></body></html>`

// Serve accepts TLS connections on l. Anything that is not a valid tunnel
// request receives the decoy page.
func Serve(ctx context.Context, l net.Listener, cert tls.Certificate, secret []byte, dev tun.Device, logf func(string, ...any)) error {
	tl := tls.NewListener(l, &tls.Config{Certificates: []tls.Certificate{cert}, NextProtos: []string{"http/1.1"}, MinVersion: tls.VersionTLS12})
	stop := context.AfterFunc(ctx, func() { l.Close() })
	defer stop()
	defer l.Close()
	last := NewLatest(ctx)
	for {
		c, err := tl.Accept()
		if err != nil {
			return err
		}
		go func() {
			c.SetDeadline(time.Now().Add(10 * time.Second))
			br := bufio.NewReader(c)
			req, err := http.ReadRequest(br)
			if err != nil {
				c.Close()
				return
			}
			ck, _ := req.Cookie("sid")
			if req.URL.Path != Path || ck == nil || !checkToken(secret, ck.Value) {
				fmt.Fprintf(c, "HTTP/1.1 200 OK\r\nServer: nginx\r\nContent-Type: text/html\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", len(decoy), decoy)
				c.Close()
				return
			}
			fmt.Fprint(c, "HTTP/1.1 200 OK\r\nServer: nginx\r\nContent-Type: application/octet-stream\r\nConnection: close\r\n\r\n")
			c.SetDeadline(time.Time{})
			logf("web session from %s", c.RemoteAddr())
			sctx, end := last.Next()
			defer end()
			Pump(sctx, c, br, dev, popts)
		}()
	}
}

// Dial connects with a Chrome ClientHello, verifies the pinned cert and runs the stream.
func Dial(ctx context.Context, addr, sni, pin string, secret []byte, dev tun.Device) error {
	raw, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	// A filter may let the TCP connection open and then drop everything; without
	// a deadline the carrier would wait for the answer for ever.
	raw.SetDeadline(time.Now().Add(handshakeTimeout))
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	defer stop()
	uc := utls.UClient(raw, &utls.Config{
		ServerName: sni, InsecureSkipVerify: true,
		VerifyPeerCertificate: func(raw [][]byte, _ [][]*x509.Certificate) error {
			if len(raw) == 0 {
				return errors.New("no cert")
			}
			s := sha256.Sum256(raw[0])
			if hex.EncodeToString(s[:]) != pin {
				return errors.New("certificate pin mismatch")
			}
			return nil
		},
	}, utls.HelloChrome_Auto)
	if err = uc.HandshakeContext(ctx); err != nil {
		raw.Close()
		return err
	}
	fmt.Fprintf(uc, "GET %s HTTP/1.1\r\nHost: %s\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36\r\nAccept: */*\r\nCookie: sid=%s\r\n\r\n",
		Path, sni, token(secret, time.Now().Unix()))
	br := bufio.NewReader(uc)
	resp, err := http.ReadResponse(br, nil)
	if err != nil {
		uc.Close()
		return err
	}
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "application/octet-stream" {
		uc.Close()
		return errors.New("server returned decoy (bad secret?)")
	}
	raw.SetDeadline(time.Time{})
	return Pump(ctx, uc, br, dev, popts)
}
