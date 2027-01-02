package dnsfo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"lane/internal/config"
)

const token = "tok-0123456789abcdef-secret"

// account is a small copy of the API of Cloudflare (base /cf) and of ArvanCloud
// (base /ar), with the same records behind both.
type account struct {
	sync.Mutex
	recs   map[string]map[string]any // id -> record as the API shows it
	n      int
	calls  []string
	writes int
	fail   func(w http.ResponseWriter, r *http.Request) bool // answers instead
}

func (a *account) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.Lock()
	defer a.Unlock()
	a.calls = append(a.calls, r.Method+" "+r.URL.Path)
	if a.fail != nil && a.fail(w, r) {
		return
	}
	cf := strings.HasPrefix(r.URL.Path, "/cf")
	out := func(code int, v any) {
		w.WriteHeader(code)
		if cf {
			json.NewEncoder(w).Encode(map[string]any{"success": code < 300, "errors": []any{}, "result": v})
		} else {
			json.NewEncoder(w).Encode(map[string]any{"data": v, "message": "ok"})
		}
	}
	bad := func(code, n int, msg string) {
		w.WriteHeader(code)
		if cf {
			json.NewEncoder(w).Encode(map[string]any{"success": false, "errors": []any{map[string]any{"code": n, "message": msg}}, "result": nil})
		} else {
			json.NewEncoder(w).Encode(map[string]any{"message": msg, "status": false})
		}
	}
	want := map[bool]string{true: "Bearer " + token, false: "Apikey " + token}[cf]
	if r.Header.Get("Authorization") != want {
		bad(403, 9109, "Invalid access token")
		return
	}
	p := strings.Split(strings.Trim(r.URL.Path, "/"), "/")[1:]
	if cf && len(p) == 1 && p[0] == "zones" {
		l := []any{}
		if r.URL.Query().Get("name") == "example.com" {
			l = append(l, map[string]any{"id": "z1"})
		}
		out(200, l)
		return
	}
	if len(p) < 3 || cf && p[1] != "z1" || !cf && p[1] != "example.com" {
		bad(404, 7003, "no such zone")
		return
	}
	var in map[string]any
	if b, _ := io.ReadAll(r.Body); len(b) > 0 {
		if json.Unmarshal(b, &in) != nil {
			bad(400, 1, "no json")
			return
		}
	}
	id := ""
	if len(p) > 3 {
		if id = p[3]; a.recs[id] == nil {
			bad(404, 81044, "Record does not exist.")
			return
		}
	}
	if r.Method != "GET" {
		a.writes++
	}
	switch r.Method {
	case "GET":
		l := []any{}
		for i := 1; i <= a.n; i++ {
			x := a.recs[fmt.Sprint("r", i)]
			if x == nil || cf && r.URL.Query().Get("type") != "" && (x["type"] != r.URL.Query().Get("type") || x["name"] != r.URL.Query().Get("name")) {
				continue
			}
			l = append(l, x)
		}
		out(200, l)
	case "POST":
		for _, x := range a.recs {
			if cf && x["content"] == in["content"] && x["name"] == in["name"] {
				bad(400, 81058, "An identical record already exists.")
				return
			}
		}
		a.put(in)
		out(201, in)
	case "PATCH", "PUT":
		if r.Method == "PUT" {
			a.recs[id] = map[string]any{"id": id}
		}
		for k, v := range in {
			a.recs[id][k] = v
		}
		out(200, a.recs[id])
	case "DELETE":
		delete(a.recs, id)
		out(200, map[string]any{"id": id})
	}
}

func (a *account) put(r map[string]any) {
	a.n++
	id := fmt.Sprint("r", a.n)
	r["id"] = id
	a.recs[id] = r
}

// holds lists the addresses of a type, sorted.
func (a *account) holds(typ string) string {
	a.Lock()
	defer a.Unlock()
	var l []string
	for _, r := range a.recs {
		if !strings.EqualFold(r["type"].(string), typ) {
			continue
		}
		if c, ok := r["content"].(string); ok {
			l = append(l, c)
		}
		v, _ := r["value"].([]any)
		for _, x := range v {
			l = append(l, x.(map[string]any)["ip"].(string))
		}
	}
	slices.Sort(l)
	return strings.Join(l, " ")
}

func (a *account) set(f func(w http.ResponseWriter, r *http.Request) bool) {
	a.Lock()
	defer a.Unlock()
	a.fail = f
}

func (a *account) count() (calls, writes int) {
	a.Lock()
	defer a.Unlock()
	return len(a.calls), a.writes
}

func answer(code int, head, body string) func(http.ResponseWriter, *http.Request) bool {
	return func(w http.ResponseWriter, _ *http.Request) bool {
		if head != "" {
			w.Header().Set("Retry-After", head)
		}
		w.WriteHeader(code)
		io.WriteString(w, body)
		return true
	}
}

func fakeAccount(t *testing.T) *account {
	a := &account{recs: map[string]map[string]any{}}
	ts := httptest.NewServer(a)
	t.Cleanup(ts.Close)
	cf, ar := CloudflareURL, ArvanURL
	CloudflareURL, ArvanURL = ts.URL+"/cf", ts.URL+"/ar"
	t.Cleanup(func() { CloudflareURL, ArvanURL = cf, ar })
	return a
}

var testClients = Clients{
	Account: func(bool) *http.Client { return &http.Client{Timeout: 300 * time.Millisecond} },
	Hook:    func(string, string) *http.Client { return &http.Client{Timeout: 300 * time.Millisecond} },
}

// bench drives an engine by hand: no goroutines, and a clock of its own.
type bench struct {
	t    *testing.T
	e    *Engine
	plan config.DNSPlan
	down map[string]bool
	at   time.Time
	told []Change
	logs strings.Builder
	path string
}

func newBench(t *testing.T, recs ...config.DNSRecord) *bench {
	b := &bench{t: t, down: map[string]bool{}, at: time.Unix(1_800_000_000, 0), path: filepath.Join(t.TempDir(), "dns.json")}
	b.plan = config.DNSPlan{Records: recs, Providers: []config.DNSProvider{{Name: "cf", Kind: "cloudflare", Token: token},
		{Name: "ar", Kind: "arvancloud", Token: token}, {Name: "me", Kind: "manual"}}}
	return b
}

// open starts the engine, or starts it again as after a restart of the service.
func (b *bench) open() {
	b.t.Helper()
	if err := b.plan.Check(); err != nil {
		b.t.Fatal(err)
	}
	b.e = New(b.path, testClients, func(_ context.Context, ip string, _ config.DNSRecord) bool { return !b.down[ip] },
		func(f string, a ...any) { fmt.Fprintf(&b.logs, f+"\n", a...) }, func(c Change) { b.told = append(b.told, c) })
	b.e.now = func() time.Time { return b.at }
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // the rounds come from step
	b.e.Use(ctx, &b.plan)
	b.e.halt()
}

// step lets time pass, with a round of every record each d.
func (b *bench) step(n int, d time.Duration) {
	for range n {
		b.at = b.at.Add(d)
		for _, it := range b.e.items {
			if it.rec.Asker == "" && !it.rec.Off {
				b.e.round(context.Background(), it)
			}
		}
	}
}

func rec(provider string, targets ...string) config.DNSRecord {
	r := config.DNSRecord{Name: "t.example.com", Zone: "example.com", Provider: provider}
	for _, x := range targets {
		r.Targets = append(r.Targets, config.DNSTarget{IP: x})
	}
	return r
}
