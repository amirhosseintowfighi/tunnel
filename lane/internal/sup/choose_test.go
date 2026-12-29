package sup

import (
	"testing"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
)

func TestShakyCarrierIsAvoided(t *testing.T) {
	set := Settings{SpeedOn: true, Hysteresis: 1.2, Check: 10 * time.Second}
	s := testSup(3, set)
	a, b, c := s.slots[0], s.slots[1], s.slots[2]
	a.st.Score, b.st.Score, c.st.Score = 100, 10, 20
	now := time.Now()
	if s.pick(set, now) != a {
		t.Fatal("not the fastest")
	}
	for i := 3; i > 0; i-- {
		if a.shaky(now) {
			t.Fatalf("shaky after %d drops", 3-i)
		}
		a.dropped(now.Add(-time.Duration(i) * time.Minute))
	}
	if s.pick(set, now) != c {
		t.Fatal("a carrier that broke three times in three minutes is used again")
	}
	if p := s.pick(Settings{SpeedOn: true, Ordered: true}, now); p != b {
		t.Fatal("ordered: not the next in the list")
	}
	s.st.Pinned = "a"
	if s.pick(set, now) != a {
		t.Fatal("a pin wins")
	}
	s.st.Pinned = ""
	b.st.Up, c.st.Up = false, false
	if s.pick(set, now) != a {
		t.Fatal("better a shaky carrier than none")
	}
	b.st.Up, c.st.Up = true, true
	if s.pick(set, now.Add(shakyFor)) != a {
		t.Fatal("not taken back after it was fine for a while")
	}
	// drops far apart are nothing special
	b.st.Score = 1000
	for i := 3; i > 0; i-- {
		b.dropped(now.Add(-time.Duration(i) * 7 * time.Minute))
	}
	if s.pick(set, now) != b {
		t.Fatal("three drops in twenty minutes")
	}
}

func TestStuck(t *testing.T) {
	s := testSup(1, Settings{Check: 10 * time.Second})
	now := time.Now()
	s.beat = now
	if s.Stuck(now.Add(2*time.Minute)) != 0 {
		t.Fatal("too early")
	}
	if s.Stuck(now.Add(3*time.Minute)) == 0 {
		t.Fatal("not noticed")
	}
	s.set.Check = 5 * time.Minute // a slow check is not a stuck one
	if s.Stuck(now.Add(6*time.Minute)) != 0 {
		t.Fatal("the check interval is not taken into account")
	}
}

// The caller tells people that the traffic moved, so it must have.
func TestPinMovesTheTrafficAtOnce(t *testing.T) {
	s := New(config.Client{}, config.Exit{Name: "x", Carriers: []config.Carrier{{Name: "a"}, {Name: "b"}}}, "", t.Logf)
	for _, sl := range s.slots {
		sl.h, sl.st.Up = &carrier.Handle{}, true
	}
	// no main loop runs here: it is as if it were busy
	for _, n := range []string{"b", "a", "b"} {
		if err := s.Pin(n); err != nil || s.Snapshot().Active != n {
			t.Fatalf("pinned %s (%v), the traffic uses %q", n, err, s.Snapshot().Active)
		}
	}
	s.over = true
	if s.Pin("a"); s.Snapshot().Active != "b" {
		t.Fatal("a route was set after the clean-up")
	}
}
