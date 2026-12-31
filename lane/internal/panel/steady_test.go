package panel

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"lane/internal/config"
	"lane/internal/control"
	"lane/internal/forward"
	"lane/internal/steady"
	"lane/internal/sup"
)

func TestSteady(t *testing.T) {
	good := steady.Answer{Entry: "10.77.1.230", Exit: "10.77.1.254"}
	var ans steady.Answer
	var err error
	var asked, routes []string
	var loaded []steady.Peer
	m := NewManagerIn(t.TempDir()+"/c.json", t.TempDir(), t.TempDir(), &config.File{Role: "entry", Client: &config.Client{Exits: []config.Exit{{
		Name: "de", Index: 1, Carriers: []config.Carrier{{Name: "a", Proto: "web"}, {Name: "b", Proto: "noise"}, {Name: "lw", Proto: "lightway"}}}}}}, t.Logf)
	done := make(chan bool, 9)
	m.steady.call = func(ctx context.Context, e config.Exit, peer string) (steady.Answer, error) {
		defer func() { done <- true }()
		asked = append(asked, peer)
		return ans, err
	}
	m.steady.load = func(p []steady.Peer) error { loaded = p; return nil }
	m.steady.route = func(exit, dev, via string) error { routes = append(routes, dev); return nil }
	m.steady.unroute = func(string) { routes = append(routes, "gone") }
	now := time.Now()
	st := func(name, dev, peer string, since int) []sup.State {
		return []sup.State{{Exit: "de", Active: name, ActiveDev: dev, Peer: peer, Since: now.Add(time.Duration(since) * time.Second),
			Carriers: []sup.CState{{Name: "a", Dev: "fl1a"}, {Name: "b", Dev: "fl1b"}, {Name: "lw", Dev: "fl1lw"}}}}
	}
	sync := func(s []sup.State, at time.Duration, want int) {
		t.Helper()
		asked = nil
		m.syncSteady(context.Background(), s, now.Add(at))
		for range want {
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("not asked")
			}
		}
		for range 500 { // until the answer is taken over
			m.steady.mu.Lock()
			busy := m.steady.st["de"] != nil && m.steady.st["de"].cancel != nil
			m.steady.mu.Unlock()
			if !busy {
				break
			}
			time.Sleep(time.Millisecond)
		}
		if len(asked) != want {
			t.Fatal("asked", asked, "want", want)
		}
	}
	f := config.Forward{Exit: "de"}
	via := func(active string, f config.Forward) string {
		r := forward.Route{Exit: "de", Peer: "10.77.1.1", Targets: []forward.Target{{Exit: "de", Peer: "10.77.1.1"}}}
		m.toSteady(f, &r, map[string]sup.State{"de": {Exit: "de", Active: active}})
		if r.Targets[0].Peer != r.Peer {
			t.Fatal(r)
		}
		return r.Peer
	}

	err = control.ErrUnknown // an older exit: everything stays as it was
	sync(st("a", "fl1a", "10.77.1.1", 0), 0, 1)
	sync(st("a", "fl1a", "10.77.1.1", 0), time.Minute, 0)
	if loaded != nil || routes != nil || via("a", f) != "10.77.1.1" {
		t.Fatal(loaded, routes)
	}

	ans, err = good, nil // it was updated, and its carriers came anew
	sync(st("a", "fl1a", "10.77.1.1", 1), time.Minute, 1)
	if len(loaded) != 1 || loaded[0].Answer != good || !slices.Equal(loaded[0].Devs, []string{"fl1a", "fl1b"}) || !slices.Equal(routes, []string{"fl1a"}) {
		t.Fatal(loaded, routes)
	}
	if via("a", f) != good.Exit || via("lw", f) != "10.77.1.1" || via("a", config.Forward{Exit: "de", ClientIP: "preserve"}) != "10.77.1.1" ||
		via("a", config.Forward{Exit: "de", IPProtos: []string{"esp"}}) != "10.77.1.1" {
		t.Fatal("the wrong forwards go to the exit's own address")
	}

	err = errors.New("timeout") // another carrier, and the exit is slow: the way there changes at once
	sync(st("b", "fl1b", "10.77.1.5", 2), 0, 1)
	if asked[0] != "10.77.1.5" || !slices.Equal(routes, []string{"fl1a", "fl1b"}) || via("b", f) != good.Exit {
		t.Fatal(asked, routes)
	}
	err = nil
	sync(st("b", "fl1b", "10.77.1.5", 2), 2*time.Second, 1)
	sync(st("b", "fl1b", "10.77.1.5", 2), time.Second, 0)
	sync(st("b", "fl1b", "10.77.1.5", 2), 4*time.Second, 1) // once more, soon
	sync(st("b", "fl1b", "10.77.1.5", 2), 20*time.Second, 0)
	sync(st("lw", "fl1lw", "10.77.1.9", 3), time.Hour, 0) // cannot carry it

	sync(nil, 0, 0) // the exit was removed
	if len(loaded) != 0 || routes[len(routes)-1] != "gone" || via("a", f) != "10.77.1.1" {
		t.Fatal(loaded, routes)
	}
}
