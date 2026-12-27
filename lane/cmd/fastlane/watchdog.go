package main

import (
	"context"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

// The watchdog: systemd restarts the service if this process says nothing for
// watchdogTime, and it speaks only while its parts do their work. The process
// asks for it itself, not the unit, so that a version without it (after a
// rollback) is not killed.

const watchdogTime = 3 * time.Minute

func sdNotify(sock, state string) error {
	if strings.HasPrefix(sock, "@") {
		sock = "\x00" + sock[1:]
	}
	c, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: sock, Net: "unixgram"})
	if err != nil {
		return err
	}
	defer c.Close()
	_, err = c.Write([]byte(state))
	return err
}

// watchdog runs until ctx ends. stuck returns what does not work any more; it
// may also hang itself, which has the same effect.
func watchdog(ctx context.Context, every time.Duration, stuck func() string) {
	sock := os.Getenv("NOTIFY_SOCKET")
	if sock == "" {
		return // not started by systemd, or by a unit without NotifyAccess
	}
	os.Unsetenv("NOTIFY_SOCKET") // not for the helper programs
	if err := sdNotify(sock, "WATCHDOG_USEC="+strconv.FormatInt(watchdogTime.Microseconds(), 10)); err != nil {
		log.Printf("watchdog: %v", err)
		return
	}
	t := time.NewTicker(every)
	defer t.Stop()
	last := ""
	for {
		if s := stuck(); s == "" {
			sdNotify(sock, "WATCHDOG=1")
			last = ""
		} else if s != last {
			last = s
			log.Printf("watchdog: %s; systemd restarts the service if this goes on", s)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
