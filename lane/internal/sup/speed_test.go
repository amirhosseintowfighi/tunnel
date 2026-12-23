package sup

import (
	"context"
	"net"
	"strconv"
	"testing"

	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/speed"
)

// A carrier that answers but moves no data must lose its old good result, and
// only the health rounds decide whether it is up.
func TestStalledCarrierLosesItsOldSpeed(t *testing.T) {
	l, err := net.Listen("tcp", net.JoinHostPort("127.0.0.77", strconv.Itoa(speed.Port)))
	if err != nil {
		t.Skip(err)
	}
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	s := testSup(1, SettingsFrom(config.Client{Exits: []config.Exit{{}}}))
	s.logf = func(string, ...any) {}
	sl := s.slots[0]
	sl.h = &carrier.Handle{Local: "127.0.0.1", Peer: "127.0.0.77"}
	sl.st.DownMbps, sl.st.Score = 500, 500
	s.speedRound(context.Background(), s.slots)
	if !sl.st.Up || sl.st.DownMbps != 0 || sl.st.Score >= 1 || sl.st.Note == "" {
		t.Fatalf("got %+v", sl.st)
	}
}
