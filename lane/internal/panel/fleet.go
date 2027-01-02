package panel

// Fleet: servers that this panel works on over SSH: check, install, update,
// measure, status, a new address. What it can do there is a fixed list; no
// command ever comes from the browser. The admin confirms the host key when a
// server is added. A root password, if one is given, puts the panel's key there
// and is forgotten.

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"lane/internal/config"
	"lane/internal/fleet"
	"lane/internal/safehttp"
	"lane/internal/update"
	"lane/internal/web"
)

const (
	maxFleet  = 50
	fleetPoll = time.Minute
	fleetSlow = 15 * time.Minute // for a server that does not answer
	blobLife  = 15 * time.Minute
)

// FleetTask is what is being done, or was done last, on a server.
type FleetTask struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"` // prepare | install | measure
	Version string `json:"version,omitempty"`
	By      string `json:"by"`
	State   string `json:"state"` // running | done | failed
	Step    string `json:"step"`
	Log     string `json:"log"`
	Error   string `json:"error,omitempty"`
	Started int64  `json:"started"`
	Ended   int64  `json:"ended,omitempty"`

	past string // log of the steps before this one
}

// FleetView is a server as the page shows it.
type FleetView struct {
	Name        string        `json:"name"`
	Addr        string        `json:"addr"`
	User        string        `json:"user"`
	Fingerprint string        `json:"fingerprint"`
	Checked     int64         `json:"checked"`
	OK          bool          `json:"ok"`
	Error       string        `json:"error,omitempty"`
	Status      *fleet.Status `json:"status,omitempty"`
	Exits       []string      `json:"exits,omitempty"` // exits of this panel that are on it
	Task        *FleetTask    `json:"task,omitempty"`

	fails int
	next  time.Time
}

// blob is one file that one server may fetch once.
type blob struct {
	file string
	task string
	till time.Time
}

type fleetState struct {
	mu    sync.Mutex
	view  map[string]*FleetView
	tasks map[string]*FleetTask
	blobs map[string]blob
	calls int // logins and scans under way

	cert     *tls.Certificate // that files are given out with
	certName string

	release func(version string) fleet.Release                                             // tests
	mirror  func(ctx context.Context, version, arch, dir string) (names []string, e error) // tests
}

func (f *fleetState) init() { // with mu
	if f.view == nil {
		f.view, f.tasks, f.blobs = map[string]*FleetView{}, map[string]*FleetTask{}, map[string]blob{}
	}
}

// ---- one-time files ---------------------------------------------------------------

const blobPath = "/f/"

func (f *fleetState) offer(task, file string) string {
	b := make([]byte, 32)
	rand.Read(b)
	tok := hex.EncodeToString(b)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.init()
	f.blobs[tok] = blob{file, task, time.Now().Add(blobLife)}
	return blobPath + tok
}

// withdraw ends what a task offered.
func (f *fleetState) withdraw(task string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for t, b := range f.blobs {
		if b.task == task || time.Now().After(b.till) {
			delete(f.blobs, t)
		}
	}
}

// serveBlob answers a request for an offered file. Any other request is none of
// its business, so a wrong or used address looks like any wrong address.
func (f *fleetState) serveBlob(w http.ResponseWriter, r *http.Request) bool {
	tok, ok := strings.CutPrefix(r.URL.Path, blobPath)
	if !ok || r.Method != http.MethodGet {
		return false
	}
	f.mu.Lock()
	b, ok := f.blobs[tok]
	delete(f.blobs, tok)
	f.mu.Unlock()
	if !ok || time.Now().After(b.till) {
		return false
	}
	file, err := os.Open(b.file)
	if err != nil {
		return false
	}
	defer file.Close()
	st, err := file.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 512<<20 {
		return false
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "no-store")
	r.Header.Del("Range") // whole or not at all
	http.ServeContent(w, r, "", time.Time{}, file)
	return true
}

// ---- servers ------------------------------------------------------------------------

func (s *Server) fleetHost(name string) (fleet.Host, config.FleetHost, error) {
	if f := s.panelCfg().Fleet; f != nil {
		for _, h := range f.Hosts {
			if h.Name == name {
				return fleet.Host{Addr: h.Addr, User: h.User, HostKey: h.Known, Key: f.Key}, h, nil
			}
		}
	}
	return fleet.Host{}, config.FleetHost{}, errors.New("no such server")
}

