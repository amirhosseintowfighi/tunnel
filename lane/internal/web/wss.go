package web

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"strings"
	"time"

	"lane/internal/tun"
)

// WSS is a WebSocket in TLS 1.3 that carries the packets. Whoever does not know
// the path and the secret sees an ordinary nginx.
type WSS struct {
	SNI, Host, Path string // no Host = the SNI
	Pin             string // SHA-256 of the server's certificate
	Secret          []byte
}

func acceptKey(key string) string {
	s := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11")) // fixed by RFC 6455, no protection
	return base64.StdEncoding.EncodeToString(s[:])
}

func hasToken(h http.Header, name, want string) bool {
	for _, v := range h.Values(name) {
		for t := range strings.SplitSeq(v, ",") {
			if strings.EqualFold(strings.TrimSpace(t), want) {
				return true
			}
		}
	}
	return false
}

func (s WSS) mine(r *http.Request) bool {
	ck, err := r.Cookie("sid")
	k, bad := base64.StdEncoding.DecodeString(r.Header.Get("Sec-WebSocket-Key"))
	return err == nil && checkToken(s.Secret, ck.Value) && r.URL.Path == s.Path && r.Method == http.MethodGet && r.ProtoAtLeast(1, 1) &&
		hasToken(r.Header, "Connection", "upgrade") && hasToken(r.Header, "Upgrade", "websocket") &&
		r.Header.Get("Sec-WebSocket-Version") == "13" && bad == nil && len(k) == 16
}

// accept does the server's half of the handshake on a new connection.
func (s WSS) accept(c net.Conn) (*wsConn, error) {
	c.SetDeadline(time.Now().Add(10 * time.Second))
	lim := &io.LimitedReader{R: c, N: maxHead}
	br := bufio.NewReaderSize(lim, 32<<10)
	r, err := http.ReadRequest(br)
	if err != nil {
		if !errors.Is(err, io.EOF) {
			nginx(c, 400, true) // goes nowhere if there is no TLS session
		}
		return nil, err
	}
	if !s.mine(r) {
		switch {
		case r.Method != http.MethodGet && r.Method != http.MethodHead:
			nginx(c, 405, true)
		case r.URL.Path != "/" && r.URL.Path != "/index.html":
			nginx(c, 404, r.Method == http.MethodGet)
		default:
			nginx(c, 200, r.Method == http.MethodGet)
		}
		return nil, ErrStranger
	}
	if _, err := fmt.Fprintf(c, "HTTP/1.1 101 Switching Protocols\r\nServer: nginx\r\nDate: %s\r\nConnection: upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Accept: %s\r\n\r\n",
		time.Now().UTC().Format(http.TimeFormat), acceptKey(r.Header.Get("Sec-WebSocket-Key"))); err != nil {
		return nil, err
	}
	lim.N = math.MaxInt64
	c.SetDeadline(time.Time{})
	return newWS(c, br, false), nil
}

// nginx answers like the web server does without any site of its own.
func nginx(c net.Conn, code int, body bool) {
	line := fmt.Sprintf("%d %s", code, http.StatusText(code))
	switch code {
	case 404:
		line = "404 Not Found"
	case 405:
		line = "405 Not Allowed"
	}
	page := decoy
	if code != 200 {
		page = "<html>\r\n<head><title>" + line + "</title></head>\r\n<body>\r\n<center><h1>" + line + "</h1></center>\r\n<hr><center>nginx</center>\r\n</body>\r\n</html>\r\n"
	}
	head := fmt.Sprintf("HTTP/1.1 %s\r\nServer: nginx\r\nDate: %s\r\nContent-Type: text/html\r\nContent-Length: %d\r\nConnection: close\r\n\r\n", line, time.Now().UTC().Format(http.TimeFormat), len(page))
	if !body {
		page = ""
	}
	io.WriteString(c, head+page)
}

// Serve takes the connections on l until ctx ends.
func (s WSS) Serve(ctx context.Context, l net.Listener, cert tls.Certificate, dev tun.Device, logf func(string, ...any)) error {
	tl := tls.NewListener(l, &tls.Config{Certificates: []tls.Certificate{cert}, NextProtos: []string{"http/1.1"}, MinVersion: tls.VersionTLS13})
	stop := context.AfterFunc(ctx, func() { l.Close() })
	defer stop()
	defer l.Close()
	pools := NewPools(ctx, dev, popts)
	for {
		c, err := tl.Accept()
		if err != nil {
			return err
		}
		go func() {
			defer c.Close()
			w, err := s.accept(c)
			if err != nil {
				return
			}
			logf("web session from %s", c.RemoteAddr())
			pools.Serve(w, bufio.NewReader(w))
		}()
	}
}

// Dial keeps a pool of connections to addr until ctx ends.
func (s WSS) Dial(ctx context.Context, addr string, dev tun.Device, logf func(string, ...any)) {
	DialPool(ctx, PoolSize, func(ctx context.Context) (net.Conn, *bufio.Reader, error) {
		w, err := s.dial(ctx, addr)
		if err != nil {
			return nil, nil, err
		}
		return w, bufio.NewReader(w), nil
	}, dev, popts, logf)
}

func (s WSS) dial(ctx context.Context, addr string) (*wsConn, error) {
	raw, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	raw.SetDeadline(time.Now().Add(handshakeTimeout))
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	defer stop()
	w, err := s.connect(ctx, raw)
	if err != nil {
		raw.Close()
		return nil, err
	}
	raw.SetDeadline(time.Time{})
	return w, nil
}

func (s WSS) connect(ctx context.Context, raw net.Conn) (*wsConn, error) {
	c, err := chrome(ctx, raw, s.SNI, s.Pin)
	if err != nil {
		return nil, err
	}
	host := s.Host
	if host == "" {
		host = s.SNI
	}
	b := make([]byte, 16)
	rand.Read(b)
	key := base64.StdEncoding.EncodeToString(b)
	if _, err := fmt.Fprintf(c, "GET %s HTTP/1.1\r\nHost: %s\r\nConnection: Upgrade\r\nPragma: no-cache\r\nCache-Control: no-cache\r\nUser-Agent: %s\r\nUpgrade: websocket\r\n"+
		"Origin: https://%[2]s\r\nSec-WebSocket-Version: 13\r\nAccept-Language: en-US,en;q=0.9\r\nCookie: sid=%[4]s\r\nSec-WebSocket-Key: %[5]s\r\n\r\n",
		s.Path, host, userAgent, token(s.Secret, time.Now().Unix()), key); err != nil {
		return nil, err
	}
	br := bufio.NewReaderSize(c, 32<<10)
	r, err := http.ReadResponse(br, nil)
	if err != nil {
		return nil, err
	}
	switch {
	case r.StatusCode != http.StatusSwitchingProtocols:
		return nil, fmt.Errorf("the server showed its site (%d): is the secret or the path another one, or a clock wrong?", r.StatusCode)
	case !hasToken(r.Header, "Upgrade", "websocket") || !hasToken(r.Header, "Connection", "upgrade") || r.Header.Get("Sec-WebSocket-Accept") != acceptKey(key):
		return nil, errors.New("the server does not speak WebSocket")
	case r.Header.Get("Sec-WebSocket-Extensions") != "" || r.Header.Get("Sec-WebSocket-Protocol") != "":
		return nil, errors.New("the server chose an extension that was not offered")
	}
	return newWS(c, br, true), nil
}
