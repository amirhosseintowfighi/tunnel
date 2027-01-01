package carrier

// The carriers that run on an exit. They can be started and stopped one by one,
// so that a change of one does not cut the others.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"lane/internal/config"
	"lane/internal/realip"
)

// Ask answers a request of the entry that the carriers themselves do not know;
// via is the carrier it came through. known is false if nobody knows it.
type Ask func(via config.Carrier, pin, op string, in json.RawMessage) (out any, known bool, err error)

type Live struct {
	x    *exitServer
	logf Logf

	mu   sync.Mutex
	ctx  context.Context
	runs map[string]*liveRun
	over bool
}

type liveRun struct {
	cancel context.CancelFunc
	done   chan struct{}
	c      config.Carrier

	mu   sync.Mutex
	note string // why it does not run now
}

func (r *liveRun) say(s string) { r.mu.Lock(); r.note = s; r.mu.Unlock() }

// NewLive prepares the carriers of s. real, if not nil, answers the entry's
// requests to see the clients' own addresses; ask, if not nil, the others.
func NewLive(s config.Server, real *realip.Exit, ask Ask, logf Logf) *Live {
	bind := s.Bind
	if bind == "" {
		bind = "0.0.0.0"
	}
	x := &exitServer{s: s, bind: bind, real: real, ask: ask, shares: map[int]*dnsShare{}}
	if len(s.Clients) > 0 {
		x.entryIP, x.entryIP6 = s.Clients[0].PublicIP, s.Clients[0].PublicIP6
	}
	return &Live{x: x, logf: logf, runs: map[string]*liveRun{}}
}

// RunServer runs every carrier of the exit until ctx ends.
func RunServer(ctx context.Context, s config.Server, real *realip.Exit, logf Logf) error {
	return NewLive(s, real, nil, logf).Run(ctx)
}

// Run runs every carrier until ctx ends. A carrier that cannot start or fails
// (its port is taken, a download failed, ...) is retried on its own; the others
// keep running.
func (l *Live) Run(ctx context.Context) error {
	if len(l.x.s.Carriers) == 0 {
		return errors.New("the config has no carriers")
	}
	l.mu.Lock()
	l.ctx = ctx
	l.mu.Unlock()
	for _, sc := range l.x.s.Carriers {
		switch {
		case sc.Off:
		case !l.x.s.Approved.Allow(sc.Carrier):
			l.logf("[exit/%s] not started: %v", sc.Name, ErrNotApproved)
		default:
			l.Start(sc)
		}
	}
	<-ctx.Done()
	l.x.closeShares()
	l.mu.Lock()
	l.over = true
	runs := l.runs
	l.runs = map[string]*liveRun{}
	l.mu.Unlock()
	end := time.After(12 * time.Second)
	for _, r := range runs {
		select {
		case <-r.done:
		case <-end:
			return ctx.Err()
		}
	}
	return ctx.Err()
}

// Start runs a carrier, unless one of that name runs already.
func (l *Live) Start(sc config.ServerCarrier) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.ctx == nil || l.over || l.ctx.Err() != nil {
		return errors.New("the exit is stopping")
	}
	if l.runs[sc.Name] != nil {
		return fmt.Errorf("%s runs already", sc.Name)
	}
	ctx, cancel := context.WithCancel(l.ctx)
	r := &liveRun{cancel: cancel, done: make(chan struct{}), c: sc.Carrier}
	l.runs[sc.Name] = r
	l.relink()
	go func() {
		defer close(r.done)
		l.x.keep(ctx, sc, r.say, func(f string, a ...any) { l.logf("[exit/"+sc.Name+"] "+f, a...) })
	}()
	return nil
}

// Stop ends a carrier and waits until it is gone.
func (l *Live) Stop(name string) {
	l.mu.Lock()
	r := l.runs[name]
	l.mu.Unlock()
	if r == nil {
		return
	}
	r.cancel()
	select {
	case <-r.done:
	case <-time.After(12 * time.Second):
	}
	l.mu.Lock()
	if l.runs[name] == r {
		delete(l.runs, name)
		l.relink()
	}
	l.mu.Unlock()
}

// Note says why a carrier does not run now ("" = it does).
func (l *Live) Note(name string) string {
	l.mu.Lock()
	r := l.runs[name]
	l.mu.Unlock()
	if r == nil {
		return "it is not started"
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.note
}

// SetEntry tells the carriers that start from now on where the entry is.
func (l *Live) SetEntry(ip, ip6 string) {
	l.x.mu.Lock()
	defer l.x.mu.Unlock()
	l.x.entryIP, l.x.entryIP6 = ip, ip6
}

type exitServer struct {
	s    config.Server
	bind string
	real *realip.Exit
	ask  Ask

	mu                sync.Mutex
	entryIP, entryIP6 string
	shares            map[int]*dnsShare
	guards            sync.Mutex // of ports, and held while rules load
	ports             []int      // what links let through
}

func (x *exitServer) entry() (ip, ip6 string) {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.entryIP, x.entryIP6
}

// retryMin and retryMax bound the wait before a failed exit carrier is tried again.
var retryMin, retryMax = 5 * time.Second, time.Minute

// listenPatience is about how long a carrier waits for its port before it gives up.
const listenPatience = 4 * time.Second

// keep runs one carrier, starting it again whenever it fails, until ctx ends.
func (x *exitServer) keep(ctx context.Context, sc config.ServerCarrier, note func(string), lg Logf) {
	wait := retryMin
	last := ""
	for ctx.Err() == nil {
		var bg sync.WaitGroup
		actx, cancel := context.WithCancel(withBG(ctx, &bg))
		start := time.Now()
		// what stopped it last time counts until it has run longer than that took
		clear := time.AfterFunc(2*listenPatience, func() { note("") })
		err := x.run(actx, sc, lg)
		clear.Stop()
		cancel()
		waitFor(&bg, 10*time.Second)
		if ctx.Err() != nil {
			return
		}
		if time.Since(start) > 2*time.Minute {
			wait, last = retryMin, ""
		}
		msg := fmt.Sprint(err)
		note(msg)
		if msg != last { // say it once, not every minute
			last = msg
			lg("not running: %v; trying again until it works", err)
		}
		if sc.Reversed() { // the entry may be back any moment
			wait = min(retryMin, reachEvery)
		}
		sleepCtx(ctx, wait)
		wait = min(wait*2, retryMax)
	}
}
