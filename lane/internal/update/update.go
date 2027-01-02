// Package update installs a FastLane release over the running one: it
// downloads the tarball, checks it against the release's SHA256SUMS, swaps
// the files in and keeps the old ones, so a release that does not come up
// can be rolled back.
package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"lane/internal/fsafe"

	"lane/internal/unpack"
)

const Repo = "amirhosseintowfighi/tunnel"

// Base is where release files are downloaded from (tests change it).
var Base = "https://github.com/" + Repo + "/releases/download"

// LibDir holds the bundled tunnel programs.
const LibDir = "/usr/local/lib/fastlane/bin"

// DocDir holds the licences of everything a release contains.
const DocDir = "/usr/local/share/doc/fastlane"

// Docs puts the release's licence texts in place of the old ones.
func Docs(dir, doc string) error {
	src, dst := filepath.Join(dir, "LICENSES"), filepath.Join(doc, "LICENSES")
	if _, err := os.Stat(src); err != nil {
		return nil
	}
	if err := os.MkdirAll(doc, 0o755); err != nil {
		return err
	}
	tmp := dst + ".new"
	os.RemoveAll(tmp)
	if err := os.CopyFS(tmp, os.DirFS(src)); err != nil {
		os.RemoveAll(tmp)
		return err
	}
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

// Asset is the tarball name of version for this CPU.
func Asset(version string) string { return AssetFor(version, runtime.GOARCH) }

// AssetFor is the same for another CPU.
func AssetFor(version, arch string) string {
	return fmt.Sprintf("fastlane-%s-linux-%s.tar.gz", version, arch)
}

// Mirror downloads what another server needs to install version, checks it and
// puts it in dir. What is there and right is not downloaded again.
func Mirror(ctx context.Context, c *http.Client, version, arch, dir string) ([]string, error) {
	return MirrorFrom(ctx, c, Base, version, arch, dir)
}

// MirrorFrom is the same from another place than GitHub. It need not be trusted:
// the signature decides.
func MirrorFrom(ctx context.Context, c *http.Client, base, version, arch, dir string) ([]string, error) {
	if !Signed() {
		return nil, errors.New("this build knows no release key")
	}
	name := AssetFor(version, arch)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	have := func(n string) []byte { b, _ := os.ReadFile(filepath.Join(dir, n)); return b }
	fetch := func(n string, max int64, ok func([]byte) error) ([]byte, error) {
		b, err := get(ctx, c, base+"/"+version+"/"+n, max)
		if err == nil {
			err = ok(b)
		}
		if err == nil {
			err = fsafe.Write(filepath.Join(dir, n), b, 0o600)
		}
		return b, err
	}
	sums := have("SHA256SUMS")
	if _, err := Sum(sums, name); err != nil || Verify(sums, have("SHA256SUMS.sig")) != nil {
		if sums, err = fetch("SHA256SUMS", 1<<20, func([]byte) error { return nil }); err != nil {
			return nil, err
		}
		if _, err = fetch("SHA256SUMS.sig", 1<<16, func(b []byte) error { return Verify(sums, b) }); err != nil {
			return nil, err
		}
	}
	for n, max := range map[string]int64{"install.sh": 1 << 20, name: 512 << 20} {
		want, err := Sum(sums, n)
		if err != nil {
			return nil, err
		}
		ok := func(b []byte) error {
			if got := sha256.Sum256(b); hex.EncodeToString(got[:]) != want {
				return fmt.Errorf("%s: checksum mismatch", n)
			}
			return nil
		}
		if ok(have(n)) == nil {
			continue
		}
		if _, err := fetch(n, max, ok); err != nil {
			return nil, err
		}
	}
	return []string{"SHA256SUMS", "SHA256SUMS.sig", "install.sh", name}, nil
}

func get(ctx context.Context, c *http.Client, url string, max int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	r, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("%s: HTTP %d", url, r.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, max+1))
	if int64(len(b)) > max {
		return nil, fmt.Errorf("%s: larger than %d MB", url, max>>20)
	}
	return b, err
}

// Sum finds name's checksum in a SHA256SUMS file.
func Sum(sums []byte, name string) (string, error) {
	for _, l := range strings.Split(string(sums), "\n") {
		f := strings.Fields(l)
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name && len(f[0]) == 64 {
			return strings.ToLower(f[0]), nil
		}
	}
	return "", fmt.Errorf("%s is not in SHA256SUMS", name)
}

// Fetch downloads and checks version, and unpacks it into a new directory.
func Fetch(ctx context.Context, c *http.Client, version string, logf func(string, ...any)) (string, error) {
	name := Asset(version)
	logf("downloading %s", name)
	return install(version, logf, func(f string, max int64) ([]byte, error) {
		return get(ctx, c, Base+"/"+version+"/"+f, max)
	})
}

