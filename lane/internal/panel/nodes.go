package panel

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"lane/internal/backup"
	"lane/internal/config"
	"lane/internal/node"
	"lane/internal/notify"
)

// Servers that connect to this panel by themselves (internal/node). This is the
// second way next to SSH (fleet.go): nothing has to be open on them, and the
// panel holds no login of theirs.

type nodeState struct {
	once   sync.Once
	c      *node.Center
	jobs   *node.Jobs
	listen chan struct{} // the port of its own changed
	err    string        // why that port does not work, with mu
	mu     sync.Mutex
	file   sync.Mutex // one release at a time is downloaded
}

func (s *Server) center() *node.Center {
	s.nodes.once.Do(func() {
		c := &node.Center{Logf: s.M.logf}
		c.Get = func() *config.NodeCenter { return s.panelCfg().Nodes }
		c.Edit = func(fn func(*config.NodeCenter) error) error {
			return s.editPanel(func(p *config.Panel) error {
				n := config.NodeCenter{}
				if p.Nodes != nil {
					n = *p.Nodes
					n.List = slices.Clone(n.List)
				}
				if err := fn(&n); err != nil {
					return err
				}
				p.Nodes = &n
				return nil
			})
		}
		c.Guard = func(ip string, failed bool) bool { return !s.throttled("node "+lockKey(ip), failed) }
		c.File = func(ctx context.Context, version, arch, name string) (string, error) {
			s.nodes.file.Lock()
			defer s.nodes.file.Unlock()
			dir, names, err := s.releaseFiles(ctx, version, arch)
			if err != nil {
				return "", err
			}
			if !slices.Contains(names, name) {
				return "", errors.New("no such file")
			}
			return filepath.Join(dir, name), nil
		}
		c.Ended = func(t node.Task) {
			switch t.Op {
			case node.OpExitState, node.OpLogs:
				return // many, and nothing changed
			}
			s.nodeAudit(t.By, fmt.Sprintf("node %s %s %s (command %s)", t.Op, t.Node, t.State, t.ID), t.Error)
		}
		s.nodes.listen = make(chan struct{}, 1)
		s.nodes.c = c
		s.nodes.jobs = &node.Jobs{C: c, Local: local{s.M}, Base: s.M.context, Done: func(j node.Job) {
			s.nodeAudit(j.By, fmt.Sprintf("node job %s %s %s (job %s)", j.Kind, j.What, j.State, j.ID), j.Error)
			s.M.logf("[node] job %s %s: %s %s", j.Kind, j.What, j.State, j.Error)
		}}
	})
	return s.nodes.c
}

func (s *Server) nodeAudit(who, action, failure string) {
	if s.audit == nil {
		return
	}
	s.audit.add(AuditEntry{T: time.Now().Unix(), Who: who, Action: strings.Join(strings.Fields(action), " "), Status: map[bool]int{true: 200, false: 500}[failure == ""], Detail: config.Redact(failure)})
}

// nodeLoop notices who is silent.
func (s *Server) nodeLoop(ctx context.Context) {
	c := s.center()
	off := map[string]bool{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
		for _, n := range c.Sweep(time.Now()) {
			off[n] = true
			s.M.logf("[node] %s is not connected any more", n)
			s.M.Note.Send(notify.Event{Kind: "server", Exit: n, To: "down", Text: "server " + n + " is not connected to the panel any more", TextFa: "سرور " + n + " دیگر به پنل وصل نیست"})
		}
		for n := range off {
			if c.State(n).Online {
				delete(off, n)
				s.M.Note.Send(notify.Event{Kind: "server", Exit: n, To: "up", Text: "server " + n + " is connected again", TextFa: "سرور " + n + " دوباره وصل شد"})
			}
		}
	}
}

// nodeListen serves the servers on a port of their own, if there is one: for a
// panel that listens on this server only, or without https.
func (s *Server) nodeListen(ctx context.Context) {
	c := s.center()
	for ctx.Err() == nil {
		addr := ""
		if n := c.Get(); n != nil {
			addr = n.Listen
		}
		say := ""
		var srv *http.Server
		if addr != "" {
			l, err := net.Listen("tcp", addr)
			if err != nil {
				say = err.Error()
				s.M.logf("[node] %v", err)
			} else {
				srv = &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if !c.Mine(r.TLS) {
						http.NotFound(w, r)
						return
					}
					c.ServeHTTP(w, r)
				})}
				tc := &tls.Config{MinVersion: tls.VersionTLS13, NextProtos: []string{"h2", "http/1.1"}, GetConfigForClient: c.TLS,
					GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) { return nil, errors.New("unknown name") }}
				srv.TLSConfig = tc
				go srv.Serve(tls.NewListener(l, tc))
				s.M.logf("[node] servers can connect on %s", addr)
			}
		}
		s.nodes.mu.Lock()
		s.nodes.err = say
		s.nodes.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-s.nodes.listen:
		}
		if srv != nil {
			srv.Close()
		}
	}
}

