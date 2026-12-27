package sup

import (
	"testing"
	"time"
)

func TestRating(t *testing.T) {
	now := time.Now()
	for _, x := range []struct {
		c    CState
		want string
	}{
		{CState{}, Down},
		{CState{Up: true}, Good}, // no speed test yet
		{CState{Up: true, LossPct: 50}, Weak},
		{CState{Up: true, SpeedAt: now, DownMbps: 80}, Good},
		{CState{Up: true, SpeedAt: now, DownMbps: 80, LossPct: 25}, Weak},
		{CState{Up: true, SpeedAt: now, DownMbps: 1.2}, Weak},
		// measured under the filter model of test/e2e_all.sh
		{CState{Up: true, SpeedAt: now, LossPct: 50, DownMbps: 0}, Cut}, // khaymali
		{CState{Up: true, SpeedAt: now, DownMbps: 0.1}, Cut},            // vxlan
	} {
		if got := x.c.Rating(); got != x.want {
			t.Errorf("%+v: %s, want %s", x.c, got, x.want)
		}
	}
}
