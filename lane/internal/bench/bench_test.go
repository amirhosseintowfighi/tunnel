package bench

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 30, 18, 20, 0, 0, time.UTC)

func fill(t *testing.T, s *Store, exit, carrier, isp string, hour int, down float64, n int, upEvery int) {
	t.Helper()
	for i := range n {
		at := time.Date(2026, 12, 29-i%5, hour, 10, 0, 0, time.UTC)
		k := Key{exit, carrier, isp}
		if !s.Add(Sample{Key: k, Kind: Auto, At: at, Up: true, Down: down}, now) || !s.Add(Sample{Key: k, At: at, Up: i%upEvery == 0, RTT: 80}, now) {
			t.Fatal("a sample was refused")
		}
	}
}

func TestCompareAndAdvise(t *testing.T) {
	s := New("")
	fill(t, s, "de", "udp", "MCI", 18, 10, 8, 1) // slow in the evening
	fill(t, s, "de", "udp", "MCI", 5, 90, 8, 1)  // fast at night
	fill(t, s, "de", "web", "MCI", 18, 40, 8, 1)
	fill(t, s, "de", "web", "MCI", 5, 30, 8, 1)
	fill(t, s, "de", "udp", "Irancell", 18, 70, 8, 1)
	mci := "MCI"
	rows := s.Compare(Filter{Exit: "de", ISP: &mci, Offset: 210}, now)
	if len(rows) != 2 || rows[0].Carrier != "udp" || math.Abs(rows[0].Down-50) > .01 || rows[0].Tests != 16 || rows[0].RTT != 80 || rows[0].Alive != 100 {
		t.Fatalf("%+v", rows)
	}
	// 18 UTC is 21:30-22:30 in Iran
	if rows[0].Hours[22] != 10 || rows[0].Hours[9] != 90 || rows[0].Hours[18] != -1 || len(rows[0].Days) != 5 {
		t.Errorf("%v %v", rows[0].Hours, rows[0].Days)
	}
	if l := s.Compare(Filter{}, now); len(l) != 3 {
		t.Errorf("%+v", l)
	}
	both := []string{"udp", "web"}
	if a, ok := s.Advise("de", mci, "udp", both, now); !ok || a.Carrier != "web" || a.Now != "udp" || a.Down != 40 || a.NowDown != 10 || !a.Hourly {
		t.Errorf("evening: %+v %v", a, ok)
	}
	if a, ok := s.Advise("de", mci, "udp", both, now.Add(11*time.Hour)); !ok || a.Carrier != "udp" || a.Now != "" {
		t.Errorf("night: %+v %v", a, ok)
	}
	// noon: no test at that hour, all are used
	if a, ok := s.Advise("de", mci, "web", both, now.Add(-6*time.Hour)); !ok || a.Carrier != "udp" || a.Hourly {
		t.Errorf("noon: %+v %v", a, ok)
	}
	for _, c := range [][]string{{"udp"}, {"udp", "other"}, nil} {
		if a, ok := s.Advise("de", mci, "udp", c, now); ok {
			t.Errorf("%v: advice without a comparison: %+v", c, a)
		}
	}
	if _, ok := s.Advise("de", "", "udp", both, now); ok {
		t.Error("advice from another provider's tests")
	}
}

// One that is often down is not recommended for its speed, and a little better
// is not worth a switch.
func TestAdviseIsCareful(t *testing.T) {
	s := New("")
	fill(t, s, "de", "good", "", 18, 40, 8, 1)
	fill(t, s, "de", "flaky", "", 18, 60, 8, 4)
	fill(t, s, "de", "little", "", 18, 44, 8, 1)
	if a, ok := s.Advise("de", "", "good", []string{"flaky", "good", "little"}, now); !ok || a.Carrier != "good" || a.Now != "" {
		t.Errorf("%+v %v", a, ok)
	}
}

