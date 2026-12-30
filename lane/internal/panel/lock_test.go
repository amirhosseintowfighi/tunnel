package panel

import (
	"fmt"
	"testing"
	"time"

	"lane/internal/config"
)

func TestLocksAreBounded(t *testing.T) {
	s := &Server{locks: map[string]*lock{}}
	for range 5 {
		s.failed("9.9.9.9")
	}
	for i := range maxLocks + 500 {
		s.failed(fmt.Sprintf("10.%d.%d.%d", i>>16, i>>8&255, i&255))
	}
	if len(s.locks) > maxLocks {
		t.Fatalf("%d entries", len(s.locks))
	}
	if s.locked("9.9.9.9") <= 0 {
		t.Fatal("a flood of addresses opened a lock")
	}
	// all quiet for more than a day: forgotten at once
	for _, l := range s.locks {
		l.last, l.until = l.last.Add(-25*time.Hour), time.Time{}
	}
	if s.failed("1.1.1.1"); len(s.locks) != 1 {
		t.Fatalf("%d entries left", len(s.locks))
	}
}

func TestLockKey(t *testing.T) {
	for a, want := range map[string]string{"1.2.3.4": "1.2.3.4", "::ffff:1.2.3.4": "1.2.3.4",
		"2001:db8:1:2:3::4": "2001:db8:1:2::/64", "fe80::1%eth0": "fe80::/64", "junk": "junk"} {
		if k := lockKey(a); k != want {
			t.Errorf("%s: %s", a, k)
		}
	}
}

func TestWebhookAddress(t *testing.T) {
	ts, c, m := setup(t)
	defer ts.Close()
	postJSON(c, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"})
	set := func(u string) int {
		code, _ := postJSON(c, ts.URL+"/api/settings/webhook", map[string]string{"url": u, "secret": "0123456789abcdef"})
		return code
	}
	for u, want := range map[string]int{"https://example.com/h": 200, "http://127.0.0.1:9/h": 200, "http://example.com/h": 400, "file:///etc/passwd": 400, "https://u:p@example.com/": 400} {
		if code := set(u); code != want {
			t.Errorf("%s: %d", u, code)
		}
	}
	// one that an earlier version accepted can be saved again, but not a new one
	if err := m.Update(func(c *config.Client) error { c.Panel.Webhook.URL = "http://old.example/h"; return nil }); err != nil {
		t.Fatal(err)
	}
	if a, b := set("http://old.example/h"), set("http://new.example/h"); a != 200 || b != 400 {
		t.Errorf("%d %d", a, b)
	}
}
