// Package health is what the doctor finds and which of it can be repaired. The
// command line does the work; the web panel asks it to and shows the result.
package health

import (
	"encoding/json"
	"errors"
	"slices"
)

// Finding is one line of the doctor: ok, warn or bad.
type Finding struct {
	Check  string `json:"check"`
	Level  string `json:"level"`
	Text   string `json:"text"`
	Fix    string `json:"fix,omitempty"`    // what to do by hand
	Repair string `json:"repair,omitempty"` // the action that does it, one of Actions
	Arg    string `json:"arg,omitempty"`    // what it acts on; never taken from outside
}

// Report is the output of "fastlane doctor -json".
type Report struct {
	Version string    `json:"version"`
	Role    string    `json:"role"`
	Bad     int       `json:"bad"`
	Warn    int       `json:"warn"`
	Checks  []Finding `json:"checks"`
}

// Action is a repair. Nothing but these can be asked for, and none takes a
// parameter: what an action works on, the doctor finds out again itself.
type Action struct {
	ID   string
	Text string
	Cuts bool // the tunnels stop for a moment
}

// Actions, in the order in which they are done.
var Actions = []Action{
	{"packages", "install missing system packages with apt", false},
	{"module", "load missing kernel modules", false},
	{"config", "put back the last config that was good; the broken one is kept", true},
	{"perms", "make the config readable by root only", false},
	{"clock", "keep the clock in time (NTP)", false},
	{"panel-port", "move the panel to a free port, because another program has its port", true},
	{"unit", "install the current systemd unit; the old one comes back if the service does not run with it", true},
	{"enable", "start the service at boot", false},
	{"forwarding", "let the kernel forward packets", false},
	{"nat", "put back the address translation rule", false},
	{"route", "put back the routes into the tunnel", false},
	{"restart", "restart the service", true},
}

// Find returns the action with that name.
func Find(id string) (Action, bool) {
	i := slices.IndexFunc(Actions, func(a Action) bool { return a.ID == id })
	if i < 0 {
		return Action{}, false
	}
	return Actions[i], true
}

// Check refuses a list with anything that is not an action.
func Check(ids []string) error {
	if len(ids) == 0 || len(ids) > len(Actions) {
		return errors.New("choose what to repair")
	}
	for _, id := range ids {
		if _, ok := Find(id); !ok {
			return errors.New("there is no such repair")
		}
	}
	return nil
}

// Plan lists the repairs that the findings call for, in order; only, if it is
// not empty, limits it to those.
func Plan(l []Finding, only []string) (out []Action) {
	for _, a := range Actions {
		if len(only) > 0 && !slices.Contains(only, a.ID) {
			continue
		}
		if slices.ContainsFunc(l, func(f Finding) bool { return f.Repair == a.ID }) {
			out = append(out, a)
		}
	}
	return out
}

// Args lists what an action has to work on.
func Args(l []Finding, id string) (out []string) {
	for _, f := range l {
		if f.Repair == id && !slices.Contains(out, f.Arg) {
			out = append(out, f.Arg)
		}
	}
	return out
}

// Parse reads the output of the doctor.
func Parse(b []byte) (r Report, err error) {
	err = json.Unmarshal(b, &r)
	return r, err
}
