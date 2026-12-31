package carrier

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"lane/internal/config"
)

// Two exits, or two piped carriers of one exit, must never share a loopback address.
func TestPipeAddrsAreUnique(t *testing.T) {
	seen := map[string]string{}
	for idx := 1; idx <= 99; idx++ {
		for slot := 0; slot < 64; slot++ {
			sub := fmt.Sprintf("10.77.%d.%d/30", idx, 4*slot)
			a, b, err := pipeAddrs(sub)
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range []string{a, b} {
				if ip := net.ParseIP(x); ip == nil || !ip.IsLoopback() {
					t.Fatalf("%s: %s is not a loopback address", sub, x)
				}
				if seen[x] != "" {
					t.Fatalf("%s is used by %s and %s", x, seen[x], sub)
				}
				seen[x] = sub
			}
		}
	}
}

// A carrier that cannot start must not take the others down, and starts once
// what blocked it is gone.
func TestExitCarriersAreIndependent(t *testing.T) {
	defer func(a, b time.Duration) { retryMin, retryMax = a, b }(retryMin, retryMax)
	retryMin, retryMax = 50*time.Millisecond, 100*time.Millisecond
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := busy.Addr().(*net.TCPAddr).Port
	var mu sync.Mutex
	var lines []string
	s := config.Server{Bind: "127.0.0.1", Index: 98, Carriers: []config.ServerCarrier{
		{Carrier: config.Carrier{Name: "one", Short: "tone", Proto: "nonsense", Port: port, Subnet: "10.77.98.0/30"}},
		{Carrier: config.Carrier{Name: "two", Short: "ttwo", Proto: "nonsense", Port: port, Subnet: "10.77.98.4/30"}}}}
	busy.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		RunServer(ctx, s, nil, func(f string, a ...any) { mu.Lock(); lines = append(lines, fmt.Sprintf(f, a...)); mu.Unlock() })
		close(done)
	}()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		mu.Lock()
		n := len(lines)
		mu.Unlock()
		if n >= 2 { // both failed once
			break
		}
	}
	time.Sleep(400 * time.Millisecond) // several more tries, which must not be logged
	select {
	case <-done:
		t.Fatal("the exit stopped because a carrier failed")
	default:
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the exit does not stop")
	}
	mu.Lock()
	defer mu.Unlock()
	all := strings.Join(lines, "\n")
	for _, n := range []string{"one", "two"} {
		if c := strings.Count(all, "[exit/"+n+"] not running"); c != 1 {
			t.Errorf("carrier %s: failure logged %d times, want once\n%s", n, c, all)
		}
	}
}
