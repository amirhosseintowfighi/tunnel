// Package fleet runs a small, fixed set of tasks on other servers over SSH:
// check, install or update FastLane, measure, read the status.
//
// Some networks cut an SSH connection after a few seconds. So no task depends on
// one: every call is a connection of its own, calls can be repeated without
// harm, and anything long runs on the server by itself (see job.go).
//
// Nothing a person types becomes a command. The commands are the scripts in
// this package; what varies is passed as arguments, checked and quoted.
package fleet

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// Host is a server and how to be sure that it is the right one.
type Host struct {
	Addr    string // host:port
	User    string
	HostKey string // its public key, as in known_hosts ("ssh-ed25519 AAAA...")
	Key     string // our private key (PEM)
}

const (
	dialTimeout = 15 * time.Second
	maxOutput   = 1 << 20
)

// NewKey makes the key that the servers know this panel by.
func NewKey() (string, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", err
	}
	b, err := ssh.MarshalPrivateKey(priv, "fastlane-fleet")
	if err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(b)), nil
}

// AuthorizedLine is the line for authorized_keys. "restrict" leaves nothing but
// running commands: no terminal, no forwarding.
func AuthorizedLine(key string) (string, error) {
	s, err := ssh.ParsePrivateKey([]byte(key))
	if err != nil {
		return "", err
	}
	return "restrict " + strings.TrimSpace(string(ssh.MarshalAuthorizedKey(s.PublicKey()))) + " fastlane-fleet", nil
}

// Fingerprint is what "ssh-keygen -l" shows for a host key line.
func Fingerprint(line string) (string, error) {
	k, err := hostKey(line)
	if err != nil {
		return "", err
	}
	return ssh.FingerprintSHA256(k), nil
}

func hostKey(line string) (ssh.PublicKey, error) {
	k, _, _, rest, err := ssh.ParseAuthorizedKey([]byte(line))
	if err != nil || len(bytes.TrimSpace(rest)) > 0 {
		return nil, errors.New("bad host key")
	}
	return k, nil
}

// SameKey compares what an operator has, a fingerprint or lines from
// known_hosts or a .pub file, with a host key.
func SameKey(typed, line string) bool {
	k, err := hostKey(line)
	if err != nil {
		return false
	}
	want := ssh.FingerprintSHA256(k)
	if strings.TrimRight(strings.TrimSpace(typed), "=") == want {
		return true
	}
	for _, l := range strings.Split(typed, "\n") {
		if p, _, _, _, err := ssh.ParseAuthorizedKey([]byte(l)); err == nil && ssh.FingerprintSHA256(p) == want {
			return true
		}
		if m, _, p, _, _, err := ssh.ParseKnownHosts([]byte(l)); err == nil && m == "" && ssh.FingerprintSHA256(p) == want {
			return true
		}
	}
	return false
}

var errSeen = errors.New("host key seen")

// Scan asks the server at addr for its host key and goes away. The caller must
// show the fingerprint to a person before anything else is sent.
func Scan(ctx context.Context, addr string) (line string, err error) {
	c := &ssh.ClientConfig{User: "root", HostKeyAlgorithms: []string{ssh.KeyAlgoED25519, ssh.KeyAlgoECDSA256, ssh.KeyAlgoECDSA384, ssh.KeyAlgoECDSA521, ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256},
		HostKeyCallback: func(_ string, _ net.Addr, k ssh.PublicKey) error {
			line = strings.TrimSpace(string(ssh.MarshalAuthorizedKey(k)))
			return errSeen
		}}
	_, err = dial(ctx, addr, c)
	if line != "" {
		return line, nil
	}
	return "", fmt.Errorf("no SSH server answers on %s: %w", addr, err)
}

// ErrHostKey: another key than the one that was confirmed.
var ErrHostKey = errors.New("the server's host key is not the one that was confirmed: it was reinstalled, or somebody is in between. Nothing was sent")

func config(h Host, auth ...ssh.AuthMethod) (*ssh.ClientConfig, error) {
	want, err := hostKey(h.HostKey)
	if err != nil {
		return nil, err
	}
	algos := []string{want.Type()}
	if want.Type() == ssh.KeyAlgoRSA {
		algos = []string{ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256}
	}
	return &ssh.ClientConfig{User: h.User, Auth: auth, HostKeyAlgorithms: algos,
		HostKeyCallback: func(_ string, _ net.Addr, k ssh.PublicKey) error {
			if !bytes.Equal(k.Marshal(), want.Marshal()) {
				return ErrHostKey
			}
			return nil
		}}, nil
}

func dial(ctx context.Context, addr string, c *ssh.ClientConfig) (*ssh.Client, error) {
	d := net.Dialer{Timeout: dialTimeout}
	raw, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	defer stop()
	raw.SetDeadline(time.Now().Add(dialTimeout))
	sc, ch, rq, err := ssh.NewClientConn(raw, addr, c)
	if err != nil {
		raw.Close()
		return nil, err
	}
	raw.SetDeadline(time.Time{})
	return ssh.NewClient(sc, ch, rq), nil
}

// ExitError: the script ran and failed. Anything else is about the connection.
type ExitError struct {
	Code int
	Msg  string
}

func (e *ExitError) Error() string {
	if e.Msg == "" {
		return fmt.Sprintf("exit code %d", e.Code)
	}
	return e.Msg
}

type limited struct {
	bytes.Buffer
	max int
}

func (l *limited) Write(p []byte) (int, error) {
	if n := l.max - l.Len(); n > 0 {
		l.Buffer.Write(p[:min(n, len(p))])
	}
	return len(p), nil
}

