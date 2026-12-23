package rakhsh

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"sync"
	"time"

	"lane/internal/tun"
)

// alpnDatagram marks datagram mode in the DTLS handshake. A peer that does not
// know it does not answer it, and then both use KCP as before.
const alpnDatagram = "c-webrtc"

// datagrams moves packets between dev and an established DTLS session until
// either fails or the peer goes silent.
func datagrams(ctx context.Context, c net.Conn, dev tun.Device) error {
	in := packets(dev)
	errc := make(chan error, 2)
	stop := make(chan struct{})
	defer close(stop)

	var mu sync.Mutex // guards s
	s := &fecSender{write: func(b []byte) error { _, err := c.Write(b); return err }}
	rx := &fecReceiver{deliver: func(p []byte) { dev.Write(p) }}

	go func() { // device -> peer
		var timer <-chan time.Time
		for {
			var err error
			select {
			case <-stop:
				return
			case p, ok := <-in:
				if !ok {
					errc <- io.EOF
					return
				}
				mu.Lock()
				full, e := s.packet(p)
				if err = e; full && err == nil {
					err = s.flush()
				}
				mu.Unlock()
				if full {
					timer = nil
				} else if timer == nil {
					timer = time.After(groupDelay)
				}
			case <-timer:
				timer = nil
				mu.Lock()
				err = s.flush()
				mu.Unlock()
			}
			if err != nil {
				errc <- err
				return
			}
		}
	}()
	go func() { // peer -> device
		buf := make([]byte, 65536)
		for {
			c.SetReadDeadline(time.Now().Add(popts.Idle))
			n, err := c.Read(buf)
			if err != nil {
				errc <- err
				return
			}
			switch {
			case n == 3 && buf[0] == kindReport:
				l := float64(binary.BigEndian.Uint16(buf[1:])) / 1000
				mu.Lock()
				if s.loss = l; l < 0 || l > 1 {
					s.loss = 0
				}
				mu.Unlock()
			case n > 0 && (buf[0] == kindData || buf[0] == kindParity):
				rx.packet(buf[:n])
			}
		}
	}()

	// The report tells the peer how much parity to send. It doubles as the
	// keepalive when there is no traffic.
	t := time.NewTicker(time.Second)
	defer t.Stop()
	loss, last := 0.0, time.Time{}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errc:
			return err
		case <-t.C:
		}
		l, ok := rx.takeLoss()
		if ok && l > loss {
			loss = l // react to loss at once, relax slowly
		} else if ok {
			loss = 0.8*loss + 0.2*l
		}
		if !ok && time.Since(last) < popts.Keepalive {
			continue
		}
		last = time.Now()
		b := []byte{kindReport, 0, 0}
		binary.BigEndian.PutUint16(b[1:], uint16(loss*1000))
		if _, err := c.Write(b); err != nil {
			return err
		}
	}
}

// packets returns the queue of a device, giving it a reader if it has none.
func packets(dev tun.Device) <-chan []byte {
	if pk, ok := dev.(tun.Packeter); ok {
		return pk.Packets()
	}
	ch := make(chan []byte, 64)
	go func() {
		defer close(ch)
		buf := make([]byte, 65536)
		for {
			n, err := dev.Read(buf)
			if err != nil {
				return
			}
			ch <- append([]byte(nil), buf[:n]...)
		}
	}()
	return ch
}
