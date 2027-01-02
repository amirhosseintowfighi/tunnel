// Package dnsfo keeps DNS records pointed at healthy servers.
//
// A record has an ordered list of targets (the addresses of your entry servers).
// Each is checked, and the record holds the first one that works, or all of them
// that do. When the current one goes down it moves to the next; it stays there
// while that one works, because moving back cuts users off a second time, unless
// the owner wants it to move back by itself.
//
// Where records are changed is the business of a Provider. When that one cannot be
// reached, a record may have a second way: a signed message to a program or to
// another FastLane, which changes the record with an account of its own.
package dnsfo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"lane/internal/config"
)

var errDown = errors.New("every target is down; the record stays as it is")

// HealthFunc checks a target once.
type HealthFunc func(ctx context.Context, target string, r config.DNSRecord) bool

const (
	readEvery = 5 * time.Minute  // somebody may change the record elsewhere
	soon      = 4 * time.Second  // until the next check of a target in doubt
	firstWait = 30 * time.Second // after a failure of the provider, doubled each time
	longWait  = 15 * time.Minute
	moveWait  = 2 * time.Minute // the longest wait while users sit on a dead server
)

// Engine runs a plan.
type Engine struct {
	path    string
	clients Clients
	health  HealthFunc
	log     func(string, ...any)
	tell    func(Change) // a change, or the first failure of one; may be nil
	now     func() time.Time

	run sync.Mutex // Use and Stop, one at a time

	mu    sync.Mutex
	st    saved
	plan  *config.DNSPlan
	prov  map[string]Provider
	items []*item
	stop  func()
}

// item is a record of one type at work.
type item struct {
	rec    config.DNSRecord
	typ    string
	t      []config.DNSTarget
	st     *setState
	busy   sync.Mutex // one round or order at a time
	wake   chan struct{}
	readAt time.Time
	// of the provider
	fails   int
	retry   time.Time
	err     string
	told    bool
	person  []Addr // what somebody has to put there by hand
	waiting []Addr // wanted, but not done yet
	by      string // provider of the last change
	last    time.Time
	note    string
}

// New makes an engine that keeps its state in path. tell hears of changes.
func New(path string, c Clients, h HealthFunc, log func(string, ...any), tell func(Change)) *Engine {
	e := &Engine{path: path, clients: c, health: h, log: log, tell: tell, now: time.Now}
	var err error
	if e.st, err = load(path); err != nil {
		log("dns: the old state cannot be read, starting anew: %v", err)
	}
	return e
}

// Use replaces the plan; nil stops everything. What is known about records that
// stay is kept.
func (e *Engine) Use(ctx context.Context, p *config.DNSPlan) {
	e.run.Lock()
	defer e.run.Unlock()
	e.halt()
	e.mu.Lock()
	defer e.mu.Unlock()
	e.plan, e.prov, e.items = p, map[string]Provider{}, nil
	if p == nil {
		return
	}
	for _, x := range p.Providers {
		pr, err := Open(x, e.clients)
		if err != nil {
			e.log("dns: provider %s: %v", x.Name, err)
			continue
		}
		e.prov[x.Name] = pr
	}
	keys := map[string]bool{}
	for _, r := range p.Records {
		for _, typ := range []string{"A", "AAAA"} {
			it := &item{rec: r, typ: typ, wake: make(chan struct{}, 1)}
			for _, t := range r.Targets {
				if a, err := netip.ParseAddr(t.IP); err == nil && a.Is6() == (typ == "AAAA") {
					it.t = append(it.t, t)
				}
			}
			if len(it.t) == 0 {
				continue
			}
			k := r.Key() + " " + typ
			keys[k] = true
			if it.st = e.st.Sets[k]; it.st == nil {
				it.st = &setState{}
				e.st.Sets[k] = it.st
			}
			h := map[string]*Health{}
			for _, t := range it.t {
				if h[t.IP] = it.st.Health[t.IP]; h[t.IP] == nil {
					h[t.IP] = &Health{}
				}
			}
			it.st.Health = h
			if h[it.st.Hold] == nil {
				it.st.Hold = ""
			}
			e.items = append(e.items, it)
		}
	}
	maps.DeleteFunc(e.st.Sets, func(k string, _ *setState) bool { return !keys[k] })
	e.save()
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	for _, it := range e.items {
		if it.rec.Off || it.rec.Asker != "" {
			continue
		}
		wg.Add(1)
		go func() { defer wg.Done(); e.watch(ctx, it) }()
	}
	e.stop = func() { cancel(); wg.Wait() }
}

