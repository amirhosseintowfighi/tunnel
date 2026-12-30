package fleet

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// server is an SSH server that really runs the commands, here, and can cut the
// connection: before the command, after it, or in the middle of its input.
type server struct {
	addr, line string // where, and its host key
	password   string
	keys       sync.Map // accepted keys (fingerprints)
	cut        func(n int64) string
	calls      atomic.Int64
	home       string
}

func newServer(t *testing.T) *server {
	t.Helper()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	sg, _ := ssh.NewSignerFromKey(priv)
	s := &server{password: "root-pass", home: t.TempDir(), line: strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sg.PublicKey())))}
	cfg := &ssh.ServerConfig{
		PasswordCallback: func(_ ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
			if string(p) != s.password {
				return nil, errors.New("no")
			}
			return nil, nil
		},
		PublicKeyCallback: func(_ ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
			b, _ := os.ReadFile(filepath.Join(s.home, ".ssh/authorized_keys"))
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
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	s.addr = l.Addr().String()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go s.serve(c, cfg)
		}
	}()
	return s
}

func (s *server) serve(raw net.Conn, cfg *ssh.ServerConfig) {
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
			n, how := s.calls.Add(1), ""
			if s.cut != nil {
				how = s.cut(n)
			}
			if how == "before" {
				return
			}
			cmd := exec.Command("/bin/sh", "-c", string(r.Payload[4:]))
			cmd.Env = append(os.Environ(), "HOME="+s.home)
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

func fast(t *testing.T) {
	a, b, c, d := Base, pollEvery, pauses, chunk
	Base, pollEvery, pauses = t.TempDir(), 20*time.Millisecond, []time.Duration{1, 1, 1, 1, 1}
	t.Cleanup(func() { Base, pollEvery, pauses, chunk = a, b, c, d })
}

func enrolled(t *testing.T) (*server, Host) {
	fast(t)
	s := newServer(t)
	key, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	h := Host{Addr: s.addr, User: "root", HostKey: s.line, Key: key}
	if os.Geteuid() != 0 {
		t.Skip("needs root, as on a real server")
	}
	if err := Enroll(t.Context(), h, "root-pass"); err != nil {
		t.Fatal(err)
	}
	return s, h
}

func TestEnroll(t *testing.T) {
	s, h := enrolled(t)
	auth := filepath.Join(s.home, ".ssh/authorized_keys")
	b, _ := os.ReadFile(auth)
	if st, _ := os.Stat(auth); st.Mode().Perm() != 0o600 || !strings.HasPrefix(string(b), "restrict ssh-ed25519 ") {
		t.Fatalf("%v %q", st.Mode(), b)
	}
	// a line without its end, and the key only once
	os.WriteFile(auth, append([]byte("# mine"), '\n'), 0o600)
	os.WriteFile(auth, []byte("# mine"), 0o600)
	for range 2 {
		if err := Enroll(t.Context(), h, "root-pass"); err != nil {
			t.Fatal(err)
		}
	}
	if b, _ := os.ReadFile(auth); string(b[:7]) != "# mine\n" || strings.Count(string(b), "ssh-ed25519") != 1 {
		t.Fatalf("%q", b)
	}
	if err := Enroll(t.Context(), h, "wrong"); err == nil || !strings.Contains(err.Error(), "refused the password") {
		t.Fatal(err)
	}
	k2, _ := NewKey()
	h2 := h
	h2.Key = k2
	if err := Enroll(t.Context(), h2, ""); err == nil || !strings.Contains(err.Error(), "does not accept the panel's key") {
		t.Fatal(err)
	}
}

func TestHostKey(t *testing.T) {
	s, h := enrolled(t)
	line, err := Scan(t.Context(), s.addr)
	if err != nil || line != s.line {
		t.Fatalf("%q %v", line, err)
	}
	fp, _ := Fingerprint(line)
	other := newServer(t)
	for typed, ok := range map[string]bool{fp: true, " " + fp + "\n": true, line: true, line + " root@x": true, "1.2.3.4 " + line: true,
		"[1.2.3.4]:2222 " + other.line + "\n1.2.3.4 " + line: true, other.line: false, "": false, "SHA256:": false, "@revoked 1.2.3.4 " + line: false} {
		if SameKey(typed, line) != ok {
			t.Errorf("%q", typed)
		}
	}
	// another server at the address: neither the password nor a command reaches it
	h.Addr = other.addr
	n := other.calls.Load()
	if err := Enroll(t.Context(), h, "root-pass"); !errors.Is(err, ErrHostKey) {
		t.Fatal(err)
	}
	if _, err := Call(t.Context(), h, "true", nil, nil); !errors.Is(err, ErrHostKey) || other.calls.Load() != n {
		t.Fatal(err)
	}
	if _, err := Scan(t.Context(), "127.0.0.1:1"); err == nil {
		t.Fatal("nobody there")
	}
}

func TestArgumentsAreNotCommands(t *testing.T) {
	_, h := enrolled(t)
	for _, a := range []string{"$(touch /tmp/x)", "'; id; '", "a\nb", `\`, `"`, "-n", "", "`id`", "$HOME", "é ؟"} {
		out, err := h.Run(t.Context(), `printf '%s' "$1"`, []string{a}, nil)
		if err != nil || string(out) != a {
			t.Errorf("%q: %q %v", a, out, err)
		}
	}
	if _, err := h.Run(t.Context(), `echo why >&2; exit 3`, nil, nil); err == nil || err.Error() != "why" || temporary(err) {
		t.Fatal(err)
	}
}

func TestJobOverABadConnection(t *testing.T) {
	s, h := enrolled(t)
	mark := filepath.Join(t.TempDir(), "runs")
	how := []string{"input", "after", "before", ""}
	s.cut = func(n int64) string { return how[n%4] }
	var last string
	j, err := Do(t.Context(), h, func(l string) { last = l }, `echo one; sleep 0.3; echo "$1"; echo x >> "$2"; printf '\033[31mred\033[0m\n'`, "two words", mark)
	if err != nil || j.Log != "one\ntwo words\nred\n" || last != j.Log {
		t.Fatalf("%+v %v", j, err)
	}
	if b, _ := os.ReadFile(mark); string(b) != "x\n" {
		t.Fatalf("ran %d times", len(b)/2)
	}
	s.cut = nil
	if j, err = Do(t.Context(), h, nil, `echo no space; exit 4`); err == nil || err.Error() != "no space" || j.Code != 4 {
		t.Fatalf("%+v %v", j, err)
	}
	// the same id again: not run again
	n := s.calls.Load()
	for range 3 {
		if _, err := Start(t.Context(), h, "sameid", `echo x >> "$1"`, mark+"2"); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(300 * time.Millisecond)
	if b, _ := os.ReadFile(mark + "2"); string(b) != "x\n" || s.calls.Load() != n+3 {
		t.Fatalf("%q", b)
	}
}

func TestLostJob(t *testing.T) {
	_, h := enrolled(t)
	j, err := Start(t.Context(), h, "killed", `sleep 60`)
	if err != nil {
		t.Fatal(err)
	}
	d := filepath.Join(Base, "jobs/killed")
	for j.State != "running" {
		if err := j.Poll(t.Context(), h); err != nil {
			t.Fatal(err)
		}
	}
	pid, _ := os.ReadFile(filepath.Join(d, "pid"))
	n, _ := strconv.Atoi(strings.TrimSpace(string(pid)))
	if n < 2 || syscall.Kill(-n, syscall.SIGKILL) != nil {
		t.Fatalf("pid %q", pid)
	}
	time.Sleep(100 * time.Millisecond)
	if j.Poll(t.Context(), h); j.State != "lost" || j.Err() == nil {
		t.Fatalf("%+v", j)
	}
	if j = (&Job{ID: "never"}); j.Poll(t.Context(), h) != nil || j.State != "lost" {
		t.Fatalf("%+v", j)
	}
}

func TestUploadGoesOn(t *testing.T) {
	s, h := enrolled(t)
	chunk = 10000
	data := make([]byte, 95001)
	rand.Read(data)
	how := []string{"", "input", "after", "", "before"}
	s.cut = func(n int64) string { return how[n%5] }
	// stopped in the middle
	ctx, cancel := context.WithCancel(t.Context())
	err := Upload(ctx, h, "v1.2.3", "f.bin", bytes.NewReader(data), int64(len(data)), func(n int64) {
		if n >= 40000 {
			cancel()
		}
	})
	if err == nil {
		t.Fatal("not stopped")
	}
	first := int64(-1)
	if err := Upload(t.Context(), h, "v1.2.3", "f.bin", bytes.NewReader(data), int64(len(data)), func(n int64) {
		if first < 0 {
			first = n
		}
	}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(Base, "files/v1.2.3/f.bin")); !bytes.Equal(got, data) || first < 40000 {
		t.Fatalf("%d bytes, went on at %d", len(got), first)
	}
	for _, bad := range []string{"../x", "/etc/passwd", ".hidden", "a b", "a;b"} {
		if Upload(t.Context(), h, "v1.2.3", bad, bytes.NewReader(nil), 0, nil) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// release makes a signed release whose installer and program are scripts.
func release(t *testing.T, version string) (Release, map[string][]byte) {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
	f := map[string][]byte{fmt.Sprintf("fastlane-%s-linux-%s.tar.gz", version, runtime.GOARCH): []byte("the archive"), "install.sh": []byte("echo installing $1\n")}
	var sums string
	for n, b := range f {
		sums += fmt.Sprintf("%x  %s\n", sha256.Sum256(b), n)
	}
	h := sha256.Sum256([]byte(sums))
	sig, _ := ecdsa.SignASN1(rand.Reader, k, h[:])
	f["SHA256SUMS"], f["SHA256SUMS.sig"] = []byte(sums), []byte(base64.StdEncoding.EncodeToString(sig))
	return Release{Version: version, Base: "https://127.0.0.1:1", Key: string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))}, f
}

func TestOnlyGenuineReleases(t *testing.T) {
	if _, err := exec.LookPath("openssl"); err != nil {
		t.Skip("no openssl")
	}
	_, h := enrolled(t)
	rel, files := release(t, "v9.9.9")
	put := func(change string) {
		os.RemoveAll(filepath.Join(Base, "files"))
		for n, b := range files {
			if n == change {
				b = bytes.Clone(b)
				b[len(b)/2] ^= 1
			}
			if err := Upload(t.Context(), h, rel.Version, n, bytes.NewReader(b), int64(len(b)), nil); err != nil {
				t.Fatal(err)
			}
		}
	}
	put("")
	if err := Fetch(t.Context(), h, nil, rel); err != nil { // all there: nothing to download
		t.Fatal(err)
	}
	for n := range files {
		put(n)
		if err := Install(t.Context(), h, nil, rel); err == nil || err.Error() != "the files are not those of the release" {
			t.Errorf("changed %s: %v", n, err)
		}
	}
	put("")
	other, _ := release(t, "v9.9.9")
	if err := Install(t.Context(), h, nil, other); err == nil || err.Error() != "the files are not those of the release" {
		t.Errorf("another key: %v", err)
	}
	for _, r := range []Release{{"v1.0.0; id", rel.Base, rel.Key}, {"v1.0.0", "http://x", rel.Key}, {"v1.0.0", rel.Base, ""}} {
		if Install(t.Context(), h, nil, r) == nil || Fetch(t.Context(), h, nil, r) == nil {
			t.Errorf("accepted: %+v", r)
		}
	}
}

func TestStatusAndMeasure(t *testing.T) {
	_, h := enrolled(t)
	s, err := ReadStatus(t.Context(), h)
	if err != nil || s.Cores != runtime.NumCPU() || s.MemUsed <= 0 || s.DiskTotal <= 0 || s.Hostname == "" || s.CPU < 0 || s.CPU > 100 {
		t.Fatalf("%+v %v", s, err)
	}
	for _, junk := range []string{"", "cpu 1", "cores -5\nmem x y", strings.Repeat("hostname ", 1000), "cpu NaN Inf -1 5\ncores 1e99\nmem 1 1"} {
		if v, _ := parseStatus(junk); v.CPU < 0 || v.CPU > 100 || v.Cores > 4096 || len(v.Hostname) > 64 {
			t.Errorf("%q: %+v", junk, v)
		}
	}
	if v, _ := parseStatus("hostname \x1b[2Jevil\u202e\x00<b>"); v.Hostname != "evil<b>" {
		t.Errorf("%q", v.Hostname)
	}
	var log string
	if err := Measure(t.Context(), h, func(l string) { log = l }); err != nil || !strings.Contains(log, "Mbit/s on one core") || !strings.Contains(log, "disk: ") {
		t.Fatalf("%q %v", log, err)
	}
}

func TestMoved(t *testing.T) {
	id, err := os.ReadFile("/etc/machine-id")
	if err != nil || len(bytes.TrimSpace(id)) == 0 {
		t.Skip("no machine id")
	}
	_, h := enrolled(t)
	me := strings.TrimSpace(string(id))
	if n, err := Moved(t.Context(), h, h.Addr, me); err != nil || n.Addr != h.Addr {
		t.Fatal(err)
	}
	if _, err := Moved(t.Context(), h, h.Addr, "0123"); err == nil || !strings.Contains(err.Error(), "another machine") {
		t.Fatal(err)
	}
	if _, err := Moved(t.Context(), h, h.Addr, ""); err == nil {
		t.Fatal("no known id")
	}
	if n, err := Moved(t.Context(), h, newServer(t).addr, me); !errors.Is(err, ErrHostKey) || n.Addr != h.Addr {
		t.Fatal(err)
	}
}

// The same with the SSH server that real machines have.
func TestOpenSSH(t *testing.T) {
	bin, err := exec.LookPath("sshd")
	if err != nil {
		bin = "/usr/sbin/sshd"
	}
	if _, err := os.Stat(bin); err != nil || os.Geteuid() != 0 {
		t.Skip("needs sshd and root")
	}
	fast(t)
	d := t.TempDir()
	key, _ := NewKey()
	line, _ := AuthorizedLine(key)
	os.WriteFile(d+"/auth", []byte(line+"\n"), 0o600)
	if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", d+"/hk").CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	os.MkdirAll("/run/sshd", 0o755)
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := l.Addr().String()
	l.Close()
	_, port, _ := net.SplitHostPort(addr)
	cmd := exec.Command(bin, "-D", "-e", "-f", "/dev/null", "-h", d+"/hk", "-p", port, "-o", "ListenAddress=127.0.0.1", "-o", "AuthorizedKeysFile="+d+"/auth",
		"-o", "StrictModes=no", "-o", "PidFile=none", "-o", "PermitRootLogin=prohibit-password")
	var log bytes.Buffer
	cmd.Stderr = &log
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	var hk string
	for range 50 {
		if hk, err = Scan(t.Context(), addr); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	pub, _ := os.ReadFile(d + "/hk.pub")
	if err != nil || !SameKey(string(pub), hk) {
		t.Fatalf("%v %q", err, hk)
	}
	h := Host{Addr: addr, User: "root", HostKey: hk, Key: key}
	if err := Enroll(t.Context(), h, ""); err != nil {
		t.Fatalf("%v\n%s", err, log.String())
	}
	if j, err := Do(t.Context(), h, nil, `sleep 0.2; echo "got $1"`, "it's"); err != nil || j.Log != "got it's\n" {
		t.Fatalf("%+v %v", j, err)
	}
}
