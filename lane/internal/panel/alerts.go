package panel

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/safehttp"
	"lane/internal/sup"
)

// Alerts are what needs somebody's attention now, from what the panel knows
// already: it asks nobody for them.

// Alert is one of them. Secrets are cut out of the texts, as errors of other
// servers may hold anything.
type Alert struct {
	Kind  string `json:"kind"`  // health | update | risk | security | port | server | backup
	Level string `json:"level"` // bad | warn | info
	Text  string `json:"text"`
	Fa    string `json:"text_fa"`
	Page  string `json:"page"` // where to do something about it
}

// latest is the newest release that a page asked GitHub for.
type latest struct{ v atomic.Pointer[string] }

func (l *latest) set(v string) {
	if vparts(v) != nil {
		l.v.Store(&v)
	}
}

func (l *latest) get() string {
	if p := l.v.Load(); p != nil {
		return *p
	}
	return ""
}

const (
	certWarn = 14 * 24 * time.Hour
	planWarn = 3 * 24 * time.Hour
)

// alerts lists them, the worst first. Accounts that only look do not see what is
// about other servers and about the security of this one.
func (s *Server) alerts(admin bool, exits []ExitView, fwds []ForwardView, now time.Time) []Alert {
	out := []Alert{}
	add := func(kind, level, page, text, fa string) {
		out = append(out, Alert{kind, level, config.Redact(text), config.Redact(fa), page})
	}
	c := s.M.Client()
	for _, e := range exits {
		name := or(e.Label, e.Name)
		switch {
		case e.Closed == "quota":
			add("health", "bad", "exits", "Exit "+name+" used its monthly quota and is off", "حجم ماهانه‌ی خروجی "+name+" تمام شده و خاموش است")
		case e.Health == "down" && s.M.start.Add(time.Minute).Before(now): // the tunnels need a while to come up
			add("health", "bad", "exits", "Exit "+name+": no tunnel works", "خروجی "+name+": هیچ تانلی کار نمی‌کند")
		}
		for _, x := range e.Carriers {
			if x.Name == e.Active && (x.Verdict == sup.Weak || x.Verdict == sup.Cut) {
				add("health", "warn", "exits", "Exit "+name+": the tunnel in use ("+x.Name+") is weak", "خروجی "+name+": تانل فعال ("+x.Name+") ضعیف است")
			}
		}
		if used := float64(e.Month.Rx+e.Month.Tx) / forward.GB; e.QuotaGB > 0 && e.Closed == "" && used >= .9*e.QuotaGB {
			add("health", "warn", "exits", fmt.Sprintf("Exit %s used %.0f%% of its monthly quota", name, 100*used/e.QuotaGB), fmt.Sprintf("خروجی %s %.0f٪ حجم ماهانه‌اش را مصرف کرده", name, 100*used/e.QuotaGB))
		}
	}
	for _, e := range c.Exits {
		var wait, open, token []string
		for _, x := range e.Carriers {
			if e.Approved.Unconfirmed(x) {
				wait = append(wait, x.Name)
			}
			if (x.Proto == "frp" || x.Proto == "backhaul") && !x.Sealed {
				open = append(open, x.Name)
			} else if x.Proto == "backhaul" && !x.Wrapped {
				token = append(token, x.Name)
			}
		}
		name := or(e.Label, e.Name)
		if len(wait) > 0 {
			l := strings.Join(wait, ", ")
			add("risk", "warn", "exits", "Exit "+name+": risky tunnels run that nobody approved: "+l, "خروجی "+name+": تانل‌های پرریسکی که کسی تأییدشان نکرده روشن‌اند: "+l)
		}
		if len(open) > 0 {
			l := strings.Join(open, ", ")
			add("risk", "warn", "exits", "Exit "+name+": not encrypted by FastLane: "+l+" (fastlane carriers seal NAME, on both servers)", "خروجی "+name+": این‌ها رمزنگاری FastLane را ندارند: "+l+" (روی هر دو سرور: fastlane carriers seal NAME)")
		}
		if len(token) > 0 {
			l := strings.Join(token, ", ")
			add("risk", "warn", "exits", "Exit "+name+": "+l+" sends its token in plain text: replace it, or run on both servers: fastlane carriers seal "+token[0], "خروجی "+name+": "+l+" توکنش را بدون رمز می‌فرستد؛ تعویضش کنید یا روی هر دو سرور اجرا کنید: fastlane carriers seal "+token[0])
		}
	}
	for _, f := range fwds {
		who := f.Name
		if f.Label != "" {
			who += " (" + f.Label + ")"
		}
		switch f.Closed {
		case "quota":
			add("port", "warn", "ports", "Port "+who+" used its quota and is closed", "حجم پورت "+who+" تمام شده و بسته است")
			continue
		case "expired":
			add("port", "warn", "ports", "Port "+who+" expired and is closed", "مدت پورت "+who+" تمام شده و بسته است")
			continue
		}
		if p := f.Plan; p != nil && f.Closed == "" && p.Expires > 0 && time.Unix(p.Expires, 0).Sub(now) < planWarn {
			add("port", "info", "ports", "Port "+who+" expires on "+time.Unix(p.Expires, 0).Format("2006-01-02"), "پورت "+who+" در تاریخ "+time.Unix(p.Expires, 0).Format("2006-01-02")+" تمام می‌شود")
		}
	}
	if v := s.latest.get(); newer(v, s.Version) {
		add("update", "info", "settings", "Version "+v+" is out; this server has "+s.Version, "نسخه‌ی "+v+" منتشر شده؛ این سرور "+s.Version+" است")
	}
	if admin {
		s.adminAlerts(add, now)
	}
	rank := map[string]int{"bad": 0, "warn": 1, "info": 2}
	slices.SortStableFunc(out, func(a, b Alert) int { return rank[a.Level] - rank[b.Level] })
	return out
}

