package node

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"lane/internal/config"
)

// A job is work on several servers, or on the two ends of a tunnel. It goes one
// step after the other and stops at the first that fails; what can be taken back
// is taken back then.

// Step is one server's part of a job.
type Step struct {
	Node  string `json:"node"` // "" = the panel's own server
	What  string `json:"what"`
	State string `json:"state"` // queued | running | done | skipped | failed | undone | stuck
	Note  string `json:"note,omitempty"`
}

// Job is such work.
type Job struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"` // update | rollback | restart | repair | tune | doctor | path-test | tunnel | untunnel
	By      string   `json:"by"`
	What    string   `json:"what,omitempty"` // version, or name of the tunnel
	State   string   `json:"state"`          // running | done | failed
	Error   string   `json:"error,omitempty"`
	Steps   []Step   `json:"steps"`
	Started int64    `json:"started"`
	Ended   int64    `json:"ended,omitempty"`
	nodes   []string // that it works on
}

// JobIn asks for a job.
type JobIn struct {
	ID      string   `json:"id"` // the same id starts one job only
	Kind    string   `json:"kind"`
	Nodes   []string `json:"nodes"`
	Version string   `json:"version"` // update
	Keep    bool     `json:"keep"`    // do not take the others back if one fails
	Path    *PathIn  `json:"path"`    // path-test; to all exits if it names none

	// tunnel, untunnel
	Entry string `json:"entry"` // "" = the panel's own server
	Exit  string `json:"exit"`
	Name  string `json:"name"`  // of the exit at the entry
	Host  string `json:"host"`  // public address of the exit, if it is no exit yet
	Index int    `json:"index"` // its number then
	IP    string `json:"ip"`    // public address of the entry
}

// End is one end of a tunnel: a server with an agent, or the panel's own.
type End interface {
	Do(ctx context.Context, op string, in, out any) error
}

type far struct {
	c    *Center
	node string
	by   string
}

func (f far) Do(ctx context.Context, op string, in, out any) error {
	return f.c.Call(ctx, f.node, op, in, out, f.by, 5*time.Minute)
}

// Jobs runs them.
type Jobs struct {
	C     *Center
	Local End // the panel's own server, as an entry
	// Base is the life of the panel. Done is told of each job that ended.
	Base func() context.Context
	Done func(Job)

	Back    time.Duration // how long a server may take to come back after an update
	TunnelT time.Duration // and a tunnel to come up
	Tick    time.Duration

	list []*Job // with C.mu
}

var errBusy = errors.New("another job is working on one of these servers")

// List returns copies, newest first.
func (j *Jobs) List() (out []Job) {
	j.C.mu.Lock()
	defer j.C.mu.Unlock()
	for i := len(j.list) - 1; i >= 0; i-- {
		out = append(out, j.list[i].copy())
	}
	return out
}

func (x *Job) copy() Job { v := *x; v.Steps = slices.Clone(x.Steps); return v }

// Busy says whether a job works on a server.
func (j *Jobs) Busy(node string) bool {
	j.C.mu.Lock()
	defer j.C.mu.Unlock()
	return j.busy(node)
}

func (j *Jobs) busy(node string) bool {
	return slices.ContainsFunc(j.list, func(x *Job) bool { return x.Ended == 0 && slices.Contains(x.nodes, node) })
}

func (j *Jobs) set(x *Job, i int, state, note string) {
	j.C.mu.Lock()
	defer j.C.mu.Unlock()
	x.Steps[i].State = state
	if note != "" {
		x.Steps[i].Note = clip(note, 2000)
	}
}

