//go:build linux

package raw

import (
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// nft must accept the rules of every mode (checked, not installed).
func loop(m Mode) Config {
	a := func(s string) netip.Addr { return netip.MustParseAddr(s) }
	return Config{Mode: m, LocalReal: a("127.0.0.1"), PeerReal: a("127.0.0.2"), LocalSpoof: a("127.0.0.3"), PeerSpoof: a("127.0.0.4"),
		LocalPort: 40001, PeerPort: 40002, ICMPID: 77}
}

// Closing the socket must end a Read in progress, or a carrier never restarts.
func TestCloseEndsRead(t *testing.T) {
	pc, err := Open(loop(TCP))
	if err != nil {
		t.Skip("no raw sockets here: ", err)
	}
	done := make(chan struct{})
	go func() { pc.ReadFrom(make([]byte, 2000)); close(done) }()
	time.Sleep(50 * time.Millisecond)
	pc.Close()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("ReadFrom did not return after Close")
	}
}

func TestRulesetLoads(t *testing.T) {
	if _, err := exec.LookPath("nft"); err != nil || os.Getuid() != 0 {
		t.Skip("needs nft and root")
	}
	for _, m := range []Mode{TCP, SpoofUDP, SpoofICMP} {
		cfg := loop(m)
		c := exec.Command("nft", "-c", "-f", "-")
		c.Stdin = strings.NewReader(ruleset("fastlane_raw_test", cfg))
		if out, err := c.CombinedOutput(); err != nil {
			t.Errorf("mode %v: %v %s\n%s", m, err, out, ruleset("fastlane_raw_test", cfg))
		}
	}
}
