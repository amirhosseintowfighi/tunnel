//go:build profile

package main

import (
	"os"
	"os/signal"
	"runtime/pprof"
	"syscall"
)

// Built with -tags profile, FASTLANE_CPUPROFILE=file records a CPU profile
// between two SIGUSR2 (see test/bench.sh).
func init() {
	path := os.Getenv("FASTLANE_CPUPROFILE")
	if path == "" {
		return
	}
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGUSR2)
	go func() {
		for {
			<-c
			f, err := os.Create(path)
			if err != nil {
				return
			}
			pprof.StartCPUProfile(f)
			<-c
			pprof.StopCPUProfile()
			f.Close()
		}
	}()
}
