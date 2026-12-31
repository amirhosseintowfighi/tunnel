package panel

import (
	"encoding/json"
	"fmt"
	"html"
	"strconv"
	"strings"
	"time"

	"lane/internal/config"
)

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
	Name   string       `json:"name"`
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
		name := f.Name + "/" + f.Proto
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
				row = append(row, btn{"▶️ " + f.Name, "pr:" + strconv.Itoa(f.ID)})
			} else {
				row = append(row, btn{"⏸ " + f.Name, "pz:" + strconv.Itoa(f.ID)})
			}
			if f.Plan != nil && (f.Plan.Expires > 0 || f.Plan.QuotaGB > 0) {
				row = append(row, btn{"♻️ " + b.tr("تمدید ۳۰ روز ", "Renew 30d ") + f.Name, "rn:" + strconv.Itoa(f.ID)})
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
