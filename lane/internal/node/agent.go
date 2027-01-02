package node

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"lane/internal/fsafe"
)

// Identity is what a server knows about its center, and its own key. It lies in
// a file of its own, mode 0600: the configuration of the tunnels never depends
// on a center.
type Identity struct {
	Name    string    `json:"name"`
	Addrs   []string  `json:"addrs"`
	SNI     string    `json:"sni"`
	Center  []byte    `json:"center"` // certificate (DER)
	CertPEM string    `json:"cert_pem"`
	KeyPEM  string    `json:"key_pem"`
	Allow   []string  `json:"allow"`
	Next    *Identity `json:"next,omitempty"` // the center it moves to
	NewCert string    `json:"new_cert,omitempty"`
	NewKey  string    `json:"new_key,omitempty"`
}

// Load reads the identity; os.IsNotExist(err) if the server has no center.
func Load(path string) (*Identity, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var id Identity
	if json.Unmarshal(b, &id) != nil || id.CertPEM == "" {
		return nil, fmt.Errorf("%s is damaged: join again", path)
	}
	return &id, nil
}

// Save writes it.
func (id *Identity) Save(path string) error {
	b, err := json.MarshalIndent(id, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return fsafe.Write(path, b, 0o600)
}

// Edit changes the identity; the agent and the commands do not get in each
// other's way.
func Edit(path string, fn func(*Identity) error) error {
	l, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer l.Close()
	if err := syscall.Flock(int(l.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	id, err := Load(path)
	if err != nil {
		return err
	}
	if err := fn(id); err != nil {
		return err
	}
	return id.Save(path)
}

func (id *Identity) client() (*http.Client, error) {
	own, err := tls.X509KeyPair([]byte(id.CertPEM), []byte(id.KeyPEM))
	if err != nil {
		return nil, err
	}
	tc, err := clientTLS(id.SNI, id.Center, own)
	if err != nil {
		return nil, err
	}
	// No proxy of the environment: the address is the center's own.
	return &http.Client{Transport: &http.Transport{TLSClientConfig: tc, ForceAttemptHTTP2: true, TLSHandshakeTimeout: 20 * time.Second, IdleConnTimeout: 2 * time.Minute},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, nil
}

// Refused is an answer of the center that says no.
type Refused struct {
	Code int
	Text string
}

func (r Refused) Error() string { return "the panel says: " + r.Text }

func call(ctx context.Context, c *http.Client, method, addr, path string, in, out any) error {
	var b io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return err
		}
		b = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, "https://"+addr+path, b)
	if err != nil {
		return err
	}
	r, err := c.Do(req)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	d := json.NewDecoder(io.LimitReader(r.Body, maxBody))
	if r.StatusCode != 200 {
		var e struct{ Error string }
		if d.Decode(&e) != nil || e.Error == "" {
			return fmt.Errorf("%s does not answer like a FastLane panel (HTTP %d)", addr, r.StatusCode)
		}
		return Refused{r.StatusCode, clip(e.Error, 500)}
	}
	return d.Decode(out)
}

// Join uses a token. The identity still has to be saved.
func Join(ctx context.Context, tok Token, allow []string, h Hello) (*Identity, error) {
	if time.Now().Unix() > tok.Until+3600 { // the clock here may be wrong; the center decides
		return nil, errors.New("this token is too old: make a new one in the panel")
	}
	crt, key, err := NewCert("node")
	if err != nil {
		return nil, err
	}
	id := &Identity{Name: tok.Name, Addrs: tok.Addrs, SNI: tok.SNI, Center: tok.Cert, CertPEM: crt, KeyPEM: key, Allow: allow}
	c, err := id.client()
	if err != nil {
		return nil, err
	}
	defer c.CloseIdleConnections()
	h.Proto, h.Ops, h.Allow = Proto, Ops(), allow
	var errs []error
	for range 2 { // the answer may get lost; the same key may ask again
		for _, a := range tok.Addrs {
			cctx, cancel := context.WithTimeout(ctx, 25*time.Second)
			var o joinOut
			err := call(cctx, c, "POST", a, "/join", joinIn{tok.Secret, h}, &o)
			cancel()
			if err == nil {
				id.Name = o.Name
				return id, nil
			}
			if r := (Refused{}); errors.As(err, &r) {
				return nil, err
			}
			errs = append(errs, err)
		}
	}
	return nil, fmt.Errorf("the panel cannot be reached: %w", errors.Join(errs[:len(tok.Addrs)]...))
}

// Ping asks the center whether it still knows this server.
func Ping(ctx context.Context, id *Identity) (addr string, err error) {
	c, err := id.client()
	if err != nil {
		return "", err
	}
	defer c.CloseIdleConnections()
	for _, a := range id.Addrs {
		cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		err = call(cctx, c, "GET", a, "/hello", nil, &joinOut{})
		cancel()
		if err == nil || errors.As(err, &Refused{}) {
			return a, err
		}
	}
	return "", err
}

// ---- the service -------------------------------------------------------------------------

// memory is what the agent must not forget when it is restarted.
type memory struct {
	IDs     []string `json:"ids"`               // commands that were started, oldest first
	Started string   `json:"started,omitempty"` // the one that runs
	Done    []Result `json:"done,omitempty"`    // results that the center does not have yet
}

const (
	keepIDs   = 1000
	perMinute = 60 // commands that start in a minute
)

// Agent is the service on a server.
type Agent struct {
	Path    string // identity
	Memory  string // file
	Version string
	// Status describes the server. Do does an operation whose parameters are
	// checked and that is allowed.
	Status func(ctx context.Context) Hello
	Do     func(ctx context.Context, op string, in any, c *Link, say func(string)) (any, error)
	Logf   func(string, ...any)
	// Stale says that the program was replaced: the agent ends between two
	// commands, and systemd starts the new one.
	Stale func() bool

	Poll time.Duration // tests

	mu      sync.Mutex
	mem     memory
	queue   []held
	running *Progress
	starts  []time.Time
	hello   Hello
	poke    chan struct{} // there is something to tell the center
	work    chan struct{}
	addr    string    // that answers
	move    time.Time // since when it has a new center; the old one gets its results first
	leave   time.Time
}

type held struct {
	Command
	till time.Time
}

// Link is the way to the center, for a command that needs a file from it.
type Link struct {
	Client *http.Client
	Base   string // https://host:port
}

var (
	// ErrLeft ends the agent: the server has no center any more.
	ErrLeft = errors.New("this server has left its panel")
	// ErrStale ends it because there is a new version of the program.
	ErrStale = errors.New("the program was replaced")
)

func (a *Agent) remember() { // with mu
	if n := len(a.mem.IDs) - keepIDs; n > 0 {
		a.mem.IDs = a.mem.IDs[n:]
	}
	b, _ := json.Marshal(a.mem)
	if err := fsafe.Write(a.Memory, b, 0o600); err != nil {
		a.Logf("cannot write %s: %v", a.Memory, err)
	}
}

// Run serves the center until ctx ends, or ErrLeft or ErrStale.
func (a *Agent) Run(ctx context.Context) error {
	a.poke, a.work = make(chan struct{}, 1), make(chan struct{}, 1)
	if err := os.MkdirAll(filepath.Dir(a.Memory), 0o755); err != nil {
		return err
	}
	if b, err := os.ReadFile(a.Memory); err == nil {
		json.Unmarshal(b, &a.mem)
	}
	if id := a.mem.Started; id != "" {
		a.mem.Started = ""
		a.mem.Done = append(a.mem.Done, Result{ID: id, Err: "the agent was stopped while it did this; look at the server before you repeat it"})
		a.remember()
	}
	if id, err := Load(a.Path); err != nil {
		return err
	} else if id.Next != nil { // stopped between joining the new center and leaving the old one
		if err := a.switchOver(); err != nil {
			return err
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer wg.Wait()
	defer cancel()
	a.hello = a.Status(ctx)
	wg.Add(2)
	go func() { defer wg.Done(); a.worker(ctx) }()
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(20 * time.Second):
			}
			h := a.Status(ctx)
			a.mu.Lock()
			a.hello = h
			a.mu.Unlock()
		}
	}()
	return a.talk(ctx)
}

func (a *Agent) switchOver() error {
	a.Logf("moving to the new panel")
	return Edit(a.Path, func(id *Identity) error {
		if id.Next != nil {
			*id = *id.Next
		}
		return nil
	})
}

// talk is the conversation with the center.
func (a *Agent) talk(ctx context.Context) error {
	var (
		cur    *Identity
		client *http.Client
		at     int // which address
		fails  int
		said   string
	)
	wait := a.Poll
	if wait == 0 {
		wait = 25 * time.Second
	}
	for ctx.Err() == nil {
		if err := a.between(); err != nil {
			return err
		}
		id, err := Load(a.Path)
		if os.IsNotExist(err) {
			return ErrLeft
		}
		if err != nil {
			return err
		}
		if cur == nil || id.CertPEM != cur.CertPEM || id.SNI != cur.SNI || !bytes.Equal(id.Center, cur.Center) {
			if client != nil {
				client.CloseIdleConnections()
			}
			if client, err = id.client(); err != nil {
				return err
			}
		}
		cur = id
		addr := id.Addrs[at%len(id.Addrs)]
		q := a.ask(id, wait)
		err = a.exchange(ctx, client, addr, id, q, wait)
		switch {
		case err == nil:
			if said != "ok" {
				said = "ok"
				a.Logf("connected to the panel at %s as %s", addr, id.Name)
			}
			fails = 0
		case errors.Is(err, errPoked):
		case ctx.Err() != nil:
			return nil
		default:
			fails++
			at++
			if s := err.Error(); s != said {
				said = s
				a.Logf("%v", err)
			}
			pause := min(time.Second<<min(fails, 5), 30*time.Second)
			if errors.As(err, &Refused{}) {
				pause = time.Minute // the tunnels work on without a center
			}
			if a.Poll > 0 {
				pause = a.Poll / 4
			}
			select {
			case <-ctx.Done():
			case <-time.After(pause/2 + rand.N(pause/2+1)):
			}
		}
	}
	return nil
}

// between does what must wait until nothing else is going on.
func (a *Agent) between() error {
	a.mu.Lock()
	idle := a.mem.Started == "" && len(a.queue) == 0 && len(a.mem.Done) == 0
	// a center that does not answer any more is not waited for
	due := func(t time.Time) bool { return !t.IsZero() && (idle || time.Since(t) > 2*time.Minute) }
	move, leave := due(a.move), due(a.leave)
	a.mu.Unlock()
	switch {
	case leave:
		if err := os.Remove(a.Path); err != nil {
			return err
		}
		os.Remove(a.Path + ".lock")
		os.Remove(a.Memory)
		return ErrLeft
	case move:
		a.mu.Lock()
		a.move, a.mem.Done = time.Time{}, nil
		a.mu.Unlock()
		return a.switchOver()
	case idle && a.Stale != nil && a.Stale():
		return ErrStale
	}
	return nil
}

func (a *Agent) ask(id *Identity, wait time.Duration) pollIn {
	a.mu.Lock()
	defer a.mu.Unlock()
	h := a.hello
	h.Proto, h.Version, h.Ops, h.Allow = Proto, a.Version, Ops(), id.Allow
	q := pollIn{Hello: h, Wait: int(wait / time.Millisecond), Done: slices.Clone(a.mem.Done)}
	if a.mem.Started != "" {
		q.Got = append(q.Got, a.mem.Started)
	}
	for _, c := range a.queue {
		q.Got = append(q.Got, c.ID)
	}
	if a.running != nil {
		p := *a.running
		q.Running, q.Wait = &p, min(q.Wait, 3000)
	}
	if id.NewCert != "" {
		q.NewCert = derOf(id.NewCert)
	}
	return q
}

var errPoked = errors.New("there is news")

func (a *Agent) exchange(ctx context.Context, c *http.Client, addr string, id *Identity, q pollIn, wait time.Duration) error {
	cctx, cancel := context.WithTimeout(ctx, wait+30*time.Second)
	defer cancel()
	end, poked := make(chan struct{}), make(chan bool, 1)
	go func() {
		select {
		case <-a.poke:
			if len(q.Done) == 0 { // news are on their way already otherwise; the answer comes at once
				cancel()
				poked <- true
				return
			}
			kick(a.poke)
		case <-end:
		}
		poked <- false
	}()
	var o pollOut
	err := call(cctx, c, "POST", addr, "/poll", q, &o)
	close(end)
	if <-poked && err != nil {
		return errPoked
	}
	if err != nil {
		return err
	}
	if q.NewCert != nil { // the center knows the new key now
		if err := Edit(a.Path, func(x *Identity) error {
			if x.NewCert != "" {
				x.CertPEM, x.KeyPEM, x.NewCert, x.NewKey = x.NewCert, x.NewKey, "", ""
			}
			return nil
		}); err != nil {
			return err
		}
	}
	if len(o.Addrs) > 0 && !slices.Equal(o.Addrs, id.Addrs) && CheckAddrs(o.Addrs) == nil {
		if err := Edit(a.Path, func(x *Identity) error { x.Addrs = o.Addrs; return nil }); err != nil {
			return err
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.addr = addr // before the commands, which may need it
	if len(o.Seen) > 0 {
		a.mem.Done = slices.DeleteFunc(a.mem.Done, func(r Result) bool { return slices.Contains(o.Seen, r.ID) })
		a.remember()
	}
	for _, x := range o.Commands {
		if x.ID == "" || len(x.ID) > 64 || a.mem.Started == x.ID || slices.Contains(a.mem.IDs, x.ID) || slices.ContainsFunc(a.queue, func(h held) bool { return h.ID == x.ID }) {
			continue // done already, or about to be
		}
		if len(a.queue) >= maxQueue {
			a.mem.Done = append(a.mem.Done, Result{ID: x.ID, Err: "too many commands wait on the server"})
			a.remember()
			continue
		}
		a.queue = append(a.queue, held{x, time.Now().Add(time.Duration(x.Within) * time.Second)})
	}
	kick(a.work)
	return nil
}

func (a *Agent) worker(ctx context.Context) {
	for {
		a.mu.Lock()
		if len(a.queue) == 0 {
			a.mu.Unlock()
			select {
			case <-ctx.Done():
				return
			case <-a.work:
			}
			continue
		}
		x := a.queue[0]
		a.queue = a.queue[1:]
		a.mem.IDs, a.mem.Started = append(a.mem.IDs, x.ID), x.ID
		a.running = &Progress{ID: x.ID}
		now := time.Now()
		a.starts = slices.DeleteFunc(a.starts, func(t time.Time) bool { return now.Sub(t) > time.Minute })
		busy := len(a.starts) >= perMinute
		if !busy {
			a.starts = append(a.starts, now)
		}
		a.remember()
		a.mu.Unlock()

		r := Result{ID: x.ID}
		var out any
		var err error
		switch {
		case busy:
			err = errors.New("too many commands in a minute")
		case now.After(x.till):
			err = errors.New("the command came to its turn too late; nothing was done")
		default:
			out, err = a.do(ctx, x)
		}
		if ctx.Err() != nil {
			return // the next start reports it
		}
		if err != nil {
			r.Err = clip(err.Error(), 2000)
		} else if out != nil {
			r.Out, _ = json.Marshal(out)
		}
		h := a.Status(ctx) // what comes next may depend on what this changed
		a.mu.Lock()
		a.hello = h
		r.Log = a.running.Log
		a.running, a.mem.Started = nil, ""
		a.mem.Done = append(a.mem.Done, r)
		a.remember()
		a.mu.Unlock()
		a.Logf("%s: %s", x.Op, map[bool]string{true: "done", false: "failed: " + r.Err}[err == nil])
		kick(a.poke)
	}
}

func (a *Agent) do(ctx context.Context, x held) (any, error) {
	in, err := Read(x.Op, x.In)
	if err != nil {
		return nil, err
	}
	id, err := Load(a.Path)
	if err != nil {
		return nil, err
	}
	if g := GroupOf(x.Op); g != Look && !slices.Contains(id.Allow, g) {
		return nil, fmt.Errorf("this server does not allow it; on the server: sudo fastlane node allow %s", g)
	}
	a.Logf("the panel asks for %s", x.Op)
	ctx, cancel := context.WithDeadline(ctx, x.till)
	defer cancel()
	switch x.Op {
	case OpRotate:
		crt, key, err := NewCert("node")
		if err != nil {
			return nil, err
		}
		return Text{"a new key is in use"}, Edit(a.Path, func(x *Identity) error { x.NewCert, x.NewKey = crt, key; return nil })
	case OpLeave:
		a.mu.Lock()
		a.leave = time.Now()
		a.mu.Unlock()
		return Text{"left"}, nil
	case OpMove:
		tok, err := ReadToken(in.(*TokenIn).Token)
		if err != nil {
			return nil, err
		}
		if bytes.Equal(tok.Cert, id.Center) {
			return nil, errors.New("this token is of the panel that the server belongs to already")
		}
		a.mu.Lock()
		h := a.hello
		a.mu.Unlock()
		h.Version = a.Version
		next, err := Join(ctx, tok, id.Allow, h)
		if err != nil {
			return nil, fmt.Errorf("the new panel did not take it, so nothing changed: %w", err)
		}
		if err := Edit(a.Path, func(x *Identity) error { x.Next = next; return nil }); err != nil {
			return nil, err
		}
		a.mu.Lock()
		a.move = time.Now()
		a.mu.Unlock()
		return Text{"joined the new panel as " + next.Name}, nil
	}
	c, err := id.client()
	if err != nil {
		return nil, err
	}
	defer c.CloseIdleConnections()
	say := func(s string) {
		a.mu.Lock()
		if a.running != nil {
			a.running.Log = clip(a.running.Log+strings.TrimRight(s, "\n")+"\n", 48<<10)
		}
		a.mu.Unlock()
	}
	a.mu.Lock()
	addr := a.addr
	a.mu.Unlock()
	return a.Do(ctx, x.Op, in, &Link{c, "https://" + addr}, say)
}
