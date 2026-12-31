// Package ct lists the kernel's tracked connections. It asks over netlink, as
// the kernels of newer distributions (Ubuntu 24.04) have no
// /proc/net/nf_conntrack any more; that file is the fallback.
package ct

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"net/netip"
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// Flow is one connection.
type Flow struct {
	Src      netip.Addr // who opened it
	Peer     netip.Addr // who answers, after translation
	Mark     uint32
	Closing  bool  // TCP that is ending or has ended
	Up, Down int64 // bytes from and to Src
}

// Marked lists the connections whose mark is value in the bits of mask.
func Marked(value, mask uint32) []Flow {
	fs, err := dump(value, mask)
	if err == nil {
		return fs
	}
	f, err := os.Open("/proc/net/nf_conntrack")
	if err != nil {
		return nil
	}
	defer f.Close()
	return parseProc(f, value, mask)
}

const (
	msgNew = unix.NFNL_SUBSYS_CTNETLINK << 8   // IPCTNL_MSG_CT_NEW
	msgGet = unix.NFNL_SUBSYS_CTNETLINK<<8 | 1 // IPCTNL_MSG_CT_GET

	attrOrig, attrReply, attrProto, attrMark  = 1, 2, 4, 8
	attrCountOrig, attrCountReply, attrMarkMk = 9, 10, 21
)

func dump(value, mask uint32) ([]Flow, error) {
	s, err := unix.Socket(unix.AF_NETLINK, unix.SOCK_RAW|unix.SOCK_CLOEXEC, unix.NETLINK_NETFILTER)
	if err != nil {
		return nil, err
	}
	defer unix.Close(s)
	unix.SetsockoptTimeval(s, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &unix.Timeval{Sec: 5})
	unix.SetsockoptInt(s, unix.SOL_SOCKET, unix.SO_RCVBUF, 1<<20)
	var out []Flow
	ne := binary.NativeEndian
	buf := make([]byte, 64<<10)
	for seq, fam := range []byte{unix.AF_INET, unix.AF_INET6} {
		q := make([]byte, 36)
		ne.PutUint32(q, 36)
		ne.PutUint16(q[4:], msgGet)
		ne.PutUint16(q[6:], unix.NLM_F_REQUEST|unix.NLM_F_DUMP)
		ne.PutUint32(q[8:], uint32(seq+1))
		q[16] = fam
		for i, a := range [2][2]uint32{{attrMark, value}, {attrMarkMk, mask}} { // the kernel sends only these
			b := q[20+8*i:]
			ne.PutUint16(b, 8)
			ne.PutUint16(b[2:], uint16(a[0]))
			binary.BigEndian.PutUint32(b[4:], a[1])
		}
		if err := unix.Sendto(s, q, 0, &unix.SockaddrNetlink{Family: unix.AF_NETLINK}); err != nil {
			return nil, err
		}
		for done := false; !done; {
			n, _, err := unix.Recvfrom(s, buf, 0)
			if errors.Is(err, unix.EINTR) {
				continue
			}
			if err != nil {
				return nil, err
			}
			var fs []Flow
			if fs, done, err = parseMsgs(buf[:n], value, mask); err != nil {
				return nil, err
			}
			out = append(out, fs...)
		}
	}
	return out, nil
}

// parseMsgs reads the messages of one packet from the kernel; done says that it
// was the last one of the list.
func parseMsgs(b []byte, value, mask uint32) (out []Flow, done bool, err error) {
	ne := binary.NativeEndian
	for len(b) >= 16 {
		l := int(ne.Uint32(b))
		if l < 16 || l > len(b) {
			return nil, false, errors.New("bad netlink message")
		}
		body := b[16:l]
		switch ne.Uint16(b[4:]) {
		case unix.NLMSG_DONE:
			return out, true, nil
		case unix.NLMSG_ERROR:
			if len(body) >= 4 {
				if e := int32(ne.Uint32(body)); e != 0 {
					return nil, false, unix.Errno(-e)
				}
			}
			return nil, false, errors.New("the kernel lists no connections")
		case msgNew:
			if len(body) >= 4 {
				if f, ok := parseFlow(body[4:]); ok && f.Mark&mask == value {
					out = append(out, f)
				}
			}
		}
		b = b[min((l+3)&^3, len(b)):]
	}
	return out, false, nil
}

// attrs calls f for each attribute in b.
func attrs(b []byte, f func(typ uint16, v []byte)) {
	for len(b) >= 4 {
		l := int(binary.NativeEndian.Uint16(b))
		if l < 4 || l > len(b) {
			return
		}
		f(binary.NativeEndian.Uint16(b[2:])&0x3fff, b[4:l])
		b = b[min((l+3)&^3, len(b)):]
	}
}

func parseFlow(b []byte) (Flow, bool) {
	var f Flow
	src := func(v []byte) (a netip.Addr) {
		attrs(v, func(t uint16, v []byte) {
			if t == 1 { // CTA_TUPLE_IP
				attrs(v, func(t uint16, v []byte) {
					if t == 1 || t == 3 { // CTA_IP_V4_SRC, CTA_IP_V6_SRC
						if x, ok := netip.AddrFromSlice(v); ok {
							a = x.Unmap()
						}
					}
				})
			}
		})
		return a
	}
	bytes := func(v []byte) (n int64) {
		attrs(v, func(t uint16, v []byte) {
			if t == 2 && len(v) == 8 { // CTA_COUNTERS_BYTES
				n = int64(binary.BigEndian.Uint64(v))
			}
		})
		return n
	}
	attrs(b, func(t uint16, v []byte) {
		switch t {
		case attrOrig:
			f.Src = src(v)
		case attrReply:
			f.Peer = src(v)
		case attrMark:
			if len(v) == 4 {
				f.Mark = binary.BigEndian.Uint32(v)
			}
		case attrCountOrig:
			f.Up = bytes(v)
		case attrCountReply:
			f.Down = bytes(v)
		case attrProto:
			attrs(v, func(t uint16, v []byte) {
				if t == 1 { // CTA_PROTOINFO_TCP
					attrs(v, func(t uint16, v []byte) {
						if t == 1 && len(v) == 1 { // the state: CLOSE_WAIT, LAST_ACK, TIME_WAIT, CLOSE
							f.Closing = v[0] >= 5 && v[0] <= 8 && v[0] != 6
						}
					})
				}
			})
		}
	})
	return f, f.Src.IsValid()
}

// parseProc reads /proc/net/nf_conntrack.
func parseProc(r io.Reader, value, mask uint32) []Flow {
	var out []Flow
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		var f Flow
		srcs, counts, marked := 0, 0, false
		for _, w := range strings.Fields(line) {
			k, v, ok := strings.Cut(w, "=")
			if !ok {
				continue
			}
			switch k {
			case "src":
				a, _ := netip.ParseAddr(v)
				if srcs++; srcs == 1 {
					f.Src = a.Unmap()
				} else {
					f.Peer = a.Unmap()
				}
			case "bytes":
				n, _ := strconv.ParseInt(v, 10, 64)
				if counts++; counts == 1 {
					f.Up = n
				} else {
					f.Down = n
				}
			case "mark":
				n, err := strconv.ParseUint(v, 10, 32)
				f.Mark, marked = uint32(n), err == nil
			}
		}
		f.Closing = strings.Contains(line, "TIME_WAIT") || strings.Contains(line, "CLOSE")
		if marked && f.Src.IsValid() && f.Mark&mask == value {
			out = append(out, f)
		}
	}
	return out
}
