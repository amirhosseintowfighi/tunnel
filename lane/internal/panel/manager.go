// Package panel holds the entry-side runtime (one supervisor per exit) and the
// web panel that controls it.
package panel

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"lane/internal/config"
	"lane/internal/dnsfo"
	"lane/internal/forward"
	"lane/internal/metrics"
	"lane/internal/notify"
	"lane/internal/ops"
	"lane/internal/sup"
	"lane/internal/sysinfo"
)

// Ring keeps the last N log lines for the panel.
type Ring struct {
	mu    sync.Mutex
	lines []string
	n     int
}

func NewRing(n int) *Ring { return &Ring{n: n} }

func (r *Ring) Add(s string) {
	r.mu.Lock()
	r.lines = append(r.lines, time.Now().Format("15:04:05 ")+strings.TrimRight(s, "\n"))
	if len(r.lines) > r.n {
		r.lines = r.lines[len(r.lines)-r.n:]
	}
	r.mu.Unlock()
}

func (r *Ring) Lines() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.lines...)
}

type runner struct {
	s      *sup.Sup
	cancel context.CancelFunc
	done   chan struct{}
}

// live is what the 10-second sampler knows about one exit.
type live struct {
	RxBps, TxBps float64
	devs         map[string][2]int64
	up           bool
	active       string
	quota        string // month in which the monthly quota closed the exit
}

type Manager struct {
	path, statusDir string
	logf            func(string, ...any)

	mu    sync.Mutex
	runMu sync.Mutex // starting and stopping supervisors, one change at a time
	ctx   context.Context
	f     *config.File
	runs  map[string]*runner

	Met   *metrics.Store
	Fwd   *forward.Engine
	Sys   *sysinfo.Sampler
	Note  *notify.Sender
	Jobs  *Jobs
	start time.Time

	lmu       sync.Mutex
	lv        map[string]*live
	fwdClosed map[int]string
	fwdRoute  map[int]forward.Route
	limitsSig string
	limitMu   sync.Mutex
	applyMu   sync.Mutex
	lastSave  time.Time
	dataDir   string
	pool      pools
	poolView  map[int][]MemberView
	docs      doctors
	dns       *dnsfo.Manager
}

// DataDir is where history and port usage are kept.
const DataDir = "/var/lib/fastlane"

func NewManager(path, statusDir string, f *config.File, logf func(string, ...any)) *Manager {
	return NewManagerIn(path, statusDir, DataDir, f, logf)
}

func NewManagerIn(path, statusDir, dataDir string, f *config.File, logf func(string, ...any)) *Manager {
	host, _ := os.Hostname()
	m := &Manager{path: path, statusDir: statusDir, f: f, logf: logf, runs: map[string]*runner{},
		Met: metrics.New(filepath.Join(dataDir, "metrics.gob.gz")), Fwd: forward.New(filepath.Join(dataDir, "forwards.json")),
		Sys: sysinfo.NewSampler(ops.DefaultIface), Note: notify.New(host, logf), Jobs: NewJobs(), start: time.Now(),
		lv: map[string]*live{}, fwdClosed: map[int]string{}, fwdRoute: map[int]forward.Route{}, dataDir: dataDir}
	m.configureNotify()
	return m
}

func (m *Manager) configureNotify() {
	var h *notify.Webhook
	var t *notify.Telegram
	if p := m.Client().Panel; p != nil {
		if p.Webhook != nil && p.Webhook.URL != "" {
			h = &notify.Webhook{URL: p.Webhook.URL, Secret: p.Webhook.Secret}
		}
		if p.Telegram != nil && p.Telegram.BotToken != "" {
			t = &notify.Telegram{Token: p.Telegram.BotToken, Chat: p.Telegram.ChatID, Lang: p.Telegram.Lang}
			if p.Telegram.Bot {
				for _, u := range p.Telegram.Users {
					if !u.Muted {
						t.Extra = append(t.Extra, strconv.FormatInt(u.ID, 10))
					}
				}
			}
		}
	}
	m.Note.Configure(h, t)
}

// context is the manager's lifetime (set by Start).
func (m *Manager) context() context.Context {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ctx == nil {
		return context.Background()
	}
	return m.ctx
}

func (m *Manager) Start(ctx context.Context) {
	m.mu.Lock()
	m.ctx = ctx
	exits := append([]config.Exit(nil), m.f.Client.Exits...)
	m.mu.Unlock()
	for _, e := range exits {
		m.applyExit(e.Name)
	}
	m.Sys.Sample()
	m.applyForwards()
	go m.loop(ctx)
	go m.poolLoop(ctx)
	if d := m.f.Client.DNS; d != nil && d.Token != "" && d.Zone != "" && d.Record != "" && len(d.Targets) > 0 {
		dns := dnsfo.New(*d, m.targetUp)
		m.mu.Lock()
		m.dns = dns
		m.mu.Unlock()
		go func() {
			// the tunnels need a while to come up: until then this server
			// would look down and the record would move away for nothing
			select {
			case <-ctx.Done():
			case <-time.After(45 * time.Second):
				dns.Run(ctx, m.logf)
			}
		}()
	}
}

// DNSStatus reports the Cloudflare failover state, or ok=false when it is off.
func (m *Manager) DNSStatus() (dnsfo.Status, bool) {
	m.mu.Lock()
	d := m.dns
	m.mu.Unlock()
	if d == nil {
		return dnsfo.Status{}, false
	}
	return d.Status(), true
}

// dnsView is the failover state for the overview, nil when it is off.
func (m *Manager) dnsView() any {
	if st, ok := m.DNSStatus(); ok {
		return st
	}
	return nil
}

