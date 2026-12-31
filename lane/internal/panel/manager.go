// Package panel holds the entry-side runtime (one supervisor per exit) and the
// web panel that controls it.
package panel

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"lane/internal/safehttp"

	"lane/internal/bench"
	"lane/internal/config"
	"lane/internal/dnsfo"
	"lane/internal/forward"
	"lane/internal/metrics"
	"lane/internal/notify"
	"lane/internal/ops"
	"lane/internal/six"
	"lane/internal/sup"
	"lane/internal/sysinfo"
)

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
	Bench *bench.Store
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
	six       sixLinks
	sixBusy   sync.WaitGroup // what may still make an IPv6 link
	real      realIPs
	steady    steadies
	cj        carrierJobs
	names     exitNames
	sixWhy    map[int]string // ports that clients with IPv6 cannot use now
	sixNote   map[int]string // ports with IPv6 whose service does not listen on it
	realWhy   map[int]string // ports whose exit does not see the clients' addresses now
	docs      doctors
	trial     trials
	dns       *dnsfo.Manager
	benchAt   map[bench.Key][2]time.Time // newest look and speed test in Bench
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
		Bench: bench.New(filepath.Join(dataDir, "bench.gob.gz")), benchAt: map[bench.Key][2]time.Time{},
		lv: map[string]*live{}, fwdClosed: map[int]string{}, fwdRoute: map[int]forward.Route{}, dataDir: dataDir}
	m.six = newSixLinks()
	m.cj = newCarrierJobs()
	m.real = realIPs{st: map[string]realState{}, busy: map[string]bool{}, call: callExit}
	m.steady = newSteadies()
	m.configureNotify()
	return m
}

func (m *Manager) configureNotify() {
	var h *notify.Webhook
	var t *notify.Telegram
	if p := m.Client().Panel; p != nil {
		if p.Webhook != nil && p.Webhook.URL != "" {
			h = &notify.Webhook{URL: p.Webhook.URL, Secret: p.Webhook.Secret}
			if u, err := url.Parse(h.URL); err == nil && safehttp.Check(u) != nil {
				m.logf("[notify] the webhook is not https: anyone on the way can read the events")
			}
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
	go m.realLoop(ctx)
	go m.steadyLoop(ctx)
	m.sixBusy.Add(1)
	go func() { defer m.sixBusy.Done(); m.sixLoop(ctx) }()
	go m.autoLoop(ctx)
	if d := m.f.Client.DNS; d != nil && d.Token != "" && d.Zone != "" && d.Record != "" && len(d.Targets)+len(d.Targets6) > 0 {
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
			v6 := strings.Contains(target, ":")
			if err != nil || f.Proto == "udp" || !inRanges(rs, port) || v6 && !f.V6() || !v6 && !f.V4() {
				continue
			}
			// an exit that is changing carriers gets the usual timeout
			for end := time.Now().Add(timeout); ; {
				m.lmu.Lock()
				rt, closed := m.fwdRoute[f.ID], m.fwdClosed[f.ID]
				m.lmu.Unlock()
				if closed == "" && rt.Open(v6) {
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
	s.SetSettings(limitMoves(e))
	s.OnSwitch = func() {
		m.syncSteady(m.context(), m.States(), time.Now())
		m.applyForwards()
	}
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
	// The links go last, when nothing makes a new one any more.
	quiet := make(chan struct{})
	go func() { m.sixBusy.Wait(); close(quiet) }()
	select {
	case <-quiet:
	case <-time.After(8 * time.Second):
	}
	six.Cleanup()
	m.Fwd.Poll()
	m.Met.Save()
	m.Bench.Save(time.Now())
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
	if p.Fleet != nil {
		f := *p.Fleet
		f.Hosts = slices.Clone(f.Hosts)
		p.Fleet = &f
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
	calm := map[*sup.Sup]func(*sup.Settings){}
	for _, e := range m.f.Client.Exits {
		if x := m.runs[e.Name]; x != nil {
			calm[x.s] = limitMoves(e)
		}
	}
	m.mu.Unlock()
	for s, f := range calm {
		s.SetSettings(func(x *sup.Settings) { *x = set; f(x) })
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
