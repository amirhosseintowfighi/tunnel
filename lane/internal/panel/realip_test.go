package panel

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"lane/internal/config"
	"lane/internal/control"
	"lane/internal/realip"
	"lane/internal/sup"
)

func TestRealWants(t *testing.T) {
	w := realWants([]config.Forward{
		{Exit: "de", Ports: "80", Proto: "tcp"},
		{Exit: "de", Backups: []string{"nl"}, Ports: "443,2000-2010", Proto: "tcp", ClientIP: "proxy_v2"},
		{Exit: "de", Ports: "53", Proto: "udp", ClientIP: "preserve"},
		{Exit: "fr", Ports: "1", Proto: "udp", ClientIP: "preserve", Off: true},
		{Mode: "balance", Members: []config.Member{{Exit: "nl", Port: 9000}, {Exit: "us"}}, Exit: "nl", Ports: "8443", Proto: "tcp", ClientIP: "proxy_v2", To: 443},
	})
	for e, want := range map[string]string{"de": "2000-2010 443", "nl": "2000-2010 443 9000", "us": "443"} {
		if q := w[e]; !q.Want || strings.Join(q.Proxy, " ") != want {
			t.Errorf("%s: %+v, want %s", e, q, want)
		}
	}
	if len(w) != 3 {
		t.Errorf("%+v", w)
	}
}

// What the exit answers decides where a port goes and whether it hides the client.
func TestRealReady(t *testing.T) {
	dir := t.TempDir()
	m := NewManagerIn(filepath.Join(dir, "c.json"), dir, dir, &config.File{Role: "entry", Client: &config.Client{Exits: []config.Exit{{Name: "de", Index: 1}, {Name: "nl", Index: 2}}}}, t.Logf)
	peers, rtt := map[string]string{"de": "10.77.1.1", "nl": "10.77.2.1"}, map[string]float64{}
	set := func(exit string, a realip.Answer, err error) {
		m.real.st[realKey(exit, peers[exit])] = realState{at: time.Now(), ans: a, err: err}
	}
	f := config.Forward{ID: 1, Ports: "443", Proto: "tcp", Mode: "balance", Members: []config.Member{{Exit: "de"}, {Exit: "nl"}}}
	for _, c := range []struct {
		name, mode string
		de         realip.Answer
		err        error
		targets    int
		real, why  string
	}{
		{"default asks nothing", "", realip.Answer{}, nil, 2, "", ""},
		{"ready", "preserve", realip.Answer{On: true, Ready: true}, nil, 2, "10.77.1.1 10.77.2.1", ""},
		{"not allowed: serves without", "preserve", realip.Answer{}, nil, 2, "10.77.2.1", "off"},
		{"old exit", "preserve", realip.Answer{}, control.ErrOld, 2, "10.77.2.1", "old"},
		{"lightway", "preserve", realip.Answer{On: true, Why: "translates"}, nil, 2, "10.77.2.1", "translates"},
		{"header ready", "proxy_v2", realip.Answer{On: true, Ready: true, Proxy: []string{"443"}}, nil, 2, "10.77.1.1 10.77.2.1", ""},
		{"no header: gets nothing", "proxy_v2", realip.Answer{On: true, Ready: true}, nil, 1, "10.77.2.1", "gives no PROXY header on its port 443"},
		{"no answer: gets nothing", "proxy_v2", realip.Answer{}, errors.New("timeout"), 1, "10.77.2.1", "timeout"},
	} {
		f.ClientIP = c.mode
		set("de", c.de, c.err)
		set("nl", realip.Answer{On: true, Ready: true, Proxy: []string{"443"}}, nil)
		r, v := m.poolRoute(f, peers, rtt)
		if len(r.Targets) != c.targets || strings.Join(r.Real, " ") != c.real || v[0].HidesIP != c.why {
			t.Errorf("%s: %d targets, real %v, why %q", c.name, len(r.Targets), r.Real, v[0].HidesIP)
		}
	}
	// a choice that cannot work is refused before it is saved
	m.runs["de"] = &runner{s: sup.New(*m.f.Client, m.f.Client.Exits[0], dir, t.Logf)}
	if err := m.askReal(config.Forward{Exit: "de", Ports: "443", Proto: "tcp", ClientIP: "preserve"}); err != nil {
		t.Errorf("an exit without a tunnel cannot be asked: %v", err)
	}
}

// The exit forgets when it restarts: the tunnel in use notices soon, and then
// all of them ask again. A tunnel that hangs holds up nobody.
func TestSyncReal(t *testing.T) {
	dir := t.TempDir()
	m := NewManagerIn(filepath.Join(dir, "c.json"), dir, dir, &config.File{Role: "entry", Client: &config.Client{Exits: []config.Exit{{Name: "de", Index: 1}}}}, t.Logf)
	states := []sup.State{{Exit: "de", Active: "a", Carriers: []sup.CState{{Name: "a", Up: true, Peer: "1"}, {Name: "b", Up: true, Peer: "2"}, {Name: "c", Up: true, Peer: "3"}, {Name: "d", Peer: "4"}}}}
	boot, asked, hang := "x", make(chan string, 9), make(chan struct{})
	defer close(hang)
	m.real.call = func(_ context.Context, _ config.Exit, p string, _ realip.Request) (realip.Answer, error) {
		b := boot
		asked <- p
		if p == "3" {
			<-hang
		}
		return realip.Answer{On: true, Ready: true, Boot: b}, nil
	}
	wants, now := map[string]realip.Request{}, time.Now()
	round := func(after time.Duration, want string) {
		t.Helper()
		m.syncReal(t.Context(), states, wants, now.Add(after))
		var got []string
		for range strings.Fields(want) {
			select {
			case p := <-asked:
				got = append(got, p)
			case <-time.After(5 * time.Second):
				t.Fatalf("after %v asked %v, want %s", after, got, want)
			}
		}
		slices.Sort(got)
		for ; ; time.Sleep(time.Millisecond) { // until all but the hanging one are done
			m.real.mu.Lock()
			n := 0
			for k := range m.real.busy {
				if k != realKey("de", "3") {
					n++
				}
			}
			m.real.mu.Unlock()
			if n == 0 {
				break
			}
		}
		if strings.Join(got, " ") != want || len(asked) > 0 {
			t.Errorf("after %v asked %v (and %d), want %s", after, got, len(asked), want)
		}
	}
	round(0, "")
	wants["de"] = realip.Request{Want: true}
	round(time.Second, "1 2 3")
	round(2*time.Second, "")
	round(3*time.Second, "1")
	boot = "y"
	round(5*time.Second, "1")
	round(6*time.Second, "2")
	states[0].Carriers[1].Up = false
	round(7*time.Second, "1")
	if _, ok := m.real.st[realKey("de", "2")]; ok {
		t.Error("a tunnel that is down is still taken as ready")
	}
}
