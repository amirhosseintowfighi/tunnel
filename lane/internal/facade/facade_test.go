package facade

import (
	"bytes"
	"crypto/rand"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

// strictParse is an independent full-message decode: every section must parse
// and there must be no trailing bytes (the checks a DPI box could cheaply do).
func strictParse(t *testing.T, pkt []byte) dnsmessage.Header {
	t.Helper()
	var m dnsmessage.Message
	if err := m.Unpack(pkt); err != nil {
		t.Fatalf("not a valid DNS message: %v", err)
	}
	re, err := m.Pack()
	if err != nil {
		t.Fatal(err)
	}
	if len(re) > len(pkt) { // repacking may compress better, never be longer
		t.Fatalf("trailing/oddly encoded data")
	}
	if len(m.Questions) != 1 {
		t.Fatal("want exactly 1 question")
	}
	return m.Header
}

func TestDNSValidAndRoundTrip(t *testing.T) {
	cli, srv := &DNS{}, &DNS{}
	for _, n := range []int{1, 100, 900, 1300} {
		pl := make([]byte, n)
		rand.Read(pl)
		q, err := cli.Wrap(pl, false)
		if err != nil {
			t.Fatal(err)
		}
		qh := strictParse(t, q)
		if qh.Response {
			t.Fatal("client packet must be a query")
		}
		got, ok := srv.Unwrap(q)
		if !ok || !bytes.Equal(got, pl) {
			t.Fatal("query roundtrip")
		}
		r, err := srv.Wrap(pl, true)
		if err != nil {
			t.Fatal(err)
		}
		rh := strictParse(t, r)
		if !rh.Response || rh.ID != qh.ID {
			t.Fatalf("response must echo query id: %d vs %d", rh.ID, qh.ID)
		}
		got, ok = cli.Unwrap(r)
		if !ok || !bytes.Equal(got, pl) {
			t.Fatal("response roundtrip")
		}
	}
}

func TestDNSRejectsNonDNS(t *testing.T) {
	d := &DNS{}
	for i := 0; i < 200; i++ {
		b := make([]byte, 20+i)
		rand.Read(b)
		if _, ok := d.Unwrap(b); ok {
			t.Fatal("random bytes parsed as DNS facade frame")
		}
	}
}
