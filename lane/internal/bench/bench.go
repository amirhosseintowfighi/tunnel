// Package bench remembers how the carriers of every exit did, hour by hour and
// per internet provider, so that they can be compared and one be suggested.
// Everything stays in one file on this server.
package bench

import (
	"bytes"
	"compress/gzip"
	"encoding/gob"
	"math"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"lane/internal/fsafe"
)

// Key is what is measured. ISP is the name the administrator gave to the
// internet of this server or of the tester; it may be empty.
type Key struct {
	Exit, Carrier, ISP string
}

// slot is what a sample is added to: one for its day, and one for its hour of the
// day in that week.
type slot struct {
	Key
	Hourly bool
	At     int64 // start of the day or of the week, unix, UTC
	Hour   int   // 0-23 UTC when Hourly
}

// Sum adds up the samples of a slot. The automatic speed tests are short and
// small, the ones that a person starts are long and wide: they give other
// numbers for the same line, so they are kept apart and never averaged together.
type Sum struct {
	Seen, Up int64 // looks at the carrier, and those that found it working
	N        int64 // automatic speed tests
	Down     float64
	NF       int64 // full tests
	FDown    float64
	FUp      float64
	NR       int64
	RTT      float64
	Loss     float64
}

func (s *Sum) add(o Sum) {
	s.Seen += o.Seen
	s.Up += o.Up
	s.N += o.N
	s.Down += o.Down
	s.NF += o.NF
	s.FDown += o.FDown
	s.FUp += o.FUp
	s.NR += o.NR
	s.RTT += o.RTT
	s.Loss += o.Loss
}

const (
	keepDays  = 180 * 24 * time.Hour
	keepHours = 8 * 7 * 24 * time.Hour
	// maxSlots limits the memory (about 200 bytes each), whatever is imported.
	maxSlots = 100000
	// maxKeys: so many exits, carriers and providers together
	maxKeys = 2000
)

// Store is safe for concurrent use.
type Store struct {
	mu    sync.Mutex
	path  string
	slots map[slot]*Sum
	keys  map[Key]int // slots of each
}

// New opens the store at path ("" = memory only). A file that cannot be read is
// left behind when the next one is saved: this is only history.
func New(path string) *Store {
	s := &Store{path: path, slots: map[slot]*Sum{}, keys: map[Key]int{}}
	s.load()
	return s
}

// Kind says what a sample is.
type Kind int

const (
	Look Kind = iota // is it up, how far
	Auto             // an automatic speed test: Down
	Full             // a comparison or a probe: Down and UpMbps, RTT and Loss
)

// Sample is one measurement of a carrier.
type Sample struct {
	Key
	Kind      Kind
	At        time.Time
	Up        bool
	RTT, Loss float64
	Down      float64
	UpMbps    float64
}

func fine(v, top float64) bool { return !math.IsNaN(v) && v >= 0 && v <= top }

// Valid refuses what cannot have been measured.
func (x Sample) Valid(now time.Time) bool {
	return x.Exit != "" && x.Carrier != "" && len(x.Exit) <= 64 && len(x.Carrier) <= 64 && len(x.ISP) <= 200 &&
		fine(x.RTT, 60000) && fine(x.Loss, 100) && fine(x.Down, 1e6) && fine(x.UpMbps, 1e6) &&
		x.At.Before(now.Add(time.Hour)) && now.Sub(x.At) < keepDays
}

// Add counts a sample. It reports false if it is not valid or there is no room.
func (s *Store) Add(x Sample, now time.Time) bool {
	if !x.Valid(now) {
		return false
	}
	var v Sum
	switch x.Kind {
	case Look:
		v.Seen = 1
	case Auto:
		v.N, v.Down = 1, x.Down
	case Full:
		v.NF, v.FDown, v.FUp = 1, x.Down, x.UpMbps
	}
	if x.Up && x.Kind != Auto {
		v.NR, v.RTT, v.Loss = 1, x.RTT, x.Loss
	}
	if x.Up && x.Kind == Look {
		v.Up = 1
	}
	at := x.At.UTC()
	day := time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, time.UTC)
	week := day.AddDate(0, 0, -int(day.Weekday()))
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.keys[x.Key] == 0 && len(s.keys) >= maxKeys {
		return false
	}
	ok := s.put(slot{x.Key, false, day.Unix(), 0}, v)
	if now.Sub(at) < keepHours {
		ok = s.put(slot{x.Key, true, week.Unix(), at.Hour()}, v) && ok
	}
	return ok
}

func (s *Store) put(k slot, v Sum) bool { // with mu
	c := s.slots[k]
	if c == nil {
		if len(s.slots) >= maxSlots {
			return false
		}
		c = &Sum{}
		s.slots[k] = c
		s.keys[k.Key]++
	}
	c.add(v)
	return true
}

func (s *Store) drop(gone func(slot) bool) { // with mu
	for k := range s.slots {
		if gone(k) {
			delete(s.slots, k)
			if s.keys[k.Key]--; s.keys[k.Key] <= 0 {
				delete(s.keys, k.Key)
			}
		}
	}
}

// Forget removes an exit's history ("" = everything).
func (s *Store) Forget(exit string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.drop(func(k slot) bool { return exit == "" || k.Exit == exit })
}

func (s *Store) prune(now time.Time) {
	s.drop(func(k slot) bool {
		keep := keepDays
		if k.Hourly {
			keep = keepHours + 7*24*time.Hour
		}
		return now.Sub(time.Unix(k.At, 0)) > keep
	})
}

// ISPs lists the provider names that have history, sorted.
func (s *Store) ISPs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []string{}
	for k := range s.keys {
		if !slices.Contains(out, k.ISP) {
			out = append(out, k.ISP)
		}
	}
	slices.Sort(out)
	return out
}

// diskRow is a slot in the file.
type diskRow struct {
	Exit, Carrier, ISP string
	Hourly             bool
	At                 int64
	Hour               int
	V                  Sum
}

// Save writes the store in one step.
func (s *Store) Save(now time.Time) error {
	if s.path == "" {
		return nil
	}
	s.mu.Lock()
	s.prune(now)
	rows := make([]diskRow, 0, len(s.slots))
	for k, v := range s.slots {
		rows = append(rows, diskRow{k.Exit, k.Carrier, k.ISP, k.Hourly, k.At, k.Hour, *v})
	}
	s.mu.Unlock()
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	if err := gob.NewEncoder(z).Encode(rows); err != nil {
		return err
	}
	if err := z.Close(); err != nil {
		return err
	}
	return fsafe.Write(s.path, b.Bytes(), 0o600)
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
	var rows []diskRow
	if gob.NewDecoder(z).Decode(&rows) != nil {
		return
	}
	for _, r := range rows[:min(len(rows), maxSlots)] {
		s.put(slot{Key{r.Exit, r.Carrier, r.ISP}, r.Hourly, r.At, r.Hour}, r.V)
	}
}

// Clean makes a provider name fit to be shown and stored.
func Clean(isp string) string {
	isp = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f {
			return ' '
		}
		return r
	}, isp)), " ")
	r := []rune(isp)
	return string(r[:min(len(r), 40)])
}
