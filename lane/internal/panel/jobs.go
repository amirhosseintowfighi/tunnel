package panel

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"slices"
	"sort"
	"sync"
	"time"

	"lane/internal/speed"
	"lane/internal/sup"
)

// Job is a speed test (one carrier) or a comparison (every live carrier of an exit).
type Job struct {
	ID      string         `json:"id"`
	Kind    string         `json:"kind"` // test | compare
	Exit    string         `json:"exit"`
	Carrier string         `json:"carrier,omitempty"`
	Secs    int            `json:"secs"`
	Streams int            `json:"streams"`
	Phase   string         `json:"phase"` // ping | download | upload | done | error | cancelled
	Started time.Time      `json:"started"`
	Ping    float64        `json:"ping_ms"`
	Jitter  float64        `json:"jitter_ms"`
	Loss    float64        `json:"loss_pct"`
	Down    float64        `json:"down_mbps"`
	Up      float64        `json:"up_mbps"`
	Bytes   int64          `json:"bytes"`
	DownS   []speed.Sample `json:"down_samples"`
	UpS     []speed.Sample `json:"up_samples"`
	Rows    []CompareRow   `json:"rows,omitempty"`
	Error   string         `json:"error,omitempty"`
	cancel  context.CancelFunc
}

type CompareRow struct {
	Carrier string  `json:"carrier"`
	Proto   string  `json:"proto"`
	Wire    string  `json:"wire,omitempty"`
	Up      bool    `json:"up"`
	Ping    float64 `json:"ping_ms"`
	Loss    float64 `json:"loss_pct"`
	Down    float64 `json:"down_mbps"`
	Upl     float64 `json:"up_mbps"`
	State   string  `json:"state"` // waiting | testing | done | failed
	Note    string  `json:"note,omitempty"`
}

type Jobs struct {
	mu   sync.Mutex
	list []*Job
}

func NewJobs() *Jobs { return &Jobs{} }

var errBusy = errors.New("another test is running")

// add starts a job unless one is running already.
func (j *Jobs) add(x *Job) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.busy() {
		return errBusy
	}
	j.list = append(j.list, x)
	if len(j.list) > 20 {
		j.list = j.list[len(j.list)-20:]
	}
	return nil
}

func (j *Jobs) running() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.busy()
}

func (j *Jobs) busy() bool {
	for _, x := range j.list {
		if x.Phase != "done" && x.Phase != "error" && x.Phase != "cancelled" {
			return true
		}
	}
	return false
}

// Get returns a copy of a job.
func (j *Jobs) Get(id string) (Job, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, x := range j.list {
		if x.ID == id {
			c := *x
			c.DownS = append([]speed.Sample(nil), x.DownS...)
			c.UpS = append([]speed.Sample(nil), x.UpS...)
			c.Rows = append([]CompareRow(nil), x.Rows...)
			return c, true
		}
	}
	return Job{}, false
}

// List returns the recent jobs without their samples, newest first.
func (j *Jobs) List() []Job {
	j.mu.Lock()
	defer j.mu.Unlock()
	var out []Job
	for i := len(j.list) - 1; i >= 0; i-- {
		c := *j.list[i]
		c.DownS, c.UpS = nil, nil
		c.Rows = append([]CompareRow(nil), c.Rows...)
		out = append(out, c)
	}
	return out
}

func (j *Jobs) Cancel(id string) bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, x := range j.list {
		if x.ID == id && x.cancel != nil {
			x.cancel()
			return true
		}
	}
	return false
}

func (j *Jobs) set(x *Job, f func(*Job)) {
	j.mu.Lock()
	f(x)
	j.mu.Unlock()
}

func newID() string { b := make([]byte, 6); rand.Read(b); return hex.EncodeToString(b) }

func pick(st sup.State, name string) (sup.CState, error) {
	if name == "" {
		name = st.Active
	}
	for _, c := range st.Carriers {
		if c.Name == name {
			if c.Link() {
				return c, fmt.Errorf("%s only carries engines: test one that goes over it", name)
			}
			if !c.Up || c.Peer == "" {
				return c, fmt.Errorf("carrier %s is not up", name)
			}
			return c, nil
		}
	}
	return sup.CState{}, fmt.Errorf("no carrier %q", name)
}

