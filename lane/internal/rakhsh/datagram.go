package rakhsh

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"net"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/pion/dtls/v3"

	"lane/internal/shim"
	"lane/internal/tun"
)

// alpnDatagram marks datagram mode in the DTLS handshake. A peer that does not
// know it does not answer it, and then both use KCP as before.
const alpnDatagram = "webrtc"

const (
	groupDelay = 8 * time.Millisecond // an unfull group is closed after this
	laneQueue  = 64                   // batches waiting for one worker
	sendRun    = 128                  // packets collected for one write
)

func workers() int { return max(1, min(runtime.GOMAXPROCS(0), 8)) }

type rxWork struct {
	lane int
	rx   *shim.Rx
	pkts [][]byte
}

// session is the data path of an established DTLS session.
type session struct {
	tx   sealer
	rx   *half
	peer *shim.Peer
	dev  tun.Device

	loss  atomic.Uint64 // float64 bits, reported by the peer
	last  atomic.Int64  // unix ns of the last good packet
	recv  [lanes]*fecReceiver
	work  []chan rxWork
	ended chan struct{}
}

func newSession(dc *dtls.Conn, peer *shim.Peer, dev tun.Device, client bool) (*session, error) {
	st, ok := dc.ConnectionState()
	if !ok {
		return nil, errors.New("no DTLS state")
	}
	key, err := st.ExportKeyingMaterial(exporterLabel, nil, 2*recKeyLen)
	if err != nil {
		return nil, err
	}
	up, err := newHalf(key[:recKeyLen]) // client -> server
	if err != nil {
		return nil, err
	}
	down, err := newHalf(key[recKeyLen:])
	if err != nil {
		return nil, err
	}
	if !client {
		up, down = down, up
	}
	s := &session{rx: down, peer: peer, dev: dev, ended: make(chan struct{})}
	s.tx.half = up
	s.last.Store(time.Now().UnixNano())
	for i := range s.recv {
		s.recv[i] = &fecReceiver{}
	}
	for range workers() {
		s.work = append(s.work, make(chan rxWork, laneQueue))
	}
	return s, nil
}

// Lane and Give make the session a shim.Sink.
func (s *session) Lane(p []byte) (int, bool) { return s.rx.lane(p) }

func (s *session) Give(lane int, rx *shim.Rx, pkts [][]byte) {
	select {
	case s.work[lane%len(s.work)] <- rxWork{lane, rx, pkts}:
	default: // this processor is behind: drop, like a full router queue
		rx.Release()
	}
}

// run moves packets until ctx ends, the socket fails or the peer goes silent.
func (s *session) run(ctx context.Context, dc *dtls.Conn) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	errc := make(chan error, 8+len(s.work))
	fail := func(err error) {
		select {
		case errc <- err:
		default:
		}
	}
	for _, w := range s.work {
		go s.receive(ctx, w)
	}
	s.peer.SetSink(s)
	go func() { // the library gets everything that is not data, such as the peer's goodbye
		_, err := io.Copy(io.Discard, dc)
		if err == nil {
			err = errors.New("the peer ended the session")
		}
		fail(err)
	}()
	go s.send(ctx, fail)

	// The report tells the peer how much parity to send. It doubles as the
	// keepalive when there is no traffic.
	t := time.NewTicker(time.Second)
	defer t.Stop()
	var tmp scratch
	var want, received, seq uint64
	loss, last := 0.0, time.Time{}
	plain, rec := make([]byte, hdrLen+2), make([]byte, 0, 128)
	for {
		var w, r uint64
		for _, l := range s.recv {
			r += l.received.Load() // before want: what comes meanwhile must not look lost
			w += l.want.Load()
		}
		enough := w-want >= 50
		if enough {
			l := max(0, 1-float64(r-received)/float64(w-want))
			if want, received = w, r; l > loss {
				loss = l // react to loss at once, relax slowly
			} else {
				loss = 0.8*loss + 0.2*l
			}
		}
		if enough || time.Since(last) >= popts.Keepalive {
			last = time.Now()
			putHeader(plain, kindReport, seq, 0)
			seq++
			binary.BigEndian.PutUint16(plain[hdrLen:], uint16(loss*1000))
			if err := s.peer.WriteBatch([][]byte{s.tx.seal(rec, plain, reportLane, &tmp)}); errors.Is(err, net.ErrClosed) {
				return err
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errc:
			return err
		case <-t.C:
		}
		if time.Since(time.Unix(0, s.last.Load())) > popts.Idle {
			return errors.New("the peer went silent")
		}
	}
}