func (e *Engine) halt() {
	e.mu.Lock()
	stop := e.stop
	e.stop = nil
	e.mu.Unlock()
	if stop != nil {
		stop()
	}
}

func (e *Engine) watch(ctx context.Context, it *item) {
	for ctx.Err() == nil {
		d := e.round(ctx, it)
		// not all records at the same moment
		t := time.NewTimer(d + time.Duration(rand.Int64N(int64(d)/10+1)))
		select {
		case <-ctx.Done():
		case <-t.C:
		case <-it.wake:
		}
		t.Stop()
	}
}

func every(c config.DNSCheck) time.Duration {
	if c.Every == 0 {
		return 30 * time.Second
	}
	return time.Duration(c.Every) * time.Second
}

// round checks the targets and puts the record right. It returns the time until
// the next one.
func (e *Engine) round(ctx context.Context, it *item) time.Duration {
	it.busy.Lock()
	defer it.busy.Unlock()
	ok := make([]bool, len(it.t))
	var wg sync.WaitGroup
	for i, t := range it.t {
		wg.Add(1)
		go func() { defer wg.Done(); ok[i] = e.health(ctx, t.IP, it.rec) }()
	}
	wg.Wait()
	if ctx.Err() != nil {
		return 0 // the checks were cut short and say nothing
	}
	now, next, open := e.now(), every(it.rec.Check), false
	e.mu.Lock()
	turned := false
	for i, t := range it.t {
		h := it.st.Health[t.IP]
		was := *h
		h.saw(ok[i], it.rec.Check, now)
		turned = turned || was.Known != h.Known || was.Up != h.Up
		open = open || !h.Known
		if h.doubt() {
			next = min(next, soon)
		}
	}
	it.last = now
	if it.st.Hold != "" && it.st.Health[it.st.Hold].Known && !it.st.Health[it.st.Hold].Up {
		it.st.Hold, turned = "", true
	}
	if turned {
		e.save()
	}
	e.mu.Unlock()
	if !open {
		e.settle(ctx, it)
	}
	return next
}

// settle compares the record with the verdicts and changes it.
func (e *Engine) settle(ctx context.Context, it *item) {
	now := e.now()
	e.mu.Lock()
	cur, known, hold := slices.Clone(it.st.Current), it.st.Known, it.st.Hold
	want, why := choose(it.rec, it.t, it.st.Health, cur, hold, it.st.Changed, now)
	e.mu.Unlock()
	if want == nil {
		e.fail(it, errDown, nil)
		return
	}
	main := e.provider(it.rec.Provider)
	if main == nil {
		e.fail(it, fmt.Errorf("there is no provider %q", it.rec.Provider), nil)
		return
	}
	moving := !known || !same(cur, want, it.rec.Mode == "spread")
	due := now.Sub(it.readAt) >= readEvery
	if !moving && !due {
		if e.now().After(it.retry) {
			e.fine(it)
		}
		return
	}
	if now.Before(it.retry) {
		return
	}
	// What is there really? Somebody, or another server, may have changed it.
	set := e.set(it, why, want)
	have, err := main.Read(ctx, set)
	readable := err == nil
	if readable {
		it.readAt = now
		seen := slices.DeleteFunc(slices.Clone(have), func(a Addr) bool { return !slices.Contains(set.Ours, a.IP) })
		e.mu.Lock()
		if known && !same(seen, cur, false) {
			e.note(Change{At: now, Name: it.rec.Name, Type: it.typ, From: ips(cur), To: ips(seen), Why: "changed elsewhere"})
		}
		if !known || !same(seen, cur, false) {
			it.st.Current, it.st.Known = seen, true
			cur, known = seen, true
			e.save()
		}
		want, why = choose(it.rec, it.t, it.st.Health, cur, hold, it.st.Changed, now)
		it.note = ""
		if l := slices.DeleteFunc(slices.Clone(have), func(a Addr) bool { return slices.Contains(set.Ours, a.IP) }); len(l) > 0 && len(have) > 1 {
			it.note = "the record also holds " + strings.Join(ips(l), ", ") + ", which is none of the targets; it stays"
		}
		moving = !same(cur, want, false)
		e.mu.Unlock()
	} else if errors.Is(err, ErrBlind) {
		it.readAt, err = now, nil
		if !moving {
			return
		}
	}
	if ctx.Err() != nil {
		return
	}
	// Two changes within the time that answers are kept help nobody, except when
	// the record sends users to a server that is down.
	gap := min(ttlOf(it.rec), time.Minute)
	e.mu.Lock()
	for _, a := range cur {
		if h := it.st.Health[a.IP]; h == nil || !h.Up {
			gap = min(gap, 5*time.Second)
		}
	}
	e.mu.Unlock()
	if moving && known && now.Sub(it.st.Changed) < gap {
		e.mu.Lock()
		it.waiting = want
		e.mu.Unlock()
		return
	}
	if len(cur) == 0 {
		why = "the first time"
	}
	set = e.set(it, why, want)
	by := it.rec.Provider
	if err == nil {
		err = main.Write(ctx, set, want)
	}
	if err != nil && !errors.Is(err, ErrPerson) && ctx.Err() == nil && it.rec.Backup != "" && known && moving {
		// only with a record that is known: a guess must not go round the world
		if b := e.provider(it.rec.Backup); b != nil {
			if berr := b.Write(ctx, set, want); berr == nil {
				e.log("dns: %s: %v; %s did it instead", it.rec.Name, err, it.rec.Backup)
				e.done(it, cur, want, why, it.rec.Backup)
				e.fail(it, err, nil)
				return
			} else {
				err = fmt.Errorf("%w; the second way %s: %w", err, it.rec.Backup, berr)
			}
		}
	}
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		e.fail(it, err, map[bool][]Addr{true: want}[moving])
		return
	}
	if moving {
		e.done(it, cur, want, why, by)
	} else if !same(cur, want, true) { // other weights
		e.mu.Lock()
		it.st.Current = want
		e.save()
		e.mu.Unlock()
	}
	e.fine(it)
}

