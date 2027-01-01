package panel

import (
	"context"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"

	"lane/internal/config"
	"lane/internal/forward"
	"lane/internal/notify"
	"lane/internal/sysinfo"
)

// ---- the 10-second loop ----------------------------------------------------------

func (m *Manager) loop(ctx context.Context) {
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			m.tick(now)
		}
	}
}

func (m *Manager) tick(now time.Time) {
	sys := m.Sys.Sample()
	m.Met.Add("cpu", sys.CPU, now)
	m.Met.Add("core", sys.TopCore, now)
	if sys.MemTotal > 0 {
		m.Met.Add("mem", 100*float64(sys.MemUsed)/float64(sys.MemTotal), now)
	}
	m.Met.Add("load", sys.Load[0], now)
	m.Met.Add("nic.rx", sys.RxRate, now)
	m.Met.Add("nic.tx", sys.TxRate, now)
	m.Met.AddBytes("nic.rx", int64(sys.RxRate*10/8), now)
	m.Met.AddBytes("nic.tx", int64(sys.TxRate*10/8), now)

	var tunRx, tunTx float64
	var rtts []float64
	states := m.States()
	m.benchTick(states, now)
	for _, st := range states {
		key := "exit." + st.Exit
		m.lmu.Lock()
		l := m.lv[st.Exit]
		if l == nil {
			l = &live{devs: map[string][2]int64{}}
			m.lv[st.Exit] = l
		}
		var drx, dtx int64
		seen := map[string][2]int64{}
		for _, c := range st.Carriers {
			if c.Dev == "" || c.Link() { // what a link carries is counted at its engine
				continue
			}
			rx, tx := sysinfo.DevBytes(c.Dev)
			seen[c.Dev] = [2]int64{rx, tx}
			if p, ok := l.devs[c.Dev]; ok && rx >= p[0] && tx >= p[1] {
				drx += rx - p[0]
				dtx += tx - p[1]
			}
		}
		l.devs = seen
		l.RxBps, l.TxBps = float64(drx)*8/10, float64(dtx)*8/10
		prevUp, prevActive := l.up, l.active
		up := false
		var rtt, loss float64
		for _, c := range st.Carriers {
			if c.Name == st.Active && c.Up {
				up, rtt, loss = true, c.RTTms, c.LossPct
			}
		}
		l.up, l.active = up, st.Active
		m.lmu.Unlock()

		m.Met.Add(key+".rx", float64(drx)*8/10, now)
		m.Met.Add(key+".tx", float64(dtx)*8/10, now)
		m.Met.AddBytes(key+".rx", drx, now)
		m.Met.AddBytes(key+".tx", dtx, now)
		tunRx += float64(drx) * 8 / 10
		tunTx += float64(dtx) * 8 / 10
		if up {
			m.Met.Add(key+".rtt", rtt, now)
			rtts = append(rtts, rtt)
		}
		m.Met.Add(key+".loss", loss, now)

		if prevActive != "" || prevUp {
			if prevUp && !up {
				m.Note.Send(notify.Event{Kind: "health", Exit: st.Exit, To: "down", Text: "Exit " + st.Exit + ": no carrier works", TextFa: "خروجی " + st.Exit + ": هیچ تانلی کار نمی‌کند"})
			} else if !prevUp && up {
				m.Note.Send(notify.Event{Kind: "health", Exit: st.Exit, To: "up", Text: "Exit " + st.Exit + " is back on " + st.Active, TextFa: "خروجی " + st.Exit + " با " + st.Active + " برگشت"})
			} else if up && prevActive != st.Active {
				m.Note.Send(notify.Event{Kind: "failover", Exit: st.Exit, From: prevActive, To: st.Active, Text: fmt.Sprintf("Exit %s moved from %s to %s", st.Exit, prevActive, st.Active), TextFa: fmt.Sprintf("خروجی %s از %s به %s رفت", st.Exit, prevActive, st.Active)})
			}
		}
	}
	m.Met.Add("tun.rx", tunRx, now)
	m.Met.Add("tun.tx", tunTx, now)
	if len(rtts) > 0 {
		var s float64
		for _, r := range rtts {
			s += r
		}
		m.Met.Add("rtt", s/float64(len(rtts)), now)
	}

	// forwards: traffic, periods, quota and expiry
	add := m.Fwd.Poll()
	m.Fwd.Remember()
	changed := false
	for _, f := range m.Client().Forwards {
		key := fmt.Sprintf("port.%d", f.ID)
		a := add[f.ID]
		m.Met.Add(key+".rx", float64(a[0])*8/10, now)
		m.Met.Add(key+".tx", float64(a[1])*8/10, now)
		m.Met.AddBytes(key+".rx", a[0], now)
		m.Met.AddBytes(key+".tx", a[1], now)
		if p := f.Plan; p != nil && p.ResetDays > 0 && p.PeriodFrom > 0 && now.Unix() >= forward.PeriodEnd(p) {
			np := *p
			for now.Unix() >= forward.PeriodEnd(&np) {
				np.PeriodFrom += int64(p.ResetDays) * 86400
			}
			m.Update(func(c *config.Client) error {
				for i := range c.Forwards {
					if c.Forwards[i].ID == f.ID {
						c.Forwards[i].Plan = &np
					}
				}
				return nil
			})
			m.Fwd.NewPeriod(f.ID)
			changed = true
		}
	}
	now2 := time.Now()
	cl := m.closedNow(now2)
	m.lmu.Lock()
	old := m.fwdClosed
	m.lmu.Unlock()
	for _, f := range m.Client().Forwards {
		if old[f.ID] != cl[f.ID] {
			changed = true
			to := cl[f.ID]
			if to == "" {
				to = "open"
			}
			fa := map[string]string{"quota": "حجم تمام شد و بسته شد", "expired": "مدت تمام شد و بسته شد", "paused": "متوقف شد", "off": "خاموش شد", "open": "دوباره باز شد"}[to]
			m.Note.Send(notify.Event{Kind: "port", Exit: f.Exit, To: to, From: old[f.ID], Detail: forward.Name(f), Text: "Port " + forward.Name(f) + ": " + to, TextFa: "پورت " + forward.Name(f) + " " + fa})
		}
	}
	m.lmu.Lock()
	rtOld := m.fwdRoute
	m.lmu.Unlock()
	rtNew := m.routes()
	for id, r := range rtNew {
		if routeSig(rtOld[id]) != routeSig(r) {
			changed = true
		}
	}
	if changed {
		m.applyForwards()
	}
	m.checkExitQuota(now)
	m.applyLimits()

	if now.Sub(m.lastSave) > 5*time.Minute {
		m.lastSave = now
		if err := m.Met.Save(); err != nil {
			m.logf("[panel] saving history: %v", err)
		}
		if err := m.Bench.Save(now); err != nil {
			m.logf("[panel] saving the measurements: %v", err)
		}
		m.Fwd.Save()
	}
}

