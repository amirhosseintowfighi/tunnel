// Package sup is FastLane's failover supervisor ("flavor"). For every exit it
// keeps all carriers up as hot standby, probes them every few seconds,
// speed-tests the live ones (within a daily traffic budget) and routes traffic
// through the fastest. If the active carrier dies, traffic moves at once to the best live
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
	"strings"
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
	Peer      string    `json:"peer,omitempty"`
	Local     string    `json:"local,omitempty"`
	Up        bool      `json:"up"`
	LossPct   float64   `json:"loss_pct"`
	RTTms     float64   `json:"rtt_ms"`
	DownMbps  float64   `json:"down_mbps"`
	UpMbps    float64   `json:"up_mbps"`
	Score     float64   `json:"score"`
	Note      string    `json:"note,omitempty"`
	Verdict   string    `json:"verdict"`               // good | weak | cut | down, see Rating
	Risk      string    `json:"risk,omitempty"`        // see config.Carrier.Risk
	Blocked   bool      `json:"blocked,omitempty"`     // risky and not approved: it does not run
	Earlier   bool      `json:"unconfirmed,omitempty"` // risky, runs because it did before approvals existed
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
	ActiveDev string    `json:"active_dev,omitempty"`
	Peer      string    `json:"peer,omitempty"` // the exit's address on the active carrier
	Pinned    string    `json:"pinned,omitempty"`
	Since     time.Time `json:"since"`
	Switches  int       `json:"switches"`
	Updated   time.Time `json:"updated"`
	Carriers  []CState  `json:"carriers"`
	LastCheck string    `json:"last_check,omitempty"`
	Events    []Event   `json:"events,omitempty"`
	Sources   []string  `json:"sources,omitempty"`
	Dests     []string  `json:"dests,omitempty"`
	Speed     SpeedInfo `json:"speed"`
}

// SpeedInfo reports the automatic speed tests and their traffic budget.
type SpeedInfo struct {
	On       bool      `json:"on"`
	Used     int64     `json:"used_bytes"`   // speed-test traffic in the last 24h
	Budget   int64     `json:"budget_bytes"` // allowed per 24h for this exit
	Interval string    `json:"interval"`     // time between automatic rounds
	PerRound int       `json:"per_round"`    // carriers tested per round
	Next     time.Time `json:"next,omitempty"`
	Note     string    `json:"note,omitempty"`
}

// Settings can be changed at runtime (panel).
type Settings struct {
	Check      time.Duration
	Speed      time.Duration
	SpeedBytes int64
	SpeedOn    bool
	Budget     int64 // speed-test bytes per 24h for this exit
	Hysteresis float64
	Ordered    bool
}

// DefaultBudgetGB is the default daily speed-test traffic of an entry.
const DefaultBudgetGB = 10

// overhead accounts for tunnel, TCP/IP and FEC bytes on top of the payload
// when charging a speed test against the budget.
const overhead = 1.3

