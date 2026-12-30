package ipsec

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

var psk = func() []byte { h := sha256.Sum256([]byte("test")); return h[:] }()

func pair(t testing.TB) (entry, exit *session) {
	o, err := begin(psk, WireESP)
	if err != nil {
		t.Fatal(err)
	}
	_, id, body, ok := parse(o.msg)
	if !ok {
		t.Fatal("own message not understood")
	}
	x, reply, err := answer(psk, WireESP, id, body)
	if err != nil {
		t.Fatal(err)
	}
	_, _, body, _ = parse(reply)
	forged := bytes.Clone(body)
	forged[len(forged)-1] ^= 1
	if _, err := o.finish(forged); err == nil {
		t.Fatal("a forged answer was taken")
	}
	e, err := o.finish(body)
	if err != nil {
		t.Fatal("the real answer after a forged one: ", err)
	}
	return e, x
}

func TestHandshake(t *testing.T) {
	e, x := pair(t)
	if e.inSPI != x.outSPI || e.outSPI != x.inSPI || e.inKey != x.outKey || e.outKey != x.inKey {
		t.Fatal("the two sides do not agree")
	}
	if e.inKey == e.outKey {
		t.Fatal("one key for both directions")
	}
	seen := map[any]bool{}
	for range 20 {
		s, _ := pair(t)
		for _, v := range []any{s.inKey, s.outKey, s.inSPI, s.outSPI, s.id} {
			if seen[v] {
				t.Fatal("used twice")
			}
			seen[v] = true
		}
	}
	// another secret, another wire, a changed bit
	o, _ := begin(psk, WireESP)
	_, id, body, _ := parse(o.msg)
	other := sha256.Sum256([]byte("other"))
	if _, _, err := answer(other[:], WireESP, id, body); err == nil {
		t.Error("another secret was taken")
	}
	if _, _, err := answer(psk, WireUDP, id, body); err == nil {
		t.Error("the handshake of another wire was taken")
	}
	body[40] ^= 1
	if _, _, err := answer(psk, WireESP, id, body); err == nil {
		t.Error("a changed message was taken")
	}
	if _, err := begin(psk[:16], WireESP); err == nil {
		t.Error("a short secret was taken")
	}
}

func TestSealed(t *testing.T) {
	e, x := pair(t)
	m := e.seal(mPing)
	bad := bytes.Clone(m)
	bad[4] = mConfirm
	if x.open(bad) || e.open(m) {
		t.Fatal("a changed or reflected message was taken")
	}
	if !x.open(m) || x.open(m) {
		t.Fatal("must be taken once, and only once")
	}
}

func FuzzParse(f *testing.F) {
	o, _ := begin(psk, WireESP)
	f.Add(o.msg)
	f.Fuzz(func(t *testing.T, b []byte) {
		if _, id, body, ok := parse(b); ok {
			answer(psk, WireESP, id, body)
			o.finish(body)
			new(session).inKey = saKeys{}
		}
	})
}

// fake remembers what is set up, by the command that made it.
type fake struct {
	sync.Mutex
	all  []Cmd
	have map[string]bool
	fail func(Cmd) bool
}

var words = regexp.MustCompile(`^(link add \S+|fou add port \d+|xfrm policy update dir \w+ .* if_id \d+|xfrm state add src \S+ dst \S+ proto esp spi \S+|route replace \S+)`)

