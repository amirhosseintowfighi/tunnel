package safehttp

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Places that may turn off Go's certificate check, because they do one of their
// own (a pin or the chain) or, for sniscan, only report what they find.
var ownCheck = map[string]int{
	"internal/sniscan/sniscan.go": 1, "internal/web/web.go": 1,
	"internal/dgram/dgram.go": 1, "internal/panel/remotes.go": 1,
}

// What must not come into the product again, wherever somebody adds it.
func TestRepo(t *testing.T) {
	never := map[string]*regexp.Regexp{
		"SSH without a check of the host key": regexp.MustCompile(`InsecureIgnoreHostKey|StrictHostKeyChecking[= ]+(no|accept-new)`),
		"a download that is run unseen":       regexp.MustCompile(`(curl|wget)\b[^\n|]*\|\s*(sudo\s+)?([A-Z_]+=\S+\s+)*(ba|da)?sh\b`),
		"a download without a certificate":    regexp.MustCompile(`curl\s[^\n|]*(\s-[a-zA-Z]*k[a-zA-Z]*\s|--insecure)[^\n]*(github|\.sh\b|\.tar)`),
		"an HTTP client without limits":       regexp.MustCompile(`http\.(DefaultClient|Get|Post|Head)\b`),
	}
	root, found := "../..", map[string]int{}
	check := func(p string) {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for what, re := range never {
			if m := re.Find(b); m != nil {
				t.Errorf("%s: %s: %s", p, what, m)
			}
		}
		if n := strings.Count(string(b), "InsecureSkipVerify:"); n > 0 {
			r, _ := filepath.Rel(root, p)
			found[r] = n
		}
	}
	for _, d := range []string{"cmd", "internal", "scripts"} {
		filepath.WalkDir(filepath.Join(root, d), func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				t.Fatal(err)
			}
			switch filepath.Ext(p) {
			case ".go", ".js", ".sh", ".html":
				if !strings.HasSuffix(p, "_test.go") && !strings.Contains(p, "vendor") {
					check(p)
				}
			}
			return nil
		})
	}
	for _, p := range []string{"install.sh", "../README.md", "../README.fa.md"} {
		check(filepath.Join(root, p))
	}
	for p, n := range found {
		if ownCheck[p] != n {
			t.Errorf("%s turns off the certificate check in %d places, %d are known", p, n, ownCheck[p])
		}
	}
}
