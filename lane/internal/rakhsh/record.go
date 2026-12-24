package rakhsh

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"sync/atomic"
)

// The data packets of a session look like, and are protected like, the
// application data records of DTLS 1.2 with AES-128-GCM:
//
//	23 | fe fd | epoch 1, 2 | sequence, 6 | length, 2 | nonce, 8 | ciphertext | tag, 16
//
// They are not made by the DTLS library, which handles one packet at a time
// under a lock. The keys come from the handshake (RFC 5705 exporter) and are
// used for nothing else, so the library's own few records (alerts) cannot
// repeat a nonce. The explicit nonce holds the lane and the sequence number,
// masked with a constant of the session.
const (
	recHeader   = 13
	recNonce    = 8
	recOverhead = recHeader + recNonce + 16
	recKeyLen   = 16 + 4 + 8

	exporterLabel = "EXPERIMENTAL-c-webrtc-data"
)

type half struct {
	aead cipher.AEAD
	salt [4]byte
	mask uint64
}

func newHalf(key []byte) (*half, error) {
	b, err := aes.NewCipher(key[:16])
	if err != nil {
		return nil, err
	}
	a, err := cipher.NewGCM(b)
	if err != nil {
		return nil, err
	}
	return &half{aead: a, salt: [4]byte(key[16:20]), mask: binary.BigEndian.Uint64(key[20:28])}, nil
}

// sealer makes records. It is safe for concurrent use.
type sealer struct {
	*half
	seq atomic.Uint64
}

// scratch keeps nonce and additional data off the heap.
type scratch struct {
	nonce [12]byte
	aad   [13]byte
}

// seal writes the record of plain for a lane to dst[:0], which must have room.
func (s *sealer) seal(dst, plain []byte, lane int, t *scratch) []byte {
	n := s.seq.Add(1) & (1<<48 - 1)
	d := dst[:recHeader+recNonce]
	d[0], d[1], d[2] = 23, 0xfe, 0xfd
	binary.BigEndian.PutUint64(d[3:], 1<<48|n)
	binary.BigEndian.PutUint16(d[11:], uint16(recNonce+len(plain)+16))
	copy(t.nonce[:], s.salt[:])
	binary.BigEndian.PutUint64(t.nonce[4:], (uint64(lane)<<48|n)^s.mask)
	copy(d[recHeader:], t.nonce[4:])
	copy(t.aad[:8], d[3:11])
	copy(t.aad[8:], d[:3])
	binary.BigEndian.PutUint16(t.aad[11:], uint16(len(plain)))
	return s.aead.Seal(d, t.nonce[:], plain, t.aad[:])
}

// lane returns the lane of a record without opening it.
func (h *half) lane(p []byte) (int, bool) {
	if len(p) <= recOverhead || p[0] != 23 || p[3] != 0 || p[4] != 1 || int(binary.BigEndian.Uint16(p[11:])) != len(p)-recHeader {
		return 0, false
	}
	l := (binary.BigEndian.Uint64(p[recHeader:]) ^ h.mask) >> 48
	return int(l), l < lanes
}

var errRecord = errors.New("bad record")

// open decrypts a record into dst[:0].
func (h *half) open(dst, p []byte, t *scratch) ([]byte, error) {
	if len(p) <= recOverhead {
		return nil, errRecord
	}
	copy(t.nonce[:], h.salt[:])
	copy(t.nonce[4:], p[recHeader:recHeader+recNonce])
	copy(t.aad[:8], p[3:11])
	copy(t.aad[8:], p[:3])
	binary.BigEndian.PutUint16(t.aad[11:], uint16(len(p)-recOverhead))
	return h.aead.Open(dst[:0], t.nonce[:], p[recHeader+recNonce:], t.aad[:])
}
