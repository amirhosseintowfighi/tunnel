package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/manage"
	"lane/internal/ops"
	"lane/internal/panel"
	"lane/internal/raw"
	"lane/internal/realip"
	"lane/internal/speed"
	"lane/internal/steady"
	"lane/internal/sup"
	"lane/internal/ui"
)

func cfgFlag(name string, args []string) (*flag.FlagSet, *string) {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	return fs, fs.String("c", defaultConfig, "config file")
}

func cmdRun(args []string) {
	fs, cp := cfgFlag("run", args)
	// Not at once: an updater of v1.2.0 may still put its own version back, which
	// reads the secrets from the config itself.
	wd := fs.Duration("watchdog", watchdogTime, "systemd restarts the service after hanging this long")
	after := fs.Duration("secure-after", 10*time.Minute, "move the secrets of an old config to their own file after running this long")
	fs.Parse(args)
	if !ops.IsRoot() {
		die("fastlane run needs root (TUN devices, routes)")
	}
	f, err := config.Load(*cp)
	if err != nil {
		die("cannot read %s: %v (run `fastlane setup` first)", *cp, err)
	}
	ctx, stop := sigctx()
	defer stop()
	if !f.NoTune {
		if ch := ops.TuneNetwork(); len(ch) > 0 {
			log.Printf("network tuning for long, lossy links: %s (disable with \"no_tune\": true)", strings.Join(ch, ", "))
		}
	}
	// Little of the memory lives long: collect less often while there is room.
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(400)
	}
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(ops.MemoryLimit())
	}
	raw.Cleanup() // rules of a run that was killed
	realip.Cleanup()
	carrier.CleanLinks()
	steady.Cleanup()
	switch f.Role {
	case "exit":
		warnRisky(f, log.Printf)
		go secureLater(ctx, *after, f, func() error { return config.Secure(*cp) })
		runExit(ctx, *cp, *wd)
	case "entry":
		runEntry(ctx, *cp, f, *after, *wd)
	default:
		die("config has no role")
	}
}

func secureLater(ctx context.Context, d time.Duration, f *config.File, secure func() error) {
	if f.Schema >= config.SchemaSecrets {
		return
	}
	select {
	case <-ctx.Done():
		return
	case <-time.After(d):
	}
	if err := secure(); err != nil {
		log.Printf("moving the secrets out of the config: %v", err)
		return
	}
	log.Printf("the keys and passwords moved from the config to a file of their own")
}

// runExit restarts the server on SIGHUP so new invites take effect.
func runExit(ctx context.Context, path string, wd time.Duration) {
	defer restorePing() // a stopped exit answers ping again
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	var stopping atomic.Int64 // since when the carriers have been stopping for a reload
	go watchdog(ctx, wd, func() string {
		if t := stopping.Load(); t != 0 && time.Since(time.Unix(t, 0)) > 2*time.Minute {
			return "the carriers do not stop for a reload"
		}
		return ""
	})
	real := realip.New(log.Printf)
	defer real.Close()
	var s *config.Server
	keep := steady.NewExit(filepath.Join(statusDir, "ways.json"), log.Printf)
	defer keep.Close()
	go keep.Run(ctx)
	agent := manage.NewAgent(path, log.Printf)
	ask := func(via config.Carrier, pin, op string, in json.RawMessage) (any, bool, error) {
		if op != steady.Op {
			return agent.Handle(via, pin, op, in)
		}
		_, entry, err := carrier.Addrs(via.Subnet)
		if err != nil || via.NoClientAddress() != "" {
			return steady.Answer{}, true, err
		}
		a, err := keep.Handle("fs"+via.Short, entry, pin)
		return a, true, err
	}
	for ctx.Err() == nil {
		f, err := config.Load(path)
		switch {
		case err == nil && f.Server != nil:
			s = f.Server
		case s == nil:
			die("bad config %s: %v", path, err)
		default:
			log.Printf("bad config %s: %v; keeping the one in use", path, err)
		}
		sctx, cancel := context.WithCancel(ctx)
		prepareExit(sctx, s)
		if err := real.Configure(s.RealIP, s.Index, 22, speed.Port); err != nil {
			// without the rules nothing would check the sources
			log.Printf("clients' own addresses stay off, the rules do not load: %v", err)
			off := *s
			off.RealIP = false
			s = &off
			real.Configure(false, s.Index)
		}
		done := make(chan error, 1)
		index := s.Index
		keep.Configure(*s)
		live := carrier.NewLive(*s, real, ask, log.Printf)
		agent.Attach(s, live, func(l []config.ServerCarrier) { answerPings(sctx, index, l) })
		go func() { done <- live.Run(sctx) }()
		select {
		case <-hup:
			log.Printf("SIGHUP: reloading configuration")
			stopping.Store(time.Now().Unix())
			agent.Detach()
			cancel()
			<-done
			stopping.Store(0)
			time.Sleep(500 * time.Millisecond)
		case err := <-done:
			agent.Detach()
			cancel()
			if ctx.Err() == nil {
				log.Printf("server stopped: %v; restarting in 5s", err)
				select {
				case <-time.After(5 * time.Second):
				case <-ctx.Done():
				}
			}
		case <-ctx.Done():
			cancel()
			<-done
		}
	}
}

