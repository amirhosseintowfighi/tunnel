package panel

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The web terminal is allowed by a file next to the config that only root on
// the server can create ("fastlane terminal on"), never by the panel or by a
// backup that is restored: someone who takes over the panel does not get a
// shell with it. The file holds the time the permission ends (0 = never).

func terminalFlag(cfgPath string) string { return filepath.Join(filepath.Dir(cfgPath), "terminal.on") }

// AllowTerminal permits the web terminal for d (0 = until it is turned off).
func AllowTerminal(cfgPath string, d time.Duration) error {
	var until int64
	if d > 0 {
		until = time.Now().Add(d).Unix()
	}
	p := terminalFlag(cfgPath)
	os.Remove(p) // a new file, so that the mode is right
	return os.WriteFile(p, []byte(strconv.FormatInt(until, 10)+"\n"), 0o600)
}

// ForbidTerminal turns the web terminal off; open sessions end within seconds.
func ForbidTerminal(cfgPath string) error {
	if err := os.Remove(terminalFlag(cfgPath)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// TerminalAllowed says whether the web terminal is on, and until when (0 = no end).
func TerminalAllowed(cfgPath string) (on bool, until int64) {
	b, err := os.ReadFile(terminalFlag(cfgPath))
	if err != nil {
		return false, 0
	}
	if _, err := fmt.Sscan(strings.TrimSpace(string(b)), &until); err != nil {
		return false, 0
	}
	return until == 0 || time.Now().Unix() < until, until
}

func (s *Server) terminalOn() bool { on, _ := TerminalAllowed(s.M.path); return on }
