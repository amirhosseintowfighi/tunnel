package web

import (
	"bufio"
	"context"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

func listen(t *testing.T, serve func(net.Conn)) (dial func(context.Context) (net.Conn, *bufio.Reader, error), open *atomic.Int32) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	open = &atomic.Int32{}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			open.Add(1)
			go func() { defer open.Add(-1); serve(c) }()
		}
	}()
	return func(ctx context.Context) (net.Conn, *bufio.Reader, error) {
		c, err := (&net.Dialer{}).DialContext(ctx, "tcp", l.Addr().String())
		if err != nil {
			return nil, nil, err
		}
		return c, bufio.NewReader(c), nil
	}, open
}

func pass(t *testing.T, from, to *dev) {
	t.Helper()
	from.in <- []byte("a packet")
	select {
	case p := <-to.out:
		if string(p) != "a packet" {
			t.Fatalf("got %q", p)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no packet")
	}
}

func waitOpen(t *testing.T, open *atomic.Int32, want int32) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); open.Load() != want; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("%d connections, want %d", open.Load(), want)
		}
	}
}

func TestPoolOpensAllAndTheNewestWins(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sd := nd()
	pools := NewPools(ctx, sd, popts)
	dial, open := listen(t, func(c net.Conn) { pools.Serve(c, bufio.NewReader(c)) })

	old, cancelOld := context.WithCancel(ctx)
	defer cancelOld()
	a := nd()
	go DialPool(old, 4, dial, a, popts, quiet)
	waitOpen(t, open, 4)
	pass(t, a, sd)
	pass(t, sd, a)
	cancelOld()
	waitOpen(t, open, 0)

	b := nd()
	go DialPool(ctx, 4, dial, b, popts, quiet)
	waitOpen(t, open, 4)
	pass(t, b, sd)
	pass(t, sd, b)
}

// A peer without pools never answers the hello: one connection, and it works.
func TestPoolWithAnOldPeer(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sd, cd := nd(), nd()
	dial, open := listen(t, func(c net.Conn) {
		Pump(ctx, c, bufio.NewReader(c), sd, popts)
	})
	go DialPool(ctx, 4, dial, cd, popts, quiet)
	waitOpen(t, open, 1)
	pass(t, cd, sd)
	time.Sleep(200 * time.Millisecond)
	if n := open.Load(); n != 1 {
		t.Fatalf("%d connections to an old peer", n)
	}
	// and an old dialer on the new accepting side
	pools := NewPools(ctx, sd, popts)
	dial2, _ := listen(t, func(c net.Conn) { pools.Serve(c, bufio.NewReader(c)) })
	c, br, err := dial2(ctx)
	if err != nil {
		t.Fatal(err)
	}
	od := nd()
	go Pump(ctx, c, br, od, popts)
	pass(t, od, sd)
}