// Open is Fetch for a release that was copied to this server: SHA256SUMS (and
// SHA256SUMS.sig) must lie next to the archive. It also returns the version.
func Open(archive string, logf func(string, ...any)) (dir, version string, err error) {
	base := filepath.Base(archive)
	version = strings.TrimSuffix(strings.TrimPrefix(base, "fastlane-"), "-linux-"+runtime.GOARCH+".tar.gz")
	if base != Asset(version) {
		return "", "", fmt.Errorf("%s: expected a file named like %s", base, Asset("v1.2.3"))
	}
	dir, err = install(version, logf, func(f string, max int64) ([]byte, error) {
		p := filepath.Join(filepath.Dir(archive), f)
		st, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		if st.Size() > max {
			return nil, fmt.Errorf("%s: larger than %d MB", p, max>>20)
		}
		return os.ReadFile(p)
	})
	return dir, version, err
}

func install(version string, logf func(string, ...any), read func(name string, max int64) ([]byte, error)) (string, error) {
	name := Asset(version)
	sums, err := read("SHA256SUMS", 1<<20)
	if err != nil {
		return "", err
	}
	if Signed() {
		sig, err := read("SHA256SUMS.sig", 1<<16)
		if err != nil {
			return "", fmt.Errorf("%s has no signature: %w", version, err)
		}
		if err := Verify(sums, sig); err != nil {
			return "", err
		}
		logf("signature ok")
	}
	want, err := Sum(sums, name)
	if err != nil {
		return "", err
	}
	tgz, err := read(name, 512<<20)
	if err != nil {
		return "", err
	}
	got := sha256.Sum256(tgz)
	if hex.EncodeToString(got[:]) != want {
		return "", fmt.Errorf("checksum mismatch: got %x, SHA256SUMS says %s", got, want)
	}
	logf("checksum ok (%s…)", want[:16])
	dir, err := os.MkdirTemp("", "fastlane-update-")
	if err != nil {
		return "", err
	}
	if err := unpack.TarGz(tgz, unpack.To(dir)); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

// Check runs the new binary and makes sure it reports version.
func Check(dir, version string) error {
	out, err := exec.Command(filepath.Join(dir, "fastlane"), "version").CombinedOutput()
	if err != nil {
		return fmt.Errorf("the new binary does not run here: %v %s", err, strings.TrimSpace(string(out)))
	}
	if !strings.Contains(string(out), version) {
		return fmt.Errorf("the new binary says %q, expected %s", strings.TrimSpace(string(out)), version)
	}
	return nil
}

// CheckPrev makes sure that the version kept at bin.prev is a whole program that
// runs here, before it takes the place of one that does.
func CheckPrev(bin string) (version string, err error) {
	p := bin + ".prev"
	st, err := os.Lstat(p)
	switch {
	case err != nil:
		return "", errors.New("no earlier version is kept")
	case !st.Mode().IsRegular() || st.Size() == 0 || st.Size() > 256<<20:
		return "", fmt.Errorf("%s is not a program", p)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, p, "version").Output()
	v, ok := strings.CutPrefix(strings.TrimSpace(string(out)), "fastlane ")
	if err != nil || !ok || v == "" || strings.ContainsAny(v, " \n") {
		return "", fmt.Errorf("the earlier version does not run (%v); nothing was changed", err)
	}
	return v, nil
}

// Swap puts the unpacked release in place of bin (and lib), keeping the old
// files as *.prev. It returns an undo function.
func Swap(dir, bin, lib string) (func() error, error) {
	var libs []string
	undo := func(files []string) error {
		var first error
		for _, p := range files {
			if _, err := os.Stat(p + ".prev"); err == nil {
				if err := os.Rename(p+".prev", p); err != nil && first == nil {
					first = err
				}
			}
		}
		return first
	}
	if ents, _ := os.ReadDir(filepath.Join(dir, "lib")); len(ents) > 0 {
		os.MkdirAll(lib, 0o755)
		for _, e := range ents {
			dst := filepath.Join(lib, e.Name())
			if err := replace(filepath.Join(dir, "lib", e.Name()), dst); err != nil {
				undo(libs) // e.g. the disk is full: leave everything as it was
				return nil, err
			}
			libs = append(libs, dst)
		}
	}
	// the main program last, so a failure above never leaves a new one behind
	if err := replace(filepath.Join(dir, "fastlane"), bin); err != nil {
		undo(libs)
		return nil, err
	}
	return func() error { return undo(append([]string{bin}, libs...)) }, nil
}

// replace writes src over dst atomically and keeps dst as dst.prev.
func replace(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if _, err := os.Stat(dst); err == nil {
		os.Remove(dst + ".prev")
		if err := os.Link(dst, dst+".prev"); err != nil {
			if err := copyFile(dst, dst+".prev"); err != nil {
				return err
			}
		}
	}
	return fsafe.Write(dst, b, 0o755)
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return fsafe.Write(dst, b, 0o755)
}

// Healthy waits until the systemd unit has stayed active for hold.
func Healthy(unit string, hold, max time.Duration) error {
	end := time.Now().Add(max)
	var since time.Time
	for time.Now().Before(end) {
		out, _ := exec.Command("systemctl", "is-active", unit).Output()
		if strings.TrimSpace(string(out)) == "active" {
			if since.IsZero() {
				since = time.Now()
			}
			if time.Since(since) >= hold {
				return nil
			}
		} else {
			since = time.Time{}
		}
		time.Sleep(time.Second)
	}
	return errors.New(unit + " did not stay running")
}
