package dnsfo

import (
	"context"
	"encoding/json"
	"fmt"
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
)

const (
	a1, a2, a3 = "198.51.100.1", "198.51.100.2", "198.51.100.3"
	x1, x2     = "2001:db8::1", "2001:db8::2"
)

func eq(t *testing.T, got, want any, what string) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%s: %v, want %v", what, got, want)
	}
}

// The life of a record at each account: first value, an outage, no way back by
// itself, the way back when the second one fails, and nothing when all are down.
func TestFailover(t *testing.T) {
	for _, p := range []string{"cf", "ar"} {
		t.Run(p, func(t *testing.T) {
			acc := fakeAccount(t)
			b := newBench(t, rec(p, a1, a2))
			b.open()
			b.step(1, 30*time.Second)
			eq(t, acc.holds("A"), a1, "first")
			_, w := acc.count()
			b.step(20, 30*time.Second)
			if _, n := acc.count(); n != w {
				t.Errorf("%d writes although nothing changed", n-w)
			}
			b.down[a1] = true
			b.step(2, 30*time.Second)
			eq(t, acc.holds("A"), a1, "after two lost checks")
			b.step(1, 30*time.Second)
			eq(t, acc.holds("A"), a2, "after three")
			b.down[a1] = false
			b.step(40, 30*time.Second)
			eq(t, acc.holds("A"), a2, "the first one is back: no second cut")
			b.down[a2] = true
			b.step(3, 30*time.Second)
			eq(t, acc.holds("A"), a1, "the second one fails")
			b.down[a1] = true
			b.step(5, 30*time.Second)
			eq(t, acc.holds("A"), a1, "all down")
			s := b.e.Status()[0]
			if !strings.Contains(s.LastError, "every target is down") || len(s.Down) != 2 || s.Changes != 3 {
				t.Errorf("%+v", s)
			}
			eq(t, len(b.told), 3, "messages")
		})
	}
}

func TestFailback(t *testing.T) {
	acc := fakeAccount(t)
	r := rec("cf", a1, a2, a3)
	r.Failback, r.After = "auto", 10
	b := newBench(t, r)
	b.open()
	b.step(1, 30*time.Second)
	b.down[a1], b.down[a2] = true, true
	b.step(3, 30*time.Second)
	eq(t, acc.holds("A"), a3, "two down")
	b.down[a1], b.down[a2] = false, false
	b.step(18, 30*time.Second)
	eq(t, acc.holds("A"), a3, "nine minutes")
	// one that comes and goes starts from the beginning
	b.down[a1] = true
	b.step(3, 30*time.Second)
	b.down[a1] = false
	b.step(4, 30*time.Second)
	eq(t, acc.holds("A"), a2, "the first one failed again, the second one was well for ten minutes")
	b.step(25, 30*time.Second)
	eq(t, acc.holds("A"), a1, "ten minutes of health")
	eq(t, b.e.History()[0].Why, "moved back", "history")
}

// One lost check in three does not move a record.
func TestFlapping(t *testing.T) {
	acc := fakeAccount(t)
	b := newBench(t, rec("cf", a1, a2))
	b.open()
	b.step(1, 30*time.Second)
	for i := range 60 {
		b.down[a1] = i%3 != 0
		b.step(1, 30*time.Second)
	}
	eq(t, acc.holds("A"), a1, "flapping")
}

func TestByHand(t *testing.T) {
	acc := fakeAccount(t)
	r := rec("cf", a1, a2)
	r.Failback = "auto"
	b := newBench(t, r)
	b.open()
	b.step(1, 30*time.Second)
	if err := b.e.Move(r.Key()+"cf", "A", a2); err == nil {
		t.Error("moved a record that is not there")
	}
	k := b.plan.Records[0].Key()
	if b.e.Move(k, "A", a3) == nil || b.e.Move(k, "AAAA", a2) == nil {
		t.Error("moved to something that is no target")
	}
	if err := b.e.Move(k, "A", a2); err != nil {
		t.Fatal(err)
	}
	b.step(60, 30*time.Second)
	eq(t, acc.holds("A"), a2, "chosen by hand, in spite of the automatic way back")
	b.open()
	b.step(5, 30*time.Second)
	eq(t, acc.holds("A"), a2, "also after a restart")
	b.down[a2] = true
	b.step(3, 30*time.Second)
	eq(t, acc.holds("A"), a1, "but not when it fails")
	if b.e.Move(k, "A", a2) == nil {
		t.Error("moved to a target that is down")
	}
	b.down[a2] = false
	b.step(30, 30*time.Second)
	eq(t, acc.holds("A"), a1, "the choice is over")
}

