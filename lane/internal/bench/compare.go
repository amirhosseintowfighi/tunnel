package bench

import (
	"cmp"
	"slices"
	"time"
)

// Row is how a carrier did over a time.
type Row struct {
	Exit    string  `json:"exit"`
	Carrier string  `json:"carrier"`
	ISP     string  `json:"isp"`
	Tests   int64   `json:"tests"` // automatic speed tests
	Down    float64 `json:"down_mbps"`
	Full    int64   `json:"full"` // comparisons and probes, with their speeds
	FDown   float64 `json:"full_down"`
	FUp     float64 `json:"full_up"`
	RTT     float64 `json:"rtt_ms"`
	Loss    float64 `json:"loss_pct"`
	Alive   float64 `json:"alive_pct"` // of the looks at it; -1 = never looked, only tested
	// Hours are the mean download speeds by hour of the day, in the time zone
	// that was asked for; -1 = not measured.
	Hours [24]float64 `json:"hours"`
	Days  []Day       `json:"days"`
	Score float64     `json:"score"`
}

type Day struct {
	T    int64   `json:"t"`
	Down float64 `json:"down"`
}

func mean(sum float64, n int64) float64 {
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

// speed is the mean download of the automatic tests, or of the full ones.
func (v Sum) speed(full bool) (float64, int64) {
	if full {
		return mean(v.FDown, v.NF), v.NF
	}
	return mean(v.Down, v.N), v.N
}

func (v Sum) alive() float64 {
	if v.Seen == 0 {
		return 1
	}
	return float64(v.Up) / float64(v.Seen)
}

// score is what a carrier is worth: its speed, less what is lost and the time in
// which it does not work.
func (v Sum) score(full bool) float64 {
	d, _ := v.speed(full)
	return d * (1 - mean(v.Loss, v.NR)/100) * v.alive()
}

// Filter chooses rows; empty fields choose all.
type Filter struct {
	Exit   string
	ISP    *string
	Days   int
	Offset int // of the asker's time zone from UTC, in minutes
}

// Compare returns a row for each exit, carrier and provider, best first within
// each exit.
func (s *Store) Compare(f Filter, now time.Time) []Row {
	if f.Days < 1 || f.Days > 180 {
		f.Days = 7
	}
	from := now.UTC().Truncate(24*time.Hour).AddDate(0, 0, -(f.Days - 1)).Unix()
	type acc struct {
		all   Sum
		hours [24]Sum
		days  map[int64]Sum
	}
	m := map[Key]*acc{}
	auto := map[[2]string]bool{} // exit and provider that have automatic tests
	s.mu.Lock()
	for k, v := range s.slots {
		if f.Exit != "" && k.Exit != f.Exit || f.ISP != nil && k.ISP != *f.ISP {
			continue
		}
		// a week counts if it reaches into the time asked for
		if !k.Hourly && k.At < from || k.Hourly && k.At+7*86400 <= from {
			continue
		}
		a := m[k.Key]
		if a == nil {
			a = &acc{days: map[int64]Sum{}}
			m[k.Key] = a
		}
		if v.N > 0 {
			auto[[2]string{k.Exit, k.ISP}] = true
		}
		if k.Hourly { // the middle of the hour decides, for zones like +3:30
			a.hours[(((k.Hour*60+30+f.Offset)/60)%24+24)%24].add(*v)
			continue
		}
		a.all.add(*v)
		a.days[k.At] = *v
	}
	s.mu.Unlock()
	out := []Row{}
	for k, a := range m {
		v, full := a.all, !auto[[2]string{k.Exit, k.ISP}]
		if v.Seen+v.N+v.NF == 0 {
			continue
		}
		r := Row{Exit: k.Exit, Carrier: k.Carrier, ISP: k.ISP, Tests: v.N, Down: mean(v.Down, v.N), Full: v.NF, FDown: mean(v.FDown, v.NF), FUp: mean(v.FUp, v.NF),
			RTT: mean(v.RTT, v.NR), Loss: mean(v.Loss, v.NR), Alive: -1, Days: []Day{}, Score: v.score(full)}
		if v.Seen > 0 {
			r.Alive = 100 * v.alive()
		}
		for h := range r.Hours {
			r.Hours[h] = -1
			if d, n := a.hours[h].speed(full); n > 0 {
				r.Hours[h] = d
			}
		}
		for at, v := range a.days {
			if d, n := v.speed(full); n > 0 {
				r.Days = append(r.Days, Day{at, d})
			}
		}
		slices.SortFunc(r.Days, func(a, b Day) int { return int(a.T - b.T) })
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b Row) int {
		if a.Exit == b.Exit && a.Score != b.Score {
			return cmp.Compare(b.Score, a.Score)
		}
		return cmp.Or(cmp.Compare(a.Exit, b.Exit), cmp.Compare(a.Carrier, b.Carrier), cmp.Compare(a.ISP, b.ISP))
	})
	return out
}

