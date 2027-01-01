package sup

// The controls the panel uses.

import (
	"fmt"
	"time"
)

// Settings can be changed at runtime (panel).
type Settings struct {
	Check      time.Duration
	Speed      time.Duration
	SpeedBytes int64
	SpeedOn    bool
	Budget     int64 // speed-test bytes per 24h for this exit
	Hysteresis float64
	Ordered    bool
	// A carrier that works well is left for a faster one only after MinStay. One
	// that works at all is left at most MaxMoves times an hour (0 = no such limit).
	MinStay  time.Duration
	MaxMoves int
}

func (s *Sup) Name() string { return s.name }

// Pin forces a carrier ("" = automatic). A pinned carrier that dies still
// fails over, and traffic returns to it when it is back.
func (s *Sup) Pin(name string) error {
	s.mu.Lock()
	if sl := s.slotByName(name); sl != nil && sl.st.Link() {
		s.mu.Unlock()
		return fmt.Errorf("%s is a link: it only carries the engines that are set to go over it", name)
	}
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
	s.choose() // now: the main loop may wait seconds for a carrier that is down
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

func (s *Sup) slotByName(n string) *slot {
	for _, sl := range s.slots {
		if sl.c.Name == n {
			return sl
		}
	}
	return nil
}
