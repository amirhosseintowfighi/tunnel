package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"lane/internal/config"
	"lane/internal/dnsfo"
	"lane/internal/notify"
)

// cfStub holds one A record of t.example.com at Cloudflare.
type cfStub struct {
	sync.Mutex
	ip     string
	writes int
}

func (f *cfStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.Lock()
	defer f.Unlock()
	ok := func(v any) { json.NewEncoder(w).Encode(map[string]any{"success": true, "result": v}) }
	if r.Header.Get("Authorization") != "Bearer good-token-123" {
		w.WriteHeader(403)
		io.WriteString(w, `{"success":false,"errors":[{"code":9109,"message":"Invalid access token"}]}`)
		return
	}
	if r.URL.Path == "/zones" {
		ok([]any{map[string]string{"id": "z"}})
		return
	}
	if r.Method != "GET" {
		var in struct{ Content string }
		json.NewDecoder(r.Body).Decode(&in)
		f.ip, f.writes = in.Content, f.writes+1
	}
	l := []any{}
	if f.ip != "" {
		l = append(l, map[string]any{"id": "r", "content": f.ip, "ttl": 60})
	}
	if r.Method != "GET" {
		ok(map[string]any{"id": "r"})
		return
	}
	ok(l)
}

func (f *cfStub) at() string { f.Lock(); defer f.Unlock(); return f.ip }

func dnsPanel(t *testing.T) (*httptest.Server, *http.Client, *Manager, *cfStub) {
	f := &cfStub{}
	cf := httptest.NewServer(f)
	oldURL, oldWait := dnsfo.CloudflareURL, dnsWait
	dnsfo.CloudflareURL, dnsWait = cf.URL, 0
	ts, c, m := setup(t)
	t.Cleanup(func() {
		ts.Close()
		m.dns.Use(context.Background(), nil)
		cf.Close()
		dnsfo.CloudflareURL, dnsWait = oldURL, oldWait
	})
	for range 200 { // startDNS has read the (empty) plan
		m.dnsMu.Lock()
		on := m.dnsOn
		m.dnsMu.Unlock()
		if on {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if code, _ := postJSON(c, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"}); code != 200 {
		t.Fatal("login")
	}
	return ts, c, m, f
}

func getDNS(t *testing.T, c *http.Client, url string) (v struct {
	Enabled bool
	Plan    dnsPlanView
	State   []dnsfo.Status
	Status  *dnsfo.Status
	History []dnsfo.Change
}, raw string) {
	t.Helper()
	r, err := c.Get(url + "/api/dns")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err, string(b))
	}
	return v, string(b)
}

