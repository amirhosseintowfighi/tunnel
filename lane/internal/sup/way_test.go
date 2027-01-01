package sup

import (
	"testing"
	"time"

	"lane/internal/config"
)

// A link must never take the traffic of the users: on most of them it would
// travel without encryption.
func TestLinksTakeNoTraffic(t *testing.T) {
	set := Settings{SpeedOn: true, Hysteresis: 1.2, Speed: time.Minute, SpeedBytes: 1 << 20, Budget: 1 << 40}
	s := testSup(2, set)
	a, l := s.slots[0], s.slots[1]
	l.c.Proto, l.c.Wire, l.st.Proto = config.LinkProto, "gre", config.LinkProto
	a.st.Score, l.st.Score = 1, 1000
	l.st.DownMbps = 1000
	if s.pick(set, time.Now()) != a {
		t.Fatal("the link was chosen")
	}
	if x := s.liveSlots(); len(x) != 1 || x[0] != a {
		t.Error("its speed is measured")
	}
	if x := s.planRound(set); len(x) != 1 || x[0] != a {
		t.Error("its speed is planned to be measured")
	}
	a.st.Up = false
	if s.pick(set, time.Now()) != nil {
		t.Fatal("the link was chosen because nothing else works")
	}
	if s.anyUp() {
		t.Error("a link alone counts as a working tunnel")
	}
	if err := s.Pin("b"); err == nil {
		t.Error("a link can be pinned")
	}
	s.st.Pinned = "b"
	if s.pick(set, time.Now()) != nil {
		t.Error("a pinned link is chosen")
	}
}
