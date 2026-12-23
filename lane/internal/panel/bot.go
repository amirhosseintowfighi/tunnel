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
	"net"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"lane/internal/config"
	"lane/internal/speed"
)

/* ---------------------------------------------------------------- route to Telegram */

// tgNet is an http.RoundTripper that reaches Telegram directly or through a tunnel.
type tgNet struct {
	m      *Manager
	direct *http.Transport
	tunnel *http.Transport

	mu        sync.Mutex
	tunnelTil time.Time // auto: keep using the tunnel until then
	via       string    // what worked last: "direct" or "tunnel:EXIT"
	viaExit   string
}

func newTGNet(m *Manager) *tgNet {
	n := &tgNet{m: m}
	d := &net.Dialer{Timeout: 7 * time.Second}
	n.direct = &http.Transport{Proxy: http.ProxyFromEnvironment, DialContext: d.DialContext, TLSHandshakeTimeout: 8 * time.Second, IdleConnTimeout: 60 * time.Second}
	n.tunnel = &http.Transport{DialContext: n.dialTunnel, TLSHandshakeTimeout: 10 * time.Second, IdleConnTimeout: 60 * time.Second}
	return n
}

func (n *tgNet) dialTunnel(ctx context.Context, network, addr string) (net.Conn, error) {
	if addr != speed.TelegramAPI {
		return nil, errors.New("the tunnel route only reaches the Telegram API")
	}
	peers, rtt := n.m.exitPeers()
	names := make([]string, 0, len(peers))
	for e := range peers {
		names = append(names, e)
	}
	sort.Slice(names, func(i, j int) bool { return rtt[names[i]] < rtt[names[j]] })
	err := errors.New("no exit has a working tunnel")
	for _, e := range names {
		var c net.Conn
		if c, err = speed.DialTelegram(ctx, peers[e]); err == nil {
			n.mu.Lock()
			n.viaExit = e
			n.mu.Unlock()
			return c, nil
		}
	}
	return nil, err
}

func (n *tgNet) route() string {
	if t := n.m.Client().Panel; t != nil && t.Telegram != nil && t.Telegram.Route != "" {
		return t.Telegram.Route
	}
	return "auto"
}

func (n *tgNet) used(via string) {
	n.mu.Lock()
	if via == "tunnel" {
		via += ":" + n.viaExit
	}
	n.via = via
	n.mu.Unlock()
}

// Via says how Telegram was reached last.
func (n *tgNet) Via() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.via
}

func again(r *http.Request) *http.Request {
	r2 := r.Clone(r.Context())
	if r.GetBody != nil {
		r2.Body, _ = r.GetBody()
	}
	return r2
}

func (n *tgNet) RoundTrip(r *http.Request) (*http.Response, error) {
	switch n.route() {
	case "direct":
		res, err := n.direct.RoundTrip(r)
		if err == nil {
			n.used("direct")
		}
		return res, err
	case "tunnel":
		res, err := n.tunnel.RoundTrip(r)
		if err == nil {
			n.used("tunnel")
		}
		return res, err
	}
	n.mu.Lock()
	tunnelFirst := time.Now().Before(n.tunnelTil)
	n.mu.Unlock()
	if tunnelFirst {
		if res, err := n.tunnel.RoundTrip(again(r)); err == nil {
			n.used("tunnel")
			return res, nil
		}
	}
	res, err := n.direct.RoundTrip(again(r))
	if err == nil {
		n.used("direct")
		n.mu.Lock()
		n.tunnelTil = time.Time{}
		n.mu.Unlock()
		return res, nil
	}
	if r.Context().Err() != nil {
		return nil, err
	}
	res, terr := n.tunnel.RoundTrip(again(r))
	if terr != nil {
		return nil, fmt.Errorf("direct: %v; through a tunnel: %v", err, terr)
	}
	n.used("tunnel")
	n.mu.Lock()
	n.tunnelTil = time.Now().Add(10 * time.Minute)
	n.mu.Unlock()
	return res, nil
}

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
	s.bot = &tgBot{s: s, net: n, client: &http.Client{Transport: n, Timeout: 45 * time.Second}, base: "https://api.telegram.org",
		codes: map[string]pairCode{}, fails: map[int64][]time.Time{}, asks: map[int64]apiAsk{}}
	s.M.Note.SetTelegramClient(&http.Client{Transport: n, Timeout: 25 * time.Second})
	go s.bot.loop(s.M.context())
	go s.backupLoop(s.M.context())
	go s.remoteLoop(s.M.context())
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

