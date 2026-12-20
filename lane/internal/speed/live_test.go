package speed

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestLive(t *testing.T) {
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := l.Addr().String()
	l.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go Serve(ctx, addr)
	time.Sleep(100 * time.Millisecond)
	for _, m := range []byte{'D', 'U'} {
		n := 0
		v, _, err := Live(ctx, "", addr, 3, 4, m, func(Sample) { n++ })
		if err != nil || v <= 0 || n < 4 {
			t.Fatalf("%c: %v %v %d", m, v, err, n)
		}
	}
	if a, _, loss := Ping("127.0.0.1", "127.0.0.1", 2); loss == 0 || a != 0 {
		// port 7777 is normally closed here: just make sure it does not hang
	}
}
