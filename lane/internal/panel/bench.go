package panel

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"lane/internal/bench"
	"lane/internal/config"
	"lane/internal/sup"
)

// The history of the measurements: which carrier does best, from which internet
// and at what time of the day. It is made of what is measured anyway, plus the
// comparisons of the page and the reports of "fastlane probe". Where this server
// is, the administrator writes down; nobody is asked, and nothing is sent.

// benchTick adds what the supervisors found since the last time.
func (m *Manager) benchTick(states []sup.State, now time.Time) {
	isp := m.Client().ISP
	for _, st := range states {
		for _, c := range st.Carriers {
			if c.Blocked || c.Link() || c.CheckedAt.IsZero() {
				continue
			}
			k := bench.Key{Exit: st.Exit, Carrier: c.Name, ISP: isp}
			m.lmu.Lock()
			last := m.benchAt[k]
			m.benchAt[k] = [2]time.Time{c.CheckedAt, c.SpeedAt}
			m.lmu.Unlock()
			if c.CheckedAt.After(last[0]) {
				m.Bench.Add(bench.Sample{Key: k, At: now, Up: c.Up, RTT: c.RTTms, Loss: min(max(c.LossPct, 0), 100)}, now)
			}
			if c.SpeedAt.After(last[1]) && c.Up {
				m.Bench.Add(bench.Sample{Key: k, Kind: bench.Auto, At: now, Up: true, Down: c.DownMbps}, now)
			}
		}
	}
}

// benchCompare keeps the result of a comparison.
func (m *Manager) benchCompare(j Job) {
	now := time.Now()
	for _, r := range j.Rows {
		if r.State == "done" {
			m.Bench.Add(bench.Sample{Key: bench.Key{Exit: j.Exit, Carrier: r.Carrier, ISP: m.Client().ISP}, Kind: bench.Full, At: now, Up: true,
				RTT: r.Ping, Loss: r.Loss, Down: r.Down, UpMbps: r.Upl}, now)
		}
	}
}

// ProbeReport is the file that "fastlane probe" writes.
type ProbeReport struct {
	Time    time.Time    `json:"time"`
	ISP     string       `json:"isp"`
	Exit    string       `json:"exit"`
	Host    string       `json:"host"`
	Results []sup.CState `json:"results"`
}

var benchName = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// ImportProbe adds the report of a tester. isp, if set, goes before what the
// report says. It belongs to the exit with the same address.
func (m *Manager) ImportProbe(p ProbeReport, isp string, now time.Time) (int, error) {
	if isp = bench.Clean(isp); isp == "" {
		isp = bench.Clean(p.ISP)
	}
	if isp == "" {
		return 0, errors.New("the report does not say from which internet it is: write that")
	}
	exit := ""
	for _, e := range m.Client().Exits {
		if e.Host == p.Host && p.Host != "" {
			exit = e.Name
		}
	}
	if exit == "" {
		return 0, errors.New("the report is of an exit that is not on this panel")
	}
	if len(p.Results) == 0 || len(p.Results) > 200 {
		return 0, errors.New("this is not a report of fastlane probe")
	}
	n := 0
	for _, r := range p.Results {
		if !benchName.MatchString(r.Name) || r.Blocked {
			continue
		}
		k := bench.Key{Exit: exit, Carrier: r.Name, ISP: isp}
		up := r.Up && r.Verdict != sup.Down
		ok := m.Bench.Add(bench.Sample{Key: k, At: p.Time, Up: up, RTT: r.RTTms, Loss: r.LossPct}, now)
		if up {
			ok = m.Bench.Add(bench.Sample{Key: k, Kind: bench.Full, At: p.Time, Up: true, RTT: r.RTTms, Loss: r.LossPct, Down: r.DownMbps, UpMbps: r.UpMbps}, now) && ok
		}
		if ok {
			n++
		}
	}
	if n == 0 {
		return 0, errors.New("nothing in the report can be used (is its date right?)")
	}
	return n, nil
}

// Advice says for every exit which carrier did best at this time of the day.
func (m *Manager) Advice(now time.Time) []bench.Advice {
	out := []bench.Advice{}
	isp := m.Client().ISP
	for _, st := range m.States() {
		var usable []string
		for _, c := range st.Carriers {
			if !c.Blocked && !c.Link() && c.Up && c.Verdict != sup.Cut {
				usable = append(usable, c.Name)
			}
		}
		if a, ok := m.Bench.Advise(st.Exit, isp, st.Active, usable, now); ok {
			out = append(out, a)
		}
	}
	return out
}

func (s *Server) benchRoutes(api *http.ServeMux) {
	m := s.M
	api.HandleFunc("GET /api/bench", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		days, _ := strconv.Atoi(q.Get("days"))
		tz, _ := strconv.Atoi(q.Get("tz"))
		if tz < -840 || tz > 840 {
			tz = 0
		}
		f := bench.Filter{Exit: q.Get("exit"), Days: days, Offset: tz}
		if q.Has("isp") {
			isp := q.Get("isp")
			f.ISP = &isp
		}
		now := time.Now()
		jsonOut(w, 200, map[string]any{"rows": m.Bench.Compare(f, now), "isps": m.Bench.ISPs(), "isp": m.Client().ISP, "advice": m.Advice(now)})
	})
	api.HandleFunc("POST /api/bench/isp", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ ISP string }
		if !decode(w, r, &req, 1024) {
			return
		}
		reply(w, m.Update(func(c *config.Client) error { c.ISP = bench.Clean(req.ISP); return nil }))
	})
	api.HandleFunc("POST /api/bench/import", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ISP    string
			Report json.RawMessage
		}
		if !decode(w, r, &req, 512<<10) {
			return
		}
		var p ProbeReport
		if len(req.Report) == 0 || json.Unmarshal(req.Report, &p) != nil {
			errOut(w, 400, errors.New("this is not a report of fastlane probe"))
			return
		}
		n, err := m.ImportProbe(p, req.ISP, time.Now())
		if err != nil {
			errOut(w, 400, err)
			return
		}
		m.logf("[panel] a probe report was added: %d carriers", n)
		jsonOut(w, 200, map[string]int{"carriers": n})
	})
	api.HandleFunc("POST /api/bench/clear", func(w http.ResponseWriter, r *http.Request) {
		m.Bench.Forget("")
		reply(w, m.Bench.Save(time.Now()))
	})
}

var countryRe = regexp.MustCompile(`^([A-Z]{2})?$`)

// SetCountry writes down in which country an exit is ("" = not said).
func (m *Manager) SetCountry(name, cc string) error {
	cc = strings.ToUpper(strings.TrimSpace(cc))
	if !countryRe.MatchString(cc) {
		return errors.New("a country is two letters, like DE")
	}
	_, err := m.editExit(name, func(e *config.Exit) error { e.Country = cc; return nil })
	return err
}

// hostOf is the host of a host:port.
func hostOf(addr string) string { h, _, _ := net.SplitHostPort(addr); return h }
