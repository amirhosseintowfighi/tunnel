package ops

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"syscall"
	"time"
)

// listenWait is how long ListenTCP waits for a port that is in use: a process
// that was just stopped may need a moment to let go of it.
var listenWait = 4 * time.Second

// ListenTCP listens on addr. If the port stays in use, the error names the
// program that has it.
func ListenTCP(ctx context.Context, addr string) (net.Listener, error) {
	for end := time.Now().Add(listenWait); ; {
		l, err := net.Listen("tcp", addr)
		if err == nil || !errors.Is(err, syscall.EADDRINUSE) {
			return l, err
		}
		if time.Now().After(end) {
			if who := portUser(addr); who != "" {
				return nil, fmt.Errorf("%w (by %s)", err, who)
			}
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
}

var ssUser = regexp.MustCompile(`users:\(\("([^"]+)",pid=(\d+)`)

// portUser names the program that listens on the TCP port of addr.
func portUser(addr string) string {
	_, port, _ := net.SplitHostPort(addr)
	out, _ := exec.Command("ss", "-Hltnp", "sport = :"+port).Output()
	if m := ssUser.FindSubmatch(out); m != nil {
		return fmt.Sprintf("%s, process %s", m[1], m[2])
	}
	return ""
}
