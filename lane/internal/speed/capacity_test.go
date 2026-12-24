package speed

import (
	"testing"
	"time"
)

// 80 ms round trips, a window that doubles from 100 KB to 4 MB: the link takes
// 400 Mbit/s, and that is what must come out, not the average.
func TestMeterLeavesTheStartOut(t *testing.T) {
	m := &meter{mark: 1 << 20}
	at, w := 80*time.Millisecond, int64(100<<10)
	for m.total < 32<<20 {
		m.total += w
		m.points = append(m.points, point{at, m.total})
		if m.markAt == 0 && m.total >= m.mark {
			m.markAt = at
		}
		at += 80 * time.Millisecond
		w = min(2*w, 4<<20)
	}
	avg := float64(m.total) * 8 / at.Seconds() / 1e6
	full, early := m.result(avg)
	if full < 390 || full > 450 {
		t.Errorf("%.0f Mbit/s, want about 420", full)
	}
	if early > 40 || early < 10 {
		t.Errorf("the first bytes went at %.0f Mbit/s", early)
	}
	if got, _ := (&meter{}).result(7); got != 7 {
		t.Error("too short a test must give the average, got", got)
	}
}
