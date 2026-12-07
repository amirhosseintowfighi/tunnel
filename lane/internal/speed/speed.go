// Package speed is a tiny TCP throughput probe that runs *inside* a tunnel.
package speed

import (
	"context"
	"encoding/binary"
	"io"
	"net"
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
	go func() { <-ctx.Done(); l.Close() }()
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		go func() {
			defer c.Close()
			var h [2]byte
			if _, err := io.ReadFull(c, h[:]); err != nil {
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

// Measure returns download Mbit/s (client pulls from the server) over secs seconds.
func Measure(dst string, secs int, mode byte) (float64, error) { return MeasureCap(dst, secs, mode, 0) }

// MeasureCap is Measure that stops after maxBytes (0 = no cap).
func MeasureCap(dst string, secs int, mode byte, maxBytes int64) (float64, error) {
	v, _, err := measure(dst, secs, mode, maxBytes)
	return v, err
}

// Download measures download speed, asking the server to send at most maxBytes.
// It also returns how many bytes went through, for budgeting. Exits running an
// older FastLane do not know the capped mode; then it falls back to a plain
// download that the client cuts off at maxBytes.
func Download(dst string, secs int, maxBytes int64) (float64, int64, error) {
	v, n, err := measure(dst, secs, 'C', maxBytes)
	if n == 0 && err == io.ErrUnexpectedEOF {
		return measure(dst, secs, 'D', maxBytes)
	}
	return v, n, err
}

func measure(dst string, secs int, mode byte, maxBytes int64) (float64, int64, error) {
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
		return 0, n, io.ErrUnexpectedEOF
	}
	return float64(n) * 8 / el / 1e6, n, nil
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