var (
	hostRe = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]{0,251}[A-Za-z0-9])?$`)
	userRe = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
)

// sshAddr reads "host", "host:port", "v6" or "[v6]:port".
func sshAddr(v string) (string, error) {
	bad := errors.New("the address is an IP or a domain, with :port if SSH is not on 22")
	v = strings.TrimSpace(v)
	host, port := strings.Trim(v, "[]"), "22"
	if _, err := netip.ParseAddr(host); err != nil {
		if h, p, err := net.SplitHostPort(v); err == nil {
			host, port = h, p
		}
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return "", bad
	}
	if a, err := netip.ParseAddr(host); err == nil {
		if a.IsUnspecified() || a.IsMulticast() || a.Zone() != "" {
			return "", bad
		}
		host = a.Unmap().String()
	} else if !hostRe.MatchString(host) || strings.Contains(host, "..") {
		return "", bad
	}
	return net.JoinHostPort(host, port), nil
}

// login allows a few connections of people at a time, so that the panel cannot
// be made to try many servers or passwords quickly.
func (f *fleetState) login() (func(), error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.calls >= 3 {
		return nil, errors.New("too many connections at once; try again in a moment")
	}
	f.calls++
	return func() { f.mu.Lock(); f.calls--; f.mu.Unlock() }, nil
}

// exitsAt lists this panel's exits with that host.
func (s *Server) exitsAt(host string) (names []string) {
	for _, e := range s.M.Client().Exits {
		if strings.EqualFold(e.Host, host) {
			names = append(names, e.Name)
		}
	}
	return names
}

func (s *Server) fleetViews() []FleetView {
	out := []FleetView{}
	p := s.panelCfg()
	if p.Fleet == nil {
		return out
	}
	for _, h := range p.Fleet.Hosts {
		host, _, _ := net.SplitHostPort(h.Addr)
		v := FleetView{}
		s.fleet.mu.Lock()
		s.fleet.init()
		if x := s.fleet.view[h.Name]; x != nil {
			v = *x
		}
		if t := s.fleet.tasks[h.Name]; t != nil {
			c := *t
			c.Log = config.Redact(c.Log)
			v.Task = &c
		}
		s.fleet.mu.Unlock()
		v.Name, v.Addr, v.User, v.Exits = h.Name, h.Addr, h.User, s.exitsAt(host)
		v.Fingerprint, _ = fleet.Fingerprint(h.Known)
		out = append(out, v)
	}
	return out
}

func (s *Server) fleetKey() (key string, err error) {
	if f := s.panelCfg().Fleet; f != nil && f.Key != "" {
		return f.Key, nil
	}
	fresh, err := fleet.NewKey()
	if err != nil {
		return "", err
	}
	err = s.editPanel(func(p *config.Panel) error {
		if p.Fleet == nil {
			p.Fleet = &config.Fleet{}
		}
		if p.Fleet.Key == "" {
			p.Fleet.Key = fresh
		}
		key = p.Fleet.Key
		return nil
	})
	return key, err
}

// AddFleet enrolls a server whose host key the admin has confirmed.
func (s *Server) AddFleet(ctx context.Context, h config.FleetHost, password string) error {
	key, err := s.fleetKey()
	if err != nil {
		return err
	}
	free := func(p *config.Panel) error {
		if len(p.Fleet.Hosts) >= maxFleet {
			return fmt.Errorf("%d servers at most", maxFleet)
		}
		for _, x := range p.Fleet.Hosts {
			if x.Name == h.Name {
				return errors.New("this name is taken")
			}
			if x.Addr == h.Addr {
				return fmt.Errorf("this server is here already, as %s", x.Name)
			}
		}
		return nil
	}
	if p := s.panelCfg(); p.Fleet != nil { // before anything is sent
		if err := free(&p); err != nil {
			return err
		}
	}
	fh := fleet.Host{Addr: h.Addr, User: h.User, HostKey: h.Known, Key: key}
	if err := fleet.Enroll(ctx, fh, password); err != nil {
		return err
	}
	st, err := fleet.ReadStatus(ctx, fh)
	if err != nil {
		return err
	}
	h.Machine = st.MachineID
	if err := s.editPanel(func(p *config.Panel) error {
		if err := free(p); err != nil {
			return err
		}
		p.Fleet.Hosts = append(p.Fleet.Hosts, h)
		return nil
	}); err != nil {
		return err
	}
	s.fleetSaw(h, st, nil)
	s.M.logf("[panel] server %s (%s) added for SSH", h.Name, h.Addr)
	return nil
}

// fleetSaw keeps a result of the status check.
func (s *Server) fleetSaw(h config.FleetHost, st fleet.Status, err error) {
	if err == nil && h.Machine != "" && st.MachineID != h.Machine {
		err = errors.New("another machine answers here than the one that was added (its machine id changed)")
	}
	s.fleet.mu.Lock()
	defer s.fleet.mu.Unlock()
	s.fleet.init()
	v := s.fleet.view[h.Name]
	if v == nil {
		v = &FleetView{}
		s.fleet.view[h.Name] = v
	}
	v.Checked = time.Now().Unix()
	if v.OK = err == nil; v.OK {
		v.Status, v.Error, v.fails = &st, "", 0
	} else {
		v.Error = err.Error()
		v.fails = min(v.fails+1, 5)
	}
	v.next = time.Now().Add(min(fleetPoll<<v.fails, fleetSlow) - 5*time.Second)
}

// fleetLoop reads the status of every server: one short connection a minute,
// and fewer to one that does not answer.
func (s *Server) fleetLoop(ctx context.Context) {
	for {
		if f := s.panelCfg().Fleet; f != nil {
			var wg sync.WaitGroup
			slots := make(chan struct{}, 4)
			for _, h := range f.Hosts {
				s.fleet.mu.Lock()
				s.fleet.init()
				v, t := s.fleet.view[h.Name], s.fleet.tasks[h.Name]
				due := (v == nil || time.Now().After(v.next)) && (t == nil || t.State != "running")
				s.fleet.mu.Unlock()
				if !due {
					continue
				}
				wg.Add(1)
				slots <- struct{}{}
				go func() {
					defer func() { <-slots; wg.Done() }()
					st, err := fleet.ReadStatus(ctx, fleet.Host{Addr: h.Addr, User: h.User, HostKey: h.Known, Key: f.Key})
					if _, now, e := s.fleetHost(h.Name); e == nil && now == h { // not removed or moved meanwhile
						s.fleetSaw(h, st, err)
					}
				}()
			}
			wg.Wait()
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(10 * time.Second):
		}
	}
}

func (s *Server) fleetBusy(name string) bool {
	s.fleet.mu.Lock()
	defer s.fleet.mu.Unlock()
	t := s.fleet.tasks[name]
	return t != nil && t.State == "running"
}

// RemoveFleet takes the panel's key off a server and forgets the server. With
// force it is forgotten even if it cannot be reached.
func (s *Server) RemoveFleet(ctx context.Context, name string, force bool) error {
	h, _, err := s.fleetHost(name)
	if err != nil {
		return err
	}
	if s.fleetBusy(name) {
		return errTask
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if err := fleet.Forget(ctx, h, h); err != nil && !force {
		return errUnreached{err}
	}
	err = s.editPanel(func(p *config.Panel) error {
		p.Fleet.Hosts = slices.DeleteFunc(p.Fleet.Hosts, func(x config.FleetHost) bool { return x.Name == name })
		return nil
	})
	s.fleet.mu.Lock()
	delete(s.fleet.view, name)
	delete(s.fleet.tasks, name)
	s.fleet.mu.Unlock()
	return err
}

type errUnreached struct{ error }

var errTask = errors.New("a task is running on this server")

// MoveFleet gives a server its new address, once it is certain that the same
// machine answers there, and points the exits on it to that address.
func (s *Server) MoveFleet(ctx context.Context, name, addr string) (exits []string, err error) {
	h, rec, err := s.fleetHost(name)
	if err != nil {
		return nil, err
	}
	if s.fleetBusy(name) {
		return nil, errTask
	}
	for _, x := range s.panelCfg().Fleet.Hosts {
		if x.Addr == addr {
			return nil, fmt.Errorf("this is the address of %s already", x.Name)
		}
	}
	if _, err := fleet.Moved(ctx, h, addr, rec.Machine); err != nil {
		return nil, err
	}
	err = s.editPanel(func(p *config.Panel) error {
		for i, x := range p.Fleet.Hosts {
			if x == rec {
				p.Fleet.Hosts[i].Addr = addr
				return nil
			}
		}
		return errors.New("the server was changed meanwhile")
	})
	if err != nil {
		return nil, err
	}
	from, _, _ := net.SplitHostPort(rec.Addr)
	to, _, _ := net.SplitHostPort(addr)
	if from != to {
		for _, e := range s.exitsAt(from) {
			if _, err := s.M.editExit(e, func(x *config.Exit) error { x.Host = to; return nil }); err != nil {
				return exits, err
			}
			s.M.applyExit(e)
			exits = append(exits, e)
		}
		s.M.applyForwards()
	}
	s.fleet.mu.Lock()
	delete(s.fleet.view, name)
	s.fleet.mu.Unlock()
	s.M.logf("[panel] server %s moved from %s to %s; exits: %s", name, rec.Addr, addr, or(strings.Join(exits, ", "), "none"))
	return exits, nil
}

// ---- tasks ----------------------------------------------------------------------------

// StartFleet starts a task on a server: one at a time there, four in all.
func (s *Server) StartFleet(name, kind, version, by string) (*FleetTask, error) {
	h, rec, err := s.fleetHost(name)
	if err != nil {
		return nil, err
	}
	b := make([]byte, 6)
	rand.Read(b)
	t := &FleetTask{ID: hex.EncodeToString(b), Kind: kind, By: by, State: "running", Started: time.Now().Unix()}
	var work func(ctx context.Context, r fleet.Runner) error
	step := func(name string) func(string) {
		s.fleet.mu.Lock()
		defer s.fleet.mu.Unlock()
		if t.Log != "" && !strings.HasSuffix(t.Log, "\n") {
			t.Log += "\n"
		}
		t.Step, t.past = name, t.Log
		return func(log string) { s.fleet.mu.Lock(); t.Log = t.past + log; s.fleet.mu.Unlock() }
	}
	switch kind {
	case "prepare":
		work = func(ctx context.Context, r fleet.Runner) error { return fleet.Prepare(ctx, r, step("prepare")) }
	case "measure":
		work = func(ctx context.Context, r fleet.Runner) error { return fleet.Measure(ctx, r, step("measure")) }
	case "install":
		if !fleet.ValidVersion(version) {
			return nil, errors.New("a version looks like v1.3.0")
		}
		t.Version = version
		work = func(ctx context.Context, r fleet.Runner) error { return s.fleetInstall(ctx, r, t, step) }
	default:
		return nil, errors.New("no such task")
	}
	s.fleet.mu.Lock()
	defer s.fleet.mu.Unlock()
	s.fleet.init()
	n := 0
	for _, x := range s.fleet.tasks {
		if x.State == "running" {
			n++
		}
	}
	if x := s.fleet.tasks[name]; x != nil && x.State == "running" {
		return nil, errTask
	}
	if n >= 4 {
		return nil, errors.New("four tasks are running; wait for one to end")
	}
	s.fleet.tasks[name] = t
	c := *t
	go func() {
		ctx, cancel := context.WithTimeout(s.M.context(), 2*time.Hour)
		defer cancel()
		err := work(ctx, h)
		s.fleet.withdraw(t.ID)
		st, serr := fleet.ReadStatus(ctx, h)
		s.fleet.mu.Lock()
		if t.State, t.Ended = "done", time.Now().Unix(); err != nil {
			t.State, t.Error = "failed", config.Redact(err.Error())
		}
		s.fleet.mu.Unlock()
		if _, now, e := s.fleetHost(name); e == nil && now == rec {
			s.fleetSaw(rec, st, serr)
		}
		s.audit.add(AuditEntry{T: time.Now().Unix(), Who: by, Action: "fleet " + kind + " " + name + " " + t.State + " (task " + t.ID + ")", Status: map[bool]int{true: 200, false: 500}[err == nil]})
		s.M.logf("[panel] server %s: %s %s%s", name, strings.TrimSpace(kind+" "+version), t.State, map[bool]string{true: "", false: ": " + t.Error}[err == nil])
	}()
	return &c, nil
}

// fleetInstall gets a release onto the server and installs it there. The server
// downloads it by itself. If it cannot, the panel does and hands it over, from
// its own port if the server gets there, or else in pieces over SSH. Whichever
// way it came, the server checks the signature.
func (s *Server) fleetInstall(ctx context.Context, r fleet.Runner, t *FleetTask, step func(string) func(string)) error {
	rel := fleet.Release{Version: t.Version, Base: update.Base, Key: update.Key()}
	if s.fleet.release != nil {
		rel = s.fleet.release(t.Version)
	}
	if err := fleet.Prepare(ctx, r, step("prepare")); err != nil {
		return err
	}
	if err := fleet.Fetch(ctx, r, step("download"), rel); err != nil {
		if ctx.Err() != nil {
			return err
		}
		if err2 := s.fleetHand(ctx, r, t, step, rel); err2 != nil {
			return fmt.Errorf("the server could not download it (%v), and neither could the panel hand it over: %w", err, err2)
		}
	}
	return fleet.Install(ctx, r, step("install"), rel)
}

// releaseFiles downloads a release to this server, for others that cannot, and
// checks it. What is here already is not downloaded again.
func (s *Server) releaseFiles(ctx context.Context, version, arch string) (dir string, names []string, err error) {
	mirror := s.fleet.mirror
	if mirror == nil {
		c := &http.Client{Timeout: 50 * time.Minute, CheckRedirect: safehttp.Redirects(5)}
		mirror = func(ctx context.Context, v, arch, dir string) ([]string, error) {
			return update.Mirror(ctx, c, v, arch, dir)
		}
	}
	all := filepath.Join(s.M.dataDir, "releases")
	dir = filepath.Join(all, version)
	if names, err = mirror(ctx, version, arch, dir); err != nil {
		return "", nil, err
	}
	if old, err := os.ReadDir(all); err == nil { // only this version is kept
		for _, o := range old {
			if o.Name() != version && fleet.ValidVersion(o.Name()) {
				os.RemoveAll(filepath.Join(all, o.Name()))
			}
		}
	}
	return dir, names, nil
}

func (s *Server) fleetHand(ctx context.Context, r fleet.Runner, t *FleetTask, step func(string) func(string), rel fleet.Release) error {
	say := step("panel_download")
	say("the server cannot get the release; the panel gets it\n")
	arch, err := fleet.Arch(ctx, r)
	if err != nil {
		return err
	}
	dir, names, err := s.releaseFiles(ctx, rel.Version, arch)
	if err != nil {
		return err
	}
	send := func(name string, seen func(done, size int64)) error {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil {
			return err
		}
		return fleet.Upload(ctx, r, rel.Version, name, f, st.Size(), func(n int64) { seen(n, st.Size()) })
	}
	say = step("send")
	big := names[len(names)-1]
	for _, n := range names[:len(names)-1] {
		if err := send(n, func(int64, int64) {}); err != nil {
			return err
		}
	}
	h, err := s.handout(ctx, r)
	if err == nil {
		h.Path = s.fleet.offer(t.ID, filepath.Join(dir, big))
		if err = fleet.FetchFrom(ctx, r, say, rel, h); err == nil {
			return nil
		}
	}
	say = step("send")
	return send(big, func(n, size int64) { say(fmt.Sprintf("sent over SSH: %d of %d MB\n", n>>20, size>>20)) })
}

// handout says how the server gets to this panel, if it may at all. The files are
// given out under a name and a certificate of their own: the panel's certificate
// may be for an address, or for a name that says whose panel this is.
func (s *Server) handout(ctx context.Context, r fleet.Runner) (h fleet.Handout, err error) {
	p := s.panelCfg()
	if p.CertPEM == "" {
		return h, errors.New("the panel is not on https")
	}
	host, port, err := net.SplitHostPort(p.Listen)
	if err != nil {
		return h, err
	}
	n, _ := strconv.Atoi(port)
	if a, err := netip.ParseAddr(host); err == nil && a.IsLoopback() {
		return h, errors.New("the panel listens on this server only")
	}
	f := &s.fleet
	f.mu.Lock()
	if f.cert == nil {
		b := make([]byte, 5)
		rand.Read(b)
		name := hex.EncodeToString(b) + ".net" // nobody looks it up
		var c tls.Certificate
		if c, _, err = web.NewCert(name); err == nil {
			f.cert, f.certName = &c, name
		}
	}
	h.Name = f.certName
	if err == nil {
		h.Cert = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: f.cert.Certificate[0]}))
	}
	f.mu.Unlock()
	if err != nil {
		return h, err
	}
	ip, err := fleet.Seen(ctx, r)
	h.Addr = netip.AddrPortFrom(ip, uint16(n))
	return h, err
}

// certFor puts the certificate of handout before those of the panel.
func (f *fleetState) certFor(next func(*tls.ClientHelloInfo) (*tls.Certificate, error)) func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return func(h *tls.ClientHelloInfo) (*tls.Certificate, error) {
		f.mu.Lock()
		c := f.cert
		if c != nil && h.ServerName != f.certName {
			c = nil
		}
		f.mu.Unlock()
		if c != nil || next == nil {
			return c, nil // nil, nil: the panel's own
		}
		return next(h)
	}
}
