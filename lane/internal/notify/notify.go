// Package notify sends panel events to a webhook (signed with HMAC-SHA256) and
// to a Telegram chat.
package notify

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"lane/internal/safehttp"
)

// Event is something worth telling the operator about.
type Event struct {
	At     int64  `json:"at"`
	Kind   string `json:"kind"`             // carrier | exit | port | quota | changed | test
	Exit   string `json:"exit,omitempty"`   // exit name
	To     string `json:"to,omitempty"`     // new state: up, down, quota, expired, paused, open, off
	From   string `json:"from,omitempty"`   // previous state
	Detail string `json:"detail,omitempty"` // ports, carrier name, ...
	Text   string `json:"text"`             // human-readable (English)
	TextFa string `json:"text_fa,omitempty"`
	Test   bool   `json:"test,omitempty"`
}

type Webhook struct{ URL, Secret string }
type Telegram struct {
	Token, Chat, Lang string
	Extra             []string // paired bot users who get alerts too
}

type Sender struct {
	mu       sync.Mutex
	hook     *Webhook
	tg       *Telegram
	node     string
	client   *http.Client
	tgClient *http.Client
	recent   []Event
	logf     func(string, ...any)
}

func New(node string, logf func(string, ...any)) *Sender {
	return &Sender{node: node, client: &http.Client{Timeout: 15 * time.Second, CheckRedirect: safehttp.Redirects(3)}, logf: logf}
}

func (s *Sender) Configure(h *Webhook, t *Telegram) {
	s.mu.Lock()
	s.hook, s.tg = h, t
	s.mu.Unlock()
}

// Recent returns the last events, newest last.
func (s *Sender) Recent() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Event(nil), s.recent...)
}

// Send records an event and delivers it in the background.
func (s *Sender) Send(ev Event) {
	if ev.At == 0 {
		ev.At = time.Now().Unix()
	}
	s.mu.Lock()
	if !ev.Test {
		s.recent = append(s.recent, ev)
		if len(s.recent) > 200 {
			s.recent = s.recent[len(s.recent)-200:]
		}
	}
	h, t := s.hook, s.tg
	s.mu.Unlock()
	if h != nil && h.URL != "" {
		go s.deliver(*h, ev)
	}
	if t != nil && t.Token != "" && (t.Chat != "" || len(t.Extra) > 0) {
		go func() {
			if err := s.telegram(*t, ev); err != nil && s.logf != nil {
				s.logf("[notify] telegram: %v", err)
			}
		}()
	}
}

// Sign returns the X-FastLane-Signature header value for a body.
func Sign(body []byte, secret string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	return "sha256=" + hex.EncodeToString(m.Sum(nil))
}

func (s *Sender) deliver(h Webhook, ev Event) {
	body, _ := json.Marshal(map[string]any{"node": s.node, "event": ev})
	for i, wait := range []time.Duration{0, 5 * time.Second, 30 * time.Second, 2 * time.Minute} {
		time.Sleep(wait)
		err := s.post(h, body)
		if err == nil {
			return
		}
		if s.logf != nil && i == 3 {
			s.logf("[notify] webhook gave up: %v", err)
		}
	}
}

func (s *Sender) post(h Webhook, body []byte) error {
	req, err := http.NewRequest("POST", h.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "FastLane-Webhook")
	req.Header.Set("X-FastLane-Signature", Sign(body, h.Secret))
	r, err := s.client.Do(req)
	if err != nil {
		return err
	}
	r.Body.Close()
	if r.StatusCode/100 != 2 {
		return fmt.Errorf("HTTP %d", r.StatusCode)
	}
	return nil
}

// TestWebhook sends one test event and reports the result right away.
func (s *Sender) TestWebhook(h Webhook) error {
	body, _ := json.Marshal(map[string]any{"node": s.node, "event": Event{At: time.Now().Unix(), Kind: "test", Text: "FastLane test event", Test: true}})
	return s.post(h, body)
}

func (s *Sender) telegram(t Telegram, ev Event) error {
	text := ev.Text
	if t.Lang != "en" && ev.TextFa != "" {
		text = ev.TextFa
	}
	icon := "ℹ️"
	switch ev.To {
	case "down", "quota", "expired", "off":
		icon = "🔴"
	case "up", "open":
		icon = "🟢"
	case "paused":
		icon = "⏸"
	}
	msg := fmt.Sprintf("%s <b>%s</b>\n%s", icon, esc(s.node), esc(text))
	var first error
	seen := map[string]bool{}
	for _, chat := range append([]string{t.Chat}, t.Extra...) {
		if chat == "" || seen[chat] {
			continue
		}
		seen[chat] = true
		if err := s.tgSend(t.Token, chat, msg); err != nil && first == nil {
			first = err
		}
	}
	return first
}

func (s *Sender) tgSend(token, chat, msg string) error {
	v := url.Values{"chat_id": {chat}, "text": {msg}, "parse_mode": {"HTML"}, "disable_web_page_preview": {"true"}}
	s.mu.Lock()
	c := s.tgClient
	s.mu.Unlock()
	if c == nil {
		c = s.client
	}
	r, err := c.PostForm("https://api.telegram.org/bot"+token+"/sendMessage", v)
	if err != nil {
		return errString(strings.ReplaceAll(err.Error(), token, "***"))
	}
	defer r.Body.Close()
	var j struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&j)
	if !j.OK {
		return fmt.Errorf("telegram: %s", j.Description)
	}
	return nil
}

// SetTelegramClient makes alerts use c, which may reach Telegram through a tunnel.
func (s *Sender) SetTelegramClient(c *http.Client) {
	s.mu.Lock()
	s.tgClient = c
	s.mu.Unlock()
}

// TestTelegram sends a test message.
func (s *Sender) TestTelegram(t Telegram) error {
	return s.telegram(t, Event{Kind: "test", Text: "FastLane: notifications work.", TextFa: "فست‌لین: اعلان‌ها کار می‌کنند.", Test: true})
}

func esc(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

type errString string

func (e errString) Error() string { return string(e) }
