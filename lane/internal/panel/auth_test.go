package panel

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"testing"
	"time"
)

func TestTOTPMatchesRFC6238(t *testing.T) {
	// RFC 6238 appendix B, SHA-1 key "12345678901234567890", last 6 digits
	sec := b32.EncodeToString([]byte("12345678901234567890"))
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 1234567890: "005924", 2000000000: "279037"} {
		if got := totpAt(sec, time.Unix(at, 0)); got != want {
			t.Errorf("T=%d: %s, want %s", at, got, want)
		}
	}
	if !totpCheck(sec, "287082", time.Unix(59+30, 0)) || totpCheck(sec, "287082", time.Unix(59+95, 0)) {
		t.Error("window of one step either side")
	}
}

func TestLockoutDoubles(t *testing.T) {
	s := &Server{locks: map[string]*lock{}}
	for range 5 {
		s.failed("1.2.3.4")
	}
	if d := s.locked("1.2.3.4"); d < 14*time.Minute || d > 15*time.Minute {
		t.Fatalf("first lock %v", d)
	}
	s.locks["1.2.3.4"].until = time.Now()
	for range 5 {
		s.failed("1.2.3.4")
	}
	if d := s.locked("1.2.3.4"); d < 29*time.Minute {
		t.Fatalf("second lock %v, want 30m", d)
	}
}

func postJSON(c *http.Client, url string, body any) (int, map[string]any) {
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(b))
	req.Header.Set("X-FastLane", "1")
	r, err := c.Do(req)
	if err != nil {
		panic(err)
	}
	defer r.Body.Close()
	out := map[string]any{}
	raw, _ := io.ReadAll(r.Body)
	json.Unmarshal(raw, &out)
	return r.StatusCode, out
}

func TestTwoStepViewerAndAudit(t *testing.T) {
	ts, c, _ := setup(t)
	defer ts.Close()
	if code, _ := postJSON(c, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"}); code != 200 {
		t.Fatal("login")
	}
	_, st := postJSON(c, ts.URL+"/api/me/2fa/start", nil)
	sec := st["secret"].(string)
	if code, _ := postJSON(c, ts.URL+"/api/me/2fa/enable", map[string]string{"secret": sec, "code": "000000"}); code != 400 {
		t.Fatal("wrong code accepted")
	}
	code, en := postJSON(c, ts.URL+"/api/me/2fa/enable", map[string]string{"secret": sec, "code": totpAt(sec, time.Now())})
	if code != 200 || len(en["recovery"].([]any)) != 8 {
		t.Fatalf("enable: %d %v", code, en)
	}
	rec := en["recovery"].([]any)[0].(string)
	// a viewer account
	if code, _ := postJSON(c, ts.URL+"/api/users", map[string]string{"name": "watch", "pass": "watching-only", "role": "viewer"}); code != 200 {
		t.Fatal("add viewer")
	}

	jar, _ := cookiejar.New(nil)
	c2 := &http.Client{Jar: jar}
	if code, r := postJSON(c2, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"}); code != 401 || r["need_code"] != true {
		t.Fatalf("no code asked: %d %v", code, r)
	}
	if code, _ := postJSON(c2, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse", "code": rec}); code != 200 {
		t.Fatal("recovery code refused")
	}
	jar3, _ := cookiejar.New(nil)
	c3 := &http.Client{Jar: jar3}
	if code, _ := postJSON(c3, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse", "code": rec}); code != 401 {
		t.Fatal("recovery code worked twice")
	}
	jar4, _ := cookiejar.New(nil)
	v := &http.Client{Jar: jar4}
	if code, _ := postJSON(v, ts.URL+"/api/login", map[string]string{"user": "watch", "pass": "watching-only"}); code != 200 {
		t.Fatal("viewer login")
	}
	if r, _ := v.Get(ts.URL + "/api/overview"); r.StatusCode != 200 {
		t.Fatalf("viewer cannot read: %d", r.StatusCode)
	}
	if code, _ := postJSON(v, ts.URL+"/api/forwards", map[string]any{"exit": "x", "ports": "9000"}); code != 403 {
		t.Fatalf("viewer could change: %d", code)
	}
	if r, _ := v.Get(ts.URL + "/api/backup"); r.StatusCode != 403 {
		t.Fatalf("viewer could download the backup: %d", r.StatusCode)
	}
	r, _ := c.Get(ts.URL + "/api/audit")
	var log []AuditEntry
	json.NewDecoder(r.Body).Decode(&log)
	r.Body.Close()
	found := false
	for _, e := range log {
		if e.Who == "admin" && e.Action == "POST /api/users" && e.Status == 200 {
			found = true
		}
	}
	if !found {
		t.Fatalf("audit log lacks the new account: %+v", log)
	}
}