// Start checks a job and starts it. All servers have to be there and to allow
// it before anything is done on the first.
func (j *Jobs) Start(in JobIn, by string) (Job, error) {
	x := &Job{ID: in.ID, Kind: in.Kind, By: by, State: "running", Started: time.Now().Unix()}
	if x.ID == "" {
		x.ID = random(8)
	}
	if len(x.ID) > 64 {
		return Job{}, errBad
	}
	j.C.mu.Lock()
	for _, o := range j.list {
		if o.ID == x.ID {
			defer j.C.mu.Unlock()
			if o.Kind != x.Kind {
				return Job{}, errors.New("this id belongs to another job")
			}
			return o.copy(), nil
		}
	}
	j.C.mu.Unlock()
	var work func(context.Context, *Job) error
	var op string
	var param any = struct{}{}
	switch in.Kind {
	case "update":
		op, param, x.What = OpUpdate, UpdateIn{in.Version}, in.Version
		work = func(ctx context.Context, x *Job) error { return j.update(ctx, x, in) }
	case OpRollback, OpRestart, OpTune, OpDoctor:
		op = in.Kind
	case OpRepair:
		op, param = OpRepair, RepairIn{}
	case OpPathTest:
		if in.Path == nil {
			return Job{}, errBad
		}
		if _, err := Read(OpPathTest, encode(in.Path)); err != nil {
			return Job{}, err
		}
		op, param, x.What = OpPathTest, in.Path, strings.TrimSuffix(fmt.Sprintf("%s %d", in.Path.Kind, in.Path.Port), " 0")
	case "tunnel", "untunnel":
		var err error
		if work, err = j.tunnel(x, in, by); err != nil {
			return Job{}, err
		}
	default:
		return Job{}, errors.New("no such job")
	}
	if op != "" {
		in.Nodes = slices.Clone(in.Nodes)
		slices.Sort(in.Nodes)
		in.Nodes = slices.Compact(in.Nodes)
		if len(in.Nodes) == 0 {
			return Job{}, errors.New("choose at least one server")
		}
		for _, n := range in.Nodes {
			if err := j.C.can(n, op); err != nil {
				return Job{}, fmt.Errorf("%s: %w", n, err)
			}
			x.Steps = append(x.Steps, Step{Node: n, What: op, State: "queued"})
		}
		if op == OpUpdate {
			if err := version(&UpdateIn{in.Version}); err != nil {
				return Job{}, err
			}
		}
		x.nodes = in.Nodes
		if work == nil {
			work = func(ctx context.Context, x *Job) error { return j.each(ctx, x, op, param) }
		}
	}
	j.C.mu.Lock()
	defer j.C.mu.Unlock()
	for _, n := range x.nodes {
		if j.busy(n) {
			return Job{}, errBusy
		}
	}
	if slices.ContainsFunc(j.list, func(o *Job) bool { return o.ID == x.ID }) { // asked twice at the same moment
		return Job{}, errBusy
	}
	j.list = append(j.list, x)
	for len(j.list) > 30 && j.list[0].Ended != 0 {
		j.list = j.list[1:]
	}
	go func() {
		ctx, cancel := context.WithTimeout(j.Base(), 6*time.Hour)
		defer cancel()
		err := work(ctx, x)
		j.C.mu.Lock()
		x.State, x.Ended = "done", time.Now().Unix()
		if err != nil {
			x.State, x.Error = "failed", clip(err.Error(), 2000)
		}
		for i := range x.Steps { // after a failure the rest is not touched
			if x.Steps[i].State == "queued" {
				x.Steps[i].State = "skipped"
			}
		}
		v := x.copy()
		j.C.mu.Unlock()
		if j.Done != nil {
			j.Done(v)
		}
	}()
	return x.copy(), nil
}

// can says whether a server is there and allows an operation.
func (c *Center) can(node, op string) error {
	l := c.State(node)
	switch {
	case !l.Online:
		return errors.New("the server is not connected now")
	case !slices.Contains(l.Hello.Ops, op):
		return fmt.Errorf("FastLane %s on this server cannot do that: update it first", l.Hello.Version)
	case GroupOf(op) != Look && !slices.Contains(l.Hello.Allow, GroupOf(op)):
		return fmt.Errorf("this server does not allow it; on the server: sudo fastlane node allow %s", GroupOf(op))
	}
	return nil
}

// each does one thing on every server. Nothing here can be taken back, so the
// servers after one that failed are left alone, unless it only looked.
func (j *Jobs) each(ctx context.Context, x *Job, op string, in any) error {
	var bad []string
	for i, s := range x.Steps {
		j.set(x, i, "running", "")
		var o Text
		if err := j.C.Call(ctx, s.Node, op, in, &o, x.By, 30*time.Minute); err != nil {
			j.set(x, i, "failed", err.Error())
			if op == OpDoctor || op == OpPathTest {
				bad = append(bad, s.Node+": "+err.Error())
				continue
			}
			return fmt.Errorf("%s: %w; the servers after it were left as they are", s.Node, err)
		}
		j.set(x, i, "done", o.Text)
	}
	if len(bad) > 0 {
		return errors.New(strings.Join(bad, "; "))
	}
	return nil
}

