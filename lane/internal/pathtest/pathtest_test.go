package pathtest

import (
	"bytes"
	"context"
	"net"
	"os"
	"testing"
	"time"
)

func freePort(t *testing.T) int {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func TestKinds(t *testing.T) {
	token := bytes.Repeat([]byte{7}, TokenLen)
	for _, kind := range Kinds {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			port := 0
			if kind == "tcp" || kind == "udp" {
				port = freePort(t)
			} else if os.Getuid() != 0 {
				t.Skip("needs root for raw sockets")
			}
			l, err := Listen(context.Background(), kind, "127.0.0.1", port, token)
			if err != nil {
				t.Skip(err)
			}
			defer l.Close()
			r := Send(context.Background(), kind, "127.0.0.1", port, token)
			if v := Verdict(kind, r, l.Seen()); v != "ok" || l.Seen() == 0 {
				t.Errorf("%s %+v, seen %d", v, r, l.Seen())
			}
		})
	}
}

// Nobody without the token gets anything out of a listener.
func TestToken(t *testing.T) {
	port := freePort(t)
	l, err := Listen(context.Background(), "udp", "127.0.0.1", port, bytes.Repeat([]byte{7}, TokenLen))
	if err != nil {
		t.Fatal(err)
	}
	r := Send(context.Background(), "udp", "127.0.0.1", port, bytes.Repeat([]byte{8}, TokenLen))
	if r.Back != 0 || l.Seen() != 0 || Verdict("udp", r, 0) != "blocked" {
		t.Error(r, l.Seen())
	}
	done := make(chan bool)
	go func() { l.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Error("does not close")
	}
}

func TestVerdict(t *testing.T) {
	for _, c := range []struct {
		kind string
		r    Result
		seen int
		want string
	}{
		{"udp", Result{Sent: 16, Back: 16, Large: 8}, 16, "ok"},
		{"udp", Result{Sent: 16, Back: 8, Large: 0}, 8, "small"},
		{"udp", Result{Sent: 16, Back: 9, Large: 4}, 16, "lossy"},
		{"udp", Result{Sent: 16}, 16, "noanswer"},
		{"gre", Result{Sent: 16}, 0, "blocked"},
		{"gre", Result{Err: "operation not permitted"}, 0, "failed"},
		{"tcp", Result{Sent: 1, Err: "timeout"}, 0, "blocked"},
		{"tcp", Result{Sent: 1, Err: "refused"}, 0, "closed"},
		{"tcp", Result{Sent: 1, Back: 1, Bytes: 4096, Err: "cut"}, 1, "cut"},
		{"tcp", Result{Sent: 1, Back: 1, Bytes: stream}, 1, "ok"},
	} {
		if v := Verdict(c.kind, c.r, c.seen); v != c.want {
			t.Errorf("%s %+v: %s, want %s", c.kind, c.r, v, c.want)
		}
	}
	for _, bad := range []struct {
		kind string
		port int
	}{{"tcp", 0}, {"icmp", 5}, {"sctp", 1}, {"udp", 70000}} {
		if Check(bad.kind, bad.port) == nil {
			t.Error("accepted", bad)
		}
	}
}