// Full tests give higher numbers than the automatic ones for the same line: a
// carrier must not look better because somebody tested it.
func TestKindsStayApart(t *testing.T) {
	s := New("")
	fill(t, s, "de", "a", "", 18, 30, 8, 1)
	fill(t, s, "de", "b", "", 18, 20, 8, 1)
	for range 5 {
		s.Add(Sample{Key: Key{"de", "b", ""}, Kind: Full, At: now, Up: true, Down: 400, UpMbps: 100}, now)
	}
	rows := s.Compare(Filter{}, now)
	if rows[0].Carrier != "a" || rows[1].Down != 20 || rows[1].FDown != 400 || rows[1].FUp != 100 || rows[1].Full != 5 {
		t.Errorf("%+v", rows)
	}
	if a, _ := s.Advise("de", "", "b", []string{"a", "b"}, now); a.Carrier != "a" {
		t.Errorf("%+v", a)
	}
	// only full tests: those are compared
	for i := range 3 {
		s.Add(Sample{Key: Key{"nl", "a", "MCI"}, Kind: Full, At: now, Up: true, Down: 5 + float64(i)}, now)
		s.Add(Sample{Key: Key{"nl", "b", "MCI"}, Kind: Full, At: now, Up: true, Down: 50}, now)
	}
	if a, ok := s.Advise("nl", "MCI", "", []string{"a", "b"}, now); !ok || a.Carrier != "b" || a.Tests != 3 {
		t.Errorf("%+v %v", a, ok)
	}
}

func TestRefuses(t *testing.T) {
	s := New("")
	ok := Sample{Key: Key{"de", "udp", "x"}, Kind: Full, At: now, Up: true, Down: 5}
	if !s.Add(ok, now) {
		t.Fatal("refused a good one")
	}
	for name, f := range map[string]func(*Sample){
		"no exit":  func(x *Sample) { x.Exit = "" },
		"NaN":      func(x *Sample) { x.Down = math.NaN() },
		"infinite": func(x *Sample) { x.UpMbps = math.Inf(1) },
		"negative": func(x *Sample) { x.RTT = -1 },
		"loss":     func(x *Sample) { x.Loss = 101 },
		"future":   func(x *Sample) { x.At = now.Add(48 * time.Hour) },
		"old":      func(x *Sample) { x.At = now.AddDate(-1, 0, 0) },
		"zero":     func(x *Sample) { x.At = time.Time{} },
	} {
		x := ok
		f(&x)
		if s.Add(x, now) {
			t.Error("accepted:", name)
		}
	}
	for i := range maxKeys + 50 {
		x := ok
		x.Exit = "e" + string(rune('a'+i%26)) + time.Duration(i).String()
		s.Add(x, now)
	}
	if len(s.keys) != maxKeys {
		t.Error(len(s.keys))
	}
}

func TestSaveLoadPrune(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bench.gob.gz")
	s := New(p)
	fill(t, s, "de", "udp", "همراه اول", 18, 10, 8, 1)
	fill(t, s, "nl", "udp", "", 18, 10, 8, 1)
	if err := s.Save(now); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(p); st.Mode().Perm() != 0o600 {
		t.Error(st.Mode())
	}
	s = New(p)
	if l := s.Compare(Filter{}, now); len(l) != 2 || l[0].Tests != 8 || l[0].ISP != "همراه اول" {
		t.Fatalf("%+v", l)
	}
	if l := s.ISPs(); len(l) != 2 || l[0] != "" {
		t.Error(l)
	}
	s.Forget("nl")
	if len(s.keys) != 1 {
		t.Error(s.keys)
	}
	s.Save(now.Add(100 * 24 * time.Hour)) // the hours are too old then, the days are not
	for k := range s.slots {
		if k.Hourly {
			t.Fatal("an old hour was kept")
		}
	}
	s.Save(now.AddDate(1, 0, 0))
	if len(s.slots)+len(s.keys) != 0 {
		t.Error(len(s.slots), len(s.keys))
	}
	os.WriteFile(p, []byte("not a gzip"), 0o600)
	if s = New(p); len(s.slots) != 0 || s.Save(now) != nil {
		t.Error("a damaged file is in the way")
	}
}

func TestClean(t *testing.T) {
	if c := Clean("  MCI\n Tehran\x00 "); c != "MCI Tehran" {
		t.Errorf("%q", c)
	}
	if n := len([]rune(Clean("همراه همراه همراه همراه همراه همراه همراه همراه همراه"))); n != 40 {
		t.Error(n)
	}
}