// update goes from server to server. The next one's turn comes when the one
// before is back with the new version and its service runs.
func (j *Jobs) update(ctx context.Context, x *Job, in JobIn) error {
	var changed []int
	for i, s := range x.Steps {
		if h := j.C.State(s.Node).Hello; h.Status.Version == in.Version && h.Version == in.Version {
			j.set(x, i, "skipped", "has "+in.Version+" already")
			continue
		}
		j.set(x, i, "running", "")
		err := j.C.Call(ctx, s.Node, OpUpdate, UpdateIn{in.Version}, nil, x.By, 90*time.Minute)
		if err == nil {
			changed = append(changed, i)
			err = j.back(ctx, s.Node, func(h Hello) bool { return h.Version == in.Version })
		}
		if err == nil {
			j.set(x, i, "done", "")
			continue
		}
		j.set(x, i, "failed", err.Error())
		if in.Keep {
			return fmt.Errorf("%s: %w; the servers after it were left as they are", s.Node, err)
		}
		// The server itself goes back if the new version does not run there.
		var stuck []string
		for _, k := range slices.Backward(changed) {
			n := x.Steps[k].Node
			if e := j.C.Call(ctx, n, OpRollback, struct{}{}, nil, x.By, 15*time.Minute); e != nil {
				j.set(x, k, "stuck", "still on "+in.Version+": "+e.Error())
				stuck = append(stuck, n)
				continue
			}
			j.set(x, k, "undone", "")
		}
		if len(stuck) > 0 {
			return fmt.Errorf("%s: %w; the others went back, except %s", s.Node, err, strings.Join(stuck, ", "))
		}
		if len(changed) == 0 {
			return fmt.Errorf("%s: %w", s.Node, err)
		}
		return fmt.Errorf("%s: %w; the servers that were updated before it went back", s.Node, err)
	}
	return nil
}

func (j *Jobs) pause(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(or(j.Tick, 3*time.Second)):
		return nil
	}
}

func or(a, b time.Duration) time.Duration {
	if a > 0 {
		return a
	}
	return b
}

// back waits until a server is there again and as it should be.
func (j *Jobs) back(ctx context.Context, node string, good func(Hello) bool) error {
	end := time.Now().Add(or(j.Back, 3*time.Minute))
	for {
		l := j.C.State(node)
		if s := l.Hello.Status.Service; l.Online && good(l.Hello) && (s == "active" || l.Hello.Status.Role == "") {
			return nil
		}
		if time.Now().After(end) {
			return fmt.Errorf("it did not come back as it should: version %s, service %s", l.Hello.Version, l.Hello.Status.Service)
		}
		if err := j.pause(ctx); err != nil {
			return err
		}
	}
}

// ---- a tunnel between two servers -----------------------------------------------------------

func (j *Jobs) end(node, by string) (End, error) {
	if node != "" {
		return far{j.C, node, by}, nil
	}
	if j.Local == nil {
		return nil, errors.New("the panel's own server cannot do this")
	}
	return j.Local, nil
}