// Each type follows its own targets, and the spelling of an address is no change.
func TestAAAA(t *testing.T) {
	for _, p := range []string{"cf", "ar"} {
		t.Run(p, func(t *testing.T) {
			acc := fakeAccount(t)
			b := newBench(t, rec(p, a1, "2001:DB8:0::1", a2, x2))
			b.open()
			b.step(1, 30*time.Second)
			eq(t, acc.holds("A")+" "+acc.holds("AAAA"), a1+" "+x1, "first")
			b.down[x1] = true
			b.step(3, 30*time.Second)
			eq(t, acc.holds("A")+" "+acc.holds("AAAA"), a1+" "+x2, "only IPv6 moved")
			b.down[x2], b.down[a1] = true, true
			b.step(3, 30*time.Second)
			eq(t, acc.holds("A")+" "+acc.holds("AAAA"), a2+" "+x2, "no IPv6 left: it stays, and IPv4 goes on")
			s := b.e.Status()
			if len(s) != 2 || s[0].LastError != "" || s[1].LastError == "" || s[1].Type != "AAAA" {
				t.Errorf("%+v", s)
			}
		})
	}
}

// Several names, accounts and zones at once; one that fails holds nobody up.
func TestManyRecords(t *testing.T) {
	acc := fakeAccount(t)
	r2 := rec("ar", a2, a1)
	r2.Name = "example.com"
	r3 := rec("cf", a3)
	r3.Name, r3.Zone = "t.other.org", "other.org"
	off := rec("me", a1)
	off.Name, off.Off = "off.example.com", true
	b := newBench(t, rec("cf", a1, a2), r2, r3, off)
	b.open()
	b.step(1, 30*time.Second)
	eq(t, acc.holds("A"), a1+" "+a2, "both")
	s := b.e.Status()
	if len(s) != 4 || s[0].LastError+s[1].LastError != "" || !strings.Contains(s[2].LastError, "does not see the zone other.org") || s[3].Enabled {
		t.Errorf("%+v", s)
	}
	b.down[a1] = true
	b.step(3, 30*time.Second)
	eq(t, acc.holds("A"), a2+" "+a2, "after the outage")
}

func TestSpread(t *testing.T) {
	for _, p := range []string{"cf", "ar"} {
		t.Run(p, func(t *testing.T) {
			acc := fakeAccount(t)
			r := rec(p, a1, a2, a3)
			r.Mode = "spread"
			if p == "ar" {
				r.Targets[0].Weight = 5
			}
			b := newBench(t, r)
			b.open()
			b.step(1, 30*time.Second)
			eq(t, acc.holds("A"), a1+" "+a2+" "+a3, "all")
			b.down[a2] = true
			b.step(3, 30*time.Second)
			eq(t, acc.holds("A"), a1+" "+a3, "without the one that is down")
			b.down[a2] = false
			b.step(5, 30*time.Second)
			eq(t, acc.holds("A"), a1+" "+a2+" "+a3, "with it again")
			if p == "ar" {
				acc.Lock()
				v := acc.recs["r1"]["value"].([]any)[0].(map[string]any)
				m := fmt.Sprint(acc.recs["r1"]["ip_filter_mode"])
				acc.Unlock()
				if v["weight"] != 5.0 || !strings.Contains(m, "weighted") {
					t.Error(v, m)
				}
				b.plan.Records[0].Targets[0].Weight = 7
				b.open()
				b.step(1, 30*time.Second)
				_, w := acc.count()
				b.step(5, 30*time.Second)
				if _, n := acc.count(); n != w || acc.recs["r1"]["value"].([]any)[0].(map[string]any)["weight"] != 7.0 {
					t.Error("another weight", n-w, acc.recs["r1"])
				}
			}
			// a target that leaves the list leaves the record too
			b.plan.Records[0].Targets = b.plan.Records[0].Targets[:2]
			b.open()
			b.step(1, 30*time.Second)
			b.step(1, time.Minute)
			eq(t, acc.holds("A"), a1+" "+a2, "a target less")
		})
	}
}

