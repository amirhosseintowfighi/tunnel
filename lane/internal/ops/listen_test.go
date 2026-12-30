package ops

import "testing"

func TestParsePortUsers(t *testing.T) {
	l := parsePortUsers(`LISTEN 0 511 127.0.0.1:443 0.0.0.0:* users:(("nginx",pid=12,fd=6),("nginx",pid=13,fd=6))
LISTEN 0 4096 *:443 *:* users:(("xray",pid=99,fd=3))
LISTEN 0 4096 0.0.0.0:443 0.0.0.0:*
`)
	if len(l) != 3 || l[0] != (PortUser{"nginx", 12, "127.0.0.1:443"}) || l[2] != (PortUser{"xray", 99, "*:443"}) {
		t.Errorf("%+v", l)
	}
}