func (j *Jobs) tunnel(x *Job, in JobIn, by string) (func(context.Context, *Job) error, error) {
	entry, err := j.end(in.Entry, by)
	if err != nil {
		return nil, err
	}
	if in.Exit == "" || in.Exit == in.Entry {
		return nil, errors.New("a tunnel needs two different servers")
	}
	if err := name(in.Name); err != nil {
		return nil, err
	}
	if err := j.C.can(in.Exit, OpInviteAdd); err != nil {
		return nil, fmt.Errorf("%s: %w", in.Exit, err)
	}
	client := "panel-" + j.C.short()
	x.nodes = []string{in.Exit}
	if in.Entry != "" {
		if err := j.C.can(in.Entry, OpExitAdd); err != nil {
			return nil, fmt.Errorf("%s: %w", in.Entry, err)
		}
		if r := j.C.State(in.Entry).Hello.Status.Role; r != "entry" {
			return nil, fmt.Errorf("%s is not set up as an entry: run fastlane setup there", in.Entry)
		}
		client, x.nodes = "node-"+in.Entry, append(x.nodes, in.Entry)
	}
	if in.IP == "" && in.Entry != "" {
		in.IP = j.C.State(in.Entry).IP
	}
	exit := far{j.C, in.Exit, by}
	x.What = in.Name
	if in.Kind == "untunnel" {
		x.Steps = []Step{{in.Entry, OpExitRemove, "queued", ""}, {in.Exit, OpInviteRemove, "queued", ""}}
		return func(ctx context.Context, x *Job) error {
			if err := j.step(ctx, x, 0, entry, OpExitRemove, RemoveIn{Name: in.Name}, nil); err != nil {
				return err
			}
			var said Text
			if err := j.step(ctx, x, 1, exit, OpInviteRemove, InviteRemoveIn{Name: client}, &said); err != nil {
				return fmt.Errorf("the entry does not use it any more, but the exit still knows its key: %w", err)
			}
			j.set(x, 1, "done", said.Text)
			return nil
		}, nil
	}
	switch r := j.C.State(in.Exit).Hello.Status.Role; r {
	case "exit":
	case "":
		if _, err := Read(OpExitSetup, encode(ExitSetupIn{in.Host, in.Index})); err != nil {
			return nil, err
		}
		x.Steps = append(x.Steps, Step{in.Exit, OpExitSetup, "queued", ""})
	default:
		return nil, fmt.Errorf("%s is an entry, it cannot be an exit too", in.Exit)
	}
	if _, err := Read(OpInviteAdd, encode(InviteIn{client, in.IP})); err != nil {
		return nil, err
	}
	n := len(x.Steps)
	x.Steps = append(x.Steps, Step{in.Exit, OpInviteAdd, "queued", ""}, Step{in.Entry, OpExitAdd, "queued", ""}, Step{in.Entry, OpExitState, "queued", ""})
	return func(ctx context.Context, x *Job) error {
		if n == 1 {
			if err := j.step(ctx, x, 0, exit, OpExitSetup, ExitSetupIn{in.Host, in.Index}, nil); err != nil {
				return err
			}
		}
		var inv Invite
		if err := j.step(ctx, x, n, exit, OpInviteAdd, InviteIn{client, in.IP}, &inv); err != nil {
			return err
		}
		if inv.Others > 0 {
			j.set(x, n, "done", fmt.Sprintf("this exit has %d other clients; only one entry at a time can use it", inv.Others))
		}
		e, err := config.DecodeInvite(inv.Invite)
		if err != nil {
			return err
		}
		pin := e.ID.CertPin
		undo := func(cause error, added bool) error {
			// even if the job was stopped
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Minute)
			defer cancel()
			var bad []error
			if added {
				if err := entry.Do(ctx, OpExitRemove, RemoveIn{in.Name, pin}, nil); err != nil {
					j.set(x, n+1, "stuck", err.Error())
					bad = append(bad, err)
				} else {
					j.set(x, n+1, "undone", "")
				}
			}
			if inv.Made {
				if err := exit.Do(ctx, OpInviteRemove, InviteRemoveIn{client, true}, nil); err != nil {
					j.set(x, n, "stuck", err.Error())
					bad = append(bad, err)
				} else {
					j.set(x, n, "undone", "")
				}
			}
			if len(bad) > 0 {
				return fmt.Errorf("%w; taking it back failed too: %w", cause, errors.Join(bad...))
			}
			return fmt.Errorf("%w; both servers are as they were", cause)
		}
		var made Made
		if err := j.step(ctx, x, n+1, entry, OpExitAdd, ExitAddIn{in.Name, inv.Invite}, &made); err != nil {
			return undo(err, errors.Is(err, ErrUnknown)) // it may be there all the same
		}
		j.set(x, n+2, "running", "")
		end := time.Now().Add(or(j.TunnelT, 2*time.Minute))
		for {
			var st ExitState
			err := entry.Do(ctx, OpExitState, NameIn{in.Name}, &st)
			if err == nil && (st.Health == "ok" || st.Health == "degraded") {
				note := "up: " + strings.Join(st.Up, ", ")
				if len(st.Down) > 0 {
					note += "; down: " + strings.Join(st.Down, ", ")
				}
				j.set(x, n+2, "done", note)
				return nil
			}
			if err == nil {
				err = errors.New("no tunnel came up in time")
			}
			if ctx.Err() != nil || time.Now().After(end) {
				j.set(x, n+2, "failed", err.Error())
				return undo(err, made.Made)
			}
			j.pause(ctx) // if the job was stopped, the next round ends it
		}
	}, nil
}

func (j *Jobs) step(ctx context.Context, x *Job, i int, e End, op string, in, out any) error {
	j.set(x, i, "running", "")
	if err := e.Do(ctx, op, in, out); err != nil {
		j.set(x, i, "failed", err.Error())
		return err
	}
	j.set(x, i, "done", "")
	return nil
}