func menuKB(b *tgBot) [][]btn {
	return [][]btn{
		{{b.tr("📊 وضعیت", "📊 Status"), "s"}, {b.tr("🌐 خروجی‌ها", "🌐 Exits"), "e"}},
		{{b.tr("🔌 پورت‌ها", "🔌 Ports"), "p"}, {b.tr("📜 گزارش", "📜 Logs"), "l"}},
		{{b.tr("❓ راهنما", "❓ Help"), "h"}},
	}
}

func back(b *tgBot) []btn { return []btn{{b.tr("↩️ منو", "↩️ Menu"), "m"}} }

func hb(n float64) string {
	u := []string{"B", "KB", "MB", "GB", "TB"}
	i := 0
	for n >= 1024 && i < len(u)-1 {
		n /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%.0f B", n)
	}
	return fmt.Sprintf("%.1f %s", n, u[i])
}

func mbit(bps float64) string { return fmt.Sprintf("%.1f", bps/1e6) }

type ovExit struct {
	Name     string  `json:"name"`
	Label    string  `json:"label"`
	Health   string  `json:"health"`
	Active   string  `json:"active"`
	Disabled bool    `json:"disabled"`
	Closed   string  `json:"closed"`
	RxBps    float64 `json:"rx_bps"`
	TxBps    float64 `json:"tx_bps"`
	Today    RT      `json:"today"`
	Carriers []struct {
		Name  string  `json:"name"`
		Up    bool    `json:"up"`
		RTTms float64 `json:"rtt_ms"`
	} `json:"carriers"`
}

type ovFwd struct {
	ID     int          `json:"id"`
	Exit   string       `json:"exit"`
	Ports  string       `json:"ports"`
	Proto  string       `json:"proto"`
	Label  string       `json:"label"`
	Via    string       `json:"via"`
	Closed string       `json:"closed"`
	Mode   string       `json:"mode"`
	Plan   *config.Plan `json:"plan"`
	Period RT           `json:"period"`
	Today  RT           `json:"today"`
}

type ovT struct {
	Node struct {
		Host     string  `json:"host"`
		CPU      float64 `json:"cpu"`
		MemUsed  float64 `json:"mem_used"`
		MemTotal float64 `json:"mem_total"`
		Uptime   int64   `json:"uptime"`
		RxBps    float64 `json:"rx_bps"`
		TxBps    float64 `json:"tx_bps"`
	} `json:"node"`
	Version  string   `json:"version"`
	Exits    []ovExit `json:"exits"`
	Forwards []ovFwd  `json:"forwards"`
	NicToday RT       `json:"nic_today"`
}

func (b *tgBot) overview(u config.TGUser) (ovT, error) {
	var o ovT
	code, body := b.as(u, "GET", "/api/overview", nil)
	if err := apiErr(code, body); err != nil {
		return o, err
	}
	return o, json.Unmarshal(body, &o)
}

func dur(sec int64) string {
	d := sec / 86400
	h := sec % 86400 / 3600
	if d > 0 {
		return fmt.Sprintf("%dd %dh", d, h)
	}
	return fmt.Sprintf("%dh %dm", h, sec%3600/60)
}