// Advice is the carrier that did best at this time of the day.
type Advice struct {
	Exit    string  `json:"exit"`
	Carrier string  `json:"carrier"`
	Down    float64 `json:"down_mbps"`
	Alive   float64 `json:"alive_pct"`
	Tests   int64   `json:"tests"`
	Now     string  `json:"now,omitempty"` // the carrier in use, if it is another
	NowDown float64 `json:"now_mbps"`      // what that one did
	Hourly  bool    `json:"hourly"`        // from the same hours of the day, not from all
}

const (
	enough     = 4   // automatic tests before anything is said about a carrier
	enoughFull = 2   // full ones
	muchMore   = 1.2 // so much better than the one in use, or it is not worth a switch
)

// Advise compares the carriers of an exit from this provider in the last four
// weeks, in the hours around this one if there are enough tests of them. usable
// are the carriers that may run. ok is false if there is too little to go by.
func (s *Store) Advise(exit, isp, active string, usable []string, now time.Time) (Advice, bool) {
	from := now.Add(-28 * 24 * time.Hour).Unix()
	h := now.UTC().Hour()
	near, all := map[string]Sum{}, map[string]Sum{}
	add := func(m map[string]Sum, c string, v Sum) {
		x := m[c]
		x.add(v)
		m[c] = x
	}
	s.mu.Lock()
	for k, v := range s.slots {
		if !k.Hourly || k.Exit != exit || k.ISP != isp || k.At < from || !slices.Contains(usable, k.Carrier) {
			continue
		}
		add(all, k.Carrier, *v)
		if d := (k.Hour - h + 24) % 24; d <= 1 || d == 23 {
			add(near, k.Carrier, *v)
		}
	}
	s.mu.Unlock()
	names := slices.Sorted(slices.Values(usable))
	for _, x := range []struct {
		m      map[string]Sum
		full   bool
		need   int64
		hourly bool
	}{{near, false, enough, true}, {all, false, enough, false}, {all, true, enoughFull, false}} {
		tested := func(c string) bool { _, n := x.m[c].speed(x.full); return n >= x.need }
		if active != "" && !tested(active) {
			continue
		}
		best, known := "", 0
		for _, c := range names {
			if tested(c) {
				known++
				if best == "" || x.m[c].score(x.full) > x.m[best].score(x.full) {
					best = c
				}
			}
		}
		if known < 2 || x.m[best].score(x.full) <= 0 {
			continue
		}
		a := Advice{Exit: exit, Carrier: best, Hourly: x.hourly}
		if active != "" && best != active {
			if x.m[best].score(x.full) < x.m[active].score(x.full)*muchMore {
				a.Carrier = active
			} else {
				a.Now = active
				a.NowDown, _ = x.m[active].speed(x.full)
			}
		}
		a.Down, a.Tests = x.m[a.Carrier].speed(x.full)
		a.Alive = 100 * x.m[a.Carrier].alive()
		return a, true
	}
	return Advice{}, false
}
