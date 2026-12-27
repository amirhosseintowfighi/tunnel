package sup

import (
	"context"
	"errors"
	"fmt"
	"time"

	"lane/internal/speed"
)

// Moving the traffic to a carrier that somebody asks for, and back if that
// carrier turns out not to work.

var (
	watchFor   = 8 * time.Second // how long a carrier is watched after the switch
	watchFails = 3               // this many lost probes send the traffic back
)

// Switch pins a carrier, but only if it works: it is measured while the
// traffic still uses the old one, and watched for a while after the switch. If
// it fails, everything is as before.
func (s *Sup) Switch(ctx context.Context, name string) error {
	if name == "" {
		return s.Pin("")
	}
	s.mu.Lock()
	sl := s.slotByName(name)
	if sl == nil {
		s.mu.Unlock()
		return s.Pin(name) // says why
	}
	h, st, set, before := sl.h, sl.st, s.set, s.st.Pinned
	s.mu.Unlock()
	if h == nil || !st.Up {
		return fmt.Errorf("%s does not work now: %s", name, orText(st.Note, "it does not answer"))
	}
	st, _, moved := rate(h, st, set.SpeedBytes, 0, false)
	s.mu.Lock()
	s.used = append(s.used, use{time.Now(), int64(float64(moved) * overhead)})
	s.mu.Unlock()
	if r := st.Rating(); r == Down || r == Cut {
		return fmt.Errorf("%s was not switched to: %s", name, orText(st.Note, fmt.Sprintf("it moves only %.1f Mbit/s", st.DownMbps)))
	}
	if err := s.Pin(name); err != nil {
		return err
	}
	err := s.watch(ctx, name)
	if err == nil {
		return nil
	}
	s.mu.Lock()
	mine := s.st.Pinned == name // nobody chose something else meanwhile
	s.mu.Unlock()
	if mine {
		s.logf("%s failed after the switch (%v): going back", name, err)
		s.Pin(before)
	}
	return fmt.Errorf("%s failed right after the switch (%w); the traffic is back where it was", name, err)
}

// watch probes the pinned carrier for watchFor.
func (s *Sup) watch(ctx context.Context, name string) error {
	fails := 0
	for end := time.Now().Add(watchFor); fails > 0 || time.Now().Before(end); { // never stop in doubt
		select {
		case <-ctx.Done():
			return nil // the service stops, or the exit was changed
		case <-time.After(time.Second):
		}
		s.mu.Lock()
		sl := s.slotByName(name)
		h, up, pinned := sl.h, sl.st.Up, s.st.Pinned == name
		s.mu.Unlock()
		if !pinned {
			return nil
		}
		if h == nil || !up {
			return errors.New("it stopped answering")
		}
		if loss, _ := speed.Probe(h.Local, h.Peer, 1); loss < 100 {
			fails = 0
		} else if fails++; fails >= watchFails {
			return errors.New("it stopped answering")
		}
	}
	return nil
}

func orText(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// Stuck reports for how long the main loop has made no turn, if that is longer
// than any turn takes; else 0.
func (s *Sup) Stuck(now time.Time) time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d := now.Sub(s.beat); d > 2*time.Minute+2*s.set.Check {
		return d
	}
	return 0
}
