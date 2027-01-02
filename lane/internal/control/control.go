// Package control carries requests from an entry to its exit, inside the tunnel.
//
// Being inside the tunnel proves nothing: whoever the entry routes through the
// exit reaches the same port with the entry's address. So every request is
// signed with the key of the invite, over a number that the exit just made, and
// a request that was seen before is worth nothing. A request is a name and its
// parameters; there is no way to send a command line or a file.
package control

import (
	"cmp"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

// Byte opens a request on the port that the exit listens on in the tunnel.
const Byte = 'R'

const (
	nonceLen = 32
	maxMsg   = 64 << 10
	timeout  = 10 * time.Second
)

// ErrOld: the exit runs a FastLane that does not know these requests.
var ErrOld = errors.New("the exit runs an older FastLane")

// Refused is an error that the exit answered with, in its words.
type Refused string

func (r Refused) Error() string { return "the exit says: " + string(r) }

// ErrUnknown: the exit knows requests, but not this one.
const ErrUnknown = Refused("this exit does not know that request")

type request struct {
	Cert []byte          `json:"cert"` // DER, its hash is the pin the exit knows the entry by
	Sig  []byte          `json:"sig"`
	Body json.RawMessage `json:"body"`
}

type body struct {
	Op string          `json:"op"`
	To string          `json:"to"` // the exit's address in the tunnel
	In json.RawMessage `json:"in,omitempty"`
}

type response struct {
	Err string          `json:"err,omitempty"`
	Out json.RawMessage `json:"out,omitempty"`
}

func digest(nonce, body []byte) []byte {
	h := sha256.New()
	h.Write([]byte("fastlane control 1\x00"))
	h.Write(nonce)
	h.Write(body)
	return h.Sum(nil)
}

func writeMsg(w io.Writer, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(b) > maxMsg {
		return errors.New("message too long")
	}
	_, err = w.Write(append(binary.BigEndian.AppendUint32(nil, uint32(len(b))), b...))
	return err
}

func readMsg(r io.Reader, v any) error {
	var l [4]byte
	if _, err := io.ReadFull(r, l[:]); err != nil {
		return err
	}
	n := binary.BigEndian.Uint32(l[:])
	if n > maxMsg {
		return errors.New("message too long")
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(r, b); err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// Call sends one request to the exit at addr and puts the answer in out.
func Call(ctx context.Context, addr string, cert tls.Certificate, op string, in, out any) error {
	c, err := dial(ctx, addr)
	if err != nil {
		return err
	}
	defer c.Close()
	defer context.AfterFunc(ctx, func() { c.Close() })()
	return ask(c, addr, cert, op, in, out)
}

// Stream is what a handler returns to go on with the connection itself once the
// answer is out. The connection is closed when it returns.
type Stream func(net.Conn)

// Open sends a request that is answered with a stream.
func Open(ctx context.Context, addr string, cert tls.Certificate, op string, in any) (net.Conn, error) {
	c, err := dial(ctx, addr)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { c.Close() })
	var out struct{}
	if err := ask(c, addr, cert, op, in, &out); err != nil || !stop() {
		c.Close()
		return nil, cmp.Or(err, ctx.Err())
	}
	c.SetDeadline(time.Time{})
	return c, nil
}

func dial(ctx context.Context, addr string) (net.Conn, error) {
	d := net.Dialer{Timeout: timeout / 2}
	return d.DialContext(ctx, "tcp", addr)
}

func ask(c net.Conn, addr string, cert tls.Certificate, op string, in, out any) error {
	key, ok := cert.PrivateKey.(crypto.Signer)
	if !ok || len(cert.Certificate) == 0 {
		return errors.New("no key to sign with")
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	c.SetDeadline(time.Now().Add(timeout))
	if _, err := c.Write([]byte{Byte, 1}); err != nil {
		return err
	}
	nonce := make([]byte, nonceLen)
	if _, err := io.ReadFull(c, nonce); err != nil {
		if errors.Is(err, io.EOF) { // it does not know the byte and hangs up
			return ErrOld
		}
		return err
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return err
	}
	b, err := json.Marshal(body{Op: op, To: host, In: raw})
	if err != nil {
		return err
	}
	sig, err := key.Sign(rand.Reader, digest(nonce, b), crypto.SHA256)
	if err != nil {
		return err
	}
	if err := writeMsg(c, request{Cert: cert.Certificate[0], Sig: sig, Body: b}); err != nil {
		return err
	}
	var r response
	if err := readMsg(c, &r); err != nil {
		return err
	}
	if r.Err != "" {
		return Refused(r.Err)
	}
	return json.Unmarshal(r.Out, out)
}

// Serve answers one request on c, whose first two bytes were read already. to
// is the address the exit has on this tunnel; allow says whether the pin is the
// one of an entry of this exit.
func Serve(c net.Conn, to string, allow func(pin string) bool, handle func(pin, op string, in json.RawMessage) (any, error)) {
	c.SetDeadline(time.Now().Add(timeout))
	nonce := make([]byte, nonceLen)
	rand.Read(nonce)
	if _, err := c.Write(nonce); err != nil {
		return
	}
	var q request
	if readMsg(c, &q) != nil {
		return
	}
	pin, b, err := verify(q, nonce, to, allow)
	var out any
	if err == nil {
		out, err = handle(pin, b.Op, b.In)
	}
	run, stream := out.(Stream)
	if stream {
		out = struct{}{}
	}
	var r response
	if err == nil {
		r.Out, err = json.Marshal(out)
	}
	if err != nil {
		r = response{Err: err.Error()}
	}
	if writeMsg(c, r) == nil && err == nil && stream {
		c.SetDeadline(time.Time{})
		run(c)
	}
}

func verify(q request, nonce []byte, to string, allow func(string) bool) (string, body, error) {
	var b body
	h := sha256.Sum256(q.Cert)
	pin := hex.EncodeToString(h[:])
	if !allow(pin) {
		return "", b, errors.New("unknown entry")
	}
	crt, err := x509.ParseCertificate(q.Cert)
	if err != nil {
		return "", b, errors.New("bad certificate")
	}
	pub, ok := crt.PublicKey.(*ecdsa.PublicKey)
	if !ok || !ecdsa.VerifyASN1(pub, digest(nonce, q.Body), q.Sig) {
		return "", b, errors.New("bad signature")
	}
	if err := json.Unmarshal(q.Body, &b); err != nil {
		return "", b, errors.New("bad request")
	}
	if b.To != to {
		return "", b, fmt.Errorf("a request for %.40q", b.To)
	}
	return pin, b, nil
}
