// Package update installs a FastLane release over the running one: it
// downloads the tarball, checks it against the release's SHA256SUMS, swaps
// the files in and keeps the old ones, so a release that does not come up
// can be rolled back.
package update

import (
	"archive/tar"
	"compress/gzip"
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
)

const Repo = "amirhosseintowfighi/tunnel"

// Base is where release files are downloaded from (tests change it).
var Base = "https://github.com/" + Repo + "/releases/download"

// LibDir holds the bundled tunnel programs.
const LibDir = "/usr/local/lib/fastlane/bin"

// Asset is the tarball name of version for this CPU.
func Asset(version string) string {
	return fmt.Sprintf("fastlane-%s-linux-%s.tar.gz", version, runtime.GOARCH)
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
	sums, err := get(ctx, c, Base+"/"+version+"/SHA256SUMS", 1<<20)
	if err != nil {
		return "", err
	}
	want, err := Sum(sums, name)
	if err != nil {
		return "", err
	}
	tgz, err := get(ctx, c, Base+"/"+version+"/"+name, 512<<20)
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
	if err := untar(tgz, dir); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

func untar(tgz []byte, dir string) error {
	zr, err := gzip.NewReader(strings.NewReader(string(tgz)))
	if err != nil {
		return err
	}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		clean := filepath.Clean(h.Name)
		if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
			return fmt.Errorf("bad path in archive: %s", h.Name)
		}
		p := filepath.Join(dir, clean)
		switch h.Typeflag {
		case tar.TypeDir:
			os.MkdirAll(p, 0o755)
		case tar.TypeReg:
			os.MkdirAll(filepath.Dir(p), 0o755)
			f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(h.Mode)&0o755)
			if err != nil {
				return err
			}
			_, err = io.Copy(f, io.LimitReader(tr, 512<<20))
			f.Close()
			if err != nil {
				return err
			}
		}
	}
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
	tmp := dst + ".new"
	if err := os.WriteFile(tmp, b, 0o755); err != nil {
		os.Remove(tmp)
		return err
	}
	if _, err := os.Stat(dst); err == nil {
		os.Remove(dst + ".prev")
		if err := os.Link(dst, dst+".prev"); err != nil {
			if err := copyFile(dst, dst+".prev"); err != nil {
				os.Remove(tmp)
				return err
			}
		}
	}
	return os.Rename(tmp, dst)
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o755)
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
