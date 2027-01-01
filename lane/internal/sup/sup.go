// Package sup is FastLane's failover supervisor ("flavor"). For every exit it
// keeps all carriers up as hot standby, probes them every few seconds,
// speed-tests the live ones (within a daily traffic budget) and routes traffic
// through the fastest. If the active carrier dies, traffic moves at once to the best live
// one. Carriers that die are restarted in the background.
package sup

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/ops"
	"lane/internal/speed"
)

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
	tries  int         // restarts since it last worked, for the backoff
	busy   bool        // a start is in progress
	drops  []time.Time // when it broke while in use, see shaky
	trial  bool        // it runs, but takes no traffic before it is accepted
	gone   bool        // it is being removed
	stop   func()      // ends the run that was started last, also while it comes up

	fullAt time.Time // last large speed test
	early  float64   // how fast that one was over its first bytes, see speedRound
}

type Sup struct {
	name string
	logf carrier.Logf
	dir  string

	mu      sync.Mutex
	exit    config.Exit // Update changes its keys and approvals
	set     Settings
	st      State
	slots   []*slot  // replaced, never changed in place: see all
	blocked []CState // carriers that are not approved
	active  *slot
	table   int
	kick    chan struct{} // re-evaluate the choice (pin, carrier restarted)
	testNow chan struct{} // speed-test every live carrier now (panel)
	grown   chan struct{} // there are new carriers to start
	used    []use         // speed-test traffic, last 24h
	rr      int           // rotation position for challengers
	plan    SpeedInfo
	capLog  time.Time

	moves []time.Time // changes only for more speed, see mayMove

	turn sync.Mutex // held while choosing: the main loop and a pin both do it
	over bool       // Run cleans up: no more routes

	// OnSwitch, if set before Run, is called after the active carrier changes.
	OnSwitch func()

	bg      sync.WaitGroup // restarts in progress
	saidOut bool           // "no carrier is working" was logged
	beat    time.Time      // the last turn of the main loop, see Stuck
}

func New(cfg config.Client, e config.Exit, statusDir string, logf carrier.Logf) *Sup {
	s := &Sup{name: e.Name, exit: e, grown: make(chan struct{}, 1), dir: statusDir, table: ops.Table(e.Index), set: SettingsFrom(cfg),
		kick: make(chan struct{}, 1), testNow: make(chan struct{}, 1),
		beat: time.Now(), st: State{Exit: e.Name, Host: e.Host, Sources: e.Sources, Dests: e.Dests}}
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

func dur(s string, d time.Duration) time.Duration {
	if v, err := time.ParseDuration(s); err == nil && v > 0 {
		return v
	}
	return d
}

func (s *Sup) Settings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.set
}

func (s *Sup) startSlot(ctx context.Context, sl *slot) {
	s.mu.Lock()
	if sl.gone {
		s.mu.Unlock()
		return
	}
	if sl.stop != nil {
		sl.stop()
	}
	ctx, sl.stop = context.WithCancel(ctx)
	sl.busy = true
	s.mu.Unlock()
	h, st := Bring(ctx, s.cfg(), sl.c, s.logf)
	s.mu.Lock()
	if sl.gone {
		sl.busy = false
		s.mu.Unlock()
		if h != nil {
			h.Stop()
		}
		return
	}
	sl.h, sl.busy = h, false
	st.Restarts, st.Earlier = sl.st.Restarts, sl.st.Earlier
	st.DownMbps, st.UpMbps, st.SpeedAt = sl.st.DownMbps, sl.st.UpMbps, sl.st.SpeedAt
	st.Score = score(st)
	sl.st = st
	sl.fails = 0
	s.tellWays() // they may have changed while it was coming up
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
		for _, sl := range s.all() {
			if h := s.handle(sl); h != nil {
				wg.Add(1)
				go func() { defer wg.Done(); h.Stop() }()
			}
		}
		wg.Wait()
		s.turn.Lock()
		s.over = true
		s.turn.Unlock()
		ops.ClearPolicy(s.table)
		os.Remove(filepath.Join(s.dir, s.name+".json"))
	}()
	s.logf("starting %d carriers as hot standby", len(s.all()))
	var starting sync.WaitGroup
	for _, sl := range s.all() {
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
		s.mu.Lock()
		s.beat = time.Now()
		s.mu.Unlock()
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
		case <-s.grown:
			for _, sl := range s.all() {
				s.mu.Lock()
				start := sl.h == nil && !sl.busy && sl.nextUp.IsZero()
				sl.busy = sl.busy || start
				s.mu.Unlock()
				if start {
					s.bg.Add(1)
					go func() { defer s.bg.Done(); s.startSlot(ctx, sl) }()
				}
			}
			continue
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
	for _, sl := range s.all() {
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
						if s.active == sl {
							sl.dropped(time.Now())
						}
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
	for _, sl := range s.all() {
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
	if sl.busy || sl.gone || time.Now().Before(sl.nextUp) || ctx.Err() != nil {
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
		if sl.h != nil && sl.st.Up && !sl.st.Link() {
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
		if sl.h != nil && sl.st.Up && !sl.trial && !sl.gone && !sl.st.Link() {
			out = append(out, sl)
		}
	}
	return out
}