// What the owner put into the record elsewhere, and what is around it, stays.
func TestForeign(t *testing.T) {
	acc := fakeAccount(t)
	cf := func(name, ip string) {
		acc.put(map[string]any{"type": "A", "name": name, "content": ip, "ttl": 60.0, "proxied": false, "comment": "mine"})
	}
	cf("t.example.com", a1)
	cf("t.example.com", "192.0.2.77")
	cf("www.example.com", "192.0.2.78")
	b := newBench(t, rec("cf", a1, a2))
	b.open()
	b.step(1, 30*time.Second)
	if _, w := acc.count(); w != 0 {
		t.Error("something was written")
	}
	if s := b.e.Status()[0]; !strings.Contains(s.Note, "192.0.2.77") || s.Current != a1 {
		t.Errorf("%+v", s)
	}
	b.down[a1] = true
	b.step(3, 30*time.Second)
	eq(t, acc.holds("A"), "192.0.2.77 192.0.2.78 "+a2, "after the outage")
	if acc.recs["r1"]["comment"] != "mine" {
		t.Error("the comment is gone")
	}
	// somebody points it at another target that works: that is respected
	acc.Lock()
	acc.recs["r1"]["content"] = a1
	acc.Unlock()
	b.down[a1] = false
	b.step(15, 30*time.Second)
	eq(t, acc.holds("A"), "192.0.2.77 192.0.2.78 "+a1, "changed elsewhere")
	eq(t, b.e.History()[0].Why, "changed elsewhere", "history")
}

// Settings of an ArvanCloud record that are not ours survive the change.
func TestArvanKeeps(t *testing.T) {
	acc := fakeAccount(t)
	acc.put(map[string]any{"type": "txt", "name": "t", "value": map[string]any{"text": "x"}, "ttl": 120.0})
	acc.put(map[string]any{"type": "a", "name": "t", "ttl": 180.0, "cloud": true, "upstream_https": "https", "ip_filter_mode": map[string]any{"count": "multi", "order": "rr", "geo_filter": "none"},
		"value": []any{map[string]any{"ip": "192.0.2.9", "port": 8443.0, "weight": 100.0, "country": ""}}})
	r := rec("ar", a1, a2)
	r.Proxied, r.TTL = true, 180
	b := newBench(t, r)
	b.plan.Providers[1].Token = "Apikey " + token // as the panel of ArvanCloud shows it
	b.open()
	b.step(1, 30*time.Second)
	got, _ := json.Marshal(acc.recs["r2"])
	want := `{"cloud":true,"id":"r2","ip_filter_mode":{"count":"multi","geo_filter":"none","order":"rr"},"name":"t","ttl":180,"type":"a","upstream_https":"https","value":[{"ip":"198.51.100.1","port":8443,"weight":1}]}`
	eq(t, string(got), want, "record")
	if acc.recs["r1"]["type"] != "txt" {
		t.Error("another record changed")
	}
}

