package manage

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
)

type fakeRun struct {
	mu  sync.Mutex
	run map[string]config.ServerCarrier
	log []string
}

func (f *fakeRun) Start(c config.ServerCarrier) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.run[c.Name] = c
	f.log = append(f.log, "+"+c.Name)
	return nil
}
func (f *fakeRun) Stop(n string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.run, n)
	f.log = append(f.log, "-"+n)
}
func (f *fakeRun) Note(n string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.run[n]; !ok {
		return "not started"
	}
	return ""
}
func (f *fakeRun) SetEntry(ip, ip6 string) {}
func (f *fakeRun) names() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var l []string
	for n := range f.run {
		l = append(l, n)
	}
	slices.Sort(l)
	return strings.Join(l, " ")
}

type rig struct {
	t    *testing.T
	a    *Agent
	run  *fakeRun
	path string
	fire func() // the dead-man timer
	wait time.Duration
}

func newRig(t *testing.T, templates ...string) *rig {
	s := &config.Server{Index: 3, Host: "198.51.100.1", Manage: true, Clients: []config.Identity{{Name: "tehran", CertPin: "pin", PublicIP: "203.0.113.9"}}}
	r := &rig{t: t, run: &fakeRun{run: map[string]config.ServerCarrier{}}, path: filepath.Join(t.TempDir(), "c.json")}
	for i, n := range templates {
		tp, ok := carrier.Template(n)
		if !ok {
			t.Fatal("no template", n)
		}
		c := config.ServerCarrier{Carrier: config.Carrier{Name: tp.Name, Short: tp.Short, Proto: tp.Proto, Wire: tp.Wire, Port: tp.Port, Subnet: carrier.SubnetFor(3, i)}}
		if err := carrier.Make(&c, carrier.Spec{SNI: "www.example.com"}, s.Host, 3); err != nil {
			t.Fatal(err)
		}
		if c.Risk() != "" {
			s.Approved = s.Approved.Set(c.Carrier, true, "test")
		}
		s.Carriers = append(s.Carriers, c)
		r.run.run[c.Name] = c
	}
	f := config.New("exit")
	f.Server = s
	if err := f.Save(r.path); err != nil {
		t.Fatal(err)
	}
	r.a = NewAgent(r.path, t.Logf)
	r.a.pause = 0
	r.a.Preflight = func(proto, wire string) error { return nil }
	r.a.after = func(d time.Duration, f func()) func() bool {
		r.wait, r.fire = d, f
		return func() bool { r.fire = nil; return true }
	}
	f, err := config.Load(r.path)
	if err != nil {
		t.Fatal(err)
	}
	r.a.Attach(f.Server, r.run, nil)
	return r
}

func (r *rig) ask(op string, in, out any) error { return r.via("fastlane", op, in, out) }

func (r *rig) via(name, op string, in, out any) error {
	r.t.Helper()
	b, _ := json.Marshal(in)
	c := config.Carrier{Name: name, Proto: "fastlane"}
	if name == "gre" {
		c.Proto = "gre"
	}
	got, known, err := r.a.Handle(c, "pin", "carriers."+op, b)
	if !known {
		r.t.Fatal("unknown op", op)
	}
	if err != nil {
		return err
	}
	b, _ = json.Marshal(got)
	if out != nil {
		return json.Unmarshal(b, out)
	}
	return nil
}

func (r *rig) list() (l List) {
	r.t.Helper()
	if err := r.ask("list", nil, &l); err != nil {
		r.t.Fatal(err)
	}
	return l
}

func (r *rig) prepare(c Change) (Prepared, error) {
	r.t.Helper()
	if c.Version == "" {
		c.Version = r.list().Version
	}
	var p Prepared
	err := r.ask("prepare", c, &p)
	r.settle()
	return p, err
}

// settle waits for the steps that follow an answer.
func (r *rig) settle() {
	r.a.mu.Lock()
	ch := r.a.prev
	r.a.mu.Unlock()
	if ch != nil {
		<-ch
	}
}

func (r *rig) saved() string {
	f, err := config.Load(r.path)
	if err != nil {
		r.t.Fatal(err)
	}
	return strings.Join(names(f.Server.Carriers), " ")
}

func (r *rig) want(run, saved string) {
	r.t.Helper()
	r.settle()
	if got := r.run.names(); got != run {
		r.t.Errorf("run: %s, want %s", got, run)
	}
	if got := r.saved(); got != saved {
		r.t.Errorf("saved: %s, want %s", got, saved)
	}
}

type id struct {
	ID string `json:"id"`
}

func add(tp string, port int) Change {
	return Change{Kind: "add", New: &New{Spec: carrier.Spec{Template: tp, Port: port}}}
}

