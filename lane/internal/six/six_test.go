package six

import (
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNames(t *testing.T) {
	if a := Addr("10.77.1.2"); a != "fd66:6c61:7374::a4d:102" || !netip.MustParsePrefix(Subnet(1)).Contains(netip.MustParseAddr(a)) || netip.MustParsePrefix(Subnet(2)).Contains(netip.MustParseAddr(a)) {
		t.Error(a, Subnet(1))
	}
	for _, bad := range []string{"", "x", "::1", "::ffff:10.77.1.2"} {
		if Addr(bad) != "" {
			t.Errorf("%q gave an address", bad)
		}
	}
	// 99 exits and the longest short name must fit in an interface's 15
	for in, want := range map[string]string{"fl1kh": "fl6-1kh", "fskh": "fs6-kh", "fl": "", "fl99gres": "fl6-99gres"} {
		if got := Name(in); got != want || len(got) > 15 || got != "" && !ours.MatchString(got) {
			t.Errorf("%s: %q", in, got)
		}
	}
}

// Switching forwarding on makes the kernel ignore router advertisements: a server
// that has its IPv6 route from them would lose it.
func TestForward(t *testing.T) {
	d := t.TempDir()
	put := func(p, v string) {
		os.MkdirAll(filepath.Dir(d+"/"+p), 0o755)
		os.WriteFile(d+"/"+p, []byte(v+"\n"), 0o644)
	}
	get := func(p string) string { return strings.TrimSpace(read(d + "/" + p)) }
	put("all/forwarding", "0")
	put("eth0/accept_ra", "1")
	put("eth1/accept_ra", "0")
	put("default/accept_ra", "1")
	if err := forwardIn(d); err != nil || get("all/forwarding") != "1" || get("eth0/accept_ra") != "2" || get("eth1/accept_ra") != "0" || get("default/accept_ra") != "2" {
		t.Error(err, get("eth0/accept_ra"), get("eth1/accept_ra"))
	}
	put("eth0/accept_ra", "1") // an administrator's choice after that stays
	if forwardIn(d); get("eth0/accept_ra") != "1" {
		t.Error("changed again")
	}
}

func TestListeners(t *testing.T) {
	const tab = `  sl  local_address                         remote_address                        st
   0: 00000000000000000000000000000000:01BB 00000000000000000000000000000000:0000 0A 0 0
   1: 616C66FD000000007473730001014D0A:0050 00000000000000000000000000000000:0000 0A 0 0
   2: 00000000000000000000000001000000:0016 00000000000000000000000000000000:0000 0A 0 0
   3: 00000000000000000000000000000000:0051 00000000000000000000000000000000:0000 01 0 0
   4: zz:0051 0:0 0A
`
	got := listeners(strings.NewReader(tab), "tcp", netip.MustParseAddr("::"))
	if len(got) != 1 || got[0] != 443 {
		t.Error(got) // ::1 port 22 is for this server only, port 81 is a connection
	}
}
