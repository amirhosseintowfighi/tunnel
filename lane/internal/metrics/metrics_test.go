package metrics

import (
	"path/filepath"
	"testing"
	"time"
)

func TestTiersKeepAverageAndPeak(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "m.gob.gz"))
	t0 := time.Unix(1_800_000_000, 0)
	for i := 0; i < 6*60*2; i++ { // two hours of 10 s samples
		v := 10.0
		if i%6 == 0 {
			v = 70 // one spike per minute
		}
		s.Add("x", v, t0.Add(time.Duration(i)*10*time.Second))
	}
	now := t0.Add(2 * time.Hour)
	step, pts := s.Query("x", time.Hour, now)
	if step != 10 || len(pts) < 300 {
		t.Fatalf("1h: step %d, %d points", step, len(pts))
	}
	step, pts = s.Query("x", 24*time.Hour, now)
	if step != 60 || len(pts) < 100 {
		t.Fatalf("24h: step %d, %d points", step, len(pts))
	}
	p := pts[len(pts)/2]
	if p.Max != 70 || p.Avg < 19 || p.Avg > 21 {
		t.Fatalf("minute point avg %.1f max %.1f, want 20 and 70", p.Avg, p.Max)
	}
}

func TestBytesDaysAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.gob.gz")
	s := New(path)
	day := time.Date(2026, 12, 20, 12, 0, 0, 0, time.Local)
	s.AddBytes("port.1.rx", 1000, day.Add(-24*time.Hour))
	s.AddBytes("port.1.rx", 500, day)
	s.AddBytes("port.1.rx", 250, day.Add(time.Minute))
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s2 := New(path)
	d := s2.Days("port.1.rx", 2, day)
	if len(d) != 2 || d[0].Bytes != 1000 || d[1].Bytes != 750 {
		t.Fatalf("days after reload: %+v", d)
	}
	s2.Reset("port.1")
	if d := s2.Days("port.1.rx", 1, day); len(d) == 1 && d[0].Bytes != 0 {
		t.Fatalf("reset kept %d bytes", d[0].Bytes)
	}
}