func exitNAT(s *config.Server) error {
	return ops.Masquerade("fastlane_exit", "", fmt.Sprintf(`ip saddr 10.77.%d.0/24 oifname != "fs*" masquerade`, s.Index))
}

// entryNAT hides every address behind the tunnel's, except that of a client whose
// port passes it on: the table of the forwarded ports decides about those.
func entryNAT() error {
	return ops.Masquerade("fastlane_entry", "", fmt.Sprintf(`oifname "fl*" ct mark & 0x%08x != 0x%08x masquerade`, uint32(realip.MarkMask), realip.Mark))
}

func prepareExit(ctx context.Context, s *config.Server) {
	if s.NAT {
		ops.Sysctl("net.ipv4.ip_forward", "1")
		out := s.OutIface
		if out == "" {
			out = ops.DefaultIface()
		}
		if err := exitNAT(s); err != nil {
			log.Printf("nat: %v", err)
		}
	}
	pings.off = false // the responder of the run before is gone
	answerPings(ctx, s.Index, s.Carriers)
}

var pings struct {
	sync.Mutex
	off  bool // a responder runs
	stop context.CancelFunc
}

// answerPings keeps the kernel from answering pings while there are ICMP
// carriers, which do it themselves. Pings through the tunnels (to the exit's
// tunnel addresses) are still answered, by EchoResponder.
func answerPings(ctx context.Context, index int, l []config.ServerCarrier) {
	pings.Lock()
	defer pings.Unlock()
	icmp := slices.ContainsFunc(l, func(c config.ServerCarrier) bool { return c.Wire == "icmp" && !c.Off })
	switch {
	case ctx.Err() != nil:
	case icmp && !pings.off:
		if pingOffBefore == "" {
			pingOffBefore = originalPing()
		}
		ops.Sysctl(icmpIgnore, "1")
		ctx, pings.stop = context.WithCancel(ctx)
		pings.off = true
		go ops.EchoResponder(ctx, netip.MustParsePrefix(fmt.Sprintf("10.77.%d.0/24", index)), log.Printf)
	case !icmp && pingOffBefore != "":
		// the ICMP carriers were removed: answer pings again
		if pings.off {
			pings.stop()
			pings.off = false
		}
		restorePing()
		pingOffBefore = ""
	}
}

const icmpIgnore = "net.ipv4.icmp_echo_ignore_all"

// pingOffBefore is the value icmp_echo_ignore_all had before FastLane turned
// it on ("" while FastLane hasn't touched it); restorePing puts it back.
var pingOffBefore string

func restorePing() {
	if pingOffBefore != "" {
		ops.Sysctl(icmpIgnore, pingOffBefore)
		os.Remove(pingSaved)
	}
}

// pingSaved keeps the original value across a crash (the next start would
// otherwise see FastLane's own "1"); /run is emptied on reboot, like sysctls.
var pingSaved = statusDir + "/ping_before"

func originalPing() string {
	if b, err := os.ReadFile(pingSaved); err == nil {
		if v := strings.TrimSpace(string(b)); v == "0" || v == "1" {
			return v
		}
	}
	v := readSysctl(icmpIgnore)
	os.MkdirAll(statusDir, 0o755)
	os.WriteFile(pingSaved, []byte(v+"\n"), 0o644)
	return v
}

