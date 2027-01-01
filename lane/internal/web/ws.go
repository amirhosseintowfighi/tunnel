package web

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"sync"
	"time"
)

// The frames of RFC 6455. No extension is ever agreed on, so the reserved bits
// are always zero.
const (
	opMore   = 0x0
	opText   = 0x1
	opBinary = 0x2
	opClose  = 0x8
	opPing   = 0x9
	opPong   = 0xa

	wsWrite      = 64 << 10  // more than this goes out as several messages
	wsMaxFrame   = 128 << 10 // taken from the other side
	wsMaxMessage = 1 << 20   // all fragments of a message together
)

// wsConn is a byte stream in the binary messages of a WebSocket. Where one
// message ends and the next begins means nothing to the reader.
type wsConn struct {
	net.Conn
	br     *bufio.Reader
	client bool // masks what it sends, and gets nothing masked

	// the frame that is being read
	left   int64
	key    [4]byte
	at     int
	open   bool // a fragmented message is not complete yet
	size   int64
	closed error

	mu   sync.Mutex // one frame at a time
	buf  []byte
	once sync.Once

	pmu     sync.Mutex
	ping    []byte // the newest one, not answered yet
	ponging bool
}

func newWS(c net.Conn, br *bufio.Reader, client bool) *wsConn {
	return &wsConn{Conn: c, br: br, client: client}
}

// mask xors b with key, the first byte with key[at%4].
func mask(b []byte, key [4]byte, at int) {
	var k [8]byte
	for i := range k {
		k[i] = key[(at+i)%4]
	}
	w := binary.LittleEndian.Uint64(k[:])
	for len(b) >= 8 {
		binary.LittleEndian.PutUint64(b, binary.LittleEndian.Uint64(b)^w)
		b = b[8:]
	}
	for i := range b {
		b[i] ^= k[i]
	}
}

// appendFrame adds one whole message to f.
func appendFrame(f []byte, op byte, p []byte, masked bool) []byte {
	m := byte(0)
	if masked {
		m = 0x80
	}
	f = append(f, 0x80|op)
	switch {
	case len(p) < 126:
		f = append(f, m|byte(len(p)))
	case len(p) <= 0xffff:
		f = binary.BigEndian.AppendUint16(append(f, m|126), uint16(len(p)))
	default:
		f = binary.BigEndian.AppendUint64(append(f, m|127), uint64(len(p)))
	}
	if !masked {
		return append(f, p...)
	}
	var key [4]byte
	binary.LittleEndian.PutUint32(key[:], rand.Uint32())
	f = append(f, key[:]...)
	n := len(f)
	f = append(f, p...)
	mask(f[n:], key, 0)
	return f
}

func (w *wsConn) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for done := 0; done < len(p); {
		n := min(len(p)-done, wsWrite)
		w.buf = appendFrame(w.buf[:0], opBinary, p[done:done+n], w.client)
		if _, err := w.Conn.Write(w.buf); err != nil {
			return done, err
		}
		done += n
	}
	return len(p), nil
}

type frameError struct {
	code uint16
	why  string
}

func (e frameError) Error() string { return "bad WebSocket frame: " + e.why }

func (w *wsConn) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	for w.left == 0 {
		if w.closed != nil {
			return 0, w.closed
		}
		if err := w.next(); err != nil {
			w.closed = err
			var bad frameError
			if errors.As(err, &bad) {
				w.bye(bad.code)
			}
			return 0, err
		}
	}
	n, err := w.br.Read(p[:min(int64(len(p)), w.left)])
	if !w.client {
		mask(p[:n], w.key, w.at)
		w.at += n
	}
	w.left -= int64(n)
	if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}

// next reads the head of a frame, and all of it if it is a control frame.
func (w *wsConn) next() error {
	var h [8]byte
	if _, err := io.ReadFull(w.br, h[:2]); err != nil {
		return err
	}
	fin, op, masked, n := h[0]&0x80 != 0, h[0]&0xf, h[1]&0x80 != 0, int64(h[1]&0x7f)
	switch {
	case h[0]&0x70 != 0:
		return frameError{1002, "reserved bits"}
	case masked == w.client:
		return frameError{1002, "masked by the wrong side"}
	}
	if op >= opClose {
		if !fin || n > 125 {
			return frameError{1002, "a control frame in pieces or too long"}
		}
		return w.control(op, int(n))
	}
	switch n {
	case 126:
		if _, err := io.ReadFull(w.br, h[:2]); err != nil {
			return err
		}
		if n = int64(binary.BigEndian.Uint16(h[:])); n < 126 {
			return frameError{1002, "a length written too long"}
		}
	case 127:
		if _, err := io.ReadFull(w.br, h[:8]); err != nil {
			return err
		}
		v := binary.BigEndian.Uint64(h[:])
		if v <= 0xffff {
			return frameError{1002, "a length written too long"}
		}
		n = int64(min(v, wsMaxFrame+1))
	}
	switch {
	case op == opText:
		return frameError{1003, "text"}
	case op != opMore && op != opBinary:
		return frameError{1002, fmt.Sprintf("unknown kind %d", op)}
	case (op == opMore) != w.open:
		return frameError{1002, "fragments out of order"}
	}
	if op == opBinary {
		w.size = 0
	}
	if w.size += n; n > wsMaxFrame || w.size > wsMaxMessage {
		return frameError{1009, "too large"}
	}
	if err := w.readKey(); err != nil {
		return err
	}
	w.open, w.left = !fin, n
	return nil
}

func (w *wsConn) readKey() error {
	w.at = 0
	if w.client {
		return nil
	}
	_, err := io.ReadFull(w.br, w.key[:])
	return err
}

func (w *wsConn) control(op byte, n int) error {
	if err := w.readKey(); err != nil {
		return err
	}
	p := make([]byte, n)
	if _, err := io.ReadFull(w.br, p); err != nil {
		return err
	}
	if !w.client {
		mask(p, w.key, 0)
	}
	switch op {
	case opPong:
	case opPing:
		w.answer(p)
	case opClose:
		w.bye(1000)
		return io.EOF
	default:
		return frameError{1002, fmt.Sprintf("unknown kind %d", op)}
	}
	return nil
}

// answer sends a pong without making the reader wait for the writer: when both
// sides wait for each other to read, nothing moves any more. Of several pings
// that came meanwhile only the last is answered, as the RFC allows.
func (w *wsConn) answer(p []byte) {
	w.pmu.Lock()
	defer w.pmu.Unlock()
	w.ping = p
	if w.ponging {
		return
	}
	w.ponging = true
	go func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		w.pmu.Lock()
		p := w.ping
		w.ponging = false
		w.pmu.Unlock()
		w.Conn.Write(appendFrame(nil, opPong, p, w.client))
	}()
}

// bye sends the one close frame of this side, unless a write is stuck.
func (w *wsConn) bye(code uint16) {
	w.once.Do(func() {
		if !w.mu.TryLock() {
			return
		}
		defer w.mu.Unlock()
		w.Conn.SetWriteDeadline(time.Now().Add(time.Second))
		w.Conn.Write(appendFrame(nil, opClose, binary.BigEndian.AppendUint16(nil, code), w.client))
	})
}

func (w *wsConn) Close() error {
	w.bye(1000)
	return w.Conn.Close()
}