// targetUp is the health check of the DNS failover. This server cannot dial
// its own forwarded ports (their rules apply to packets that arrive from
// outside), so for its own address it looks at the port's state instead.
func (m *Manager) targetUp(ctx context.Context, target string, port int, timeout time.Duration) bool {
	if m.isSelf(target) {
		for _, f := range m.Client().Forwards {
			rs, err := forward.ParsePorts(f.Ports)
			if err != nil || f.Proto == "udp" || !inRanges(rs, port) {
				continue
			}
			// an exit that is changing carriers gets the usual timeout
			for end := time.Now().Add(timeout); ; {
				m.lmu.Lock()
				rt, closed := m.fwdRoute[f.ID], m.fwdClosed[f.ID]
				m.lmu.Unlock()
				if closed == "" && (rt.Peer != "" || len(rt.Targets) > 0) {
					return true
				}
				if closed != "" || time.Now().After(end) || ctx.Err() != nil {
					return false
				}
				time.Sleep(200 * time.Millisecond)
			}
		}
	}
	return dnsfo.TCPHealth(ctx, target, port, timeout)
}

// isSelf reports whether target is one of this server's addresses. Behind a
// provider's NAT the public one is on no interface, but the exits know it.
func (m *Manager) isSelf(target string) bool {
	ip := net.ParseIP(target)
	if ip == nil {
		return false
	}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.Equal(ip) {
			return true
		}
	}
	for _, e := range m.Client().Exits {
		if ip.Equal(net.ParseIP(e.ID.PublicIP)) || ip.Equal(net.ParseIP(e.ID.PublicIP6)) {
			return true
		}
	}
	return false
}

// applyExit makes an exit run, or not, as its settings say, restarting it if
// it runs. Every start and stop goes through here, so two changes at once can
// never leave two supervisors on the same tunnels.
func (m *Manager) applyExit(name string) {
	m.runMu.Lock()
	defer m.runMu.Unlock()
	m.stopExit(name)
	if e, ok := m.exitCfg(name); ok && !e.Disabled && !m.quotaClosed(name) {
		m.startExit(e)
	}
}

func (m *Manager) startExit(e config.Exit) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ctx == nil {
		return
	}
	s := sup.New(cloneClient(*m.f.Client), e, m.statusDir, m.logf)
	s.OnSwitch = func() { m.applyForwards() }
	ctx, cancel := context.WithCancel(m.ctx)
	r := &runner{s: s, cancel: cancel, done: make(chan struct{})}
	m.runs[e.Name] = r
	go func() { defer close(r.done); s.Run(ctx) }()
}

func (m *Manager) stopExit(name string) {
	m.mu.Lock()
	r := m.runs[name]
	delete(m.runs, name)
	m.mu.Unlock()
	if r != nil {
		r.cancel()
		<-r.done
	}
}

// Wait blocks until every supervisor has stopped, then saves history.
func (m *Manager) Wait() {
	for {
		m.mu.Lock()
		var r *runner
		for _, x := range m.runs {
			r = x
			break
		}
		m.mu.Unlock()
		if r == nil {
			break
		}
		<-r.done
		m.mu.Lock()
		for k, x := range m.runs {
			if x == r {
				delete(m.runs, k)
			}
		}
		m.mu.Unlock()
	}
	m.Fwd.Poll()
	m.Met.Save()
	m.Fwd.Save()
	forward.Remove()
	exec.Command("nft", "delete", "table", "ip", "fastlane_limits").Run()
}

func (m *Manager) Sup(name string) (*sup.Sup, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.runs[name]
	if !ok {
		return nil, fmt.Errorf("exit %q is not running", name)
	}
	return r.s, nil
}

// States returns the supervisors' snapshots in config order.
func (m *Manager) States() []sup.State {
	m.mu.Lock()
	var ss []*sup.Sup
	for _, e := range m.f.Client.Exits {
		if r, ok := m.runs[e.Name]; ok {
			ss = append(ss, r.s)
		}
	}
	m.mu.Unlock()
	out := make([]sup.State, 0, len(ss))
	for _, s := range ss {
		out = append(out, s.Snapshot())
	}
	return out
}

func (m *Manager) state(name string) (sup.State, bool) {
	m.mu.Lock()
	r, ok := m.runs[name]
	m.mu.Unlock()
	if !ok {
		return sup.State{}, false
	}
	return r.s.Snapshot(), true
}

func (m *Manager) Client() config.Client {
	m.mu.Lock()
	defer m.mu.Unlock()
	return cloneClient(*m.f.Client)
}

// cloneClient copies the lists that are changed in place, so that a caller can
// read them without the lock.
func cloneClient(c config.Client) config.Client {
	c.Exits = slices.Clone(c.Exits)
	c.Forwards = slices.Clone(c.Forwards)
	for i := range c.Forwards {
		c.Forwards[i].Members = slices.Clone(c.Forwards[i].Members)
	}
	if c.Panel != nil {
		p := clonePanel(*c.Panel)
		c.Panel = &p
	}
	return c
}

func clonePanel(p config.Panel) config.Panel {
	p.Tokens, p.Users, p.Remotes, p.Recovery = slices.Clone(p.Tokens), slices.Clone(p.Users), slices.Clone(p.Remotes), slices.Clone(p.Recovery)
	if p.Telegram != nil {
		t := *p.Telegram
		t.Users = slices.Clone(t.Users)
		p.Telegram = &t
	}
	if p.Webhook != nil {
		w := *p.Webhook
		p.Webhook = &w
	}
	if p.Backup != nil {
		b := *p.Backup
		p.Backup = &b
	}
	return p
}

// File returns a deep-enough copy of the whole config (for backups).
func (m *Manager) File() config.File {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := *m.f
	c := cloneClient(*m.f.Client)
	f.Client = &c
	return f
}

// Secure moves the secrets out of the main config file (see config.Secure).
func (m *Manager) Secure() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.f.Schema >= config.SchemaSecrets {
		return nil
	}
	m.f.Schema = config.SchemaSecrets
	if err := m.save(); err != nil {
		m.f.Schema = 0
		return err
	}
	return nil
}

func (m *Manager) save() error { return m.f.Save(m.path) }

// Update changes the config under the lock and saves it.
func (m *Manager) Update(fn func(c *config.Client) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := fn(m.f.Client); err != nil {
		return err
	}
	return m.save()
}

func (m *Manager) exitCfg(name string) (config.Exit, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.f.Client.Exits {
		if e.Name == name {
			return e, true
		}
	}
	return config.Exit{}, false
}

