package carrier

// Engines over links: between the engine (frp, backhaul, xray) and the exit
// stands a relay on loopback. It takes each connection through the link or to
// the public address, so the engine keeps its configuration whatever the path.

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"lane/internal/config"
)

// judge decides which path an engine with the automatic choice takes. It leaves
// a link that fails soon and comes back slowly, and after each time the link
// did not last it waits longer.
type judge struct {
	onLink    bool
	bad, good int
	since     time.Time
	rest      time.Duration
}

const (
	wayBad     = 3 // checks in a row that fail before the link is left
	wayGood    = 5 // checks in a row that work before it is taken again
	wayRest    = 30 * time.Second
	wayRestMax = 10 * time.Minute
	waySteady  = 10 * time.Minute // a link that lasted this long is trusted again
)

// first is the choice before anything is known.
func (j *judge) first(now time.Time, ok bool) { j.onLink, j.since, j.rest = ok, now, wayRest }

// step takes the result of a check and tells whether the path changes. public
// looks whether the exit answers at its public address.
func (j *judge) step(now time.Time, ok bool, public func() bool) bool {
	age := now.Sub(j.since)
	if ok {
		j.good, j.bad = j.good+1, 0
	} else {
		j.good, j.bad = 0, j.bad+1
	}
	switch {
	case j.onLink && ok:
		if age >= waySteady {
			j.rest = wayRest
		}
		return false
	case j.onLink:
		// Going where nothing answers either would only cost the connections
		// that are left.
		if j.bad < wayBad || !public() {
			return false
		}
		if age < waySteady {
			j.rest = min(2*j.rest, wayRestMax)
		}
	case j.good >= wayGood && age >= j.rest:
	case j.good >= 2 && !public(): // nothing to lose
	default:
		return false
	}
	j.onLink, j.since, j.good, j.bad = !j.onLink, now, 0, 0
	return true
}

// relay is the local end of an engine's connections.
type relay struct {
	public string // the exit's address
	port   int
	lg     Logf

	// replaced in tests
	check func(ctx context.Context, local, peer string, port int, full bool) error
	dial  func(ctx context.Context, local, to string) (net.Conn, error)
	every time.Duration

	kick chan struct{} // the setting changed

	mu      sync.Mutex
	set     config.Way
	link    *config.Carrier // nil = there is none now
	known   bool            // onLink means something
	ready   chan struct{}   // closed when known
	onLink  bool
	why     string              // the link does not work
	conns   map[net.Conn]string // and the subnet of the link they use, "" = none
	stopped bool
}

func dialFrom(ctx context.Context, local, to string, wait time.Duration) (net.Conn, error) {
	d := net.Dialer{Timeout: wait}
	if local != "" {
		// Without the link this address is not there, and the connection fails
		// instead of leaving by another way.
		d.LocalAddr = &net.TCPAddr{IP: net.ParseIP(local)}
	}
	return d.DialContext(ctx, "tcp", to)
}

func newRelay(host string, port int, lg Logf) *relay {
	return &relay{public: host, port: port, lg: lg, check: linkUp, every: 3 * time.Second, kick: make(chan struct{}, 1),
		ready: make(chan struct{}), conns: map[net.Conn]string{},
		dial: func(ctx context.Context, local, to string) (net.Conn, error) {
			return dialFrom(ctx, local, to, 10*time.Second)
		}}
}

// use changes the setting. The same one again changes nothing.
func (r *relay) use(w config.Way, link *config.Carrier) {
	r.mu.Lock()
	same := r.set == w && (r.link == nil) == (link == nil) && (link == nil || r.link.Subnet == link.Subnet)
	r.set, r.link = w, link
	r.mu.Unlock()
	if !same {
		select {
		case r.kick <- struct{}{}:
		default:
		}
	}
}

// now says which path new connections take, "" while that is not known, and why
// it is not the link.
func (r *relay) now() (path, why string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case !r.known:
		return "", ""
	case r.onLink:
		return config.WayLink, r.why
	}
	return config.WayPublic, r.why
}

// move takes the other path. The connections on the old one are closed: the
// engine opens new ones at once, and waiting for a dead link takes minutes.
func (r *relay) move(onLink bool, why string) {
	r.mu.Lock()
	first := !r.known
	change := first || r.onLink != onLink
	r.onLink, r.known = onLink, true
	if first {
		close(r.ready)
	}
	var old []net.Conn
	on := r.on()
	for c, l := range r.conns {
		if l != on {
			old = append(old, c)
		}
	}
	over := r.set.Over
	r.mu.Unlock()
	for _, c := range old {
		c.Close()
	}
	if change {
		to := "its public address"
		if onLink {
			to = "the link " + over
		}
		r.lg("the connections to the exit go through %s%s", to, why)
	}
}

// on is the subnet of the link that new connections use, "" without one.
// Called with mu held.
func (r *relay) on() string {
	if r.onLink && r.link != nil {
		return r.link.Subnet
	}
	return ""
}