func TestDNSPage(t *testing.T) {
	ts, c, m, cf := dnsPanel(t)
	v, _ := getDNS(t, c, ts.URL)
	if v.Enabled || len(v.Plan.Providers) != 0 {
		t.Fatalf("%+v", v)
	}
	key := strings.Repeat("k", 40)
	plan := map[string]any{"rev": v.Plan.Rev,
		"providers": []any{map[string]any{"name": "cf", "kind": "cloudflare", "token": "good-token-123"}, map[string]any{"name": "h", "kind": "webhook", "url": "https://192.0.2.9/hook?k=hidden", "token": key}},
		"records": []any{map[string]any{"name": "t.example.com", "zone": "example.com", "provider": "cf", "check": map[string]any{"port": 1},
			"targets": []any{map[string]any{"ip": "127.0.0.1"}, map[string]any{"ip": "127.0.0.2"}}}}}
	set := func(want int) {
		t.Helper()
		if code, b := postJSON(c, ts.URL+"/api/dns", plan); code != want {
			t.Fatalf("%d %v", code, b)
		}
	}
	set(200)
	set(409) // the same page sent twice
	v, raw := getDNS(t, c, ts.URL)
	if !v.Enabled || v.Status == nil || v.Status.Record != "t.example.com" || len(v.State) != 1 || v.Plan.Providers[1].URL != "https://192.0.2.9/hook?k=hidden" {
		t.Errorf("%+v", v)
	}
	if strings.Contains(raw, "good-token-123") || strings.Contains(raw, key) {
		t.Error("a secret is in the answer")
	}
	// without the token: the one that is there stays; of another kind it does not
	plan["rev"] = v.Plan.Rev
	ps := plan["providers"].([]any)
	delete(ps[0].(map[string]any), "token")
	delete(ps[1].(map[string]any), "token")
	set(200)
	if p, _ := m.Client().DNSPlan().Provider("cf"); p.Token != "good-token-123" {
		t.Error("the token is gone")
	}
	v, _ = getDNS(t, c, ts.URL)
	plan["rev"] = v.Plan.Rev
	ps[0].(map[string]any)["kind"] = "arvancloud"
	set(400)
	ps[0].(map[string]any)["kind"] = "cloudflare"
	// another server whose tunnels nobody sees from here
	recs := plan["records"].([]any)[0].(map[string]any)
	recs["check"] = map[string]any{"kind": "tunnel"}
	recs["targets"] = []any{map[string]any{"ip": "127.0.0.1"}, map[string]any{"ip": "192.0.2.50"}}
	set(400)
	// the account test
	for token, want := range map[string]int{"good-token-123": 200, "bad-token-4567": 400, "": 200} {
		code, b := postJSON(c, ts.URL+"/api/dns/test", map[string]any{"name": "cf", "kind": "cloudflare", "token": token, "zone": "example.com"})
		if s, _ := json.Marshal(b); code != want || strings.Contains(string(s), "bad-token-4567") {
			t.Errorf("%q: %d %s", token, code, s)
		}
	}
	// nobody is healthy, so nothing was written
	if cf.writes != 0 {
		t.Error("written without a healthy target")
	}
	// the secret is on disk only in the sealed file, and audit knows who did it
	if b, _ := os.ReadFile(m.path); strings.Contains(string(b), "good-token-123") && m.f.Schema >= config.SchemaSecrets {
		t.Error("the token is in the configuration file")
	}
}

// Only an administrator changes where the users go; who may look sees no secret,
// not even the address of a webhook.
func TestDNSRights(t *testing.T) {
	for _, s := range []string{"full", "ports", "read"} {
		if tokenAllowed(s, "POST", "/api/dns") || tokenAllowed(s, "POST", "/api/dns/move") || !tokenAllowed(s, "GET", "/api/dns") {
			t.Error(s)
		}
	}
	if viewerAllowed("POST", "/api/dns/move") || !viewerAllowed("GET", "/api/dns") {
		t.Error("viewer")
	}
	p := &config.DNSPlan{Providers: []config.DNSProvider{{Name: "h", Kind: "webhook", URL: "https://x.example/a/secret", Token: "the-key"}}}
	a, _ := json.Marshal(viewPlan(p, false))
	b, _ := json.Marshal(viewPlan(p, true))
	if strings.Contains(string(a), "secret") || !strings.Contains(string(a), "https://x.example") || !strings.Contains(string(b), "secret") || strings.Contains(string(b), "the-key") {
		t.Errorf("%s %s", a, b)
	}
}

