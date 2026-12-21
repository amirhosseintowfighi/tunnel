package addon

import (
	"os"
	"testing"
)

// uses the archives already downloaded to the scratchpad, if present, to check
// that the pinned sums match and extract pulls out a Linux ELF binary.
func TestExtractRealArchives(t *testing.T) {
	cases := []struct {
		name, file, arch string
	}{
		{"backhaul", "/tmp/claude-0/s/055223548653/scratchpad/dl/backhaul_linux_amd64.tar.gz", "amd64"},
		{"frps", "/tmp/claude-0/s/055223548653/scratchpad/dl/frp_0.72.1_linux_amd64.tar.gz", "amd64"},
		{"xray", "/tmp/claude-0/s/055223548653/scratchpad/dl/Xray-linux-64.zip", "amd64"},
	}
	for _, c := range cases {
		data, err := os.ReadFile(c.file)
		if err != nil {
			t.Skipf("archive %s not present: %v", c.file, err)
			continue
		}
		p := Catalog[c.name]
		if got := sha256hex(data); got != p.Sum[c.arch] {
			t.Errorf("%s: pinned sum %s != file sum %s", c.name, p.Sum[c.arch], got)
		}
		bin, err := extract(data, p)
		if err != nil {
			t.Fatalf("%s extract: %v", c.name, err)
		}
		if len(bin) < 4 || string(bin[:4]) != "\x7fELF" {
			t.Errorf("%s: extracted member is not an ELF binary (%d bytes)", c.name, len(bin))
		}
	}
}
