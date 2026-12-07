// Package facade shapes ciphertext so that each datagram on the wire is a
// well-formed instance of some protocol. Iran-path measurements (see
// Golden-GRE FILTER.md) report that UDP flows carrying unrecognised payloads
// die after a handful of packets while UDP/53 with a valid DNS message
// survives, so the useful property is "parses under a strict decoder", not
// "looks random".
package facade

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"sync"

	"golang.org/x/net/dns/dnsmessage"
)

type Facade interface {
	Name() string
	// Wrap embeds payload in a protocol-valid datagram. reply is true for
	// the server-to-client direction.
	Wrap(payload []byte, reply bool) ([]byte, error)
	// Unwrap extracts the payload, ok=false if pkt is not this facade.
	Unwrap(pkt []byte) (payload []byte, ok bool)
}

// ---- raw UDP -------------------------------------------------------------

type Raw struct{}

func (Raw) Name() string                          { return "udp" }
func (Raw) Wrap(p []byte, _ bool) ([]byte, error) { return append([]byte(nil), p...), nil }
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
	lastQ  string
	have   bool
}

func (*DNS) Name() string { return "dns" }

func rnd(n int) []byte { b := make([]byte, n); _, _ = rand.Read(b); return b }

func (d *DNS) Wrap(payload []byte, reply bool) ([]byte, error) {
	id := binary.BigEndian.Uint16(rnd(2))
	name := qnames[int(rnd(1)[0])%len(qnames)]
	if reply {
		d.mu.Lock()
		if d.have {
			id, name = d.lastID, d.lastQ
		}
		d.mu.Unlock()
	}
	nm, err := dnsmessage.NewName(name)
	if err != nil {
		return nil, err
	}
	b := dnsmessage.NewBuilder(make([]byte, 0, 64+len(payload)), dnsmessage.Header{
		ID: id, Response: reply, RecursionDesired: true, RecursionAvailable: reply,
	})
	b.EnableCompression()
	if err = b.StartQuestions(); err != nil {
		return nil, err
	}
	if err = b.Question(dnsmessage.Question{Name: nm, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET}); err != nil {
		return nil, err
	}
	if reply {
		if err = b.StartAnswers(); err != nil {
			return nil, err
		}
		ip := rnd(4)
		err = b.AResource(dnsmessage.ResourceHeader{Name: nm, Class: dnsmessage.ClassINET, TTL: 60},
			dnsmessage.AResource{A: [4]byte{ip[0] | 1, ip[1], ip[2], ip[3]}})
		if err != nil {
			return nil, err
		}
	}
	if err = b.StartAdditionals(); err != nil {
		return nil, err
	}
	var h dnsmessage.ResourceHeader
	h.Name = dnsmessage.MustNewName(".")
	if err = h.SetEDNS0(1232, dnsmessage.RCodeSuccess, false); err != nil {
		return nil, err
	}
	if err = b.OPTResource(h, dnsmessage.OPTResource{Options: []dnsmessage.Option{{Code: OptCode, Data: payload}}}); err != nil {
		return nil, err
	}
	return b.Finish()
}

func (d *DNS) Unwrap(pkt []byte) ([]byte, bool) {
	var p dnsmessage.Parser
	h, err := p.Start(pkt)
	if err != nil {
		return nil, false
	}
	q, err := p.Question()
	if err != nil {
		return nil, false
	}
	if err = p.SkipAllQuestions(); err != nil {
		return nil, false
	}
	if err = p.SkipAllAnswers(); err != nil {
		return nil, false
	}
	if err = p.SkipAllAuthorities(); err != nil {
		return nil, false
	}
	for {
		ah, err := p.AdditionalHeader()
		if err != nil {
			return nil, false
		}
		if ah.Type != dnsmessage.TypeOPT {
			if p.SkipAdditional() != nil {
				return nil, false
			}
			continue
		}
		opt, err := p.OPTResource()
		if err != nil {
			return nil, false
		}
		for _, o := range opt.Options {
			if o.Code == OptCode {
				if !h.Response {
					d.mu.Lock()
					d.lastID, d.lastQ, d.have = h.ID, q.Name.String(), true
					d.mu.Unlock()
				}
				return o.Data, true
			}
		}
		return nil, false
	}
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

func icmpSum(b []byte) uint16 {
	var s uint32
	for i := 0; i+1 < len(b); i += 2 {
		s += uint32(b[i])<<8 | uint32(b[i+1])
	}
	if len(b)%2 == 1 {
		s += uint32(b[len(b)-1]) << 8
	}
	for s>>16 != 0 {
		s = s&0xffff + s>>16
	}
	return ^uint16(s)
}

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
