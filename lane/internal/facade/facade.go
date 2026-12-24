// Package facade shapes ciphertext so that each datagram on the wire is a
// well-formed instance of some protocol. Iran-path measurements (see
// Golden-GRE FILTER.md) report that UDP flows carrying unrecognised payloads
// die after a handful of packets while UDP/53 with a valid DNS message
// survives, so the useful property is "parses under a strict decoder", not
// "looks random".
package facade

import (
	"bytes"
	"encoding/binary"
	"errors"
	mrand "math/rand/v2"
	"strings"
	"sync"
	"sync/atomic"
)

type Facade interface {
	Name() string
	// Wrap embeds payload in a protocol-valid datagram. reply is true for
	// the server-to-client direction. The result may be payload itself.
	Wrap(payload []byte, reply bool) ([]byte, error)
	// Unwrap extracts the payload, ok=false if pkt is not this facade.
	Unwrap(pkt []byte) (payload []byte, ok bool)
}

// ---- raw UDP -------------------------------------------------------------

type Raw struct{}

func (Raw) Name() string                          { return "udp" }
func (Raw) Wrap(p []byte, _ bool) ([]byte, error) { return p, nil }
func (Raw) Unwrap(p []byte) ([]byte, bool)        { return p, len(p) > 0 }

// ---- DNS -----------------------------------------------------------------

// OptCode is the EDNS0 option carrying the payload (65001-65534 is the
// RFC 6891 local/experimental range).
const OptCode = 65001

var qnames = []string{
	"www.google.com.", "api.github.com.", "update.microsoft.com.", "cdn.cloudflare.com.",
	"fonts.gstatic.com.", "play.googleapis.com.", "time.apple.com.", "ocsp.digicert.com.",
}

// DNS wraps payloads as an EDNS0 option inside a query (client->server) or a
// response (server->client) that echoes the last query id/name, which is what
// a strict stateful DNS checker expects to see.
type DNS struct {
	mu     sync.Mutex
	lastID uint16
	lastQ  []byte // as on the wire
	have   bool
	sent   atomic.Uint64
}

func (*DNS) Name() string { return "dns" }

// nameRun is how many packets in a row ask for the same name. Names of
// different length make packets of different length, which the kernel cannot
// send in one go.
const nameRun = 64

var wireNames = func() (w [][]byte) {
	for _, n := range qnames {
		w = append(w, packName(n))
	}
	return
}()

func packName(n string) []byte {
	var b []byte
	for _, l := range strings.Split(strings.TrimSuffix(n, "."), ".") {
		b = append(append(b, byte(len(l))), l...)
	}
	return append(b, 0)
}

// Wrap writes the message by hand: header, one question, for a reply one
// answer, and the OPT record with the payload.
func (d *DNS) Wrap(payload []byte, reply bool) ([]byte, error) {
	if len(payload) > 65000 {
		return nil, ErrTooBig
	}
	r := mrand.Uint64() // ids and addresses are decoration, not secrets
	id := uint16(r)
	name := wireNames[d.sent.Add(1)/nameRun%uint64(len(wireNames))]
	if reply {
		d.mu.Lock()
		if d.have {
			id, name = d.lastID, d.lastQ
		}
		d.mu.Unlock()
	}
	b := make([]byte, 0, 12+len(name)+4+16+11+4+len(payload))
	b = binary.BigEndian.AppendUint16(b, id)
	if reply {
		b = append(b, 0x81, 0x80, 0, 1, 0, 1, 0, 0, 0, 1) // QR RD RA; 1 question, 1 answer, 1 additional
	} else {
		b = append(b, 0x01, 0x00, 0, 1, 0, 0, 0, 0, 0, 1) // RD
	}
	b = append(append(b, name...), 0, 1, 0, 1)
	if reply {
		b = append(b, 0xc0, 12, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4, byte(r>>16)|1, byte(r>>24), byte(r>>32), byte(r>>40))
	}
	b = append(b, 0, 0, 41, 1232>>8, 1232&0xff, 0, 0, 0, 0)
	b = binary.BigEndian.AppendUint16(b, uint16(4+len(payload)))
	b = append(b, OptCode>>8, OptCode&0xff)
	b = binary.BigEndian.AppendUint16(b, uint16(len(payload)))
	return append(b, payload...), nil
}

// Unwrap reads messages of the shape Wrap makes. Anything else is not ours.
func (d *DNS) Unwrap(p []byte) ([]byte, bool) {
	if len(p) < 12 || p[4] != 0 || p[5] != 1 || p[6] != 0 || p[7] > 1 || p[8] != 0 || p[9] != 0 || p[10] != 0 || p[11] != 1 {
		return nil, false
	}
	at := 12
	for at < len(p) && p[at] != 0 {
		if p[at] > 63 {
			return nil, false
		}
		at += 1 + int(p[at])
	}
	at++ // the root label
	if at-12 > 255 || at+4 > len(p) {
		return nil, false
	}
	name := p[12:at]
	at += 4
	if p[7] == 1 { // the answer: compressed name, A record
		if at+16 > len(p) || p[at] != 0xc0 || p[at+11] != 4 || p[at+10] != 0 {
			return nil, false
		}
		at += 16
	}
	const opt = 11 + 4
	if at+opt > len(p) || p[at] != 0 || p[at+1] != 0 || p[at+2] != 41 {
		return nil, false
	}
	n := int(binary.BigEndian.Uint16(p[at+13:]))
	if binary.BigEndian.Uint16(p[at+9:]) != uint16(4+n) || binary.BigEndian.Uint16(p[at+11:]) != OptCode || at+opt+n != len(p) {
		return nil, false
	}
	if p[2]&0x80 == 0 { // a query: the reply repeats its id and name
		id := binary.BigEndian.Uint16(p)
		d.mu.Lock()
		if d.lastID = id; !d.have || !bytes.Equal(d.lastQ, name) {
			d.lastQ, d.have = bytes.Clone(name), true
		}
		d.mu.Unlock()
	}
	return p[at+opt:], true
}

var ErrTooBig = errors.New("payload too large for facade")

// ---- ICMP echo -----------------------------------------------------------

// ICMP carries payloads in echo request (client->server) / echo reply
// (server->client) messages. Only messages whose identifier equals ID are ours.
// The server host must set net.ipv4.icmp_echo_ignore_all=1 so the kernel does
// not answer the requests itself.
type ICMP struct {
	ID  uint16
	seq uint32
	mu  sync.Mutex
}

func (*ICMP) Name() string { return "icmp" }

func icmpSum(b []byte) uint16 { return Checksum(b, 0) }

func (c *ICMP) Wrap(p []byte, reply bool) ([]byte, error) {
	c.mu.Lock()
	c.seq++
	seq := uint16(c.seq)
	c.mu.Unlock()
	m := make([]byte, 8+len(p))
	if !reply {
		m[0] = 8
	}
	binary.BigEndian.PutUint16(m[4:], c.ID)
	binary.BigEndian.PutUint16(m[6:], seq)
	copy(m[8:], p)
	binary.BigEndian.PutUint16(m[2:], icmpSum(m))
	return m, nil
}

func (c *ICMP) Unwrap(m []byte) ([]byte, bool) {
	if len(m) < 9 || (m[0] != 8 && m[0] != 0) || m[1] != 0 || binary.BigEndian.Uint16(m[4:]) != c.ID {
		return nil, false
	}
	return m[8:], true
}
