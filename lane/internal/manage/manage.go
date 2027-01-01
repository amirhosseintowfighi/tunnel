// Package manage lets the entry change the carriers of an exit, over the signed
// requests inside the tunnel. The exit has to allow it once, on its own
// command line.
//
// A change is tried before it counts. The new carriers start next to the old
// ones and nothing is saved; the entry looks whether they work and confirms. If
// it does not, in time, everything is as before: an entry that lost its way in
// cannot do anything about it, so the exit must. After a crash of the exit the
// saved config is the old one, too.
package manage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand/v2"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
)

// Limits of the time an entry has to confirm.
const (
	DefaultSecs = 45
	minSecs     = 20
	maxSecs     = 300
	keepHistory = 5
	maxCarriers = 40
)

// Change is what the entry asks for.
type Change struct {
	Version string `json:"version"` // of the list it is based on
	Kind    string `json:"kind"`    // add | replace | remove | off | on | back
	Name    string `json:"name,omitempty"`
	New     *New   `json:"new,omitempty"`
	Back    string `json:"back,omitempty"` // an entry of the history
	Secs    int    `json:"secs,omitempty"`
}

// New describes the carrier of add and replace.
type New struct {
	carrier.Spec
	EntryIP  string `json:"entry_ip,omitempty"` // the entry's public addresses, if the exit does not have them
	EntryIP6 string `json:"entry_ip6,omitempty"`
	Accept   string `json:"accept,omitempty"` // the risk that the administrator accepted
}

// Prepared is the answer: what runs on trial and what goes.
type Prepared struct {
	ID    string           `json:"id"`
	Secs  int              `json:"secs"`
	Start []config.Carrier `json:"start"`
	Hold  []string         `json:"hold"` // stopped now
	Gone  []string         `json:"gone"` // not in the list after the confirmation, or off
	After []config.Carrier `json:"after"`
	// Version of the list after the confirmation.
	Version string `json:"version"`
}

// Item is a carrier in the list.
type Item struct {
	config.Carrier
	Note     string `json:"note,omitempty"` // why it does not run
	Approved bool   `json:"approved"`
}

// Offer is a kind of carrier that this exit can add.
type Offer struct {
	Name string `json:"name"`
	Why  string `json:"why,omitempty"` // it cannot run here
	// Reverse: this exit can also open its connections itself. One that does not
	// say so is older and would make an ordinary carrier of it.
	Reverse bool `json:"reverse,omitempty"`
	// Transports that it knows besides the usual one. An older exit says none.
	Transports []string `json:"transports,omitempty"`
}

// Past is a line of the history.
type Past struct {
	ID    string   `json:"id"`
	At    int64    `json:"at"`
	By    string   `json:"by"`
	What  string   `json:"what"`
	Names []string `json:"names"` // the carriers before it
}

// List is what the exit says about itself.
type List struct {
	On       bool     `json:"on"` // the exit allows changes
	Version  string   `json:"version,omitempty"`
	Carriers []Item   `json:"carriers,omitempty"`
	Offers   []Offer  `json:"offers,omitempty"`
	History  []Past   `json:"history,omitempty"`
	Pending  string   `json:"pending,omitempty"` // a change on trial
	Last     *Outcome `json:"last,omitempty"`
	EntryIP  bool     `json:"entry_ip,omitempty"` // it knows the entry's public address
	EntryIP6 bool     `json:"entry_ip6,omitempty"`
}

// Outcome is how the last change ended.
type Outcome struct {
	ID   string `json:"id"`
	OK   bool   `json:"ok"`
	Why  string `json:"why,omitempty"`
	What string `json:"what"`
}

// Runner starts and stops carriers; *carrier.Live is one.
type Runner interface {
	Start(config.ServerCarrier) error
	Stop(name string)
	Note(name string) string
	SetEntry(ip, ip6 string)
}

