package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	mrand "math/rand/v2"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"lane/internal/backup"
	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/fleet"
	"lane/internal/health"
	"lane/internal/node"
	"lane/internal/ops"
	"lane/internal/panel"
	"lane/internal/safehttp"
	"lane/internal/update"
)

// nodeOps does what the panel asks this server for. Its parameters were checked
// by node.Read; none of them is ever part of a shell command.
type nodeOps struct {
	cfg, sock string
}

// shHere runs the fixed script that reads the state of a server.
type shHere struct{}

func (shHere) Run(ctx context.Context, script string, args []string, _ []byte) ([]byte, error) {
	return exec.CommandContext(ctx, "sh", append([]string{"-c", script, "sh"}, args...)...).Output()
}

func (n *nodeOps) status(ctx context.Context) (h node.Hello) {
	h.Version = version
	st, err := fleet.ReadStatus(ctx, shHere{})
	if err != nil {
		st.Hostname, _ = os.Hostname()
	}
	if st.Version == "" {
		st.Version = version
	}
	st.Role = ""
	if f, err := config.Load(n.cfg); err == nil {
		st.Role = f.Role
		switch {
		case f.Client != nil:
			for _, e := range f.Client.Exits {
				h.Exits = append(h.Exits, e.Name)
			}
		case f.Server != nil:
			h.Index, h.Host = f.Server.Index, f.Server.Host
			for _, c := range f.Server.Clients {
				h.Clients = append(h.Clients, c.Name)
			}
		}
	}
	h.Status = st
	return h
}

func (n *nodeOps) do(ctx context.Context, op string, in any, l *node.Link, say func(string)) (any, error) {
	switch v := in.(type) {
	case *node.LogsIn:
		out, err := exec.CommandContext(ctx, "journalctl", "-u", "fastlane", "-n", strconv.Itoa(v.Lines), "--no-pager", "-o", "short-iso").Output()
		if err != nil {
			return nil, fmt.Errorf("journalctl: %w", err)
		}
		if len(out) > 256<<10 {
			out = out[len(out)-256<<10:]
		}
		return node.Text{Text: config.Redact(strings.ToValidUTF8(string(out), "?"))}, nil
	case *node.UpdateIn:
		return n.update(ctx, v.Version, l, say)
	case *node.RepairIn:
		args := []string{"repair", "-y", "-by", "panel", "-c", n.cfg}
		if len(v.Only) > 0 {
			args = append(args, "-only", strings.Join(v.Only, ","))
		}
		return nil, self(ctx, say, args...)
	case *node.BackupIn:
		f, err := config.Load(n.cfg)
		if err != nil {
			return nil, err
		}
		b, err := backup.Encrypt(backup.Plain(*f, version), v.Pass)
		return node.Archive{Data: b}, err
	case *node.RestoreIn:
		return n.restore(v, say)
	case *node.ExitSetupIn:
		return n.exitSetup(v, say)
	case *node.InviteIn:
		return n.inviteAdd(v)
	case *node.InviteRemoveIn:
		return n.inviteRemove(v, say)
	case *node.ExitAddIn, *node.RemoveIn, *node.PathIn, *node.NameIn:
		return panel.CallNode(ctx, n.sock, op, v)
	}
	switch op {
	case node.OpDoctor:
		out, runErr := selfOut(ctx, "doctor", "-json", "-c", n.cfg) // it exits with 1 when something is broken
		r, err := health.Parse(out)
		if err != nil {
			return nil, fmt.Errorf("the check did not run: %w", errors.Join(runErr, err))
		}
		for i := range r.Checks {
			r.Checks[i].Text, r.Checks[i].Fix = config.Redact(r.Checks[i].Text), config.Redact(r.Checks[i].Fix)
		}
		text := "all is well"
		if r.Bad+r.Warn > 0 {
			text = fmt.Sprintf("%d broken, %d to look at", r.Bad, r.Warn)
		}
		return struct {
			Text   string
			Report health.Report
		}{text, r}, nil
	case node.OpRollback:
		bin, err := os.Executable()
		if err != nil {
			return nil, err
		}
		if v, err := update.CheckPrev(bin); err != nil {
			return nil, err
		} else if !node.HasAgent(v) {
			return nil, fmt.Errorf("the earlier version is %s, which the panel cannot look after; on the server: sudo fastlane update -rollback", v)
		}
		return nil, self(ctx, say, "update", "-rollback")
	case node.OpRestart:
		if err := systemctl("restart", "fastlane"); err != nil {
			return nil, err
		}
		return node.Text{Text: "restarted"}, healthy()
	case node.OpTune:
		ch := ops.TuneNetwork()
		if len(ch) == 0 {
			return node.Text{Text: "nothing to change"}, nil
		}
		return node.Text{Text: "changed: " + strings.Join(ch, ", ")}, nil
	}
	return nil, errors.New("this version cannot do that")
}