func exitLine(e ovExit) string {
	dot := "🟢"
	switch {
	case e.Disabled || e.Closed != "":
		dot = "⚪️"
	case e.Health == "down":
		dot = "🔴"
	case e.Health == "degraded":
		dot = "🟡"
	}
	name := e.Name
	if e.Label != "" {
		name = e.Label + " (" + e.Name + ")"
	}
	rtt := ""
	for _, c := range e.Carriers {
		if c.Name == e.Active && c.Up {
			rtt = fmt.Sprintf(" · %.0f ms", c.RTTms)
		}
	}
	act := e.Active
	if act == "" {
		act = "—"
	}
	return fmt.Sprintf("%s <b>%s</b> · %s%s", dot, html.EscapeString(name), html.EscapeString(act), rtt)
}

func (b *tgBot) statusText(u config.TGUser) (string, error) {
	o, err := b.overview(u)
	if err != nil {
		return "", err
	}
	n := o.Node
	var sb strings.Builder
	fmt.Fprintf(&sb, "🖥 <b>%s</b> · FastLane %s\n", html.EscapeString(n.Host), html.EscapeString(o.Version))
	fmt.Fprintf(&sb, "CPU %.0f%% · RAM %s / %s · %s %s\n", n.CPU, hb(n.MemUsed), hb(n.MemTotal), b.tr("روشن", "up"), dur(n.Uptime))
	fmt.Fprintf(&sb, "⬇️ %s ⬆️ %s Mbit/s\n", mbit(n.RxBps), mbit(n.TxBps))
	fmt.Fprintf(&sb, "%s: ⬇️ %s ⬆️ %s\n\n", b.tr("امروز", "Today"), hb(float64(o.NicToday.Rx)), hb(float64(o.NicToday.Tx)))
	for _, e := range o.Exits {
		sb.WriteString(exitLine(e) + "\n")
	}
	closed := 0
	for _, f := range o.Forwards {
		if f.Closed != "" {
			closed++
		}
	}
	fmt.Fprintf(&sb, "\n🔌 %d %s", len(o.Forwards), b.tr("پورت", "ports"))
	if closed > 0 {
		fmt.Fprintf(&sb, " (%d %s)", closed, b.tr("بسته", "closed"))
	}
	return sb.String(), nil
}

func (b *tgBot) exitsView(u config.TGUser) (string, [][]btn, error) {
	o, err := b.overview(u)
	if err != nil {
		return "", nil, err
	}
	var sb strings.Builder
	var kb [][]btn
	sb.WriteString("🌐 <b>" + b.tr("خروجی‌ها", "Exits") + "</b>\n\n")
	for _, e := range o.Exits {
		sb.WriteString(exitLine(e) + "\n")
		fmt.Fprintf(&sb, "   ⬇️ %s ⬆️ %s Mbit/s · %s %s\n", mbit(e.RxBps), mbit(e.TxBps), b.tr("امروز", "today"), hb(float64(e.Today.Rx+e.Today.Tx)))
		if u.Role == "admin" && !e.Disabled {
			kb = append(kb, []btn{{"⚡ " + b.tr("تست سرعت ", "Speed test ") + e.Name, "t:" + e.Name}, {"🔄 " + b.tr("ری‌استارت ", "Restart ") + e.Name, "r:" + e.Name}})
		}
	}
	if len(o.Exits) == 0 {
		sb.WriteString(b.tr("هنوز خروجی‌ای نیست.", "No exits yet."))
	}
	return sb.String(), append(kb, back(b)), nil
}