// NodeView is a server as the page shows it.
type NodeView struct {
	Name    string      `json:"name"`
	Joined  int64       `json:"joined"`
	Waiting int64       `json:"waiting,omitempty"` // its token is good until then
	Live    node.Live   `json:"live"`
	Last    []node.Task `json:"last"`
}

func (s *Server) nodeViews() []NodeView {
	out := []NodeView{}
	n := s.panelCfg().Nodes
	if n == nil {
		return out
	}
	for _, x := range n.List {
		v := NodeView{Name: x.Name, Joined: x.Joined, Last: []node.Task{}}
		if x.Pin != "" {
			v.Live = s.center().State(x.Name)
		}
		if x.JoinHash != "" && x.JoinPin == "" && x.JoinUntil > time.Now().Unix() {
			v.Waiting = x.JoinUntil
		}
		for _, t := range s.center().Tasks(x.Name, 30) {
			if t.Op != node.OpExitState && len(v.Last) < 5 {
				t.Log, t.Error = config.Redact(t.Log), config.Redact(t.Error)
				v.Last = append(v.Last, t)
			}
		}
		for _, l := range []*[]string{&v.Live.Hello.Allow, &v.Live.Hello.Ops, &v.Live.Hello.Exits, &v.Live.Hello.Clients} {
			if *l == nil {
				*l = []string{}
			}
		}
		out = append(out, v)
	}
	return out
}

// RemoveNode lets a server go: it is told to forget this panel, and its key is
// worth nothing here. If it is not there, that needs force.
func (s *Server) RemoveNode(ctx context.Context, name, by string, force bool) error {
	n := s.panelCfg().Nodes
	i := -1
	if n != nil {
		i = slices.IndexFunc(n.List, func(x config.Node) bool { return x.Name == name })
	}
	if i < 0 {
		return errors.New("no such server")
	}
	s.center()
	if s.nodes.jobs.Busy(name) {
		return errTask
	}
	if n.List[i].Pin != "" && !force {
		ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
		defer cancel()
		if err := s.center().Call(ctx, name, node.OpLeave, struct{}{}, nil, by, 35*time.Second); err != nil {
			return errUnreached{err}
		}
	}
	return s.center().Remove(name)
}

// ---- the center's identity, for another server that takes its place --------------------------

const centerKind = "fastlane-center"

type centerDoc struct {
	Kind   string            `json:"kind"`
	Center config.NodeCenter `json:"center"`
}

func exportCenter(n *config.NodeCenter, pass string) ([]byte, error) {
	if n == nil || n.CertPEM == "" {
		return nil, errors.New("no server has joined this panel yet")
	}
	if len(pass) < backup.MinPass {
		return nil, fmt.Errorf("use at least %d characters", backup.MinPass)
	}
	b, err := json.Marshal(centerDoc{centerKind, *n})
	if err != nil {
		return nil, err
	}
	return backup.Encrypt(b, pass)
}

// importCenter makes this panel the center that the file is of. Its servers find
// it at the addresses they know, or after "fastlane node move".
func (s *Server) importCenter(raw []byte, pass string, addrs []string) error {
	b, err := backup.Decrypt(raw, pass)
	if err != nil {
		return err
	}
	var d centerDoc
	if json.Unmarshal(b, &d) != nil || d.Kind != centerKind {
		return errors.New("this file is not the key of a center")
	}
	if _, err := tls.X509KeyPair([]byte(d.Center.CertPEM), []byte(d.Center.KeyPEM)); err != nil || d.Center.SNI == "" {
		return errors.New("this file is damaged")
	}
	if len(addrs) > 0 {
		d.Center.Addrs = addrs
	}
	if err := node.CheckAddrs(d.Center.Addrs); err != nil {
		return err
	}
	return s.center().Edit(func(n *config.NodeCenter) error {
		if len(n.List) > 0 && n.CertPEM != d.Center.CertPEM {
			return errors.New("this panel has servers of its own; remove them first, or they would be lost")
		}
		d.Center.Listen = n.Listen // belongs to the machine
		for i := range d.Center.List {
			d.Center.List[i].JoinHash, d.Center.List[i].JoinPin, d.Center.List[i].JoinUntil = "", "", 0
		}
		*n = d.Center
		return nil
	})
}
