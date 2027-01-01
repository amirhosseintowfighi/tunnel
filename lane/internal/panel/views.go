package panel

import (
	"fmt"
	"strings"
	"time"

	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/sup"
)

// ForwardView is a forward plus its live state, for the panel and the API.
type ForwardView struct {
	config.Forward
	Name       string       `json:"name"` // its ports and IP protocols
	Key        string       `json:"key"`
	Via        string       `json:"via"`  // exit the traffic uses now
	Peer       string       `json:"peer"` // its address
	Closed     string       `json:"closed,omitempty"`
	Rx         int64        `json:"rx"`
	Tx         int64        `json:"tx"`
	Today      RT           `json:"today"`
	Month      RT           `json:"month"`
	LastMonth  RT           `json:"last_month"`
	Since      int64        `json:"counted_since"`
	Period     RT           `json:"period"`
	PeriodFrom int64        `json:"period_from"`
	PeriodEnd  int64        `json:"period_end"`
	RxBps      float64      `json:"rx_bps"`
	TxBps      float64      `json:"tx_bps"`
	Pool       []MemberView `json:"pool,omitempty"`
	// HidesIP: the port asks for the clients' own addresses but the exit does
	// not see them now, and why.
	HidesIP string `json:"hides_ip,omitempty"`
	// V6Why: the port listens on IPv6 but cannot serve those clients now, and
	// why. V6Deaf: they are sent on, but nothing on the exit listens on IPv6 there.
	V6Why  string `json:"v6_why,omitempty"`
	V6Deaf string `json:"v6_deaf,omitempty"`
}

type RT struct {
	Rx int64 `json:"rx"`
	Tx int64 `json:"tx"`
}

func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

func (m *Manager) sum(key string, from, to time.Time) RT {
	var r RT
	for _, d := range m.Met.Days(key+".rx", int(to.Sub(from).Hours()/24)+1, to) {
		if d.Day >= from.Format("2006-01-02") && d.Day <= to.Format("2006-01-02") {
			r.Rx += d.Bytes
		}
	}
	for _, d := range m.Met.Days(key+".tx", int(to.Sub(from).Hours()/24)+1, to) {
		if d.Day >= from.Format("2006-01-02") && d.Day <= to.Format("2006-01-02") {
			r.Tx += d.Bytes
		}
	}
	return r
}

func (m *Manager) periods(key string, now time.Time) (today, month, last RT) {
	ms := monthStart(now)
	today = m.sum(key, now, now)
	month = m.sum(key, ms, now)
	last = m.sum(key, ms.AddDate(0, -1, 0), ms.AddDate(0, 0, -1))
	return
}

func (m *Manager) Forwards() []ForwardView {
	now := time.Now()
	m.lmu.Lock()
	rt, cl, pv, why := m.fwdRoute, m.fwdClosed, m.poolView, m.realWhy
	why6, note6 := m.sixWhy, m.sixNote
	m.lmu.Unlock()
	var out []ForwardView
	for _, f := range m.Client().Forwards {
		u := m.Fwd.U(f.ID)
		key := fmt.Sprintf("port.%d", f.ID)
		v := ForwardView{Forward: f, Name: forward.Name(f), Key: f.Proto + "/" + forward.Name(f), Via: rt[f.ID].Exit, Peer: rt[f.ID].Peer, Closed: cl[f.ID],
			Rx: u.Rx, Tx: u.Tx, Since: u.Since, Period: RT{u.PRx, u.PTx}, Pool: pv[f.ID], HidesIP: why[f.ID]}
		if f.V6() {
			v.V6Why, v.V6Deaf = why6[f.ID], note6[f.ID]
			if err := m.Fwd.V6Error(); err != nil {
				v.V6Why = "rules: " + err.Error()
			}
		}
		v.Today, v.Month, v.LastMonth = m.periods(key, now)
		if f.Plan != nil {
			v.PeriodFrom, v.PeriodEnd = f.Plan.PeriodFrom, forward.PeriodEnd(f.Plan)
		}
		if _, p := m.Met.Query(key+".rx", 30*time.Second, now); len(p) > 0 {
			v.RxBps = p[len(p)-1].Avg
		}
		if _, p := m.Met.Query(key+".tx", 30*time.Second, now); len(p) > 0 {
			v.TxBps = p[len(p)-1].Avg
		}
		out = append(out, v)
	}
	return out
}

