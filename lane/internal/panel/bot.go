package panel

// The Telegram bot: paired accounts check the server and act on it from a
// chat. Every action goes through the panel's own API as that account, so
// viewer accounts stay read-only and the audit log records what was done.
//
// Telegram is blocked in some countries. With route "auto" the bot and the
// alerts first try api.telegram.org directly and, when that fails, go
// through a tunnel: the exit relays the connection to api.telegram.org:443
// (and nowhere else).

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"

	"lane/internal/config"
	"lane/internal/safehttp"
)

/* ---------------------------------------------------------------- Bot API */

type tgFrom struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	Username  string `json:"username"`
}

type tgMsg struct {
	MessageID int64  `json:"message_id"`
	From      tgFrom `json:"from"`
	Chat      struct {
		ID   int64  `json:"id"`
		Type string `json:"type"`
	} `json:"chat"`
	Text string `json:"text"`
}

type tgUpdate struct {
	UpdateID int64  `json:"update_id"`
	Message  *tgMsg `json:"message"`
	Callback *struct {
		ID      string `json:"id"`
		From    tgFrom `json:"from"`
		Message *tgMsg `json:"message"`
		Data    string `json:"data"`
	} `json:"callback_query"`
}

type btn struct {
	Text string `json:"text"`
	Data string `json:"callback_data"`
}

type pairCode struct {
	role string
	exp  time.Time
}

type apiAsk struct {
	method, path, body string
	exp                time.Time
}

type tgBot struct {
	s      *Server
	net    *tgNet
	client *http.Client
	base   string // https://api.telegram.org (tests point it elsewhere)

	mu      sync.Mutex
	token   string
	me      string // bot @username
	running bool
	lastErr string
	codes   map[string]pairCode
	fails   map[int64][]time.Time
	asks    map[int64]apiAsk
}

func (b *tgBot) call(ctx context.Context, method string, params any, out any) error {
	b.mu.Lock()
	token := b.token
	b.mu.Unlock()
	body, _ := json.Marshal(params)
	req, err := http.NewRequestWithContext(ctx, "POST", b.base+"/bot"+token+"/"+method, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := b.client.Do(req)
	if err != nil {
		return errors.New(strings.ReplaceAll(err.Error(), token, "***"))
	}
	defer res.Body.Close()
	var j struct {
		OK          bool            `json:"ok"`
		Description string          `json:"description"`
		Result      json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&j); err != nil {
		return err
	}
	if !j.OK {
		return fmt.Errorf("telegram: %s", j.Description)
	}
	if out != nil {
		return json.Unmarshal(j.Result, out)
	}
	return nil
}

func (s *Server) startBot() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bot != nil {
		return
	}
	n := newTGNet(s.M)
	s.bot = &tgBot{s: s, net: n, client: &http.Client{Transport: n, Timeout: 45 * time.Second, CheckRedirect: safehttp.Redirects(3)}, base: "https://api.telegram.org",
		codes: map[string]pairCode{}, fails: map[int64][]time.Time{}, asks: map[int64]apiAsk{}}
	s.M.Note.SetTelegramClient(&http.Client{Transport: n, Timeout: 25 * time.Second, CheckRedirect: safehttp.Redirects(3)})
	go s.bot.loop(s.M.context())
	go s.backupLoop(s.M.context())
	go s.remoteLoop(s.M.context())
	go s.fleetLoop(s.M.context())
}

