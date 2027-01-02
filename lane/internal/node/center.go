package node

import (
	"context"
	"crypto/hmac"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"lane/internal/config"
	"lane/internal/fleet"
)

const (
	maxNodes  = 100
	maxQueue  = 20 // commands that wait for one server
	maxBody   = 12 << 20
	OfflineIn = 90 * time.Second // without a word from it
	keepTasks = 60
)

// Task is a command and what became of it.
type Task struct {
	ID      string `json:"id"`
	Node    string `json:"node"`
	Op      string `json:"op"`
	By      string `json:"by"`
	State   string `json:"state"` // queued | running | done | failed
	Log     string `json:"log"`
	Error   string `json:"error,omitempty"`
	Started int64  `json:"started"`
	Ended   int64  `json:"ended,omitempty"`

	cmd  Command
	sent bool // the server has it
	till time.Time
	out  json.RawMessage
	end  chan struct{}
}

// Live is what is known about a server now. It is not saved.
type Live struct {
	Online bool   `json:"online"`
	Seen   int64  `json:"seen"`
	IP     string `json:"ip,omitempty"`
	Hello  Hello  `json:"hello"`

	wake chan struct{}
	span time.Time // the minute that calls are counted in
	n    int
}

// often says whether a server may ask once more: it does so some times a minute,
// and a broken one must not keep the panel busy.
func (c *Center) often(name string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	l := c.node(name)
	if now := time.Now(); now.Sub(l.span) > time.Minute {
		l.span, l.n = now, 0
	}
	l.n++
	return l.n <= 240
}

// Center is the side of the panel. Get and Edit are its place in the config.
type Center struct {
	Get  func() *config.NodeCenter
	Edit func(func(*config.NodeCenter) error) error
	Logf func(string, ...any)
	// Guard is told of a wrong secret and says whether an address may try (the
	// lock that the login has).
	Guard func(ip string, failed bool) bool
	// File hands out a file of a release, for a server that cannot download it.
	File func(ctx context.Context, version, arch, name string) (path string, err error)
	// Ended is told of each command that ended.
	Ended func(Task)

	mu    sync.Mutex
	live  map[string]*Live
	tasks []*Task
}

func (c *Center) node(name string) *Live { // with mu
	if c.live == nil {
		c.live = map[string]*Live{}
	}
	l := c.live[name]
	if l == nil {
		l = &Live{wake: make(chan struct{}, 1)}
		c.live[name] = l
	}
	return l
}

func kick(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}

// ---- joining ------------------------------------------------------------------------

// ensure makes the center's identity the first time.
func ensure(n *config.NodeCenter) error {
	if n.CertPEM != "" {
		return nil
	}
	sni := NewName()
	crt, key, err := NewCert(sni)
	if err != nil {
		return err
	}
	n.SNI, n.CertPEM, n.KeyPEM = sni, crt, key
	return nil
}

// NewToken makes a place for a server, or a new token for one that did not join
// yet or has to join again. Until it does, the old key goes on working.
func (c *Center) NewToken(name_ string, want []string, life time.Duration) (string, error) {
	if err := name(name_); err != nil {
		return "", err
	}
	if len(name_) > 32 {
		return "", errors.New("32 characters at most")
	}
	if life < time.Minute || life > 7*24*time.Hour {
		return "", errors.New("a token is good for a minute to 7 days")
	}
	for _, g := range want {
		if !slices.Contains(Groups, g) {
			return "", errors.New("unknown permission")
		}
	}
	var t Token
	err := c.Edit(func(n *config.NodeCenter) error {
		if err := CheckAddrs(n.Addrs); err != nil {
			return err
		}
		if err := ensure(n); err != nil {
			return err
		}
		i := slices.IndexFunc(n.List, func(x config.Node) bool { return x.Name == name_ })
		if i < 0 {
			if len(n.List) >= maxNodes {
				return fmt.Errorf("%d servers at most", maxNodes)
			}
			n.List = append(n.List, config.Node{Name: name_})
			i = len(n.List) - 1
		}
		t = Token{Addrs: n.Addrs, SNI: n.SNI, Cert: derOf(n.CertPEM), Name: name_, Secret: random(24), Until: time.Now().Add(life).Unix(), Want: want}
		n.List[i].JoinHash, n.List[i].JoinUntil, n.List[i].JoinPin = hash(t.Secret), t.Until, ""
		return nil
	})
	if err != nil {
		return "", err
	}
	return t.String(), nil
}

