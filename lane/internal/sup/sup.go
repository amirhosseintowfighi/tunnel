// Package sup is FastLane's "flavor" supervisor. For every exit it keeps the
// best working carrier up, fails over when the active one dies, and
// periodically re-measures the alternatives.
package sup

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/ops"
	"lane/internal/speed"
)

type CState struct {
	Name      string    `json:"name"`
	Proto     string    `json:"proto"`
	Wire      string    `json:"wire,omitempty"`
	Up        bool      `json:"up"`
	LossPct   float64   `json:"loss_pct"`
	RTTms     float64   `json:"rtt_ms"`
	DownMbps  float64   `json:"down_mbps"`
	UpMbps    float64   `json:"up_mbps"`
	Score     float64   `json:"score"`
	Note      string    `json:"note,omitempty"`
	CheckedAt time.Time `json:"checked_at"`
}

type State struct {
	Exit      string    `json:"exit"`
	Host      string    `json:"host"`
	Active    string    `json:"active"`
	Since     time.Time `json:"since"`
	Switches  int       `json:"switches"`
	Updated   time.Time `json:"updated"`
	Carriers  []CState  `json:"carriers"`
	LastCheck string    `json:"last_check,omitempty"`
}

type Sup struct {
	cfg  config.Client
	exit config.Exit
	logf carrier.Logf
	dir  string

	mu     sync.Mutex
	st     State
	active *carrier.Handle
	table  int
}

func New(cfg config.Client, e config.Exit, statusDir string, logf carrier.Logf) *Sup {
	return &Sup{cfg: cfg, exit: e, logf: func(f string, a ...any) { logf("[%s] "+f, append([]any{e.Name}, a...)...) },
		dir: statusDir, table: 100 + e.Index, st: State{Exit: e.Name, Host: e.Host}}
}

func dur(s string, d time.Duration) time.Duration {
	if v, err := time.ParseDuration(s); err == nil && v > 0 {
		return v
	}
	return d
}

func score(c CState) float64 {
	if !c.Up {
		return 0
	}
	s := c.DownMbps * (1 - c.LossPct/100)
	if s <= 0 {
		s = 0.01 // reachable but no throughput measured
	}
	return s
}

// Bring starts a carrier and waits (max 20s) until traffic passes through it.
func Bring(ctx context.Context, e config.Exit, c config.Carrier, logf carrier.Logf) (*carrier.Handle, CState) {
	st := CState{Name: c.Name, Proto: c.Proto, Wire: c.Wire, CheckedAt: time.Now()}
	h, err := carrier.StartClient(ctx, e, c, logf)
	if err != nil {
		st.Note = err.Error()
		return nil, st
	}
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) && ctx.Err() == nil {
		if loss, _ := speed.Probe(h.Local, h.Peer, 1); loss < 100 {
			st.Up = true
			return h, st
		}
		select {
		case <-h.Done:
			st.Note = "carrier exited"
			return h, st
		case <-time.After(500 * time.Millisecond):
		}
	}
	st.Note = "no reply through tunnel within 20s"
	return h, st
}

// Rate measures latency, loss and throughput of a carrier that Bring found up.
func Rate(h *carrier.Handle, st CState) CState {
	if !st.Up {
		return st
	}
	st.LossPct, st.RTTms = speed.Probe(h.Local, h.Peer, 6)
	addr := net.JoinHostPort(h.Peer, fmt.Sprint(speed.Port))
	if v, err := speed.Measure(addr, 3, 'D'); err == nil {
		st.DownMbps = v
	} else {
		st.Note = "speed test failed: " + err.Error()
	}
	if v, err := speed.Measure(addr, 2, 'U'); err == nil {
		st.UpMbps = v
	}
	st.Score = score(st)
	st.CheckedAt = time.Now()
	return st
}

// Measure = Bring + Rate; the carrier is left running for the caller to stop.
func Measure(ctx context.Context, e config.Exit, c config.Carrier, logf carrier.Logf) (*carrier.Handle, CState) {
	h, st := Bring(ctx, e, c, logf)
	return h, Rate(h, st)
}

