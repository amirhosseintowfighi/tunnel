// Package webterm is an optional admin terminal: it spawns a login shell on a
// pseudo-terminal and bridges it to the browser over a WebSocket, so an
// operator can run commands from the panel. It is OFF by default and, when the
// panel enables it, only an authenticated admin ever reaches the handler.
//
// The security boundary is the panel's (see termWS there): this package assumes
// that the caller has checked everything already. The PTY is opened
// through /dev/ptmx with golang.org/x/sys/unix, so there is no extra
// dependency and the shell behaves like a real tty (job control, vim, htop).
//
//go:build linux

package webterm

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/net/websocket"
	"golang.org/x/sys/unix"
)

// Shell is the program the terminal runs. Overridable for tests.
var Shell = "/bin/bash"

// MaxSession is how long one terminal may stay open.
const MaxSession = time.Hour

// command is the shell to run. The service is confined by systemd (it cannot
// write to /usr, for example); the admin's shell runs in a unit of its own.
func command() (*exec.Cmd, string) {
	home := os.Getenv("HOME") // a systemd service has none
	if home == "" {
		home = "/root"
	}
	if os.Getenv("INVOCATION_ID") != "" {
		if p, err := exec.LookPath("systemd-run"); err == nil {
			args := []string{"--quiet", "--collect", "--pty", "--service-type=exec", "--description=FastLane web terminal",
				"--property=RuntimeMaxSec=" + strconv.Itoa(int(MaxSession.Seconds()))}
			for _, e := range environ(home) {
				args = append(args, "--setenv="+e)
			}
			return exec.Command(p, append(args, Shell, "-l")...), home
		}
	}
	return exec.Command(Shell, "-l"), home
}

func environ(home string) []string {
	lang := os.Getenv("LANG")
	if lang == "" {
		lang = "C.UTF-8"
	}
	return []string{"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin", "TERM=xterm-256color", "HOME=" + home,
		"USER=root", "LOGNAME=root", "SHELL=" + Shell, "LANG=" + lang}
}

// clientMsg is what the browser sends: either keystrokes (D) or a resize (R/C).
type clientMsg struct {
	D string `json:"d,omitempty"` // data typed by the user
	R uint16 `json:"r,omitempty"` // rows (with C, a resize)
	C uint16 `json:"c,omitempty"` // cols
}

// startPTY starts cmd attached to a new pseudo-terminal and returns the master.
func startPTY(cmd *exec.Cmd) (*os.File, error) {
	// Non-blocking, so that Close ends a Read in progress. (File.Fd would make
	// it blocking again: the ioctls go through control.)
	fd, err := unix.Open("/dev/ptmx", unix.O_RDWR|unix.O_NOCTTY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	ptmx := os.NewFile(uintptr(fd), "/dev/ptmx")
	if err := unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0); err != nil {
		ptmx.Close()
		return nil, err
	}
	n, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	if err != nil {
		ptmx.Close()
		return nil, err
	}
	slave, err := os.OpenFile(ptsName(n), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		ptmx.Close()
		return nil, err
	}
	defer slave.Close()
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		ptmx.Close()
		return nil, err
	}
	return ptmx, nil
}

func ptsName(n int) string {
	return "/dev/pts/" + itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func setSize(f *os.File, rows, cols uint16) {
	if rows == 0 || cols == 0 {
		return
	}
	if c, err := f.SyscallConn(); err == nil {
		c.Control(func(fd uintptr) {
			_ = unix.IoctlSetWinsize(int(fd), unix.TIOCSWINSZ, &unix.Winsize{Row: rows, Col: cols})
		})
	}
}

// Handler returns a websocket.Handler that runs one shell session. The caller
// must authenticate the request (admin only) before serving it.
// allowed is asked every few seconds; the session ends once it says no (the
// terminal was turned off, or the admin logged out). typed says whether the
// user pressed a key since the last time.
func Handler(logf func(string, ...any), allowed func(typed bool) bool) websocket.Handler {
	return func(ws *websocket.Conn) {
		defer ws.Close()
		cmd, home := command()
		if st, err := os.Stat(home); err == nil && st.IsDir() {
			cmd.Dir = home
		}
		cmd.Env = environ(home) // not the service's own, which may hold more than a shell should see
		ptmx, err := startPTY(cmd)
		if err != nil {
			if logf != nil {
				logf("webterm: %v", err)
			}
			return
		}
		defer ptmx.Close()
		defer func() {
			if cmd.Process != nil {
				// the shell leads its session; the hangup reaches its jobs
				syscall.Kill(-cmd.Process.Pid, syscall.SIGHUP)
				time.Sleep(200 * time.Millisecond)
				syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			}
			cmd.Wait()
		}()

		var typed atomic.Bool
		var once sync.Once
		stop := make(chan struct{})
		done := func() { once.Do(func() { close(stop) }) }

		// pty -> browser (binary frames)
		go func() {
			buf := make([]byte, 32*1024)
			for {
				n, err := ptmx.Read(buf)
				if n > 0 {
					if werr := websocket.Message.Send(ws, buf[:n]); werr != nil {
						break
					}
				}
				if err != nil {
					break
				}
			}
			done()
		}()

		// browser -> pty (JSON control + data frames)
		go func() {
			for {
				var raw []byte
				if err := websocket.Message.Receive(ws, &raw); err != nil {
					break
				}
				typed.Store(true)
				var m clientMsg
				if json.Unmarshal(raw, &m) == nil && (m.D != "" || (m.R != 0 && m.C != 0)) {
					if m.R != 0 && m.C != 0 {
						setSize(ptmx, m.R, m.C)
					}
					if m.D != "" {
						if _, err := io.WriteString(ptmx, m.D); err != nil {
							break
						}
					}
					continue
				}
				// not a control message: treat the frame as raw keystrokes
				if _, err := ptmx.Write(raw); err != nil {
					break
				}
			}
			done()
		}()

		t := time.NewTicker(3 * time.Second)
		defer t.Stop()
		end := time.After(MaxSession)
		for {
			select {
			case <-end:
				return
			case <-stop:
				return
			case <-t.C:
				if allowed != nil && !allowed(typed.Swap(false)) {
					return
				}
			}
		}
	}
}
