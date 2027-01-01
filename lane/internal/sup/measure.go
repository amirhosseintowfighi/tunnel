package sup

// Measuring one carrier.

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/speed"
)

// Bring starts a carrier and waits (max 20s) until traffic passes through it.
func Bring(ctx context.Context, e config.Exit, c config.Carrier, logf carrier.Logf) (*carrier.Handle, CState) {
	st := NewState(e, c)
	st.CheckedAt = time.Now()
	if st.Blocked {
		return nil, st
	}
	var mu sync.Mutex
	last := "" // what the carrier said last: the reason when it does not work
	why := func(s string) string {
		mu.Lock()
		defer mu.Unlock()
		if last == "" {
			return s
		}
		return s + ": " + last
	}
	h, err := carrier.StartClient(ctx, e, c, func(f string, a ...any) {
		mu.Lock()
		last = strings.TrimPrefix(fmt.Sprintf(f, a...), "["+e.Name+"/"+c.Name+"] ")
		mu.Unlock()
		logf(f, a...)
	})
	if err != nil {
		st.Note = err.Error()
		return nil, st
	}
	st.Dev, st.Peer, st.Local = h.Dev, h.Peer, h.Local
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) && ctx.Err() == nil {
		if loss, _ := speed.Probe(h.Local, h.Peer, 1); loss < 100 {
			st.Up = true
			return h, st
		}
		select {
		case <-h.Done:
			st.Note = why("carrier exited")
			return h, st
		case <-time.After(500 * time.Millisecond):
		}
	}
	st.Note = why("no reply through tunnel within 20s")
	return h, st
}

// Rate measures latency, loss and throughput of a carrier that Bring found up.
func Rate(h *carrier.Handle, st CState) CState {
	st, _, _ = rate(h, st, 0, 0, true)
	st.Verdict = st.Rating()
	return st
}

// rate measures one carrier. With capBytes > 0 the download stops after that
// many bytes; it returns the speed over the first mark bytes and the bytes the
// test moved.
func rate(h *carrier.Handle, st CState, capBytes, mark int64, upload bool) (CState, float64, int64) {
	if h == nil || !st.Up {
		return st, 0, 0
	}
	st.LossPct, st.RTTms = speed.Probe(h.Local, h.Peer, 4)
	if st.Link() && st.LossPct < 100 { // it has no speed of its own to measure
		if err := speed.Check(context.Background(), h.Local, h.Peer, 5*time.Second); err != nil {
			st.Up, st.Note, st.Score = false, err.Error(), 0
		}
		return st, 0, 0
	}
	if st.LossPct >= 100 {
		st.Up = false
		st.Note = "probe failed"
		st.Score = 0
		return st, 0, 0
	}
	addr := net.JoinHostPort(h.Peer, fmt.Sprint(speed.Port))
	v, early, moved, err := speed.Capacity(addr, 3, capBytes, mark)
	if err == nil {
		st.DownMbps, st.Note = v, ""
	} else {
		// it answers pings but moves no data: an old good result must not keep it in use
		st.DownMbps, st.Note = 0, "speed test failed: "+err.Error()
	}
	if upload {
		if v, err := speed.MeasureCap(addr, 2, 'U', capBytes); err == nil {
			st.UpMbps = v
		}
	}
	st.Score = score(st)
	st.CheckedAt, st.SpeedAt = time.Now(), time.Now()
	return st, early, moved
}

// Measure = Bring + Rate; the carrier is left running for the caller to stop.
func Measure(ctx context.Context, e config.Exit, c config.Carrier, logf carrier.Logf) (*carrier.Handle, CState) {
	h, st := Bring(ctx, e, c, logf)
	return h, Rate(h, st)
}