func (s *Server) adminAlerts(add func(kind, level, page, text, fa string), now time.Time) {
	p := s.panelCfg()
	if host := net.ParseIP(hostOf(p.Listen)); p.CertPEM == "" && p.Listen != "" && (host == nil || !host.IsLoopback()) {
		add("security", "bad", "settings", "The panel is open to the network without HTTPS", "پنل بدون HTTPS به شبکه باز است")
	}
	if b, _ := pem.Decode([]byte(p.CertPEM)); b != nil {
		if c, err := x509.ParseCertificate(b.Bytes); err == nil && c.NotAfter.Sub(now) < certWarn {
			d := c.NotAfter.Format("2006-01-02")
			add("security", "warn", "settings", "The panel's certificate ends on "+d, "گواهی پنل در تاریخ "+d+" تمام می‌شود")
		}
	}
	if s.terminalOn() {
		add("security", "warn", "settings", "The web terminal is on: whoever gets an admin account has the server", "ترمینال وب روشن است: هر کس حساب مدیر را به دست آورد، سرور را دارد")
	}
	if p.PassHash != "" && p.TOTP == "" {
		add("security", "info", "settings", "Two-step login of the main account is off", "ورود دومرحله‌ای حساب اصلی خاموش است")
	}
	if p.Webhook != nil && p.Webhook.URL != "" {
		if u, err := url.Parse(p.Webhook.URL); err == nil && safehttp.Check(u) != nil {
			add("security", "warn", "settings", "The webhook is not https: anyone on the way can read the events", "وب‌هوک https نیست: هر کس در مسیر رویدادها را می‌خواند")
		}
	}
	if b := p.Backup; b != nil && b.EveryHours > 0 {
		var last int64
		if l := s.backupFiles(); len(l) > 0 {
			last = l[0].Time
		}
		switch late := now.Sub(time.Unix(last, 0)); {
		case b.Pass == "":
			add("backup", "warn", "settings", "Scheduled backups are paused: they need a password", "پشتیبان خودکار متوقف است: رمز می‌خواهد")
		case late > 2*time.Duration(b.EveryHours)*time.Hour && s.M.start.Add(10*time.Minute).Before(now):
			add("backup", "warn", "settings", "The scheduled backup is late: see the logs", "پشتیبان خودکار عقب افتاده: گزارش‌ها را ببینید")
		}
	}
	for _, st := range s.M.DNSStatus() {
		if n := st.Record + " (" + st.Type + ")"; len(st.Person) > 0 {
			to := strings.Join(st.Person, ", ")
			add("server", "bad", "dns", "DNS: set "+n+" to "+to+" by hand, then confirm it", "DNS: رکورد "+n+" را روی "+to+" بگذارید و تأیید کنید")
		} else if st.LastError != "" {
			add("server", "warn", "dns", "DNS: "+n+": "+st.LastError, "DNS: "+n+" خطا دارد: "+st.LastError)
		}
	}
	s.remotes.mu.Lock()
	for _, r := range p.Remotes {
		v, known := s.remotes.view[r.Name]
		switch {
		case known && !v.OK:
			add("server", "bad", "servers", "Server "+r.Name+" is unreachable: "+v.Error, "سرور "+r.Name+" در دسترس نیست: "+v.Error)
		case known && len(v.Down) > 0:
			l := strings.Join(v.Down, ", ")
			add("server", "warn", "servers", "Server "+r.Name+": exits that are down: "+l, "سرور "+r.Name+": خروجی‌های قطع: "+l)
		}
	}
	s.remotes.mu.Unlock()
	s.nodeAlerts(add, now)
	for _, v := range s.fleetViews() {
		if v.Error != "" && !v.OK {
			add("server", "bad", "servers", "Server "+v.Name+" (SSH): "+v.Error, "سرور "+v.Name+" (SSH): "+v.Error)
		}
		if t := v.Task; t != nil && t.State == "failed" {
			add("server", "warn", "servers", fmt.Sprintf("Server %s: the job %q failed: %s", v.Name, t.Kind, t.Error), fmt.Sprintf("سرور %s: کار «%s» شکست خورد: %s", v.Name, t.Kind, t.Error))
		}
		if st := v.Status; v.OK && st != nil && st.Version != "" {
			if st.Service != "active" {
				add("server", "bad", "servers", "Server "+v.Name+": the FastLane service is "+st.Service, "سرور "+v.Name+": سرویس FastLane فعال نیست ("+st.Service+")")
			}
			if newer(s.Version, st.Version) {
				add("update", "info", "servers", "Server "+v.Name+" has the older "+st.Version, "سرور "+v.Name+" نسخه‌ی قدیمی‌تر "+st.Version+" را دارد")
			}
		}
	}
}