// AddExit validates an invite-derived exit, stores it and starts it.
func (m *Manager) AddExit(e config.Exit) error {
	if !config.NameRe.MatchString(e.Name) {
		return errors.New("invalid exit name: use letters, digits, dot, dash or underscore (40 at most)")
	}
	m.mu.Lock()
	for _, x := range m.f.Client.Exits {
		if x.Name == e.Name {
			m.mu.Unlock()
			return fmt.Errorf("exit name %q already used", e.Name)
		}
		if x.Index == e.Index {
			m.mu.Unlock()
			return fmt.Errorf("exit number %d already used by %q: create the other exit with a different number", e.Index, x.Name)
		}
	}
	m.f.Client.Exits = append(m.f.Client.Exits, e)
	err := m.save()
	m.mu.Unlock()
	if err != nil {
		return err
	}
	m.applyExit(e.Name)
	m.resync()
	m.logf("[panel] exit %s added", e.Name)
	return nil
}

func (m *Manager) RemoveExit(name string) error {
	m.mu.Lock()
	idx := -1
	for i, x := range m.f.Client.Exits {
		if x.Name == name {
			idx = i
		}
	}
	if idx < 0 {
		m.mu.Unlock()
		return fmt.Errorf("no exit %q", name)
	}
	for _, f := range m.f.Client.Forwards {
		if f.Exit == name {
			m.mu.Unlock()
			return fmt.Errorf("ports %s still go through %s: move or remove them first", f.Ports, name)
		}
	}
	m.f.Client.Exits = append(m.f.Client.Exits[:idx], m.f.Client.Exits[idx+1:]...)
	for i := range m.f.Client.Forwards {
		f := &m.f.Client.Forwards[i]
		f.Backups = without(f.Backups, name)
		f.Members = slices.DeleteFunc(slices.Clone(f.Members), func(x config.Member) bool { return x.Exit == name })
	}
	err := m.save()
	m.mu.Unlock()
	m.applyExit(name) // it is not in the config any more: this stops it
	m.lmu.Lock()
	delete(m.lv, name)
	m.lmu.Unlock()
	m.Met.Reset("exit." + name)
	m.resync()
	m.applyForwards()
	m.logf("[panel] exit %s removed", name)
	return err
}

func without(l []string, x string) []string {
	var o []string
	for _, v := range l {
		if v != x {
			o = append(o, v)
		}
	}
	return o
}

func (m *Manager) editExit(name string, fn func(e *config.Exit) error) (config.Exit, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.f.Client.Exits {
		if m.f.Client.Exits[i].Name == name {
			if err := fn(&m.f.Client.Exits[i]); err != nil {
				return config.Exit{}, err
			}
			return m.f.Client.Exits[i], m.save()
		}
	}
	return config.Exit{}, fmt.Errorf("no exit %q", name)
}

// SetRouting changes which traffic uses an exit (restarts its supervisor).
func (m *Manager) SetRouting(name string, sources, dests []string) error {
	_, err := m.editExit(name, func(e *config.Exit) error { e.Sources, e.Dests = sources, dests; return nil })
	if err != nil {
		return err
	}
	m.applyExit(name)
	return nil
}

// SetEnabled turns an exit on or off; its settings stay.
func (m *Manager) SetEnabled(name string, on bool) error {
	_, err := m.editExit(name, func(e *config.Exit) error { e.Disabled = !on; return nil })
	if err != nil {
		return err
	}
	m.applyExit(name)
	m.resync()
	m.applyForwards()
	word := map[bool]string{true: "on", false: "off"}[on]
	m.logf("[panel] exit %s turned %s", name, word)
	m.Note.Send(notify.Event{Kind: "exit", Exit: name, To: word, Text: "Exit " + name + " turned " + word + " from the panel", TextFa: "خروجی " + name + map[bool]string{true: " روشن شد", false: " خاموش شد"}[on]})
	return nil
}

// Restart stops and starts all of an exit's carriers.
func (m *Manager) Restart(name string) error {
	e, ok := m.exitCfg(name)
	if !ok {
		return fmt.Errorf("no exit %q", name)
	}
	if e.Disabled {
		return errors.New("the exit is off")
	}
	if m.quotaClosed(name) {
		return errors.New("the exit used its monthly quota; raise the quota to open it")
	}
	m.applyExit(name)
	m.logf("[panel] exit %s restarted", name)
	return nil
}

// SetLabel sets an exit's display name.
func (m *Manager) SetLabel(name, label string) error {
	label = strings.TrimSpace(label)
	if len([]rune(label)) > 40 {
		return errors.New("name is too long (40 characters at most)")
	}
	_, err := m.editExit(name, func(e *config.Exit) error { e.Label = label; return nil })
	return err
}

// Approve accepts the warning of a risky carrier, or turns the carrier off.
func (m *Manager) Approve(name, carrier string, on bool, by string) error {
	was, now := false, false
	_, err := m.editExit(name, func(e *config.Exit) error {
		for _, c := range e.Carriers {
			if c.Name == carrier && c.Risk() != "" {
				was = e.Approved.Allow(c)
				e.Approved = e.Approved.Set(c, on, by)
				now = e.Approved.Allow(c)
				return nil
			}
		}
		return fmt.Errorf("no carrier %q that needs an approval", carrier)
	})
	if err != nil {
		return err
	}
	m.logf("[panel] carrier %s of exit %s %s (%s)", carrier, name, map[bool]string{true: "approved", false: "turned off"}[on], by)
	if was != now {
		m.applyExit(name)
		return nil
	}
	if s, err := m.Sup(name); err == nil {
		s.Confirmed(carrier)
	}
	return nil
}

// SetLimits sets an exit's speed cap and monthly quota.
func (m *Manager) SetLimits(name string, rate, quota float64) error {
	if rate < 0 || quota < 0 || rate > 100000 || quota > 1e7 {
		return errors.New("bad limits")
	}
	_, err := m.editExit(name, func(e *config.Exit) error { e.RateMbit, e.QuotaGB = rate, quota; return nil })
	if err != nil {
		return err
	}
	m.lmu.Lock()
	m.limitsSig = ""
	m.lmu.Unlock()
	m.applyLimits()
	m.checkExitQuota(time.Now())
	return nil
}

