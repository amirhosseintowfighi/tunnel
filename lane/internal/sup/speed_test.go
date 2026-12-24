package sup

import (
	"context"
	"net"
	"strconv"
	"testing"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/speed"
)

// A carrier that answers but moves no data must lose its old good result, and
// only the health rounds decide whether it is up.
func TestStalledCarrierLosesItsOldSpeed(t *testing.T) {
	l, err := net.Listen("tcp", net.JoinHostPort("127.0.0.77", strconv.Itoa(speed.Port)))
	if err != nil {
		t.Skip(err)
	}
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	s := testSup(1, SettingsFrom(config.Client{Exits: []config.Exit{{}}}))
	s.logf = func(string, ...any) {}
	sl := s.slots[0]
	sl.h = &carrier.Handle{Local: "127.0.0.1", Peer: "127.0.0.77"}
	sl.st.DownMbps, sl.st.Score = 500, 500
	s.speedRound(context.Background(), s.slots, false)
	if !sl.st.Up || sl.st.DownMbps != 0 || sl.st.Score >= 1 || sl.st.Note == "" {
		t.Fatalf("got %+v", sl.st)
	}
}

// Small tests keep the speed that the last large one found, unless the carrier
// got much slower.
func TestSmallTestsOnlyCheck(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go speed.Serve(ctx, net.JoinHostPort("127.0.0.78", strconv.Itoa(speed.Port)))
	time.Sleep(100 * time.Millisecond)
	s := testSup(1, SettingsFrom(config.Client{Exits: []config.Exit{{}}}))
	s.logf = func(string, ...any) {}
	sl := s.slots[0]
	sl.h = &carrier.Handle{Local: "127.0.0.1", Peer: "127.0.0.78"}
	round := func(large bool) int64 {
		t.Helper()
		before := s.usedLocked()
		s.speedRound(ctx, s.slots, large)
		if sl.st.DownMbps <= 0 {
			t.Fatalf("not measured: %+v", sl.st)
		}
		return int64(float64(s.usedLocked()-before) / overhead)
	}
	if n := round(false); n < 30<<20 || sl.fullAt.IsZero() || sl.early <= 0 {
		t.Fatalf("the first test must be a large one, moved %d bytes", n)
	}
	sl.st.DownMbps, sl.early = 1234, 0.001
	if n := round(false); n > 3<<20 || sl.st.DownMbps != 1234 {
		t.Fatalf("a good small test (%d bytes) changed the speed to %.0f", n, sl.st.DownMbps)
	}
	sl.early = 1e9
	round(false)
	if sl.st.DownMbps > 1234*sameSpeed {
		t.Fatalf("much slower, but still rated %.0f", sl.st.DownMbps)
	}
	if left := largeEvery - time.Since(sl.fullAt); left > soon || left < soon-time.Minute {
		t.Fatal("next large test in", left)
	}
	if n := round(true); n < 30<<20 {
		t.Fatalf("a test asked for in the panel must be large, moved %d bytes", n)
	}
	s.used = []use{{time.Now(), s.set.Budget - 4<<20}}
	if n := round(true); n > 3<<20 {
		t.Fatalf("the budget has no room for a large test, moved %d bytes", n)
	}
}

func TestLargeTestsFitTheBudget(t *testing.T) {
	for _, exits := range []int{1, 2, 10} {
		set := SettingsFrom(config.Client{Exits: make([]config.Exit, exits)})
		if day := float64(largeTest(set, 21)) * 21 * 4 * overhead; day > float64(set.Budget)/2 {
			t.Errorf("%d exits: large tests take %.1f of %.1f GB a day", exits, day/1e9, float64(set.Budget)/1e9)
		}
	}
}
