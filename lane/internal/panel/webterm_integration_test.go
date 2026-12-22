//go:build linux

package panel

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/websocket"

	"lane/internal/webterm"
)

func TestWebTerminalGatedAndWorks(t *testing.T) {
	webterm.Shell = "/bin/sh"
	ts, c, _ := setup(t)
	defer ts.Close()

	if r := do(c, "POST", ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"}, true); r.StatusCode != 200 {
		t.Fatalf("login: %d", r.StatusCode)
	}

	// terminal is off by default: the endpoint must refuse
	if r := do(c, "GET", ts.URL+"/api/term", nil, false); r.StatusCode != 403 {
		t.Fatalf("term while disabled: want 403, got %d", r.StatusCode)
	}

	// turn it on
	if r := do(c, "POST", ts.URL+"/api/terminal", map[string]bool{"on": true}, true); r.StatusCode != 200 {
		t.Fatalf("enable terminal: %d", r.StatusCode)
	}

	// build a websocket config carrying the session cookie and a same-origin header
	u, _ := url.Parse(ts.URL)
	wsURL := "ws://" + u.Host + "/api/term"
	cfg, err := websocket.NewConfig(wsURL, ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	var cookie []string
	for _, ck := range c.Jar.Cookies(u) {
		cookie = append(cookie, ck.Name+"="+ck.Value)
	}
	cfg.Header = http.Header{"Cookie": {strings.Join(cookie, "; ")}}
	ws, err := websocket.DialConfig(cfg)
	if err != nil {
		t.Fatalf("ws dial: %v", err)
	}
	defer ws.Close()

	websocket.Message.Send(ws, []byte(`{"d":"echo marker77\n"}`))
	deadline := time.Now().Add(5 * time.Second)
	var seen strings.Builder
	for time.Now().Before(deadline) {
		ws.SetReadDeadline(time.Now().Add(time.Second))
		var buf []byte
		if err := websocket.Message.Receive(ws, &buf); err != nil {
			continue
		}
		seen.Write(buf)
		if strings.Contains(seen.String(), "marker77") {
			return
		}
	}
	t.Fatalf("no command output over the panel terminal; got:\n%s", seen.String())
}

func TestWebTerminalRejectsCrossOrigin(t *testing.T) {
	webterm.Shell = "/bin/sh"
	ts, c, _ := setup(t)
	defer ts.Close()
	do(c, "POST", ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"}, true)
	do(c, "POST", ts.URL+"/api/terminal", map[string]bool{"on": true}, true)

	u, _ := url.Parse(ts.URL)
	cfg, _ := websocket.NewConfig("ws://"+u.Host+"/api/term", "http://evil.example")
	var cookie []string
	for _, ck := range c.Jar.Cookies(u) {
		cookie = append(cookie, ck.Name+"="+ck.Value)
	}
	cfg.Header = http.Header{"Cookie": {strings.Join(cookie, "; ")}}
	if ws, err := websocket.DialConfig(cfg); err == nil {
		ws.Close()
		t.Fatal("cross-origin websocket was accepted")
	}
}