type SettingsReq struct {
	CheckEvery string  `json:"check_every"`
	SpeedTest  bool    `json:"speed_test"`
	SpeedEvery string  `json:"speed_every"`
	SpeedBytes int     `json:"speed_bytes"`
	BudgetGB   float64 `json:"speed_budget_gb"`
	Hysteresis float64 `json:"hysteresis"`
	Strategy   string  `json:"strategy"`
}

// resync pushes the settings to every supervisor (the daily speed budget is
// shared by the exits, so it changes when exits are added or removed).
func (m *Manager) resync() {
	m.mu.Lock()
	set := sup.SettingsFrom(*m.f.Client)
	var ss []*sup.Sup
	for _, x := range m.runs {
		ss = append(ss, x.s)
	}
	m.mu.Unlock()
	for _, s := range ss {
		s.SetSettings(func(x *sup.Settings) { *x = set })
	}
}

func (m *Manager) ApplySettings(r SettingsReq) error {
	c, err := time.ParseDuration(r.CheckEvery)
	if err != nil || c < 3*time.Second {
		return errors.New("check interval must be a duration >= 3s (e.g. 10s)")
	}
	sp, err := time.ParseDuration(r.SpeedEvery)
	if err != nil || sp < 30*time.Second {
		return errors.New("speed interval must be a duration >= 30s (e.g. 1m)")
	}
	if r.SpeedBytes < 256<<10 || r.SpeedBytes > 100<<20 {
		return errors.New("speed test size must be between 256 KB and 100 MB")
	}
	if r.BudgetGB < 0.1 || r.BudgetGB > 10000 {
		return errors.New("daily speed-test budget must be between 0.1 and 10000 GB")
	}
	if r.Hysteresis < 1 || r.Hysteresis > 5 {
		return errors.New("hysteresis must be between 1.0 and 5.0")
	}
	if r.Strategy != "fastest" && r.Strategy != "ordered" {
		return errors.New("strategy must be fastest or ordered")
	}
	m.mu.Lock()
	cl := m.f.Client
	cl.CheckEvery, cl.SpeedEvery, cl.SpeedBytes, cl.Hysteresis, cl.Strategy = r.CheckEvery, r.SpeedEvery, r.SpeedBytes, r.Hysteresis, r.Strategy
	on := r.SpeedTest
	cl.SpeedTest, cl.SpeedBudget = &on, r.BudgetGB
	err = m.save()
	m.mu.Unlock()
	m.resync()
	m.logf("[panel] settings changed: check %s, speed test %v every %s (%d bytes, budget %g GB/day), hysteresis %.2f, %s",
		r.CheckEvery, r.SpeedTest, r.SpeedEvery, r.SpeedBytes, r.BudgetGB, r.Hysteresis, r.Strategy)
	return err
}

// ---- forwards ----------------------------------------------------------------

// reservedPorts are ports a forward may never take.
func (m *Manager) reservedPorts() []int {
	r := []int{22, speedPort}
	if p := m.f.Client.Panel; p != nil {
		if i := strings.LastIndex(p.Listen, ":"); i >= 0 {
			var n int
			fmt.Sscan(p.Listen[i+1:], &n)
			r = append(r, n)
		}
	}
	return r
}

const speedPort = 7777

func (m *Manager) checkForward(f config.Forward, skipID int) error {
	if f.Mode != "" && len(f.Members) > 0 {
		f.Exit = f.Members[0].Exit
	}
	if err := forward.Validate(f, m.reservedPorts()); err != nil {
		return err
	}
	names := map[string]bool{}
	for _, e := range m.f.Client.Exits {
		names[e.Name] = true
	}
	if !names[f.Exit] {
		return fmt.Errorf("no exit %q", f.Exit)
	}
	for _, b := range f.Backups {
		if !names[b] || b == f.Exit {
			return fmt.Errorf("bad backup exit %q", b)
		}
	}
	for _, mb := range f.Members {
		if !names[mb.Exit] {
			return fmt.Errorf("no exit %q", mb.Exit)
		}
	}
	for _, o := range m.f.Client.Forwards {
		if o.ID != skipID && forward.Overlaps(o, f) {
			return fmt.Errorf("port %s is already forwarded (%s)", o.Ports, o.Exit)
		}
	}
	return nil
}

// AddForward creates a forward and returns its id.
func (m *Manager) AddForward(f config.Forward) (int, error) {
	m.mu.Lock()
	f.Ports = strings.ReplaceAll(f.Ports, " ", "")
	if f.Proto == "" {
		f.Proto = "tcp"
	}
	normPool(&f)
	if err := m.checkForward(f, 0); err != nil {
		m.mu.Unlock()
		return 0, err
	}
	id := 1
	for _, o := range m.f.Client.Forwards {
		id = max(id, o.ID+1)
	}
	f.ID = id
	if f.Plan != nil && f.Plan.PeriodFrom == 0 {
		f.Plan.PeriodFrom = time.Now().Unix()
	}
	m.f.Client.Forwards = append(m.f.Client.Forwards, f)
	err := m.save()
	m.mu.Unlock()
	if err != nil {
		return 0, err
	}
	m.Fwd.ResetCounters(id)
	m.Fwd.NewPeriod(id)
	m.logf("[panel] port %s/%s forwarded through %s", f.Proto, f.Ports, f.Exit)
	return id, m.applyForwards()
}

// UpdateForward replaces a forward's settings (its plan is kept unless given).
func (m *Manager) UpdateForward(f config.Forward) error {
	m.mu.Lock()
	f.Ports = strings.ReplaceAll(f.Ports, " ", "")
	normPool(&f)
	i := m.fwdIndex(f.ID)
	if i < 0 {
		m.mu.Unlock()
		return fmt.Errorf("no forward %d", f.ID)
	}
	if err := m.checkForward(f, f.ID); err != nil {
		m.mu.Unlock()
		return err
	}
	if f.Plan == nil {
		f.Plan = m.f.Client.Forwards[i].Plan
	}
	m.f.Client.Forwards[i] = f
	err := m.save()
	m.mu.Unlock()
	if err != nil {
		return err
	}
	return m.applyForwards()
}