// SettingsFrom derives runtime settings; the daily budget is shared equally by
// the exits.
func SettingsFrom(c config.Client) Settings {
	s := Settings{Check: dur(c.CheckEvery, 10*time.Second), Speed: dur(c.SpeedEvery, time.Minute),
		SpeedBytes: int64(c.SpeedBytes), Hysteresis: c.Hysteresis, Ordered: c.Strategy == "ordered",
		SpeedOn: c.SpeedTest == nil || *c.SpeedTest}
	if s.SpeedBytes <= 0 {
		s.SpeedBytes = 2 << 20
	}
	gb := c.SpeedBudget
	if gb <= 0 {
		gb = DefaultBudgetGB
	}
	s.Budget = int64(gb*1e9) / int64(max(1, len(c.Exits)))
	if s.Hysteresis < 1 {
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
	tries  int  // restarts since it last worked, for the backoff
	busy   bool // a start is in progress

	fullAt time.Time // last large speed test
	early  float64   // how fast that one was over its first bytes, see speedRound
}

type Sup struct {
	exit config.Exit
	logf carrier.Logf
	dir  string

	mu      sync.Mutex
	set     Settings
	st      State
	slots   []*slot
	blocked []CState // carriers that are not approved
	active  *slot
	table   int
	kick    chan struct{} // re-evaluate the choice (pin, carrier restarted)
	testNow chan struct{} // speed-test every live carrier now (panel)
	used    []use         // speed-test traffic, last 24h
	rr      int           // rotation position for challengers
	plan    SpeedInfo
	capLog  time.Time

	// OnSwitch, if set before Run, is called after the active carrier changes.
	OnSwitch func()

	bg      sync.WaitGroup // restarts in progress
	saidOut bool           // "no carrier is working" was logged
}

type use struct {
	T time.Time `json:"t"`
	N int64     `json:"n"`
}

func New(cfg config.Client, e config.Exit, statusDir string, logf carrier.Logf) *Sup {
	s := &Sup{exit: e, dir: statusDir, table: 100 + e.Index, set: SettingsFrom(cfg),
		kick: make(chan struct{}, 1), testNow: make(chan struct{}, 1),
		st: State{Exit: e.Name, Host: e.Host, Sources: e.Sources, Dests: e.Dests}}
	s.logf = func(f string, a ...any) {
		msg := config.Redact(fmt.Sprintf(f, a...))
		logf("[%s] %s", e.Name, msg)
		s.mu.Lock()
		s.st.Events = append(s.st.Events, Event{time.Now(), msg})
		if len(s.st.Events) > 50 {
			s.st.Events = s.st.Events[len(s.st.Events)-50:]
		}
		s.mu.Unlock()
	}
	for _, c := range e.Carriers {
		if st := NewState(e, c); st.Blocked {
			s.blocked = append(s.blocked, st)
		} else {
			s.slots = append(s.slots, &slot{c: c, st: st})
		}
	}
	return s
}

// NewState describes a carrier of e that has not been started.
func NewState(e config.Exit, c config.Carrier) CState {
	st := CState{Name: c.Name, Proto: c.Proto, Wire: c.Wire, Risk: c.Risk(), Blocked: !e.Approved.Allow(c), Earlier: e.Approved.Unconfirmed(c)}
	if st.Blocked {
		st.Note = carrier.ErrNotApproved.Error()
	}
	return st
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
	st.Carriers = append(st.Carriers, s.blocked...)
	for i := range st.Carriers {
		st.Carriers[i].Verdict = st.Carriers[i].Rating()
	}
	st.Events = append([]Event(nil), s.st.Events...)
	st.Speed = s.plan
	st.Speed.On, st.Speed.Budget, st.Speed.Used = s.set.SpeedOn, s.set.Budget, s.usedLocked()
	return st
}

// Pin forces a carrier ("" = automatic). A pinned carrier that dies still
// fails over, and traffic returns to it when it is back.
func (s *Sup) Pin(name string) error {
	s.mu.Lock()
	if name != "" && s.slotByName(name) == nil {
		s.mu.Unlock()
		for _, b := range s.blocked {
			if b.Name == name {
				return fmt.Errorf("%s does not run: %s", name, b.Note)
			}
		}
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

// Confirmed notes that a carrier that ran without a decision is approved now.
func (s *Sup) Confirmed(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sl := s.slotByName(name); sl != nil {
		sl.st.Earlier = false
	}
}

// Kick makes the supervisor re-evaluate which carrier to use.
func (s *Sup) Kick() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// TestNow speed-tests every live carrier now (still within the daily budget).
func (s *Sup) TestNow() {
	select {
	case s.testNow <- struct{}{}:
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

// ---- main loop ------------------------------------------------------------------

func (s *Sup) publish() {
	st := s.Snapshot()
	st.Updated = time.Now()
	if s.dir == "" {
		return
	}
	os.MkdirAll(s.dir, 0o755)
	b, _ := json.MarshalIndent(st, "", "  ")
	p := filepath.Join(s.dir, s.exit.Name+".json")
	if os.WriteFile(p+".tmp", b, 0o644) == nil { // never let a reader see half a file
		os.Rename(p+".tmp", p)
	}
}

func (s *Sup) startSlot(ctx context.Context, sl *slot) {
	s.mu.Lock()
	sl.busy = true
	s.mu.Unlock()
	h, st := Bring(ctx, s.exit, sl.c, s.logf)
	s.mu.Lock()
	sl.h, sl.busy = h, false
	st.Restarts, st.Earlier = sl.st.Restarts, sl.st.Earlier
	st.DownMbps, st.UpMbps, st.SpeedAt = sl.st.DownMbps, sl.st.UpMbps, sl.st.SpeedAt
	st.Score = score(st)
	sl.st = st
	sl.fails = 0
	s.mu.Unlock()
	if st.Up {
		s.logf("carrier %s is up (%s)", sl.c.Name, st.Dev)
		s.Kick()
	} else {
		s.logf("carrier %s did not come up: %s", sl.c.Name, st.Note)
	}
}

// Run blocks until ctx ends.
func (s *Sup) Run(ctx context.Context) {
	ops.ClearPolicy(s.table) // left by a run that was killed
	defer func() {
		s.bg.Wait()
		var wg sync.WaitGroup
		for _, sl := range s.slots {
			if h := s.handle(sl); h != nil {
				wg.Add(1)
				go func() { defer wg.Done(); h.Stop() }()
			}
		}
		wg.Wait()
		ops.ClearPolicy(s.table)
		os.Remove(filepath.Join(s.dir, s.exit.Name+".json"))
	}()
	s.logf("starting %d carriers as hot standby", len(s.slots))
	var starting sync.WaitGroup
	for _, sl := range s.slots {
		sl.busy = true // before the first health round looks at it
		starting.Add(1)
		s.bg.Add(1)
		go func() {
			defer s.bg.Done()
			defer starting.Done()
			s.startSlot(ctx, sl)
		}()
	}
	started := make(chan struct{})
	go func() { starting.Wait(); close(started) }()
	s.loadUsage()

	check := time.NewTimer(0)
	var nextSpeed time.Time
	// Speed tests run beside this loop: one test of a stuck carrier takes many
	// seconds, and a failover or a pin must not wait for it.
	tested := make(chan struct{}, 1)
	testing, again := false, false
	test := func(list []*slot, large bool) {
		testing = true
		go func() { s.speedRound(ctx, list, large); tested <- struct{}{} }()
	}
	s.mu.Lock()
	s.planRound(s.set) // fills s.plan for the status page
	s.mu.Unlock()
	for {
		select {
		case <-started:
			// every carrier had its chance: compare them. Until now traffic
			// used the first one that worked.
			started = nil
			if s.Settings().SpeedOn {
				test(s.liveSlots(), true)
			} else {
				nextSpeed = time.Now().Add(s.planInterval())
				s.choose()
				s.publish()
			}
			continue
		case <-tested:
			testing = false
			nextSpeed = time.Now().Add(s.planInterval())
			s.choose()
			s.publish()
			if again {
				again = false
				test(s.liveSlots(), true)
			}
			continue
		case <-ctx.Done():
			return
		case <-s.kick:
			s.choose()
			s.publish()
			continue
		case <-s.testNow:
			if testing {
				again = true
			} else {
				test(s.liveSlots(), true)
			}
			continue
		case <-check.C:
		}
		set := s.Settings()
		s.healthRound(ctx)
		if set.SpeedOn && !testing && !nextSpeed.IsZero() && !time.Now().Before(nextSpeed) {
			s.mu.Lock()
			list := s.planRound(set)
			s.mu.Unlock()
			test(list, false)
		}
		s.mu.Lock()
		if set.SpeedOn {
			s.plan.Next = nextSpeed
		} else {
			s.plan.Next = time.Time{}
		}
		s.mu.Unlock()
		s.choose()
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
				sl.fails, sl.tries = 0, 0
				if !sl.st.Up {
					sl.st.Note = "" // why it was down
				}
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
	if sl.busy || time.Now().Before(sl.nextUp) || ctx.Err() != nil {
		s.mu.Unlock()
		return
	}
	longest := 5
	if !s.anyUp() {
		longest = 2 // nothing works: do not leave the exit dead for minutes
	}
	backoff := time.Duration(1<<min(sl.tries, longest)) * 15 * time.Second // 15s .. 8min
	sl.nextUp = time.Now().Add(backoff)
	h := sl.h
	sl.h, sl.busy = nil, true
	sl.tries++
	sl.st.Restarts++
	if s.active == sl {
		// its device is about to go, and the routes with it; choosing it again
		// later must set them up again
		s.active = nil
	}
	s.mu.Unlock()
	s.bg.Add(1)
	go func() {
		defer s.bg.Done()
		if h != nil {
			h.Stop()
		}
		s.startSlot(ctx, sl)
	}()
}

func (s *Sup) handle(sl *slot) *carrier.Handle {
	s.mu.Lock()
	defer s.mu.Unlock()
	return sl.h
}

// anyUp reports whether some carrier works. Called with mu held.
func (s *Sup) anyUp() bool {
	for _, sl := range s.slots {
		if sl.h != nil && sl.st.Up {
			return true
		}
	}
	return false
}

// liveSlots lists the carriers that are up.
func (s *Sup) liveSlots() []*slot {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []*slot
	for _, sl := range s.slots {
		if sl.h != nil && sl.st.Up {
			out = append(out, sl)
		}
	}
	return out
}

// planRound picks the carriers for the next automatic speed round so that the
// tests stay within the daily budget: the active carrier plus as many
// challengers (in rotation) as the budget allows at the configured interval.
// If not even two tests fit, the interval is stretched instead. Called with mu held.
func (s *Sup) planRound(set Settings) []*slot {
	var live []int
	for i, sl := range s.slots {
		if sl.h != nil && sl.st.Up {
			live = append(live, i)
		}
	}
	cost := float64(set.SpeedBytes) * overhead
	budget := float64(set.Budget) / 2 // the other half is for the large tests
	perRound := budget * set.Speed.Seconds() / 86400
	fit := int(perRound / cost)
	want := min(len(live), max(fit, min(2, len(live))))
	interval := set.Speed
	if want > 0 && fit < want && set.Budget > 0 {
		interval = time.Duration(float64(want) * cost / budget * 86400 * float64(time.Second)).Round(time.Second)
	}
	s.plan.Interval, s.plan.PerRound = interval.String(), want
	if want == 0 {
		return nil
	}
	var out []*slot
	if s.active != nil && s.active.h != nil && s.active.st.Up {
		out = append(out, s.active)
	}
	for n := 0; n < len(s.slots) && len(out) < want; n++ {
		i := (s.rr + n) % len(s.slots)
		sl := s.slots[i]
		if sl == s.active || sl.h == nil || !sl.st.Up {
			continue
		}
		out = append(out, sl)
		s.rr = i + 1
	}
	return out
}

func (s *Sup) planInterval() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return dur(s.plan.Interval, s.set.Speed)
}

// speedRound measures the given carriers one after the other, so the tests do
// not compete for the same link. Every test is charged against the budget;
// when the budget for the last 24h is spent, testing stops.
//
// A download as small as SpeedBytes is over before TCP reaches full speed: it
// shows the round trip time, not the bandwidth. So the speed of a carrier comes
// from a large test now and then, and the small ones in between only tell
// whether it is still as good as it was then.
func (s *Sup) speedRound(ctx context.Context, list []*slot, large bool) {
	set := s.Settings()
	largeBytes := largeTest(set, len(s.slots))
	mark := set.SpeedBytes * 9 / 10
	for _, sl := range list {
		if ctx.Err() != nil {
			return
		}
		s.mu.Lock()
		h, st := sl.h, sl.st
		fits := func(n int64) bool { return float64(s.usedLocked())+float64(n)*overhead <= float64(set.Budget) }
		full := large || time.Since(sl.fullAt) >= largeEvery
		full = full && fits(largeBytes)
		size := set.SpeedBytes
		if full {
			size = largeBytes
		}
		over := !fits(size)
		if over {
			s.plan.Note = "daily speed-test budget reached; testing resumes as it frees up"
			logIt := time.Since(s.capLog) > time.Hour
			if logIt {
				s.capLog = time.Now()
			}
			s.mu.Unlock()
			if logIt {
				s.logf("speed tests paused: %s of %s used in the last 24h", gb(s.Snapshot().Speed.Used), gb(set.Budget))
			}
			return
		}
		s.plan.Note = ""
		s.mu.Unlock()
		if h == nil || !st.Up {
			continue
		}
		old := st.DownMbps
		st, early, moved := rate(h, st, size, mark, false)
		if ctx.Err() != nil {
			return
		}
		s.mu.Lock()
		if sl.h == h && !st.SpeedAt.IsZero() { // whether it is up is for the health rounds to say
			if st.DownMbps > 0 {
				switch {
				case full:
					sl.fullAt, sl.early = time.Now(), early
				case sl.fullAt.IsZero(): // nothing better to go by
				case early >= sl.early*sameSpeed:
					st.DownMbps = old
				default:
					// much slower than it was: a guess until the next large test,
					// which comes soon
					st.DownMbps = old * early / sl.early
					sl.early = early
					sl.fullAt = time.Now().Add(soon - largeEvery)
				}
			} else {
				sl.fullAt = time.Time{} // nothing goes through: measure anew when it recovers
			}
			sl.st.DownMbps, sl.st.Note, sl.st.SpeedAt = st.DownMbps, st.Note, st.SpeedAt
			sl.st.Score = score(sl.st)
		}
		s.used = append(s.used, use{time.Now(), int64(float64(moved) * overhead)})
		s.mu.Unlock()
	}
	s.saveUsage()
}

const (
	largeEvery = 6 * time.Hour
	soon       = 5 * time.Minute
	sameSpeed  = 0.6 // small tests vary this much without anything being wrong
)

// largeTest is the size of a large speed test: up to 32 MB, less if testing n
// carriers four times a day would need more than half of the budget.
func largeTest(set Settings, n int) int64 {
	fair := float64(set.Budget) / 2 / 4 / float64(max(n, 1)) / overhead
	return max(set.SpeedBytes, int64(min(fair, 32<<20)))
}

func gb(n int64) string { return fmt.Sprintf("%.2f GB", float64(n)/1e9) }

// usedLocked returns the speed-test bytes of the last 24h. Called with mu held.
func (s *Sup) usedLocked() int64 {
	cut := time.Now().Add(-24 * time.Hour)
	i := 0
	for i < len(s.used) && s.used[i].T.Before(cut) {
		i++
	}
	s.used = s.used[i:]
	var n int64
	for _, u := range s.used {
		n += u.N
	}
	return n
}

// The usage log survives service restarts (it lives next to the status file).
func (s *Sup) usageFile() string { return filepath.Join(s.dir, s.exit.Name+".usage") }

func (s *Sup) loadUsage() {
	if s.dir == "" {
		return
	}
	b, err := os.ReadFile(s.usageFile())
	if err != nil {
		return
	}
	var u []use
	if json.Unmarshal(b, &u) == nil {
		s.mu.Lock()
		s.used = u
		s.mu.Unlock()
	}
}

func (s *Sup) saveUsage() {
	if s.dir == "" {
		return
	}
	s.mu.Lock()
	s.usedLocked()
	b, _ := json.Marshal(s.used)
	s.mu.Unlock()
	os.MkdirAll(s.dir, 0o755)
	os.WriteFile(s.usageFile(), b, 0o644)
}

// choose points the routes at the best carrier.
func (s *Sup) choose() {
	s.mu.Lock()
	set := s.set
	pinned := s.st.Pinned
	val := func(sl *slot) float64 { return sl.st.Score }
	if !set.SpeedOn { // no speed data: prefer the lowest latency
		val = func(sl *slot) float64 { return latencyScore(sl.st) }
	}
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
		if best == nil || val(sl) > val(best) {
			best = sl
		}
	}
	cur := s.active
	curOK := cur != nil && cur.st.Up && cur.h != nil
	switch {
	case best == nil:
		say := !s.saidOut
		s.saidOut = true
		s.mu.Unlock()
		if say {
			s.logf("no carrier is working; retrying all of them")
		}
		return
	case best == cur:
		s.mu.Unlock()
		return
	case curOK && s.st.Pinned != best.c.Name && !set.Ordered && val(best) < val(cur)*set.Hysteresis:
		s.mu.Unlock() // not enough better to be worth a switch
		return
	}
	s.saidOut = false
	first := s.st.Since.IsZero()
	s.mu.Unlock()
	if err := s.activate(best); err != nil {
		s.logf("routing to %s failed: %v", best.c.Name, err)
		return
	}
	why := ""
	if pinned == best.c.Name {
		why = "pinned from the panel"
	} else if !curOK && cur != nil {
		why = cur.c.Name + " is down"
	} else if cur == nil {
		why = "it works again"
		if first {
			why = "first to come up"
		}
	} else if !set.SpeedOn {
		why = fmt.Sprintf("lower latency (%.0f ms)", best.st.RTTms)
	} else {
		why = fmt.Sprintf("faster (%.1f vs %.1f Mbit/s)", best.st.DownMbps, scoreOrZero(cur))
	}
	s.logf("ACTIVE carrier: %s (%s) - %s", best.c.Name, best.h.Dev, why)
}

// latencyScore is higher for lower RTT and loss.
func latencyScore(c CState) float64 {
	if !c.Up {
		return 0
	}
	return 1000 / (c.RTTms + 1) * (1 - c.LossPct/100)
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
	if s.st.Active != "" && s.st.Active != sl.c.Name {
		s.st.Switches++
	}
	s.active = sl
	s.st.Active, s.st.Since = sl.c.Name, time.Now()
	s.st.ActiveDev, s.st.Peer = sl.h.Dev, sl.h.Peer
	cb := s.OnSwitch
	s.mu.Unlock()
	if cb != nil {
		go cb()
	}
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
		if json.Unmarshal(b, &s) == nil && s.Exit != "" {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Exit < out[j].Exit })
	return out, nil
}