var errJoin = errors.New("this token is wrong, used or too old: make a new one in the panel")

func (c *Center) join(pin, secret string) (string, error) {
	var got string
	h := hash(secret)
	err := c.Edit(func(n *config.NodeCenter) error {
		for i := range n.List {
			x := &n.List[i]
			if x.JoinHash == "" || !hmac.Equal([]byte(x.JoinHash), []byte(h)) {
				continue
			}
			if time.Now().Unix() > x.JoinUntil || x.JoinPin != "" && x.JoinPin != pin {
				return errJoin
			}
			if slices.ContainsFunc(n.List, func(y config.Node) bool { return y.Name != x.Name && y.Pin == pin }) {
				return errJoin
			}
			// The answer may get lost: the same server may ask again.
			x.JoinPin, x.Pin, x.NextPin, x.Joined = pin, pin, "", time.Now().Unix()
			got = x.Name
			return nil
		}
		return errJoin
	})
	return got, err
}

// Remove forgets a server: its key is worth nothing from now on.
func (c *Center) Remove(name string) error {
	err := c.Edit(func(n *config.NodeCenter) error {
		i := slices.IndexFunc(n.List, func(x config.Node) bool { return x.Name == name })
		if i < 0 {
			return errNoNode
		}
		n.List = slices.Delete(slices.Clone(n.List), i, i+1)
		return nil
	})
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, t := range c.tasks {
		if t.Node == name {
			c.finish(t, Result{Err: "the server was removed"})
		}
	}
	kick(c.node(name).wake) // ends its long request
	delete(c.live, name)
	return nil
}

// Revoke takes the key of a server away but keeps its name: it can join again
// with a new token.
func (c *Center) Revoke(name string) error {
	err := c.Edit(func(n *config.NodeCenter) error {
		for i := range n.List {
			if n.List[i].Name == name {
				n.List[i] = config.Node{Name: name}
				return nil
			}
		}
		return errNoNode
	})
	c.mu.Lock()
	defer c.mu.Unlock()
	if err == nil {
		l := c.node(name)
		l.Online = false
		kick(l.wake)
	}
	return err
}

// ErrUnknown: the server took the command and was not heard of again in time.
var ErrUnknown = errors.New("no answer in time; the server may still be doing it")

// short tells this center from others.
func (c *Center) short() string {
	if n := c.Get(); n != nil && n.CertPEM != "" {
		return Pin(derOf(n.CertPEM))[:8]
	}
	return "center"
}

var errNoNode = errors.New("no such server")

// ---- commands -------------------------------------------------------------------------