func (m *Manager) fwdIndex(id int) int {
	for i, f := range m.f.Client.Forwards {
		if f.ID == id {
			return i
		}
	}
	return -1
}

func (m *Manager) RemoveForward(id int) error {
	m.mu.Lock()
	i := m.fwdIndex(id)
	if i < 0 {
		m.mu.Unlock()
		return fmt.Errorf("no forward %d", id)
	}
	f := m.f.Client.Forwards[i]
	m.f.Client.Forwards = append(m.f.Client.Forwards[:i], m.f.Client.Forwards[i+1:]...)
	err := m.save()
	m.mu.Unlock()
	if err != nil {
		return err
	}
	m.Fwd.Forget(id)
	m.Met.Reset(fmt.Sprintf("port.%d", id))
	m.logf("[panel] forward %s/%s removed", f.Proto, f.Ports)
	return m.applyForwards()
}

// ReorderForwards sets the display order.
func (m *Manager) ReorderForwards(ids []int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(ids) != len(m.f.Client.Forwards) {
		return errors.New("send every forward id")
	}
	var out []config.Forward
	for _, id := range ids {
		i := m.fwdIndex(id)
		if i < 0 {
			return fmt.Errorf("no forward %d", id)
		}
		out = append(out, m.f.Client.Forwards[i])
	}
	m.f.Client.Forwards = out
	return m.save()
}

// SetPlan sells a forward (nil removes every limit). restart begins a new period.
func (m *Manager) SetPlan(id int, p *config.Plan, restart bool) error {
	m.mu.Lock()
	i := m.fwdIndex(id)
	if i < 0 {
		m.mu.Unlock()
		return fmt.Errorf("no forward %d", id)
	}
	f := m.f.Client.Forwards[i]
	old := f.Plan
	if p != nil {
		if old != nil && !restart {
			p.PeriodFrom = old.PeriodFrom
		}
		if p.PeriodFrom == 0 || restart {
			p.PeriodFrom = time.Now().Unix()
		}
	}
	f.Plan = p
	if err := forward.Validate(f, nil); err != nil {
		m.mu.Unlock()
		return err
	}
	m.f.Client.Forwards[i] = f
	err := m.save()
	m.mu.Unlock()
	if err != nil {
		return err
	}
	if restart || old == nil {
		m.Fwd.NewPeriod(id)
	}
	m.Note.Send(notify.Event{Kind: "changed", Exit: f.Exit, Detail: "plan " + f.Ports, Text: "Plan of port " + f.Ports + " changed", TextFa: "پلن پورت " + f.Ports + " تغییر کرد"})
	return m.applyForwards()
}

// Renew adds days to a plan (from today if it already ended); reset starts a
// fresh period with the full quota.
func (m *Manager) Renew(id, days int, reset bool) error {
	if days < 0 || days > 3650 {
		return errors.New("days must be between 0 and 3650")
	}
	m.mu.Lock()
	i := m.fwdIndex(id)
	if i < 0 || m.f.Client.Forwards[i].Plan == nil {
		m.mu.Unlock()
		return errors.New("this port has no plan to renew")
	}
	p := *m.f.Client.Forwards[i].Plan
	now := time.Now().Unix()
	if days > 0 {
		base := p.Expires
		if base < now {
			base = now
		}
		p.Expires = base + int64(days)*86400
	}
	p.Paused = false
	if reset {
		p.PeriodFrom = now
	}
	m.f.Client.Forwards[i].Plan = &p
	f := m.f.Client.Forwards[i]
	err := m.save()
	m.mu.Unlock()
	if err != nil {
		return err
	}
	if reset {
		m.Fwd.NewPeriod(id)
	}
	m.Note.Send(notify.Event{Kind: "changed", Exit: f.Exit, Detail: "renew " + f.Ports, Text: fmt.Sprintf("Port %s renewed (%d days)", f.Ports, days), TextFa: fmt.Sprintf("پورت %s تمدید شد (%d روز)", f.Ports, days)})
	return m.applyForwards()
}

// routes decides where each forward goes: its exit, or the first backup with
// a working tunnel.
func (m *Manager) routes() map[int]forward.Route {
	states := map[string]sup.State{}
	for _, s := range m.States() {
		states[s.Exit] = s
	}
	working := func(n string) (string, bool) {
		s, ok := states[n]
		if !ok || s.Peer == "" {
			return "", false
		}
		for _, c := range s.Carriers {
			if c.Name == s.Active && c.Up {
				return s.Peer, true
			}
		}
		return "", false
	}
	out := map[int]forward.Route{}
	peers, rtt := m.exitPeers()
	views := map[int][]MemberView{}
	defer func() {
		m.lmu.Lock()
		m.poolView = views
		m.lmu.Unlock()
	}()
	for _, f := range m.Client().Forwards {
		if f.Mode != "" && len(f.Members) > 0 {
			out[f.ID], views[f.ID] = m.poolRoute(f, peers, rtt)
			continue
		}
		r := forward.Route{Exit: f.Exit}
		for _, n := range append([]string{f.Exit}, f.Backups...) {
			if p, ok := working(n); ok {
				r = forward.Route{Exit: n, Peer: p}
				break
			}
		}
		out[f.ID] = r
	}
	return out
}

func (m *Manager) closedNow(now time.Time) map[int]string {
	out := map[int]string{}
	for _, f := range m.Client().Forwards {
		out[f.ID] = forward.Closed(f, m.Fwd.U(f.ID), now)
	}
	return out
}

// applyForwards re-renders the forwarding rules when routes or states changed.
func (m *Manager) applyForwards() error {
	m.applyMu.Lock()
	defer m.applyMu.Unlock()
	fs := m.Client().Forwards
	rt := m.routes()
	cl := m.closedNow(time.Now())
	m.lmu.Lock()
	m.fwdRoute, m.fwdClosed = rt, cl
	m.lmu.Unlock()
	err := m.Fwd.Apply(fs, rt, cl)
	if err != nil {
		m.logf("[panel] forwarding rules: %v", err)
	}
	return err
}

