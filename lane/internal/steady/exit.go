package steady

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"lane/internal/config"
)

// way is where the answers for an entry go.
type way struct {
	Dev string `json:"dev"`
	Via string `json:"via"`

	index int // of the interface, 0 = it has no route now
}

// Exit is the exit's side. It outlives a reload of the configuration, and what
// it knows is kept in a file for a restart: the entry may not notice one.
type Exit struct {
	run   Runner
	index func(dev string) int
	file  string
	logf  func(string, ...any)

	mu      sync.Mutex
	own     string
	entries map[string]string // by pin
	ways    map[string]*way   // by the entry's address
}

func ifindex(dev string) int {
	if i, err := net.InterfaceByName(dev); err == nil && i.Flags&net.FlagUp != 0 {
		return i.Index
	}
	return 0
}

// NewExit makes the exit's side; file is where it remembers the ways.
func NewExit(file string, logf func(string, ...any)) *Exit {
	return &Exit{run: command, index: ifindex, file: file, logf: logf, ways: map[string]*way{}}
}

// Configure takes over the entries of s.
func (x *Exit) Configure(s config.Server) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.entries == nil {
		if b, err := os.ReadFile(x.file); err == nil {
			json.Unmarshal(b, &x.ways)
		}
		if x.ways == nil {
			x.ways = map[string]*way{}
		}
	}
	own, entries := Addrs(s)
	if own != x.own {
		x.run("", "ip", "-4", "addr", "flush", "dev", "lo", "label", label)
		if own != "" {
			if err := x.run("", "ip", "-4", "addr", "replace", own+"/32", "dev", "lo", "label", label); err != nil {
				x.logf("open connections will end when the tunnel changes: %v", err)
				own, entries = "", map[string]string{}
			}
		}
	}
	x.own, x.entries = own, entries
	known := map[string]bool{}
	for _, a := range entries {
		known[a] = true
	}
	for a, w := range x.ways {
		if !known[a] || w == nil {
			unroute(x.run, a)
			delete(x.ways, a)
		}
	}
	x.save()
	x.look()
}

func (x *Exit) save() {
	b, _ := json.Marshal(x.ways)
	os.MkdirAll(filepath.Dir(x.file), 0o755)
	os.WriteFile(x.file, b, 0o600)
}

// Handle sends the answers for the entry with that pin into dev, through which
// it asked; via is the entry's address there.
func (x *Exit) Handle(dev, via, pin string) (Answer, error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	a := Answer{Entry: x.entries[pin], Exit: x.own}
	if a.Entry == "" || a.Exit == "" {
		return Answer{}, nil
	}
	w := &way{Dev: dev, Via: via}
	if err := x.set(a.Entry, w); err != nil {
		return Answer{}, err
	}
	old := x.ways[a.Entry]
	x.ways[a.Entry] = w
	if old == nil || old.Dev != dev || old.Via != via {
		x.save()
	}
	return a, nil
}

func (x *Exit) set(entry string, w *way) error {
	i := x.index(w.Dev)
	// Between a change and the request packets come in where the answers do not
	// go out yet, which a strict check refuses.
	x.run("", "sysctl", "-qw", "net.ipv4.conf."+w.Dev+".rp_filter=2")
	if err := route(x.run, entry, w.Dev, w.Via, x.own); err != nil {
		return err
	}
	w.index = i
	return nil
}

// look gives back the route to interfaces that were made anew.
func (x *Exit) look() {
	for a, w := range x.ways {
		if i := x.index(w.Dev); i == 0 {
			w.index = 0
		} else if i != w.index {
			x.set(a, w) // tried again if it fails
		}
	}
}

// Run watches the interfaces until ctx ends.
func (x *Exit) Run(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			x.mu.Lock()
			if x.entries != nil {
				x.look()
			}
			x.mu.Unlock()
		}
	}
}

// Close removes the address and the routes.
func (x *Exit) Close() {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.entries, x.own = map[string]string{}, ""
	cleanup(x.run)
}