// send divides the device's packets among the lanes.
func (s *session) send(ctx context.Context, fail func(error)) {
	in := tun.Batches(ctx, s.dev)
	n := min(workers(), reportLane)
	if n == 1 {
		s.sendLane(ctx, 0, in, fail)
		return
	}
	var out [lanes]chan *tun.Batch
	for i := range n {
		out[i] = make(chan *tun.Batch, laneQueue)
		go s.sendLane(ctx, i, out[i], fail)
	}
	defer func() {
		for i := range n {
			close(out[i])
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case b, ok := <-in:
			if !ok {
				fail(io.EOF)
				return
			}
			if !b.Take(time.Now()) || len(b.Pkts) == 0 {
				continue
			}
			select {
			case out[tun.FlowHash(b.Pkts[0])%uint32(n)] <- b:
			default:
				b.Free()
			}
		}
	}
}

func (s *session) sendLane(ctx context.Context, lane int, in <-chan *tun.Batch, fail func(error)) {
	var tmp scratch
	var bufs, out [][]byte
	flush := func() {
		if len(out) > 0 {
			if err := s.peer.WriteBatch(out); errors.Is(err, net.ErrClosed) {
				fail(err)
			}
			out = out[:0]
		}
	}
	f := &fecSender{
		loss: func() float64 { return math.Float64frombits(s.loss.Load()) },
		write: func(p []byte) {
			i := len(out)
			if i == len(bufs) {
				bufs = append(bufs, make([]byte, bufSize))
			}
			out = append(out, s.tx.seal(bufs[i], p, lane, &tmp))
		},
	}
	add := func(b *tun.Batch) {
		for _, p := range b.Pkts {
			f.packet(p)
		}
		b.Free()
	}
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	armed := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			armed = false
			f.flush()
		case b, ok := <-in:
			if !ok {
				fail(io.EOF)
				return
			}
			add(b)
		more:
			for len(out) < sendRun {
				select {
				case b, ok := <-in:
					if !ok {
						break more
					}
					add(b)
				default:
					break more
				}
			}
		}
		flush()
		switch {
		case f.k == 0 && armed:
			timer.Stop()
			armed = false
		case f.k > 0 && !armed:
			timer.Reset(groupDelay)
			armed = true
		}
	}
}

// receive opens the packets of some lanes.
func (s *session) receive(ctx context.Context, in <-chan rxWork) {
	var tmp scratch
	write := func(p [][]byte) { tun.WriteBatch(s.dev, p) }
	for {
		var w rxWork
		select {
		case <-ctx.Done():
			for { // give back what is still queued
				select {
				case w := <-in:
					w.rx.Release()
				case <-time.After(time.Second):
					return
				}
			}
		case w = <-in:
		}
		r := s.recv[w.lane]
		good := false
		for _, p := range w.pkts {
			if len(p) > bufSize {
				continue
			}
			buf := r.get()
			b, err := s.rx.open(buf, p, &tmp)
			if err != nil || len(b) <= hdrLen {
				r.limbo = append(r.limbo, buf)
				continue
			}
			good = true
			if b[0] == kindReport {
				if r.fresh(binary.BigEndian.Uint64(b)>>8&(1<<48-1)) && len(b) >= hdrLen+2 {
					l := float64(binary.BigEndian.Uint16(b[hdrLen:])) / 1000
					s.loss.Store(math.Float64bits(min(l, 1)))
				}
				r.limbo = append(r.limbo, b)
				continue
			}
			r.packet(b)
		}
		w.rx.Release()
		if good {
			s.last.Store(time.Now().UnixNano())
		}
		r.deliver(write)
	}
}
