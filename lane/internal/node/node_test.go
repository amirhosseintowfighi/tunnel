package node

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"lane/internal/config"
	"lane/internal/fleet"
)

// hub is a center behind a web server whose own certificate is another one.
type hub struct {
	*Center
	srv  *httptest.Server
	mu   sync.Mutex
	conf config.NodeCenter
	bad  atomic.Int32
}

func newHub(t *testing.T) *hub {
	h := &hub{}
	h.Center = &Center{Logf: t.Logf,
		Get: func() *config.NodeCenter {
			h.mu.Lock()
			defer h.mu.Unlock()
			c := h.conf
			c.List = slices.Clone(c.List)
			return &c
		},
		Edit: func(fn func(*config.NodeCenter) error) error {
			h.mu.Lock()
			defer h.mu.Unlock()
			c := h.conf
			c.List = slices.Clone(c.List)
			if err := fn(&c); err != nil {
				return err
			}
			h.conf = c
			return nil
		},
		Guard: func(ip string, failed bool) bool {
			if failed {
				h.bad.Add(1)
			}
			return h.bad.Load() < 5
		}}
	h.start(t, h.Center)
	return h
}

func (h *hub) start(t *testing.T, c *Center) {
	h.srv = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c.Mine(r.TLS) {
			c.ServeHTTP(w, r)
			return
		}
		w.Write([]byte("the panel"))
	}))
	h.srv.EnableHTTP2 = true
	h.srv.TLS = &tls.Config{GetConfigForClient: c.TLS}
	h.srv.StartTLS()
	t.Cleanup(h.srv.Close)
	h.mu.Lock()
	h.conf.Addrs = []string{strings.TrimPrefix(h.srv.URL, "https://")}
	h.mu.Unlock()
}

// box is a server with an agent.
type box struct {
	a      *Agent
	stop   func()
	done   chan error
	mu     sync.Mutex
	hello  Hello
	calls  []string
	handle func(op string, in any, say func(string)) (any, error)
}

func (b *box) did() []string { b.mu.Lock(); defer b.mu.Unlock(); return slices.Clone(b.calls) }
func newBox(t *testing.T, tok string, allow ...string) *box {
	t.Helper()
	return newRoleBox(t, "", tok, allow...)
}

func newRoleBox(t *testing.T, role, tok string, allow ...string) *box {
	t.Helper()
	d := t.TempDir()
	tk, err := ReadToken(tok)
	if err != nil {
		t.Fatal(err)
	}
	id, err := Join(t.Context(), tk, allow, Hello{Version: "v1.5.0"})
	if err != nil {
		t.Fatal(err)
	}
	b := &box{hello: Hello{Status: fleet.Status{Role: role, Version: "v1.5.0", Service: "active"}}}
	b.a = &Agent{Path: filepath.Join(d, "node.json"), Memory: filepath.Join(d, "memory.json"), Version: "v1.5.0", Logf: t.Logf, Poll: 400 * time.Millisecond,
		Status: func(context.Context) Hello { b.mu.Lock(); defer b.mu.Unlock(); return b.hello },
		Do: func(ctx context.Context, op string, in any, l *Link, say func(string)) (any, error) {
			b.mu.Lock()
			b.calls = append(b.calls, op)
			f := b.handle
			b.mu.Unlock()
			if f != nil {
				return f(op, in, say)
			}
			return Text{"ok " + op}, nil
		}}
	if err := id.Save(b.a.Path); err != nil {
		t.Fatal(err)
	}
	b.run(t)
	return b
}

func (b *box) run(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	b.done = make(chan error, 1)
	done, ended := b.done, make(chan struct{})
	go func() { done <- b.a.Run(ctx); close(ended) }()
	b.stop = func() { cancel(); <-ended }
	t.Cleanup(b.stop)
}