func (r *relay) ends() (local, peer string, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.link == nil {
		return "", "", fmt.Errorf("there is no link %s", r.set.Over)
	}
	peer, local, err = Addrs(r.link.Subnet)
	return local, peer, err
}

func (r *relay) blame(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.why = ""; err != nil {
		r.why = err.Error()
	}
}

// watch keeps the path right until ctx ends.
func (r *relay) watch(ctx context.Context) {
	var j judge
	known := false
	for n := 0; ctx.Err() == nil; n++ {
		r.mu.Lock()
		path := r.set.Path
		r.mu.Unlock()
		if path != config.WayAuto { // nobody decides but the administrator
			r.blame(nil)
			r.move(path == config.WayLink, " (fixed)")
			known = false
			select {
			case <-ctx.Done():
			case <-r.kick:
			}
			n = -1
			continue
		}
		local, peer, err := r.ends()
		if err == nil {
			err = r.check(ctx, local, peer, r.port, !j.onLink || !known || n%10 == 0)
		}
		if ctx.Err() != nil {
			return
		}
		r.blame(err)
		now := time.Now()
		public := func() bool {
			c, err := r.dial(ctx, "", at(r.public, r.port))
			if err == nil {
				c.Close()
			}
			return err == nil
		}
		switch {
		case !known:
			// links come up at the same time: give this one a moment
			if err == nil || n >= 3 {
				known = true
				j.first(now, err == nil)
				r.move(j.onLink, reason(err))
			}
		case j.step(now, err == nil, public):
			r.move(j.onLink, reason(err))
		}
		wait := r.every
		if err != nil && (j.onLink || !known) {
			wait /= 3
		}
		select {
		case <-ctx.Done():
		case <-r.kick:
			known, n = false, -1
		case <-time.After(wait):
		}
	}
}

func reason(err error) string {
	if err == nil {
		return ""
	}
	return ": the link does not work (" + err.Error() + ")"
}

// serve relays the connections of l until ctx ends.
func (r *relay) serve(ctx context.Context, l net.Listener) {
	stop := context.AfterFunc(ctx, func() { l.Close() })
	defer stop()
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		spawn(ctx, func() { r.carry(ctx, c) })
	}
}

func (r *relay) carry(ctx context.Context, c net.Conn) {
	defer c.Close()
	select {
	case <-r.ready:
	case <-ctx.Done():
		return
	}
	r.mu.Lock()
	onLink, on := r.onLink, r.on()
	r.mu.Unlock()
	local, to := "", r.public
	if onLink {
		var err error
		if local, to, err = r.ends(); err != nil {
			return
		}
	}
	out, err := r.dial(ctx, local, at(to, r.port))
	if err != nil {
		if onLink {
			r.blame(err)
		}
		return
	}
	r.mu.Lock()
	if onLink {
		r.why = ""
	}
	if r.on() != on || r.onLink != onLink { // it moved meanwhile
		r.mu.Unlock()
		out.Close()
		return
	}
	r.conns[out] = on
	r.mu.Unlock()
	splice(ctx, c, out)
	r.mu.Lock()
	delete(r.conns, out)
	r.mu.Unlock()
}

// target is where an engine connects to.
type target struct {
	host string
	port int
}

// startWay puts a relay before an engine that has a way, and returns where the
// engine connects to.
func startWay(ctx context.Context, e config.Exit, c config.Carrier, h *Handle, lg Logf) (target, error) {
	w, ok := e.Ways[c.Name]
	if !ok {
		return target{e.Host, c.Port}, nil
	}
	if err := c.CanRide(); err != nil {
		return target{}, err
	}
	_, local, err := pipeAddrs(c.Subnet)
	if err != nil {
		return target{}, err
	}
	l, err := net.Listen("tcp", at(local, pipeWayPort))
	if err != nil {
		return target{}, err
	}
	r := newRelay(e.Host, c.Port, lg)
	r.use(w, LinkOf(e.Carriers, w))
	h.way.Store(r)
	spawn(ctx, func() { r.watch(ctx) })
	spawn(ctx, func() { r.serve(ctx, l) })
	return target{local, pipeWayPort}, nil
}

// LinkOf finds the link of a way, nil if it is not there.
func LinkOf(l []config.Carrier, w config.Way) *config.Carrier {
	for _, c := range l {
		if c.Name == w.Over && c.IsLink() && !c.Off {
			return &c
		}
	}
	return nil
}

// SetWay changes the path of a running engine. It reports false if the engine
// has no relay and has to be started again for that.
func (h *Handle) SetWay(w config.Way, link *config.Carrier) bool {
	r := h.way.Load()
	if r == nil {
		return false
	}
	r.use(w, link)
	return true
}

// Way says which path the connections take now ("" = the engine has no choice)
// and why it is not the link.
func (h *Handle) Way() (path, why string) {
	if r := h.way.Load(); r != nil {
		return r.now()
	}
	return "", ""
}