func (b *tgBot) loop(ctx context.Context) {
	var offset int64
	for ctx.Err() == nil {
		t := b.s.panelCfg().Telegram
		if t == nil || !t.Bot || t.BotToken == "" {
			b.mu.Lock()
			b.running, b.token, b.me = false, "", ""
			b.mu.Unlock()
			sleepCtx(ctx, 3*time.Second)
			continue
		}
		b.mu.Lock()
		if b.token != t.BotToken {
			b.token, b.me, offset = t.BotToken, "", 0
		}
		b.mu.Unlock()
		if b.me == "" {
			var me tgFrom
			if err := b.call(ctx, "getMe", map[string]any{}, &me); err != nil {
				b.fail(err)
				sleepCtx(ctx, 10*time.Second)
				continue
			}
			b.mu.Lock()
			b.me = me.Username
			b.mu.Unlock()
			b.call(ctx, "setMyCommands", map[string]any{"commands": []map[string]string{
				{"command": "menu", "description": "Menu"}, {"command": "status", "description": "Server status"},
				{"command": "exits", "description": "Tunnels"}, {"command": "ports", "description": "Ports"},
				{"command": "logs", "description": "Last log lines"}, {"command": "help", "description": "Help"}}}, nil)
		}
		var ups []tgUpdate
		pctx, cancel := context.WithTimeout(ctx, 40*time.Second)
		err := b.call(pctx, "getUpdates", map[string]any{"offset": offset, "timeout": 25, "allowed_updates": []string{"message", "callback_query"}}, &ups)
		cancel()
		if err != nil {
			b.fail(err)
			sleepCtx(ctx, 5*time.Second)
			continue
		}
		b.mu.Lock()
		b.running, b.lastErr = true, ""
		b.mu.Unlock()
		for _, u := range ups {
			offset = u.UpdateID + 1
			b.handle(ctx, u)
		}
	}
}

func (b *tgBot) fail(err error) {
	b.mu.Lock()
	b.running, b.lastErr = false, err.Error()
	b.mu.Unlock()
}