// Errors of the provider: nothing is lost, it is tried again, ever more rarely,
// and the token is in no text.
func TestProviderTrouble(t *testing.T) {
	slow := func(http.ResponseWriter, *http.Request) bool { time.Sleep(400 * time.Millisecond); return true }
	for _, x := range []struct {
		name  string
		fail  func(http.ResponseWriter, *http.Request) bool
		err   string
		tries int // at most, in half an hour of rounds each 30 s
	}{
		{"error", answer(500, "", `{"success":false,"errors":[{"code":1001,"message":"broken `+token+`"}]}`), "1001 broken ***", 40},
		{"no json", answer(502, "", "<html>bad gateway</html>"), "HTTP 502", 40},
		{"rate", answer(429, "600", `{"message":"slow down"}`), "too many requests", 5},
		{"token", answer(403, "", `{"success":false,"errors":[{"code":9109,"message":"Invalid access token"}]}`), "the token was refused", 8},
		{"timeout", slow, "no answer in time", 40},
	} {
		for _, p := range []string{"cf", "ar"} {
			t.Run(x.name+" "+p, func(t *testing.T) {
				acc := fakeAccount(t)
				b := newBench(t, rec(p, a1, a2))
				b.open()
				b.step(1, 30*time.Second)
				acc.set(x.fail)
				b.down[a1] = true
				n0, _ := acc.count()
				b.step(3+map[bool]int{true: 6, false: 60}[x.name == "timeout"], 30*time.Second)
				n1, _ := acc.count()
				s := b.e.Status()[0]
				if !strings.Contains(s.LastError, x.err) && !(p == "ar" && strings.Contains(s.LastError, "ArvanCloud")) {
					t.Errorf("error %q", s.LastError)
				}
				if s.Current != a1 || len(s.Waiting) != 1 || s.Retry == nil && x.tries < 40 {
					t.Errorf("%+v", s)
				}
				if n := n1 - n0; n < 1 || n > x.tries {
					t.Errorf("%d tries", n)
				}
				eq(t, len(b.told), 2, "messages: the first value and the failure, once")
				acc.set(nil)
				b.step(125, 30*time.Second)
				eq(t, acc.holds("A"), a2, "when it works again")
				if s := b.e.Status()[0]; s.LastError != "" || s.Waiting == nil || len(s.Waiting) != 0 {
					t.Errorf("%+v", s)
				}
				state, _ := os.ReadFile(b.path)
				view, _ := json.Marshal(b.e.Status())
				if all := b.logs.String() + string(state) + string(view) + fmt.Sprint(b.told); strings.Contains(all, token) {
					t.Error("the token is in a text")
				}
			})
		}
	}
}

// A restart during an outage of the provider: what was known is still known.
func TestRestart(t *testing.T) {
	acc := fakeAccount(t)
	b := newBench(t, rec("cf", a1, a2))
	b.open()
	b.step(1, 30*time.Second)
	b.down[a1] = true
	b.step(3, 30*time.Second)
	b.down[a1] = false
	b.step(5, 30*time.Second)
	acc.set(answer(500, "", "{}"))
	b.open()
	s := b.e.Status()[0]
	if s.Current != a2 || len(s.Healthy) != 2 || s.Changes != 2 {
		t.Errorf("forgot: %+v", s)
	}
	// one lost check right after the restart is no outage
	b.down[a2] = true
	b.step(1, 30*time.Second)
	b.down[a2] = false
	acc.set(nil)
	b.step(10, 30*time.Second)
	eq(t, acc.holds("A"), a2, "after the restart")
	if st, err := os.Stat(b.path); err != nil || st.Mode().Perm() != 0o600 {
		t.Error(st, err)
	}
	l, h, err := Peek(b.path)
	if err != nil || len(l) != 1 || l[0].Key != "t.example.com@cf" || l[0].Type != "A" || len(h) != 2 {
		t.Error(l, h, err)
	}
	os.WriteFile(b.path, []byte("{broken"), 0o600)
	b.open()
	b.step(3, 30*time.Second)
	eq(t, acc.holds("A"), a2, "with a broken state file: the record says it")
}

func TestManual(t *testing.T) {
	r := rec("me", a1, a2)
	b := newBench(t, r)
	b.open()
	k := b.plan.Records[0].Key()
	b.step(3, 30*time.Second)
	s := b.e.Status()[0]
	if fmt.Sprint(s.Person) != "["+a1+"]" || s.LastError != "" || len(b.told) != 1 {
		t.Errorf("%+v %v", s, b.told)
	}
	if err := b.e.Done(k, "A"); err != nil {
		t.Fatal(err)
	}
	if b.e.Done(k, "A") == nil {
		t.Error("nothing was waiting")
	}
	b.step(3, 30*time.Second)
	b.down[a1] = true
	b.step(5, 30*time.Second)
	s = b.e.Status()[0]
	if fmt.Sprint(s.Person) != "["+a2+"]" || s.Current != a1 {
		t.Errorf("%+v", s)
	}
	b.down[a1] = false // it is well again before anybody did something
	b.step(5, 30*time.Second)
	if s = b.e.Status()[0]; len(s.Person) != 0 {
		t.Errorf("%+v", s)
	}
}