func (e *Engine) provider(name string) Provider {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.prov[name]
}

func (e *Engine) set(it *item, why string, want []Addr) Set {
	e.mu.Lock()
	defer e.mu.Unlock()
	s := Set{Name: it.rec.Name, Zone: it.rec.Zone, Type: it.typ, TTL: it.rec.TTL, Proxied: it.rec.Proxied, Spread: it.rec.Mode == "spread",
		Ours: slices.Clone(it.st.Ours), Why: why}
	for _, t := range it.t {
		s.Ours = append(s.Ours, t.IP)
	}
	h := sha256.Sum256(fmt.Appendf(nil, "%s %s %d %v", it.rec.Key(), it.typ, it.st.Changed.UnixMilli(), want))
	s.ID = hex.EncodeToString(h[:16])
	return s
}

// done records a change that worked.
func (e *Engine) done(it *item, from, to []Addr, why, by string) {
	c := Change{At: e.now(), Name: it.rec.Name, Type: it.typ, From: ips(from), To: ips(to), Why: why, By: by}
	e.mu.Lock()
	s := it.st
	s.Current, s.Known, s.Changed = to, true, c.At
	s.Changes++
	for _, a := range to {
		if !slices.Contains(s.Ours, a.IP) {
			s.Ours = append(s.Ours, a.IP)
		}
	}
	it.by, it.person, it.waiting = by, nil, nil
	e.note(c)
	e.save()
	e.mu.Unlock()
	e.log("dns: %s %s: %s -> %s (%s, %s)", c.Name, c.Type, strings.Join(c.From, " "), strings.Join(c.To, " "), why, by)
	if e.tell != nil {
		e.tell(c)
	}
}

func (e *Engine) fine(it *item) {
	e.mu.Lock()
	defer e.mu.Unlock()
	it.fails, it.retry, it.err, it.told, it.waiting, it.person = 0, time.Time{}, "", false, nil, nil
}

// fail keeps the error for the panel and says when to try again. want is set when
// a change is due that could not be made.
func (e *Engine) fail(it *item, err error, want []Addr) {
	now := e.now()
	e.mu.Lock()
	msg := it.clean(e.plan, err)
	news := msg != it.err
	it.err, it.waiting = msg, want
	var a *apiError
	switch {
	case errors.Is(err, ErrPerson):
		if !same(it.person, want, true) {
			it.told = false
		}
		it.person, it.err, news = want, "", false
	case errors.Is(err, errDown):
		it.fails, it.retry = 0, time.Time{} // it is not the provider that fails
	default:
		errors.As(err, &a)
		it.fails++
		d := min(firstWait<<min(it.fails-1, 10), longWait)
		if want != nil && !(a != nil && a.auth()) {
			d = min(d, moveWait)
		}
		if a != nil {
			d = max(d, a.after)
		}
		it.retry = now.Add(d)
	}
	tell := want != nil && !it.told // once, not at every try
	c := Change{At: now, Name: it.rec.Name, Type: it.typ, From: ips(it.st.Current), To: ips(want), Why: "health", By: it.rec.Provider, Err: msg}
	if tell {
		it.told = true
		e.note(c)
		e.save()
	}
	e.mu.Unlock()
	if news {
		e.log("dns: %s %s: %s", it.rec.Name, it.typ, msg)
	}
	if tell && e.tell != nil {
		e.tell(c)
	}
}