// Send queues a command. The same id again returns the command that is there.
func (c *Center) Send(node, id, op string, in any, by string, wait time.Duration) (*Task, error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	if _, err := Read(op, raw); err != nil {
		return nil, err
	}
	if id == "" {
		id = random(8)
	}
	reg := c.Get()
	if reg == nil || !slices.ContainsFunc(reg.List, func(x config.Node) bool { return x.Name == node && x.Pin != "" }) {
		return nil, errNoNode
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, t := range c.tasks {
		if t.ID == id {
			if t.Node != node || t.Op != op {
				return nil, errors.New("this id belongs to another command")
			}
			return t, nil
		}
		if t.Node == node && t.Ended == 0 {
			n++
		}
	}
	if n >= maxQueue {
		return nil, errors.New("too many commands wait for this server")
	}
	l := c.node(node)
	if !l.Online {
		return nil, errors.New("the server is not connected now")
	}
	if h := l.Hello; !slices.Contains(h.Ops, op) {
		return nil, fmt.Errorf("FastLane %s on this server cannot do that: update it first", h.Version)
	} else if g := GroupOf(op); g != Look && !slices.Contains(h.Allow, g) {
		return nil, fmt.Errorf("this server does not allow it; on the server: sudo fastlane node allow %s", g)
	}
	t := &Task{ID: id, Node: node, Op: op, By: by, State: "queued", Started: time.Now().Unix(), cmd: Command{ID: id, Op: op, In: raw}, till: time.Now().Add(wait), end: make(chan struct{})}
	c.tasks = append(c.tasks, t)
	c.trim()
	kick(l.wake)
	return t, nil
}

func (c *Center) trim() { // with mu
	for i := 0; len(c.tasks) > keepTasks*4 && i < len(c.tasks); {
		if c.tasks[i].Ended != 0 {
			c.tasks = slices.Delete(c.tasks, i, i+1)
		} else {
			i++
		}
	}
}

func (c *Center) finish(t *Task, r Result) { // with mu
	if t.Ended != 0 {
		return
	}
	t.State, t.Ended, t.out, t.cmd.In = "done", time.Now().Unix(), r.Out, nil
	if r.Log != "" {
		t.Log = clip(r.Log, 64<<10)
	}
	if r.Err != "" {
		t.State, t.Error = "failed", clip(r.Err, 2000)
	}
	close(t.end)
	if c.Ended != nil {
		v := *t
		go c.Ended(v)
	}
}

// Wait waits for the end of a command and puts its answer in out.
func (c *Center) Wait(ctx context.Context, t *Task, out any) error {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-t.end:
			c.mu.Lock()
			defer c.mu.Unlock()
			if t.Error == ErrUnknown.Error() {
				return ErrUnknown
			}
			if t.Error != "" {
				return errors.New(t.Error)
			}
			if out == nil || len(t.out) == 0 { // some operations have nothing to say
				return nil
			}
			return json.Unmarshal(t.out, out)
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
			c.Sweep(time.Now())
		}
	}
}

// Call is Send and Wait.
func (c *Center) Call(ctx context.Context, node, op string, in, out any, by string, wait time.Duration) error {
	t, err := c.Send(node, "", op, in, by, wait)
	if err != nil {
		return err
	}
	return c.Wait(ctx, t, out)
}

// Sweep ends commands that took too long and returns the servers that went
// offline since the last time.
func (c *Center) Sweep(now time.Time) (gone []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for name, l := range c.live {
		if l.Online && now.Sub(time.Unix(l.Seen, 0)) > OfflineIn {
			l.Online = false
			gone = append(gone, name)
		}
	}
	for _, t := range c.tasks {
		if t.Ended != 0 || now.Before(t.till) {
			continue
		}
		if t.sent {
			c.finish(t, Result{Err: ErrUnknown.Error()})
		} else {
			c.finish(t, Result{Err: "the server did not take the command in time; nothing was done"})
		}
	}
	slices.Sort(gone)
	return gone
}

// Tasks returns copies of the newest commands of a server, newest first. Node ""
// means all.
func (c *Center) Tasks(node string, n int) (out []Task) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := len(c.tasks) - 1; i >= 0 && len(out) < n; i-- {
		if t := c.tasks[i]; node == "" || t.Node == node {
			v := *t
			v.cmd, v.out = Command{}, nil
			out = append(out, v)
		}
	}
	return out
}

// State returns what is known about a server now.
func (c *Center) State(name string) Live {
	c.mu.Lock()
	defer c.mu.Unlock()
	if l := c.live[name]; l != nil {
		return *l
	}
	return Live{}
}

// ---- HTTP ------------------------------------------------------------------------------