// quote makes one word of s for a POSIX shell, whatever is in it.
func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// command is the line for the server's shell: the script with its arguments.
func command(user, script string, args []string) string {
	w := []string{"sh", "-c", quote(script), "fastlane-fleet"}
	if user != "root" {
		w = append([]string{"sudo", "-n"}, w...)
	}
	for _, a := range args {
		w = append(w, quote(a))
	}
	return strings.Join(w, " ")
}

func run(ctx context.Context, c *ssh.Client, cmd string, stdin []byte) ([]byte, error) {
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	s, err := c.NewSession()
	if err != nil {
		return nil, err
	}
	defer s.Close()
	out, errOut := &limited{max: maxOutput}, &limited{max: 4096}
	s.Stdout, s.Stderr, s.Stdin = out, errOut, bytes.NewReader(stdin)
	err = s.Run(cmd)
	if e := (*ssh.ExitError)(nil); errors.As(err, &e) && e.Signal() == "" {
		return out.Bytes(), &ExitError{e.ExitStatus(), Clean(strings.TrimSpace(errOut.String()))}
	}
	return out.Bytes(), err
}

// A Runner runs one of our scripts on a server.
type Runner interface {
	Run(ctx context.Context, script string, args []string, stdin []byte) ([]byte, error)
}

// Run is one call: connect, run, leave.
func (h Host) Run(ctx context.Context, script string, args []string, stdin []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	sg, err := ssh.ParsePrivateKey([]byte(h.Key))
	if err != nil {
		return nil, err
	}
	cfg, err := config(h, ssh.PublicKeys(sg))
	if err != nil {
		return nil, err
	}
	c, err := dial(ctx, h.Addr, cfg)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	return run(ctx, c, command(h.User, script, args), stdin)
}

var pauses = []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 15 * time.Second}

// Call is Run that tries again when the connection fails or is cut. The scripts
// are written so that running one twice does no harm.
func Call(ctx context.Context, r Runner, script string, args []string, stdin []byte) ([]byte, error) {
	for i := 0; ; i++ {
		out, err := r.Run(ctx, script, args, stdin)
		if err == nil || i == len(pauses) || ctx.Err() != nil || !temporary(err) {
			return out, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pauses[i]):
		}
	}
}

func temporary(err error) bool {
	var e *ExitError
	return !errors.As(err, &e) && !errors.Is(err, ErrHostKey) && !strings.Contains(err.Error(), "unable to authenticate")
}

// Enroll puts our public key on the server with a password that is used this
// once and kept nowhere, and makes sure that the key works.
func Enroll(ctx context.Context, h Host, password string) error {
	line, err := AuthorizedLine(h.Key)
	if err != nil {
		return err
	}
	if password != "" {
		ask := func(_, _ string, q []string, echo []bool) ([]string, error) {
			a := make([]string, len(q))
			for i := range q {
				if !echo[i] {
					a[i] = password
				}
			}
			return a, nil
		}
		cfg, err := config(h, ssh.Password(password), ssh.KeyboardInteractive(ask))
		if err != nil {
			return err
		}
		err = func() error {
			c, err := dial(ctx, h.Addr, cfg)
			if err != nil {
				return err
			}
			defer c.Close()
			// as the user itself: it is this user's authorized_keys
			_, err = run(ctx, c, command("root", enrollScript, []string{line}), nil)
			return err
		}()
		if err != nil {
			if strings.Contains(err.Error(), "unable to authenticate") {
				return errors.New("the server refused the password (or does not allow password login for this user)")
			}
			return err
		}
	}
	out, err := h.Run(ctx, `id -u`, nil, nil)
	switch {
	case err != nil && strings.Contains(err.Error(), "unable to authenticate"):
		return errors.New("the server does not accept the panel's key yet")
	case err != nil:
		return err
	case strings.TrimSpace(string(out)) != "0":
		return errors.New("this user is not root and may not use sudo without a password")
	}
	return nil
}

const enrollScript = `set -eu; umask 077
cd; mkdir -p .ssh; touch .ssh/authorized_keys
grep -qxF -- "$1" .ssh/authorized_keys && exit 0
[ -z "$(tail -c1 .ssh/authorized_keys)" ] || echo >> .ssh/authorized_keys
printf '%s\n' "$1" >> .ssh/authorized_keys`

// Forget takes our key and our files off the server.
func Forget(ctx context.Context, r Runner, h Host) error {
	line, err := AuthorizedLine(h.Key)
	if err != nil {
		return err
	}
	_, err = Call(ctx, r, forgetScript, []string{Base, line, h.User}, nil)
	return err
}

const forgetScript = `set -eu; umask 077
f=$(getent passwd "$3" | cut -d: -f6)/.ssh/authorized_keys
if [ -f "$f" ] && [ ! -L "$f" ]; then
  t=$(mktemp "$f.XXXXXX"); grep -vxF -- "$2" "$f" > "$t" || [ $? = 1 ]
  chown --reference="$f" "$t"; chmod --reference="$f" "$t"; mv "$t" "$f"
fi
rm -rf -- "$1"`

var ansi = regexp.MustCompile("\x1b\\[[0-9;?]*[ -/]*[@-~]|\x1b\\][^\x07\x1b]*(\x07|\x1b\\\\)?")

// Clean makes text from a server harmless to show: no control characters.
func Clean(s string) string {
	s = strings.ToValidUTF8(ansi.ReplaceAllString(s, ""), "?")
	return strings.Map(func(r rune) rune {
		if r < ' ' && r != '\n' && r != '\t' || r >= 0x7f && r < 0xa0 || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069 {
			return -1
		}
		return r
	}, s)
}
