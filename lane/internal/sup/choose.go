package sup

// Which carrier the traffic takes.

import (
	"fmt"
	"time"

	"lane/internal/ops"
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
