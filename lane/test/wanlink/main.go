// wanlink is a long-distance link for tests: it joins two TUN devices and
// delays, drops and rate-limits what passes (many kernels have no netem).
//
//	wanlink -a wa -b wb -delay 42ms -loss 1 -rate 300 -queue 100ms
package main

import (
	"flag"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

type pkt struct {
	at time.Time
	b  []byte
}

func open(name string) *os.File {
	fd, err := unix.Open("/dev/net/tun", unix.O_RDWR, 0)
	if err != nil {
		panic(err)
	}
	var r struct {
		name  [16]byte
		flags uint16
		_     [22]byte
	}
	copy(r.name[:], name)
	r.flags = unix.IFF_TUN | unix.IFF_NO_PI
	if _, _, e := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), unix.TUNSETIFF, uintptr(unsafe.Pointer(&r))); e != 0 {
		panic(e)
	}
	unix.SetNonblock(fd, true)
	return os.NewFile(uintptr(fd), name)
}

func pipe(from, to *os.File, delay, queue time.Duration, loss, mbit float64) {
	ch := make(chan pkt, 1<<17)
	go func() {
		for p := range ch {
			if d := time.Until(p.at); d > 0 {
				time.Sleep(d)
			}
			to.Write(p.b)
		}
	}()
	buf := make([]byte, 65536)
	free := time.Now() // when the bottleneck has sent everything queued so far
	for {
		n, err := from.Read(buf)
		if err != nil {
			return
		}
		now := time.Now()
		if free.Before(now) {
			free = now
		}
		if rand.Float64()*100 < loss || free.Sub(now) > queue {
			continue
		}
		free = free.Add(time.Duration(float64(n*8) / mbit * 1000))
		select {
		case ch <- pkt{free.Add(delay), append([]byte(nil), buf[:n]...)}:
		default:
		}
	}
}

func main() {
	a, b := flag.String("a", "wa", "first device"), flag.String("b", "wb", "second device")
	delay, queue := flag.Duration("delay", 42*time.Millisecond, "one-way delay"), flag.Duration("queue", 60*time.Millisecond, "bottleneck buffer")
	loss, rate := flag.Float64("loss", 0, "random loss, percent each way"), flag.Float64("rate", 300, "Mbit/s each way")
	flag.Parse()
	fa, fb := open(*a), open(*b)
	go pipe(fa, fb, *delay, *queue, *loss, *rate)
	go pipe(fb, fa, *delay, *queue, *loss, *rate)
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
}
