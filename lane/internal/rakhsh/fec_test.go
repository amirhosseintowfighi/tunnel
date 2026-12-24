package rakhsh

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	"testing"
)

// runFEC sends n packets through a link that loses, reorders and repeats, and
// returns the share that arrived.
func runFEC(t *testing.T, n int, loss, reported float64) float64 {
	rnd := rand.New(rand.NewSource(1))
	sent, got := map[string]bool{}, 0
	rx := &fecReceiver{}
	give := func(b []byte) {
		buf := rx.get()
		rx.packet(buf[:copy(buf, b)])
		rx.deliver(func(pkts [][]byte) {
			for _, p := range pkts {
				if !sent[string(p)] {
					t.Fatal("a packet that was not sent, or twice")
				}
				delete(sent, string(p))
				got++
			}
		})
	}
	var held [][]byte
	tx := &fecSender{loss: func() float64 { return reported }, write: func(b []byte) {
		if rnd.Float64() < loss {
			return
		}
		held = append(held, bytes.Clone(b))
		if len(held) == 6 {
			rnd.Shuffle(6, func(i, j int) { held[i], held[j] = held[j], held[i] })
			for _, h := range held {
				give(h)
			}
			give(held[0]) // a duplicate
			held = nil
		}
	}}
	for range n {
		p := make([]byte, 40+rnd.Intn(1160))
		rnd.Read(p)
		sent[string(p)] = true
		tx.packet(p)
		if rnd.Intn(30) == 0 { // now and then the group timer
			tx.flush()
		}
	}
	if l := 1 - float64(rx.received.Load())/float64(rx.want.Load()); l > loss+0.01 || l < loss-0.01 {
		t.Errorf("measured loss %.3f, real %.3f", l, loss)
	}
	if len(rx.free) > (groupSize+maxParity)*keepGroups {
		t.Errorf("%d buffers", len(rx.free))
	}
	return float64(got) / float64(n)
}

func TestFECRebuildsLosses(t *testing.T) {
	for _, l := range []float64{0, 0.01, 0.05, 0.10} {
		if r := runFEC(t, 20000, l, l); r < 0.99 {
			t.Errorf("loss %.0f%%: only %.2f%% arrived", l*100, r*100)
		}
	}
	if r := runFEC(t, 20000, 0.05, 0.05); r < 0.994 {
		t.Errorf("5%% loss: %.2f%% arrived", r*100)
	}
}

func TestParityFollowsLoss(t *testing.T) {
	if parityFor(3, 0) != 0 || parityFor(groupSize, 0) != 1 {
		t.Error("a clean path should cost next to nothing")
	}
	if parityFor(1, 0.05) < 1 || parityFor(groupSize, 0.05) < 2 || parityFor(groupSize, 1) != maxParity {
		t.Error("parity does not follow the loss")
	}
}

func TestReceiverSurvivesGarbage(t *testing.T) {
	rx := &fecReceiver{}
	rnd := rand.New(rand.NewSource(2))
	for i := range 200000 {
		b := rx.get()[:1+rnd.Intn(60)]
		rnd.Read(b)
		if len(b) > hdrLen {
			putHeader(b, byte(1+rnd.Intn(2)), uint64(i), uint32(rnd.Intn(4)))
			b[11], b[12], b[13] = byte(rnd.Intn(22)), byte(rnd.Intn(22)), byte(rnd.Intn(10))
			if len(b) > hdrLen+2 && rnd.Intn(2) == 0 {
				binary.BigEndian.PutUint16(b[hdrLen:], uint16(len(b)-hdrLen-2))
			}
		}
		rx.packet(b)
		rx.deliver(func([][]byte) {})
	}
}

func TestRecords(t *testing.T) {
	key := make([]byte, recKeyLen)
	rand.New(rand.NewSource(3)).Read(key)
	h, err := newHalf(key)
	if err != nil {
		t.Fatal(err)
	}
	s := &sealer{half: h}
	var tmp scratch
	msg := []byte("an IP packet")
	for lane := range lanes {
		r := s.seal(make([]byte, 0, 200), msg, lane, &tmp)
		if l, ok := h.lane(r); !ok || l != lane {
			t.Fatalf("lane %d, %v; want %d", l, ok, lane)
		}
		// a DTLS 1.2 application data record of epoch 1
		if !bytes.Equal(r[:5], []byte{23, 0xfe, 0xfd, 0, 1}) || int(binary.BigEndian.Uint16(r[11:])) != len(r)-13 {
			t.Fatalf("header % x", r[:13])
		}
		p, err := h.open(make([]byte, 0, 200), r, &tmp)
		if err != nil || !bytes.Equal(p, msg) {
			t.Fatal(p, err)
		}
		for i := range r {
			bad := bytes.Clone(r)
			bad[i] ^= 1
			if l, ok := h.lane(bad); ok && l == lane {
				if _, err := h.open(make([]byte, 0, 200), bad, &tmp); err == nil {
					t.Fatalf("byte %d changed and nobody noticed", i)
				}
			}
		}
	}
}

func TestReplayedPacketIsDropped(t *testing.T) {
	r := &fecReceiver{}
	for _, c := range []struct {
		seq uint64
		ok  bool
	}{{5, true}, {5, false}, {3, true}, {3, false}, {5 + replayBits, true}, {5, false}, {4 + replayBits, true}, {6, true}, {9 * replayBits, true}, {8*replayBits + 1, true}} {
		if r.fresh(c.seq) != c.ok {
			t.Errorf("seq %d: want %v", c.seq, c.ok)
		}
	}
}
