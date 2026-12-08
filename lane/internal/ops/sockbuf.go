package ops

import (
	"net"
	"syscall"
)

// SockBuf is the receive/send buffer FastLane asks for on every tunnel
// socket. The Linux default (~208 KB) overflows on fast or long links: a KCP
// or WireGuard burst is larger than that, and the overflow is dropped and
// resent.
const SockBuf = 8 << 20

// BigBuffers enlarges a socket's buffers. As root it uses SO_*BUFFORCE, which
// is not capped by net.core.rmem_max / wmem_max.
func BigBuffers(c any) {
	sc, ok := c.(syscall.Conn)
	if !ok {
		return
	}
	raw, err := sc.SyscallConn()
	if err != nil {
		return
	}
	raw.Control(func(fd uintptr) {
		for _, o := range [][2]int{{syscall.SO_RCVBUFFORCE, syscall.SO_RCVBUF}, {syscall.SO_SNDBUFFORCE, syscall.SO_SNDBUF}} {
			if syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, o[0], SockBuf) != nil {
				syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, o[1], SockBuf)
			}
		}
	})
}

// ListenPacket is net.ListenPacket with big buffers.
func ListenPacket(network, addr string) (net.PacketConn, error) {
	pc, err := net.ListenPacket(network, addr)
	if err == nil {
		BigBuffers(pc)
	}
	return pc, err
}