// StartTest runs ping, download and upload through one carrier of an exit.
func (m *Manager) StartTest(exit, carrier string, secs, streams int) (string, error) {
	if secs == 0 {
		secs = 10
	}
	if streams == 0 {
		streams = 8
	}
	if secs < 5 || secs > 30 || streams < 1 || streams > 32 {
		return "", errors.New("duration must be 5-30 s and connections 1-32")
	}
	if m.Jobs.running() {
		return "", errors.New("another test is running")
	}
	st, ok := m.state(exit)
	if !ok {
		return "", fmt.Errorf("exit %q is not running", exit)
	}
	c, err := pick(st, carrier)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(m.context(), time.Duration(2*secs+40)*time.Second)
	j := &Job{ID: newID(), Kind: "test", Exit: exit, Carrier: c.Name, Secs: secs, Streams: streams, Phase: "ping", Started: time.Now(), cancel: cancel}
	if err := m.Jobs.add(j); err != nil {
		cancel()
		return "", err
	}
	go func() {
		defer cancel()
		p, jit, loss := speed.Ping(c.Local, c.Peer, 10)
		m.Jobs.set(j, func(j *Job) { j.Ping, j.Jitter, j.Loss, j.Phase = p, jit, loss, "download" })
		dst := net.JoinHostPort(c.Peer, fmt.Sprint(speed.Port))
		var total int64
		for _, mode := range []byte{'D', 'U'} {
			v, n, err := speed.Live(ctx, c.Local, dst, secs, streams, mode, func(s speed.Sample) {
				m.Jobs.set(j, func(j *Job) {
					if mode == 'D' {
						j.DownS = append(j.DownS, s)
					} else {
						j.UpS = append(j.UpS, s)
					}
				})
			})
			total += n
			if err != nil {
				phase := "error"
				if ctx.Err() == context.Canceled {
					phase = "cancelled"
				}
				m.Jobs.set(j, func(j *Job) { j.Phase, j.Error, j.Bytes = phase, err.Error(), total })
				return
			}
			m.Jobs.set(j, func(j *Job) {
				if mode == 'D' {
					j.Down, j.Phase = v, "upload"
				} else {
					j.Up = v
				}
			})
		}
		var down, up float64
		m.Jobs.set(j, func(j *Job) { j.Phase, j.Bytes, down, up = "done", total, j.Down, j.Up })
		m.logf("[panel] speed test %s/%s: ping %.0f ms, down %.1f, up %.1f Mbit/s", exit, c.Name, p, down, up)
	}()
	return j.ID, nil
}

// StartCompare checks every carrier of an exit, then measures the live ones.
func (m *Manager) StartCompare(exit string, secs int) (string, error) {
	if secs == 0 {
		secs = 5
	}
	if secs < 3 || secs > 15 {
		return "", errors.New("duration must be 3-15 s")
	}
	if m.Jobs.running() {
		return "", errors.New("another test is running")
	}
	st, ok := m.state(exit)
	if !ok {
		return "", fmt.Errorf("exit %q is not running", exit)
	}
	st.Carriers = slices.DeleteFunc(st.Carriers, func(c sup.CState) bool { return c.Blocked || c.Link() })
	ctx, cancel := context.WithTimeout(m.context(), 5*time.Minute)
	j := &Job{ID: newID(), Kind: "compare", Exit: exit, Secs: secs, Streams: 4, Phase: "ping", Started: time.Now(), cancel: cancel}
	for _, c := range st.Carriers {
		j.Rows = append(j.Rows, CompareRow{Carrier: c.Name, Proto: c.Proto, Wire: c.Wire, State: "waiting"})
	}
	if err := m.Jobs.add(j); err != nil {
		cancel()
		return "", err
	}
	go func() {
		defer cancel()
		// connectivity of all carriers at once
		var wg sync.WaitGroup
		for i, c := range st.Carriers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if !c.Up || c.Peer == "" {
					m.Jobs.set(j, func(j *Job) { j.Rows[i].State, j.Rows[i].Note = "failed", "not connected" })
					return
				}
				p, _, loss := speed.Ping(c.Local, c.Peer, 5)
				m.Jobs.set(j, func(j *Job) {
					j.Rows[i].Ping, j.Rows[i].Loss, j.Rows[i].Up = p, loss, loss < 100
					if loss >= 100 {
						j.Rows[i].State, j.Rows[i].Note = "failed", "no reply"
					}
				})
			}()
		}
		wg.Wait()
		m.Jobs.set(j, func(j *Job) { j.Phase = "download" })
		for i, c := range st.Carriers {
			if ctx.Err() != nil {
				break
			}
			cur, _ := m.Jobs.Get(j.ID)
			if !cur.Rows[i].Up {
				continue
			}
			m.Jobs.set(j, func(j *Job) { j.Rows[i].State, j.Carrier = "testing", c.Name })
			dst := net.JoinHostPort(c.Peer, fmt.Sprint(speed.Port))
			d, n1, err := speed.Live(ctx, c.Local, dst, secs, 4, 'D', nil)
			u, n2, _ := speed.Live(ctx, c.Local, dst, max(secs-2, 3), 4, 'U', nil)
			m.Jobs.set(j, func(j *Job) {
				j.Bytes += n1 + n2
				j.Rows[i].Down, j.Rows[i].Upl, j.Rows[i].State = d, u, "done"
				if err != nil {
					j.Rows[i].State, j.Rows[i].Note = "failed", err.Error()
				}
			})
		}
		m.Jobs.set(j, func(j *Job) {
			j.Carrier = ""
			if ctx.Err() == context.Canceled {
				j.Phase = "cancelled"
			} else {
				j.Phase = "done"
			}
			sort.SliceStable(j.Rows, func(a, b int) bool { return j.Rows[a].Down > j.Rows[b].Down })
		})
		if done, ok := m.Jobs.Get(j.ID); ok {
			m.benchCompare(done)
		}
	}()
	return j.ID, nil
}
