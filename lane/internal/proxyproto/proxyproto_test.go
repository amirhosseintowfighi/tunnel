package proxyproto

import (
	"bytes"
	"encoding/hex"
	"io"
	"net/netip"
	"reflect"
	"strings"
	"testing"
)

func ap(s string) netip.AddrPort { return netip.MustParseAddrPort(s) }

// The bytes are written out by hand from the specification.
func TestKnown(t *testing.T) {
	const s = "0d0a0d0a000d0a515549540a"
	for _, c := range []struct {
		h    Header
		want string
	}{
		{Header{Src: ap("203.0.113.7:51000"), Dst: ap("10.77.1.1:443")}, s + "2111000c" + "cb0071070a4d0101c73801bb"},
		{Header{Src: ap("[::ffff:203.0.113.7]:51000"), Dst: ap("10.77.1.1:443")}, s + "2111000c" + "cb0071070a4d0101c73801bb"},
		{Header{Src: ap("[2001:db8::5]:1"), Dst: ap("[fd77::1]:443")}, s + "21210024" + "20010db8000000000000000000000005" + "fd770000000000000000000000000001" + "000101bb"},
		{Header{Local: true}, s + "20000000"},
		{Header{Src: ap("1.2.3.4:5"), Dst: ap("5.6.7.8:9"), TLVs: []TLV{{4, []byte("ab")}}}, s + "21110011" + "0102030405060708" + "00050009" + "0400026162"},
	} {
		b, err := c.h.Append(nil)
		if err != nil || hex.EncodeToString(b) != c.want {
			t.Errorf("%+v: %x %v\nwant %s", c.h, b, err, c.want)
		}
		r := bytes.NewReader(append(b, "GET /"...))
		got, err := Read(r)
		rest, _ := io.ReadAll(r)
		if err != nil || got.Local != c.h.Local || string(rest) != "GET /" {
			t.Errorf("read %+v %v, rest %q", got, err, rest)
		}
		if !c.h.Local && (got.Src.Addr() != c.h.Src.Addr().Unmap() || got.Src.Port() != c.h.Src.Port() || !reflect.DeepEqual(got.TLVs, c.h.TLVs)) {
			t.Errorf("read %+v, want %+v", got, c.h)
		}
	}
	b, _ := Header{Src: ap("1.2.3.4:5"), Dst: ap("[2001:db8::1]:6")}.Append(nil)
	if h, err := Read(bytes.NewReader(b)); err != nil || h.Src != ap("[::ffff:1.2.3.4]:5") {
		t.Errorf("mixed families: %+v %v", h, err)
	}
}

func TestMalformed(t *testing.T) {
	good, _ := Header{Src: ap("1.2.3.4:5"), Dst: ap("5.6.7.8:9"), TLVs: []TLV{{4, []byte("ab")}}}.Append(nil)
	for i := range good {
		if _, err := Read(bytes.NewReader(good[:i])); err == nil {
			t.Errorf("accepted the first %d bytes", i)
		}
	}
	edit := func(at int, v ...byte) []byte { b := bytes.Clone(good); copy(b[at:], v); return b }
	for name, b := range map[string][]byte{
		"version 1":  []byte("PROXY TCP4 1.2.3.4 5.6.7.8 5 9\r\n"),
		"signature":  edit(0, 'x'),
		"version":    edit(12, 0x11),
		"command":    edit(12, 0x22),
		"unspec":     edit(13, 0x00),
		"udp":        edit(13, 0x12),
		"unix":       edit(13, 0x31),
		"too short":  edit(13, tcp6),
		"field size": edit(29, 0xff),
		"too long":   append(edit(14, 0xff, 0xff), make([]byte, 70000)...),
	} {
		if h, err := Read(bytes.NewReader(b)); err == nil {
			t.Errorf("%s: accepted as %+v", name, h)
		}
	}
	if _, err := (Header{}).Append(nil); err == nil {
		t.Error("a header without addresses was written")
	}
	if _, err := (Header{Local: true, TLVs: []TLV{{1, []byte(strings.Repeat("x", MaxLen))}}}).Append(nil); err == nil {
		t.Error("a header that is too long was written")
	}
}

func FuzzRead(f *testing.F) {
	for _, h := range []Header{{Local: true}, {Src: ap("1.2.3.4:5"), Dst: ap("5.6.7.8:9"), TLVs: []TLV{{4, []byte("ab")}}}, {Src: ap("[2001:db8::5]:1"), Dst: ap("[fd77::1]:443")}} {
		b, _ := h.Append(nil)
		f.Add(b)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		h, err := Read(bytes.NewReader(b))
		if err != nil {
			return
		}
		out, err := h.Append(nil)
		if err != nil {
			t.Fatalf("read but cannot write %+v: %v", h, err)
		}
		h2, err := Read(bytes.NewReader(out))
		if err != nil || h2.Local != h.Local || h2.Src.Port() != h.Src.Port() || h2.Src.Addr().Unmap() != h.Src.Addr().Unmap() || len(h2.TLVs) != len(h.TLVs) {
			t.Fatalf("%+v became %+v (%v)", h, h2, err)
		}
	})
}