// Agent does what the entry asks for, one change at a time.
type Agent struct {
	Logf      func(string, ...any)
	Load      func() (*config.File, error)
	Save      func(*config.File) error
	Preflight func(proto, wire string) error

	mu     sync.Mutex
	s      *config.Server
	run    Runner
	told   func([]config.ServerCarrier) // hears which carriers are there after each step
	tx     *tx
	last   *Outcome
	offers []Offer
	offAt  time.Time
	probes probes

	after func(time.Duration, func()) func() bool // time.AfterFunc
	pause time.Duration                           // so that an answer gets away before its carrier goes
	prev  chan struct{}                           // the last step, see then
}

// then starts and stops carriers after the answer is on its way, one step after
// the other. Called with mu held.
func (a *Agent) then(f func(Runner)) {
	prev, done, run, pause := a.prev, make(chan struct{}), a.run, a.pause
	a.prev = done
	go func() {
		defer close(done)
		if prev != nil {
			<-prev
		}
		time.Sleep(pause)
		f(run)
	}()
}

// running reports the carriers after a step. A step that ends after Detach has
// nothing to say about the run that came next.
func (a *Agent) running(run Runner, l []config.ServerCarrier) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.told != nil && a.run == run {
		a.told(l)
	}
}

type tx struct {
	id, what, by, base string
	target             []config.ServerCarrier
	approved           config.Approvals
	ip, ip6            string
	start              []config.ServerCarrier
	hold, gone         []string
	stop               func() bool
}

func NewAgent(path string, logf func(string, ...any)) *Agent {
	return &Agent{Logf: logf, Load: func() (*config.File, error) { return config.Load(path) },
		Save: func(f *config.File) error { return f.Save(path) }, Preflight: carrier.Preflight,
		after: func(d time.Duration, f func()) func() bool { return time.AfterFunc(d, f).Stop }, pause: time.Second}
}

// Attach gives the agent the carriers of a run of the exit. told, if set, hears
// which carriers are there after each step.
func (a *Agent) Attach(s *config.Server, r Runner, told func([]config.ServerCarrier)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := *s
	a.s, a.run, a.told = &c, r, told
}

// Detach forgets them; a change on trial is over, as nothing of it was saved.
func (a *Agent) Detach() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.tx != nil {
		a.tx.stop()
		a.last = &Outcome{ID: a.tx.id, What: a.tx.what, Why: "the exit was restarted"}
	}
	a.s, a.run, a.told, a.tx = nil, nil, nil, nil
	a.probes.closeAll()
}

// Version names a list of carriers.
func Version(l []config.ServerCarrier) string {
	b, _ := json.Marshal(l)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:8])
}

var errOff = errors.New("this exit does not allow changes from the entry; run there: sudo fastlane manage on")

