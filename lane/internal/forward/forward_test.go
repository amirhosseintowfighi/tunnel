package forward

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"lane/internal/config"
)

func TestParsePorts(t *testing.T) {
	for _, ok := range []string{"443", "2053-2056", "8080, 8443,9000-9010"} {
		if _, err := ParsePorts(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "0", "70000", "5-3", "1-5000", "80,80", "a"} {
		if _, err := ParsePorts(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestOverlapsAndClosed(t *testing.T) {
	a := config.Forward{Ports: "443", Proto: "tcp"}
	if !Overlaps(a, config.Forward{Ports: "440-450", Proto: "both"}) || Overlaps(a, config.Forward{Ports: "443", Proto: "udp"}) {
		t.Fatal("overlap wrong")
	}
	f := config.Forward{Plan: &config.Plan{QuotaGB: 1}}
	if Closed(f, Usage{PRx: GB}, time.Now()) != "quota" || Closed(f, Usage{}, time.Now()) != "" {
		t.Fatal("quota")
	}
	f.Plan.Expires = time.Now().Unix() - 1
	if Closed(f, Usage{}, time.Now()) != "expired" {
		t.Fatal("expiry")
	}
}

func TestRenderIsValidNft(t *testing.T) {
	if _, err := exec.LookPath("nft"); err != nil {
		t.Skip("no nft")
	}
	if os.Geteuid() != 0 {
		t.Skip("nft -c needs root (the e2e tests cover this path)")
	}
	fs := []config.Forward{
		{ID: 1, Exit: "de", Ports: "443", Proto: "both"},
		{ID: 2, Exit: "de", Ports: "8443", Proto: "tcp", To: 443, Plan: &config.Plan{RateMbit: 50, MaxConns: 100, MaxIPs: 2}},
		{ID: 3, Exit: "nl", Ports: "2053-2056,3000", Proto: "udp"},
		{ID: 4, Exit: "nl", Ports: "9000", Proto: "tcp"},
	}
	routes := map[int]Route{1: {"de", "10.77.1.1"}, 2: {"de", "10.77.1.1"}, 3: {"nl", "10.77.2.1"}}
	s := Render(fs, routes, map[int]string{1: "", 4: ""})
	c := exec.Command("nft", "-c", "-f", "-")
	c.Stdin = strings.NewReader(s)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s\n%s", err, out, s)
	}
	s = Render(fs, routes, map[int]string{2: "quota"})
	c = exec.Command("nft", "-c", "-f", "-")
	c.Stdin = strings.NewReader(s)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s\n%s", err, out, s)
	}
}
