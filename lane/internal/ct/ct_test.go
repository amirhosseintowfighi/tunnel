package ct

import (
	"encoding/binary"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func attr(typ uint16, v ...byte) []byte {
	b := binary.NativeEndian.AppendUint16(nil, uint16(4+len(v)))
	b = append(binary.NativeEndian.AppendUint16(b, typ), v...)
	return append(b, make([]byte, (4-len(b)%4)%4)...)
}

func cat(p ...[]byte) (out []byte) {
	for _, x := range p {
		out = append(out, x...)
	}
	return out
}

func msg(typ uint16, body []byte) []byte {
	b := binary.NativeEndian.AppendUint32(nil, uint32(16+len(body)))
	b = binary.NativeEndian.AppendUint16(b, typ)
	return cat(b, make([]byte, 10), body)
}

func sample() []byte {
	const nested = 0x8000
	flow := func(src, peer []byte, ip uint16, state byte) []byte {
		return msg(msgNew, cat([]byte{0, 0, 0, 0},
			attr(attrOrig|nested, append(attr(1|nested, append(attr(ip, src...), attr(ip+1, src...)...)...), attr(2|nested, append(attr(1, 17), attr(3, 1, 244)...)...)...)...),
			attr(attrReply|nested, attr(1|nested, attr(ip, peer...)...)...),
			attr(attrProto|nested, attr(1|nested, attr(1, state)...)...),
			attr(attrCountOrig|nested, attr(2, 0, 0, 0, 0, 0, 0, 1, 0)...),
			attr(attrCountReply|nested, attr(2, 0, 0, 0, 0, 0, 0, 0, 7)...),
			attr(attrMark, 0x46, 0, 0, 9)))
	}
	v6 := func(last byte) []byte { return append([]byte{0x20, 1, 0xd, 0xb8, 11: 0}, 0, 0, 0, last) }
	return cat(flow([]byte{203, 0, 113, 7}, []byte{10, 77, 1, 1}, 1, 3), flow(v6(1), v6(2), 3, 7), msg(unix.NLMSG_DONE, make([]byte, 4)))
}

func TestParseMsgs(t *testing.T) {
	fs, done, err := parseMsgs(sample(), 0x46000000, 0xfe000000)
	if err != nil || !done || len(fs) != 2 {
		t.Fatal(fs, done, err)
	}
	if f := fs[0]; f.Src.String() != "203.0.113.7" || f.Peer.String() != "10.77.1.1" || f.Mark != 0x46000009 || f.Up != 256 || f.Down != 7 || f.Closing {
		t.Errorf("%+v", f)
	}
	if f := fs[1]; f.Src.String() != "2001:db8::1" || f.Peer.String() != "2001:db8::2" || !f.Closing {
		t.Errorf("%+v", f)
	}
	if f := fs[0]; f.Dst != f.Src || f.As != f.Peer && f.As.IsValid() || f.Proto != 17 || f.Port != 500 || len(f.orig) == 0 {
		t.Errorf("%+v", f)
	}
	if fs, _, _ := parseMsgs(sample(), 0x48000000, 0xfe000000); len(fs) != 0 {
		t.Error("another mark:", fs)
	}
}

func FuzzParseMsgs(f *testing.F) {
	f.Add(sample())
	f.Fuzz(func(t *testing.T, b []byte) { parseMsgs(b, 0, 0) })
}

func TestParseProc(t *testing.T) {
	fs := parseProc(strings.NewReader(`ipv4     2 tcp      6 431999 ESTABLISHED src=203.0.113.7 dst=198.51.100.1 sport=1 dport=443 packets=1 bytes=10 src=10.77.1.1 dst=10.77.1.2 sport=443 dport=1 packets=2 bytes=20 [ASSURED] mark=1174405121 use=1
ipv6     10 tcp      6 9 TIME_WAIT src=2001:0db8:0000:0000:0000:0000:0000:0007 dst=2001:db8::1 sport=1 dport=443 bytes=1 src=fd66:6c61:7374::a4d:101 dst=fd66:6c61:7374::a4d:102 bytes=2 mark=1191182337 use=1
ipv4     2 udp      17 9 src=1.1.1.1 dst=2.2.2.2 sport=1 dport=2 src=2.2.2.2 dst=1.1.1.1 mark=0 use=1
`), 0x46000000, 0xfe000000)
	if len(fs) != 2 || fs[0].Up != 10 || fs[0].Down != 20 || fs[0].Peer.String() != "10.77.1.1" || fs[1].Src.String() != "2001:db8::7" || !fs[1].Closing {
		t.Errorf("%+v", fs)
	}
}