func (f *fake) Run(c Cmd) error {
	f.Lock()
	defer f.Unlock()
	f.all = append(f.all, c)
	if f.fail != nil && f.fail(c) {
		return errors.New("refused")
	}
	in := strings.TrimSpace(c.In)
	if m := words.FindString(in); m != "" {
		m = strings.Split(m, " tmpl")[0]
		key := strings.NewReplacer(" add ", " ", " update ", " ", " replace ", " ").Replace(m)
		if strings.Contains(in, " add ") && !strings.HasPrefix(in, "xfrm policy") && f.have[key] {
			return errors.New("File exists")
		}
		f.have[key] = true
		return nil
	}
	if r := regexp.MustCompile(`^(xfrm state) deleteall reqid (\d+)`).FindStringSubmatch(in); r != nil {
		for k := range f.have { // one carrier only in the tests that look at this
			if strings.HasPrefix(k, "xfrm state") {
				delete(f.have, k)
			}
		}
		return nil
	}
	if strings.Contains(in, " del ") || strings.Contains(in, " delete ") {
		key := strings.NewReplacer(" del ", " ", " delete ", " ").Replace(in)
		if !f.have[key] {
			return errors.New("not there: " + key)
		}
		delete(f.have, key)
		if n, ok := strings.CutPrefix(key, "link "); ok && strings.HasSuffix(n, "u") { // its routes go with it
			for k := range f.have {
				if strings.HasPrefix(k, "route 198.18.") {
					delete(f.have, k)
				}
			}
		}
	}
	return nil
}

func (f *fake) left() (l []string) {
	f.Lock()
	defer f.Unlock()
	for k := range f.have {
		l = append(l, k)
	}
	slices.Sort(l)
	return l
}

func newFake() *fake { return &fake{have: map[string]bool{}} }

var testPath = path{local: netip.MustParseAddr("192.0.2.1"), remote: netip.MustParseAddr("192.0.2.2"), lport: 4500, rport: 4500}

// Whichever step fails, nothing stays behind; and no key is ever an argument.
func TestRollback(t *testing.T) {
	for _, wire := range []string{WireESP, WireUDP, WireFOU, WireMOI} {
		t.Run(wire, func(t *testing.T) {
			run := func(failAt int) (steps int, err error) {
				f := newFake()
				k, err := newKernel(f, "fl1ipx", wire, "10.77.1.4/30", 4500, true)
				if err != nil {
					t.Fatal(err)
				}
				s, _ := pair(t)
				k.clear()
				start := len(f.all)
				n := 0
				f.fail = func(c Cmd) bool {
					if strings.Contains(c.In, " del") || c.Args[0] == "modprobe" {
						return false
					}
					n++
					return n == failAt
				}
				if err = k.up("10.77.1.6/30", 1200); err != nil {
					if l := f.left(); l != nil {
						t.Errorf("step %d failed in up, left: %v", failAt, l)
					}
					return n, err
				}
				before := f.left()
				if err = k.add(s, testPath, time.Hour); err == nil {
					err = k.use(s, testPath)
				} else if l := slices.DeleteFunc(f.left(), func(x string) bool { return slices.Contains(before, x) }); slices.ContainsFunc(l, func(x string) bool { return strings.HasPrefix(x, "xfrm state") }) {
					t.Errorf("step %d failed in add, left: %v", failAt, l)
				}
				k.down()
				if l := f.left(); l != nil {
					t.Errorf("step %d failed, left after down: %v", failAt, l)
				}
				for _, c := range f.all[start:] {
					for _, a := range c.Args {
						if strings.Contains(a, "0x") {
							t.Fatalf("key in the arguments: %v", c.Args)
						}
					}
				}
				return n, err
			}
			steps, err := run(-1)
			if err != nil || steps < 8 {
				t.Fatal(steps, err)
			}
			for i := 1; i <= steps; i++ {
				if _, err := run(i); err == nil {
					t.Errorf("step %d of %d failed and nobody noticed", i, steps)
				}
			}
			if len(fouPorts.n) > 0 {
				for k, n := range fouPorts.n {
					if n != 0 {
						t.Errorf("FOU port %d is still counted", k.port)
					}
				}
			}
		})
	}
}

