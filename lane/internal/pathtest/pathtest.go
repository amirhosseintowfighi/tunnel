// Package pathtest finds out what gets through between two servers: one side
// listens for a short while, the other sends, and both count. It can only say
// what happened to these packets; a filter that looks for a protocol inside may
// treat a real tunnel differently.
package pathtest

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

// TokenLen is the length of the secret that both sides know. Nothing is answered
// without it, so a listener is of no use to anybody else.
const TokenLen = 16

const (
	small, large = 64, 1200
	packets      = 16 // half of them large
	stream       = 96 << 10
)

// protos are the kinds that are a protocol of their own next to TCP and UDP.
var protos = map[string]int{"gre": 47, "ip41": 41, "esp": 50, "mpls": 137}

// Kinds lists what can be tested.
var Kinds = []string{"tcp", "udp", "icmp", "gre", "ip41", "esp", "mpls"}

// Check tells what is wrong with a test.
func Check(kind string, port int) error {
	if !slices.Contains(Kinds, kind) {
		return fmt.Errorf("cannot test %.20q", kind)
	}
	if ported := kind == "tcp" || kind == "udp"; ported && (port < 1 || port > 65535) || !ported && port != 0 {
		return errors.New("bad port")
	}
	return nil
}

// Listener answers the packets of one test.
type Listener struct {
	seen  atomic.Int64
	close func() error
	wg    sync.WaitGroup
}

// Seen is how many packets came, for TCP how many connections.
func (l *Listener) Seen() int { return int(l.seen.Load()) }

func (l *Listener) Close() { l.close(); l.wg.Wait() }

// Listen answers a test until ctx ends or Close is called.
func Listen(ctx context.Context, kind, bind string, port int, token []byte) (*Listener, error) {
	if err := Check(kind, port); err != nil {
		return nil, err
	}
	if len(token) != TokenLen {
		return nil, errors.New("bad token")
	}
	l := &Listener{}
	if kind == "tcp" {
		ln, err := net.Listen("tcp4", net.JoinHostPort(bind, strconv.Itoa(port)))
		if err != nil {
			return nil, err
		}
		stop := context.AfterFunc(ctx, func() { ln.Close() })
		l.close = func() error { stop(); return ln.Close() }
		l.wg.Add(1)
		go func() {
			defer l.wg.Done()
			slots := make(chan struct{}, 4)
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				select {
				case slots <- struct{}{}:
				default:
					c.Close()
					continue
				}
				l.wg.Add(1)
				go func() { defer func() { c.Close(); <-slots; l.wg.Done() }(); l.echo(ctx, c, token) }()
			}
		}()
		return l, nil
	}
	pc, err := open(kind, bind, port)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { pc.Close() })
	l.close = func() error { stop(); return pc.Close() }
	l.wg.Add(1)
	go func() {
		defer l.wg.Done()
		b := make([]byte, 2048)
		for n := 0; n < 20*packets; {
			k, from, err := pc.ReadFrom(b)
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					return
				}
				continue
			}
			p, id, ok := unwrap(kind, b[:k], false)
			if !ok || !valid(p, token, 'q') {
				continue
			}
			n++ // no more than a test needs, whoever sends
			l.seen.Add(1)
			p = bytes.Clone(p)
			p[TokenLen] = 'a'
			pc.WriteTo(wrap(kind, p, id, true), from)
		}
	}()
	return l, nil
}

func (l *Listener) echo(ctx context.Context, c net.Conn, token []byte) {
	defer context.AfterFunc(ctx, func() { c.Close() })()
	c.SetDeadline(time.Now().Add(15 * time.Second))
	b := make([]byte, TokenLen)
	if _, err := io.ReadFull(c, b); err != nil || !bytes.Equal(b, token) {
		return
	}
	l.seen.Add(1)
	io.CopyN(c, c, stream)
	io.Copy(io.Discard, io.LimitReader(c, 1)) // until the other side has it all
}

func open(kind, bind string, port int) (net.PacketConn, error) {
	switch kind {
	case "udp":
		return net.ListenPacket("udp4", net.JoinHostPort(bind, strconv.Itoa(port)))
	case "icmp":
		return net.ListenPacket("ip4:icmp", bind)
	}
	return net.ListenPacket("ip4:"+strconv.Itoa(protos[kind]), bind)
}

// A packet is the token, 'q' or 'a', its number, and filling.
func valid(p, token []byte, dir byte) bool {
	return len(p) >= TokenLen+2 && bytes.Equal(p[:TokenLen], token) && p[TokenLen] == dir
}

func wrap(kind string, p []byte, id int, reply bool) []byte {
	switch kind {
	case "icmp":
		t := ipv4.ICMPTypeEcho
		if reply {
			t = ipv4.ICMPTypeEchoReply
		}
		b, _ := (&icmp.Message{Type: t, Body: &icmp.Echo{ID: id, Seq: int(p[TokenLen+1]), Data: p}}).Marshal(nil)
		return b
	case "gre": // a valid header; the protocol is one for experiments
		return append([]byte{0, 0, 0x88, 0xb5}, p...)
	case "esp":
		return append(binary.BigEndian.AppendUint32(nil, 0xfa57), p...)
	}
	return p
}

func unwrap(kind string, b []byte, reply bool) (p []byte, id int, ok bool) {
	switch kind {
	case "icmp":
		m, err := icmp.ParseMessage(1, b)
		if err != nil {
			return nil, 0, false
		}
		e, is := m.Body.(*icmp.Echo)
		if !is || (m.Type == ipv4.ICMPTypeEchoReply) != reply {
			return nil, 0, false
		}
		return e.Data, e.ID, true
	case "gre", "esp":
		if len(b) < 4 {
			return nil, 0, false
		}
		return b[4:], 0, true
	}
	return b, 0, true
}

