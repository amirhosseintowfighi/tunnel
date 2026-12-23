package addon

import (
	"os"
	"path/filepath"
	"testing"
)

// With FASTLANE_ADDON_ARCHIVES set to a directory that holds the upstream
// archives, checks that the pinned sums match and that extract pulls out a
// Linux ELF binary.
func TestExtractRealArchives(t *testing.T) {
	dir := os.Getenv("FASTLANE_ADDON_ARCHIVES")
	if dir == "" {
		t.Skip("FASTLANE_ADDON_ARCHIVES is not set")
	}
	cases := []struct {
		name, file, arch string
	}{
		{"backhaul", "backhaul_linux_amd64.tar.gz", "amd64"},
		{"frps", "frp_0.72.1_linux_amd64.tar.gz", "amd64"},
		{"xray", "Xray-linux-64.zip", "amd64"},
	}
	for _, c := range cases {
		data, err := os.ReadFile(filepath.Join(dir, c.file))
		if err != nil {
			t.Fatal(err)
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