// ---- this program in another process --------------------------------------------------

// selfCmd runs this program outside of the agent's unit: an update must not be
// cut in the middle when the agent is stopped.
func selfArgs(args ...string) ([]string, error) {
	bin, err := os.Executable()
	if err != nil {
		return nil, err
	}
	argv := append([]string{bin}, args...)
	if p, err := exec.LookPath("systemd-run"); err == nil {
		if st, err := os.Stat("/run/systemd/system"); err == nil && st.IsDir() {
			argv = append([]string{p, "--quiet", "--collect", "--wait", "--pipe"}, argv...)
		}
	}
	return argv, nil
}

func selfOut(ctx context.Context, args ...string) ([]byte, error) {
	argv, err := selfArgs(args...)
	if err != nil {
		return nil, err
	}
	return exec.CommandContext(ctx, argv[0], argv[1:]...).Output()
}

// self runs it and passes on what it prints. The last line explains a failure.
func self(ctx context.Context, say func(string), args ...string) error {
	argv, err := selfArgs(args...)
	if err != nil {
		return err
	}
	c := exec.Command(argv[0], argv[1:]...) // not ended with the agent
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	r, w := io.Pipe()
	c.Stdout, c.Stderr = w, w
	if err := c.Start(); err != nil {
		return err
	}
	last := make(chan string, 1)
	go func() {
		text := ""
		sc := bufio.NewScanner(r)
		for sc.Scan() {
			if s := strings.TrimSpace(fleet.Clean(config.Redact(sc.Text()))); s != "" {
				text = s
				say(s)
			}
		}
		io.Copy(io.Discard, r)
		last <- text
	}()
	err = c.Wait()
	w.Close()
	if text := <-last; err != nil {
		return errors.New(text)
	}
	return nil
}

// ---- operations ------------------------------------------------------------------------

