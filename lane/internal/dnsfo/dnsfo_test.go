package dnsfo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"lane/internal/cloudflare"
	"lane/internal/config"
)

// fakeCF is a tiny in-memory Cloudflare API: one zone, a set of DNS records.
type fakeCF struct {
	mu      sync.Mutex
	records map[string]*cloudflare.Record // key: type|name
	puts    int
}

func newFakeCF() *fakeCF { return &fakeCF{records: map[string]*cloudflare.Record{}} }

func (f *fakeCF) handler() http.Handler {
	ok := func(w http.ResponseWriter, result any) {
		json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "result": result})
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/zones", func(w http.ResponseWriter, r *http.Request) {
		ok(w, []map[string]string{{"id": "zone123", "name": r.URL.Query().Get("name")}})
	})
	mux.HandleFunc("/zones/zone123/dns_records", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		switch r.Method {
		case http.MethodGet:
			typ, name := r.URL.Query().Get("type"), r.URL.Query().Get("name")
			var out []cloudflare.Record
			if rec, has := f.records[typ+"|"+name]; has {
				out = append(out, *rec)
			}
			ok(w, out)
		case http.MethodPost:
			var rec cloudflare.Record
			json.NewDecoder(r.Body).Decode(&rec)
			rec.ID = "rec-" + rec.Name
			f.records[rec.Type+"|"+rec.Name] = &rec
			ok(w, rec)
		}
	})
	mux.HandleFunc("/zones/zone123/dns_records/", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.puts++
		var rec cloudflare.Record
		json.NewDecoder(r.Body).Decode(&rec)
		id := strings.TrimPrefix(r.URL.Path, "/zones/zone123/dns_records/")
		rec.ID = id
		f.records[rec.Type+"|"+rec.Name] = &rec
		ok(w, rec)
	})
	return mux
}

func (f *fakeCF) content() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r, ok := f.records["A|t.example.com"]; ok {
		return r.Content
	}
	return ""
}

func TestFailoverAndFailback(t *testing.T) {
	fake := newFakeCF()
	srv := httptest.NewServer(fake.handler())
	defer srv.Close()
	old := cloudflare.BaseURL
	cloudflare.BaseURL = srv.URL
	defer func() { cloudflare.BaseURL = old }()

	// Health is driven by this set of "up" targets.
	var hmu sync.Mutex
	up := map[string]bool{"1.1.1.1": true, "2.2.2.2": true}
	health := func(ctx context.Context, target string, port int, to time.Duration) bool {
		hmu.Lock()
		defer hmu.Unlock()
		return up[target]
	}
	setUp := func(t string, v bool) { hmu.Lock(); up[t] = v; hmu.Unlock() }

	cfg := config.CloudflareDNS{
		Token: "tok", Zone: "example.com", Record: "t.example.com",
		Type: "A", Targets: []string{"1.1.1.1", "2.2.2.2"},
	}
	m := New(cfg, health)
	ctx := context.Background()

	// 1. Both healthy -> record points at the top-priority target.
	must(t, m.Reconcile(ctx))
	if got := fake.content(); got != "1.1.1.1" {
		t.Fatalf("initial: want 1.1.1.1, got %q", got)
	}
	if st := m.Status(); st.Current != "1.1.1.1" || st.Changes != 1 {
		t.Fatalf("status after initial: %+v", st)
	}

	// 2. Reconcile again with no change -> no extra repoint, no PUT.
	must(t, m.Reconcile(ctx))
	if st := m.Status(); st.Changes != 1 {
		t.Fatalf("stable reconcile changed the record: changes=%d", st.Changes)
	}

	// 3. Primary goes down -> fail over to 2.2.2.2.
	setUp("1.1.1.1", false)
	must(t, m.Reconcile(ctx))
	if got := fake.content(); got != "2.2.2.2" {
		t.Fatalf("failover: want 2.2.2.2, got %q", got)
	}
	if st := m.Status(); st.Current != "2.2.2.2" || st.Changes != 2 {
		t.Fatalf("status after failover: %+v", st)
	}

	// 4. Stay on 2.2.2.2 while it is healthy even though 1.1.1.1 is back,
	//    then 2.2.2.2 drops -> fail back to the healthy 1.1.1.1.
	setUp("1.1.1.1", true)
	must(t, m.Reconcile(ctx))
	if got := fake.content(); got != "2.2.2.2" {
		t.Fatalf("should stay on current healthy target, got %q", got)
	}
	setUp("2.2.2.2", false)
	must(t, m.Reconcile(ctx))
	if got := fake.content(); got != "1.1.1.1" {
		t.Fatalf("failback: want 1.1.1.1, got %q", got)
	}

	// 5. Everything down -> error, record left untouched.
	setUp("1.1.1.1", false)
	before := fake.content()
	if err := m.Reconcile(ctx); err == nil {
		t.Fatal("expected an error when all targets are down")
	}
	if got := fake.content(); got != before {
		t.Fatalf("record changed while all down: %q -> %q", before, got)
	}
	if st := m.Status(); st.LastError == "" || len(st.Down) != 2 {
		t.Fatalf("status when all down: %+v", st)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// The AAAA record follows the health of the IPv6 addresses, the A record that of the others.
func TestAAAA(t *testing.T) {
	fake := newFakeCF()
	srv := httptest.NewServer(fake.handler())
	defer srv.Close()
	old := cloudflare.BaseURL
	cloudflare.BaseURL = srv.URL
	defer func() { cloudflare.BaseURL = old }()
	var mu sync.Mutex
	down := map[string]bool{}
	health := func(_ context.Context, target string, _ int, _ time.Duration) bool {
		mu.Lock()
		defer mu.Unlock()
		return !down[target]
	}
	rec := func(typ string) string {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		if r := fake.records[typ+"|t.example.com"]; r != nil {
			return r.Content
		}
		return ""
	}
	want := func(m *Manager, a, aaaa string, changes int) {
		t.Helper()
		m.Reconcile(context.Background())
		st := m.Status()
		if rec("A") != a || rec("AAAA") != aaaa || st.AAAA == nil || st.AAAA.Changes != changes {
			t.Errorf("A %q, AAAA %q, status %+v %+v; want %q %q", rec("A"), rec("AAAA"), st, st.AAAA, a, aaaa)
		}
	}
	c := config.CloudflareDNS{Token: "tok", Zone: "example.com", Record: "t.example.com",
		Targets: []string{"1.1.1.1", "2001:DB8:0::1", "2.2.2.2"}, Targets6: []string{"2001:db8::2"}}
	m := New(c, health)
	want(m, "1.1.1.1", "2001:db8::1", 1)
	want(m, "1.1.1.1", "2001:db8::1", 1) // the same address in another spelling is no change
	down["2001:db8::1"] = true
	want(m, "1.1.1.1", "2001:db8::2", 2)
	down["2001:db8::2"], down["1.1.1.1"] = true, true
	want(m, "2.2.2.2", "2001:db8::2", 2) // no healthy one: left as it is, and IPv4 goes on
	if st := m.Status(); st.LastError != "" || st.AAAA.LastError == "" {
		t.Errorf("%+v %+v", st, st.AAAA)
	}
	c.Type = "AAAA"
	c.Targets, c.Targets6 = []string{"2001:db8::9"}, nil
	m = New(c, health)
	must(t, m.Reconcile(context.Background()))
	if rec("AAAA") != "2001:db8::9" || rec("A") != "2.2.2.2" || m.Status().AAAA != nil {
		t.Error(rec("A"), rec("AAAA"))
	}
}
