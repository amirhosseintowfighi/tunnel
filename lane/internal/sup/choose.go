package sup

// Which carrier the traffic takes.

import (
	"fmt"
	"slices"
	"time"

	"lane/internal/ops"
	"lane/internal/six"
)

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

// value is what a carrier is worth when choosing one.
func (s *Sup) value(sl *slot, set Settings) float64 {
	if !set.SpeedOn { // no speed data: prefer the lowest latency
		return latencyScore(sl.st)
	}
	return sl.st.Score
}

// A carrier that breaks again and again while it is in use costs every user
// their connections each time it is taken back. After shakyDrops of those
// within shakyFor, it is used only if nothing else works, until it has not
// broken for shakyFor.
const (
	shakyDrops = 3
	shakyFor   = 10 * time.Minute
)

func (sl *slot) dropped(now time.Time) {
	sl.drops = append(sl.drops, now)
	if len(sl.drops) > shakyDrops {
		sl.drops = sl.drops[1:]
	}
}

func (sl *slot) shaky(now time.Time) bool {
	n := len(sl.drops)
	return n >= shakyDrops && sl.drops[n-1].Sub(sl.drops[n-shakyDrops]) <= shakyFor && now.Sub(sl.drops[n-1]) < shakyFor
}

// pick returns the carrier that should be in use, nil if none works. Called
// with mu held.
func (s *Sup) pick(set Settings, now time.Time) *slot {
	var best, spare *slot
	better := func(sl, than *slot) bool {
		return than == nil || !set.Ordered && s.value(sl, set) > s.value(than, set)
	}
	for _, sl := range s.slots {
		if !sl.st.Up || sl.h == nil || sl.trial || sl.gone || sl.st.Link() {
			continue
		}
		if s.st.Pinned == sl.c.Name {
			return sl
		}
		if sl.shaky(now) {
			if better(sl, spare) {
				spare = sl
			}
		} else if better(sl, best) {
			best = sl
		}
	}
	if best == nil {
		return spare
	}
	return best
}

// choose points the routes at the best carrier.
func (s *Sup) choose() {
	s.turn.Lock()
	defer s.turn.Unlock()
	if s.over {
		return
	}
	s.mu.Lock()
	set := s.set
	pinned := s.st.Pinned
	now := time.Now()
	val := func(sl *slot) float64 { return s.value(sl, set) }
	best := s.pick(set, now)
	cur := s.active
	curOK := cur != nil && cur.st.Up && cur.h != nil && !cur.gone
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
	case curOK && !cur.shaky(now) && s.st.Pinned != best.c.Name && !set.Ordered && val(best) < val(cur)*set.Hysteresis:
		s.mu.Unlock() // not enough better to be worth a switch
		return
	case curOK && !cur.shaky(now) && s.st.Pinned != best.c.Name && !s.mayMove(set, cur, best, now):
		s.mu.Unlock()
		return
	}
	voluntary := curOK && !cur.shaky(now) && s.st.Pinned != best.c.Name
	s.saidOut = false
	first := s.st.Since.IsZero()
	s.mu.Unlock()
	if err := s.activate(best); err != nil {
		s.logf("routing to %s failed: %v", best.c.Name, err)
		return
	}
	if voluntary {
		s.mu.Lock()
		s.moves = append(s.moves, now)
		s.mu.Unlock()
	}
	why := ""
	if pinned == best.c.Name {
		why = "pinned from the panel"
	} else if cur != nil && cur.gone {
		why = cur.c.Name + " is being removed"
	} else if !curOK && cur != nil {
		why = cur.c.Name + " is down"
	} else if cur == nil {
		why = "it works again"
		if first {
			why = "first to come up"
		}
	} else if cur.shaky(now) {
		why = cur.c.Name + " keeps breaking"
	} else if !set.SpeedOn {
		why = fmt.Sprintf("lower latency (%.0f ms)", best.st.RTTms)
	} else {
		why = fmt.Sprintf("faster (%.1f vs %.1f Mbit/s)", best.st.DownMbps, scoreOrZero(cur))
	}
	s.logf("ACTIVE carrier: %s (%s) - %s", best.c.Name, best.h.Dev, why)
}

// mayMove reports whether a carrier that works may be left for a better one
// now. A carrier that broke is always left at once, and one that works badly
// does not have to be kept for MinStay when a good one is there. Called with mu held.
func (s *Sup) mayMove(set Settings, cur, best *slot, now time.Time) bool {
	s.moves = slices.DeleteFunc(s.moves, func(t time.Time) bool { return now.Sub(t) >= time.Hour })
	rested := now.Sub(s.st.Since) >= set.MinStay || cur.st.Rating() != Good && best.st.Rating() == Good
	return rested && (set.MaxMoves <= 0 || len(s.moves) < set.MaxMoves)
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

// linkOf is the link for IPv6 over a tunnel, if it is there ("" = not yet; the
// panel's loop makes it and sets the route then).
func linkOf(dev string) string {
	if n := six.Name(dev); slices.Contains(six.Links(), n) {
		return n
	}
	return ""
}

func (s *Sup) activate(sl *slot) error {
	if e := s.cfg(); len(e.Sources)+len(e.Dests) > 0 {
		if err := ops.PolicyRoute(s.table, sl.h.Dev, linkOf(sl.h.Dev), e.Sources, e.Dests); err != nil {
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
