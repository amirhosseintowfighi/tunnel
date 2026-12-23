//go:build linux

package webterm

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/websocket"
)

func TestShellRoundTrip(t *testing.T) {
	Shell = "/bin/sh"
	srv := httptest.NewServer(Handler(nil, nil))
	defer srv.Close()

	url := "ws" + strings.TrimPrefix(srv.URL, "http")
	ws, err := websocket.Dial(url, "", "http://localhost")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer ws.Close()

	// a resize control message must not be echoed as input
	websocket.Message.Send(ws, []byte(`{"r":40,"c":120}`))
	// type a command
	websocket.Message.Send(ws, []byte(`{"d":"echo marker-9f3c\n"}`))

	deadline := time.Now().Add(5 * time.Second)
	var seen strings.Builder
	for time.Now().Before(deadline) {
		ws.SetReadDeadline(time.Now().Add(1 * time.Second))
		var buf []byte
		if err := websocket.Message.Receive(ws, &buf); err != nil {
			continue
		}
		seen.Write(buf)
		if strings.Contains(seen.String(), "marker-9f3c") {
			// ensure the resize JSON never reached the shell as text
			if strings.Contains(seen.String(), `"r":40`) {
				t.Fatalf("resize control leaked into the shell output")
			}
			return
		}
	}
	t.Fatalf("did not see command output; got:\n%s", seen.String())
}
