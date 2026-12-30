package panel

import (
	"errors"
	"net/http"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"lane/internal/config"
)

// Many logins at the same moment get no more guesses than one by one.
func TestGuessesAtOnce(t *testing.T) {
	s := &Server{locks: map[string]*lock{}}
	var tried atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			s.guess(t.Context(), "10.0.0.1", func() error { tried.Add(1); time.Sleep(time.Millisecond); return errors.New("wrong") })
		})
	}
	wg.Wait()
	if n := int(tried.Load()); n < 5 || n >= 5+cap(hashing) {
		t.Fatalf("%d passwords were tried", n)
	}
	if err := s.guess(t.Context(), "10.0.0.2", func() error { return nil }); err != nil {
		t.Fatal("another address: ", err)
	}
	// a missing second factor is not a failure
	for range 10 {
		if err := s.guess(t.Context(), "10.0.0.3", func() error { return errNeedCode }); err != errNeedCode {
			t.Fatal(err)
		}
	}
}

// While passwords are checked, the rest of the panel goes on; too many at once are turned away.
func TestLoginFlood(t *testing.T) {
	ts, c, _ := setup(t)
	defer ts.Close()
	postJSON(c, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"})
	defer func(d time.Duration) { hashWait = d }(hashWait)
	hashWait = 100 * time.Millisecond
	for range cap(hashing) {
		hashing <- struct{}{}
	}
	free := sync.OnceFunc(func() {
		for range cap(hashing) {
			<-hashing
		}
	})
	defer free()
	if code, _ := postJSON(&http.Client{}, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"}); code != 503 {
		t.Fatal(code)
	}
	if r := do(c, "GET", ts.URL+"/api/me", nil, false); r.StatusCode != 200 {
		t.Fatal("somebody signed in must not wait for logins: ", r.StatusCode)
	}
	free()
	if code, _ := postJSON(&http.Client{}, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"}); code != 200 {
		t.Fatal(code)
	}
}

// An open session is not a way to find out the password.
func TestConfirmIsLimited(t *testing.T) {
	for _, x := range []struct{ path, field string }{{"/api/me/password", "old"}, {"/api/settings/password", "old"}, {"/api/me/2fa/disable", "pass"}} {
		ts, c, _ := setup(t)
		postJSON(c, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"})
		for range 5 {
			if code, _ := postJSON(c, ts.URL+x.path, map[string]string{x.field: "guess", "new": "another one"}); code != 400 {
				t.Fatal(x.path, code)
			}
		}
		if code, _ := postJSON(c, ts.URL+x.path, map[string]string{x.field: "correct horse", "new": "another one"}); code != 429 {
			t.Errorf("%s: %d after 5 wrong guesses", x.path, code)
		}
		ts.Close()
	}
}

// Restoring a backup keeps the config it replaces.
func TestRestoreKeepsTheOldConfig(t *testing.T) {
	ts, c, m := setup(t)
	defer ts.Close()
	postJSON(c, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"})
	if err := m.Update(func(c *config.Client) error { c.Strategy = "ordered"; return nil }); err != nil {
		t.Skip("cannot mark the config: ", err)
	}
	if _, err := config.Load(m.path + ".bak"); err == nil {
		t.Fatal("there is a copy already")
	}
	if code, _ := postJSON(c, ts.URL+"/api/backup/restore", map[string]string{"role": "nonsense"}); code != 400 {
		t.Fatal(code)
	}
	if l, _ := filepath.Glob(m.path + ".bak*"); len(l) > 0 {
		t.Fatal("a refused backup left a copy: ", l)
	}
	f := m.File()
	if err := saveRestored(m, &f); err != nil {
		t.Fatal(err)
	}
	old, err := config.Load(m.path + ".bak")
	if err != nil || old.Client.Strategy != "ordered" {
		t.Fatal(err)
	}
}