// Handle answers the requests that begin with "carriers.".
func (a *Agent) Handle(via config.Carrier, pin, op string, in json.RawMessage) (any, bool, error) {
	cmd, ok := strings.CutPrefix(op, "carriers.")
	if !ok {
		return nil, false, nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.s == nil {
		return nil, true, errors.New("the exit is starting; try again")
	}
	if !a.s.Manage {
		if cmd == "list" {
			return List{}, true, nil
		}
		return nil, true, errOff
	}
	// The answers hold keys, and nobody on the way may change a request's answer.
	if via.Risk() == config.RiskPlain || via.IsLink() {
		return nil, true, fmt.Errorf("%s is not encrypted; this needs another tunnel", via.Name)
	}
	parse := func(v any) error {
		if json.Unmarshal(in, v) != nil {
			return errors.New("bad request")
		}
		return nil
	}
	switch cmd {
	case "list":
		return a.list(), true, nil
	case "prepare":
		var c Change
		if err := parse(&c); err != nil {
			return nil, true, err
		}
		p, err := a.prepare(c, via, a.who(pin))
		return p, true, err
	case "confirm", "undo":
		var q struct {
			ID string `json:"id"`
		}
		if err := parse(&q); err != nil {
			return nil, true, err
		}
		if cmd == "undo" {
			return a.outcome(q.ID, a.undo(q.ID, "taken back from the entry")), true, nil
		}
		err := a.confirm(q.ID)
		return a.last, true, err
	case "probe":
		var q ProbeRequest
		if err := parse(&q); err != nil {
			return nil, true, err
		}
		r, err := a.probe(q)
		return r, true, err
	}
	return nil, false, nil
}

func (a *Agent) outcome(id string, err error) Outcome {
	if a.last != nil && a.last.ID == id {
		return *a.last
	}
	return Outcome{ID: id, Why: fmt.Sprint(err)}
}

func (a *Agent) who(pin string) string {
	for _, c := range a.s.Clients {
		if c.CertPin == pin {
			return c.Name
		}
	}
	return "?"
}

func (a *Agent) list() List {
	l := List{On: true, Version: Version(a.s.Carriers), Last: a.last, Offers: a.offered()}
	for _, c := range a.s.Carriers {
		it := Item{Carrier: c.Carrier, Approved: a.s.Approved.Allow(c.Carrier)}
		switch {
		case c.Off:
		case !it.Approved:
			it.Note = carrier.ErrNotApproved.Error()
		default:
			it.Note = config.Redact(a.run.Note(c.Name))
		}
		l.Carriers = append(l.Carriers, it)
	}
	for i := len(a.s.History) - 1; i >= 0; i-- {
		h := a.s.History[i]
		l.History = append(l.History, Past{ID: h.ID, At: h.At, By: h.By, What: h.What, Names: names(h.Carriers)})
	}
	if a.tx != nil {
		l.Pending = a.tx.what
		for _, c := range a.tx.start {
			l.Carriers = append(l.Carriers, Item{Carrier: c.Carrier, Approved: true, Note: config.Redact(a.run.Note(c.Name))})
		}
	}
	if len(a.s.Clients) > 0 {
		l.EntryIP, l.EntryIP6 = a.s.Clients[0].PublicIP != "", a.s.Clients[0].PublicIP6 != ""
	}
	return l
}

// offered looks which carriers this server can run; that may load kernel
// modules, so it is not done for every question.
func (a *Agent) offered() []Offer {
	if time.Since(a.offAt) < 10*time.Minute {
		return a.offers
	}
	a.offers, a.offAt = nil, time.Now()
	for _, t := range config.Catalog {
		o := Offer{Name: t.Name, Reverse: config.CanReverse(t.Proto)}
		if l := config.TransportNames(t.Proto); len(l) > 1 {
			o.Transports = l[1:]
		}
		if err := a.Preflight(t.Proto, t.Wire); err != nil {
			o.Why = err.Error()
		}
		a.offers = append(a.offers, o)
	}
	return a.offers
}

func names(l []config.ServerCarrier) (out []string) {
	for _, c := range l {
		if !c.Off {
			out = append(out, c.Name)
		}
	}
	return out
}

func find(l []config.ServerCarrier, name string) int {
	return slices.IndexFunc(l, func(c config.ServerCarrier) bool { return c.Name == name })
}

// plan makes the list of carriers that a change leads to.
func (a *Agent) plan(c Change, t *tx) error {
	t.target, t.approved = slices.Clone(a.s.Carriers), a.s.Approved
	if len(a.s.Clients) > 0 {
		t.ip, t.ip6 = a.s.Clients[0].PublicIP, a.s.Clients[0].PublicIP6
	}
	at := find(t.target, c.Name)
	if c.Kind != "add" && c.Kind != "back" && at < 0 {
		return fmt.Errorf("the exit has no carrier %.40q", c.Name)
	}
	switch c.Kind {
	case "add", "replace":
		if c.New == nil {
			return errors.New("bad request")
		}
		n, err := a.make(*c.New, t)
		if err != nil {
			return err
		}
		t.what = "add " + n.Name
		if c.Kind == "replace" {
			t.what = "replace " + c.Name + " with " + n.Name
			t.approved = t.approved.Set(t.target[at].Carrier, false, "")
			t.target[at] = n
		} else {
			t.target = append(t.target, n)
		}
		if n.Risk() != "" {
			t.approved = t.approved.Set(n.Carrier, true, "entry:"+t.by)
		}
	case "remove":
		t.what = "remove " + c.Name
		t.approved = t.approved.Set(t.target[at].Carrier, false, "")
		t.target = slices.Delete(t.target, at, at+1)
	case "off", "on":
		off := c.Kind == "off"
		if t.target[at].Off == off {
			return errors.New(c.Name + " is " + c.Kind + " already")
		}
		if !off && !t.approved.Allow(t.target[at].Carrier) {
			return errors.New(c.Name + ": " + carrier.ErrNotApproved.Error())
		}
		t.target[at].Off = off
		t.what = "turn " + c.Kind + " " + c.Name
	case "back":
		i := slices.IndexFunc(a.s.History, func(h config.CarrierSet) bool { return h.ID == c.Back })
		if i < 0 {
			return errors.New("that is not in the history any more")
		}
		t.target, t.approved = slices.Clone(a.s.History[i].Carriers), a.s.History[i].Approved
		t.what = "back to before: " + a.s.History[i].What
	default:
		return errors.New("bad request")
	}
	if len(t.target) > maxCarriers {
		return errors.New("too many carriers")
	}
	return nil
}

// make creates the carrier that n describes.
func (a *Agent) make(n New, t *tx) (config.ServerCarrier, error) {
	var c config.ServerCarrier
	if err := carrier.CheckSpec(n.Spec); err != nil {
		return c, err
	}
	tp, _ := carrier.Template(n.Template)
	if err := a.Preflight(tp.Proto, tp.Wire); err != nil {
		return c, fmt.Errorf("%s cannot run on the exit: %w", tp.Name, err)
	}
	c.Carrier = config.Carrier{Name: tp.Name, Short: tp.Short, Proto: tp.Proto, Wire: tp.Wire, Port: carrier.DefaultPort(tp, n.Transport), Direction: n.Direction, Transport: n.Transport}
	// The old carriers keep their places while the new one is on trial, and what
	// the history holds should fit in again.
	all := slices.Clone(a.s.Carriers)
	for i := 2; find(all, c.Name) >= 0; i++ {
		c.Name = fmt.Sprintf("%s-%d", tp.Name, i)
	}
	past := slices.Clone(all)
	for _, h := range a.s.History {
		past = append(past, h.Carriers...)
	}
	slot := -1
	for _, l := range [][]config.ServerCarrier{past, all} {
		for i := range 64 {
			if sub := carrier.SubnetFor(a.s.Index, i); slot < 0 && !slices.ContainsFunc(l, func(o config.ServerCarrier) bool { return o.Subnet == sub }) {
				slot = i
			}
		}
	}
	if slot < 0 {
		return c, errors.New("no tunnel address is free")
	}
	c.Subnet = carrier.SubnetFor(a.s.Index, slot)
	if slices.ContainsFunc(past, func(o config.ServerCarrier) bool { return o.Short == c.Short }) {
		c.Short = fmt.Sprintf("c%d", slot)
	}
	if tp.Wire == "icmp" {
		c.ICMPID = uint16(0x5200 + slot)
	}
	if n.Port != 0 {
		c.Port = n.Port
	} else if c.Reversed() { // the entry knows its free ports and should say one
		c.Port = mrand.IntN(40000) + 20000
	} else if tp.Port != 0 && tp.Wire != "dns" {
		free := func(p int) bool {
			c.Port = p
			return !slices.ContainsFunc(all, func(o config.ServerCarrier) bool { return overlap(o.Carrier, c.Carrier) })
		}
		for _, p := range append([]int{c.Port, 8443, 2053, 2083, 2087, 2096}, mrand.IntN(40000)+20000, mrand.IntN(40000)+20000) {
			if (!tp.RandomPort || p >= 20000) && free(p) {
				break
			}
		}
	}
	if (tp.NeedsEntryIP || c.Reversed()) && t.ip == "" || c.Reversed() && n.EntryIP != "" {
		if ip, err := netip.ParseAddr(n.EntryIP); err != nil || !ip.Is4() || !ip.IsGlobalUnicast() {
			return c, errors.New(tp.Name + " needs the public IPv4 of the entry")
		}
		t.ip = n.EntryIP
	}
	if tp.NeedsV6 && t.ip6 == "" {
		if ip, err := netip.ParseAddr(n.EntryIP6); err != nil || !ip.Is6() || ip.Is4In6() || !ip.IsGlobalUnicast() || ip.Zone() != "" {
			return c, errors.New(tp.Name + " needs the public IPv6 of the entry")
		}
		t.ip6 = n.EntryIP6
	}
	if err := carrier.Make(&c, n.Spec, a.s.Host, a.s.Index); err != nil {
		return c, err
	}
	if r := c.Risk(); r != "" && n.Accept != r {
		return c, errors.New("the warning about " + tp.Name + " has to be accepted")
	}
	return c, c.Check()
}

func overlap(a, b config.Carrier) bool {
	if a.Subnet == b.Subnet || a.Short == b.Short {
		return true
	}
	h := carrier.Holds(b)
	return slices.ContainsFunc(carrier.Holds(a), func(x string) bool { return slices.Contains(h, x) })
}

// check refuses a list that cannot work or would lock the entry out.
func (a *Agent) check(t *tx) error {
	e := config.Exit{Host: a.s.Host, Index: a.s.Index}
	control := false
	for i, c := range t.target {
		e.Carriers = append(e.Carriers, c.Carrier)
		if c.Off || !t.approved.Allow(c.Carrier) {
			continue
		}
		control = control || c.Risk() != config.RiskPlain && !c.IsLink()
		for _, o := range t.target[:i] {
			if !o.Off && overlap(o.Carrier, c.Carrier) {
				return fmt.Errorf("%s and %s cannot run at the same time: choose another port, or replace %s", c.Name, o.Name, o.Name)
			}
		}
	}
	if !control {
		return errors.New("one encrypted tunnel has to stay: without it nothing could be changed any more")
	}
	return e.CheckInvite()
}

func (a *Agent) prepare(c Change, via config.Carrier, by string) (Prepared, error) {
	if a.tx != nil {
		return Prepared{}, errors.New("another change is on trial: " + a.tx.what)
	}
	if c.Version != Version(a.s.Carriers) {
		return Prepared{}, errors.New("the carriers of the exit changed meanwhile; load the list again")
	}
	id := make([]byte, 6)
	for i := range id {
		id[i] = byte(mrand.IntN(256))
	}
	t := &tx{id: hex.EncodeToString(id), by: by, base: c.Version}
	if err := a.plan(c, t); err != nil {
		return Prepared{}, err
	}
	if err := a.check(t); err != nil {
		return Prepared{}, err
	}
	runs := func(l []config.ServerCarrier, ap config.Approvals, c config.ServerCarrier) bool {
		i := find(l, c.Name)
		return i >= 0 && !l[i].Off && ap.Allow(l[i].Carrier) && Version(l[i:i+1]) == Version([]config.ServerCarrier{c})
	}
	for _, n := range t.target {
		if !n.Off && t.approved.Allow(n.Carrier) && !runs(a.s.Carriers, a.s.Approved, n) {
			t.start = append(t.start, n)
		}
	}
	for _, o := range a.s.Carriers {
		if o.Off || !a.s.Approved.Allow(o.Carrier) || runs(t.target, t.approved, o) {
			continue
		}
		t.gone = append(t.gone, o.Name)
		// With nothing new to try, the trial is whether it goes without this one.
		if len(t.start) == 0 || slices.ContainsFunc(t.start, func(n config.ServerCarrier) bool { return n.Name == o.Name || overlap(n.Carrier, o.Carrier) }) {
			t.hold = append(t.hold, o.Name)
		}
	}
	if len(t.start) > 0 && len(t.hold) == len(names(a.s.Carriers)) {
		return Prepared{}, errors.New("no tunnel would be left during the trial: choose another port, so that the old one can stay until the new one works")
	}
	if slices.Contains(t.hold, via.Name) {
		return Prepared{}, errors.New("ask through another tunnel than " + via.Name)
	}
	secs := c.Secs
	if secs == 0 {
		secs = DefaultSecs
	}
	secs = min(max(secs, minSecs), maxSecs)
	a.tx = t
	t.stop = a.after(time.Duration(secs)*time.Second, func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.tx == t {
			a.undo(t.id, fmt.Sprintf("not confirmed within %d seconds", secs))
		}
	})
	a.Logf("[manage] on trial for %d s, by %s: %s", secs, by, t.what)
	all := append(slices.Clone(a.s.Carriers), t.start...)
	a.then(func(run Runner) {
		run.SetEntry(t.ip, t.ip6)
		a.running(run, all)
		stopAll(run, t.hold)
		for _, n := range t.start {
			run.Start(n)
		}
	})
	p := Prepared{ID: t.id, Secs: secs, Hold: t.hold, Gone: t.gone, Version: Version(t.target)}
	for _, n := range t.start {
		p.Start = append(p.Start, n.Carrier)
	}
	for _, n := range t.target {
		p.After = append(p.After, n.Carrier)
	}
	return p, nil
}