// 32 exits with all their carriers: nothing of one is mistaken for another's.
func TestManyExitsDiffer(t *testing.T) {
	seen := map[string]string{}
	for exit := 1; exit <= 32; exit++ {
		for slot := range 25 {
			dev := fmt.Sprintf("fl%dx%d", exit, slot)
			k, err := newKernel(newFake(), dev, WireMOI, fmt.Sprintf("10.77.%d.%d/30", exit, 4*slot), 4500, true)
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range []string{fmt.Sprint("id ", k.id), "in " + k.in.String(), "out " + k.out.String(), fmt.Sprint("label ", k.label)} {
				if seen[x] != "" {
					t.Fatalf("%s: both %s and %s", x, seen[x], dev)
				}
				seen[x] = dev
			}
			if k.label < 16 || k.label >= 1<<20 || !strings.HasPrefix(k.in.String(), "198.18.") {
				t.Fatal(k.label, k.in)
			}
		}
	}
}

// Two exits with the same FOU port share it, until the last one goes.
func TestFOUPortShared(t *testing.T) {
	f := newFake()
	a, _ := newKernel(f, "fl1ipf", WireFOU, "10.77.1.0/30", 4500, true)
	b, _ := newKernel(f, "fl2ipf", WireFOU, "10.77.2.0/30", 4500, true)
	for _, k := range []*kernel{a, b} {
		if err := k.below(testPath); err != nil {
			t.Fatal(err)
		}
	}
	a.under.rollback()
	if !f.have["fou port 4501"] {
		t.Fatal("taken away from the other exit")
	}
	b.under.rollback()
	if l := f.left(); l != nil {
		t.Fatal(l)
	}
}

// lossy is a UDP relay that loses, doubles and later repeats old packets.
func lossy(t *testing.T, to string, lose func(n int) bool) (addr netip.AddrPort, cut func(bool)) {
	l, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	dst, _ := net.ResolveUDPAddr("udp4", to)
	out, err := net.DialUDP("udp4", nil, dst)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close(); out.Close() })
	var mu sync.Mutex
	var client *net.UDPAddr
	var off bool
	n := 0
	drop := func() bool { mu.Lock(); defer mu.Unlock(); n++; return off || lose(n) }
	go func() {
		var old [][]byte
		b := make([]byte, 2048)
		for {
			k, from, err := l.ReadFromUDP(b)
			if err != nil {
				return
			}
			mu.Lock()
			client = from
			mu.Unlock()
			if drop() {
				continue
			}
			out.Write(b[:k])
			out.Write(b[:k])
			if old = append(old, bytes.Clone(b[:k])); len(old) > 3 {
				out.Write(old[len(old)-3])
			}
		}
	}()
	go func() {
		b := make([]byte, 2048)
		for {
			k, err := out.Read(b)
			if errors.Is(err, net.ErrClosed) {
				return
			}
			if err != nil || drop() {
				continue
			}
			mu.Lock()
			c := client
			mu.Unlock()
			l.WriteToUDP(b[:k], c)
		}
	}()
	return netip.MustParseAddrPort(l.LocalAddr().String()), func(x bool) { mu.Lock(); off = x; mu.Unlock() }
}

var outSPI = regexp.MustCompile(`policy update dir out .* spi (0x[0-9a-f]+)`)

// inUse is the SPI that the last policy sends with, and whether f has it.
func (f *fake) inUse() (spi string, ok bool) {
	f.Lock()
	defer f.Unlock()
	for _, c := range f.all {
		if m := outSPI.FindStringSubmatch(c.In); m != nil {
			spi = m[1]
		}
	}
	for k := range f.have {
		ok = ok || spi != "" && strings.HasPrefix(k, "xfrm state") && strings.HasSuffix(k, spi)
	}
	return spi, ok
}

func (f *fake) has(spi string) bool {
	return slices.ContainsFunc(f.left(), func(k string) bool { return strings.HasPrefix(k, "xfrm state") && strings.HasSuffix(k, spi) })
}