// nodeAlerts are those about the servers that connect by themselves.
func (s *Server) nodeAlerts(add func(kind, level, page, text, fa string), now time.Time) {
	n := s.panelCfg().Nodes
	if n == nil {
		return
	}
	for _, x := range n.List {
		l := s.center().State(x.Name)
		if x.Pin == "" {
			continue
		}
		st := l.Hello.Status
		switch {
		case !l.Online && s.M.start.Add(2*time.Minute).Before(now):
			add("server", "bad", "servers", "Server "+x.Name+" is not connected to this panel", "سرور "+x.Name+" به این پنل وصل نیست")
		case l.Online && st.Role != "" && st.Service != "active":
			add("server", "bad", "servers", "Server "+x.Name+": the FastLane service is "+st.Service, "سرور "+x.Name+": سرویس FastLane فعال نیست ("+st.Service+")")
		case l.Online && newer(s.Version, l.Hello.Version):
			add("update", "info", "servers", "Server "+x.Name+" has the older "+l.Hello.Version, "سرور "+x.Name+" نسخه‌ی قدیمی‌تر "+l.Hello.Version+" را دارد")
		}
	}
	if l := s.nodes.jobs.List(); len(l) > 0 && l[0].State == "failed" && now.Unix()-l[0].Ended < 24*3600 {
		add("server", "warn", "servers", "The last job on the servers ("+l[0].Kind+") failed: "+l[0].Error, "آخرین کار روی سرورها ("+l[0].Kind+") شکست خورد: "+l[0].Error)
	}
}

func alertCount(l []Alert) (n int) {
	for _, a := range l {
		if a.Level != "info" {
			n++
		}
	}
	return n
}

func (s *Server) alertRoutes(api *http.ServeMux) {
	api.HandleFunc("GET /api/alerts", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, 200, s.alerts(caller(r).Role == "admin", s.M.Exits(), s.M.Forwards(), time.Now()))
	})
}
