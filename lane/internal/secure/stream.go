package secure

import (
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"time"

	"github.com/flynn/noise"
)

// Stream protects a byte stream between two ends that share a secret:
// Noise_NNpsk0_25519_ChaChaPoly_BLAKE2s, then messages of a 2-byte length and
// the ciphertext. Each connection has keys of its own (forward secrecy), and
// whoever does not know the secret can neither read nor take part. It is for
// carriers whose helper program does not protect what it carries.
type Stream struct {
	net.Conn
	send, recv   *noise.CipherState
	sentN, recvN int
	wbuf, rbuf   []byte
	rest         []byte // decrypted, not read yet
}

const (
	streamPlain = 16 << 10 // plaintext per message
	streamRekey = 1 << 16  // messages between two keys (Noise REKEY): 1 GB at most
	streamHello = 10 * time.Second
)

var errSecret = errors.New("the other end does not have the same secret")

// NewStream runs the handshake on c; the dialing end is the initiator.
func NewStream(c net.Conn, secret []byte, initiator bool) (*Stream, error) {
	if len(secret) < 16 {
		return nil, errors.New("the shared secret is missing or too short")
	}
	psk, err := hkdf.Key(sha256.New, secret, nil, "fastlane stream 1", 32)
	if err != nil {
		return nil, err
	}
	hs, err := noise.NewHandshakeState(noise.Config{CipherSuite: suite, Pattern: noise.HandshakeNN, Initiator: initiator,
		Prologue: []byte("fastlane-stream/1"), PresharedKey: psk})
	if err != nil {
		return nil, err
	}
	c.SetDeadline(time.Now().Add(streamHello))
	defer c.SetDeadline(time.Time{})
	const size = 32 + 16 // an ephemeral key and the tag of an empty payload
	in := make([]byte, size)
	s := &Stream{Conn: c}
	if initiator {
		m, _, _, err := hs.WriteMessage(nil, nil)
		if err != nil {
			return nil, err
		}
		if _, err := c.Write(m); err != nil {
			return nil, err
		}
		if _, err := io.ReadFull(c, in); err != nil {
			return nil, err
		}
		if _, s.send, s.recv, err = hs.ReadMessage(nil, in); err != nil {
			return nil, errSecret
		}
		return s, nil
	}
	if _, err := io.ReadFull(c, in); err != nil {
		return nil, err
	}
	if _, _, _, err := hs.ReadMessage(nil, in); err != nil {
		return nil, errSecret
	}
	m, recv, send, err := hs.WriteMessage(nil, nil)
	if err != nil {
		return nil, err
	}
	s.send, s.recv = send, recv
	_, err = c.Write(m)
	return s, err
}

// Write is not safe for concurrent use, nor is Read.
func (s *Stream) Write(p []byte) (int, error) {
	n := len(p)
	s.wbuf = s.wbuf[:0]
	for len(p) > 0 {
		part := p[:min(len(p), streamPlain)]
		p = p[len(part):]
		s.wbuf = binary.BigEndian.AppendUint16(s.wbuf, uint16(len(part)+16))
		var err error
		if s.wbuf, err = s.send.Encrypt(s.wbuf, nil, part); err != nil {
			return 0, err
		}
		if s.sentN++; s.sentN%streamRekey == 0 {
			s.send.Rekey()
		}
	}
	if _, err := s.Conn.Write(s.wbuf); err != nil {
		return 0, err
	}
	return n, nil
}

func (s *Stream) Read(p []byte) (int, error) {
	for len(s.rest) == 0 {
		// The deadline may pass in the middle of a message; the stream is of no
		// use after that, and its owner closes it.
		var h [2]byte
		if _, err := io.ReadFull(s.Conn, h[:]); err != nil {
			return 0, err
		}
		n := int(binary.BigEndian.Uint16(h[:]))
		if n < 16 || n > streamPlain+16 {
			return 0, errors.New("bad message length")
		}
		if cap(s.rbuf) < n {
			s.rbuf = make([]byte, streamPlain+16)
		}
		b := s.rbuf[:n]
		if _, err := io.ReadFull(s.Conn, b); err != nil {
			return 0, err
		}
		pt, err := s.recv.Decrypt(b[:0], nil, b)
		if err != nil {
			return 0, errors.New("a message was changed on the way")
		}
		if s.recvN++; s.recvN%streamRekey == 0 {
			s.recv.Rekey()
		}
		s.rest = pt
	}
	n := copy(p, s.rest)
	s.rest = s.rest[n:]
	return n, nil
}