// ResetTraffic zeroes the statistics of an exit ("exit.NAME"), a forward
// ("port.ID") or everything ("all"). Buyers' periods are not touched.
func (m *Manager) ResetTraffic(what string) {
	if what == "all" {
		for _, k := range m.Met.Keys() {
			m.Met.Reset(strings.TrimSuffix(strings.TrimSuffix(k, ".rx"), ".tx"))
		}
		for _, f := range m.Client().Forwards {
			m.Fwd.ResetCounters(f.ID)
		}
		return
	}
	m.Met.Reset(what)
	var id int
	if _, err := fmt.Sscanf(what, "port.%d", &id); err == nil {
		m.Fwd.ResetCounters(id)
	}
}

// ---- exits view ------------------------------------------------------------------

type ExitView struct {
	sup.State
	Name      string  `json:"name"`
	Label     string  `json:"label,omitempty"`
	Country   string  `json:"country,omitempty"`
	Index     int     `json:"index"`
	Disabled  bool    `json:"disabled"`
	Closed    string  `json:"closed,omitempty"` // off | quota
	Health    string  `json:"health"`           // ok | degraded | down | off
	RateMbit  float64 `json:"rate_mbit"`
	QuotaGB   float64 `json:"quota_gb"`
	RxBps     float64 `json:"rx_bps"`
	TxBps     float64 `json:"tx_bps"`
	Today     RT      `json:"today"`
	Month     RT      `json:"month"`
	LastMonth RT      `json:"last_month"`
	Total     RT      `json:"total"`
	Since     int64   `json:"counted_since"`
	Uptime    int64   `json:"uptime"` // seconds on the current carrier
	NCarriers int     `json:"n_carriers"`
}

func (m *Manager) Exits() []ExitView {
	now := time.Now()
	var out []ExitView
	for _, e := range m.Client().Exits {
		v := ExitView{Name: e.Name, Label: e.Label, Country: e.Country, Index: e.Index, Disabled: e.Disabled, RateMbit: e.RateMbit, QuotaGB: e.QuotaGB, NCarriers: len(e.Carriers)}
		if st, ok := m.state(e.Name); ok {
			v.State = st
		} else {
			v.State = sup.State{Exit: e.Name, Host: e.Host, Sources: e.Sources, Dests: e.Dests}
			for _, c := range e.Carriers {
				v.State.Carriers = append(v.State.Carriers, sup.NewState(e, c))
			}
		}
		key := "exit." + e.Name
		v.Today, v.Month, v.LastMonth = m.periods(key, now)
		rx, since := m.Met.Total(key + ".rx")
		tx, _ := m.Met.Total(key + ".tx")
		v.Total, v.Since = RT{rx, tx}, since
		m.lmu.Lock()
		if l := m.lv[e.Name]; l != nil {
			v.RxBps, v.TxBps = l.RxBps, l.TxBps
		}
		m.lmu.Unlock()
		up, all := 0, 0
		activeUp := false
		for _, c := range v.Carriers {
			if c.Blocked || c.Link() {
				continue
			}
			all++
			if c.Up {
				if c.Verdict != sup.Cut {
					up++
				}
				if c.Name == v.Active {
					activeUp = true
				}
			}
		}
		switch {
		case e.Disabled:
			v.Closed, v.Health = "off", "off"
		case m.quotaClosed(e.Name):
			v.Closed, v.Health = "quota", "off"
		case !activeUp:
			v.Health = "down"
		case up < all:
			v.Health = "degraded"
		default:
			v.Health = "ok"
		}
		if !v.State.Since.IsZero() && activeUp {
			v.Uptime = int64(now.Sub(v.State.Since).Seconds())
		}
		out = append(out, v)
	}
	return out
}

func (m *Manager) quotaClosed(name string) bool {
	m.lmu.Lock()
	defer m.lmu.Unlock()
	l := m.lv[name]
	return l != nil && l.quota == time.Now().Format("2006-01")
}
