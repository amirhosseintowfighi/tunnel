package panel

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"lane/internal/config"
)

// fakeTG is a tiny stand-in for the Telegram Bot API.
type fakeTG struct {
	mu   sync.Mutex
	ups  []map[string]any
	next int64
	sent chan map[string]any
}

func (f *fakeTG) push(u map[string]any) {
	f.mu.Lock()
	f.next++
	u["update_id"] = f.next
	f.ups = append(f.ups, u)
	f.mu.Unlock()
}

func (f *fakeTG) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	method := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
	var p map[string]any
	json.NewDecoder(r.Body).Decode(&p)
	var res any = true
	switch method {
	case "getMe":
		res = map[string]any{"id": 1, "username": "fl_test_bot"}
	case "getUpdates":
		off := int64(p["offset"].(float64))
		for i := 0; i < 20; i++ {
			f.mu.Lock()
			var out []map[string]any
			for _, u := range f.ups {
				if u["update_id"].(int64) >= off {
					out = append(out, u)
				}
			}
			f.mu.Unlock()
			if len(out) > 0 {
				res = out
				break
			}
			res = []any{}
			time.Sleep(20 * time.Millisecond)
		}
	case "sendMessage", "editMessageText":
		f.sent <- p
		res = map[string]any{"message_id": 9}
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": res})
}

func msgFrom(id int64, chatType, text string) map[string]any {
	return map[string]any{"message": map[string]any{"message_id": 1, "from": map[string]any{"id": id, "first_name": "u"},
		"chat": map[string]any{"id": id, "type": chatType}, "text": text}}
}

func button(id int64, data string) map[string]any {
	return map[string]any{"callback_query": map[string]any{"id": "c", "from": map[string]any{"id": id},
		"message": map[string]any{"message_id": 5, "chat": map[string]any{"id": id, "type": "private"}}, "data": data}}
}

func TestBotPairingRolesAndActions(t *testing.T) {
	f := &config.File{Role: "entry", Client: &config.Client{}}
	path := filepath.Join(t.TempDir(), "c.json")
	f.Save(path)
	m := NewManagerIn(path, t.TempDir(), t.TempDir(), f, t.Logf)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m.Start(ctx)
	s := &Server{M: m, Logs: NewRing(10), Cfg: config.Panel{User: "admin", Telegram: &config.Telegram{BotToken: "1:x", Bot: true, Lang: "en"}}}
	s.Handler()

	tg := &fakeTG{sent: make(chan map[string]any, 50)}
	srv := httptest.NewServer(tg)
	defer srv.Close()
	b := &tgBot{s: s, net: newTGNet(m), client: srv.Client(), base: srv.URL, codes: map[string]pairCode{}, fails: map[int64][]time.Time{}, asks: map[int64]apiAsk{}}
	s.bot = b
	go b.loop(ctx)

	reply := func(want string) string {
		t.Helper()
		select {
		case p := <-tg.sent:
			txt, _ := p["text"].(string)
			if !strings.Contains(txt, want) {
				t.Fatalf("reply %q does not contain %q", txt, want)
			}
			return txt
		case <-time.After(5 * time.Second):
			t.Fatalf("no reply (wanted %q)", want)
		}
		return ""
	}

	// strangers get told how to pair; groups are ignored
	tg.push(msgFrom(100, "group", "/status"))
	tg.push(msgFrom(100, "private", "/status"))
	reply("pairing code")
	tg.push(msgFrom(100, "private", "/pair WRONGONE"))
	reply("wrong or has expired")

	adminCode, viewerCode := b.newCode("admin"), b.newCode("viewer")
	tg.push(msgFrom(100, "private", "/start "+adminCode))
	reply("Paired, as admin")
	tg.push(msgFrom(200, "private", "/pair "+strings.ToLower(viewerCode)))
	reply("Paired, as viewer")
	tg.push(msgFrom(300, "private", "/pair "+adminCode))
	reply("wrong or has expired") // a code works once

	if us := s.panelCfg().Telegram.Users; len(us) != 2 {
		t.Fatalf("paired users: %+v", us)
	}

	tg.push(msgFrom(100, "private", "/status"))
	reply("FastLane")
	tg.push(button(200, "l"))
	reply("Logs")

	// a viewer's change is refused even when confirmed
	tg.push(msgFrom(200, "private", `/api POST /api/settings/idle {"minutes":30}`))
	reply("Run this request?")
	tg.push(button(200, "ax"))
	reply("403")
	// an admin's goes through and is audited
	tg.push(msgFrom(100, "private", `/api POST /api/settings/idle {"minutes":30}`))
	reply("Run this request?")
	tg.push(button(100, "ax"))
	reply("200")
	if got := s.panelCfg().IdleMinutes; got != 30 {
		t.Fatalf("idle minutes = %d", got)
	}
	found := false
	for _, a := range s.audit.last(20) {
		if a.Who == "tg:u" && a.Action == "POST /api/settings/idle" && a.Status == 200 {
			found = true
		}
	}
	if !found {
		t.Fatalf("no audit entry: %+v", s.audit.last(20))
	}

	// mute
	tg.push(msgFrom(200, "private", "/mute"))
	reply("Alerts off")
	for _, u := range s.panelCfg().Telegram.Users {
		if u.ID == 200 && !u.Muted {
			t.Fatal("not muted")
		}
	}
}
