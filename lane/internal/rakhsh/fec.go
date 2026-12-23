package rakhsh

import (
	"encoding/binary"
	"math"
	"sync"
	"time"

	"github.com/klauspost/reedsolomon"
)

// Datagram mode: IP packets go out one per datagram, at once and without
// retransmission. The TCP connections inside the tunnel already resend and
// already find the speed of the path; a second reliable layer below them only
// fights them on a long, lossy link. What the tunnel adds is forward error
// correction: a few parity packets per group, as many as the loss the peer
// reports calls for, so most losses never reach the connections inside.
//
//	data    1 | seq 4 | group 4 | index 1 | IP packet
//	parity  2 | seq 4 | group 4 | index 1 | k 1 | m 1 | shard
//	report  3 | loss in 1/1000, 2
//
// A shard is the 2-byte length and the packet, padded with zeros to the
// longest one of its group.
const (
	kindData   = 1
	kindParity = 2
	kindReport = 3

	groupSize  = 20                   // data packets per group
	maxParity  = 8                    // parity packets per group
	groupDelay = 8 * time.Millisecond // an unfull group is closed after this
	keepGroups = 256                  // groups the receiver remembers
	hdrData    = 10
	hdrParity  = 12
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

// fecSender numbers packets and adds parity. It is not safe for concurrent use.
type fecSender struct {
	write func([]byte) error
	seq   uint32
	group uint32
	pkts  [][]byte // shards of the open group, unpadded
	size  int      // longest of them
	loss  float64  // reported by the peer
}

func (s *fecSender) send(b []byte) error {
	binary.BigEndian.PutUint32(b[1:], s.seq)
	s.seq++
	return s.write(b)
}

// packet sends one IP packet. full reports that the group should be closed now.
func (s *fecSender) packet(ip []byte) (full bool, err error) {
	b := make([]byte, hdrData+len(ip))
	b[0] = kindData
	binary.BigEndian.PutUint32(b[5:], s.group)
	b[9] = byte(len(s.pkts))
	copy(b[hdrData:], ip)
	sh := make([]byte, 2+len(ip))
	binary.BigEndian.PutUint16(sh, uint16(len(ip)))
	copy(sh[2:], ip)
	s.pkts, s.size = append(s.pkts, sh), max(s.size, len(sh))
	return len(s.pkts) == groupSize, s.send(b)
}

// flush closes the open group and sends its parity.
func (s *fecSender) flush() error {
	k := len(s.pkts)
	if k == 0 {
		return nil
	}
	pkts, size, group := s.pkts, s.size, s.group
	s.pkts, s.size = nil, 0
	s.group++
	m := parityFor(k, s.loss)
	if m == 0 {
		return nil
	}
	enc, err := codec(k, m)
	if err != nil {
		return err
	}
	shards, out := make([][]byte, k+m), make([][]byte, m)
	for i, p := range pkts {
		shards[i] = append(p, make([]byte, size-len(p))...)
	}
	for i := range out {
		b := make([]byte, hdrParity+size)
		b[0] = kindParity
		binary.BigEndian.PutUint32(b[5:], group)
		b[9], b[10], b[11] = byte(i), byte(k), byte(m)
		out[i], shards[k+i] = b, b[hdrParity:]
	}
	if err := enc.Encode(shards); err != nil {
		return err
	}
	for _, b := range out {
		if err := s.send(b); err != nil {
			return err
		}
	}
	return nil
}

type rxGroup struct {
	id     uint32
	used   bool
	k, m   int
	data   [groupSize][]byte // shards, unpadded
	parity [maxParity][]byte
	nd, np int
	done   bool
}

// fecReceiver delivers packets as they come and rebuilds missing ones.
type fecReceiver struct {
	deliver func([]byte)
	groups  [keepGroups]rxGroup

	mu       sync.Mutex // guards the counters, read by the reporter
	any      bool
	top      uint32 // highest seq seen
	from     uint32 // top when the current interval began
	received uint32 // in the interval
}

func (r *fecReceiver) count(seq uint32) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.any {
		r.any, r.top, r.from = true, seq, seq-1
	}
	if int32(seq-r.top) > 0 {
		r.top = seq
	}
	r.received++
}

// takeLoss returns the share of packets lost since the last call, and whether
// enough came to tell.
func (r *fecReceiver) takeLoss() (float64, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	want := r.top - r.from
	if !r.any || want < 50 {
		return 0, false
	}
	l := 1 - float64(r.received)/float64(want)
	r.from, r.received = r.top, 0
	return max(l, 0), true
}

// packet handles one received data or parity datagram.
func (r *fecReceiver) packet(b []byte) {
	if len(b) < hdrData {
		return
	}
	r.count(binary.BigEndian.Uint32(b[1:]))
	id, idx := binary.BigEndian.Uint32(b[5:]), int(b[9])
	g := &r.groups[id%keepGroups]
	if !g.used || g.id != id {
		if g.used && int32(id-g.id) < 0 { // older than what the slot holds now
			if b[0] == kindData {
				r.deliver(b[hdrData:])
			}
			return
		}
		*g = rxGroup{id: id, used: true}
	}
	switch b[0] {
	case kindData:
		if idx >= groupSize || g.data[idx] != nil {
			return
		}
		ip := b[hdrData:]
		sh := make([]byte, 2+len(ip))
		binary.BigEndian.PutUint16(sh, uint16(len(ip)))
		copy(sh[2:], ip)
		g.data[idx] = sh
		g.nd++
		r.deliver(ip)
	case kindParity:
		if len(b) < hdrParity || idx >= maxParity || g.parity[idx] != nil || g.done {
			return
		}
		k, m := int(b[10]), int(b[11])
		if k < 1 || k > groupSize || m < 1 || m > maxParity || idx >= m || g.k != 0 && (g.k != k || g.m != m) {
			return
		}
		g.k, g.m = k, m
		g.parity[idx] = append([]byte(nil), b[hdrParity:]...)
		g.np++
	}
	if g.k == 0 || g.done {
		return
	}
	if g.nd >= g.k {
		g.done, g.parity = true, [maxParity][]byte{}
		return
	}
	if g.nd+g.np >= g.k {
		r.rebuild(g)
	}
}

func (r *fecReceiver) rebuild(g *rxGroup) {
	g.done = true
	enc, err := codec(g.k, g.m)
	if err != nil {
		return
	}
	size := 0
	for _, p := range g.parity {
		size = max(size, len(p))
	}
	shards := make([][]byte, g.k+g.m)
	for i := range g.k {
		if d := g.data[i]; d != nil {
			if len(d) > size {
				return
			}
			shards[i] = append(d[:len(d):len(d)], make([]byte, size-len(d))...)
		}
	}
	copy(shards[g.k:], g.parity[:g.m])
	if enc.ReconstructData(shards) != nil {
		return
	}
	for i := range g.k {
		if g.data[i] != nil {
			continue
		}
		sh := shards[i]
		if n := int(binary.BigEndian.Uint16(sh)); n > 0 && n <= len(sh)-2 {
			g.data[i] = sh[:2+n]
			r.deliver(sh[2 : 2+n])
		}
	}
	g.parity = [maxParity][]byte{}
}
