// Package speed is a tiny TCP throughput probe that runs *inside* a tunnel.
package speed

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strconv"
	"time"
)

const Port = 7777

// Serve answers 'D' (download) and 'U' (upload) tests: header = mode, seconds.
// 'C' is a capped download: header = 'C', seconds, uint32 byte cap; the server
// stops after the cap, so a test never sends more than asked for.
func Serve(ctx context.Context, addr string) error {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { l.Close() })
	defer stop()
	defer l.Close()
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		go func() {
			defer c.Close()
			c.SetDeadline(time.Now().Add(10 * time.Second)) // a silent client must not stay
			var h [2]byte
			if _, err := io.ReadFull(c, h[:]); err != nil {
				return
			}
			switch h[0] {
			case 'T':
				relayTelegram(c)
				return
			case 'K': // clock: the exit's time in unix nanoseconds
				var b [8]byte
				binary.BigEndian.PutUint64(b[:], uint64(time.Now().UnixNano()))
				c.Write(b[:])
				return
			}
			d := time.Duration(h[1]) * time.Second
			c.SetDeadline(time.Now().Add(d + 5*time.Second))
			buf := make([]byte, 32<<10)
			end := time.Now().Add(d)
			switch h[0] {
			case 'D':
				for time.Now().Before(end) {
					if _, err := c.Write(buf); err != nil {
						return
					}
				}
			case 'C':
				var cb [4]byte
				if _, err := io.ReadFull(c, cb[:]); err != nil {
					return
				}
				left := int64(binary.BigEndian.Uint32(cb[:]))
				for left > 0 && time.Now().Before(end) {
					n := min(left, int64(len(buf)))
					if _, err := c.Write(buf[:n]); err != nil {
						return
					}
					left -= n
				}
			case 'U':
				io.Copy(io.Discard, c)
			}
		}()
	}
}

// Streams is how many TCP connections a test uses at once. One stream over a
// few seconds at 100+ ms RTT mostly measures TCP slow start, not the tunnel;
// users open many connections, so several parallel streams show the real
// capacity.
const Streams = 4

// Measure returns Mbit/s (mode 'D' download, 'U' upload) over secs seconds.
func Measure(dst string, secs int, mode byte) (float64, error) { return MeasureCap(dst, secs, mode, 0) }

// MeasureCap is Measure that stops after maxBytes in total (0 = no cap).
func MeasureCap(dst string, secs int, mode byte, maxBytes int64) (float64, error) {
	v, _, err := parallel(maxBytes, func(capEach int64) (int64, float64, error) { return measure(dst, secs, mode, capEach) })
	return v, err
}

// Download measures download speed, asking the server to send at most
// maxBytes in total. It also returns how many bytes went through, for
// budgeting. Exits running an older FastLane do not know the capped mode;
// then it falls back to a plain download that the client cuts off.
func Download(dst string, secs int, maxBytes int64) (float64, int64, error) {
	return parallel(maxBytes, func(capEach int64) (int64, float64, error) {
		n, el, err := measure(dst, secs, 'C', capEach)
		if n == 0 && err == io.ErrUnexpectedEOF {
			return measure(dst, secs, 'D', capEach)
		}
		return n, el, err
	})
}

// parallel runs Streams copies of one test at the same time, splitting the
// byte cap between them, and returns total Mbit/s and bytes.
func parallel(maxBytes int64, one func(capEach int64) (int64, float64, error)) (float64, int64, error) {
	capEach := int64(0)
	if maxBytes > 0 {
		capEach = max(maxBytes/Streams, 1)
	}
	type res struct {
		n   int64
		el  float64
		err error
	}
	ch := make(chan res, Streams)
	for i := 0; i < Streams; i++ {
		go func() {
			n, el, err := one(capEach)
			ch <- res{n, el, err}
		}()
	}
	var total int64
	var longest float64
	var firstErr error
	for i := 0; i < Streams; i++ {
		r := <-ch
		total += r.n
		longest = max(longest, r.el)
		if r.err != nil && firstErr == nil {
			firstErr = r.err
		}
	}
	if total == 0 || longest <= 0 {
		if firstErr == nil {
			firstErr = io.ErrUnexpectedEOF
		}
		return 0, total, firstErr
	}
	return float64(total) * 8 / longest / 1e6, total, nil
}