func readSysctl(k string) string {
	b, err := os.ReadFile("/proc/sys/" + strings.ReplaceAll(k, ".", "/"))
	if err != nil {
		return "0"
	}
	return strings.TrimSpace(string(b))
}

func runEntry(ctx context.Context, path string, f *config.File, secureAfter, wd time.Duration) {
	ops.Sysctl("net.ipv4.ip_forward", "1")
	ops.Sysctl("net.ipv4.conf.all.rp_filter", "2")
	if err := entryNAT(); err != nil {
		log.Printf("nat: %v", err)
	}
	ring := panel.NewRing(500)
	logf := func(f string, a ...any) {
		msg := config.Redact(fmt.Sprintf(f, a...))
		log.Print(msg)
		ring.Add(msg)
	}
	warnRisky(f, logf)
	m := panel.NewManager(path, statusDir, f, logf)
	go secureLater(ctx, secureAfter, f, m.Secure)
	m.Start(ctx)
	go watchdog(ctx, wd, m.Stuck)
	go func() {
		if err := m.ServeNode(ctx, nodeSock); err != nil {
			logf("the agent of this server cannot reach the service: %v", err)
		}
	}()
	if p := f.Client.Panel; p != nil && p.Listen != "" {
		ps := &panel.Server{M: m, Logs: ring, Cfg: *p, Version: version}
		go func() {
			scheme := "http"
			if p.CertPEM != "" {
				scheme = "https"
			}
			logf("web panel on %s://%s", scheme, p.Listen)
			if err := ps.Serve(ctx); err != nil {
				logf("panel: %v", err)
			}
		}()
	}
	<-ctx.Done()
	m.Wait()
	steady.Cleanup()
}

// oneLine fits a note, which may hold the output of a helper, into a table.
func oneLine(s string, n int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return string(r)
}

func cmdStatus(args []string) {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "print JSON")
	fs.Parse(args)
	st, err := sup.ReadStatus(statusDir)
	if err != nil || len(st) == 0 {
		die("no status in %s (is `fastlane run` active on this host?)", statusDir)
	}
	if *asJSON {
		b, _ := json.MarshalIndent(st, "", "  ")
		fmt.Println(string(b))
		return
	}
	for _, s := range st {
		since := "-"
		if s.Active == "" {
			s.Active = "none"
		} else {
			since = s.Since.Format("01-02 15:04")
		}
		fmt.Printf("\n%s%s%s  (%s)   active: %s%s%s  since %s  switches: %d\n", ui.Bold, s.Exit, ui.Reset, s.Host, ui.Green, s.Active, ui.Reset, since, s.Switches)
		rows := [][]string{{"carrier", "state", "rtt", "loss", "down", "up", "checked", "note"}}
		for _, c := range s.Carriers {
			state := ui.Red + "down" + ui.Reset
			if c.Up {
				state = ui.Green + "up" + ui.Reset
			}
			switch c.Rating() {
			case sup.Weak:
				state = ui.Yel + "weak" + ui.Reset
			case sup.Cut:
				state = ui.Red + "cut" + ui.Reset
			}
			if c.Blocked {
				state = ui.Yel + "off" + ui.Reset
			}
			if c.Name == s.Active {
				state += " *"
			}
			if c.Name == s.Pinned {
				state += " (pinned)"
			}
			up := "-" // the automatic tests only download; the panel measures both
			if c.UpMbps > 0 {
				up = fmt.Sprintf("%.1f", c.UpMbps)
			}
			rows = append(rows, []string{c.Name, state, fmt.Sprintf("%.0fms", c.RTTms), fmt.Sprintf("%.0f%%", c.LossPct),
				fmt.Sprintf("%.1f", c.DownMbps), up, c.CheckedAt.Format("15:04:05"), oneLine(wayNote(c), 110)})
		}
		ui.Table(rows)
	}
}

// wayNote is the note of a carrier, and what it has to do with a link.
func wayNote(c sup.CState) string {
	switch {
	case c.Link() && c.Note == "":
		return "a link: it only carries engines"
	case c.Way == config.WayLink && c.Note == "":
		return "over " + c.Over
	case c.Way == config.WayPublic && c.Note == "":
		if c.WayNote != "" {
			return "over the public address: " + c.Over + " does not work (" + c.WayNote + ")"
		}
		return "over the public address, not " + c.Over
	}
	return c.Note
}
