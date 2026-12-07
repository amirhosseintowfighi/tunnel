// Package sup is FastLane's failover supervisor ("flavor"). For every exit it
// keeps all carriers up as hot standby, probes them every few seconds,
// speed-tests the live ones every minute and routes traffic through the
// fastest. If the active carrier dies, traffic moves at once to the best live
// one. Carriers that die are restarted in the background.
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
	Dev       string    `json:"dev,omitempty"`
	Up        bool      `json:"up"`
	LossPct   float64   `json:"loss_pct"`
	RTTms     float64   `json:"rtt_ms"`
	DownMbps  float64   `json:"down_mbps"`
	UpMbps    float64   `json:"up_mbps"`
	Score     float64   `json:"score"`
	Note      string    `json:"note,omitempty"`
	Restarts  int       `json:"restarts"`
	CheckedAt time.Time `json:"checked_at"`
	SpeedAt   time.Time `json:"speed_at"`
}

type Event struct {
	At   time.Time `json:"at"`
	Text string    `json:"text"`
}

type State struct {
	Exit      string    `json:"exit"`
	Host      string    `json:"host"`
	Active    string    `json:"active"`
	Pinned    string    `json:"pinned,omitempty"`
	Since     time.Time `json:"since"`
	Switches  int       `json:"switches"`
	Updated   time.Time `json:"updated"`
	Carriers  []CState  `json:"carriers"`
	LastCheck string    `json:"last_check,omitempty"`
	Events    []Event   `json:"events,omitempty"`
	Sources   []string  `json:"sources,omitempty"`
	Dests     []string  `json:"dests,omitempty"`
}

// Settings can be changed at runtime (panel).
type Settings struct {
	Check      time.Duration
	Speed      time.Duration
	SpeedBytes int64
	Hysteresis float64
	Ordered    bool
}

func SettingsFrom(c config.Client) Settings {
	s := Settings{Check: dur(c.CheckEvery, 10*time.Second), Speed: dur(c.SpeedEvery, time.Minute),
		SpeedBytes: int64(c.SpeedBytes), Hysteresis: c.Hysteresis, Ordered: c.Strategy == "ordered"}
	if s.SpeedBytes <= 0 {
		s.SpeedBytes = 2 << 20
	}
	if s.Hysteresis <= 1 {
		s.Hysteresis = 1.2
	}
	return s
}

type slot struct {
	c      config.Carrier
	h      *carrier.Handle
	st     CState
	fails  int
	nextUp time.Time
}

type Sup struct {
	exit config.Exit
	logf carrier.Logf
	dir  string

	mu     sync.Mutex
	set    Settings
	st     State
	slots  []*slot
	active *slot
	table  int
	kick   chan struct{}
}

func New(cfg config.Client, e config.Exit, statusDir string, logf carrier.Logf) *Sup {
	s := &Sup{exit: e, dir: statusDir, table: 100 + e.Index, set: SettingsFrom(cfg), kick: make(chan struct{}, 1),
		st: State{Exit: e.Name, Host: e.Host, Sources: e.Sources, Dests: e.Dests}}
	s.logf = func(f string, a ...any) {
		msg := fmt.Sprintf(f, a...)
		logf("[%s] %s", e.Name, msg)
		s.mu.Lock()
		s.st.Events = append(s.st.Events, Event{time.Now(), msg})
		if len(s.st.Events) > 50 {
			s.st.Events = s.st.Events[len(s.st.Events)-50:]
		}
		s.mu.Unlock()
	}
	for _, c := range e.Carriers {
		s.slots = append(s.slots, &slot{c: c, st: CState{Name: c.Name, Proto: c.Proto, Wire: c.Wire}})
	}
	return s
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
		s = 0.01 // reachable but no throughput measured yet
	}
	return s
}

// ---- controls used by the panel --------------------------------------------------

func (s *Sup) Name() string { return s.exit.Name }

func (s *Sup) Snapshot() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.st
	st.Carriers = nil
	for _, sl := range s.slots {
		st.Carriers = append(st.Carriers, sl.st)
	}
	st.Events = append([]Event(nil), s.st.Events...)
	return st
}

// Pin forces a carrier ("" = automatic). A pinned carrier that dies still
// fails over, and traffic returns to it when it is back.
func (s *Sup) Pin(name string) error {
	s.mu.Lock()
	if name != "" && s.slotByName(name) == nil {
		s.mu.Unlock()
		return fmt.Errorf("no carrier %q", name)
	}
	s.st.Pinned = name
	s.mu.Unlock()
	if name == "" {
		s.logf("automatic carrier selection")
	} else {
		s.logf("carrier pinned to %s", name)
	}
	s.Kick()
	return nil
}

func (s *Sup) Kick() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

func (s *Sup) SetSettings(f func(*Settings)) {
	s.mu.Lock()
	f(&s.set)
	s.mu.Unlock()
}