// ForwardView is a forward plus its live state, for the panel and the API.
type ForwardView struct {
	config.Forward
	Key        string       `json:"key"`
	Via        string       `json:"via"`  // exit the traffic uses now
	Peer       string       `json:"peer"` // its address
	Closed     string       `json:"closed,omitempty"`
	Rx         int64        `json:"rx"`
	Tx         int64        `json:"tx"`
	Today      RT           `json:"today"`
	Month      RT           `json:"month"`
	LastMonth  RT           `json:"last_month"`
	Since      int64        `json:"counted_since"`
	Period     RT           `json:"period"`
	PeriodFrom int64        `json:"period_from"`
	PeriodEnd  int64        `json:"period_end"`
	RxBps      float64      `json:"rx_bps"`
	TxBps      float64      `json:"tx_bps"`
	Pool       []MemberView `json:"pool,omitempty"`
}

type RT struct {
	Rx int64 `json:"rx"`
	Tx int64 `json:"tx"`
}

func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

func (m *Manager) sum(key string, from, to time.Time) RT {
	var r RT
	for _, d := range m.Met.Days(key+".rx", int(to.Sub(from).Hours()/24)+1, to) {
		if d.Day >= from.Format("2006-01-02") && d.Day <= to.Format("2006-01-02") {
			r.Rx += d.Bytes
		}
	}
	for _, d := range m.Met.Days(key+".tx", int(to.Sub(from).Hours()/24)+1, to) {
		if d.Day >= from.Format("2006-01-02") && d.Day <= to.Format("2006-01-02") {
			r.Tx += d.Bytes
		}
	}
	return r
}

func (m *Manager) periods(key string, now time.Time) (today, month, last RT) {
	ms := monthStart(now)
	today = m.sum(key, now, now)
	month = m.sum(key, ms, now)
	last = m.sum(key, ms.AddDate(0, -1, 0), ms.AddDate(0, 0, -1))
	return
}

func (m *Manager) Forwards() []ForwardView {
	now := time.Now()
	m.lmu.Lock()
	rt, cl, pv := m.fwdRoute, m.fwdClosed, m.poolView
	m.lmu.Unlock()
	var out []ForwardView
	for _, f := range m.Client().Forwards {
		u := m.Fwd.U(f.ID)
		key := fmt.Sprintf("port.%d", f.ID)
		v := ForwardView{Forward: f, Key: f.Proto + "/" + f.Ports, Via: rt[f.ID].Exit, Peer: rt[f.ID].Peer, Closed: cl[f.ID],
			Rx: u.Rx, Tx: u.Tx, Since: u.Since, Period: RT{u.PRx, u.PTx}, Pool: pv[f.ID]}
		v.Today, v.Month, v.LastMonth = m.periods(key, now)
		if f.Plan != nil {
			v.PeriodFrom, v.PeriodEnd = f.Plan.PeriodFrom, forward.PeriodEnd(f.Plan)
		}
		if _, p := m.Met.Query(key+".rx", 30*time.Second, now); len(p) > 0 {
			v.RxBps = p[len(p)-1].Avg
		}
		if _, p := m.Met.Query(key+".tx", 30*time.Second, now); len(p) > 0 {
			v.TxBps = p[len(p)-1].Avg
		}
		out = append(out, v)
	}
	return out
}

// ResetTraffic zeroes the statistics of an exit ("exit.NAME"), a forward
// ("port.ID") or everything ("all"). Buyers' periods are not touched.
func (m *Manager) ResetTraffic(what string) {
	if what == "all" {
		for _, k := range m.Met.Keys() {
			m.Met.Reset(strings.TrimSuffix(strings.TrimSuffix(k, ".rx"), ".tx"))
		}
		for _, f := range m.Client().Forwards {
			m.Fwd.ResetCounters(f.ID)
		}
		return
	}
	m.Met.Reset(what)
	var id int
	if _, err := fmt.Sscanf(what, "port.%d", &id); err == nil {
		m.Fwd.ResetCounters(id)
	}
}

// ---- exits view ------------------------------------------------------------------

type ExitView struct {
	sup.State
	Name      string  `json:"name"`
	Label     string  `json:"label,omitempty"`
	Index     int     `json:"index"`
	Disabled  bool    `json:"disabled"`
	Closed    string  `json:"closed,omitempty"` // off | quota
	Health    string  `json:"health"`           // ok | degraded | down | off
	RateMbit  float64 `json:"rate_mbit"`
	QuotaGB   float64 `json:"quota_gb"`
	RxBps     float64 `json:"rx_bps"`
	TxBps     float64 `json:"tx_bps"`
	Today     RT      `json:"today"`
	Month     RT      `json:"month"`
	LastMonth RT      `json:"last_month"`
	Total     RT      `json:"total"`
	Since     int64   `json:"counted_since"`
	Uptime    int64   `json:"uptime"` // seconds on the current carrier
	NCarriers int     `json:"n_carriers"`
}

func (m *Manager) Exits() []ExitView {
	now := time.Now()
	var out []ExitView
	for _, e := range m.Client().Exits {
		v := ExitView{Name: e.Name, Label: e.Label, Index: e.Index, Disabled: e.Disabled, RateMbit: e.RateMbit, QuotaGB: e.QuotaGB, NCarriers: len(e.Carriers)}
		if st, ok := m.state(e.Name); ok {
			v.State = st
		} else {
			v.State = sup.State{Exit: e.Name, Host: e.Host, Sources: e.Sources, Dests: e.Dests}
			for _, c := range e.Carriers {
				v.State.Carriers = append(v.State.Carriers, sup.NewState(e, c))
			}
		}
		key := "exit." + e.Name
		v.Today, v.Month, v.LastMonth = m.periods(key, now)
		rx, since := m.Met.Total(key + ".rx")
		tx, _ := m.Met.Total(key + ".tx")
		v.Total, v.Since = RT{rx, tx}, since
		m.lmu.Lock()
		if l := m.lv[e.Name]; l != nil {
			v.RxBps, v.TxBps = l.RxBps, l.TxBps
		}
		m.lmu.Unlock()
		up, all := 0, 0
		activeUp := false
		for _, c := range v.Carriers {
			if c.Blocked {
				continue
			}
			all++
			if c.Up {
				if c.Verdict != sup.Cut {
					up++
				}
				if c.Name == v.Active {
					activeUp = true
				}
			}
		}
		switch {
		case e.Disabled:
			v.Closed, v.Health = "off", "off"
		case m.quotaClosed(e.Name):
			v.Closed, v.Health = "quota", "off"
		case !activeUp:
			v.Health = "down"
		case up < all:
			v.Health = "degraded"
		default:
			v.Health = "ok"
		}
		if !v.State.Since.IsZero() && activeUp {
			v.Uptime = int64(now.Sub(v.State.Since).Seconds())
		}
		out = append(out, v)
	}
	return out
}

