package sup

import "testing"

func TestScore(t *testing.T) {
	if score(CState{Up: false, DownMbps: 900}) != 0 {
		t.Fatal("down carrier must score 0")
	}
	fast := score(CState{Up: true, DownMbps: 200})
	lossy := score(CState{Up: true, DownMbps: 200, LossPct: 50})
	reach := score(CState{Up: true})
	if !(fast > lossy && lossy > reach && reach > 0) {
		t.Fatalf("ordering wrong: %v %v %v", fast, lossy, reach)
	}
}
