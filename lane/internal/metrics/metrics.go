// Package metrics keeps the panel's history: gauges (traffic rate, CPU, ping)
// at several resolutions, each point holding the mean of its interval and the
// peak inside it, plus byte totals per day. It is saved to disk so history
// survives restarts.
package metrics

import (
	"compress/gzip"
	"encoding/gob"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Point is one interval: mean and peak of the samples that fell in it.
type Point struct {
	T   int64   `json:"t"` // unix seconds, start of the interval
	Avg float64 `json:"avg"`
	Max float64 `json:"max"`
	N   int     `json:"-"`
}

type tier struct {
	Step, Keep int64 // seconds
}

// Tiers: 10 s for the last hour, 1 min for a day, 10 min for a week,
// 1 h for 90 days, 1 day for 3 years.
var tiers = []tier{{10, 3600}, {60, 86400}, {600, 7 * 86400}, {3600, 90 * 86400}, {86400, 3 * 365 * 86400}}

type series struct {
	Tiers [][]Point
}

type Store struct {
	mu     sync.Mutex
	Series map[string]*series
	Daily  map[string]map[string]int64 // key -> "2006-01-02" -> bytes
	Since  map[string]int64            // key -> first time it was counted
	Totals map[string]int64            // key -> bytes since first counted
	path   string
}

func New(path string) *Store {
	s := &Store{Series: map[string]*series{}, Daily: map[string]map[string]int64{}, Since: map[string]int64{}, Totals: map[string]int64{}, path: path}
	s.load()
	return s
}

// Add records one sample of a gauge.
func (s *Store) Add(key string, v float64, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sr := s.Series[key]
	if sr == nil {
		sr = &series{Tiers: make([][]Point, len(tiers))}
		s.Series[key] = sr
	}
	t := now.Unix()
	for i, tr := range tiers {
		b := t / tr.Step * tr.Step
		ps := sr.Tiers[i]
		if n := len(ps); n > 0 && ps[n-1].T == b {
			p := &ps[n-1]
			p.Avg = (p.Avg*float64(p.N) + v) / float64(p.N+1)
			p.N++
			p.Max = max(p.Max, v)
			continue
		}
		ps = append(ps, Point{T: b, Avg: v, Max: v, N: 1})
		cut := t - tr.Keep
		j := 0
		for j < len(ps) && ps[j].T < cut {
			j++
		}
		sr.Tiers[i] = ps[j:]
	}
}

// AddBytes adds traffic to a counter's day.
func (s *Store) AddBytes(key string, n int64, now time.Time) {
	if n <= 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.Daily[key]
	if d == nil {
		d = map[string]int64{}
		s.Daily[key] = d
	}
	d[now.Format("2006-01-02")] += n
	if _, ok := s.Since[key]; !ok {
		s.Since[key] = now.Unix()
	}
	s.Totals[key] += n
}

// Query returns the points of the last rng (0 = everything kept).
func (s *Store) Query(key string, rng time.Duration, now time.Time) (step int64, pts []Point) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sr := s.Series[key]
	i := len(tiers) - 1
	if rng > 0 {
		for k, tr := range tiers {
			if tr.Keep >= int64(rng.Seconds()) {
				i = k
				break
			}
		}
	}
	if sr == nil {
		return tiers[i].Step, nil
	}
	cut := int64(0)
	if rng > 0 {
		cut = now.Add(-rng).Unix()
	}
	for _, p := range sr.Tiers[i] {
		if p.T >= cut {
			pts = append(pts, p)
		}
	}
	return tiers[i].Step, pts
}

// Day is one day's traffic of a counter.
type Day struct {
	Day   string `json:"day"`
	Bytes int64  `json:"bytes"`
}

// Days returns the last n days of a counter, oldest first (missing days are 0).
func (s *Store) Days(key string, n int, now time.Time) []Day {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Day, n)
	for i := 0; i < n; i++ {
		d := now.AddDate(0, 0, -(n - 1 - i)).Format("2006-01-02")
		out[i] = Day{d, s.Daily[key][d]}
	}
	return out
}

// Sum returns bytes of a counter from day "from" (inclusive) to today.
func (s *Store) Sum(key string, from time.Time) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := from.Format("2006-01-02")
	var t int64
	for d, v := range s.Daily[key] {
		if d >= f {
			t += v
		}
	}
	return t
}

// Total returns everything counted for key and when counting started.
func (s *Store) Total(key string) (int64, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Totals[key], s.Since[key]
}

// Reset forgets a counter (and its gauges with the same prefix).
func (s *Store) Reset(prefix string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k := range s.Daily {
		if k == prefix || len(k) > len(prefix) && k[:len(prefix)+1] == prefix+"." {
			delete(s.Daily, k)
			delete(s.Totals, k)
			delete(s.Since, k)
		}
	}
	for k := range s.Series {
		if k == prefix || len(k) > len(prefix) && k[:len(prefix)+1] == prefix+"." {
			delete(s.Series, k)
		}
	}
}

// Keys lists the counters with daily data, sorted.
func (s *Store) Keys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var k []string
	for x := range s.Daily {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}

type disk struct {
	Series map[string]*series
	Daily  map[string]map[string]int64
	Since  map[string]int64
	Totals map[string]int64
}

// Save writes the store atomically.
func (s *Store) Save() error {
	if s.path == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	os.MkdirAll(filepath.Dir(s.path), 0o755)
	tmp := s.path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	z := gzip.NewWriter(f)
	err = gob.NewEncoder(z).Encode(disk{s.Series, s.Daily, s.Since, s.Totals})
	if e := z.Close(); err == nil {
		err = e
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) load() {
	if s.path == "" {
		return
	}
	f, err := os.Open(s.path)
	if err != nil {
		return
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return
	}
	var d disk
	if gob.NewDecoder(z).Decode(&d) != nil {
		return
	}
	if d.Series != nil {
		for _, sr := range d.Series {
			for len(sr.Tiers) < len(tiers) {
				sr.Tiers = append(sr.Tiers, nil)
			}
		}
		s.Series = d.Series
	}
	if d.Daily != nil {
		s.Daily = d.Daily
	}
	if d.Since != nil {
		s.Since = d.Since
	}
	if d.Totals != nil {
		s.Totals = d.Totals
	}
}