func (b *tgBot) portsView(u config.TGUser) (string, [][]btn, error) {
	o, err := b.overview(u)
	if err != nil {
		return "", nil, err
	}
	var sb strings.Builder
	var kb [][]btn
	sb.WriteString("🔌 <b>" + b.tr("پورت‌ها", "Ports") + "</b>\n\n")
	for i, f := range o.Forwards {
		if i == 30 {
			fmt.Fprintf(&sb, "… +%d\n", len(o.Forwards)-30)
			break
		}
		dot := "🟢"
		if f.Closed == "paused" {
			dot = "⏸"
		} else if f.Closed != "" {
			dot = "🔴"
		}
		name := f.Ports + "/" + f.Proto
		if f.Label != "" {
			name += " " + f.Label
		}
		via := f.Via
		if f.Mode != "" {
			via = "pool:" + f.Mode
		}
		fmt.Fprintf(&sb, "%s <b>%s</b> → %s", dot, html.EscapeString(name), html.EscapeString(or(via, f.Exit)))
		if f.Closed != "" {
			fmt.Fprintf(&sb, " (%s)", html.EscapeString(f.Closed))
		}
		if p := f.Plan; p != nil {
			if p.Customer != "" {
				fmt.Fprintf(&sb, "\n   👤 %s", html.EscapeString(p.Customer))
			}
			if p.QuotaGB > 0 {
				fmt.Fprintf(&sb, " · %s / %.0f GB", hb(float64(f.Period.Rx+f.Period.Tx)), p.QuotaGB)
			}
			if p.Expires > 0 {
				left := (p.Expires - time.Now().Unix()) / 86400
				fmt.Fprintf(&sb, " · %s %d", b.tr("روز مانده:", "days left:"), max(left, 0))
			}
		}
		sb.WriteString("\n")
		if u.Role == "admin" && i < 15 {
			row := []btn{}
			if f.Plan != nil && f.Plan.Paused {
				row = append(row, btn{"▶️ " + f.Ports, "pr:" + strconv.Itoa(f.ID)})
			} else {
				row = append(row, btn{"⏸ " + f.Ports, "pz:" + strconv.Itoa(f.ID)})
			}
			if f.Plan != nil && (f.Plan.Expires > 0 || f.Plan.QuotaGB > 0) {
				row = append(row, btn{"♻️ " + b.tr("تمدید ۳۰ روز ", "Renew 30d ") + f.Ports, "rn:" + strconv.Itoa(f.ID)})
			}
			kb = append(kb, row)
		}
	}
	if len(o.Forwards) == 0 {
		sb.WriteString(b.tr("هنوز پورتی فوروارد نشده.", "No ports forwarded yet."))
	}
	return sb.String(), append(kb, back(b)), nil
}

func (b *tgBot) logsText(u config.TGUser) (string, error) {
	code, body := b.as(u, "GET", "/api/logs", nil)
	if err := apiErr(code, body); err != nil {
		return "", err
	}
	var lines []string
	json.Unmarshal(body, &lines)
	if len(lines) > 20 {
		lines = lines[len(lines)-20:]
	}
	s := strings.Join(lines, "\n")
	if len(s) > 3500 {
		s = s[len(s)-3500:]
	}
	return "📜 <b>" + b.tr("گزارش", "Logs") + "</b>\n<pre>" + html.EscapeString(s) + "</pre>", nil
}

func (b *tgBot) helpText(u config.TGUser) string {
	role := b.tr("مدیر", "admin")
	if u.Role == "viewer" {
		role = b.tr("ناظر (فقط دیدن)", "viewer (read-only)")
	}
	return b.tr(
		"🤖 ربات فست‌لین\nحساب شما: "+html.EscapeString(u.Name)+" · "+role+"\n\n/menu منو\n/status وضعیت سرور\n/exits خروجی‌ها و تانل‌ها\n/ports پورت‌ها و مشتری‌ها\n/logs آخرین خطوط گزارش\n/api GET /api/overview — هر درخواست API پنل (برای تغییرها تأیید می‌خواهد)\n/mute و /unmute — قطع و وصل اعلان‌ها برای شما",
		"🤖 FastLane bot\nYour account: "+html.EscapeString(u.Name)+" · "+role+"\n\n/menu menu\n/status server status\n/exits exits and tunnels\n/ports ports and customers\n/logs last log lines\n/api GET /api/overview — any panel API request (changes ask to confirm)\n/mute and /unmute — alerts for you off and on")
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
