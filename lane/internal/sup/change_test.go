package sup

import (
	"slices"
	"testing"
	"time"

	"lane/internal/config"
)

func TestTrialTakesNoTraffic(t *testing.T) {
	set := Settings{SpeedOn: true, Hysteresis: 1.2}
	s := testSup(2, set)
	a, b := s.slots[0], s.slots[1]
	a.st.Score, b.st.Score = 10, 100
	b.trial = true
	if s.pick(set, time.Now()) != a {
		t.Fatal("traffic went to a tunnel on trial")
	}
	if l := s.liveSlots(); len(l) != 1 || l[0] != a {
		t.Error("the speed round measures a tunnel on trial")
	}
	s.Accept([]string{"b"})
	if s.pick(set, time.Now()) != b {
		t.Fatal("not used after it was accepted")
	}
	b.gone = true
	if s.pick(set, time.Now()) != a {
		t.Fatal("a tunnel that is being removed is chosen")
	}
}

func TestAddRemove(t *testing.T) {
	s := testSup(1, Settings{})
	s.logf = t.Logf
	e := config.Exit{Name: "x"}
	before := s.slots
	gre := config.Carrier{Name: "gre", Proto: "gre"}
	if err := s.Add(e, []config.Carrier{{Name: "n", Proto: "sayeh"}, gre}, true); err != nil {
		t.Fatal(err)
	}
	if err := s.Add(e, []config.Carrier{{Name: "n"}}, true); err == nil {
		t.Error("added twice")
	}
	if len(before) != 1 || len(s.slots) != 2 || len(s.blocked) != 1 {
		t.Errorf("%d %d %d", len(before), len(s.slots), len(s.blocked))
	}
	st := s.Snapshot()
	if i := slices.IndexFunc(st.Carriers, func(c CState) bool { return c.Name == "n" }); i < 0 || !st.Carriers[i].Trial {
		t.Error("the trial is not shown")
	}
	s.slots[0].h = nil // nothing to stop in a test
	s.active = s.slots[0]
	s.st.Pinned = "a"
	s.Remove([]string{"a", "gre"})
	if s.active != nil || s.st.Pinned != "" || len(s.slots) != 1 || len(s.blocked) != 0 {
		t.Errorf("active %v, pinned %q, %d slots, %d blocked", s.active, s.st.Pinned, len(s.slots), len(s.blocked))
	}
}

func TestMoveLimits(t *testing.T) {
	s := testSup(2, Settings{})
	set := Settings{MinStay: 10 * time.Minute, MaxMoves: 2}
	now := time.Now()
	cur := &slot{st: CState{Up: true, SpeedAt: now, DownMbps: 40}}
	best := &slot{st: CState{Up: true, SpeedAt: now, DownMbps: 90}}
	poor := &slot{st: CState{Up: true, SpeedAt: now, DownMbps: 0.8}}
	s.st.Since = now
	if s.mayMove(set, cur, best, now.Add(5*time.Minute)) {
		t.Error("moved too soon")
	}
	if !s.mayMove(set, cur, best, now.Add(11*time.Minute)) || !s.mayMove(Settings{}, cur, best, now) {
		t.Error("not allowed to move")
	}
	if !s.mayMove(set, poor, best, now.Add(time.Minute)) {
		t.Error("a poor carrier is kept although a good one is there")
	}
	if s.mayMove(set, poor, poor, now.Add(time.Minute)) {
		t.Error("from a poor one to a poor one too soon")
	}
	s.moves = []time.Time{now, now.Add(12 * time.Minute)}
	s.st.Since = now.Add(12 * time.Minute)
	if s.mayMove(set, cur, best, now.Add(30*time.Minute)) {
		t.Error("a third time within an hour")
	}
	if s.mayMove(set, poor, best, now.Add(30*time.Minute)) {
		t.Error("a third time within an hour, from a poor one")
	}
	if !s.mayMove(set, cur, best, now.Add(61*time.Minute)) {
		t.Error("the limit never ends")
	}
}