func (s *Sup) publish() {
	s.st.Updated = time.Now()
	if s.dir == "" {
		return
	}
	os.MkdirAll(s.dir, 0o755)
	b, _ := json.MarshalIndent(s.st, "", "  ")
	os.WriteFile(filepath.Join(s.dir, s.exit.Name+".json"), b, 0o644)
}

func (s *Sup) setCarrier(c CState) {
	for i := range s.st.Carriers {
		if s.st.Carriers[i].Name == c.Name {
			s.st.Carriers[i] = c
			return
		}
	}
	s.st.Carriers = append(s.st.Carriers, c)
}

// bakeoff measures every carrier except skip and returns the winner (handle kept
// running) with all other handles stopped.
func (s *Sup) bakeoff(ctx context.Context, skip string) (*carrier.Handle, *config.Carrier) {
	type res struct {
		h  *carrier.Handle
		st CState
		c  config.Carrier
	}
	var cs []config.Carrier
	for _, c := range s.exit.Carriers {
		if c.Name != skip {
			cs = append(cs, c)
		}
	}
	out := make([]res, len(cs))
	var wg sync.WaitGroup
	s.logf("probing %d carriers in parallel", len(cs))
	for i, c := range cs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h, st := Bring(ctx, s.exit, c, s.logf)
			out[i] = res{h, st, c}
		}()
	}
	wg.Wait()
	for i := range out { // throughput tests run one at a time so they do not disturb each other
		if ctx.Err() != nil {
			break
		}
		out[i].st = Rate(out[i].h, out[i].st)
		st, c := out[i].st, out[i].c
		s.mu.Lock()
		s.setCarrier(st)
		s.publish()
		s.mu.Unlock()
		s.logf("  %s: up=%v rtt=%.0fms loss=%.0f%% down=%.1f up=%.1f Mbit/s %s", c.Name, st.Up, st.RTTms, st.LossPct, st.DownMbps, st.UpMbps, st.Note)
	}
	best := -1
	for i, r := range out {
		if !r.st.Up {
			continue
		}
		if s.cfg.Strategy == "ordered" { // first working one in config order
			best = i
			break
		}
		if best < 0 || r.st.Score > out[best].st.Score {
			best = i
		}
	}
	for i, r := range out {
		if i != best && r.h != nil {
			r.h.Stop()
		}
	}
	if best < 0 {
		return nil, nil
	}
	c := out[best].c
	return out[best].h, &c
}

func (s *Sup) activate(h *carrier.Handle, c config.Carrier) {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.active
	if len(s.exit.Sources)+len(s.exit.Dests) > 0 {
		if err := ops.PolicyRoute(s.table, h.Dev, s.exit.Sources, s.exit.Dests); err != nil {
			s.logf("routing: %v", err)
		}
	}
	if s.st.Active != c.Name {
		if s.st.Active != "" {
			s.st.Switches++
		}
		s.st.Active, s.st.Since = c.Name, time.Now()
	}
	s.active = h
	s.publish()
	if old != nil && old != h {
		go old.Stop()
	}
	s.logf("ACTIVE carrier: %s (%s)", c.Name, h.Dev)
}

func (s *Sup) carrierByName(n string) config.Carrier {
	for _, c := range s.exit.Carriers {
		if c.Name == n {
			return c
		}
	}
	return config.Carrier{}
}

// Run blocks until ctx ends.
func (s *Sup) Run(ctx context.Context) {
	check := dur(s.cfg.CheckEvery, 10*time.Second)
	reeval := dur(s.cfg.ReevalEvery, 3*time.Hour)
	hyst := s.cfg.Hysteresis
	if hyst <= 1 {
		hyst = 1.3
	}
	for ctx.Err() == nil {
		h, c := s.bakeoff(ctx, "")
		if h == nil {
			s.logf("no carrier works right now; retrying in 30s")
			select {
			case <-ctx.Done():
				return
			case <-time.After(30 * time.Second):
			}
			continue
		}
		s.activate(h, *c)
		s.monitor(ctx, check, reeval, hyst)
	}
	s.mu.Lock()
	if s.active != nil {
		s.active.Stop()
	}
	s.mu.Unlock()
	ops.ClearPolicy(s.table)
}

