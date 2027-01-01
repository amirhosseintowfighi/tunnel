package sup

// The automatic speed tests and the traffic they may use.

import (
	"context"
	"encoding/json"
	"fmt"
	"lane/internal/fsafe"
	"os"
	"path/filepath"
	"time"
)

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

// DefaultBudgetGB is the default daily speed-test traffic of an entry.
const DefaultBudgetGB = 10

// overhead accounts for tunnel, TCP/IP and FEC bytes on top of the payload
// when charging a speed test against the budget.
const overhead = 1.3

type use struct {
	T time.Time `json:"t"`
	N int64     `json:"n"`
}

// planRound picks the carriers for the next automatic speed round so that the
// tests stay within the daily budget: the active carrier plus as many
// challengers (in rotation) as the budget allows at the configured interval.
// If not even two tests fit, the interval is stretched instead. Called with mu held.
func (s *Sup) planRound(set Settings) []*slot {
	var live []int
	for i, sl := range s.slots {
		if sl.h != nil && sl.st.Up && !sl.trial && !sl.gone && !sl.st.Link() {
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
		if sl == s.active || sl.h == nil || !sl.st.Up || sl.trial || sl.gone || sl.st.Link() {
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
	largeBytes := largeTest(set, len(s.all()))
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
func (s *Sup) usageFile() string { return filepath.Join(s.dir, s.name+".usage") }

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
	fsafe.Write(s.usageFile(), b, 0o644)
}