// measure runs one stream and returns bytes moved and seconds taken.
func measure(dst string, secs int, mode byte, maxBytes int64) (int64, float64, error) {
	c, err := net.DialTimeout("tcp", dst, 5*time.Second)
	if err != nil {
		return 0, 0, err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(time.Duration(secs)*time.Second + 8*time.Second))
	hdr := []byte{mode, byte(secs)}
	if mode == 'C' {
		hdr = binary.BigEndian.AppendUint32(hdr, uint32(min(maxBytes, 1<<31)))
	}
	if _, err = c.Write(hdr); err != nil {
		return 0, 0, err
	}
	start := time.Now()
	var n int64
	if mode == 'D' || mode == 'C' {
		var r io.Reader = c
		if maxBytes > 0 {
			r = io.LimitReader(c, maxBytes)
		}
		n, _ = io.Copy(io.Discard, r)
	} else {
		buf := make([]byte, 32<<10)
		for time.Since(start) < time.Duration(secs)*time.Second && (maxBytes == 0 || n < maxBytes) {
			m, err := c.Write(buf)
			n += int64(m)
			if err != nil {
				break
			}
		}
	}
	el := time.Since(start).Seconds()
	if el <= 0 || n == 0 {
		return n, el, io.ErrUnexpectedEOF
	}
	return n, el, nil
}

// Probe checks reachability through a tunnel without ICMP (ICMP carriers need
// the exit kernel to ignore echo requests). It makes n TCP connects from the
// local tunnel address to peer:Port and reports loss % and mean connect time.
func Probe(local, peer string, n int) (lossPct, avgMs float64) {
	ok := 0
	var tot time.Duration
	for i := 0; i < n; i++ {
		d := net.Dialer{Timeout: 2 * time.Second, LocalAddr: &net.TCPAddr{IP: net.ParseIP(local)}}
		t0 := time.Now()
		c, err := d.Dial("tcp", net.JoinHostPort(peer, "7777"))
		if err == nil {
			tot += time.Since(t0)
			ok++
			c.Close()
		}
		if i < n-1 {
			time.Sleep(150 * time.Millisecond)
		}
	}
	if ok == 0 {
		return 100, 0
	}
	return 100 * float64(n-ok) / float64(n), float64(tot.Microseconds()) / 1000 / float64(ok)
}

// ServeWhenReady keeps trying to listen until the address exists (devices
// created later by external programs) and then serves until ctx ends.
func ServeWhenReady(ctx context.Context, addr string) {
	for ctx.Err() == nil {
		if err := Serve(ctx, addr); err == nil || ctx.Err() != nil {
			return
		}
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
}

// TelegramAPI is the one place the 'T' relay connects to. Telegram is
// blocked in some countries; an entry server there reaches the bot API
// through the tunnel instead. The address is fixed, so the relay is not a
// general proxy, and the speed port listens on the tunnel address only.
const TelegramAPI = "api.telegram.org:443"

func relayTelegram(c net.Conn) {
	up, err := net.DialTimeout("tcp", TelegramAPI, 10*time.Second)
	if err != nil {
		return
	}
	defer up.Close()
	idle := func(a net.Conn) { a.SetDeadline(time.Now().Add(2 * time.Minute)) }
	idle(c)
	idle(up)
	done := make(chan struct{}, 2)
	pipe := func(dst, src net.Conn) {
		buf := make([]byte, 32<<10)
		for {
			n, err := src.Read(buf)
			if n > 0 {
				idle(c)
				idle(up)
				if _, werr := dst.Write(buf[:n]); werr != nil {
					break
				}
			}
			if err != nil {
				break
			}
		}
		done <- struct{}{}
	}
	go pipe(up, c)
	go pipe(c, up)
	<-done
}

// DialTelegram opens a connection to the Telegram bot API that goes through
// the tunnel to the exit at peer and leaves from there.
func DialTelegram(ctx context.Context, peer string) (net.Conn, error) {
	d := net.Dialer{Timeout: 5 * time.Second}
	c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(peer, strconv.Itoa(Port)))
	if err != nil {
		return nil, err
	}
	if _, err := c.Write([]byte{'T', 0}); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

// ClockOffset is how far the exit's clock (at peer) is ahead of this one.
// Exits running an older FastLane do not answer.
func ClockOffset(peer string) (time.Duration, time.Duration, error) {
	c, err := net.DialTimeout("tcp", net.JoinHostPort(peer, strconv.Itoa(Port)), 4*time.Second)
	if err != nil {
		return 0, 0, err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(4 * time.Second))
	t0 := time.Now()
	if _, err := c.Write([]byte{'K', 0}); err != nil {
		return 0, 0, err
	}
	var b [8]byte
	if _, err := io.ReadFull(c, b[:]); err != nil {
		return 0, 0, errors.New("the exit runs an older FastLane without a clock check")
	}
	rtt := time.Since(t0)
	remote := time.Unix(0, int64(binary.BigEndian.Uint64(b[:])))
	return remote.Sub(t0.Add(rtt / 2)), rtt, nil
}
