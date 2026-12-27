//go:build linux

package panel

import (
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/websocket"

	"lane/internal/webterm"
)

// admin2FA turns two-step sign-in on for the admin and returns its secret.
func admin2FA(t *testing.T, c *http.Client, base string) string {
	_, st := postJSON(c, base+"/api/me/2fa/start", nil)
	sec := st["secret"].(string)
	if code, r := postJSON(c, base+"/api/me/2fa/enable", map[string]string{"secret": sec, "code": totpAt(sec, time.Now())}); code != 200 {
		t.Fatalf("2fa: %d %v", code, r)
	}
	return sec
}

func dialTerm(c *http.Client, base, origin, ticket string) (*websocket.Conn, error) {
	u, _ := url.Parse(base)
	cfg, _ := websocket.NewConfig("ws://"+u.Host+"/api/term?ticket="+ticket, origin)
	var cookie []string
	for _, ck := range c.Jar.Cookies(u) {
		cookie = append(cookie, ck.Name+"="+ck.Value)
	}
	cfg.Header = http.Header{"Cookie": {strings.Join(cookie, "; ")}}
	return websocket.DialConfig(cfg)
}

func TestWebTerminal(t *testing.T) {
	t.Setenv("INVOCATION_ID", "") // GitHub's runner is a service itself; the way out of a unit is tested in test/install.sh
	webterm.Shell = "/bin/sh"
	t.Setenv("FASTLANE_TEST_SECRET", "must-not-be-seen")
	ts, c, m := setup(t)
	defer ts.Close()
	postJSON(c, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"})
	ticket := func(pass, code string) (int, string) {
		n, r := postJSON(c, ts.URL+"/api/terminal/ticket", map[string]string{"pass": pass, "code": code})
		tk, _ := r["ticket"].(string)
		return n, tk
	}

	// off by default, and the panel cannot turn it on
	if n, _ := ticket("correct horse", ""); n != 403 {
		t.Fatalf("ticket while off: %d", n)
	}
	if n, _ := postJSON(c, ts.URL+"/api/terminal", map[string]bool{"on": true}); n != 403 || m.Client().Panel != nil && m.Client().Panel.Terminal {
		t.Fatalf("turned on over the API: %d", n)
	}
	if _, err := dialTerm(c, ts.URL, ts.URL, ""); err == nil {
		t.Fatal("opened while off")
	}

	// on: still needs two-step sign-in, the password and a code
	if err := AllowTerminal(m.path, time.Hour); err != nil {
		t.Fatal(err)
	}
	if n, _ := ticket("correct horse", ""); n != 403 {
		t.Fatalf("ticket without two-step sign-in: %d", n)
	}
	sec := admin2FA(t, c, ts.URL)
	code := totpAt(sec, time.Now())
	if n, _ := ticket("wrong", code); n != 403 {
		t.Fatalf("wrong password: %d", n)
	}
	if n, _ := ticket("correct horse", ""); n != 403 {
		t.Fatalf("no code: %d", n)
	}
	n, tk := ticket("correct horse", code)
	if n != 200 || tk == "" {
		t.Fatalf("ticket: %d", n)
	}
	if n, _ := ticket("correct horse", code); n != 403 {
		t.Fatalf("a code worked twice: %d", n)
	}
	if _, err := dialTerm(c, ts.URL, ts.URL, ""); err == nil {
		t.Fatal("opened without a ticket")
	}
	if _, err := dialTerm(c, ts.URL, "http://evil.example", tk); err == nil {
		t.Fatal("cross-origin websocket was accepted")
	}
	ws, err := dialTerm(c, ts.URL, ts.URL, tk)
	if err != nil {
		t.Fatalf("ws dial: %v", err)
	}
	defer ws.Close()
	if _, err := dialTerm(c, ts.URL, ts.URL, tk); err == nil {
		t.Fatal("a ticket worked twice")
	}

	websocket.Message.Send(ws, []byte(`{"d":"echo marker$((70+7)) [$FASTLANE_TEST_SECRET]\n"}`))
	seen := ""
	read := func(until string) bool {
		for end := time.Now().Add(8 * time.Second); time.Now().Before(end); {
			ws.SetReadDeadline(end)
			var buf []byte
			if err := websocket.Message.Receive(ws, &buf); err != nil {
				return until == ""
			}
			if seen += string(buf); until != "" && strings.Contains(seen, until) {
				return true
			}
		}
		return false
	}
	if !read("marker77 []") {
		t.Fatalf("no output, or the shell got the service's environment:\n%s", seen)
	}
	// turning it off ends the session
	if n, _ := postJSON(c, ts.URL+"/api/terminal", map[string]bool{"on": false}); n != 200 {
		t.Fatal("turn off")
	}
	if !read("") {
		t.Fatal("the terminal stayed open")
	}
	time.Sleep(500 * time.Millisecond)
	res, _ := c.Get(ts.URL + "/api/audit")
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	for _, w := range []string{"opened", "closed after", "refused", "turned off"} {
		if !strings.Contains(string(b), w) {
			t.Errorf("the audit log does not say %q", w)
		}
	}
}

func TestTerminalPermissionEnds(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	AllowTerminal(p, time.Nanosecond)
	time.Sleep(1100 * time.Millisecond)
	if on, _ := TerminalAllowed(p); on {
		t.Fatal("still on")
	}
	os.WriteFile(terminalFlag(p), []byte("yes"), 0o600)
	if on, _ := TerminalAllowed(p); on {
		t.Fatal("a damaged file turns it on")
	}
}
