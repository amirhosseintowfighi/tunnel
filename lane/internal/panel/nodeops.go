package panel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"

	"golang.org/x/sys/unix"

	"lane/internal/config"
	"lane/internal/node"
)

// What the agent of this server (fastlane node) may ask of the running entry. An
// entry keeps its configuration in memory, so nobody else can change the file.
// The same operations serve the center when it is this panel itself.

// NodeOp does one of them.
func (m *Manager) NodeOp(ctx context.Context, op string, in any) (any, error) {
	switch v := in.(type) {
	case *node.ExitAddIn:
		e, err := config.DecodeInvite(v.Invite)
		if err != nil {
			return nil, err
		}
		for _, x := range m.Client().Exits {
			if x.ID.CertPin != e.ID.CertPin {
				continue
			}
			if x.Name != v.Name {
				return nil, fmt.Errorf("this tunnel is here already, as %s", x.Name)
			}
			return node.Made{}, nil
		}
		e.Name = v.Name
		return node.Made{Made: true}, m.AddExit(e)
	case *node.RemoveIn:
		x, ok := m.exitCfg(v.Name)
		if !ok {
			return node.Text{Text: "it is not there"}, nil
		}
		if v.Pin != "" && x.ID.CertPin != v.Pin {
			return nil, fmt.Errorf("%s is another exit now", v.Name)
		}
		return node.Text{Text: "removed"}, m.RemoveExit(v.Name)
	case *node.NameIn:
		if op != node.OpExitState {
			break
		}
		for _, x := range m.Exits() {
			if x.Name != v.Name {
				continue
			}
			s := node.ExitState{Health: x.Health}
			for _, c := range x.Carriers {
				if c.Up {
					s.Up = append(s.Up, c.Name)
				} else if !c.Link() {
					s.Down = append(s.Down, c.Name)
				}
			}
			return s, nil
		}
		return nil, fmt.Errorf("no exit %q", v.Name)
	case *node.PathIn:
		var out []string
		failed := 0
		for _, e := range m.Client().Exits {
			if e.Disabled || v.Exit != "" && e.Name != v.Exit {
				continue
			}
			r, err := m.PathTest(ctx, e.Name, v.Kind, v.Port, false)
			if err != nil {
				failed++
				out = append(out, e.Name+": "+err.Error())
				continue
			}
			out = append(out, e.Name+": "+r.Verdict)
		}
		if len(out) == 0 {
			return nil, errors.New("no such exit")
		}
		if failed == len(out) {
			return nil, errors.New(strings.Join(out, "; "))
		}
		return node.Text{Text: strings.Join(out, "; ")}, nil
	}
	return nil, errors.New("the entry cannot do this")
}

// ServeNode answers the agent on a socket that only root may use.
func (m *Manager) ServeNode(ctx context.Context, path string) error {
	os.Remove(path) // of a run that was killed
	l, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		l.Close()
		return err
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		op := strings.TrimPrefix(r.URL.Path, "/")
		var v, out any
		if err == nil {
			v, err = node.Read(op, json.RawMessage(raw))
		}
		if err == nil {
			out, err = m.NodeOp(r.Context(), op, v)
		}
		if err != nil {
			errOut(w, 400, err)
			return
		}
		m.logf("[node] %s", op)
		jsonOut(w, 200, out)
	})}
	go func() { <-ctx.Done(); srv.Close() }()
	if err := srv.Serve(rootOnly{l, os.Geteuid()}); ctx.Err() == nil {
		return err
	}
	return nil
}

// rootOnly drops connections of other users: between making the socket and its
// chmod there is a moment.
type rootOnly struct {
	net.Listener
	uid int
}

func (l rootOnly) Accept() (net.Conn, error) {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		if rc, err := c.(*net.UnixConn).SyscallConn(); err == nil {
			ok := false
			rc.Control(func(fd uintptr) {
				u, err := unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
				ok = err == nil && int(u.Uid) == l.uid
			})
			if ok {
				return c, nil
			}
		}
		c.Close()
	}
}

// CallNode is the agent's side of ServeNode.
func CallNode(ctx context.Context, path, op string, in any) (json.RawMessage, error) {
	c := &http.Client{Transport: &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "unix", path)
	}}}
	b, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", "http://node/"+op, strings.NewReader(string(b)))
	if err != nil {
		return nil, err
	}
	r, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("the FastLane service of this server does not answer: %w", err)
	}
	defer r.Body.Close()
	out, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if r.StatusCode != 200 {
		var e struct{ Error string }
		json.Unmarshal(out, &e)
		return nil, errors.New(or(e.Error, r.Status))
	}
	return out, nil
}

// local is the panel's own server as the end of a tunnel.
type local struct{ m *Manager }

func (l local) Do(ctx context.Context, op string, in, out any) error {
	raw, err := json.Marshal(in)
	if err != nil {
		return err
	}
	v, err := node.Read(op, raw)
	if err != nil {
		return err
	}
	o, err := l.m.NodeOp(ctx, op, v)
	if err != nil || out == nil {
		return err
	}
	if raw, err = json.Marshal(o); err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}
