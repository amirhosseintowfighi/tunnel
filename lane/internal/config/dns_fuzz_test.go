package config

import (
	"encoding/json"
	"testing"
)

// A plan that passes the check passes it again after a save, and nothing that the
// panel is sent makes it crash.
func FuzzDNSPlan(f *testing.F) {
	f.Add([]byte(`{"providers":[{"name":"cf","kind":"cloudflare","token":"0123456789012345678901234567890123456789"}],"records":[{"name":"t.example.com","zone":"example.com","provider":"cf","targets":[{"ip":"192.0.2.1"},{"ip":"2001:db8::1","weight":3}],"check":{"kind":"https","path":"/x"},"failback":"auto"}]}`))
	f.Add([]byte(`{"providers":[{"name":"h","kind":"webhook","url":"https://192.0.2.1:1/x","token":"0123456789012345678901234567890123456789"}],"askers":[{"name":"a","secret":"0123456789012345678901234567890123456789"}]}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		var p DNSPlan
		if json.Unmarshal(b, &p) != nil || p.Check() != nil {
			return
		}
		out, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		var q DNSPlan
		if err := json.Unmarshal(out, &q); err != nil {
			t.Fatal(err)
		}
		if err := q.Check(); err != nil {
			t.Fatalf("accepted once, refused after a save: %v\n%s", err, out)
		}
	})
}