// Both ends over a bad line: they agree, change keys, survive a cut and leave nothing.
func TestSessions(t *testing.T) {
	defer func(a, b, c, d, e time.Duration) { resend, pingEvery, deadAfter, overlap, renew = a, b, c, d, e }(resend, pingEvery, deadAfter, overlap, renew)
	resend, pingEvery, deadAfter, overlap, renew = 10*time.Millisecond, 20*time.Millisecond, 400*time.Millisecond, 100*time.Millisecond, 150*time.Millisecond
	free, _ := net.ListenPacket("udp4", "127.0.0.1:0")
	port := free.LocalAddr().(*net.UDPAddr).Port
	free.Close()
	relay, cut := lossy(t, fmt.Sprintf("127.0.0.1:%d", port), func(n int) bool { return n%3 == 0 })
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	fe, fx := newFake(), newFake()
	local := func(netip.Addr) (string, error) { return "127.0.0.1", nil }
	runX, err := Exit(ctx, Config{Dev: "fsx", Addr: "10.77.1.1/30", Subnet: "10.77.1.0/30", Wire: WireESP, Port: port, PSK: psk, Bind: "127.0.0.1", Local: local, Logf: t.Logf, Sys: fx})
	if err != nil {
		t.Fatal(err)
	}
	runE, err := Entry(ctx, Config{Dev: "fl1x", Addr: "10.77.1.2/30", Subnet: "10.77.1.0/30", Wire: WireESP, Port: int(relay.Port()), Exit: relay.Addr(), PSK: psk, Local: local, Logf: t.Logf, Sys: fe})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Go(runE)
	wg.Go(runX)
	spis := map[string]bool{}
	watch := func(more int) {
		t.Helper()
		from := len(spis)
		for end := time.Now().Add(20 * time.Second); len(spis) < from+more; time.Sleep(2 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("%d sessions, wanted %d", len(spis), from+more)
			}
			spi, ok := fe.inUse()
			if spi == "" || spis[spi] {
				continue
			}
			if !ok || !fx.has(spi) { // what the entry sends with, the exit must be able to receive
				t.Fatalf("%s is in use but not set up on both sides", spi)
			}
			spis[spi] = true
		}
	}
	watch(5)
	cut(true)
	time.Sleep(800 * time.Millisecond)
	for range 20 { // whatever was in use when the line was cut
		spi, _ := fe.inUse()
		spis[spi] = true
		time.Sleep(time.Millisecond)
	}
	cut(false)
	watch(2)
	if n := len(fe.left()); n > 3+2*4 {
		t.Errorf("old sessions pile up: %v", fe.left())
	}
	cancel()
	wg.Wait()
	if l := append(fe.left(), fx.left()...); len(l) > 0 {
		t.Errorf("left behind: %v", l)
	}
}

// Many copies of old handshakes cost the exit no kernel state.
func TestReplayedInits(t *testing.T) {
	f := newFake()
	c := Config{Dev: "fsx", Addr: "10.77.1.1/30", Subnet: "10.77.1.0/30", Wire: WireESP, PSK: psk, Bind: "127.0.0.1", Logf: t.Logf, Sys: f}
	k, _ := newKernel(f, "fsx", WireESP, c.Subnet, 0, false)
	u, _ := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	defer u.Close()
	ch := make(chan packet)
	done := make(chan struct{})
	go func() { c.exit(t.Context(), k, u, ch); close(done) }()
	for range 200 {
		o, _ := begin(psk, WireESP)
		ch <- packet{netip.MustParseAddrPort("127.0.0.1:9"), o.msg}
	}
	close(ch)
	<-done
	if l := f.left(); l != nil {
		t.Fatal(l)
	}
}

func TestErrorsHideKeys(t *testing.T) {
	s, _ := pair(t)
	k, _ := newKernel(OS{}, "x", WireESP, "10.77.1.0/30", 0, true)
	c := k.state(testPath.local, testPath.remote, 4096, s.inKey, 0, 0, time.Hour)
	key := regexp.MustCompile(`0x[0-9a-f]{72}`).FindString(c.In)
	if key == "" {
		t.Fatal("no key in", c.In)
	}
	c.Args = []string{"sh", "-c", "cat; exit 1"}
	if err := (OS{}).Run(c); err == nil || strings.Contains(err.Error(), key[2:]) || !strings.Contains(err.Error(), "***") {
		t.Fatal(err)
	}
}