// The second way: the account cannot be reached, another server with its own
// account gets a signed message. No token is in it.
func TestSecondWay(t *testing.T) {
	acc := fakeAccount(t)
	key := strings.Repeat("k", 40)
	r := rec("cf", a1, a2)
	r.Backup = "peer"

	// the other server: same record, its own account, moves only when asked
	o := newBench(t, rec("cf", a1, a2))
	o.plan.Records[0].Asker = "iran"
	o.plan.Askers = []config.DNSAsker{{Name: "other", Secret: strings.Repeat("o", 40)}, {Name: "iran", Secret: key}}
	o.open()
	o.step(3, 30*time.Second)
	var mu sync.Mutex
	var bodies []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		body, _ := io.ReadAll(q.Body)
		mu.Lock()
		defer mu.Unlock()
		bodies = append(bodies, string(body))
		who, ord, err := Verify(body, q.Header.Get(SignHeader), o.plan.Askers, time.Now())
		if err == nil && ord.Event == "dns" {
			err = o.e.Obey(q.Context(), who, ord)
		}
		if err != nil {
			w.WriteHeader(502)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		}
	}))
	defer ts.Close()

	b := newBench(t, r)
	b.plan.Providers = append(b.plan.Providers, config.DNSProvider{Name: "peer", Kind: "webhook", URL: ts.URL + "/hook/dns?x=hidden", Token: key})
	b.open()
	b.step(1, 30*time.Second)
	if len(bodies) != 0 || len(o.e.History()) != 0 {
		t.Fatal("the second way was used for nothing")
	}
	// the account is out of reach for the first server only
	good := b.e.prov["cf"]
	b.e.prov["cf"] = dead{}
	b.down[a1] = true
	b.step(3, 30*time.Second)
	eq(t, acc.holds("A"), a2, "through the other server")
	s := b.e.Status()[0]
	if s.Current != a2 || s.By != "peer" || !strings.Contains(s.LastError, "blocked") {
		t.Errorf("%+v", s)
	}
	if h := o.e.History(); len(h) != 1 || h[0].Why != "asked by iran" {
		t.Errorf("%+v", h)
	}
	n := len(bodies)
	b.step(20, 30*time.Second)
	if len(bodies) != n || strings.Contains(strings.Join(bodies, ""), token) {
		t.Error(bodies)
	}
	b.e.prov["cf"] = good
	b.step(40, 30*time.Second)
	if s := b.e.Status()[0]; s.LastError != "" || s.Current != a2 {
		t.Errorf("%+v", s)
	}

	// what the other server refuses
	now := time.Now()
	ord := Order{Event: "dns", ID: "1", At: now.UnixMilli() + 1, Name: "t.example.com", Zone: "example.com", Type: "A", Addresses: []Addr{{IP: a1}}}
	for what, f := range map[string]func(*Order) string{
		"another address": func(o *Order) string { o.Addresses = []Addr{{IP: "192.0.2.66"}}; return "iran" },
		"another name":    func(o *Order) string { o.Name = "www.example.com"; return "iran" },
		"another type":    func(o *Order) string { o.Type = "AAAA"; return "iran" },
		"no address":      func(o *Order) string { o.Addresses = nil; return "iran" },
		"another server":  func(*Order) string { return "other" },
		"an old message":  func(o *Order) string { o.At = now.Add(-time.Minute).UnixMilli(); return "iran" },
	} {
		x := ord
		who := f(&x)
		if o.e.Obey(context.Background(), who, x) == nil {
			t.Error("accepted:", what)
		}
	}
	eq(t, acc.holds("A"), a2, "after the refused messages")
	// both ways closed: the error names both, without the address of the webhook
	b.e.prov["cf"] = dead{}
	ts.Close()
	b.down[a1], b.down[a2] = false, true
	b.step(6, 30*time.Second)
	if s := b.e.Status()[0]; !strings.Contains(s.LastError, "blocked") || !strings.Contains(s.LastError, "second way") || strings.Contains(s.LastError, "hidden") {
		t.Errorf("%+v", s)
	}
}

