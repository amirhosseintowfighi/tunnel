package speed

import (
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// Sample is one point of a live test.
type Sample struct {
	T    float64 `json:"t"`    // seconds since the test began
	Mbps float64 `json:"mbps"` // rate over the last half second
	Warm bool    `json:"warm"` // inside the warm-up that the result ignores
}

// Live runs a download ('D') or upload ('U') test over streams parallel
// connections for secs seconds, reporting a sample every 500 ms. The first
// quarter of the test (3 s at most) is warm-up and not part of the result,
// because TCP needs a while to reach full speed on a long path.
func Live(ctx context.Context, local, dst string, secs, streams int, mode byte, sample func(Sample)) (float64, int64, error) {
	if secs < 3 || secs > 60 || streams < 1 || streams > 64 {
		return 0, 0, errors.New("bad test parameters")
	}
	warm := min(time.Duration(secs)*time.Second/4, 3*time.Second)
	var total atomic.Int64
	var wg sync.WaitGroup
	start := time.Now()
	end := start.Add(time.Duration(secs) * time.Second)
	errc := make(chan error, streams)
	var conns []net.Conn
	var cmu sync.Mutex
	for i := 0; i < streams; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d := net.Dialer{Timeout: 5 * time.Second}
			if local != "" {
				d.LocalAddr = &net.TCPAddr{IP: net.ParseIP(local)}
			}
			c, err := d.DialContext(ctx, "tcp", dst)
			if err != nil {
				errc <- err
				return
			}
			cmu.Lock()
			conns = append(conns, c)
			cmu.Unlock()
			defer c.Close()
			c.SetDeadline(end.Add(5 * time.Second))
			if _, err := c.Write([]byte{mode, byte(secs)}); err != nil {
				errc <- err
				return
			}
			buf := make([]byte, 32<<10)
			for time.Now().Before(end) && ctx.Err() == nil {
				var n int
				var err error
				if mode == 'U' {
					n, err = c.Write(buf)
				} else {
					n, err = c.Read(buf)
				}
				total.Add(int64(n))
				if err != nil {
					if err != io.EOF {
						errc <- err
					}
					return
				}
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	var atWarm int64
	warmDone := false
	prev, prevT := int64(0), start
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case <-done:
			break loop
		case now := <-tick.C:
			n := total.Load()
			if !warmDone && now.Sub(start) >= warm {
				atWarm, warmDone = n, true
			}
			if sample != nil {
				sample(Sample{T: now.Sub(start).Seconds(), Mbps: float64(n-prev) * 8 / now.Sub(prevT).Seconds() / 1e6, Warm: now.Sub(start) < warm})
			}
			prev, prevT = n, now
			if now.After(end) {
				break loop
			}
		}
	}
	cmu.Lock()
	for _, c := range conns {
		c.Close()
	}
	cmu.Unlock()
	<-done
	n := total.Load()
	el := time.Since(start) - warm
	if !warmDone || el <= 0 || n-atWarm <= 0 {
		select {
		case err := <-errc:
			return 0, n, err
		default:
		}
		if ctx.Err() != nil {
			return 0, n, ctx.Err()
		}
		return 0, n, errors.New("no data went through the tunnel")
	}
	return float64(n-atWarm) * 8 / min(el, time.Duration(secs)*time.Second-warm).Seconds() / 1e6, n, nil
}

// Ping measures round trip, jitter and loss with n TCP connects.
func Ping(local, peer string, n int) (avg, jitter, loss float64) {
	var rtts []float64
	for i := 0; i < n; i++ {
		d := net.Dialer{Timeout: 2 * time.Second, LocalAddr: &net.TCPAddr{IP: net.ParseIP(local)}}
		t0 := time.Now()
		c, err := d.Dial("tcp", net.JoinHostPort(peer, "7777"))
		if err == nil {
			rtts = append(rtts, float64(time.Since(t0).Microseconds())/1000)
			c.Close()
		}
		time.Sleep(100 * time.Millisecond)
	}
	if len(rtts) == 0 {
		return 0, 0, 100
	}
	for _, r := range rtts {
		avg += r
	}
	avg /= float64(len(rtts))
	for i := 1; i < len(rtts); i++ {
		d := rtts[i] - rtts[i-1]
		if d < 0 {
			d = -d
		}
		jitter += d
	}
	if len(rtts) > 1 {
		jitter /= float64(len(rtts) - 1)
	}
	return avg, jitter, 100 * float64(n-len(rtts)) / float64(n)
}