func (m *Manager) quotaClosed(name string) bool {
	m.lmu.Lock()
	defer m.lmu.Unlock()
	l := m.lv[name]
	return l != nil && l.quota == time.Now().Format("2006-01")
}

// ---- the 10-second loop ----------------------------------------------------------

func (m *Manager) loop(ctx context.Context) {
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			m.tick(now)
		}
	}
}

func (m *Manager) tick(now time.Time) {
	sys := m.Sys.Sample()
	m.Met.Add("cpu", sys.CPU, now)
	m.Met.Add("core", sys.TopCore, now)
	if sys.MemTotal > 0 {
		m.Met.Add("mem", 100*float64(sys.MemUsed)/float64(sys.MemTotal), now)
	}
	m.Met.Add("load", sys.Load[0], now)
	m.Met.Add("nic.rx", sys.RxRate, now)
	m.Met.Add("nic.tx", sys.TxRate, now)
	m.Met.AddBytes("nic.rx", int64(sys.RxRate*10/8), now)
	m.Met.AddBytes("nic.tx", int64(sys.TxRate*10/8), now)

	var tunRx, tunTx float64
	var rtts []float64
	for _, st := range m.States() {
		key := "exit." + st.Exit
		m.lmu.Lock()
		l := m.lv[st.Exit]
		if l == nil {
			l = &live{devs: map[string][2]int64{}}
			m.lv[st.Exit] = l
		}
		var drx, dtx int64
		seen := map[string][2]int64{}
		for _, c := range st.Carriers {
			if c.Dev == "" {
				continue
			}
			rx, tx := sysinfo.DevBytes(c.Dev)
			seen[c.Dev] = [2]int64{rx, tx}
			if p, ok := l.devs[c.Dev]; ok && rx >= p[0] && tx >= p[1] {
				drx += rx - p[0]
				dtx += tx - p[1]
			}
		}
		l.devs = seen
		l.RxBps, l.TxBps = float64(drx)*8/10, float64(dtx)*8/10
		prevUp, prevActive := l.up, l.active
		up := false
		var rtt, loss float64
		for _, c := range st.Carriers {
			if c.Name == st.Active && c.Up {
				up, rtt, loss = true, c.RTTms, c.LossPct
			}
		}
		l.up, l.active = up, st.Active
		m.lmu.Unlock()

		m.Met.Add(key+".rx", float64(drx)*8/10, now)
		m.Met.Add(key+".tx", float64(dtx)*8/10, now)
		m.Met.AddBytes(key+".rx", drx, now)
		m.Met.AddBytes(key+".tx", dtx, now)
		tunRx += float64(drx) * 8 / 10
		tunTx += float64(dtx) * 8 / 10
		if up {
			m.Met.Add(key+".rtt", rtt, now)
			rtts = append(rtts, rtt)
		}
		m.Met.Add(key+".loss", loss, now)

		if prevActive != "" || prevUp {
			if prevUp && !up {
				m.Note.Send(notify.Event{Kind: "health", Exit: st.Exit, To: "down", Text: "Exit " + st.Exit + ": no carrier works", TextFa: "خروجی " + st.Exit + ": هیچ تانلی کار نمی‌کند"})
			} else if !prevUp && up {
				m.Note.Send(notify.Event{Kind: "health", Exit: st.Exit, To: "up", Text: "Exit " + st.Exit + " is back on " + st.Active, TextFa: "خروجی " + st.Exit + " با " + st.Active + " برگشت"})
			} else if up && prevActive != st.Active {
				m.Note.Send(notify.Event{Kind: "failover", Exit: st.Exit, From: prevActive, To: st.Active, Text: fmt.Sprintf("Exit %s moved from %s to %s", st.Exit, prevActive, st.Active), TextFa: fmt.Sprintf("خروجی %s از %s به %s رفت", st.Exit, prevActive, st.Active)})
			}
		}
	}
	m.Met.Add("tun.rx", tunRx, now)
	m.Met.Add("tun.tx", tunTx, now)
	if len(rtts) > 0 {
		var s float64
		for _, r := range rtts {
			s += r
		}
		m.Met.Add("rtt", s/float64(len(rtts)), now)
	}

	// forwards: traffic, periods, quota and expiry
	add := m.Fwd.Poll()
	m.Fwd.Remember()
	changed := false
	for _, f := range m.Client().Forwards {
		key := fmt.Sprintf("port.%d", f.ID)
		a := add[f.ID]
		m.Met.Add(key+".rx", float64(a[0])*8/10, now)
		m.Met.Add(key+".tx", float64(a[1])*8/10, now)
		m.Met.AddBytes(key+".rx", a[0], now)
		m.Met.AddBytes(key+".tx", a[1], now)
		if p := f.Plan; p != nil && p.ResetDays > 0 && p.PeriodFrom > 0 && now.Unix() >= forward.PeriodEnd(p) {
			np := *p
			for now.Unix() >= forward.PeriodEnd(&np) {
				np.PeriodFrom += int64(p.ResetDays) * 86400
			}
			m.Update(func(c *config.Client) error {
				for i := range c.Forwards {
					if c.Forwards[i].ID == f.ID {
						c.Forwards[i].Plan = &np
					}
				}
				return nil
			})
			m.Fwd.NewPeriod(f.ID)
			changed = true
		}
	}
	now2 := time.Now()
	cl := m.closedNow(now2)
	m.lmu.Lock()
	old := m.fwdClosed
	m.lmu.Unlock()
	for _, f := range m.Client().Forwards {
		if old[f.ID] != cl[f.ID] {
			changed = true
			to := cl[f.ID]
			if to == "" {
				to = "open"
			}
			fa := map[string]string{"quota": "حجم تمام شد و بسته شد", "expired": "مدت تمام شد و بسته شد", "paused": "متوقف شد", "off": "خاموش شد", "open": "دوباره باز شد"}[to]
			m.Note.Send(notify.Event{Kind: "port", Exit: f.Exit, To: to, From: old[f.ID], Detail: f.Ports, Text: "Port " + f.Ports + ": " + to, TextFa: "پورت " + f.Ports + " " + fa})
		}
	}
	m.lmu.Lock()
	rtOld := m.fwdRoute
	m.lmu.Unlock()
	rtNew := m.routes()
	for id, r := range rtNew {
		if routeSig(rtOld[id]) != routeSig(r) {
			changed = true
		}
	}
	if changed {
		m.applyForwards()
	}
	m.checkExitQuota(now)
	m.applyLimits()

	if now.Sub(m.lastSave) > 5*time.Minute {
		m.lastSave = now
		if err := m.Met.Save(); err != nil {
			m.logf("[panel] saving history: %v", err)
		}
		m.Fwd.Save()
	}
}

