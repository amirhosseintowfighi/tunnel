package sup

// Changing the carriers while the others keep running.

import (
	"errors"
	"slices"
	"sync"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
)

func (s *Sup) all() []*slot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.slots
}

// cfg is the exit with the carriers that are there now.
func (s *Sup) cfg() config.Exit {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.exit
	e.Carriers = s.carriers()
	return e
}

// carriers lists those that are not being removed. Called with mu held.
func (s *Sup) carriers() (l []config.Carrier) {
	for _, sl := range s.slots {
		if !sl.gone {
			l = append(l, sl.c)
		}
	}
	return l
}

// tellWays gives the running engines their ways. Called with mu held.
func (s *Sup) tellWays() {
	l := s.carriers()
	for _, sl := range s.slots {
		if sl.h == nil || sl.gone {
			continue
		}
		if w, ok := s.exit.Ways[sl.c.Name]; ok {
			sl.h.SetWay(w, carrier.LinkOf(l, w))
		} else {
			sl.h.SetWay(config.Way{Path: config.WayPublic}, nil)
		}
	}
}

// SetWay changes the path of an engine. Only an engine that had no choice until
// now is started again for it, the others go on running.
func (s *Sup) SetWay(name string, ways map[string]config.Way) {
	s.mu.Lock()
	s.exit.Ways = ways
	s.tellWays()
	sl := s.slotByName(name)
	var old *carrier.Handle
	if w, ok := ways[name]; ok && sl != nil && sl.h != nil && !sl.busy && !sl.gone && !sl.h.SetWay(w, carrier.LinkOf(s.carriers(), w)) {
		old, sl.h, sl.busy = sl.h, nil, true
		sl.st.Up = false
	}
	s.mu.Unlock()
	if old == nil {
		return
	}
	s.choose() // the others take its traffic meanwhile
	s.mu.Lock()
	if s.active == sl { // nothing else works
		s.active = nil
	}
	s.mu.Unlock()
	old.Stop()
	s.mu.Lock()
	sl.busy, sl.nextUp = false, time.Time{}
	s.mu.Unlock()
	select { // the main loop starts it
	case s.grown <- struct{}{}:
	default:
	}
}

// Add starts more carriers of e, whose address and approvals count from now on.
// On trial they are kept up and checked, but take no traffic before Accept.
func (s *Sup) Add(e config.Exit, l []config.Carrier, trial bool) error {
	s.mu.Lock()
	for _, c := range l {
		if s.slotByName(c.Name) != nil {
			s.mu.Unlock()
			return errors.New(c.Name + " is there already")
		}
	}
	s.exit.ID, s.exit.Approved = e.ID, e.Approved
	s.slots = slices.Clone(s.slots)
	for _, c := range l {
		s.blocked = slices.DeleteFunc(slices.Clone(s.blocked), func(b CState) bool { return b.Name == c.Name })
		if st := NewState(e, c); st.Blocked {
			s.blocked = append(s.blocked, st)
		} else {
			s.slots = append(s.slots, &slot{c: c, st: st, trial: trial})
		}
	}
	s.tellWays()
	s.mu.Unlock()
	select {
	case s.grown <- struct{}{}:
	default:
	}
	return nil
}

// Accept lets carriers that were on trial take traffic.
func (s *Sup) Accept(names []string) {
	s.mu.Lock()
	for _, sl := range s.slots {
		if slices.Contains(names, sl.c.Name) {
			sl.trial = false
		}
	}
	s.mu.Unlock()
	s.Kick()
}

// Remove takes the traffic off carriers and stops them.
func (s *Sup) Remove(names []string) {
	s.mu.Lock()
	var out []*slot
	for _, sl := range s.slots {
		if slices.Contains(names, sl.c.Name) {
			sl.gone = true
			out = append(out, sl)
		}
	}
	unpin := slices.Contains(names, s.st.Pinned)
	if unpin {
		s.st.Pinned = ""
	}
	s.blocked = slices.DeleteFunc(slices.Clone(s.blocked), func(b CState) bool { return slices.Contains(names, b.Name) })
	s.mu.Unlock()
	if len(out) == 0 {
		return
	}
	s.choose()
	s.mu.Lock()
	s.tellWays() // before their link goes
	s.slots = slices.DeleteFunc(slices.Clone(s.slots), func(sl *slot) bool { return sl.gone })
	var wg sync.WaitGroup
	for _, sl := range out {
		if s.active == sl { // nothing else works
			s.active = nil
		}
		if h := sl.h; h != nil {
			sl.h = nil
			wg.Add(1)
			go func() { defer wg.Done(); h.Stop() }()
		} else if sl.stop != nil { // still coming up
			sl.stop()
		}
	}
	s.mu.Unlock()
	wg.Wait()
	s.Kick()
}

// Look returns a carrier's handle, nil while it is not up, and its state.
func (s *Sup) Look(name string) (*carrier.Handle, CState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sl := s.slotByName(name)
	if sl == nil {
		return nil, CState{}, false
	}
	if !sl.st.Up {
		return nil, sl.st, true
	}
	return sl.h, sl.st, true
}

// Rated stores what a test of a carrier on trial found.
func (s *Sup) Rated(name string, st CState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sl := s.slotByName(name); sl != nil && sl.st.Up {
		sl.st.DownMbps, sl.st.UpMbps, sl.st.SpeedAt, sl.st.LossPct, sl.st.RTTms = st.DownMbps, st.UpMbps, st.SpeedAt, st.LossPct, st.RTTms
		sl.st.Score = score(sl.st)
	}
}
