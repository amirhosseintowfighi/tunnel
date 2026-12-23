package rakhsh

import (
	"bytes"
	"math/rand"
	"testing"
)

// run sends n packets through a link that loses, reorders and repeats, and
// returns the share that arrived.
func runFEC(t *testing.T, n int, loss, reported float64) float64 {
	rnd := rand.New(rand.NewSource(1))
	sent, got := map[string]bool{}, 0
	rx := &fecReceiver{deliver: func(p []byte) {
		if !sent[string(p)] {
			t.Fatal("a packet that was not sent, or twice")
		}
		delete(sent, string(p))
		got++
	}}
	var held [][]byte
	tx := &fecSender{loss: reported, write: func(b []byte) error {
		if rnd.Float64() < loss {
			return nil
		}
		held = append(held, bytes.Clone(b))
		if len(held) == 6 {
			rnd.Shuffle(6, func(i, j int) { held[i], held[j] = held[j], held[i] })
			for _, h := range held {
				rx.packet(h)
			}
			if rnd.Intn(100) == 0 {
				rx.packet(held[0]) // a duplicate
			}
			held = nil
		}
		return nil
	}}
	for range n {
		p := make([]byte, 40+rnd.Intn(1160))
		rnd.Read(p)
		sent[string(p)] = true
		full, err := tx.packet(p)
		if err != nil {
			t.Fatal(err)
		}
		if full || rnd.Intn(30) == 0 { // now and then the group timer
			tx.flush()
		}
	}
	if l, ok := rx.takeLoss(); !ok || l > loss+0.03 || l < loss-0.03 {
		t.Errorf("measured loss %.3f, real %.3f", l, loss)
	}
	return float64(got) / float64(n)
}

func TestFECRebuildsLosses(t *testing.T) {
	for _, l := range []float64{0, 0.01, 0.05, 0.10} {
		if r := runFEC(t, 20000, l, l); r < 0.99 {
			t.Errorf("loss %.0f%%: only %.2f%% arrived", l*100, r*100)
		}
	}
	if r := runFEC(t, 20000, 0.05, 0.05); r < 0.995 {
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
	rx := &fecReceiver{deliver: func([]byte) {}}
	rnd := rand.New(rand.NewSource(2))
	for range 200000 {
		b := make([]byte, 1+rnd.Intn(40))
		rnd.Read(b)
		b[0] = byte(1 + rnd.Intn(2))
		if len(b) > 11 {
			b[5], b[6], b[7], b[8], b[9], b[10], b[11] = 0, 0, 0, byte(rnd.Intn(4)), byte(rnd.Intn(22)), byte(rnd.Intn(22)), byte(rnd.Intn(10))
		}
		rx.packet(b)
	}
}
