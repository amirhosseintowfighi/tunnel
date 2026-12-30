// Package ipsec is a carrier whose packets the kernel encrypts: ESP in tunnel
// mode with AES-256-GCM, through an xfrm interface. FastLane itself only agrees
// on keys and tells the kernel.
//
// Fixed keys would be unsafe: after a restart the packet numbers of a security
// association begin again, and with them an attacker could replay old packets.
// So every session has keys of its own, from a Noise NNpsk0 handshake over UDP:
// both sides prove that they know the shared secret, and somebody who learns the
// secret later cannot read earlier traffic. Sessions are replaced regularly,
// the new one before the old one ends.
package ipsec

import (
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"slices"

	"github.com/flynn/noise"
	"golang.org/x/crypto/chacha20poly1305"
)

// Messages: 4 zero bytes (which tell them from ESP on a shared port, RFC 3948),
// type, session, body.
const (
	mInit    = 1 // entry -> exit: Noise message 1 with the entry's inbound SPI
	mResp    = 2 // exit -> entry: Noise message 2 with the exit's inbound SPI
	mConfirm = 3 // entry -> exit: the entry can receive; from here on they are sealed
	mAck     = 4 // exit -> entry: so can the exit
	mPing    = 5
	mPong    = 6

	headLen = 4 + 1 + 8
)

type sessionID [8]byte

func message(typ byte, id sessionID, body []byte) []byte {
	b := make([]byte, 5, headLen+len(body))
	b[4] = typ
	return append(append(b, id[:]...), body...)
}

func parse(b []byte) (typ byte, id sessionID, body []byte, ok bool) {
	if len(b) < headLen || binary.BigEndian.Uint32(b) != 0 || b[4] < mInit || b[4] > mPong {
		return 0, id, nil, false
	}
	copy(id[:], b[5:])
	return b[4], id, b[headLen:], true
}

// saKeys are the 32 byte key and 4 byte salt of rfc4106(gcm(aes)).
type saKeys [36]byte

// session is one set of keys, as one side sees it.
type session struct {
	id            sessionID
	inSPI, outSPI uint32
	inKey, outKey saKeys
	send, recv    cipher.AEAD // for the messages above
	sent, seen    uint64      // their counters
}

var suite = noise.NewCipherSuite(noise.DH25519, noise.CipherChaChaPoly, noise.HashSHA256)

func handshake(psk []byte, wire string, initiator bool) (*noise.HandshakeState, error) {
	if len(psk) != 32 {
		return nil, errors.New("ipsec: the shared secret must have 32 bytes")
	}
	return noise.NewHandshakeState(noise.Config{CipherSuite: suite, Random: rand.Reader, Pattern: noise.HandshakeNN, Initiator: initiator,
		Prologue: []byte("fastlane ipsec 1 " + wire), PresharedKey: psk, PresharedKeyPlacement: 0})
}

// newSPI is random; 0-255 are reserved.
func newSPI() uint32 {
	for {
		var b [4]byte
		rand.Read(b[:])
		if n := binary.BigEndian.Uint32(b[:]); n > 255 {
			return n
		}
	}
}

func spiOf(payload []byte) (uint32, error) {
	if len(payload) != 4 || binary.BigEndian.Uint32(payload) <= 255 {
		return 0, errors.New("bad SPI")
	}
	return binary.BigEndian.Uint32(payload), nil
}

// offer is a handshake that the entry has begun.
type offer struct {
	s   session
	hs  *noise.HandshakeState
	psk []byte
	msg []byte
}

func begin(psk []byte, wire string) (*offer, error) {
	o := &offer{psk: psk}
	rand.Read(o.s.id[:])
	o.s.inSPI = newSPI()
	var err error
	if o.hs, err = handshake(psk, wire, true); err != nil {
		return nil, err
	}
	b, _, _, err := o.hs.WriteMessage(nil, binary.BigEndian.AppendUint32(nil, o.s.inSPI))
	o.msg = message(mInit, o.s.id, b)
	return o, err
}

// finish reads the exit's answer. A forged one does no harm: the handshake can
// still be finished with the real one.
func (o *offer) finish(body []byte) (*session, error) {
	p, c1, c2, err := o.hs.ReadMessage(nil, body)
	if err != nil {
		return nil, err
	}
	if o.s.outSPI, err = spiOf(p); err != nil {
		return nil, err
	}
	return &o.s, o.s.derive(o.psk, c1, c2, true)
}

// answer reads an init message and makes the reply to it.
func answer(psk []byte, wire string, id sessionID, body []byte) (*session, []byte, error) {
	hs, err := handshake(psk, wire, false)
	if err != nil {
		return nil, nil, err
	}
	p, _, _, err := hs.ReadMessage(nil, body)
	if err != nil {
		return nil, nil, err
	}
	s := &session{id: id, inSPI: newSPI()}
	if s.outSPI, err = spiOf(p); err != nil {
		return nil, nil, err
	}
	b, c1, c2, err := hs.WriteMessage(nil, binary.BigEndian.AppendUint32(nil, s.inSPI))
	if err != nil {
		return nil, nil, err
	}
	return s, message(mResp, id, b), s.derive(psk, c1, c2, false)
}

// derive makes the keys of both directions from what the handshake agreed on.
func (s *session) derive(psk []byte, c1, c2 *noise.CipherState, entry bool) error {
	k1, k2 := c1.UnsafeKey(), c2.UnsafeKey()
	prk, err := hkdf.Extract(sha256.New, slices.Concat(k1[:], k2[:]), psk)
	if err != nil {
		return err
	}
	key := func(label string, n int) (b []byte) {
		if err == nil {
			b, err = hkdf.Expand(sha256.New, prk, "fastlane ipsec 1 "+label, n)
		}
		return b
	}
	up, down := key("esp entry to exit", 36), key("esp exit to entry", 36)
	cup, cdown := key("control entry to exit", 32), key("control exit to entry", 32)
	if err != nil {
		return err
	}
	if !entry {
		up, down, cup, cdown = down, up, cdown, cup
	}
	copy(s.outKey[:], up)
	copy(s.inKey[:], down)
	if s.send, err = chacha20poly1305.New(cup); err != nil {
		return err
	}
	s.recv, err = chacha20poly1305.New(cdown)
	return err
}

func nonce(n uint64) []byte { return binary.BigEndian.AppendUint64(make([]byte, 4), n) }

// seal makes one of the messages after the handshake.
func (s *session) seal(typ byte) []byte {
	s.sent++
	m := message(typ, s.id, binary.BigEndian.AppendUint64(nil, s.sent))
	return s.send.Seal(m, nonce(s.sent), nil, m)
}

// open checks one: made by the other side, and newer than any before it.
func (s *session) open(msg []byte) bool {
	const n = headLen + 8
	if len(msg) != n+chacha20poly1305.Overhead {
		return false
	}
	c := binary.BigEndian.Uint64(msg[headLen:n])
	if c <= s.seen {
		return false
	}
	if _, err := s.recv.Open(nil, nonce(c), msg[n:], msg[:n]); err != nil {
		return false
	}
	s.seen = c
	return true
}
