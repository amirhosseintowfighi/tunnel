package forward

import (
	"encoding/json"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"lane/internal/config"
)

var odd = regexp.MustCompile("[^a-z0-9_{}\\-+,;:@.&=/\\s]")

// What a panel user or an API token sends ends up in a script for nft, run as
// root: only what Validate knows may get there. With FUZZ_NFT=1 nft itself
// checks every script (needs root), because one refused rule stops all ports.
func FuzzRender(f *testing.F) {
	f.Add([]byte(`{"exit":"de","ports":"8080","proto":"tcp","label":"web; }","plan":{"customer":"x\n}","rate_mbit":20,"max_ips":3,"max_conns":10}`))
	f.Add([]byte(`{"ports":"443,2000-2010","proto":"both","mode":"sticky","members":[{"exit":"a","weight":3},{"exit":"b"}],"check":"tcp"}`))
	f.Add([]byte(`{"exit":"de","ports":"8080","proto":"udp","to":53,"plan":{"rate_mbit":1e300,"max_ips":99999999999}}`))
	f.Add([]byte(`{"exit":"de","ports":"8080","proto":"tcp","client_ip":"preserve","allow_from":["203.0.113.0/24","198.51.100.7/32"],"plan":{"max_ips":2}}`))
	nft := os.Getenv("FUZZ_NFT") != ""
	f.Fuzz(func(t *testing.T, b []byte) {
		var x config.Forward
		if json.Unmarshal(b, &x) != nil || Validate(x, []int{22}) != nil {
			return
		}
		x.ID = 1
		rt := Route{Exit: "de", Peer: "10.77.1.2"}
		for _, m := range x.Members {
			rt.Targets = append(rt.Targets, Target{Exit: m.Exit, Peer: "10.77.2.2", Port: m.Port, Weight: m.Weight})
		}
		if x.ClientIP != "" {
			rt.Real = []string{"10.77.1.2", "10.77.2.2"}
		}
		s := Render([]config.Forward{x}, map[int]Route{1: rt}, nil)
		if m := odd.FindString(strings.ReplaceAll(s, "ip saddr != {", "")); m != "" {
			t.Fatalf("%q got into the script:\n%s", m, s)
		}
		if nft {
			c := exec.Command("nft", "-c", "-f", "-")
			c.Stdin = strings.NewReader(s)
			if out, err := c.CombinedOutput(); err != nil {
				t.Fatalf("nft refuses it: %s\n%s", out, s)
			}
		}
	})
}