// monitor returns when the active carrier must be replaced.
func (s *Sup) monitor(ctx context.Context, check, reeval time.Duration, hyst float64) {
	tick := time.NewTicker(check)
	defer tick.Stop()
	nextEval := time.Now().Add(reeval)
	fails := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		s.mu.Lock()
		h, name := s.active, s.st.Active
		s.mu.Unlock()
		loss, rtt := speed.Probe(h.Local, h.Peer, 3)
		recv := 3
		if loss >= 100 {
			recv = 0
		}
		s.mu.Lock()
		for i := range s.st.Carriers {
			if s.st.Carriers[i].Name == name {
				s.st.Carriers[i].LossPct, s.st.Carriers[i].RTTms = loss, rtt
				s.st.Carriers[i].Up = recv > 0
				s.st.Carriers[i].CheckedAt = time.Now()
			}
		}
		s.st.LastCheck = time.Now().Format(time.RFC3339)
		s.publish()
		s.mu.Unlock()
		select {
		case <-h.Done:
			fails = 3
		default:
		}
		if recv == 0 {
			fails++
		} else {
			fails = 0
		}
		if fails >= 3 {
			s.logf("carrier %s is dead (3 failed checks) -> failing over", name)
			s.mu.Lock()
			s.active = nil
			s.mu.Unlock()
			h.Stop()
			// try the others first, the dead one last
			alt, ac := s.bakeoff(ctx, name)
			if alt == nil {
				alt, ac = s.bakeoff(ctx, "")
			}
			if alt != nil {
				s.activate(alt, *ac)
				fails = 0
				nextEval = time.Now().Add(reeval)
				continue
			}
			return // Run() loops and retries
		}
		if time.Now().After(nextEval) {
			nextEval = time.Now().Add(reeval)
			s.logf("periodic re-evaluation of all carriers")
			cur := s.measureActive(h, name)
			alt, ac := s.bakeoff(ctx, name)
			if alt != nil && (s.cfg.Strategy == "ordered" && s.index(ac.Name) < s.index(name) || s.cfg.Strategy != "ordered" && s.scoreOf(ac.Name) > cur*hyst) {
				s.logf("switching %s -> %s", name, ac.Name)
				s.activate(alt, *ac)
			} else if alt != nil {
				alt.Stop()
			}
		}
	}
}

func (s *Sup) index(n string) int {
	for i, c := range s.exit.Carriers {
		if c.Name == n {
			return i
		}
	}
	return 1 << 20
}

func (s *Sup) scoreOf(n string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.st.Carriers {
		if c.Name == n {
			return c.Score
		}
	}
	return 0
}

func (s *Sup) measureActive(h *carrier.Handle, name string) float64 {
	addr := net.JoinHostPort(h.Peer, fmt.Sprint(speed.Port))
	st := CState{Name: name, Up: true, CheckedAt: time.Now()}
	c := s.carrierByName(name)
	st.Proto, st.Wire = c.Proto, c.Wire
	st.LossPct, st.RTTms = speed.Probe(h.Local, h.Peer, 5)
	st.Up = st.LossPct < 100
	if v, err := speed.Measure(addr, 3, 'D'); err == nil {
		st.DownMbps = v
	}
	if v, err := speed.Measure(addr, 2, 'U'); err == nil {
		st.UpMbps = v
	}
	st.Score = score(st)
	s.mu.Lock()
	s.setCarrier(st)
	s.publish()
	s.mu.Unlock()
	return st.Score
}

// ReadStatus loads every status file in dir.
func ReadStatus(dir string) ([]State, error) {
	fs, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var out []State
	for _, f := range fs {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var s State
		if json.Unmarshal(b, &s) == nil {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Exit < out[j].Exit })
	return out, nil
}
