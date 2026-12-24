// Package tun opens a Linux TUN device and moves packets in batches: the
// kernel hands over a run of TCP segments as one large packet (TSO), which is
// split here, and takes received segments back merged (GRO). One system call
// then moves up to 64 KB instead of one packet.
package tun

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sys/unix"
	wgtun "golang.zx2c4.com/wireguard/tun"
)

type Device interface {
	Read(p []byte) (int, error)
	Write(p []byte) (int, error)
	Close() error
}

// Batcher is implemented by devices that move several packets at a time. They
// have a persistent reader, so a session that ends does not leave a Read call
// that swallows the next packet.
type Batcher interface {
	Batches() <-chan *Batch
	WriteBatch(pkts [][]byte) error
}

// Batch is a run of packets from the device, all of one flow if there is more
// than one. Free gives its memory back; the packets must not be used after it.
type Batch struct {
	Pkts [][]byte
	at   time.Time
	d    *dev
	big  *bigBuf
}

func (b *Batch) Free() {
	if b.big != nil {
		bigBufs.Put(b.big)
		b.big = nil
	}
	b.Pkts = nil
}

// maxWait is how long a packet may wait for a busy stream. Older ones are
// dropped, so that TCP inside the tunnel slows down instead of building a queue.
const maxWait = 60 * time.Millisecond

// Take is called by the one who received b. It reports false, and frees the
// batch, if it waited too long to be worth sending.
func (b *Batch) Take(now time.Time) bool {
	if b.d == nil {
		return true
	}
	b.d.queued.Add(-int64(len(b.Pkts)))
	if now.Sub(b.at) > maxWait {
		b.Free()
		return false
	}
	return true
}

const (
	batchSize = 128  // packets of one read; also what one write takes at most
	stride    = 2048 // room for one packet
	hdrRoom   = 16   // the virtio header goes in front of every packet
	maxQueued = 4096 // packets waiting to be sent
	smallRun  = 16   // up to this many packets are copied out of the read buffer
)

type bigBuf struct {
	mem   [batchSize * stride]byte
	bufs  [batchSize][]byte
	sizes [batchSize]int
	pkts  [batchSize][]byte
}

var bigBufs = sync.Pool{New: func() any {
	b := &bigBuf{}
	for i := range b.bufs {
		b.bufs[i] = b.mem[i*stride : (i+1)*stride : (i+1)*stride]
	}
	return b
}}