func sleepCtx(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// status for the panel
func (b *tgBot) status() map[string]any {
	b.mu.Lock()
	defer b.mu.Unlock()
	return map[string]any{"running": b.running, "error": b.lastErr, "username": b.me, "via": b.net.Via()}
}

/* ---------------------------------------------------------------- accounts and pairing */

// user returns the paired account behind a Telegram user id.
func (b *tgBot) user(id int64) (config.TGUser, bool) {
	t := b.s.panelCfg().Telegram
	if t == nil {
		return config.TGUser{}, false
	}
	for _, u := range t.Users {
		if u.ID == id {
			return u, true
		}
	}
	// the notification chat, when it is a person, is an admin
	if t.ChatID == strconv.FormatInt(id, 10) {
		return config.TGUser{ID: id, Name: "owner", Role: "admin"}, true
	}
	return config.TGUser{}, false
}

func (b *tgBot) newCode(role string) string {
	const a = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	r := make([]byte, 8)
	rand.Read(r)
	for i := range r {
		r[i] = a[int(r[i])%len(a)]
	}
	code := string(r)
	b.mu.Lock()
	for k, v := range b.codes {
		if time.Now().After(v.exp) {
			delete(b.codes, k)
		}
	}
	b.codes[code] = pairCode{role: role, exp: time.Now().Add(15 * time.Minute)}
	b.mu.Unlock()
	return code
}

func (b *tgBot) pair(from tgFrom, code string) (string, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	b.mu.Lock()
	now := time.Now()
	var recent []time.Time
	for _, t := range b.fails[from.ID] {
		if now.Sub(t) < time.Hour {
			recent = append(recent, t)
		}
	}
	b.fails[from.ID] = recent
	if len(recent) >= 5 {
		b.mu.Unlock()
		return "", errors.New("too many wrong codes; try again in an hour")
	}
	pc, ok := b.codes[code]
	if !ok || now.After(pc.exp) {
		b.fails[from.ID] = append(recent, now)
		b.mu.Unlock()
		return "", errors.New("this code is wrong or has expired")
	}
	delete(b.codes, code)
	b.mu.Unlock()
	name := from.Username
	if name == "" {
		name = from.FirstName
	}
	err := b.s.editPanel(func(p *config.Panel) error {
		if p.Telegram == nil {
			return errors.New("telegram is not set up")
		}
		for i, u := range p.Telegram.Users {
			if u.ID == from.ID {
				p.Telegram.Users[i].Role = pc.role
				return nil
			}
		}
		if len(p.Telegram.Users) >= 50 {
			return errors.New("50 Telegram accounts at most")
		}
		p.Telegram.Users = append(p.Telegram.Users, config.TGUser{ID: from.ID, Name: name, Role: pc.role, Paired: now.Unix()})
		return nil
	})
	if err == nil {
		b.s.M.configureNotify()
		b.s.audit.add(AuditEntry{T: now.Unix(), Who: "tg:" + name, IP: "telegram", Action: "PAIR telegram", Status: 200, Detail: pc.role})
		b.s.M.logf("[panel] telegram account %s (%d) paired as %s", name, from.ID, pc.role)
	}
	return pc.role, err
}

/* ---------------------------------------------------------------- acting as the user */

// as runs a panel API request in-process as this Telegram account.
func (b *tgBot) as(u config.TGUser, method, path string, body any) (int, []byte) {
	var rd io.Reader
	switch v := body.(type) {
	case nil:
	case string:
		rd = strings.NewReader(v)
	default:
		j, _ := json.Marshal(v)
		rd = bytes.NewReader(j)
	}
	r := httptest.NewRequest(method, path, rd)
	r.RemoteAddr = "telegram:0"
	if rd != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	b.s.inner(w, r, who{Name: "tg:" + u.Name, Role: u.Role})
	return w.Code, w.Body.Bytes()
}

func apiErr(code int, body []byte) error {
	if code < 400 {
		return nil
	}
	var j struct{ Error string }
	json.Unmarshal(body, &j)
	if j.Error == "" {
		j.Error = http.StatusText(code)
	}
	return errors.New(j.Error)
}

/* ---------------------------------------------------------------- texts */

func (b *tgBot) fa() bool {
	t := b.s.panelCfg().Telegram
	return t == nil || t.Lang != "en"
}

func (b *tgBot) tr(fa, en string) string {
	if b.fa() {
		return fa
	}
	return en
}

/* ---------------------------------------------------------------- handling */

func (b *tgBot) send(ctx context.Context, chat int64, text string, kb [][]btn) {
	p := map[string]any{"chat_id": chat, "text": text, "parse_mode": "HTML", "disable_web_page_preview": true}
	if kb != nil {
		p["reply_markup"] = map[string]any{"inline_keyboard": kb}
	}
	if err := b.call(ctx, "sendMessage", p, nil); err != nil {
		b.s.M.logf("[panel] telegram: %v", err)
	}
}

func (b *tgBot) edit(ctx context.Context, m *tgMsg, text string, kb [][]btn) {
	p := map[string]any{"chat_id": m.Chat.ID, "message_id": m.MessageID, "text": text, "parse_mode": "HTML", "disable_web_page_preview": true}
	if kb != nil {
		p["reply_markup"] = map[string]any{"inline_keyboard": kb}
	}
	if err := b.call(ctx, "editMessageText", p, nil); err != nil && !strings.Contains(err.Error(), "not modified") {
		b.send(ctx, m.Chat.ID, text, kb)
	}
}

func (b *tgBot) handle(ctx context.Context, up tgUpdate) {
	defer func() {
		if r := recover(); r != nil {
			b.s.M.logf("[panel] telegram bot: %v", r)
		}
	}()
	if m := up.Message; m != nil {
		if m.Chat.Type != "private" {
			return // commands only in a private chat with the bot
		}
		b.onText(ctx, m)
		return
	}
	if c := up.Callback; c != nil && c.Message != nil {
		u, ok := b.user(c.From.ID)
		b.call(ctx, "answerCallbackQuery", map[string]any{"callback_query_id": c.ID}, nil)
		if !ok || c.Message.Chat.Type != "private" {
			return
		}
		b.onButton(ctx, u, c.Message, c.Data)
	}
}

func (b *tgBot) onText(ctx context.Context, m *tgMsg) {
	text := strings.TrimSpace(m.Text)
	cmd, arg, _ := strings.Cut(text, " ")
	cmd = strings.ToLower(strings.SplitN(cmd, "@", 2)[0])
	arg = strings.TrimSpace(arg)
	u, ok := b.user(m.From.ID)
	if (cmd == "/start" || cmd == "/pair") && arg != "" {
		role, err := b.pair(m.From, arg)
		if err != nil {
			b.send(ctx, m.Chat.ID, "⛔️ "+html.EscapeString(err.Error()), nil)
			return
		}
		u, _ = b.user(m.From.ID)
		b.send(ctx, m.Chat.ID, b.tr("✅ وصل شدید، با نقش ", "✅ Paired, as ")+role+".\n\n"+b.helpText(u), menuKB(b))
		return
	}
	if !ok {
		b.send(ctx, m.Chat.ID, b.tr("این ربات به یک سرور فست‌لین وصل است. از مدیر پنل یک کد اتصال بگیرید و بفرستید:\n/pair CODE",
			"This bot belongs to a FastLane server. Ask the panel admin for a pairing code, then send:\n/pair CODE"), nil)
		return
	}
	switch cmd {
	case "/start", "/menu":
		b.send(ctx, m.Chat.ID, "FastLane", menuKB(b))
	case "/status":
		b.reply(ctx, m.Chat.ID, nil, func() (string, [][]btn, error) { s, err := b.statusText(u); return s, [][]btn{back(b)}, err })
	case "/exits":
		b.reply(ctx, m.Chat.ID, nil, func() (string, [][]btn, error) { return b.exitsView(u) })
	case "/ports":
		b.reply(ctx, m.Chat.ID, nil, func() (string, [][]btn, error) { return b.portsView(u) })
	case "/logs":
		b.reply(ctx, m.Chat.ID, nil, func() (string, [][]btn, error) { s, err := b.logsText(u); return s, [][]btn{back(b)}, err })
	case "/help":
		b.send(ctx, m.Chat.ID, b.helpText(u), [][]btn{back(b)})
	case "/mute", "/unmute":
		mute := cmd == "/mute"
		err := b.s.editPanel(func(p *config.Panel) error {
			if p.Telegram == nil {
				return errors.New("telegram is not set up")
			}
			for i := range p.Telegram.Users {
				if p.Telegram.Users[i].ID == u.ID {
					p.Telegram.Users[i].Muted = mute
					return nil
				}
			}
			return errors.New(b.tr("اعلان‌های چت اصلی از پنل تنظیم می‌شود.", "Alerts for the main chat are set in the panel."))
		})
		if err != nil {
			b.send(ctx, m.Chat.ID, "⛔️ "+html.EscapeString(err.Error()), nil)
			return
		}
		b.s.M.configureNotify()
		b.send(ctx, m.Chat.ID, map[bool]string{true: b.tr("🔕 اعلان‌ها برای شما قطع شد.", "🔕 Alerts off for you."), false: b.tr("🔔 اعلان‌ها برای شما وصل شد.", "🔔 Alerts on for you.")}[mute], nil)
	case "/api":
		b.apiCmd(ctx, u, m.Chat.ID, arg)
	default:
		b.send(ctx, m.Chat.ID, b.helpText(u), menuKB(b))
	}
}

// reply sends (or, from a button, edits into) the result of fn.
func (b *tgBot) reply(ctx context.Context, chat int64, msg *tgMsg, fn func() (string, [][]btn, error)) {
	text, kb, err := fn()
	if err != nil {
		text, kb = "⛔️ "+html.EscapeString(err.Error()), [][]btn{back(b)}
	}
	if msg != nil {
		b.edit(ctx, msg, text, kb)
		return
	}
	b.send(ctx, chat, text, kb)
}

func (b *tgBot) apiCmd(ctx context.Context, u config.TGUser, chat int64, arg string) {
	f := strings.SplitN(arg, " ", 3)
	if len(f) < 2 || !strings.HasPrefix(f[1], "/api/") {
		b.send(ctx, chat, "<code>/api GET /api/overview</code>\n<code>/api POST /api/forwards/renew {\"id\":1,\"days\":30}</code>", nil)
		return
	}
	method := strings.ToUpper(f[0])
	body := ""
	if len(f) == 3 {
		body = f[2]
	}
	if method == "GET" {
		b.runAPI(ctx, u, chat, nil, method, f[1], body)
		return
	}
	if method != "POST" {
		b.send(ctx, chat, "GET or POST", nil)
		return
	}
	b.mu.Lock()
	b.asks[u.ID] = apiAsk{method, f[1], body, time.Now().Add(2 * time.Minute)}
	b.mu.Unlock()
	b.send(ctx, chat, b.tr("این درخواست اجرا شود؟", "Run this request?")+"\n<code>"+html.EscapeString(method+" "+f[1]+" "+body)+"</code>",
		[][]btn{{{b.tr("✅ اجرا", "✅ Run"), "ax"}, {b.tr("✖️ لغو", "✖️ Cancel"), "x"}}})
}

func (b *tgBot) runAPI(ctx context.Context, u config.TGUser, chat int64, msg *tgMsg, method, path, body string) {
	var bd any
	if body != "" {
		bd = body
	}
	code, out := b.as(u, method, path, bd)
	var pretty bytes.Buffer
	if json.Indent(&pretty, out, "", " ") != nil {
		pretty.Reset()
		pretty.Write(out)
	}
	s := pretty.String()
	if len(s) > 3500 {
		s = s[:3500] + "\n…"
	}
	text := fmt.Sprintf("<b>%d</b> %s %s\n<pre>%s</pre>", code, html.EscapeString(method), html.EscapeString(path), html.EscapeString(s))
	b.reply(ctx, chat, msg, func() (string, [][]btn, error) { return text, nil, nil })
}

func (b *tgBot) onButton(ctx context.Context, u config.TGUser, msg *tgMsg, data string) {
	kind, arg, _ := strings.Cut(data, ":")
	confirm := func(q, yes string) {
		b.edit(ctx, msg, q, [][]btn{{{b.tr("✅ بله", "✅ Yes"), yes}, {b.tr("✖️ نه", "✖️ No"), "m"}}})
	}
	act := func(method, path string, body any, done string, then func() (string, [][]btn, error)) {
		if err := apiErr(b.as(u, method, path, body)); err != nil {
			b.edit(ctx, msg, "⛔️ "+html.EscapeString(err.Error()), [][]btn{back(b)})
			return
		}
		b.reply(ctx, msg.Chat.ID, msg, func() (string, [][]btn, error) {
			t, kb, err := then()
			return done + "\n\n" + t, kb, err
		})
	}
	ports := func() (string, [][]btn, error) { return b.portsView(u) }
	switch kind {
	case "m":
		b.edit(ctx, msg, "FastLane", menuKB(b))
	case "s":
		b.reply(ctx, 0, msg, func() (string, [][]btn, error) { s, err := b.statusText(u); return s, [][]btn{back(b)}, err })
	case "e":
		b.reply(ctx, 0, msg, func() (string, [][]btn, error) { return b.exitsView(u) })
	case "p":
		b.reply(ctx, 0, msg, ports)
	case "l":
		b.reply(ctx, 0, msg, func() (string, [][]btn, error) { s, err := b.logsText(u); return s, [][]btn{back(b)}, err })
	case "h":
		b.edit(ctx, msg, b.helpText(u), [][]btn{back(b)})
	case "x":
		b.mu.Lock()
		delete(b.asks, u.ID)
		b.mu.Unlock()
		b.edit(ctx, msg, b.tr("لغو شد.", "Cancelled."), nil)
	case "ax":
		b.mu.Lock()
		a, ok := b.asks[u.ID]
		delete(b.asks, u.ID)
		b.mu.Unlock()
		if !ok || time.Now().After(a.exp) {
			b.edit(ctx, msg, b.tr("این درخواست منقضی شده؛ دوباره بفرستید.", "This request expired; send it again."), nil)
			return
		}
		b.runAPI(ctx, u, msg.Chat.ID, msg, a.method, a.path, a.body)
	case "r":
		confirm(b.tr("تانل‌های ", "Restart the tunnels of ")+html.EscapeString(arg)+b.tr(" ری‌استارت شوند؟", "?"), "R:"+arg)
	case "R":
		act("POST", "/api/exits/"+arg+"/restart", map[string]any{}, "🔄 "+b.tr("ری‌استارت شد: ", "Restarted: ")+html.EscapeString(arg), func() (string, [][]btn, error) { return b.exitsView(u) })
	case "t":
		b.speedTest(ctx, u, msg, arg)
	case "pz", "pr":
		id, _ := strconv.Atoi(arg)
		var plan config.Plan
		for _, f := range b.s.M.Client().Forwards {
			if f.ID == id && f.Plan != nil {
				plan = *f.Plan
			}
		}
		plan.Paused = kind == "pz"
		done := map[bool]string{true: "⏸ " + b.tr("پورت متوقف شد.", "Port paused."), false: "▶️ " + b.tr("پورت باز شد.", "Port resumed.")}[plan.Paused]
		act("POST", "/api/forwards/plan", map[string]any{"id": id, "plan": plan}, done, ports)
	case "rn":
		id, _ := strconv.Atoi(arg)
		confirm(b.tr("پورت ", "Renew port ")+strconv.Itoa(id)+b.tr(" برای ۳۰ روز تمدید شود و مصرف دوره صفر شود؟", " for 30 days and start a new traffic period?"), "RN:"+arg)
	case "RN":
		id, _ := strconv.Atoi(arg)
		act("POST", "/api/forwards/renew", map[string]any{"id": id, "days": 30, "reset": true}, "♻️ "+b.tr("تمدید شد.", "Renewed."), ports)
	}
}

func (b *tgBot) speedTest(ctx context.Context, u config.TGUser, msg *tgMsg, exit string) {
	code, body := b.as(u, "POST", "/api/jobs", map[string]any{"kind": "test", "exit": exit, "secs": 5})
	if err := apiErr(code, body); err != nil {
		b.edit(ctx, msg, "⛔️ "+html.EscapeString(err.Error()), [][]btn{back(b)})
		return
	}
	var j struct{ ID string }
	json.Unmarshal(body, &j)
	b.edit(ctx, msg, "⚡ "+b.tr("تست سرعت ", "Speed test of ")+html.EscapeString(exit)+" …", nil)
	go func() {
		for i := 0; i < 60; i++ {
			sleepCtx(ctx, 2*time.Second)
			code, body := b.as(u, "GET", "/api/jobs/"+j.ID, nil)
			if code != 200 {
				return
			}
			var job Job
			json.Unmarshal(body, &job)
			switch job.Phase {
			case "done":
				b.edit(ctx, msg, fmt.Sprintf("⚡ <b>%s</b>\n%s %.0f ms · %s %.1f ms · %s %.1f%%\n⬇️ %.1f Mbit/s\n⬆️ %.1f Mbit/s",
					html.EscapeString(exit), b.tr("پینگ", "ping"), job.Ping, b.tr("جیتر", "jitter"), job.Jitter, b.tr("افت", "loss"), job.Loss, job.Down, job.Up), [][]btn{back(b)})
				return
			case "error", "cancelled":
				b.edit(ctx, msg, "⛔️ "+html.EscapeString(or(job.Error, job.Phase)), [][]btn{back(b)})
				return
			}
		}
	}()
}
