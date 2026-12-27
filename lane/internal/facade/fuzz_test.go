package facade

import (
	"bytes"
	"testing"
)

// Anybody can send these packets: they must never crash the reader, and what
// Wrap makes must come out of Unwrap unchanged.
func FuzzUnwrap(f *testing.F) {
	q, _ := (&DNS{}).Wrap([]byte("hello"), false)
	f.Add(q)
	i, _ := (&ICMP{ID: 7}).Wrap([]byte("hello"), true)
	f.Add(i)
	f.Fuzz(func(t *testing.T, p []byte) {
		srv, cli := &DNS{}, &DNS{}
		if in, ok := srv.Unwrap(p); ok && len(in) > len(p) {
			t.Fatal("more came out than went in")
		}
		(&ICMP{ID: 7}).Unwrap(p)
		// whatever query was just seen, the answer to it must be readable
		if r, err := srv.Wrap([]byte("answer"), true); err == nil {
			if in, ok := cli.Unwrap(r); !ok || string(in) != "answer" {
				t.Fatalf("answer to %x cannot be read", p)
			}
		}
		if len(p) == 0 || len(p) > 1200 {
			return
		}
		for _, x := range []Facade{&DNS{}, &ICMP{ID: 7}} {
			for _, reply := range []bool{false, true} {
				w, err := x.Wrap(p, reply)
				if err != nil {
					continue
				}
				if in, ok := x.Unwrap(w); !ok || !bytes.Equal(in, p) {
					t.Fatalf("%s reply=%v: %x came back as %x", x.Name(), reply, p, in)
				}
			}
		}
	})
}
