package carrier

import (
	"os/exec"
	"path/filepath"
	"testing"

	"lane/internal/fsafe"
)

// Whatever a value holds, a shell that reads the file gets it back and runs nothing.
func TestShellConf(t *testing.T) {
	d := t.TempDir()
	for _, v := range []string{"10.0.0.1/30", "", "a b", "it's", "'; touch HIT; '", "$(touch HIT)", "`touch HIT`", "x\ntouch HIT\n", `\'"$HOME`, "a;b&c|d>HIT", "'''", "سلام"} {
		p := filepath.Join(d, "x.conf")
		if err := fsafe.Write(p, []byte(shellConf("A", v, "B", "end")), 0o600); err != nil {
			t.Fatal(err)
		}
		c := exec.Command("sh", "-c", `. ./x.conf; printf '%s|%s' "$A" "$B"`)
		c.Dir = d
		if out, err := c.CombinedOutput(); err != nil || string(out) != v+"|end" {
			t.Errorf("%q came back as %q, %v", v, out, err)
		}
	}
	if l, _ := filepath.Glob(filepath.Join(d, "*")); len(l) != 1 {
		t.Fatal("something was run: ", l)
	}
}

func TestGoldenNames(t *testing.T) {
	if a, b := goldenName("fl1gg", 1), goldenName("fsgg", 1); a != "fl1" || b != "fs1" {
		t.Fatal(a, b)
	}
}
