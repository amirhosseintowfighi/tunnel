package rakhsh

import (
	"encoding/binary"
	"math"
	"sync"
	"sync/atomic"

	"github.com/klauspost/reedsolomon"
)

// Datagram mode: IP packets go out one per datagram, at once and without
// retransmission. The TCP connections inside the tunnel already resend and
// already find the speed of the path; a second reliable layer below them only
// fights them on a long, lossy link. What the tunnel adds is forward error
// correction: a few parity packets per group, as many as the loss the peer
// reports calls for, so most losses never reach the connections inside.
//
//	kind 1 | seq 6 | group 4 | index 1 | k 1 | m 1 | shard
//
// The shard of a data packet is its 2-byte length and the IP packet; k and m
// are zero. That of a parity packet covers the group's data shards, padded with
// zeros to the longest. A report carries the loss in 1/1000 instead.
//
// Traffic is divided into lanes by flow. Each lane numbers its packets and
// groups on its own, so different processors can work on them side by side
// while the packets of a flow stay in order.
const (
	kindData   = 1
	kindParity = 2
	kindReport = 3

	lanes      = 16 // most a peer may use; the last carries the reports
	reportLane = lanes - 1

	groupSize  = 20  // data packets per group
	maxParity  = 8   // parity packets per group
	keepGroups = 256 // groups the receiver remembers per lane
	hdrLen     = 14
	bufSize    = 2048
	maxPacket  = bufSize - hdrLen - 2 - recOverhead // the longest IP packet
	replayBits = 1 << 14
)

var (
	codecMu sync.Mutex
	codecs  = map[[2]int]reedsolomon.Encoder{}
)

func codec(k, m int) (reedsolomon.Encoder, error) {
	codecMu.Lock()
	defer codecMu.Unlock()
	if c := codecs[[2]int{k, m}]; c != nil {
		return c, nil
	}
	c, err := reedsolomon.New(k, m, reedsolomon.WithMaxGoroutines(1))
	if err == nil {
		codecs[[2]int{k, m}] = c
	}
	return c, err
}

// parityFor returns how many parity packets a group of k gets when the path
// loses the given share of packets.
func parityFor(k int, loss float64) int {
	if loss < 0.001 {
		if k < groupSize/2 {
			return 0
		}
		return 1
	}
	return min(maxParity, int(math.Ceil(float64(k)*loss*2))+1)
}

func putHeader(b []byte, kind byte, seq uint64, group uint32) {
	binary.BigEndian.PutUint64(b, uint64(kind)<<56|seq&(1<<48-1)<<8)
	binary.BigEndian.PutUint32(b[7:], group)
	b[11], b[12], b[13] = 0, 0, 0
}

// fecSender numbers the packets of a lane and adds parity. It is not safe for
// concurrent use.
type fecSender struct {
	// write gets every finished packet; the slice is reused after it returns.
	write func([]byte)
	loss  func() float64 // reported by the peer

	seq   uint64
	group uint32
	k     int                           // packets in the open group
	size  int                           // its longest shard
	lens  [groupSize]int                // of the shards
	buf   [groupSize + maxParity][]byte // header and shard of each packet
	sh    [][]byte
}

func (s *fecSender) at(i int) []byte {
	if s.buf[i] == nil {
		s.buf[i] = make([]byte, bufSize)
	}
	return s.buf[i]
}

// packet sends one IP packet, and the parity if it completes a group.
func (s *fecSender) packet(ip []byte) {
	if len(ip) == 0 || len(ip) > maxPacket {
		return
	}
	b := s.at(s.k)
	putHeader(b, kindData, s.seq, s.group)
	s.seq++
	b[11] = byte(s.k)
	binary.BigEndian.PutUint16(b[hdrLen:], uint16(len(ip)))
	n := 2 + copy(b[hdrLen+2:], ip)
	s.lens[s.k], s.size = n, max(s.size, n)
	s.k++
	s.write(b[:hdrLen+n])
	if s.k == groupSize {
		s.flush()
	}
}

// flush closes the open group and sends its parity.
func (s *fecSender) flush() {
	k, size, group := s.k, s.size, s.group
	if k == 0 {
		return
	}
	s.k, s.size = 0, 0
	s.group++
	m := parityFor(k, s.loss())
	if m == 0 {
		return
	}
	enc, err := codec(k, m)
	if err != nil {
		return
	}
	s.sh = s.sh[:0]
	for i := range k {
		b := s.buf[i][hdrLen : hdrLen+size]
		clear(b[s.lens[i]:])
		s.sh = append(s.sh, b)
	}
	for i := range m {
		b := s.at(groupSize + i)
		putHeader(b, kindParity, s.seq, group)
		s.seq++
		b[11], b[12], b[13] = byte(i), byte(k), byte(m)
		s.sh = append(s.sh, b[hdrLen:hdrLen+size])
	}
	if enc.Encode(s.sh) != nil {
		return
	}
	for i := range m {
		s.write(s.buf[groupSize+i][:hdrLen+size])
	}
}

type rxGroup struct {
	id     uint32
	used   bool
	done   bool // complete, or nothing more to gain
	k, m   int
	nd, np int
	have   uint32            // data packets seen, one bit each
	data   [groupSize][]byte // shards, unpadded
	parity [maxParity][]byte
}