// update installs a release. If this server cannot download it, the panel hands
// it over. Either way "fastlane update" checks the signature, and goes back if
// the service does not stay up.
func (n *nodeOps) update(ctx context.Context, v string, l *node.Link, say func(string)) (any, error) {
	// not in /tmp: the agent has one of its own, which the update does not see
	if old, err := filepath.Glob(panel.DataDir + "/node-update-*"); err == nil {
		for _, o := range old { // of a run that was killed
			os.RemoveAll(o)
		}
	}
	dir, err := os.MkdirTemp(panel.DataDir, "node-update-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	arch := runtime.GOARCH
	say("downloading " + v)
	c := &http.Client{Timeout: 30 * time.Minute, CheckRedirect: safehttp.Redirects(5)}
	names, err := update.Mirror(ctx, c, v, arch, dir)
	if err != nil {
		say("from GitHub: " + err.Error())
		say("getting it from the panel")
		var err2 error
		if names, err2 = update.MirrorFrom(ctx, l.Client, l.Base+"/release/"+arch, v, arch, dir); err2 != nil {
			return nil, fmt.Errorf("neither GitHub (%v) nor the panel (%w) gives the release", err, err2)
		}
	}
	return nil, self(ctx, say, "update", "-y", "-file", filepath.Join(dir, names[len(names)-1]))
}

// serviceOn says whether the service of the tunnels is installed here.
func serviceOn() bool { _, err := os.Stat(unitPath); return err == nil }

// put replaces the configuration and starts the service with it. If that does
// not stay up, all is as it was.
func (n *nodeOps) put(f *config.File, say func(string)) error {
	old, err := config.Load(n.cfg)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if old == nil {
		if err := os.MkdirAll(filepath.Dir(n.cfg), 0o755); err != nil {
			return err
		}
		err := f.Save(n.cfg)
		if err == nil {
			say("installing the service")
			err = putService(n.cfg)
		}
		if err != nil {
			for _, p := range config.Files(n.cfg) {
				os.Remove(p)
			}
		}
		return err
	}
	if err := old.Save(n.cfg + ".bak"); err != nil {
		return fmt.Errorf("cannot keep a copy of the current config: %w", err)
	}
	systemctl("stop", "fastlane") // it may write the config
	back := func(cause error) error {
		err := old.Save(n.cfg)
		if err == nil {
			err = systemctl("restart", "fastlane")
		}
		if err != nil {
			return fmt.Errorf("%w; going back failed too: %w", cause, err)
		}
		return fmt.Errorf("%w; the configuration from before is back", cause)
	}
	if err := f.Save(n.cfg); err != nil {
		return back(err)
	}
	if !serviceOn() {
		say("installing the service")
		if err := putService(n.cfg); err != nil {
			return back(err)
		}
		return nil
	}
	say("restarting the service")
	if err := systemctl("restart", "fastlane"); err != nil {
		return back(err)
	}
	if err := healthy(); err != nil {
		return back(err)
	}
	return nil
}

func (n *nodeOps) restore(in *node.RestoreIn, say func(string)) (any, error) {
	cur, err := config.Load(n.cfg)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	schema := config.SchemaSecrets
	if cur != nil {
		schema = cur.Schema
	}
	f, err := backup.Open(in.Data, in.Pass, schema)
	if err != nil {
		return nil, err
	}
	if cur != nil && cur.Role != f.Role {
		return nil, fmt.Errorf("this server is an %s; the backup is of an %s", cur.Role, f.Role)
	}
	if err := n.put(f, say); err != nil {
		return nil, err
	}
	return node.Text{Text: "restored"}, nil
}

// easy are the carriers that an exit gets without questions: recommended, no
// warning, no extra program, no address of the other side needed, and they work
// on this server.
func easy(host string, idx int) (l []config.ServerCarrier, err error) {
	taken := map[string]bool{}
	for _, t := range config.Catalog {
		c := config.ServerCarrier{Carrier: config.Carrier{Name: t.Name, Short: t.Short, Proto: t.Proto, Wire: t.Wire, Port: t.Port, Sealed: true, Secret: "made below"}}
		if !t.Recommended || t.NeedsEntryIP || t.NeedsV6 || t.NeedsBinary != "" || c.Risk() != "" || carrier.Preflight(t.Proto, t.Wire) != nil {
			continue
		}
		c.Sealed, c.Secret = false, ""
		if t.RandomPort {
			c.Port = 20000 + mrand.IntN(40000)
		}
		if t.Wire != "dns" && slices.ContainsFunc(carrier.Ports(c.Carrier), func(p int) bool { return taken[carrier.PortKey(c.Carrier, p)] }) {
			continue // those on port 53 share it
		}
		for _, p := range carrier.Ports(c.Carrier) {
			taken[carrier.PortKey(c.Carrier, p)] = true
		}
		slot := len(l)
		c.Subnet = carrier.SubnetFor(idx, slot)
		if err := carrier.Make(&c, carrier.Spec{Template: t.Name, SNI: "www.example.com"}, host, idx); err != nil {
			return nil, fmt.Errorf("%s: %w", t.Name, err)
		}
		if t.Wire == "icmp" {
			c.ICMPID = uint16(0x5200 + slot)
		}
		l = append(l, c)
	}
	if len(l) == 0 {
		return nil, errors.New("no carrier works on this server")
	}
	return l, nil
}

func (n *nodeOps) exitSetup(in *node.ExitSetupIn, say func(string)) (any, error) {
	if f, err := config.Load(n.cfg); err == nil {
		if f.Server != nil && f.Server.Host == in.Host && f.Server.Index == in.Index {
			return node.Text{Text: "it is that exit already"}, nil
		}
		return nil, fmt.Errorf("this server is set up already, as an %s", f.Role)
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	l, err := easy(in.Host, in.Index)
	if err != nil {
		return nil, err
	}
	f := config.New("exit")
	f.Server = &config.Server{Host: in.Host, Index: in.Index, Bind: "0.0.0.0", NAT: true, OutIface: ops.DefaultIface(), Carriers: l}
	if err := n.put(f, say); err != nil {
		return nil, err
	}
	var names []string
	for _, c := range l {
		names = append(names, c.Name)
	}
	return node.Text{Text: "exit " + strconv.Itoa(in.Index) + " with " + strings.Join(names, ", ")}, nil
}

func (n *nodeOps) exit() (*config.File, error) {
	f, err := config.Load(n.cfg)
	if err != nil {
		return nil, err
	}
	if f.Server == nil {
		return nil, errors.New("this server is not an exit")
	}
	return f, nil
}

// reload lets the exit read its configuration again, if it runs.
func reload() error {
	if systemctl("is-active", "--quiet", "fastlane") != nil {
		return errors.New("the service of the tunnels does not run")
	}
	return systemctl("reload", "fastlane")
}

func (n *nodeOps) inviteAdd(in *node.InviteIn) (any, error) {
	f, err := n.exit()
	if err != nil {
		return nil, err
	}
	s := f.Server
	others := len(s.Clients)
	if i := slices.IndexFunc(s.Clients, func(c config.Identity) bool { return c.Name == in.Name }); i >= 0 {
		return node.Invite{Invite: inviteFor(s, s.Clients[i]), Others: others - 1}, nil
	}
	id, err := newIdentity(in.Name)
	if err != nil {
		return nil, err
	}
	id.PublicIP = in.PublicIP
	if others > 0 && id.PublicIP == "" {
		id.PublicIP = s.Clients[0].PublicIP
	}
	old := slices.Clone(s.Clients)
	s.Clients = append(s.Clients, id)
	if err := f.Save(n.cfg); err != nil {
		return nil, err
	}
	if err := reload(); err != nil {
		s.Clients = old
		return nil, errors.Join(err, f.Save(n.cfg))
	}
	return node.Invite{Invite: inviteFor(s, id), Made: true, Others: others}, nil
}

func (n *nodeOps) inviteRemove(in *node.InviteRemoveIn, say func(string)) (any, error) {
	f, err := n.exit()
	if err != nil {
		return nil, err
	}
	s := f.Server
	i := slices.IndexFunc(s.Clients, func(c config.Identity) bool { return c.Name == in.Name })
	if i < 0 {
		return node.Text{Text: "it is not there"}, nil
	}
	text := "removed"
	if in.Unused {
		s.Clients = slices.Delete(slices.Clone(s.Clients), i, i+1)
	} else {
		renewed, _, err := revoke(s, i)
		if err != nil {
			return nil, err
		}
		if len(renewed) > 0 && len(s.Clients) > 0 {
			text = "removed; the other clients of this exit need a new invite for: " + strings.Join(renewed, ", ")
		}
	}
	if err := f.Save(n.cfg); err != nil {
		return nil, err
	}
	if err := reload(); err != nil {
		say(err.Error())
	}
	return node.Text{Text: text}, nil
}
