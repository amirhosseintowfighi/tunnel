package dnsfo

import (
	"slices"
	"time"
)

// Status is the state of one record of one type, for the panel. Record, Current,
// Healthy, Down, LastRun, LastError, Changes and AAAA are what it had up to
// v1.4.0, when there was one record.
type Status struct {
	Enabled   bool      `json:"enabled"`
	Record    string    `json:"record"`
	Current   string    `json:"current"`
	Healthy   []string  `json:"healthy"`
	Down      []string  `json:"down"`
	LastRun   time.Time `json:"last_run"`
	LastError string    `json:"last_error,omitempty"`
	Changes   int       `json:"changes"`
	AAAA      *Status   `json:"aaaa,omitempty"`

	Key     string         `json:"key"`
	Type    string         `json:"type"`
	Holds   []string       `json:"holds"`   // all addresses, Current is the first
	Targets []TargetStatus `json:"targets"` // in the order of the list
	Hold    string         `json:"hold,omitempty"`
	Changed time.Time      `json:"changed"`
	By      string         `json:"by,omitempty"`
	Person  []string       `json:"person"`  // what somebody has to put there by hand
	Waiting []string       `json:"waiting"` // wanted, not done yet
	Retry   *time.Time     `json:"retry,omitempty"`
	Note    string         `json:"note,omitempty"`
}

type TargetStatus struct {
	IP    string    `json:"ip"`
	Known bool      `json:"known"`
	Up    bool      `json:"up"`
	Since time.Time `json:"since"`
}

// Status lists the records in the order of the plan, IPv4 before IPv6.
func (e *Engine) Status() []Status {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := []Status{}
	for _, it := range e.items {
		s := Status{Enabled: !it.rec.Off, Record: it.rec.Name, LastRun: it.last, LastError: it.err, Changes: it.st.Changes, Key: it.rec.Key(), Type: it.typ,
			Holds: ips(it.st.Current), Hold: it.st.Hold, Changed: it.st.Changed, By: it.by, Person: ips(it.person), Waiting: ips(it.waiting), Note: it.note}
		if len(s.Holds) > 0 {
			s.Current = s.Holds[0]
		}
		if it.retry.After(e.now()) {
			t := it.retry
			s.Retry = &t
		}
		for _, t := range it.t {
			h := it.st.Health[t.IP]
			s.Targets = append(s.Targets, TargetStatus{t.IP, h.Known, h.Up, h.Since})
			if h.Up {
				s.Healthy = append(s.Healthy, t.IP)
			} else if h.Known {
				s.Down = append(s.Down, t.IP)
			}
		}
		out = append(out, s)
	}
	return out
}

// History is the newest first.
func (e *Engine) History() []Change {
	e.mu.Lock()
	defer e.mu.Unlock()
	h := slices.Clone(e.st.History)
	slices.Reverse(h)
	return h
}
