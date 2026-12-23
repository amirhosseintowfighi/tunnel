// Package tun opens a Linux TUN device (IFF_TUN|IFF_NO_PI).
package tun

import (
	"os"
	"time"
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

// Open creates (or attaches to) the TUN device name. A device that is still
// going away from a run that just stopped is waited for briefly.
func Open(name string) (Device, error) {
	end := time.Now().Add(3 * time.Second)
	for {
		d, err := open(name)
		if err != unix.EBUSY || time.Now().After(end) {
			return d, err
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func open(name string) (Device, error) {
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