func until(t *testing.T, what string, f func() bool) {
	t.Helper()
	for range 400 {
		if f() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("never: " + what)
}

func token(t *testing.T, h *hub, name string) string {
	t.Helper()
	tok, err := h.NewToken(name, nil, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func (h *hub) online(t *testing.T, names ...string) {
	t.Helper()
	for _, n := range names {
		until(t, n+" online", func() bool { return h.State(n).Online && len(h.State(n).Hello.Ops) > 0 })
	}
}

func join(t *testing.T, tok string) (*Identity, error) {
	tk, err := ReadToken(tok)
	if err != nil {
		t.Fatal(err)
	}
	return Join(t.Context(), tk, nil, Hello{})
}

func TestJoinOnce(t *testing.T) {
	h := newHub(t)
	tok := token(t, h, "de")
	raw, _ := json.Marshal(h.Get())
	tk, _ := ReadToken(tok)
	if strings.Contains(string(raw), tk.Secret) {
		t.Fatal("the secret of the token is stored")
	}
	id, err := join(t, tok)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Ping(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if _, err := join(t, tok); err == nil || !strings.Contains(err.Error(), "used") {
		t.Fatalf("a second server used the token: %v", err)
	}
	if _, err := Ping(t.Context(), id); err != nil {
		t.Fatalf("the first one was thrown out: %v", err)
	}
	// the same server may repeat it: the answer may have been lost
	c, _ := id.client()
	if err := call(t.Context(), c, "POST", id.Addrs[0], "/join", joinIn{tk.Secret, Hello{}}, &joinOut{}); err != nil {
		t.Fatal(err)
	}
	// but not for ever
	h.Edit(func(n *config.NodeCenter) error { n.List[0].JoinUntil = time.Now().Unix() - 1; return nil })
	if err := call(t.Context(), c, "POST", id.Addrs[0], "/join", joinIn{tk.Secret, Hello{}}, &joinOut{}); err == nil {
		t.Fatal("an old token works")
	}
}

func TestJoinLate(t *testing.T) {
	h := newHub(t)
	tok := token(t, h, "de")
	h.Edit(func(n *config.NodeCenter) error { n.List[0].JoinUntil = time.Now().Unix() - 1; return nil })
	if _, err := join(t, tok); err == nil || !strings.Contains(err.Error(), "too old") {
		t.Fatal(err)
	}
	tk, _ := ReadToken(token(t, h, "de"))
	tk.Secret = strings.Repeat("a", 48)
	for range 6 {
		Join(t.Context(), tk, nil, Hello{})
	}
	if _, err := Join(t.Context(), tk, nil, Hello{}); err == nil || !strings.Contains(err.Error(), "wait") {
		t.Fatalf("guessing is not slowed down: %v", err)
	}
}

// Another server that claims the name of the center is not believed, and the
// center believes nobody without the right key.
func TestWrongSides(t *testing.T) {
	h, evil := newHub(t), newHub(t)
	id, err := join(t, token(t, h, "de"))
	if err != nil {
		t.Fatal(err)
	}
	token(t, evil, "de")
	evil.Edit(func(n *config.NodeCenter) error { n.SNI = h.conf.SNI; return nil })
	wrong := *id
	wrong.Addrs = evil.Get().Addrs
	if _, err := Ping(t.Context(), &wrong); err == nil || errors.As(err, &Refused{}) {
		t.Fatalf("talked to another center: %v", err)
	}
	stranger := *id
	stranger.CertPEM, stranger.KeyPEM, _ = NewCert("node")
	if _, err := Ping(t.Context(), &stranger); !errors.As(err, &Refused{}) {
		t.Fatalf("a stranger was let in: %v", err)
	}
	// without any certificate
	tc, _ := clientTLS(id.SNI, id.Center, tls.Certificate{})
	tc.Certificates = nil
	c := &http.Client{Transport: &http.Transport{TLSClientConfig: tc}}
	if _, err := c.Get("https://" + id.Addrs[0] + "/hello"); err == nil {
		t.Fatal("no certificate was needed")
	}
	// a browser gets the panel, and nothing of this
	r, err := h.srv.Client().Get(h.srv.URL + "/poll")
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 200 {
		t.Fatal(r.Status)
	}
}

func TestCommands(t *testing.T) {
	h := newHub(t)
	b := newBox(t, token(t, h, "de"), Update)
	h.online(t, "de")
	b.mu.Lock()
	b.handle = func(op string, in any, say func(string)) (any, error) {
		if op == OpRollback {
			return nil, nil
		}
		say("working")
		if op == OpUpdate {
			return nil, errors.New("no: " + in.(*UpdateIn).Version)
		}
		return Text{fmt.Sprint(in.(*LogsIn).Lines)}, nil
	}
	b.mu.Unlock()
	var o Text
	if err := h.Call(t.Context(), "de", OpLogs, LogsIn{7}, &o, "ali", time.Minute); err != nil || o.Text != "7" {
		t.Fatal(o, err)
	}
	if err := h.Call(t.Context(), "de", OpUpdate, UpdateIn{"v1.6.0"}, nil, "ali", time.Minute); err == nil || err.Error() != "no: v1.6.0" {
		t.Fatal(err)
	}
	if l := h.Tasks("de", 9); len(l) != 2 || l[0].Op != OpUpdate || l[0].State != "failed" || l[0].By != "ali" || l[1].Log != "working\n" {
		t.Fatalf("%+v", l)
	}
	// one that has nothing to say
	if err := h.Call(t.Context(), "de", OpRollback, struct{}{}, &o, "ali", time.Minute); err != nil {
		t.Fatal(err)
	}
	// what the server did not allow is refused on both sides
	if _, err := h.Send("de", "", OpBackup, BackupIn{"12345678"}, "ali", time.Minute); err == nil || !strings.Contains(err.Error(), "node allow backup") {
		t.Fatal(err)
	}
	h.Center.mu.Lock()
	h.Center.tasks = append(h.Center.tasks, &Task{ID: "forced", Node: "de", Op: OpBackup, State: "queued", cmd: Command{ID: "forced", Op: OpBackup, In: encode(BackupIn{"12345678"})}, till: time.Now().Add(time.Minute), end: make(chan struct{})})
	forced := h.Center.tasks[len(h.Center.tasks)-1]
	h.Center.mu.Unlock()
	if err := h.Wait(t.Context(), forced, nil); err == nil || !strings.Contains(err.Error(), "does not allow") {
		t.Fatal(err)
	}
	if slices.Contains(b.did(), OpBackup) {
		t.Fatal("it was done")
	}
}

// Nothing that comes from outside gets near a shell or a file name.
func TestNoInjection(t *testing.T) {
	for _, x := range []struct{ op, in string }{
		{"sh", `{}`}, {"", `{}`}, {"exec", `{"Cmd":"id"}`},
		{OpUpdate, `{"Version":"v1.5.0; id"}`}, {OpUpdate, `{"Version":"-rollback"}`}, {OpUpdate, `{"Version":"../v1.5.0"}`}, {OpUpdate, `{}`},
		{OpUpdate, `{"Version":"v1.5.0","File":"/tmp/x"}`},
		{OpRepair, `{"Only":["$(id)"]}`}, {OpLogs, `{"Lines":100000}`}, {OpLogs, `{"Lines":"1; id"}`},
		{OpInviteAdd, `{"Name":"a b"}`}, {OpInviteAdd, `{"Name":"-c"}`}, {OpInviteAdd, `{"Name":"a","PublicIP":"1.2.3.4;id"}`},
		{OpExitSetup, `{"Host":"a$(id)","Index":1}`}, {OpExitSetup, `{"Host":"1.2.3.4","Index":0}`}, {OpExitAdd, `{"Name":"de","Invite":"x"}`},
		{OpPathTest, `{"Exit":"de","Kind":"tcp;id","Port":1}`}, {OpPathTest, `{"Exit":"../x","Kind":"tcp","Port":1}`},
		{OpMove, `{"Token":"FLN1:AAAA"}`}, {OpRestore, `{}`}, {OpBackup, `{"Pass":"short"}`},
	} {
		if _, err := Read(x.op, json.RawMessage(x.in)); err == nil {
			t.Errorf("%s %s was taken", x.op, x.in)
		}
	}
	for _, op := range Ops() {
		if g := GroupOf(op); Explain(g) == "" {
			t.Errorf("%s has no group", op)
		}
	}
}

// A command that arrives twice is done once, also after a restart of the agent.
func TestDoneOnce(t *testing.T) {
	h := newHub(t)
	b := newBox(t, token(t, h, "de"), Update)
	h.online(t, "de")
	t1, err := h.Send("de", "same", OpTune, struct{}{}, "ali", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if t2, err := h.Send("de", "same", OpTune, struct{}{}, "ali", time.Minute); err != nil || t1 != t2 {
		t.Fatal(err)
	}
	if _, err := h.Send("de", "same", OpRestart, struct{}{}, "ali", time.Minute); err == nil {
		t.Fatal("one id for two things")
	}
	if err := h.Wait(t.Context(), t1, nil); err != nil {
		t.Fatal(err)
	}
	again := func() {
		h.Center.mu.Lock()
		h.Center.tasks = nil // a center that forgot everything sends it again
		h.Center.mu.Unlock()
		if _, err := h.Send("de", "same", OpTune, struct{}{}, "ali", time.Minute); err != nil {
			t.Fatal(err)
		}
		if err := h.Call(t.Context(), "de", OpLogs, LogsIn{1}, nil, "ali", time.Minute); err != nil {
			t.Fatal(err)
		}
	}
	again()
	b.stop()
	b.run(t)
	again()
	n := 0
	for _, c := range b.did() {
		if c == OpTune {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("done %d times", n)
	}
}

// A command that was cut by a restart is reported, and not done again.
func TestInterrupted(t *testing.T) {
	h := newHub(t)
	b := newBox(t, token(t, h, "de"), Update)
	h.online(t, "de")
	in := make(chan struct{})
	out := make(chan struct{})
	b.mu.Lock()
	b.handle = func(string, any, func(string)) (any, error) { close(in); <-out; return nil, nil }
	b.mu.Unlock()
	k, err := h.Send("de", "", OpRestart, struct{}{}, "ali", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	<-in
	go func() { time.Sleep(50 * time.Millisecond); close(out) }()
	b.stop()
	b.run(t)
	if err := h.Wait(t.Context(), k, nil); err == nil || !strings.Contains(err.Error(), "stopped while") {
		t.Fatal(err)
	}
	if n := len(b.did()); n != 1 {
		t.Fatal(n)
	}
}

func TestExpired(t *testing.T) {
	h := newHub(t)
	b := newBox(t, token(t, h, "de"), Update)
	h.online(t, "de")
	b.stop()
	k, err := h.Send("de", "", OpRestart, struct{}{}, "ali", 300*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(400 * time.Millisecond)
	if gone := h.Sweep(time.Now()); len(gone) != 0 {
		t.Fatal(gone)
	}
	if err := h.Wait(t.Context(), k, nil); err == nil || !strings.Contains(err.Error(), "nothing was done") {
		t.Fatal(err)
	}
	b.run(t)
	time.Sleep(700 * time.Millisecond)
	if len(b.did()) != 0 {
		t.Fatal("done after its time")
	}
	// silence is noticed
	b.stop()
	if gone := h.Sweep(time.Now().Add(2 * OfflineIn)); !slices.Equal(gone, []string{"de"}) || h.State("de").Online {
		t.Fatal(gone)
	}
	if _, err := h.Send("de", "", OpRestart, struct{}{}, "ali", time.Minute); err == nil {
		t.Fatal("sent to nobody")
	}
}

func TestRevokeAndRotate(t *testing.T) {
	h := newHub(t)
	b := newBox(t, token(t, h, "de"))
	h.online(t, "de")
	old, _ := Load(b.a.Path)
	if err := h.Call(t.Context(), "de", OpRotate, struct{}{}, nil, "ali", time.Minute); err != nil {
		t.Fatal(err)
	}
	until(t, "the new key", func() bool { n := h.Get().List[0]; return n.Pin != Pin(derOf(old.CertPEM)) && n.NextPin == "" })
	if _, err := Ping(t.Context(), old); !errors.As(err, &Refused{}) {
		t.Fatalf("the old key still works: %v", err)
	}
	if err := h.Call(t.Context(), "de", OpLogs, LogsIn{1}, nil, "ali", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := h.Revoke("de"); err != nil {
		t.Fatal(err)
	}
	now, _ := Load(b.a.Path)
	if _, err := Ping(t.Context(), now); !errors.As(err, &Refused{}) {
		t.Fatalf("revoked, but: %v", err)
	}
	if _, err := h.Send("de", "", OpLogs, LogsIn{1}, "ali", time.Minute); err == nil {
		t.Fatal("sent to a revoked server")
	}
	// it can come back with a new token, and only so
	if _, err := join(t, token(t, h, "de")); err != nil {
		t.Fatal(err)
	}
	if err := h.Remove("de"); err != nil || len(h.Get().List) != 0 {
		t.Fatal(err)
	}
}

func TestLeave(t *testing.T) {
	h := newHub(t)
	b := newBox(t, token(t, h, "de"))
	h.online(t, "de")
	if err := h.Call(t.Context(), "de", OpLeave, struct{}{}, nil, "ali", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := <-b.done; !errors.Is(err, ErrLeft) {
		t.Fatal(err)
	}
	if _, err := os.Stat(b.a.Path); !os.IsNotExist(err) {
		t.Fatal("its identity is still there")
	}
}

func TestMove(t *testing.T) {
	h, next := newHub(t), newHub(t)
	b := newBox(t, token(t, h, "de"), Move)
	h.online(t, "de")
	tok := token(t, next, "germany")
	bad, _ := ReadToken(tok)
	bad.Secret = strings.Repeat("b", 48)
	if err := h.Call(t.Context(), "de", OpMove, TokenIn{bad.String()}, nil, "ali", time.Minute); err == nil || !strings.Contains(err.Error(), "nothing changed") {
		t.Fatal(err)
	}
	if err := h.Call(t.Context(), "de", OpLogs, LogsIn{1}, nil, "ali", time.Minute); err != nil {
		t.Fatalf("a failed move broke the old way: %v", err)
	}
	if err := h.Call(t.Context(), "de", OpMove, TokenIn{tok}, nil, "ali", time.Minute); err != nil {
		t.Fatal(err)
	}
	until(t, "at the new center", func() bool { return len(next.State("germany").Hello.Ops) > 0 && next.State("germany").Seen > 0 })
	if err := next.Call(t.Context(), "germany", OpLogs, LogsIn{1}, nil, "sara", time.Minute); err != nil {
		t.Fatal(err)
	}
	id, _ := Load(b.a.Path)
	if !slices.Equal(id.Allow, []string{Move}) {
		t.Fatalf("the move changed what is allowed: %v", id.Allow)
	}
}

// A center that was lost and set up again from a backup, at another address.
func TestCenterRestored(t *testing.T) {
	h := newHub(t)
	b := newBox(t, token(t, h, "de"))
	h.online(t, "de")
	h.srv.CloseClientConnections()
	h.srv.Close()
	fresh := &Center{Get: h.Get, Edit: h.Edit, Logf: t.Logf}
	h.start(t, fresh)
	time.Sleep(300 * time.Millisecond)
	select {
	case err := <-b.done:
		t.Fatalf("the agent ended without its center: %v", err)
	default:
	}
	// what "fastlane node move ADDRESS" does
	if err := Edit(b.a.Path, func(id *Identity) error { id.Addrs = h.Get().Addrs; return nil }); err != nil {
		t.Fatal(err)
	}
	until(t, "it finds the new place", func() bool { return fresh.State("de").Online })
	if err := fresh.Call(t.Context(), "de", OpLogs, LogsIn{1}, nil, "ali", time.Minute); err != nil {
		t.Fatal(err)
	}
}

// ---- jobs --------------------------------------------------------------------------------

func jobs(t *testing.T, h *hub) *Jobs {
	return &Jobs{C: h.Center, Base: t.Context, Back: 700 * time.Millisecond, TunnelT: 400 * time.Millisecond, Tick: 20 * time.Millisecond}
}

func wait(t *testing.T, j *Jobs, id string) (x Job) {
	t.Helper()
	until(t, "the end of the job", func() bool {
		for _, v := range j.List() {
			if v.ID == id {
				x = v
			}
		}
		return x.Ended != 0
	})
	return x
}

func states(x Job) (s string) {
	for _, v := range x.Steps {
		s += v.State + " "
	}
	return strings.TrimSpace(s)
}

// updates makes the box a server that can be updated, unless to is broken.
func (b *box) updates(broken string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	prev := ""
	b.handle = func(op string, in any, say func(string)) (any, error) {
		b.mu.Lock()
		defer b.mu.Unlock()
		switch op {
		case OpUpdate:
			v := in.(*UpdateIn).Version
			if v == broken {
				return nil, errors.New(v + " did not stay running, so " + b.hello.Status.Version + " is back in place")
			}
			prev, b.hello.Status.Version = b.hello.Status.Version, v
		case OpRollback:
			b.hello.Status.Version = prev
		}
		// the real agent is replaced with the program
		b.a.mu.Lock()
		b.a.Version = b.hello.Status.Version
		b.a.hello = b.hello
		b.a.mu.Unlock()
		return Text{"ok"}, nil
	}
}

func (b *box) version() string { b.mu.Lock(); defer b.mu.Unlock(); return b.hello.Status.Version }

func TestGroupUpdate(t *testing.T) {
	h := newHub(t)
	var l []*box
	for _, n := range []string{"a", "b", "c", "d"} {
		b := newBox(t, token(t, h, n), Update)
		b.updates(map[string]string{"c": "v1.6.0"}[n])
		l = append(l, b)
	}
	h.online(t, "a", "b", "c", "d")
	j := jobs(t, h)
	in := JobIn{ID: "one", Kind: "update", Nodes: []string{"d", "c", "b", "a", "a"}, Version: "v1.6.0"}
	if _, err := j.Start(in, "ali"); err != nil {
		t.Fatal(err)
	}
	if x, err := j.Start(in, "ali"); err != nil || x.ID != "one" || len(j.List()) != 1 {
		t.Fatalf("the same job twice: %v", err)
	}
	if _, err := j.Start(JobIn{Kind: OpTune, Nodes: []string{"d"}}, "ali"); !errors.Is(err, errBusy) {
		t.Fatal(err)
	}
	x := wait(t, j, "one")
	if states(x) != "undone undone failed skipped" || !strings.Contains(x.Error, "went back") {
		t.Fatalf("%s: %s", states(x), x.Error)
	}
	for i, b := range l {
		if b.version() != "v1.5.0" {
			t.Fatalf("%d has %s", i, b.version())
		}
	}
	if d := l[3].did(); len(d) != 0 {
		t.Fatalf("the last one was touched: %v", d)
	}
	// the broken version is kept where it works if that was asked for
	j.Start(JobIn{ID: "two", Kind: "update", Nodes: []string{"a", "c"}, Version: "v1.6.0", Keep: true}, "ali")
	if x := wait(t, j, "two"); states(x) != "done failed" || l[0].version() != "v1.6.0" {
		t.Fatalf("%s %s", states(x), x.Error)
	}
	j.Start(JobIn{ID: "three", Kind: "update", Nodes: []string{"a", "b"}, Version: "v1.6.0"}, "ali")
	if x := wait(t, j, "three"); states(x) != "skipped done" || x.State != "done" {
		t.Fatalf("%s %s", states(x), x.Error)
	}
	for _, in := range []JobIn{{Kind: "update", Nodes: []string{"a"}, Version: "latest"}, {Kind: "update", Nodes: []string{"nobody"}, Version: "v1.6.0"}, {Kind: "update", Version: "v1.6.0"}, {Kind: "sh", Nodes: []string{"a"}}} {
		if _, err := j.Start(in, "ali"); err == nil {
			t.Errorf("%+v was started", in)
		}
	}
}

// An update after which the server does not come back.
func TestUpdateLost(t *testing.T) {
	h := newHub(t)
	a, b := newBox(t, token(t, h, "a"), Update), newBox(t, token(t, h, "b"), Update)
	a.updates("")
	h.online(t, "a", "b")
	j := jobs(t, h)
	j.Start(JobIn{ID: "x", Kind: "update", Nodes: []string{"a", "b"}, Version: "v1.6.0"}, "ali")
	x := wait(t, j, "x")
	if states(x) != "undone undone" || !strings.Contains(x.Error, "did not come back") || a.version() != "v1.5.0" {
		t.Fatalf("%s: %s", states(x), x.Error)
	}
	if d := b.did(); !slices.Equal(d, []string{OpUpdate, OpRollback}) {
		t.Fatal(d)
	}
}

func inviteOf(t *testing.T) string {
	return config.EncodeInvite(config.Exit{Name: "x", Host: "192.0.2.1", Index: 3, ID: config.Identity{Name: "node-ir", CertPin: "abcd"}, Carriers: []config.Carrier{{Name: "fastlane", Short: "fl", Proto: "fastlane", Wire: "udp", Port: 5353, Subnet: "10.77.3.0/30"}}})
}

func TestTunnel(t *testing.T) {
	h := newHub(t)
	exit, entry := newBox(t, token(t, h, "de"), Tunnels), newRoleBox(t, "entry", token(t, h, "ir"), Tunnels)
	inv, up := inviteOf(t), atomic.Bool{}
	exit.mu.Lock()
	exit.handle = func(op string, in any, _ func(string)) (any, error) {
		if op == OpInviteAdd {
			if i := in.(*InviteIn); i.Name != "node-ir" || i.PublicIP != "127.0.0.1" {
				return nil, fmt.Errorf("%+v", i)
			}
			return Invite{Invite: inv, Made: true}, nil
		}
		return Text{}, nil
	}
	exit.mu.Unlock()
	entry.mu.Lock()
	entry.handle = func(op string, in any, _ func(string)) (any, error) {
		switch op {
		case OpExitAdd:
			return Made{true}, nil
		case OpExitState:
			if up.Load() {
				return ExitState{Health: "ok", Up: []string{"fastlane"}}, nil
			}
			return ExitState{Health: "down"}, nil
		case OpExitRemove:
			if r := in.(*RemoveIn); r.Pin != "" && r.Pin != "abcd" {
				return nil, errors.New("another exit")
			}
		}
		return Text{}, nil
	}
	entry.mu.Unlock()
	until(t, "roles", func() bool { return h.State("ir").Hello.Status.Role == "entry" })
	h.online(t, "de")
	j := jobs(t, h)
	in := JobIn{ID: "t1", Kind: "tunnel", Entry: "ir", Exit: "de", Name: "de"}
	if _, err := j.Start(in, "ali"); err == nil {
		t.Fatal("an empty server became an exit without an address")
	}
	in.Host, in.Index = "192.0.2.1", 3
	if _, err := j.Start(in, "ali"); err != nil {
		t.Fatal(err)
	}
	if x := wait(t, j, "t1"); states(x) != "done undone undone failed" || !strings.Contains(x.Error, "as they were") {
		t.Fatalf("%s: %s", states(x), x.Error)
	}
	up.Store(true)
	in.ID = "t2"
	j.Start(in, "ali")
	if x := wait(t, j, "t2"); states(x) != "done done done done" || x.State != "done" {
		t.Fatalf("%s: %s", states(x), x.Error)
	}
	j.Start(JobIn{ID: "t3", Kind: "untunnel", Entry: "ir", Exit: "de", Name: "de"}, "ali")
	if x := wait(t, j, "t3"); states(x) != "done done" {
		t.Fatalf("%s: %s", states(x), x.Error)
	}
	for _, in := range []JobIn{{Kind: "tunnel", Entry: "de", Exit: "ir", Name: "x"}, {Kind: "tunnel", Entry: "ir", Exit: "ir", Name: "x"}, {Kind: "tunnel", Exit: "de", Name: "x", Host: "192.0.2.1", Index: 1}} {
		if _, err := j.Start(in, "ali"); err == nil {
			t.Errorf("%+v was started", in)
		}
	}
}

func FuzzReadToken(f *testing.F) {
	crt, _, _ := NewCert("x.net")
	f.Add(Token{Addrs: []string{"192.0.2.1:2244"}, SNI: "x.net", Cert: derOf(crt), Name: "de", Secret: strings.Repeat("a", 48), Until: 1}.String())
	f.Add("FLN1:")
	f.Fuzz(func(t *testing.T, s string) {
		k, err := ReadToken(s)
		if err != nil {
			return
		}
		if k2, err := ReadToken(k.String()); err != nil || k2.Secret != k.Secret || CheckAddrs(k.Addrs) != nil {
			t.Fatal(err)
		}
	})
}

func FuzzRead(f *testing.F) {
	for _, op := range Ops() {
		f.Add(op, `{"Name":"a"}`)
	}
	f.Fuzz(func(t *testing.T, op, in string) {
		v, err := Read(op, json.RawMessage(in))
		if err == nil && (v == nil || GroupOf(op) == "") {
			t.Fatal(op, in)
		}
	})
}

// A command can come with the very first answer after the agent started: where
// that answer came from is known by then.
func TestFirstAnswerHasCommand(t *testing.T) {
	h := newHub(t)
	b := newBox(t, token(t, h, "de"), Update)
	h.online(t, "de")
	do := b.a.Do
	bases := make(chan string, 1)
	for range 3 {
		b.stop()
		b.a.Do = func(ctx context.Context, op string, in any, l *Link, say func(string)) (any, error) {
			bases <- l.Base
			return do(ctx, op, in, l, say)
		}
		b.a.addr = "" // as in a new process
		b.a.Logf = func(f string, _ ...any) {
			if strings.HasPrefix(f, "connected") { // a slow journal
				time.Sleep(50 * time.Millisecond)
			}
		}
		b.a.starts = nil
		c, err := h.Send("de", "", OpLogs, LogsIn{7}, "ali", time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		b.run(t)
		if base := <-bases; base == "https://" || base == "" {
			t.Fatalf("no address: %q", base)
		}
		if err := h.Wait(t.Context(), c, nil); err != nil {
			t.Fatal(err)
		}
	}
}
