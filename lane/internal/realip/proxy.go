package realip

import (
	"context"
	"errors"
	"io"
	"net"
	"net/netip"
	"strconv"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"lane/internal/proxyproto"
)

// maxConns bounds the connections with a PROXY header; each holds two of the
// service's 65536 files.
const maxConns = 20000

var slots = make(chan struct{}, maxConns)

// listen opens the port that the rules send connections to, on the tunnel's
// address only.
func listen(ctx context.Context, addr string) (int, error) {
	l, err := net.Listen("tcp4", net.JoinHostPort(addr, "0"))
	if err != nil {
		return 0, err
	}
	context.AfterFunc(ctx, func() { l.Close() })
	own := l.Addr().(*net.TCPAddr).Port
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
					return
				}
				time.Sleep(50 * time.Millisecond) // out of files: not for long
				continue
			}
			select {
			case slots <- struct{}{}:
				go func() {
					defer func() { <-slots }()
					tc := c.(*net.TCPConn)
					// Only what the rules sent here has another port as its
					// destination. This is not a proxy to anywhere else.
					if dst, err := origDst(tc); err == nil && int(dst.Port()) != own && dst.Addr().String() == addr {
						relay(ctx, tc, dst)
					} else {
						reset(tc)
					}
				}()
			default:
				reset(c.(*net.TCPConn))
			}
		}
	}()
	return own, nil
}

// reset ends a connection as a closed port would.
func reset(c *net.TCPConn) { c.SetLinger(0); c.Close() }

// relay joins the client to the service at dst, which is this server. A service
// that listens on 127.0.0.1 only is found too, and nobody else can reach it to
// send a made-up header.
func relay(ctx context.Context, c *net.TCPConn, dst netip.AddrPort) {
	src := c.RemoteAddr().(*net.TCPAddr).AddrPort()
	h, err := proxyproto.Header{Src: src, Dst: dst}.Append(nil)
	if err != nil {
		reset(c)
		return
	}
	d := net.Dialer{Timeout: 10 * time.Second}
	s, err := d.DialContext(ctx, "tcp4", dst.String())
	if errors.Is(err, syscall.ECONNREFUSED) {
		s, err = d.DialContext(ctx, "tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(dst.Port()))))
	}
	if err != nil {
		reset(c)
		return
	}
	b := s.(*net.TCPConn)
	defer context.AfterFunc(ctx, func() { c.Close(); b.Close() })()
	defer c.Close()
	defer b.Close()
	ka := net.KeepAliveConfig{Enable: true, Idle: time.Minute, Interval: 15 * time.Second, Count: 5}
	c.SetKeepAliveConfig(ka)
	if _, err := b.Write(h); err != nil {
		reset(c)
		return
	}
	var wg sync.WaitGroup
	for _, p := range [][2]*net.TCPConn{{b, c}, {c, b}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := io.Copy(p[0], p[1]); err != nil {
				reset(p[0])
				reset(p[1])
				return
			}
			p[0].CloseWrite()
		}()
	}
	wg.Wait()
}

// origDst is where the client connected to before the rules sent it here.
func origDst(c *net.TCPConn) (netip.AddrPort, error) {
	rc, err := c.SyscallConn()
	if err != nil {
		return netip.AddrPort{}, err
	}
	var sa syscall.RawSockaddrInet4
	var no syscall.Errno
	const soOriginalDst = 80
	err = rc.Control(func(fd uintptr) {
		n := uint32(unsafe.Sizeof(sa))
		_, _, no = syscall.Syscall6(syscall.SYS_GETSOCKOPT, fd, syscall.IPPROTO_IP, soOriginalDst, uintptr(unsafe.Pointer(&sa)), uintptr(unsafe.Pointer(&n)), 0)
	})
	if err == nil && no != 0 {
		err = no
	}
	if err != nil {
		return netip.AddrPort{}, err
	}
	p := (*[2]byte)(unsafe.Pointer(&sa.Port))
	return netip.AddrPortFrom(netip.AddrFrom4(sa.Addr), uint16(p[0])<<8|uint16(p[1])), nil
}
