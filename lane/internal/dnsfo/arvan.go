package dnsfo

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// ArvanURL is the CDN API of ArvanCloud; tests replace it.
var ArvanURL = "https://napi.arvancloud.ir/cdn/4.0"

type arvan struct{ api }

// ArvanCloud has one record for a name and type, with a list of addresses. What
// is not used here (country, port, how the CDN talks to the server) is sent back
// as it was.
type arRecord map[string]any

func (r arRecord) str(k string) string { s, _ := r[k].(string); return s }

func (r arRecord) values() []map[string]any {
	var out []map[string]any
	l, _ := r["value"].([]any)
	for _, x := range l {
		if m, ok := x.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func (r arRecord) addrs() []Addr {
	out := []Addr{}
	for _, m := range r.values() {
		ip, _ := m["ip"].(string)
		w, _ := m["weight"].(float64)
		out = append(out, Addr{IP: canon(ip), Weight: int(w)})
	}
	return out
}

func (a *arvan) path(zone string) string { return "/domains/" + url.PathEscape(zone) + "/dns-records" }

func (a *arvan) Check(ctx context.Context, zone string) error {
	return a.call(ctx, http.MethodGet, a.path(zone)+"?per_page=1", nil, nil)
}

// label is the name inside the zone; the zone itself is "@".
func label(s Set) string {
	if s.Name == s.Zone {
		return "@"
	}
	return strings.TrimSuffix(s.Name, "."+s.Zone)
}

func (a *arvan) find(ctx context.Context, s Set) (arRecord, error) {
	for page := 1; page <= 20; page++ {
		var l []arRecord
		if err := a.call(ctx, http.MethodGet, fmt.Sprintf("%s?per_page=100&page=%d", a.path(s.Zone), page), nil, &l); err != nil {
			return nil, err
		}
		for _, r := range l {
			n := strings.TrimSuffix(strings.ToLower(r.str("name")), ".")
			if strings.EqualFold(r.str("type"), s.Type) && (n == label(s) || n == s.Name) {
				return r, nil
			}
		}
		if len(l) < 100 {
			break
		}
	}
	return nil, nil
}

func (a *arvan) Read(ctx context.Context, s Set) ([]Addr, error) {
	r, err := a.find(ctx, s)
	return r.addrs(), err
}

func (a *arvan) Write(ctx context.Context, s Set, want []Addr) error {
	old, err := a.find(ctx, s)
	if err != nil {
		return err
	}
	ttl := s.TTL
	if ttl == 0 {
		ttl = 120
	}
	old1 := map[string]map[string]any{}
	var port any
	for _, m := range old.values() {
		ip, _ := m["ip"].(string)
		old1[canon(ip)] = m
		if port == nil {
			port = m["port"] // of the service behind the CDN, the same on every server
		}
	}
	var vals []map[string]any
	same := len(old.addrs()) > 0
	for _, w := range result(s, old.addrs(), want) {
		m := old1[w.IP]
		if m == nil {
			m, same = map[string]any{"ip": w.IP, "port": port, "weight": 1}, false
		}
		if s.Spread && holds(want, w.IP) {
			n := max(w.Weight, 1)
			if v, _ := m["weight"].(float64); int(v) != n {
				same = false
			}
			m["weight"] = n
		}
		vals = append(vals, m)
	}
	t, _ := old["ttl"].(float64)
	cloud, _ := old["cloud"].(bool)
	if same && len(vals) == len(old.values()) && int(t) == ttl && cloud == s.Proxied {
		return nil
	}
	rec := map[string]any{"type": strings.ToLower(s.Type), "name": label(s), "value": vals, "ttl": ttl, "cloud": s.Proxied}
	for _, k := range []string{"upstream_https", "ip_filter_mode"} {
		if v := old[k]; v != nil {
			rec[k] = v
		}
	}
	if s.Spread && old == nil {
		rec["ip_filter_mode"] = map[string]any{"count": "single", "order": "weighted", "geo_filter": "none"}
	}
	if id := old.str("id"); id != "" {
		return a.call(ctx, http.MethodPut, a.path(s.Zone)+"/"+url.PathEscape(id), rec, nil)
	}
	return a.call(ctx, http.MethodPost, a.path(s.Zone), rec, nil)
}