// Mine reports whether a connection is for the center: it asked for its name.
func (c *Center) Mine(cs *tls.ConnectionState) bool {
	if cs == nil || cs.ServerName == "" {
		return false
	}
	n := c.Get()
	return n != nil && n.SNI != "" && cs.ServerName == n.SNI
}

// TLS answers connections that ask for the center's name; nil for all others.
func (c *Center) TLS(h *tls.ClientHelloInfo) (*tls.Config, error) {
	n := c.Get()
	if n == nil || n.SNI == "" || h.ServerName != n.SNI {
		return nil, nil
	}
	crt, err := tls.X509KeyPair([]byte(n.CertPEM), []byte(n.KeyPEM))
	if err != nil {
		return nil, err
	}
	return &tls.Config{Certificates: []tls.Certificate{crt}, MinVersion: tls.VersionTLS13, NextProtos: []string{"h2", "http/1.1"},
		ClientAuth: tls.RequireAnyClientCert, // which one is checked with the request
		// A session that goes on would not show the certificate again.
		SessionTicketsDisabled: true}, nil
}

// known finds the server with that key. A new key that it announced becomes its
// only one when it is used for the first time.
func (c *Center) known(pin string) (string, bool) {
	n := c.Get()
	if n == nil {
		return "", false
	}
	for _, x := range n.List {
		if x.Pin == pin {
			return x.Name, true
		}
		if x.NextPin == pin && pin != "" {
			err := c.Edit(func(n *config.NodeCenter) error {
				for i := range n.List {
					if n.List[i].Name == x.Name && n.List[i].NextPin == pin {
						n.List[i].Pin, n.List[i].NextPin = pin, ""
						return nil
					}
				}
				return errNoNode
			})
			return x.Name, err == nil
		}
	}
	return "", false
}

