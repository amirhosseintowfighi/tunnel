package web

import (
	"bufio"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"
)

// Front stands before a helper program that speaks WebSocket. FastLane does the
// TLS (Chrome's ClientHello, a pinned certificate) and lets only the other
// server reach the program; everybody else sees an ordinary site.
type Front struct {
	Cert      *tls.Certificate // the accepting side; nil = no TLS
	Host, Pin string           // the dialing side; no Pin = no TLS
	Secret    []byte
	Program   string // a path of the program that gives it away; the wire shows another one
}

const maxHead = 16 << 10

var headEnd = []byte("\r\n\r\n")

func (f Front) path() string {
	m := hmac.New(sha256.New, f.Secret)
	m.Write([]byte("lane-front path"))
	return "/" + hex.EncodeToString(m.Sum(nil)[:12])
}

// Dial takes over a connection to the other server. What the program writes
// first must be an HTTP request; it is changed on its way.
func (f Front) Dial(ctx context.Context, c net.Conn) (net.Conn, error) {
	if f.Pin != "" {
		c.SetDeadline(time.Now().Add(handshakeTimeout))
		u, err := chrome(ctx, c, f.Host, f.Pin)
		if err != nil {
			return nil, err
		}
		c.SetDeadline(time.Time{})
		c = u
	}
	return &frontOut{Conn: c, f: f}, nil
}

type frontOut struct {
	net.Conn
	f    Front
	head []byte
	done bool
}

func (o *frontOut) Write(p []byte) (int, error) {
	if o.done {
		return o.Conn.Write(p)
	}
	o.head = append(o.head, p...)
	i := bytes.Index(o.head, headEnd)
	if i < 0 {
		if len(o.head) > maxHead {
			return 0, errors.New("that is no HTTP request")
		}
		return len(p), nil
	}
	h, err := o.f.outgoing(string(o.head[:i]))
	if err != nil {
		return 0, err
	}
	if _, err := o.Conn.Write(append(h, o.head[i:]...)); err != nil {
		return 0, err
	}
	o.done, o.head = true, nil
	return len(p), nil
}

func (f Front) outgoing(head string) ([]byte, error) {
	l := strings.Split(head, "\r\n")
	w := strings.Split(l[0], " ")
	if len(w) != 3 {
		return nil, errors.New("that is no HTTP request")
	}
	if f.Program != "" && w[1] == f.Program {
		w[1] = f.path()
	}
	scheme := "http://"
	if f.Pin != "" {
		scheme = "https://"
	}
	out := []string{strings.Join(w, " "), "Host: " + f.Host}
	agent := false
	for _, h := range l[1:] {
		switch name, _, _ := strings.Cut(strings.ToLower(h), ":"); name {
		case "host", "cookie":
			continue
		case "origin":
			h = "Origin: " + scheme + f.Host
		case "user-agent":
			agent = true
		}
		out = append(out, h)
	}
	if !agent {
		out = append(out, "User-Agent: "+userAgent)
	}
	return []byte(strings.Join(append(out, "Cookie: sid="+token(f.Secret, time.Now().Unix())), "\r\n")), nil
}

// ErrStranger is a visitor who was shown the site.
var ErrStranger = errors.New("not the other server")

// Accept looks at the first request of c and answers a stranger itself.
func (f Front) Accept(c net.Conn) (net.Conn, error) {
	c.SetDeadline(time.Now().Add(10 * time.Second))
	if f.Cert != nil {
		c = tls.Server(c, &tls.Config{Certificates: []tls.Certificate{*f.Cert}, NextProtos: []string{"http/1.1"}, MinVersion: tls.VersionTLS12})
	}
	var head []byte
	buf := make([]byte, 4096)
	i := -1
	for i < 0 {
		n, err := c.Read(buf)
		head = append(head, buf[:n]...)
		if i = bytes.Index(head, headEnd); i >= 0 {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(head) > maxHead {
			return nil, ErrStranger
		}
	}
	req, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(head[:i+len(headEnd)])))
	if err != nil {
		fmt.Fprint(c, "HTTP/1.1 400 Bad Request\r\nServer: nginx\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
		return nil, ErrStranger
	}
	if ck, _ := req.Cookie("sid"); ck == nil || !checkToken(f.Secret, ck.Value) {
		showDecoy(c)
		return nil, ErrStranger
	}
	c.SetDeadline(time.Time{})
	if f.Program != "" && req.URL.Path == f.path() {
		line := bytes.Index(head, []byte("\r\n"))
		head = slices.Concat([]byte(req.Method+" "+f.Program+" HTTP/1.1"), head[line:])
	}
	return &frontIn{Conn: c, head: head}, nil
}

type frontIn struct {
	net.Conn
	head []byte
}

func (i *frontIn) Read(p []byte) (int, error) {
	if len(i.head) > 0 {
		n := copy(p, i.head)
		i.head = i.head[n:]
		return n, nil
	}
	return i.Conn.Read(p)
}