func (s *Sup) Settings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.set
}

func (s *Sup) slotByName(n string) *slot {
	for _, sl := range s.slots {
		if sl.c.Name == n {
			return sl
		}
	}
	return nil
}

// ---- measurement ----------------------------------------------------------------

// Bring starts a carrier and waits (max 20s) until traffic passes through it.
func Bring(ctx context.Context, e config.Exit, c config.Carrier, logf carrier.Logf) (*carrier.Handle, CState) {
	st := CState{Name: c.Name, Proto: c.Proto, Wire: c.Wire, CheckedAt: time.Now()}
	h, err := carrier.StartClient(ctx, e, c, logf)
	if err != nil {
		st.Note = err.Error()
		return nil, st
	}
	st.Dev = h.Dev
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
func Rate(h *carrier.Handle, st CState) CState { return rate(h, st, 0, true) }

func rate(h *carrier.Handle, st CState, capBytes int64, upload bool) CState {
	if h == nil || !st.Up {
		return st
	}
	st.LossPct, st.RTTms = speed.Probe(h.Local, h.Peer, 4)
	if st.LossPct >= 100 {
		st.Up = false
		st.Note = "probe failed"
		st.Score = 0
		return st
	}
	addr := net.JoinHostPort(h.Peer, fmt.Sprint(speed.Port))
	if v, err := speed.MeasureCap(addr, 3, 'D', capBytes); err == nil {
		st.DownMbps, st.Note = v, ""
	} else {
		st.Note = "speed test failed: " + err.Error()
	}
	if upload {
		if v, err := speed.MeasureCap(addr, 2, 'U', capBytes); err == nil {
			st.UpMbps = v
		}
	}
	st.Score = score(st)
	st.CheckedAt, st.SpeedAt = time.Now(), time.Now()
	return st
}

// Measure = Bring + Rate; the carrier is left running for the caller to stop.
func Measure(ctx context.Context, e config.Exit, c config.Carrier, logf carrier.Logf) (*carrier.Handle, CState) {
	h, st := Bring(ctx, e, c, logf)
	return h, Rate(h, st)
}

// ---- main loop ------------------------------------------------------------------

func (s *Sup) publish() {
	st := s.Snapshot()
	st.Updated = time.Now()
	if s.dir == "" {
		return
	}
	os.MkdirAll(s.dir, 0o755)
	b, _ := json.MarshalIndent(st, "", "  ")
	os.WriteFile(filepath.Join(s.dir, s.exit.Name+".json"), b, 0o644)
}

func (s *Sup) startSlot(ctx context.Context, sl *slot) {
	h, st := Bring(ctx, s.exit, sl.c, s.logf)
	s.mu.Lock()
	sl.h = h
	st.Restarts = sl.st.Restarts
	st.DownMbps, st.UpMbps, st.SpeedAt = sl.st.DownMbps, sl.st.UpMbps, sl.st.SpeedAt
	st.Score = score(st)
	sl.st = st
	sl.fails = 0
	s.mu.Unlock()
	if st.Up {
		s.logf("carrier %s is up (%s)", sl.c.Name, st.Dev)
	} else {
		s.logf("carrier %s did not come up: %s", sl.c.Name, st.Note)
	}
}

// Run blocks until ctx ends.
func (s *Sup) Run(ctx context.Context) {
	defer func() {
		for _, sl := range s.slots {
			if sl.h != nil {
				sl.h.Stop()
			}
		}
		ops.ClearPolicy(s.table)
		os.Remove(filepath.Join(s.dir, s.exit.Name+".json"))
	}()
	s.logf("starting %d carriers as hot standby", len(s.slots))
	var wg sync.WaitGroup
	for _, sl := range s.slots {
		wg.Add(1)
		go func() { defer wg.Done(); s.startSlot(ctx, sl) }()
	}
	wg.Wait()
	s.speedRound(ctx)
	s.choose("initial selection")
	s.publish()

	check := time.NewTimer(0)
	nextSpeed := time.Now().Add(s.Settings().Speed)
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.kick:
			s.speedRound(ctx)
			nextSpeed = time.Now().Add(s.Settings().Speed)
			s.choose("manual request")
		case <-check.C:
		}
		set := s.Settings()
		s.healthRound(ctx)
		if time.Now().After(nextSpeed) {
			s.speedRound(ctx)
			nextSpeed = time.Now().Add(set.Speed)
		}
		s.choose("")
		s.publish()
		check.Reset(set.Check)
	}
}

