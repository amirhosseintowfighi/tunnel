package sup

import (
	"context"
	"testing"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
)

func testSup(n int, set Settings) *Sup {
	s := &Sup{set: set}
	for i := 0; i < n; i++ {
		s.slots = append(s.slots, &slot{c: config.Carrier{Name: string(rune('a' + i))}, h: &carrier.Handle{}, st: CState{Up: true}})
	}
	s.active = s.slots[0]
	return s
}

func TestPlanRoundStaysInBudget(t *testing.T) {
	set := SettingsFrom(config.Client{Exits: []config.Exit{{}}})
	if set.Budget != 10e9 || set.Speed != time.Minute || !set.SpeedOn {
		t.Fatalf("defaults: %+v", set)
	}
	s := testSup(8, set)
	seen := map[string]bool{}
	var perDay float64
	for r := 0; r < 20; r++ {
		list := s.planRound(set)
		if len(list) == 0 || list[0] != s.active {
			t.Fatalf("round %d: active carrier must be tested first", r)
		}
		for _, sl := range list {
			seen[sl.c.Name] = true
		}
		iv := dur(s.plan.Interval, 0)
		perDay = float64(len(list)) * float64(set.SpeedBytes) * overhead * (24 * time.Hour).Seconds() / iv.Seconds()
	}
	if perDay > float64(set.Budget) {
		t.Fatalf("plan uses %.1f GB/day, budget %.1f", perDay/1e9, float64(set.Budget)/1e9)
	}
	if len(seen) != 8 {
		t.Fatalf("rotation reached only %d of 8 carriers", len(seen))
	}
}

func TestPlanRoundStretchesInterval(t *testing.T) {
	set := SettingsFrom(config.Client{Exits: []config.Exit{{}}, SpeedBudget: 1})
	s := testSup(8, set)
	list := s.planRound(set)
	iv := dur(s.plan.Interval, 0)
	if len(list) != 2 || iv <= time.Minute {
		t.Fatalf("tight budget: got %d tests every %s", len(list), iv)
	}
	if perDay := 2 * float64(set.SpeedBytes) * overhead * 86400 / iv.Seconds(); perDay > 1.01e9 {
		t.Fatalf("%.2f GB/day over a 1 GB budget", perDay/1e9)
	}
}

func TestBudgetSharedByExits(t *testing.T) {
	set := SettingsFrom(config.Client{Exits: make([]config.Exit, 4)})
	if set.Budget != 2.5e9 {
		t.Fatalf("budget per exit = %d", set.Budget)
	}
	off := false
	if SettingsFrom(config.Client{SpeedTest: &off}).SpeedOn {
		t.Fatal("speed_test=false ignored")
	}
}

func TestUsageWindow(t *testing.T) {
	s := &Sup{used: []use{{time.Now().Add(-25 * time.Hour), 5}, {time.Now().Add(-time.Hour), 7}}}
	if got := s.usedLocked(); got != 7 {
		t.Fatalf("used = %d", got)
	}
}

func TestSpeedRoundStopsAtBudget(t *testing.T) {
	set := SettingsFrom(config.Client{Exits: []config.Exit{{}}, SpeedBudget: 1})
	s := testSup(3, set)
	s.logf = func(string, ...any) {}
	s.used = []use{{time.Now(), set.Budget}}
	s.speedRound(context.Background(), s.slots, false)
	if s.plan.Note == "" {
		t.Fatal("over-budget round did not report it")
	}
	for _, sl := range s.slots {
		if !sl.st.SpeedAt.IsZero() {
			t.Fatal("a carrier was tested over budget")
		}
	}
}
