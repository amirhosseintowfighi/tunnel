// Package fleettest is a fake SSH server for tests.
package fleettest

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"golang.org/x/crypto/ssh"
)

// Server is an SSH server that really runs the commands, here, and can cut the
// connection: before the command, after it, or in the middle of its input.
type Server struct {
	Addr, Line string                               // where, and its host key
	Password   string                               // of anybody
	Cut        atomic.Pointer[func(n int64) string] // what goes wrong with call n: "", before, after, input
	Calls      atomic.Int64
	Home       string // for .ssh/authorized_keys

	cfg *ssh.ServerConfig
	bin string
}

// New starts one on a port of 127.0.0.1.
func New(t *testing.T) *Server {
	t.Helper()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	sg, _ := ssh.NewSignerFromKey(priv)
	s := &Server{Password: "root-pass", Home: t.TempDir(), Line: strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sg.PublicKey())))}
	cfg := &ssh.ServerConfig{
		PasswordCallback: func(_ ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
			if string(p) != s.Password {
				return nil, errors.New("no")
			}
			return nil, nil
		},
		PublicKeyCallback: func(_ ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
			b, _ := os.ReadFile(filepath.Join(s.Home, ".ssh/authorized_keys"))
			for len(b) > 0 {
				p, _, _, rest, err := ssh.ParseAuthorizedKey(b)
				if err != nil {
					break
				}
				if bytes.Equal(p.Marshal(), k.Marshal()) {
					return nil, nil
				}
				b = rest
			}
			return nil, errors.New("no")
		}}
	cfg.AddHostKey(sg)
	// The commands run as whoever runs the test, who is root as far as they see.
	s.bin = t.TempDir()
	for n, b := range map[string]string{"id": "echo 0", "getent": "echo root:x:0:0:root:" + s.Home + ":/bin/sh", "nft": ":",
		"systemd-run": `while [ "$1" != sh ]; do shift; done; setsid "$@" > /dev/null 2>&1 < /dev/null &`} {
		if err := os.WriteFile(filepath.Join(s.bin, n), []byte("#!/bin/sh\n"+b+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	s.cfg = cfg
	s.Addr = s.Also(t, "127.0.0.1:0")
	return s
}

// Also makes the same server answer at another address.
func (s *Server) Also(t *testing.T, addr string) string {
	t.Helper()
	l, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go s.serve(c, s.cfg)
		}
	}()
	return l.Addr().String()
}

func (s *Server) serve(raw net.Conn, cfg *ssh.ServerConfig) {
	defer raw.Close()
	sc, chans, reqs, err := ssh.NewServerConn(raw, cfg)
	if err != nil {
		return
	}
	defer sc.Close()
	go ssh.DiscardRequests(reqs)
	for nc := range chans {
		ch, rq, err := nc.Accept()
		if err != nil {
			return
		}
		for r := range rq {
			if r.Type != "exec" {
				r.Reply(false, nil)
				continue
			}
			r.Reply(true, nil)
			n, how := s.Calls.Add(1), ""
			if f := s.Cut.Load(); f != nil {
				how = (*f)(n)
			}
			if how == "before" {
				return
			}
			cmd := exec.Command("/bin/sh", "-c", string(r.Payload[4:]))
			cmd.Env = append(os.Environ(), "HOME="+s.Home, "PATH="+s.bin+":"+os.Getenv("PATH"), "SSH_CLIENT="+strings.Join(strings.Split(raw.RemoteAddr().String(), ":"), " ")+" 22")
			cmd.Stdin, cmd.Stdout, cmd.Stderr = ch, ch, ch.Stderr()
			if how == "input" { // half of it arrives, then the end of the file
				b := make([]byte, 100)
				k, _ := ch.Read(b)
				cmd.Stdin = bytes.NewReader(b[:k/2])
			}
			err := cmd.Run()
			if how != "" {
				return
			}
			code := 0
			if e := (*exec.ExitError)(nil); errors.As(err, &e) {
				code = e.ExitCode()
			}
			ch.SendRequest("exit-status", false, binary.BigEndian.AppendUint32(nil, uint32(code)))
			ch.Close()
		}
	}
}