// checkExitQuota closes exits whose monthly quota is used up and reopens them
// in a new month.
func (m *Manager) checkExitQuota(now time.Time) {
	month := now.Format("2006-01")
	for _, e := range m.Client().Exits {
		m.lmu.Lock()
		l := m.lv[e.Name]
		if l == nil {
			l = &live{devs: map[string][2]int64{}}
			m.lv[e.Name] = l
		}
		was := l.quota
		m.lmu.Unlock()
		over := false
		if e.QuotaGB > 0 {
			t := m.sum("exit."+e.Name, monthStart(now), now)
			over = float64(t.Rx+t.Tx) >= e.QuotaGB*forward.GB
		}
		switch {
		case over && was != month:
			m.lmu.Lock()
			l.quota = month
			m.lmu.Unlock()
			m.applyExit(e.Name)
			m.logf("[panel] exit %s used its monthly quota (%g GB): off until next month", e.Name, e.QuotaGB)
			m.Note.Send(notify.Event{Kind: "exit", Exit: e.Name, To: "quota", Text: fmt.Sprintf("Exit %s used its monthly %g GB and is off until next month", e.Name, e.QuotaGB), TextFa: fmt.Sprintf("حجم ماهانه‌ی خروجی %s (%g گیگ) تمام شد و تا ماه بعد خاموش است", e.Name, e.QuotaGB)})
			m.applyForwards()
		case !over && was != "":
			m.lmu.Lock()
			l.quota = ""
			m.lmu.Unlock()
			if !e.Disabled {
				if _, running := m.state(e.Name); !running {
					m.applyExit(e.Name)
					m.Note.Send(notify.Event{Kind: "exit", Exit: e.Name, To: "open", Text: "Exit " + e.Name + " is on again", TextFa: "خروجی " + e.Name + " دوباره روشن شد"})
				}
			}
		}
	}
}

// applyLimits caps each exit's tunnels (both directions) in nftables.
func (m *Manager) applyLimits() {
	m.limitMu.Lock()
	defer m.limitMu.Unlock()
	var b strings.Builder
	n := 0
	for _, e := range m.Client().Exits {
		if e.RateMbit <= 0 {
			continue
		}
		st, ok := m.state(e.Name)
		if !ok {
			continue
		}
		var devs []string
		for _, c := range st.Carriers {
			if c.Dev != "" {
				devs = append(devs, fmt.Sprintf("%q", c.Dev))
			}
		}
		if len(devs) == 0 {
			continue
		}
		sort.Strings(devs)
		kb := forward.LimitKB(e.RateMbit)
		set := "{ " + strings.Join(devs, ", ") + " }"
		for _, d := range []string{"iifname", "oifname"} {
			for _, hook := range []string{"forward", "output", "input"} {
				if (hook == "output" && d == "iifname") || (hook == "input" && d == "oifname") {
					continue
				}
				fmt.Fprintf(&b, "  %s %s %s limit rate over %d kbytes/second burst %d kbytes drop\n", hook, d, set, kb, max(kb/8, 32))
			}
		}
		n++
	}
	sig := b.String()
	m.lmu.Lock()
	same := sig == m.limitsSig
	m.lmu.Unlock()
	if same {
		return
	}
	done := func() {
		m.lmu.Lock()
		m.limitsSig = sig
		m.lmu.Unlock()
	}
	if n == 0 {
		exec.Command("nft", "delete", "table", "ip", "fastlane_limits").Run()
		done()
		return
	}
	// one transaction: the old limits hold until the new ones do
	var script strings.Builder
	script.WriteString("table ip fastlane_limits {}\ndelete table ip fastlane_limits\n")
	script.WriteString("table ip fastlane_limits {\n")
	for _, hook := range []string{"forward", "output", "input"} {
		fmt.Fprintf(&script, " chain %s_l {\n  type filter hook %s priority filter - 4; policy accept;\n", hook, hook)
		for _, l := range strings.Split(sig, "\n") {
			if strings.HasPrefix(l, "  "+hook+" ") {
				script.WriteString("  " + strings.TrimPrefix(l, "  "+hook+" ") + "\n")
			}
		}
		script.WriteString(" }\n")
	}
	script.WriteString("}\n")
	c := exec.Command("nft", "-f", "-")
	c.Stdin = strings.NewReader(script.String())
	if out, err := c.CombinedOutput(); err != nil {
		m.logf("[panel] speed limits: %v %s", err, strings.TrimSpace(string(out)))
		return // tried again on the next tick
	}
	done()
}

// normPool keeps a pool's Exit field (used for statistics and older clients)
// on its first member, and drops pool fields from single-exit forwards.
func normPool(f *config.Forward) {
	if f.Mode == "" {
		f.Members, f.Check, f.CheckEvery, f.ManualFailback = nil, "", 0, false
		return
	}
	f.Backups = nil
	if len(f.Members) > 0 {
		f.Exit = f.Members[0].Exit
	}
}