type dead struct{}

func (dead) Read(context.Context, Set) ([]Addr, error) { return nil, fmt.Errorf("blocked") }
func (dead) Write(context.Context, Set, []Addr) error  { return fmt.Errorf("blocked") }
func (dead) Check(context.Context, string) error       { return io.ErrClosedPipe }

// A webhook as the only way: each change once, tries again with the same id.
func TestWebhook(t *testing.T) {
	key := strings.Repeat("k", 40)
	var got []Order
	code := 500
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		body, _ := io.ReadAll(q.Body)
		who, o, err := Verify(body, q.Header.Get(SignHeader), []config.DNSAsker{{Name: "x", Secret: key}}, time.Now())
		if err != nil || who != "x" {
			t.Error(who, err)
		}
		got = append(got, o)
		w.WriteHeader(code)
	}))
	defer ts.Close()
	r := rec("hook", a1, a2)
	r.TTL = 90
	b := newBench(t, r)
	b.plan.Providers = append(b.plan.Providers, config.DNSProvider{Name: "hook", Kind: "webhook", URL: ts.URL, Token: key})
	b.open()
	b.step(1, 30*time.Second)
	b.step(10, 30*time.Second)
	n := len(got)
	if n < 3 || got[0].ID != got[n-1].ID || got[0].Addresses[0].IP != a1 || got[0].TTL != 90 || got[0].Name != "t.example.com" {
		t.Fatalf("%+v", got)
	}
	code = 204
	b.step(40, 30*time.Second)
	eq(t, len(got), n+1, "messages")
	b.down[a1] = true
	b.step(20, 30*time.Second)
	eq(t, len(got), n+2, "messages after an outage")
	if got[n+1].ID == got[0].ID || got[n+1].Addresses[0].IP != a2 {
		t.Errorf("%+v", got[n+1])
	}
}

func TestVerify(t *testing.T) {
	now := time.Now()
	as := []config.DNSAsker{{Name: "a", Secret: "secret-a"}}
	var got string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		body, _ := io.ReadAll(q.Body)
		sig := q.Header.Get(SignHeader)
		check := func(body []byte, sig string, at time.Time) string {
			who, _, err := Verify(body, sig, as, at)
			return fmt.Sprint(who, err != nil)
		}
		got = strings.Join([]string{check(body, sig, now), check(append(body, ' '), sig, now), check(body, "", now), check(body, sig, now.Add(6*time.Minute)), check(body, sig, now.Add(-6*time.Minute))}, " ")
	}))
	defer ts.Close()
	(&hook{ts.URL, "secret-a", http.DefaultClient}).Check(context.Background(), "")
	eq(t, got, "afalse true true true true", "signature, other body, none, old, future")
}

// What goes wrong in the middle of a change is put right by the next try.
func TestHalfDone(t *testing.T) {
	acc := fakeAccount(t)
	r := rec("cf", a1, a2, a3)
	r.Mode = "spread"
	b := newBench(t, r)
	b.open()
	n := 0
	acc.set(func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method == "POST" {
			n++
		}
		return n == 2 && answer(500, "", "{}")(w, r)
	})
	b.step(1, 30*time.Second)
	eq(t, acc.holds("A"), a1, "the second one failed")
	acc.set(nil)
	b.step(3, 30*time.Second)
	eq(t, acc.holds("A"), a1+" "+a2+" "+a3, "all there")
}

