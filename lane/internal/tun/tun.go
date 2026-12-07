// Package tun opens a Linux TUN device (IFF_TUN|IFF_NO_PI).
package tun

import (
	"os"
	"unsafe"

	"golang.org/x/sys/unix"
)

// Packeter is implemented by devices with a persistent reader goroutine, so a
// session that ends does not leave a Read call that swallows the next packet.
type Packeter interface{ Packets() <-chan []byte }

type Device interface {
	Read(p []byte) (int, error)
	Write(p []byte) (int, error)
	Close() error
}

type ifreq struct {
	name  [unix.IFNAMSIZ]byte
	flags uint16
	_     [22]byte
}

func Open(name string) (Device, error) {
	fd, err := unix.Open("/dev/net/tun", unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	var r ifreq
	copy(r.name[:], name)
	r.flags = unix.IFF_TUN | unix.IFF_NO_PI
	if _, _, e := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), uintptr(unix.TUNSETIFF), uintptr(unsafe.Pointer(&r))); e != 0 {
		unix.Close(fd)
		return nil, e
	}
	// non-blocking so Close() interrupts a pending Read and the device really goes away
	if err := unix.SetNonblock(fd, true); err != nil {
		unix.Close(fd)
		return nil, err
	}
	return newDev(os.NewFile(uintptr(fd), "/dev/net/tun")), nil
}

type dev struct {
	*os.File
	ch chan []byte
}

func newDev(f *os.File) *dev {
	d := &dev{File: f, ch: make(chan []byte, 512)}
	go func() {
		buf := make([]byte, 65536)
		for {
			n, err := f.Read(buf)
			if err != nil {
				close(d.ch)
				return
			}
			select {
			case d.ch <- append([]byte(nil), buf[:n]...):
			default: // queue full: drop, like a congested NIC
			}
		}
	}()
	return d
}

func (d *dev) Packets() <-chan []byte { return d.ch }
