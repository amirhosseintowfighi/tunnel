// Package secure implements the cryptographic session used by the lanes:
// Noise_IK_25519_ChaChaPoly_BLAKE2s for the handshake (initiator knows the
// server static key, so an unauthenticated scanner gets no reply at all) and
// explicit-nonce AEAD frames for transport so that loss/reordering on UDP,
// DNS-shaped or ICMP-shaped carriers never desynchronises the session.
package secure

import (
	"encoding/binary"
	"errors"
	"sync"
	"time"

	"github.com/flynn/noise"
	"golang.org/x/crypto/curve25519"
)

var suite = noise.NewCipherSuite(noise.DH25519, noise.CipherChaChaPoly, noise.HashBLAKE2s)

var prologue = []byte("lane/1")

const maxSkew = 90 * time.Second

func GenerateKey() (noise.DHKey, error) { return suite.GenerateKeypair(nil) }

// Initiator is a pending client-side handshake.
type Initiator struct{ hs *noise.HandshakeState }

// NewInitiator returns the first handshake message (carries a timestamp for
// replay resistance).
func NewInitiator(static noise.DHKey, serverPub []byte) (*Initiator, []byte, error) {
	hs, err := noise.NewHandshakeState(noise.Config{
		CipherSuite: suite, Pattern: noise.HandshakeIK, Initiator: true,
		StaticKeypair: static, PeerStatic: serverPub, Prologue: prologue,
	})
	if err != nil {
		return nil, nil, err
	}
	var ts [8]byte
	binary.BigEndian.PutUint64(ts[:], uint64(time.Now().UnixNano()))
	msg, _, _, err := hs.WriteMessage(nil, ts[:])
	if err != nil {
		return nil, nil, err
	}
	return &Initiator{hs}, msg, nil
}

func (i *Initiator) Finish(msg2 []byte) (*Session, error) {
	_, cs1, cs2, err := i.hs.ReadMessage(nil, msg2)
	if err != nil {
		return nil, err
	}
	if cs1 == nil || cs2 == nil {
		return nil, errors.New("handshake incomplete")
	}
	return newSession(cs1, cs2, i.hs.PeerStatic()), nil
}

// Respond processes msg1. allowed decides whether the initiator's static key
// may connect; on any failure the caller must stay silent.
func Respond(static noise.DHKey, msg1 []byte, allowed func(pub []byte) bool) (*Session, []byte, error) {
	hs, err := noise.NewHandshakeState(noise.Config{
		CipherSuite: suite, Pattern: noise.HandshakeIK, Initiator: false,
		StaticKeypair: static, Prologue: prologue,
	})
	if err != nil {
		return nil, nil, err
	}
	payload, _, _, err := hs.ReadMessage(nil, msg1)
	if err != nil {
		return nil, nil, err
	}
	if len(payload) != 8 {
		return nil, nil, errors.New("bad payload")
	}
	ts := time.Unix(0, int64(binary.BigEndian.Uint64(payload)))
	if d := time.Since(ts); d > maxSkew || d < -maxSkew {
		return nil, nil, errors.New("stale handshake")
	}
	if !allowed(hs.PeerStatic()) {
		return nil, nil, errors.New("peer not allowed")
	}
	msg2, cs1, cs2, err := hs.WriteMessage(nil, nil)
	if err != nil {
		return nil, nil, err
	}
	// responder: cs1 decrypts initiator->responder, cs2 encrypts responder->initiator
	return newSession(cs2, cs1, hs.PeerStatic()), msg2, nil
}

const winBits = 2048

// Session holds directional keys with an explicit 64-bit nonce per frame.
type Session struct {
	Peer   []byte
	send   noise.Cipher
	recv   noise.Cipher
	mu     sync.Mutex
	txN    uint64
	rxMax  uint64
	rxSeen [winBits / 64]uint64
	rxAny  bool
}

func newSession(sendCS, recvCS *noise.CipherState, peer []byte) *Session {
	return &Session{Peer: append([]byte(nil), peer...), send: sendCS.Cipher(), recv: recvCS.Cipher()}
}

// Seal returns nonce(8) || ciphertext.
func (s *Session) Seal(plain []byte) []byte {
	s.mu.Lock()
	n := s.txN
	s.txN++
	s.mu.Unlock()
	out := make([]byte, 8, 8+len(plain)+16)
	binary.BigEndian.PutUint64(out, n)
	return s.send.Encrypt(out, n, nil, plain)
}

var ErrReplay = errors.New("replayed or too old")

func (s *Session) Open(pkt []byte) ([]byte, error) {
	if len(pkt) < 8+16 {
		return nil, errors.New("short frame")
	}
	n := binary.BigEndian.Uint64(pkt)
	if !s.fresh(n) {
		return nil, ErrReplay
	}
	pt, err := s.recv.Decrypt(nil, n, nil, pkt[8:])
	if err != nil {
		return nil, err
	}
	s.mark(n)
	return pt, nil
}

func (s *Session) fresh(n uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.rxAny || n > s.rxMax {
		return true
	}
	if s.rxMax-n >= winBits {
		return false
	}
	return s.rxSeen[(n%winBits)/64]&(1<<(n%64)) == 0
}

func (s *Session) mark(n uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.rxAny {
		s.rxAny, s.rxMax = true, n
	}
	for s.rxMax < n { // advance window, clearing slots that fall out
		s.rxMax++
		s.rxSeen[(s.rxMax%winBits)/64] &^= 1 << (s.rxMax % 64)
	}
	s.rxSeen[(n%winBits)/64] |= 1 << (n % 64)
}

// PublicFromPrivate derives the X25519 public key.
func PublicFromPrivate(priv []byte) ([]byte, error) {
	return curve25519.X25519(priv, curve25519.Basepoint)
}
