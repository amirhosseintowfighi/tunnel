package sup

// What the supervisor shows to others.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
)

type CState struct {
	Name      string    `json:"name"`
	Proto     string    `json:"proto"`
	Wire      string    `json:"wire,omitempty"`
	Direction string    `json:"direction,omitempty"` // "reverse": the exit connects to this server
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
	Shaky     bool      `json:"shaky,omitempty"`       // broke several times in a row: used only if nothing else works
	Trial     bool      `json:"trial,omitempty"`       // being tried: it takes no traffic yet
	Over      string    `json:"over,omitempty"`        // the link that this engine can go through
	Way       string    `json:"way,omitempty"`         // what it takes now: "gre" (the link) or "public"
	WayNote   string    `json:"way_note,omitempty"`    // why it is not the link
	Restarts  int       `json:"restarts"`
	CheckedAt time.Time `json:"checked_at"`
	SpeedAt   time.Time `json:"speed_at"`
}

// Link reports whether the carrier takes no traffic itself, see config.Way.
func (c CState) Link() bool { return c.Proto == config.LinkProto }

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

// NewState describes a carrier of e that has not been started.
func NewState(e config.Exit, c config.Carrier) CState {
	st := CState{Name: c.Name, Proto: c.Proto, Wire: c.Wire, Direction: c.Direction, Risk: c.Risk(), Blocked: !e.Approved.Allow(c), Earlier: e.Approved.Unconfirmed(c)}
	if st.Blocked {
		st.Note = carrier.ErrNotApproved.Error()
	}
	return st
}

func (s *Sup) Snapshot() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.st
	st.Carriers = nil
	for _, sl := range s.slots {
		c := sl.st
		c.Shaky, c.Trial = sl.shaky(time.Now()), sl.trial
		if sl.h != nil {
			// an engine keeps its relay when the choice is taken from it
			if w, ok := s.exit.Ways[c.Name]; ok {
				c.Over = w.Over
				c.Way, c.WayNote = sl.h.Way()
			}
		}
		st.Carriers = append(st.Carriers, c)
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

func (s *Sup) publish() {
	st := s.Snapshot()
	st.Updated = time.Now()
	if s.dir == "" {
		return
	}
	os.MkdirAll(s.dir, 0o755)
	b, _ := json.MarshalIndent(st, "", "  ")
	p := filepath.Join(s.dir, s.name+".json")
	if os.WriteFile(p+".tmp", b, 0o644) == nil { // never let a reader see half a file
		os.Rename(p+".tmp", p)
	}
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
