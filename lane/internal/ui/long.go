package ui

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

// AskLong asks for one long value, such as an invite. A terminal in its
// normal (canonical) mode delivers at most ~4096 characters per line and
// silently drops the rest, so the terminal is put in non-canonical mode
// (echo kept) while reading. The answer may also be the path of a file that
// holds the value.
func AskLong(prompt string) string {
	fmt.Printf("  %s?%s %s: ", Mag, Reset, prompt)
	s := readLong()
	if st, err := os.Stat(s); s != "" && err == nil && !st.IsDir() && st.Size() < 1<<20 {
		if b, err := os.ReadFile(s); err == nil {
			return strings.TrimSpace(string(b))
		}
	}
	return s
}

// AskSecret asks for a password without showing it.
func AskSecret(prompt string) string {
	fmt.Printf("  %s?%s %s: ", Mag, Reset, prompt)
	s, hidden := readRaw(unix.ECHO)
	if hidden {
		fmt.Println()
	}
	return s
}

func readLong() string { s, _ := readRaw(0); return s }

// readRaw reads a line from a terminal without its line editing and without
// the features in off; it reports false if stdin is no terminal.
func readRaw(off uint32) (string, bool) {
	fd := int(os.Stdin.Fd())
	old, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil { // not a terminal (piped input): no line limit
		return readLine(), false
	}
	t := *old
	t.Lflag &^= unix.ICANON | off
	t.Cc[unix.VMIN], t.Cc[unix.VTIME] = 1, 0
	if unix.IoctlSetTermios(fd, unix.TCSETS, &t) != nil {
		return readLine(), false
	}
	restore := func() { unix.IoctlSetTermios(fd, unix.TCSETS, old) }
	defer restore()
	// leave the terminal as it was even if the user presses Ctrl-C here
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-sig:
			restore()
			fmt.Println()
			os.Exit(130)
		case <-done:
		}
	}()
	defer signal.Stop(sig)
	return editLine(readLine()), true
}

// editLine applies backspaces typed while the terminal did no line editing.
func editLine(s string) string {
	var o []rune
	for _, r := range s {
		if r == 0x7f || r == '\b' {
			if len(o) > 0 {
				o = o[:len(o)-1]
			}
			continue
		}
		o = append(o, r)
	}
	return strings.TrimSpace(string(o))
}
