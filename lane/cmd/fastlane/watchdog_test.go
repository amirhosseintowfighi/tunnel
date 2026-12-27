package main

import (
	"context"
	"net"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestWatchdog(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s")
	l, err := net.ListenUnixgram("unixgram", &net.UnixAddr{Name: p, Net: "unixgram"})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	t.Setenv("NOTIFY_SOCKET", p)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var hung atomic.Bool
	go watchdog(ctx, 10*time.Millisecond, func() string {
		if hung.Load() {
			return "exit de is stuck"
		}
		return ""
	})
	read := func(d time.Duration) string {
		b := make([]byte, 100)
		l.SetReadDeadline(time.Now().Add(d))
		n, _ := l.Read(b)
		return string(b[:n])
	}
	if s := read(5 * time.Second); s != "WATCHDOG_USEC=180000000" {
		t.Fatalf("first message %q", s)
	}
	if s := read(5 * time.Second); s != "WATCHDOG=1" {
		t.Fatalf("second message %q", s)
	}
	hung.Store(true)
	time.Sleep(50 * time.Millisecond)
	for read(50*time.Millisecond) != "" { // sent before
	}
	if s := read(200 * time.Millisecond); s != "" {
		t.Fatalf("a stuck service says %q", s)
	}
	hung.Store(false)
	if s := read(5 * time.Second); s != "WATCHDOG=1" {
		t.Fatalf("recovered, but %q", s)
	}
}
