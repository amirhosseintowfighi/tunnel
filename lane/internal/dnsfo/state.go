package dnsfo

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"lane/internal/fsafe"
)

// saved is what outlives a restart: without it the first check after one would
// decide anew, and a record could move although nothing happened.
type saved struct {
	Sets    map[string]*setState `json:"sets"`
	History []Change             `json:"history,omitempty"`
}

// setState is one record of one type.
type setState struct {
	Current []Addr             `json:"current,omitempty"` // what the record holds, as far as known
	Known   bool               `json:"known"`
	Health  map[string]*Health `json:"health,omitempty"`
	Hold    string             `json:"hold,omitempty"` // target that somebody chose by hand, until it fails
	Ours    []string           `json:"ours,omitempty"` // every address that was put there from here
	Changed time.Time          `json:"changed"`
	Changes int                `json:"changes,omitempty"`
	Asked   int64              `json:"asked,omitempty"` // Order.At of the last order obeyed
}

// Change is one line of the history.
type Change struct {
	At   time.Time `json:"at"`
	Name string    `json:"name"`
	Type string    `json:"type"`
	From []string  `json:"from,omitempty"`
	To   []string  `json:"to"`
	Why  string    `json:"why"`           // health | moved back | by hand | the first time | changed elsewhere | asked by …
	By   string    `json:"by,omitempty"`  // the provider that did it
	Err  string    `json:"err,omitempty"` // it failed
}

const keepHistory = 200

// Peek reads the state for somebody who only looks, like the command line: the
// records and the history, the newest first.
func Peek(path string) ([]Status, []Change, error) {
	s, err := load(path)
	out := []Status{}
	for _, k := range slices.Sorted(maps.Keys(s.Sets)) {
		x, i := s.Sets[k], strings.LastIndex(k, " ")
		v := Status{Key: k[:max(i, 0)], Type: k[i+1:], Holds: ips(x.Current), Hold: x.Hold, Changed: x.Changed, Changes: x.Changes}
		for _, ip := range slices.Sorted(maps.Keys(x.Health)) {
			h := x.Health[ip]
			v.Targets = append(v.Targets, TargetStatus{ip, h.Known, h.Up, h.Since})
		}
		out = append(out, v)
	}
	slices.Reverse(s.History)
	return out, s.History, err
}

func load(path string) (saved, error) {
	s := saved{}
	b, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(b, &s)
	}
	if err != nil {
		s = saved{}
	}
	if s.Sets == nil {
		s.Sets = map[string]*setState{}
	}
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	return s, err
}

// save is called with e.mu held.
func (e *Engine) save() {
	b, err := json.Marshal(e.st)
	if err == nil {
		err = fsafe.Write(e.path, b, 0o600)
	}
	if err != nil {
		e.log("dns: the state could not be saved: %v", err)
	}
}

func (e *Engine) note(c Change) {
	e.st.History = append(e.st.History, c)
	if n := len(e.st.History) - keepHistory; n > 0 {
		e.st.History = slices.Delete(e.st.History, 0, n)
	}
}

func ips(l []Addr) []string {
	out := []string{}
	for _, a := range l {
		out = append(out, a.IP)
	}
	return out
}
