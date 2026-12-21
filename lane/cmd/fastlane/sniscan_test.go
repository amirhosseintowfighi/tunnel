package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadHostFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "hosts.txt")
	body := `# candidate Reality SNIs
www.microsoft.com
https://dl.google.com/path/to/thing
  cdn.jsdelivr.net:443   # inline comment

registry.npmjs.org
http://example.org
`
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := readHostFile(p)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"www.microsoft.com",
		"dl.google.com",
		"cdn.jsdelivr.net",
		"registry.npmjs.org",
		"example.org",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("readHostFile parsed wrong\n got: %v\nwant: %v", got, want)
	}
}
