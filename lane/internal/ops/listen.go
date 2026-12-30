package ops

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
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

var ssUser = regexp.MustCompile(`"([^"]+)",pid=(\d+)`)

// portUser names a program that listens on the TCP port of addr.
func portUser(addr string) string {
	_, port, _ := net.SplitHostPort(addr)
	if l := PortUsers(port); len(l) > 0 {
		return fmt.Sprintf("%s, process %d", l[0].Name, l[0].PID)
	}
	return ""
}

// PortUser is a program that listens on a TCP port.
type PortUser struct {
	Name string
	PID  int
	Addr string
}

// PortUsers lists the programs that listen on a TCP port of this server.
func PortUsers(port string) []PortUser {
	out, _ := exec.Command("ss", "-Hltnp", "sport = :"+port).Output()
	return parsePortUsers(string(out))
}

func parsePortUsers(out string) (l []PortUser) {
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 4 {
			continue
		}
		for _, m := range ssUser.FindAllStringSubmatch(line, -1) {
			pid, _ := strconv.Atoi(m[2])
			l = append(l, PortUser{m[1], pid, f[3]})
		}
	}
	return l
}