func out(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func refuse(w http.ResponseWriter, code int, err error) {
	out(w, code, map[string]string{"error": err.Error()})
}

func (c *Center) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		http.NotFound(w, r)
		return
	}
	pin := Pin(r.TLS.PeerCertificates[0].Raw)
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if r.Method == http.MethodPost && r.URL.Path == "/join" {
		var q joinIn
		if c.Guard != nil && !c.Guard(ip, false) {
			refuse(w, http.StatusTooManyRequests, errors.New("too many wrong tokens from this address; wait"))
			return
		}
		if json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&q) != nil {
			refuse(w, 400, errBad)
			return
		}
		name, err := c.join(pin, q.Secret)
		if err != nil {
			if c.Guard != nil && errors.Is(err, errJoin) {
				c.Guard(ip, true)
			}
			c.Logf("[node] %s tried to join: %v", ip, err)
			refuse(w, http.StatusForbidden, err)
			return
		}
		c.saw(name, ip, q.Hello)
		c.Logf("[node] %s joined from %s", name, ip)
		out(w, 200, joinOut{name})
		return
	}
	name, ok := c.known(pin)
	if !ok {
		refuse(w, http.StatusForbidden, errors.New("this server is not known here"))
		return
	}
	if !c.often(name) {
		refuse(w, http.StatusTooManyRequests, errors.New("too many requests"))
		return
	}
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/hello":
		out(w, 200, joinOut{name})
	case r.Method == http.MethodPost && r.URL.Path == "/poll":
		c.poll(w, r, name, ip)
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/release/"):
		c.release(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (c *Center) release(w http.ResponseWriter, r *http.Request) {
	p := strings.Split(strings.TrimPrefix(r.URL.Path, "/release/"), "/")
	if c.File == nil || len(p) != 3 || p[0] != "amd64" && p[0] != "arm64" || !fleet.ValidVersion(p[1]) {
		http.NotFound(w, r)
		return
	}
	f, err := c.File(r.Context(), p[1], p[0], p[2])
	if err != nil {
		refuse(w, 502, err)
		return
	}
	http.ServeFile(w, r, f)
}

// saw notes that a server is there.
func (c *Center) saw(name, ip string, h Hello) *Live {
	c.mu.Lock()
	defer c.mu.Unlock()
	l := c.node(name)
	l.Online, l.Seen, l.IP, l.Hello = true, time.Now().Unix(), ip, tidy(h)
	return l
}

// tidy cuts what a server says about itself to a sane size: it is shown in the
// panel, and a server may be in the wrong hands.
func tidy(h Hello) Hello {
	short := func(s *string, n int) { *s = clip(strings.TrimSpace(fleet.Clean(*s)), n) }
	for _, l := range []*[]string{&h.Ops, &h.Allow, &h.Exits, &h.Clients} {
		*l = slices.Clone((*l)[:min(len(*l), 100)])
		for i := range *l {
			short(&(*l)[i], 64)
		}
	}
	s := &h.Status
	for _, x := range []*string{&h.Version, &h.Host, &s.Hostname, &s.OS, &s.Arch, &s.Version, &s.Role, &s.Service} {
		short(x, 100)
	}
	return h
}

func (c *Center) poll(w http.ResponseWriter, r *http.Request, name, ip string) {
	var q pollIn
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		refuse(w, 400, errBad)
		return
	}
	if q.Hello.Proto != Proto {
		refuse(w, http.StatusUpgradeRequired, fmt.Errorf("the panel speaks version %d of this, the server version %d: update both to the same release", Proto, q.Hello.Proto))
		return
	}
	if len(q.NewCert) > 0 {
		if err := c.next(name, q.NewCert); err != nil {
			refuse(w, 400, err)
			return
		}
	}
	l := c.saw(name, ip, q.Hello)
	var a pollOut
	if n := c.Get(); n != nil {
		a.Addrs = n.Addrs
	}
	c.mu.Lock()
	for _, d := range q.Done {
		a.Seen = append(a.Seen, d.ID)
		for _, t := range c.tasks {
			if t.ID == d.ID && t.Node == name {
				c.finish(t, d)
			}
		}
	}
	for _, t := range c.tasks {
		if t.Node != name || t.Ended != 0 {
			continue
		}
		t.sent = t.sent || slices.Contains(q.Got, t.ID)
		if p := q.Running; p != nil && p.ID == t.ID {
			t.State, t.Log = "running", clip(p.Log, 64<<10)
		}
	}
	c.mu.Unlock()
	wait := time.NewTimer(time.Duration(min(max(q.Wait, 0), 30000)) * time.Millisecond)
	defer wait.Stop()
	for {
		if _, ok := c.known(Pin(r.TLS.PeerCertificates[0].Raw)); !ok { // removed meanwhile
			refuse(w, http.StatusForbidden, errors.New("this server is not known here any more"))
			return
		}
		c.mu.Lock()
		for _, t := range c.tasks {
			if t.Node == name && t.Ended == 0 && !t.sent && !slices.Contains(q.Got, t.ID) {
				cmd := t.cmd
				cmd.Within = max(int(time.Until(t.till)/time.Second), 1)
				a.Commands = append(a.Commands, cmd)
			}
		}
		c.mu.Unlock()
		if len(a.Commands) > 0 || len(a.Seen) > 0 {
			break
		}
		select {
		case <-l.wake:
			continue
		case <-wait.C:
		case <-r.Context().Done():
			return
		}
		break
	}
	out(w, 200, a)
}

// next notes the key a server wants to use from now on.
func (c *Center) next(name string, der []byte) error {
	if _, err := x509.ParseCertificate(der); err != nil {
		return errBad
	}
	pin := Pin(der)
	return c.Edit(func(n *config.NodeCenter) error {
		at := -1
		for i, x := range n.List {
			if x.Name == name {
				at = i
			} else if x.Pin == pin || x.NextPin == pin {
				return errBad
			}
		}
		if at < 0 {
			return errNoNode
		}
		if n.List[at].Pin != pin {
			n.List[at].NextPin = pin
		}
		return nil
	})
}