func stopAll(r Runner, l []string) {
	var wg sync.WaitGroup
	for _, n := range l {
		wg.Add(1)
		go func() { defer wg.Done(); r.Stop(n) }()
	}
	wg.Wait()
}

// confirm keeps the change that is on trial.
func (a *Agent) confirm(id string) error {
	if a.last != nil && a.last.ID == id { // the answer to the first one got lost
		if a.last.OK {
			return nil
		}
		return errors.New("it was taken back: " + a.last.Why)
	}
	t := a.tx
	if t == nil || t.id != id {
		return errors.New("no such change is on trial")
	}
	if err := a.store(t); err != nil {
		a.undo(id, "it could not be saved")
		return fmt.Errorf("the exit could not save it: %w", err)
	}
	t.stop()
	a.tx = nil
	a.last = &Outcome{ID: id, OK: true, What: t.what}
	a.Logf("[manage] confirmed by %s: %s", t.by, t.what)
	a.then(func(run Runner) {
		stopAll(run, t.gone)
		a.running(run, t.target)
	})
	return nil
}

func (a *Agent) store(t *tx) error {
	f, err := a.Load()
	if err != nil {
		return err
	}
	if f.Server == nil || Version(f.Server.Carriers) != t.base {
		return errors.New("its config was changed meanwhile")
	}
	s := f.Server
	if len(s.Clients) > 0 {
		s.Clients[0].PublicIP, s.Clients[0].PublicIP6 = t.ip, t.ip6
	}
	s.History = append(s.History, config.CarrierSet{ID: t.id, At: time.Now().Unix(), By: t.by, What: t.what, Carriers: s.Carriers, Approved: s.Approved})
	if n := len(s.History); n > keepHistory {
		s.History = s.History[n-keepHistory:]
	}
	s.Carriers, s.Approved = t.target, t.approved
	if err := a.Save(f); err != nil {
		return err
	}
	a.s.Carriers, a.s.Approved, a.s.History, a.s.Clients = s.Carriers, s.Approved, s.History, s.Clients
	return nil
}

// undo puts everything back as it was before the change on trial.
func (a *Agent) undo(id, why string) error {
	t := a.tx
	if t == nil || t.id != id {
		return errors.New("no such change is on trial")
	}
	t.stop()
	a.tx = nil
	a.last = &Outcome{ID: id, Why: why, What: t.what}
	a.Logf("[manage] taken back: %s (%s)", t.what, why)
	old, ip, ip6 := a.s.Carriers, "", ""
	if len(a.s.Clients) > 0 {
		ip, ip6 = a.s.Clients[0].PublicIP, a.s.Clients[0].PublicIP6
	}
	a.then(func(run Runner) {
		stopAll(run, names(t.start))
		run.SetEntry(ip, ip6)
		for _, n := range t.hold {
			run.Start(old[find(old, n)])
		}
		a.running(run, old)
	})
	return nil
}
