package secure

import "testing"

func pair(t *testing.T) (*Session, *Session) {
	t.Helper()
	srv, _ := GenerateKey()
	cli, _ := GenerateKey()
	ini, m1, err := NewInitiator(cli, srv.Public)
	if err != nil {
		t.Fatal(err)
	}
	ss, m2, err := Respond(srv, m1, func(p []byte) bool { return string(p) == string(cli.Public) })
	if err != nil {
		t.Fatal(err)
	}
	cs, err := ini.Finish(m2)
	if err != nil {
		t.Fatal(err)
	}
	return cs, ss
}

func TestRoundTripBothWays(t *testing.T) {
	c, s := pair(t)
	for _, tc := range []struct{ a, b *Session }{{c, s}, {s, c}} {
		pt, err := tc.b.Open(tc.a.Seal([]byte("hello")))
		if err != nil || string(pt) != "hello" {
			t.Fatalf("got %q %v", pt, err)
		}
	}
}

func TestReplayAndReorder(t *testing.T) {
	c, s := pair(t)
	p := make([][]byte, 5)
	for i := range p {
		p[i] = c.Seal([]byte{byte(i)})
	}
	for _, i := range []int{3, 1, 4, 0, 2} { // reordered delivery works
		if _, err := s.Open(p[i]); err != nil {
			t.Fatalf("reorder %d: %v", i, err)
		}
	}
	if _, err := s.Open(p[2]); err != ErrReplay {
		t.Fatalf("replay not rejected: %v", err)
	}
}

func TestTamper(t *testing.T) {
	c, s := pair(t)
	f := c.Seal([]byte("x"))
	f[len(f)-1] ^= 1
	if _, err := s.Open(f); err == nil {
		t.Fatal("tamper accepted")
	}
}

func TestUnknownClientRejected(t *testing.T) {
	srv, _ := GenerateKey()
	cli, _ := GenerateKey()
	_, m1, _ := NewInitiator(cli, srv.Public)
	if _, _, err := Respond(srv, m1, func([]byte) bool { return false }); err == nil {
		t.Fatal("unauthorised key accepted")
	}
}

func TestGarbageIsSilent(t *testing.T) {
	srv, _ := GenerateKey()
	if _, _, err := Respond(srv, make([]byte, 80), func([]byte) bool { return true }); err == nil {
		t.Fatal("garbage accepted")
	}
}