// checkExitQuota closes exits whose monthly quota is used up and reopens them
// in a new month.
func (m *Manager) checkExitQuota(now time.Time) {
	month := now.Format("2006-01")
	for _, e := range m.Client().Exits {
		m.lmu.Lock()
		l := m.lv[e.Name]
		if l == nil {
			l = &live{devs: map[string][2]int64{}}
			m.lv[e.Name] = l
		}
		was := l.quota
		m.lmu.Unlock()
		over := false
		if e.QuotaGB > 0 {
			t := m.sum("exit."+e.Name, monthStart(now), now)
			over = float64(t.Rx+t.Tx) >= e.QuotaGB*forward.GB
		}
		switch {
		case over && was != month:
			m.lmu.Lock()
			l.quota = month
			m.lmu.Unlock()
			m.applyExit(e.Name)
			m.logf("[panel] exit %s used its monthly quota (%g GB): off until next month", e.Name, e.QuotaGB)
			m.Note.Send(notify.Event{Kind: "exit", Exit: e.Name, To: "quota", Text: fmt.Sprintf("Exit %s used its monthly %g GB and is off until next month", e.Name, e.QuotaGB), TextFa: fmt.Sprintf("حجم ماهانه‌ی خروجی %s (%g گیگ) تمام شد و تا ماه بعد خاموش است", e.Name, e.QuotaGB)})
			m.applyForwards()
		case !over && was != "":
			m.lmu.Lock()
			l.quota = ""
			m.lmu.Unlock()
			if !e.Disabled {
				if _, running := m.state(e.Name); !running {
					m.applyExit(e.Name)
					m.Note.Send(notify.Event{Kind: "exit", Exit: e.Name, To: "open", Text: "Exit " + e.Name + " is on again", TextFa: "خروجی " + e.Name + " دوباره روشن شد"})
				}
			}
		}
	}
}

// applyLimits caps each exit's tunnels (both directions) in nftables.
func (m *Manager) applyLimits() {
	m.limitMu.Lock()
	defer m.limitMu.Unlock()
	var b strings.Builder
	n := 0
	for _, e := range m.Client().Exits {
		if e.RateMbit <= 0 {
			continue
		}
		st, ok := m.state(e.Name)
		if !ok {
			continue
		}
		var devs []string
		for _, c := range st.Carriers {
			if c.Dev != "" && !c.Link() {
				devs = append(devs, fmt.Sprintf("%q", c.Dev))
			}
		}
		if len(devs) == 0 {
			continue
		}
		sort.Strings(devs)
		kb := forward.LimitKB(e.RateMbit)
		set := "{ " + strings.Join(devs, ", ") + " }"
		for _, d := range []string{"iifname", "oifname"} {
			for _, hook := range []string{"forward", "output", "input"} {
				if (hook == "output" && d == "iifname") || (hook == "input" && d == "oifname") {
					continue
				}
				fmt.Fprintf(&b, "  %s %s %s limit rate over %d kbytes/second burst %d kbytes drop\n", hook, d, set, kb, max(kb/8, 32))
			}
		}
		n++
	}
	sig := b.String()
	m.lmu.Lock()
	same := sig == m.limitsSig
	m.lmu.Unlock()
	if same {
		return
	}
	done := func() {
		m.lmu.Lock()
		m.limitsSig = sig
		m.lmu.Unlock()
	}
	if n == 0 {
		exec.Command("nft", "delete", "table", "ip", "fastlane_limits").Run()
		done()
		return
	}
	// one transaction: the old limits hold until the new ones do
	var script strings.Builder
	script.WriteString("table ip fastlane_limits {}\ndelete table ip fastlane_limits\n")
	script.WriteString("table ip fastlane_limits {\n")
	for _, hook := range []string{"forward", "output", "input"} {
		fmt.Fprintf(&script, " chain %s_l {\n  type filter hook %s priority filter - 4; policy accept;\n", hook, hook)
		for _, l := range strings.Split(sig, "\n") {
			if strings.HasPrefix(l, "  "+hook+" ") {
				script.WriteString("  " + strings.TrimPrefix(l, "  "+hook+" ") + "\n")
			}
		}
		script.WriteString(" }\n")
	}
	script.WriteString("}\n")
	c := exec.Command("nft", "-f", "-")
	c.Stdin = strings.NewReader(script.String())
	if out, err := c.CombinedOutput(); err != nil {
		m.logf("[panel] speed limits: %v %s", err, strings.TrimSpace(string(out)))
		return // tried again on the next tick
	}
	done()
}
