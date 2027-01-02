package dnsfo

import (
	"time"

	"lane/internal/config"
)

// Health is what the checks of one target came to.
type Health struct {
	Known bool      `json:"known"` // false until the first verdict
	Up    bool      `json:"up"`
	Since time.Time `json:"since"`
	Run   int       `json:"run,omitempty"` // checks in a row that say the opposite
}

// saw counts one check. One lost packet is not an outage and one good answer no
// recovery: bad or good ones in a row turn the verdict.
func (h *Health) saw(ok bool, c config.DNSCheck, now time.Time) {
	bad, good := c.Bad, c.Good
	if bad == 0 {
		bad = 3
	}
	if good == 0 {
		good = 3
	}
	if !h.Known && ok {
		*h = Health{Known: true, Up: true, Since: now}
		return
	}
	if h.Known && ok == h.Up {
		h.Run = 0
		return
	}
	h.Run++
	if ok && h.Run >= good || !ok && h.Run >= bad {
		*h = Health{Known: true, Up: ok, Since: now}
	}
}

// doubt: a target that is not known to be down just failed. The next check
// comes soon.
func (h Health) doubt() bool { return !h.Known || h.Up && h.Run > 0 }

// choose says what the record should hold, nil if nothing is healthy. cur is what
// it holds now and changed when it was last changed.
func choose(r config.DNSRecord, t []config.DNSTarget, h map[string]*Health, cur []Addr, hold string, changed, now time.Time) (want []Addr, why string) {
	up := func(ip string) bool { x := h[ip]; return x != nil && x.Up }
	if r.Mode == "spread" {
		for _, x := range t {
			if up(x.IP) {
				want = append(want, Addr{x.IP, max(x.Weight, 1)})
			}
		}
		return want, "health"
	}
	if hold != "" && up(hold) {
		return []Addr{{IP: hold}}, "by hand"
	}
	now1, best := "", ""
	for _, x := range t {
		if !up(x.IP) {
			continue
		}
		if best == "" {
			best = x.IP
		}
		if now1 == "" && holds(cur, x.IP) {
			now1 = x.IP
		}
	}
	switch {
	case best == "":
		return nil, ""
	case now1 == "":
		return []Addr{{IP: best}}, "health"
	case r.Failback == "auto":
		after := time.Duration(r.After) * time.Minute
		if after == 0 {
			after = 5 * time.Minute
		}
		for _, x := range t {
			if x.IP == now1 {
				break
			}
			// not before everybody has the answer of the last change either
			if up(x.IP) && now.Sub(h[x.IP].Since) >= after && now.Sub(changed) >= max(after, 2*ttlOf(r)) {
				return []Addr{{IP: x.IP}}, "moved back"
			}
		}
	}
	return []Addr{{IP: now1}}, ""
}

func ttlOf(r config.DNSRecord) time.Duration {
	if r.TTL == 0 {
		return time.Minute
	}
	return time.Duration(r.TTL) * time.Second
}

// same compares without regard to order.
func same(a, b []Addr, weights bool) bool {
	if len(a) != len(b) {
		return false
	}
	for _, x := range a {
		ok := false
		for _, y := range b {
			ok = ok || x.IP == y.IP && (!weights || max(x.Weight, 1) == max(y.Weight, 1))
		}
		if !ok {
			return false
		}
	}
	return true
}
