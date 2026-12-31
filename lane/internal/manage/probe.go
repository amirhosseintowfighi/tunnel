package manage

// The exit's side of a path test: it listens for a few seconds, or sends to the
// entry, whose address it knows. It never sends anywhere else.

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"time"

	"lane/internal/carrier"
	"lane/internal/ops"
	"lane/internal/pathtest"
)

// ProbeRequest is one step of a path test.
type ProbeRequest struct {
	Do    string `json:"do"` // listen | send | result
	Kind  string `json:"kind"`
	Port  int    `json:"port,omitempty"`
	Token string `json:"token"`
}

// ProbeAnswer says what happened.
type ProbeAnswer struct {
	Used   string           `json:"used,omitempty"` // who has that port already
	Seen   int              `json:"seen"`
	Result *pathtest.Result `json:"result,omitempty"`
	Busy   bool             `json:"busy,omitempty"` // still sending
}

const (
	probeFor  = 20 * time.Second
	maxProbes = 4
)

type probe struct {
	l      *pathtest.Listener
	cancel context.CancelFunc
	mu     sync.Mutex
	result *pathtest.Result
	done   bool // its result was read; it stays a while in case that answer got lost
}

type probes struct {
	mu sync.Mutex
	m  map[string]*probe
}

func (p *probes) closeAll() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, x := range p.m {
		x.cancel()
	}
	p.m = nil
}

func (p *probes) add(token string, x *probe) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := 0
	for _, o := range p.m {
		o.mu.Lock()
		if !o.done {
			n++
		}
		o.mu.Unlock()
	}
	if n >= maxProbes || len(p.m) >= 10*maxProbes || p.m[token] != nil {
		return errors.New("too many tests at once")
	}
	if p.m == nil {
		p.m = map[string]*probe{}
	}
	p.m[token] = x
	return nil
}

func (p *probes) get(token string) *probe {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.m[token]
}

func (a *Agent) probe(q ProbeRequest) (ProbeAnswer, error) {
	var r ProbeAnswer
	token, err := hex.DecodeString(q.Token)
	if err != nil || len(token) != pathtest.TokenLen {
		return r, errors.New("bad request")
	}
	if q.Do == "result" {
		x := a.probes.get(q.Token)
		if x == nil {
			return r, errors.New("no such test")
		}
		x.mu.Lock()
		defer x.mu.Unlock()
		if x.l != nil {
			r.Seen, x.done = x.l.Seen(), true
			x.cancel() // frees the port
		} else {
			r.Result, r.Busy = x.result, x.result == nil
			x.done = x.result != nil
		}
		return r, nil
	}
	if err := pathtest.Check(q.Kind, q.Port); err != nil {
		return r, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), probeFor)
	x := &probe{cancel: cancel}
	forget := func() {
		cancel()
		a.probes.mu.Lock()
		if a.probes.m[q.Token] == x {
			delete(a.probes.m, q.Token)
		}
		a.probes.mu.Unlock()
	}
	switch q.Do {
	case "listen":
		if r.Used = a.portUser(q.Kind, q.Port); r.Used != "" {
			cancel()
			return r, nil
		}
		bind := a.s.Bind
		if bind == "" {
			bind = "0.0.0.0"
		}
		if err := a.probes.add(q.Token, x); err != nil {
			cancel()
			return r, err
		}
		if x.l, err = pathtest.Listen(ctx, q.Kind, bind, q.Port, token); err != nil {
			forget()
			return r, err
		}
	case "send":
		to := ""
		if len(a.s.Clients) > 0 {
			to = a.s.Clients[0].PublicIP
		}
		if to == "" {
			cancel()
			return r, errors.New("the exit does not know the public address of the entry")
		}
		if err := a.probes.add(q.Token, x); err != nil {
			cancel()
			return r, err
		}
		go func() {
			res := pathtest.Send(ctx, q.Kind, to, q.Port, token)
			x.mu.Lock()
			x.result = &res
			x.mu.Unlock()
		}()
	default:
		cancel()
		return r, errors.New("bad request")
	}
	time.AfterFunc(probeFor, forget)
	return r, nil
}

// portUser names what has a port already: a carrier, or another program.
func (a *Agent) portUser(kind string, port int) string {
	key := fmt.Sprint(kind, " ", port)
	for _, c := range a.s.Carriers {
		if !c.Off && slices.ContainsFunc(carrier.Ports(c.Carrier), func(p int) bool { return carrier.PortKey(c.Carrier, p) == key }) {
			return c.Name
		}
	}
	if kind == "tcp" {
		if l := ops.PortUsers(strconv.Itoa(port)); len(l) > 0 {
			return l[0].Name
		}
	}
	return ""
}