// clean takes every token out of an error.
func (it *item) clean(p *config.DNSPlan, err error) string {
	s := err.Error()
	if p == nil {
		return config.Redact(s)
	}
	for _, x := range p.Providers {
		if x.Token != "" {
			s = strings.ReplaceAll(s, x.Token, "***")
		}
	}
	return config.Redact(s)
}

func (e *Engine) find(key, typ string) *item {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, it := range e.items {
		if it.rec.Key() == key && it.typ == typ {
			return it
		}
	}
	return nil
}

// Move points a record at the target that somebody chose, and keeps it there
// until it fails. An empty ip gives the choice back to the order of the list.
func (e *Engine) Move(key, typ, ip string) error {
	it := e.find(key, typ)
	if it == nil || it.rec.Off || it.rec.Asker != "" {
		return errors.New("there is no such record at work")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if ip != "" {
		if it.rec.Mode == "spread" {
			return errors.New("this record holds all healthy targets")
		}
		h := it.st.Health[ip]
		if h == nil {
			return fmt.Errorf("%s is not a target of this record", ip)
		}
		if !h.Up {
			return fmt.Errorf("%s is down", ip)
		}
	}
	it.st.Hold = ip
	e.save()
	select {
	case it.wake <- struct{}{}:
	default:
	}
	return nil
}

// Done is said by the person who changed a record of a manual provider.
func (e *Engine) Done(key, typ string) error {
	it := e.find(key, typ)
	if it == nil {
		return errors.New("there is no such record at work")
	}
	it.busy.Lock()
	defer it.busy.Unlock()
	e.mu.Lock()
	to, from := it.person, it.st.Current
	e.mu.Unlock()
	if to == nil {
		return errors.New("nothing is waiting to be done by hand")
	}
	e.done(it, from, to, "by hand", it.rec.Provider)
	e.fine(it)
	return nil
}

// Obey does what another server asked for, with the account of this one: only
// for a record that names that server, and only to targets that are listed here.
func (e *Engine) Obey(ctx context.Context, who string, o Order) error {
	it := (*item)(nil)
	e.mu.Lock()
	for _, x := range e.items {
		if x.rec.Name == o.Name && x.typ == o.Type && x.rec.Asker == who && !x.rec.Off {
			it = x
		}
	}
	e.mu.Unlock()
	if it == nil {
		return fmt.Errorf("server %s may not change %.100q here", who, o.Name)
	}
	if len(o.Addresses) == 0 {
		return errors.New("no address")
	}
	for _, a := range o.Addresses {
		if !slices.ContainsFunc(it.t, func(t config.DNSTarget) bool { return t.IP == a.IP }) {
			return fmt.Errorf("%.60q is not a target of this record here", a.IP)
		}
	}
	it.busy.Lock()
	defer it.busy.Unlock()
	e.mu.Lock()
	old, cur, known := o.At <= it.st.Asked, slices.Clone(it.st.Current), it.st.Known
	e.mu.Unlock()
	if old {
		return errors.New("a newer message was there already")
	}
	p := e.provider(it.rec.Provider)
	if p == nil {
		return fmt.Errorf("there is no provider %q", it.rec.Provider)
	}
	why := "asked by " + who
	s := e.set(it, why, o.Addresses)
	s.ID = o.ID
	err := p.Write(ctx, s, o.Addresses)
	if err != nil {
		e.fail(it, err, o.Addresses)
		e.mu.Lock()
		defer e.mu.Unlock()
		return errors.New(it.err)
	}
	e.mu.Lock()
	it.st.Asked, it.last = o.At, e.now()
	e.mu.Unlock()
	if !known || !same(cur, o.Addresses, true) {
		e.done(it, cur, o.Addresses, why, it.rec.Provider)
	} else {
		e.mu.Lock()
		e.save()
		e.mu.Unlock()
	}
	e.fine(it)
	return nil
}

// Try checks an account or webhook that need not be part of the plan.
func (e *Engine) Try(ctx context.Context, p config.DNSProvider, zone string) error {
	x, err := Open(p, e.clients)
	if err != nil {
		return err
	}
	if zone == "" && (p.Kind == "cloudflare" || p.Kind == "arvancloud") {
		return errors.New("a zone is needed to test the account")
	}
	return x.Check(ctx, zone)
}