// healthRound probes every carrier; dead ones are restarted in the background.
func (s *Sup) healthRound(ctx context.Context) {
	var wg sync.WaitGroup
	for _, sl := range s.slots {
		s.mu.Lock()
		h := sl.h
		s.mu.Unlock()
		if h == nil {
			s.maybeRestart(ctx, sl)
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			exited := false
			select {
			case <-h.Done:
				exited = true
			default:
			}
			loss, rtt := 100.0, 0.0
			if !exited {
				loss, rtt = speed.Probe(h.Local, h.Peer, 2)
			}
			s.mu.Lock()
			sl.st.CheckedAt = time.Now()
			if loss < 100 {
				sl.fails = 0
				sl.st.Up, sl.st.LossPct, sl.st.RTTms = true, loss, rtt
				sl.st.Score = score(sl.st)
			} else {
				sl.fails++
				if sl.fails >= 2 || exited {
					if sl.st.Up {
						s.mu.Unlock()
						s.logf("carrier %s stopped answering", sl.c.Name)
						s.mu.Lock()
					}
					sl.st.Up, sl.st.Score = false, 0
				}
			}
			s.mu.Unlock()
		}()
	}
	wg.Wait()
	s.mu.Lock()
	s.st.LastCheck = time.Now().Format(time.RFC3339)
	s.mu.Unlock()
	for _, sl := range s.slots {
		s.mu.Lock()
		dead := sl.h != nil && !sl.st.Up && sl.fails >= 6 // ~1 min down: restart it
		s.mu.Unlock()
		if dead {
			s.maybeRestart(ctx, sl)
		}
	}
}

func (s *Sup) maybeRestart(ctx context.Context, sl *slot) {
	s.mu.Lock()
	if time.Now().Before(sl.nextUp) || s.active == sl {
		s.mu.Unlock()
		return
	}
	backoff := time.Duration(1<<min(sl.st.Restarts, 5)) * 15 * time.Second // 15s .. 8min
	sl.nextUp = time.Now().Add(backoff)
	h := sl.h
	sl.h = nil
	sl.st.Restarts++
	s.mu.Unlock()
	go func() {
		if h != nil {
			h.Stop()
		}
		s.startSlot(ctx, sl)
		s.Kick()
	}()
}

// speedRound measures every live carrier, one after the other so the tests do
// not compete for the same link.
func (s *Sup) speedRound(ctx context.Context) {
	set := s.Settings()
	for _, sl := range s.slots {
		if ctx.Err() != nil {
			return
		}
		s.mu.Lock()
		h, st := sl.h, sl.st
		s.mu.Unlock()
		if h == nil || !st.Up {
			continue
		}
		st = rate(h, st, set.SpeedBytes, false)
		s.mu.Lock()
		st.Restarts = sl.st.Restarts
		sl.st = st
		s.mu.Unlock()
	}
}

// choose points the routes at the best carrier.
func (s *Sup) choose(reason string) {
	s.mu.Lock()
	set := s.set
	var best *slot
	for i, sl := range s.slots {
		if !sl.st.Up || sl.h == nil {
			continue
		}
		if s.st.Pinned == sl.c.Name {
			best = sl
			break
		}
		if set.Ordered {
			if best == nil {
				best = s.slots[i]
			}
			continue
		}
		if best == nil || sl.st.Score > best.st.Score {
			best = sl
		}
	}
	cur := s.active
	curOK := cur != nil && cur.st.Up && cur.h != nil
	switch {
	case best == nil:
		s.mu.Unlock()
		if cur != nil {
			s.logf("no carrier is working; keeping routes on %s and retrying", cur.c.Name)
		}
		return
	case best == cur:
		s.mu.Unlock()
		return
	case curOK && s.st.Pinned != best.c.Name && !set.Ordered && best.st.Score < cur.st.Score*set.Hysteresis:
		s.mu.Unlock() // not enough better to be worth a switch
		return
	}
	s.mu.Unlock()
	if err := s.activate(best); err != nil {
		s.logf("routing to %s failed: %v", best.c.Name, err)
		return
	}
	why := reason
	if why == "" {
		if !curOK && cur != nil {
			why = cur.c.Name + " is down"
		} else {
			why = fmt.Sprintf("faster (%.1f vs %.1f Mbit/s)", best.st.DownMbps, scoreOrZero(cur))
		}
	}
	s.logf("ACTIVE carrier: %s (%s) - %s", best.c.Name, best.h.Dev, why)
}

func scoreOrZero(sl *slot) float64 {
	if sl == nil {
		return 0
	}
	return sl.st.DownMbps
}

func (s *Sup) activate(sl *slot) error {
	if len(s.exit.Sources)+len(s.exit.Dests) > 0 {
		if err := ops.PolicyRoute(s.table, sl.h.Dev, s.exit.Sources, s.exit.Dests); err != nil {
			return err
		}
	}
	s.mu.Lock()
	if s.active != nil {
		s.st.Switches++
	}
	s.active = sl
	s.st.Active, s.st.Since = sl.c.Name, time.Now()
	s.mu.Unlock()
	return nil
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