func TestProbe(t *testing.T) {
	var host string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host = r.Host
		w.WriteHeader(map[string]int{"/ok": 200, "/moved": 302}[r.URL.Path] + map[bool]int{true: 503}[r.URL.Path == "/"])
	}))
	defer ts.Close()
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(ts.URL, "http://"))
	var p int
	fmt.Sscan(port, &p)
	for _, x := range []struct {
		c    config.DNSCheck
		want bool
	}{
		{config.DNSCheck{Port: p}, true}, {config.DNSCheck{Port: 1}, false},
		{config.DNSCheck{Kind: "http", Port: p, Path: "/ok"}, true}, {config.DNSCheck{Kind: "http", Port: p, Path: "/moved"}, true},
		{config.DNSCheck{Kind: "http", Port: p}, false}, {config.DNSCheck{Kind: "http", Port: p, Status: 503}, true},
		{config.DNSCheck{Kind: "http", Port: p, Path: "/ok", Status: 204}, false},
		{config.DNSCheck{Kind: "https", Port: p, Path: "/ok"}, false}, {config.DNSCheck{Kind: "tunnel"}, false},
	} {
		x.c.Timeout = 2
		if got := Probe(context.Background(), "127.0.0.1", config.DNSRecord{Name: "t.example.com", Check: x.c}); got != x.want {
			t.Errorf("%+v: %v", x.c, got)
		}
	}
	eq(t, host, "t.example.com:"+port, "host")
	if os.Geteuid() == 0 {
		if c, err := net.ListenPacket("ip4:icmp", "127.0.0.1"); err == nil {
			c.Close()
			if !Echo(context.Background(), "127.0.0.1") {
				t.Error("this machine does not answer its own ping")
			}
		}
	}
	// an https server whose certificate nobody vouches for is not healthy
	tls := httptest.NewTLSServer(http.NotFoundHandler())
	defer tls.Close()
	_, port, _ = net.SplitHostPort(strings.TrimPrefix(tls.URL, "https://"))
	fmt.Sscan(port, &p)
	if Probe(context.Background(), "127.0.0.1", config.DNSRecord{Name: "t.example.com", Check: config.DNSCheck{Kind: "https", Port: p, Status: 404}}) {
		t.Error("a certificate for nobody was accepted")
	}
}

// The real loop, with goroutines: a plan is exchanged while it runs.
func TestLive(t *testing.T) {
	acc := fakeAccount(t)
	b := newBench(t, rec("cf", a1, a2))
	var mu sync.Mutex
	down := ""
	e := New(b.path, testClients, func(_ context.Context, ip string, _ config.DNSRecord) bool {
		mu.Lock()
		defer mu.Unlock()
		return ip != down
	}, t.Logf, nil)
	wait := func(want string) {
		t.Helper()
		for range 300 {
			if acc.holds("A") == want {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("%q, want %q", acc.holds("A"), want)
	}
	e.Use(context.Background(), &b.plan)
	wait(a1)
	for range 300 {
		if e.Status()[0].Current == a1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	p2 := b.plan
	p2.Records = []config.DNSRecord{rec("cf", a1, a2)}
	p2.Records[0].TTL = 300
	e.Use(context.Background(), &p2)
	if err := e.Move("t.example.com@cf", "A", a2); err != nil {
		t.Fatal(err)
	}
	e.Status()
	e.Use(context.Background(), nil)
	if len(e.Status()) != 0 {
		t.Error("something is left")
	}
}

// A change that helps users now does not wait for the TTL; one that only makes it
// nicer does.
func TestPace(t *testing.T) {
	acc := fakeAccount(t)
	r := rec("cf", a1, a2)
	r.Mode, r.TTL, r.Check.Bad, r.Check.Good = "spread", 600, 1, 1
	b := newBench(t, r)
	b.open()
	b.step(1, 10*time.Second)
	b.down[a2] = true
	b.step(1, 10*time.Second)
	eq(t, acc.holds("A"), a1, "the dead one leaves at once")
	b.down[a2] = false
	b.step(5, 10*time.Second)
	eq(t, acc.holds("A"), a1, "and comes back later")
	b.step(1, 10*time.Second)
	eq(t, acc.holds("A"), a1+" "+a2, "after a minute")
}