// Result is what the sending side saw.
type Result struct {
	Sent  int     `json:"sent"` // packets, for TCP connections
	Back  int     `json:"back"` // answers
	Large int     `json:"large"`
	Bytes int64   `json:"bytes,omitempty"` // TCP: how much came back
	RTT   float64 `json:"rtt_ms"`
	Err   string  `json:"err,omitempty"` // refused | timeout | no-route | other text
}

// Send does the test towards host, which listens with the same token.
func Send(ctx context.Context, kind, host string, port int, token []byte) Result {
	if err := Check(kind, port); err != nil {
		return Result{Err: err.Error()}
	}
	if kind == "tcp" {
		return sendTCP(ctx, host, port, token)
	}
	ip, err := net.ResolveIPAddr("ip4", host)
	if err != nil {
		return Result{Err: err.Error()}
	}
	var to net.Addr = ip
	bind := ""
	if kind == "udp" {
		to = &net.UDPAddr{IP: ip.IP, Port: port}
	}
	pc, err := open(kind, bind, 0)
	if err != nil {
		return Result{Err: err.Error()}
	}
	defer pc.Close()
	defer context.AfterFunc(ctx, func() { pc.Close() })()
	var r Result
	var mu sync.Mutex
	at := make([]time.Time, packets)
	id := int(binary.BigEndian.Uint16(token))
	done := make(chan struct{})
	go func() {
		defer close(done)
		b := make([]byte, 2048)
		got := map[byte]bool{}
		for len(got) < packets {
			n, from, err := pc.ReadFrom(b)
			if err != nil {
				if e, ok := err.(net.Error); ok && e.Timeout() || errors.Is(err, net.ErrClosed) {
					return
				}
				continue
			}
			if a, _, _ := net.SplitHostPort(from.String()); a != ip.String() && from.String() != ip.String() {
				continue
			}
			p, _, ok := unwrap(kind, b[:n], true)
			if !ok || !valid(p, token, 'a') && !(kind == "icmp" && valid(p, token, 'q')) { // the kernel answers a ping as it is
				continue
			}
			k := p[TokenLen+1]
			if int(k) >= packets || got[k] {
				continue
			}
			got[k] = true
			mu.Lock()
			r.Back++
			if len(p) >= large {
				r.Large++
			}
			if ms := float64(time.Since(at[k]).Microseconds()) / 1000; r.RTT == 0 || ms < r.RTT {
				r.RTT = ms
			}
			mu.Unlock()
		}
	}()
	pc.SetReadDeadline(time.Now().Add(4 * time.Second))
	for i := range packets {
		size := small
		if i%2 == 1 {
			size = large
		}
		p := make([]byte, size)
		copy(p, token)
		p[TokenLen], p[TokenLen+1] = 'q', byte(i)
		mu.Lock()
		at[i] = time.Now()
		_, err := pc.WriteTo(wrap(kind, p, id, false), to)
		if err == nil {
			r.Sent++
		} else if r.Err == "" {
			r.Err = short(err)
		}
		mu.Unlock()
		select {
		case <-ctx.Done():
		case <-time.After(100 * time.Millisecond):
		}
	}
	<-done
	mu.Lock()
	defer mu.Unlock()
	if r.Sent > 0 {
		r.Err = ""
	}
	return r
}

func sendTCP(ctx context.Context, host string, port int, token []byte) Result {
	r := Result{Sent: 1}
	t := time.Now()
	d := net.Dialer{Timeout: 6 * time.Second}
	c, err := d.DialContext(ctx, "tcp4", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		r.Err = short(err)
		return r
	}
	defer c.Close()
	defer context.AfterFunc(ctx, func() { c.Close() })()
	r.Back, r.RTT = 1, float64(time.Since(t).Microseconds())/1000
	if token == nil { // something else listens there
		return r
	}
	c.SetDeadline(time.Now().Add(8 * time.Second))
	go func() {
		c.Write(token)
		c.Write(make([]byte, stream))
	}()
	r.Bytes, err = io.Copy(io.Discard, io.LimitReader(c, stream))
	if r.Bytes < stream {
		r.Err = "cut"
		if err != nil && r.Bytes == 0 {
			r.Err = short(err)
		}
	}
	return r
}

func short(err error) string {
	var ne net.Error
	switch {
	case errors.Is(err, syscall.ECONNREFUSED):
		return "refused"
	case errors.Is(err, syscall.ECONNRESET):
		return "reset"
	case errors.Is(err, syscall.ENETUNREACH), errors.Is(err, syscall.EHOSTUNREACH):
		return "no-route"
	case errors.As(err, &ne) && ne.Timeout():
		return "timeout"
	}
	return err.Error()
}

// Verdict puts both sides' counts into one word. seen is what the listener
// counted, -1 if that is not known.
//
//	ok        it gets through in both directions
//	lossy     a part of it is lost
//	small     only small packets get through
//	cut       the connection opens but the data stops
//	noanswer  it arrives, but the answers do not come back
//	blocked   nothing arrives
//	closed    the other side was reached and refused
//	failed    this server could not send
func Verdict(kind string, r Result, seen int) string {
	switch {
	case r.Sent == 0 || r.Err == "no-route":
		return "failed"
	case kind == "tcp" && r.Back > 0 && r.Err != "":
		return "cut"
	case kind == "tcp" && r.Back > 0:
		return "ok"
	case r.Err == "refused" || r.Err == "reset":
		return "closed"
	case r.Back == 0 && seen > 0:
		return "noanswer"
	case r.Back == 0:
		return "blocked"
	case r.Large == 0:
		return "small"
	case r.Back*4 < r.Sent*3:
		return "lossy"
	}
	return "ok"
}