// A signed message of another server, over HTTP.
func TestDNSHook(t *testing.T) {
	ts, c, m, cf := dnsPanel(t)
	post := func(body, sig string) int {
		r, _ := http.NewRequest("POST", ts.URL+"/hook/dns", bytes.NewReader([]byte(body)))
		r.Header.Set(dnsfo.SignHeader, sig)
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if post("{}", "") != 404 {
		t.Error("there is an answer although no server may ask")
	}
	key := strings.Repeat("q", 40)
	p := config.DNSPlan{Providers: []config.DNSProvider{{Name: "cf", Kind: "cloudflare", Token: "good-token-123"}}, Askers: []config.DNSAsker{{Name: "iran", Secret: key}},
		Records: []config.DNSRecord{{Name: "t.example.com", Zone: "example.com", Provider: "cf", Asker: "iran", Targets: []config.DNSTarget{{IP: "127.0.0.1"}, {IP: "127.0.0.2"}}}}}
	if err := m.SetDNSPlan(planRev(nil), p); err != nil {
		t.Fatal(err)
	}
	msg := func(ip string, at time.Time) (string, string) {
		b, _ := json.Marshal(dnsfo.Order{Event: "dns", ID: "1", At: at.UnixMilli(), Name: "t.example.com", Zone: "example.com", Type: "A", Addresses: []dnsfo.Addr{{IP: ip}}})
		return string(b), notify.Sign(b, key)
	}
	now := time.Now()
	good, sig := msg("127.0.0.2", now)
	if post(good, sig) != 200 || cf.at() != "127.0.0.2" {
		t.Error("the message was not obeyed", cf.at())
	}
	if post(good, sig) != 502 {
		t.Error("the same message worked twice")
	}
	if b, s := msg("192.0.2.66", now.Add(time.Second)); post(b, s) != 502 || cf.at() != "127.0.0.2" {
		t.Error("an address that is no target", cf.at())
	}
	if b, s := msg("127.0.0.1", now.Add(-time.Hour)); post(b, s) != 403 {
		t.Error("an old message")
	}
	if v, _ := getDNS(t, c, ts.URL); len(v.History) != 1 || v.History[0].Why != "asked by iran" {
		t.Errorf("%+v", v.History)
	}
	for range 5 {
		if post(good, "sha256=00") != 403 {
			t.Error("a bad signature")
		}
	}
	if post(good, sig) != 429 {
		t.Error("guessing is not stopped")
	}
}

// Two panels: the message of one goes to the other, whose certificate is pinned.
func TestDNSBetweenPanels(t *testing.T) {
	_, _, far, cf := dnsPanel(t)
	s := &Server{M: far, Logs: NewRing(10), Cfg: config.Panel{User: "admin"}}
	tls := httptest.NewTLSServer(s.Handler())
	defer tls.Close()
	key := strings.Repeat("q", 40)
	if err := far.SetDNSPlan(planRev(nil), config.DNSPlan{Providers: []config.DNSProvider{{Name: "cf", Kind: "cloudflare", Token: "good-token-123"}}, Askers: []config.DNSAsker{{Name: "iran", Secret: key}},
		Records: []config.DNSRecord{{Name: "t.example.com", Zone: "example.com", Provider: "cf", Asker: "iran", Targets: []config.DNSTarget{{IP: "127.0.0.1"}}}}}); err != nil {
		t.Fatal(err)
	}
	ts, c, m := setup(t)
	defer ts.Close()
	postJSON(c, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"})
	q := map[string]any{"name": "peer", "kind": "webhook", "url": tls.URL + "/hook/dns", "token": key}
	code, b := postJSON(c, ts.URL+"/api/dns/test", q)
	var a struct{ Pin string }
	x, _ := json.Marshal(b)
	json.Unmarshal(x, &a)
	if code != 400 || len(a.Pin) != 64 {
		t.Fatalf("%d %s", code, x)
	}
	q["pin"] = strings.Repeat("0", 64)
	if code, _ = postJSON(c, ts.URL+"/api/dns/test", q); code != 400 {
		t.Error("another certificate was accepted")
	}
	q["pin"] = a.Pin
	if code, b = postJSON(c, ts.URL+"/api/dns/test", q); code != 200 {
		t.Errorf("%d %v", code, b)
	}
	err := m.SetDNSPlan(planRev(nil), config.DNSPlan{Providers: []config.DNSProvider{{Name: "peer", Kind: "webhook", URL: tls.URL + "/hook/dns", Token: key, Pin: a.Pin}},
		Records: []config.DNSRecord{{Name: "t.example.com", Zone: "example.com", Provider: "peer", Check: config.DNSCheck{Port: tls.Listener.Addr().(*net.TCPAddr).Port}, Targets: []config.DNSTarget{{IP: "127.0.0.1"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	m.dnsMu.Lock()
	m.useDNS()
	m.dnsMu.Unlock()
	defer m.dns.Use(context.Background(), nil)
	for range 300 {
		if cf.at() == "127.0.0.1" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("the record was not changed", m.DNSStatus())
}
