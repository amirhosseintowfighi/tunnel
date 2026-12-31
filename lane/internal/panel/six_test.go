package panel

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"lane/internal/config"
	"lane/internal/control"
	"lane/internal/forward"
	"lane/internal/realip"
	"lane/internal/six"
	"lane/internal/sup"
)

func sixManager(t *testing.T, fs ...config.Forward) *Manager {
	dir := t.TempDir()
	m := NewManagerIn(filepath.Join(dir, "c.json"), dir, dir, &config.File{Role: "entry", Client: &config.Client{
		Exits: []config.Exit{{Name: "de", Index: 1}, {Name: "nl", Index: 2, Dests: []string{"2001:db8::/32"}}}, Forwards: fs}}, t.Logf)
	m.six.nat = true // no rules for this machine
	return m
}

func TestEntryRulesNft(t *testing.T) {
	c := exec.Command("nft", "-c", "-f", "-")
	c.Stdin = strings.NewReader(entryRules())
	if out, err := c.CombinedOutput(); err != nil {
		if strings.Contains(string(out), "syntax") {
			t.Fatalf("%s\n%s", out, entryRules())
		}
		t.Skip("needs root, nft and IPv6: ", string(out))
	}
}

func TestSixWants(t *testing.T) {
	m := sixManager(t,
		config.Forward{ID: 1, Exit: "de", Ports: "443", Proto: "both", Listen: "dual"},
		config.Forward{ID: 2, Exit: "de", Ports: "80", Proto: "tcp"},
		config.Forward{ID: 3, Exit: "de", Ports: "81", Proto: "tcp", Listen: "ipv6", Off: true})
	w := sixWants(m.Client())
	if q := w["de"]; !q.Want || q.Route || strings.Join(q.Ports, ",") != "tcp 443,udp 443" {
		t.Errorf("%+v", q)
	}
	if q := w["nl"]; !q.Want || !q.Route || len(q.Ports) > 0 {
		t.Errorf("%+v", q)
	}
}

func TestSyncSix(t *testing.T) {
	f := config.Forward{ID: 1, Exit: "de", Ports: "443", Proto: "tcp", Listen: "dual"}
	m := sixManager(t, f)
	states := []sup.State{{Exit: "de", Active: "a", Carriers: []sup.CState{{Name: "a", Up: true, Peer: "10.77.1.1", Local: "10.77.1.2", Dev: "fl1a"}, {Name: "b", Peer: "10.77.1.5"}}}}
	var ans realip.SixAnswer
	var fail error
	asked, shut := make(chan bool, 9), make(chan string, 1)
	m.six.open = func(_ context.Context, _ config.Exit, _ sup.CState, _ realip.SixRequest, again bool) (realip.SixAnswer, error) {
		defer func() { asked <- again }()
		return ans, fail
	}
	m.six.shut = func(_ context.Context, _ config.Exit, c sup.CState) { shut <- c.Dev }
	now := time.Now()
	round := func(after time.Duration, want bool) {
		t.Helper()
		m.syncSix(t.Context(), states, m.Client(), now.Add(after))
		select {
		case <-asked:
			if !want {
				t.Errorf("asked after %v", after)
			}
		case <-time.After(map[bool]time.Duration{true: 5 * time.Second, false: 20 * time.Millisecond}[want]):
			if want {
				t.Fatalf("not asked after %v", after)
			}
		}
		for ; ; time.Sleep(time.Millisecond) {
			m.six.mu.Lock()
			n := len(m.six.busy)
			m.six.mu.Unlock()
			if n == 0 {
				return
			}
		}
	}
	why := func(want string) {
		t.Helper()
		if p, w := m.sixReady(f, "de", "10.77.1.1"); w != want || (p != "") != (want == "") || p != "" && p != six.Addr("10.77.1.1") {
			t.Errorf("%q %q, want %q", p, w, want)
		}
	}
	why("not asked yet")
	fail = control.ErrOld
	round(0, true)
	why("old")
	round(sixActive-time.Second, false)
	fail, ans.Why = nil, "no sit"
	round(sixActive, true)
	why("exit: no sit")
	round(sixActive*2+time.Second, false) // it failed twice: not so often now
	ans = realip.SixAnswer{Ready: true, Deaf: []string{"tcp 443", "udp 443"}}
	round(sixActive*4, true)
	why("")
	if d := m.sixDeaf(f, "de", "10.77.1.1"); len(d) != 1 || d[0] != "tcp 443" {
		t.Error(d)
	}
	if !m.syncSix(t.Context(), states, m.Client(), now.Add(sixActive*4)) {
		t.Error("the change was not told")
	}
	fail = errors.Join(errNoSix)
	round(sixActive*5, true)
	why("no answer")
	// nobody wants it any more
	m.f.Client.Forwards = nil
	m.syncSix(t.Context(), states, m.Client(), now.Add(sixActive*6))
	if d := <-shut; d != "fl1a" {
		t.Error(d)
	}
}

// A port with a PROXY header must not send IPv6 clients to a service that would
// take the first bytes of a header for granted.
func TestRoutesSix(t *testing.T) {
	f := config.Forward{ID: 1, Mode: "balance", Members: []config.Member{{Exit: "de"}, {Exit: "nl"}}, Ports: "443", Proto: "tcp", Listen: "dual", ClientIP: "proxy_v2"}
	m := sixManager(t, f)
	peers := map[string]string{"de": "10.77.1.1", "nl": "10.77.2.1"}
	for e, p := range peers {
		m.six.st[realKey(e, p)] = sixState{ans: realip.SixAnswer{Ready: true}}
		m.real.st[realKey(e, p)] = realState{ans: realip.Answer{On: true, Ready: true, Proxy: []string{"443"}, Six: e == "nl"}}
	}
	r, _ := m.poolRoute(f, peers, nil)
	if len(r.Targets) != 2 || r.Targets[0].Peer6 != "" || r.Targets[1].Peer6 != six.Addr("10.77.2.1") || len(r.Real) != 2 || len(r.Real6) != 1 || !r.Open(true) {
		t.Errorf("%+v", r)
	}
	if why, _ := m.poolSix(f, r, peers); why != "" {
		t.Error(why)
	}
	m.real.st[realKey("nl", "10.77.2.1")] = realState{ans: realip.Answer{On: true, Ready: true, Proxy: []string{"443"}}}
	r, _ = m.poolRoute(f, peers, nil)
	if why, _ := m.poolSix(f, r, peers); why != "no PROXY header yet" || r.Open(true) || !r.Open(false) {
		t.Errorf("%q %+v", why, r)
	}
	if routeSig(r) == routeSig(forward.Route{Exit: r.Exit, Peer: r.Peer, Targets: r.Targets, Real: r.Real, Peer6: "x"}) {
		t.Error("a change of IPv6 only would not be noticed")
	}
}