// fecReceiver delivers the packets of a lane as they come and rebuilds missing
// ones. Only the counters may be used by others at the same time.
type fecReceiver struct {
	groups *[keepGroups]rxGroup
	free   [][]byte // buffers of bufSize
	limbo  [][]byte // buffers that deliver may still refer to
	out    [][]byte // packets to deliver
	sh     [][]byte

	any  bool
	seen [replayBits / 64]uint64
	top  uint64 // highest seq seen

	want     atomic.Uint64 // packets sent to us, going by their numbers
	received atomic.Uint64
}

func (r *fecReceiver) get() []byte {
	if n := len(r.free); n > 0 {
		b := r.free[n-1]
		r.free = r.free[:n-1]
		return b
	}
	return make([]byte, bufSize)
}

// fresh reports whether seq is new, and remembers it.
func (r *fecReceiver) fresh(seq uint64) bool {
	switch {
	case !r.any:
		r.any, r.top = true, seq
		r.want.Add(1)
	case seq > r.top:
		r.want.Add(seq - r.top)
		for n := r.top + 1; n < seq && n <= r.top+replayBits; n++ {
			r.seen[n%replayBits/64] &^= 1 << (n % 64)
		}
		r.top = seq
	case r.top-seq >= replayBits || r.seen[seq%replayBits/64]&(1<<(seq%64)) != 0:
		return false
	}
	r.seen[seq%replayBits/64] |= 1 << (seq % 64)
	r.received.Add(1)
	return true
}

func (r *fecReceiver) release(g *rxGroup) {
	for i, b := range g.data {
		if b != nil {
			r.limbo = append(r.limbo, b)
			g.data[i] = nil
		}
	}
	for i, b := range g.parity {
		if b != nil {
			r.limbo = append(r.limbo, b)
			g.parity[i] = nil
		}
	}
}

// packet handles one decrypted packet, which lies in a buffer from get and
// belongs to the receiver from now on.
func (r *fecReceiver) packet(b []byte) {
	if len(b) <= hdrLen || !r.fresh(binary.BigEndian.Uint64(b)>>8&(1<<48-1)) {
		r.limbo = append(r.limbo, b)
		return
	}
	if r.groups == nil {
		r.groups = new([keepGroups]rxGroup)
	}
	id, idx, k, m := binary.BigEndian.Uint32(b[7:]), int(b[11]), int(b[12]), int(b[13])
	g := &r.groups[id%keepGroups]
	old := false
	if !g.used || g.id != id {
		if g.used && int32(id-g.id) < 0 { // older than what the slot holds now
			old = true
		} else {
			r.release(g)
			*g = rxGroup{id: id, used: true}
		}
	}
	keep := false
	switch b[0] {
	case kindData:
		sh := b[hdrLen:]
		n := 0
		if len(sh) > 2 {
			n = int(binary.BigEndian.Uint16(sh))
		}
		if n == 0 || n != len(sh)-2 || idx >= groupSize {
			break
		}
		if old {
			r.out = append(r.out, sh[2:])
			break
		}
		if g.have&(1<<idx) != 0 { // rebuilt already
			break
		}
		g.have |= 1 << idx
		g.nd++
		r.out = append(r.out, sh[2:])
		if !g.done {
			g.data[idx], keep = b, true
		}
	case kindParity:
		if old || g.done || idx >= maxParity || g.parity[idx] != nil ||
			k < 1 || k > groupSize || m < 1 || m > maxParity || idx >= m || g.k != 0 && (g.k != k || g.m != m) {
			break
		}
		g.k, g.m = k, m
		g.parity[idx], keep = b, true
		g.np++
	}
	if !keep {
		r.limbo = append(r.limbo, b)
	}
	if old || g.done {
		return
	}
	switch {
	case g.nd == groupSize || g.k != 0 && g.nd >= g.k:
	case g.k != 0 && g.nd+g.np >= g.k:
		r.rebuild(g)
	default:
		return
	}
	g.done = true
	r.release(g)
}

func (r *fecReceiver) rebuild(g *rxGroup) {
	enc, err := codec(g.k, g.m)
	if err != nil {
		return
	}
	size := 0
	for _, p := range g.parity[:g.m] {
		if p != nil {
			if size != 0 && size != len(p)-hdrLen {
				return
			}
			size = len(p) - hdrLen
		}
	}
	r.sh = r.sh[:0]
	for i := range g.k {
		d := g.data[i]
		if d == nil {
			b := r.get()
			r.limbo = append(r.limbo, b)
			r.sh = append(r.sh, b[:0])
			continue
		}
		n := len(d) - hdrLen
		if n > size {
			return
		}
		b := d[hdrLen : hdrLen+size]
		clear(b[n:])
		r.sh = append(r.sh, b)
	}
	for _, p := range g.parity[:g.m] {
		if p != nil {
			p = p[hdrLen:]
		}
		r.sh = append(r.sh, p)
	}
	if enc.ReconstructData(r.sh) != nil {
		return
	}
	for i, sh := range r.sh[:g.k] {
		if g.data[i] != nil || len(sh) < 3 {
			continue
		}
		g.have |= 1 << i
		if n := int(binary.BigEndian.Uint16(sh)); n > 0 && n <= len(sh)-2 {
			r.out = append(r.out, sh[2:2+n])
		}
	}
}

// deliver hands over what is ready and then reuses the buffers.
func (r *fecReceiver) deliver(f func([][]byte)) {
	if len(r.out) > 0 {
		f(r.out)
		r.out = r.out[:0]
	}
	for _, b := range r.limbo {
		if len(r.free) < 4096 {
			r.free = append(r.free, b[:bufSize])
		}
	}
	r.limbo = r.limbo[:0]
}