func TestConfirm(t *testing.T) {
	r := newRig(t, "fastlane", "ssh")
	p, err := r.prepare(add("sayeh", 0))
	if err != nil {
		t.Fatal(err)
	}
	if r.wait != DefaultSecs*time.Second || len(p.Start) != 1 || p.Start[0].ServerPub == "" {
		t.Errorf("%v %+v", r.wait, p)
	}
	n := p.Start[0].Name
	r.want("fastlane "+n+" ssh", "fastlane ssh")
	if err := r.ask("confirm", id{p.ID}, nil); err != nil {
		t.Fatal(err)
	}
	r.want("fastlane "+n+" ssh", "fastlane ssh "+n)
	if err := r.ask("confirm", id{p.ID}, nil); err != nil {
		t.Error("a second confirmation:", err)
	}
	l := r.list()
	if l.Version != p.Version || len(l.History) != 1 || l.History[0].By != "tehran" || l.Pending != "" || !l.Last.OK {
		t.Errorf("%+v", l)
	}

	// and back, by hand
	b, err := r.prepare(Change{Kind: "back", Back: l.History[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	r.want("fastlane ssh", "fastlane ssh "+n)
	if err := r.ask("confirm", id{b.ID}, nil); err != nil {
		t.Fatal(err)
	}
	r.want("fastlane ssh", "fastlane ssh")
}

func TestNotConfirmed(t *testing.T) {
	r := newRig(t, "fastlane", "ssh")
	port := r.a.s.Carriers[1].Port
	p, err := r.prepare(Change{Kind: "replace", Name: "ssh", New: &New{Spec: carrier.Spec{Template: "ssh", Port: port}}})
	if err != nil {
		t.Fatal(err)
	}
	r.want("fastlane ssh-2", "fastlane ssh") // the same port: the old one had to go for the trial
	r.fire()
	r.want("fastlane ssh", "fastlane ssh")
	if err := r.ask("confirm", id{p.ID}, nil); err == nil {
		t.Error("a late confirmation was taken")
	}
	r.want("fastlane ssh", "fastlane ssh")
	if l := r.list(); l.Last == nil || l.Last.OK || !strings.Contains(l.Last.Why, "not confirmed") {
		t.Errorf("%+v", l.Last)
	}
}

func TestReplaceKeepsOld(t *testing.T) {
	r := newRig(t, "fastlane", "ssh")
	p, err := r.prepare(Change{Kind: "replace", Name: "ssh", New: &New{Spec: carrier.Spec{Template: "ssh", Port: 2222}}, Secs: 5})
	if err != nil {
		t.Fatal(err)
	}
	if p.Secs != minSecs {
		t.Error("secs", p.Secs)
	}
	r.want("fastlane ssh ssh-2", "fastlane ssh")
	if err := r.ask("confirm", id{p.ID}, nil); err != nil {
		t.Fatal(err)
	}
	r.want("fastlane ssh-2", "fastlane ssh-2")
}

func TestRemoveOffOn(t *testing.T) {
	r := newRig(t, "fastlane", "ssh", "gre")
	for _, c := range []struct {
		do         Change
		run, saved string
	}{
		{Change{Kind: "off", Name: "ssh"}, "fastlane gre", "fastlane gre"},
		{Change{Kind: "on", Name: "ssh"}, "fastlane gre ssh", "fastlane ssh gre"},
		{Change{Kind: "remove", Name: "ssh"}, "fastlane gre", "fastlane gre"},
	} {
		p, err := r.prepare(c.do)
		if err != nil {
			t.Fatal(c.do, err)
		}
		if err := r.ask("confirm", id{p.ID}, nil); err != nil {
			t.Fatal(err)
		}
		r.want(c.run, c.saved)
	}
	// only a tunnel without encryption would be left
	if _, err := r.prepare(Change{Kind: "off", Name: "fastlane"}); err == nil {
		t.Error("the last encrypted tunnel was turned off")
	}
	r.want("fastlane gre", "fastlane gre")
}

func wssNew(path, host string) Change {
	return Change{Kind: "add", New: &New{Spec: carrier.Spec{Template: "web-wss", SNI: "www.example.com", Path: path, HTTPHost: host}}}
}

func TestAddWSS(t *testing.T) {
	for _, c := range []Change{wssNew("", ""), wssNew("/live/feed_1", "cdn.example.com")} {
		r := newRig(t, "fastlane", "ssh")
		p, err := r.prepare(c)
		if err != nil {
			t.Fatal(err)
		}
		x, n := p.Start[0], c.New
		if x.Port != 8443 || x.SNI != n.SNI || x.HTTPHost != n.HTTPHost || n.Path != "" && x.Path != n.Path || len(x.Path) < 10 {
			t.Errorf("%+v", x)
		}
		if err := x.Check(); err != nil {
			t.Error(err)
		}
		for what, f := range map[string]func(*config.Carrier){
			"path":   func(c *config.Carrier) { c.Path = "" },
			"line":   func(c *config.Carrier) { c.Path = "/a\n" },
			"host":   func(c *config.Carrier) { c.HTTPHost = "a\r\nb" },
			"pin":    func(c *config.Carrier) { c.ServerPin = "" },
			"secret": func(c *config.Carrier) { c.Secret = "" },
			"port":   func(c *config.Carrier) { c.Port = 0 },
		} {
			y := x
			f(&y)
			if y.Check() == nil {
				t.Error("an invite without a good", what, "was taken")
			}
		}
	}
}

func TestRefused(t *testing.T) {
	r := newRig(t, "fastlane", "ssh")
	v := r.list().Version
	for name, c := range map[string]Change{
		"old version":    {Version: "0011223344556677", Kind: "remove", Name: "ssh"},
		"no carrier":     {Kind: "remove", Name: "x"},
		"no kind":        {Kind: "shell", Name: "ssh"},
		"no template":    add("; reboot", 0),
		"port in use":    add("ssh", r.a.s.Carriers[1].Port),
		"bad port":       add("ssh", 70000),
		"no site":        add("web-tls", 0),
		"wss, no site":   add("web-wss", 0),
		"bad path":       wssNew("/a b", ""),
		"path, line end": wssNew("/a\r\nX: y", ""),
		"path up":        wssNew("/../a", ""),
		"bad Host":       wssNew("", "x y"),
		"path of ssh":    {Kind: "add", New: &New{Spec: carrier.Spec{Template: "ssh", Path: "/a"}}},
		"not accepted":   add("gre", 0),
		"via itself":     {Kind: "remove", Name: "fastlane"},
		"empty":          {Kind: "add"},
		"unknown past":   {Kind: "back", Back: "zz"},
		"already on":     {Kind: "on", Name: "ssh"},
		"replace no new": {Kind: "replace", Name: "ssh"},
	} {
		if _, err := r.prepare(c); err == nil {
			t.Errorf("%s: accepted", name)
			r.fire()
		} else {
			t.Log(name+":", err)
		}
	}
	r.want("fastlane ssh", "fastlane ssh")
	if r.list().Version != v {
		t.Error("the version moved")
	}
	if err := r.via("gre", "list", nil, nil); err == nil {
		t.Error("keys were given out over an unencrypted tunnel")
	}
	if err := r.ask("confirm", id{"abcd"}, nil); err == nil {
		t.Error("confirmed something unknown")
	}
	r.a.s.Manage = false
	if l := r.list(); l.On || l.Carriers != nil || l.Version != "" {
		t.Errorf("not allowed, but %+v", l)
	}
	if _, err := r.prepare(Change{Version: v, Kind: "remove", Name: "ssh"}); err == nil {
		t.Error("changed without permission")
	}
}

func TestLock(t *testing.T) {
	r := newRig(t, "fastlane", "ssh")
	if _, err := r.prepare(add("sayeh", 0)); err != nil {
		t.Fatal(err)
	}
	if _, err := r.prepare(Change{Kind: "remove", Name: "ssh"}); err == nil || !strings.Contains(err.Error(), "on trial") {
		t.Error(err)
	}
	r.fire()
	if _, err := r.prepare(Change{Kind: "remove", Name: "ssh"}); err != nil {
		t.Error(err)
	}
	var wg sync.WaitGroup
	r.fire()
	got := make(chan string, 8)
	v := r.list().Version
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b, _ := json.Marshal(Change{Version: v, Kind: "remove", Name: "ssh"})
			if p, _, err := r.a.Handle(config.Carrier{Name: "fastlane", Proto: "fastlane"}, "pin", "carriers.prepare", b); err == nil {
				got <- p.(Prepared).ID
			}
		}()
	}
	wg.Wait()
	if len(got) != 1 {
		t.Errorf("%d changes at the same time", len(got))
	}
}

func TestSaveFails(t *testing.T) {
	r := newRig(t, "fastlane", "ssh")
	p, err := r.prepare(add("sayeh", 0))
	if err != nil {
		t.Fatal(err)
	}
	r.a.Save = func(*config.File) error { return errors.New("disk full") }
	if err := r.ask("confirm", id{p.ID}, nil); err == nil || !strings.Contains(err.Error(), "disk full") {
		t.Error(err)
	}
	r.want("fastlane ssh", "fastlane ssh")
}

// A config that was edited on the exit meanwhile is not overwritten.
func TestEditedMeanwhile(t *testing.T) {
	r := newRig(t, "fastlane", "ssh")
	p, err := r.prepare(add("sayeh", 0))
	if err != nil {
		t.Fatal(err)
	}
	f, _ := config.Load(r.path)
	f.Server.Carriers = f.Server.Carriers[:1]
	f.Save(r.path)
	if err := r.ask("confirm", id{p.ID}, nil); err == nil {
		t.Error("saved over an edited config")
	}
	if r.saved() != "fastlane" {
		t.Error(r.saved())
	}
}

func TestRestartDropsTrial(t *testing.T) {
	r := newRig(t, "fastlane", "ssh")
	p, err := r.prepare(add("sayeh", 0))
	if err != nil {
		t.Fatal(err)
	}
	r.a.Detach()
	if r.fire != nil {
		t.Error("the timer still runs")
	}
	if _, _, err := r.a.Handle(config.Carrier{Name: "fastlane"}, "pin", "carriers.list", nil); err == nil {
		t.Error("answers without carriers")
	}
	f, _ := config.Load(r.path)
	r.a.Attach(f.Server, r.run, nil)
	if err := r.ask("confirm", id{p.ID}, nil); err == nil {
		t.Error("confirmed after a restart")
	}
}

// The last step of a run that was reloaded says nothing about the next one.
func TestLateStep(t *testing.T) {
	r := newRig(t, "fastlane", "ssh")
	r.a.Detach()
	f, _ := config.Load(r.path)
	var old, next atomic.Int32
	r.a.Attach(f.Server, r.run, func([]config.ServerCarrier) { old.Add(1) })
	r.a.pause = 50 * time.Millisecond
	c := add("sayeh", 0)
	c.Version = r.list().Version
	if err := r.ask("prepare", c, nil); err != nil {
		t.Fatal(err)
	}
	r.a.Detach()
	r.a.Attach(f.Server, &fakeRun{run: map[string]config.ServerCarrier{}}, func([]config.ServerCarrier) { next.Add(1) })
	r.settle()
	if old.Load()+next.Load() != 0 {
		t.Errorf("told %d and %d times", old.Load(), next.Load())
	}
}

// Every kind that needs no person's answer can be added, and all fit together.
func TestAllKinds(t *testing.T) {
	r := newRig(t, "fastlane")
	for _, tp := range config.Catalog {
		c := add(tp.Name, 0)
		c.New.SNI, c.New.ExitV6, c.New.EntryIP6 = "www.example.com", "2001:db8::1", "2001:db8::2"
		c.New.SpoofEntry, c.New.SpoofExit = "192.0.2.1", "192.0.2.2"
		c.New.Accept = config.Carrier{Proto: tp.Proto, Wire: tp.Wire}.Risk()
		p, err := r.prepare(c)
		if err != nil {
			t.Logf("%s: %v", tp.Name, err)
			continue
		}
		if err := r.ask("confirm", id{p.ID}, nil); err != nil {
			t.Errorf("%s: %v", tp.Name, err)
		}
		r.settle()
	}
	f, err := config.Load(r.path)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(f.Server.Carriers); n < len(config.Catalog)-2 {
		t.Errorf("only %d carriers: %v", n, names(f.Server.Carriers))
	}
	if len(f.Server.History) != keepHistory {
		t.Error("history", len(f.Server.History))
	}
}

// A link is no tunnel: the last one that is must stay, and nothing is asked
// through a link.
func TestLinks(t *testing.T) {
	r := newRig(t, "fastlane", "frp", "link-gre")
	if _, err := r.prepare(Change{Kind: "remove", Name: "frp", Version: r.list().Version}); err != nil {
		t.Fatal(err)
	}
	r.fire()
	r = newRig(t, "fastlane", "link-gre")
	if _, err := r.prepare(Change{Kind: "remove", Name: "fastlane", Version: r.list().Version}); err == nil || !strings.Contains(err.Error(), "encrypted tunnel has to stay") {
		t.Errorf("only a link is left: %v", err)
	}
	if _, _, err := r.a.Handle(config.Carrier{Name: "link-gre", Proto: config.LinkProto, Wire: "gre"}, "pin", "carriers.list", nil); err == nil {
		t.Error("answers through a link")
	}
	p, err := r.prepare(Change{Kind: "add", Version: r.list().Version, New: &New{Spec: carrier.Spec{Template: "link-wss", SNI: "www.example.com"}}})
	if err != nil || len(p.Start) != 1 || p.Start[0].Wire != "wss" || p.Start[0].Path == "" {
		t.Errorf("%+v %v", p.Start, err)
	}
}
