package panel

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// sniffListener serves TLS and plain HTTP on the same port: a TLS connection
// starts with a handshake record (0x16); anything else is answered with a
// redirect to https://, so opening http://host:port works instead of failing
// with "Client sent an HTTP request to an HTTPS server".
type sniffListener struct {
	net.Listener
	cfg  *tls.Config
	ch   chan net.Conn
	errc chan error
	once sync.Once
	done chan struct{}
}

func newSniffListener(l net.Listener, cfg *tls.Config) *sniffListener {
	s := &sniffListener{Listener: l, cfg: cfg, ch: make(chan net.Conn), errc: make(chan error, 1), done: make(chan struct{})}
	go s.loop()
	return s
}

func (s *sniffListener) loop() {
	for {
		c, err := s.Listener.Accept()
		if err != nil {
			s.errc <- err
			return
		}
		go s.sniff(c)
	}
}

type peekConn struct {
	net.Conn
	r *bufio.Reader
}

func (p *peekConn) Read(b []byte) (int, error) { return p.r.Read(b) }

func (s *sniffListener) sniff(c net.Conn) {
	c.SetReadDeadline(time.Now().Add(10 * time.Second))
	br := bufio.NewReader(c)
	first, err := br.Peek(1)
	if err != nil {
		c.Close()
		return
	}
	c.SetReadDeadline(time.Time{})
	pc := &peekConn{Conn: c, r: br}
	if first[0] == 0x16 {
		select {
		case s.ch <- tls.Server(pc, s.cfg):
		case <-s.done:
			c.Close()
		}
		return
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(10 * time.Second))
	req, err := http.ReadRequest(br)
	if err != nil {
		return
	}
	host := req.Host
	if host == "" {
		host = c.LocalAddr().String()
	}
	if !strings.Contains(host, ":") || strings.HasSuffix(host, "]") {
		host = net.JoinHostPort(strings.Trim(host, "[]"), portOf(c.LocalAddr()))
	}
	path := req.URL.RequestURI()
	if !strings.HasPrefix(path, "/") {
		path = "/"
	}
	loc := "https://" + host + path
	body := "<a href=\"" + loc + "\">use https</a>\n"
	fmt.Fprintf(c, "HTTP/1.1 308 Permanent Redirect\r\nLocation: %s\r\nContent-Type: text/html\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", loc, len(body), body)
}

func portOf(a net.Addr) string {
	_, p, _ := net.SplitHostPort(a.String())
	return p
}

func (s *sniffListener) Accept() (net.Conn, error) {
	select {
	case c := <-s.ch:
		return c, nil
	case err := <-s.errc:
		s.errc <- err
		return nil, err
	}
}

func (s *sniffListener) Close() error {
	s.once.Do(func() { close(s.done) })
	return s.Listener.Close()
}
