package ops

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestExplainLink(t *testing.T) {
	e := ExplainLink("gre", errors.New("ip link add x: exit status 2: Error: Unknown device type."))
	if e == nil || !strings.Contains(e.Error(), "ip_gre") || strings.Contains(e.Error(), "Unknown device") {
		t.Errorf("a missing module: %v", e)
	}
	if e := ExplainLink("vxlan", errors.New("RTNETLINK answers: Operation not permitted")); !strings.Contains(e.Error(), "root") {
		t.Errorf("no permission: %v", e)
	}
	other := errors.New("RTNETLINK answers: File exists")
	if ExplainLink("gre", other) != other || ExplainLink("gre", nil) != nil {
		t.Error("other errors must stay as they are")
	}
}

// Whatever this machine's kernel has, the answer is a yes or an explanation,
// and no device is left behind.
func TestCanLink(t *testing.T) {
	if !IsRoot() {
		t.Skip("needs root")
	}
	for kind, l := range links {
		if err := CanLink(kind); err != nil {
			t.Logf("%s: %v", kind, err)
			if !strings.Contains(err.Error(), l.module) && !strings.Contains(err.Error(), "NET_ADMIN") {
				t.Errorf("%s: not explained: %v", kind, err)
			}
		}
		if _, err := os.Stat("/sys/class/net/flcheck" + kind); err == nil {
			t.Fatalf("%s: device left behind", kind)
		}
	}
}