// Open creates (or attaches to) the TUN device name. A device that is still
// going away from a run that just stopped is waited for briefly.
func Open(name string) (Device, error) {
	end := time.Now().Add(3 * time.Second)
	for {
		d, err := open(name)
		if err == nil {
			return d, nil
		}
		if !errors.Is(err, unix.EBUSY) || time.Now().After(end) {
			return nil, err
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func open(name string) (*dev, error) {
	fd, err := unix.Open("/dev/net/tun", unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	ifr, err := unix.NewIfreq(name)
	if err == nil {
		ifr.SetUint16(unix.IFF_TUN | unix.IFF_NO_PI | unix.IFF_VNET_HDR)
		err = unix.IoctlIfreq(fd, unix.TUNSETIFF, ifr)
	}
	if err != nil {
		unix.Close(fd)
		return nil, err
	}
	t, _, err := wgtun.CreateUnmonitoredTUNFromFD(fd) // makes it non-blocking, so Close interrupts a Read
	if err != nil {
		unix.Close(fd)
		return nil, err
	}
	d := &dev{t: t, ch: make(chan *Batch, maxQueued)}
	go d.read()
	return d, nil
}

type dev struct {
	t      wgtun.Device
	ch     chan *Batch
	queued atomic.Int64 // packets in ch
	closed atomic.Bool

	mu   sync.Mutex // guards out
	out  [][]byte   // 64 KB each: the first segment of a run grows into the merged packet
	outN [][]byte
}

func (d *dev) read() {
	defer close(d.ch)
	b := bigBufs.Get().(*bigBuf)
	for {
		n, err := d.t.Read(b.bufs[:], b.sizes[:], 0)
		if errors.Is(err, os.ErrClosed) || err != nil && d.closed.Load() {
			return
		}
		if err != nil && n == 0 {
			var pe *os.PathError
			if errors.As(err, &pe) { // the device itself failed
				return
			}
			continue // one packet that could not be split
		}
		if n == 0 || d.queued.Load()+int64(n) > maxQueued { // full: drop, like a congested network card
			continue
		}
		q := &Batch{at: time.Now(), d: d}
		if n <= smallRun {
			total := 0
			for _, s := range b.sizes[:n] {
				total += s
			}
			mem := make([]byte, 0, total)
			q.Pkts = make([][]byte, n)
			for i, s := range b.sizes[:n] {
				at := len(mem)
				mem = append(mem, b.bufs[i][:s]...)
				q.Pkts[i] = mem[at:len(mem):len(mem)]
			}
		} else {
			for i, s := range b.sizes[:n] {
				b.pkts[i] = b.bufs[i][:s]
			}
			q.Pkts, q.big = b.pkts[:n], b
			b = bigBufs.Get().(*bigBuf)
		}
		d.queued.Add(int64(n))
		select {
		case d.ch <- q:
		default:
			d.queued.Add(-int64(n))
			q.Free()
		}
	}
}

func (d *dev) Batches() <-chan *Batch { return d.ch }

// WriteBatch gives packets to the kernel, merging TCP segments that follow
// each other. The packets are copied.
func (d *dev) WriteBatch(pkts [][]byte) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var err error
	for len(pkts) > 0 {
		n := min(len(pkts), batchSize)
		for len(d.out) < n {
			d.out = append(d.out, make([]byte, hdrRoom+65535))
		}
		d.outN = d.outN[:0]
		for i, p := range pkts[:n] {
			if len(p) > 0 && len(p) <= 65535 {
				d.outN = append(d.outN, d.out[i][:hdrRoom+copy(d.out[i][hdrRoom:], p)])
			}
		}
		if len(d.outN) > 0 {
			if _, e := d.t.Write(d.outN, hdrRoom); e != nil {
				err = e
			}
		}
		pkts = pkts[n:]
	}
	return err
}

func (d *dev) Write(p []byte) (int, error) {
	if err := d.WriteBatch([][]byte{p}); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (d *dev) Read([]byte) (int, error) { return 0, errors.New("use Batches") }

func (d *dev) Close() error {
	d.closed.Store(true)
	return d.t.Close()
}

// Batches returns the packet queue of any device, giving it a reader that ends
// with ctx if it has none.
func Batches(ctx context.Context, d Device) <-chan *Batch {
	if b, ok := d.(Batcher); ok {
		return b.Batches()
	}
	ch := make(chan *Batch, 64)
	go func() {
		defer close(ch)
		buf := make([]byte, 65536)
		for {
			n, err := d.Read(buf)
			if err != nil {
				return
			}
			select {
			case ch <- &Batch{Pkts: [][]byte{append([]byte(nil), buf[:n]...)}}:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch
}

// WriteBatch writes packets to any device.
func WriteBatch(d Device, pkts [][]byte) error {
	if b, ok := d.(Batcher); ok {
		return b.WriteBatch(pkts)
	}
	for _, p := range pkts {
		if _, err := d.Write(p); err != nil {
			return err
		}
	}
	return nil
}

// FlowHash tells the flows (addresses, protocol, ports) of IP packets apart.
func FlowHash(p []byte) uint32 {
	h := uint32(2166136261)
	add := func(b []byte) {
		for _, x := range b {
			h = (h ^ uint32(x)) * 16777619
		}
	}
	switch {
	case len(p) >= 20 && p[0]>>4 == 4:
		add(p[9:10])
		add(p[12:20])
		ihl := int(p[0]&15) * 4
		fragment := p[6]&0x3f != 0 || p[7] != 0
		if (p[9] == 6 || p[9] == 17) && !fragment && len(p) >= ihl+4 {
			add(p[ihl : ihl+4])
		}
	case len(p) >= 40 && p[0]>>4 == 6:
		add(p[6:7])
		add(p[8:40])
		if (p[6] == 6 || p[6] == 17) && len(p) >= 44 {
			add(p[40:44])
		}
	}
	return h ^ h>>15
}
