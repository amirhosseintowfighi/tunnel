// Package addon fetches the external tunnel programs (Xray, FRP, Backhaul) on
// demand instead of bundling them in the FastLane release. Each is pinned to a
// version and a per-architecture SHA-256; a download whose hash does not match
// is refused, and so is a program that changed since it was installed. Files
// land in update.LibDir.
package addon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"lane/internal/unpack"
	"lane/internal/update"
)

// Program describes one external program and where to get it.
type Program struct {
	Bin     string            // installed file name, e.g. "xray"
	Version string            // pinned version
	URL     map[string]string // arch -> download URL (amd64, arm64)
	Sum     map[string]string // arch -> sha256 of the download
	Extract string            // "", "tar.gz" or "zip"; "" means the download is the binary
	Member  string            // file to take out of an archive (default: Bin)
}

// Catalog is the pinned set of external programs.
var Catalog = map[string]Program{
	"xray": {
		Bin: "xray", Version: "v26.11.9", Extract: "zip", Member: "xray",
		URL: map[string]string{
			"amd64": "https://github.com/XTLS/Xray-core/releases/download/v26.11.9/Xray-linux-64.zip",
			"arm64": "https://github.com/XTLS/Xray-core/releases/download/v26.11.9/Xray-linux-arm64-v8a.zip",
		},
		Sum: map[string]string{
			"amd64": "b651f7e1d9966ee2c1b1ee1bf8b52c72771824d3065dce96bbc8bcc19ed95f82",
			"arm64": "64ed6858982a7f5eb85d88b811089063bd4f17561f4c8f44e0f1dc8e6f6430be",
		},
	},
	"frps": {
		Bin: "frps", Version: "v0.72.1", Extract: "tar.gz", Member: "frps",
		URL: map[string]string{
			"amd64": "https://github.com/fatedier/frp/releases/download/v0.72.1/frp_0.72.1_linux_amd64.tar.gz",
			"arm64": "https://github.com/fatedier/frp/releases/download/v0.72.1/frp_0.72.1_linux_arm64.tar.gz",
		},
		Sum: map[string]string{
			"amd64": "2cd1ea94ad059d457d52a74a5346fa7807ed196187405e834f5547df20ee4394",
			"arm64": "3e871c34999cc25a20078fe3ccd3e58c6bdd339abe7a07320c5431cb08f0ce2d",
		},
	},
	"frpc": {
		Bin: "frpc", Version: "v0.72.1", Extract: "tar.gz", Member: "frpc",
		URL: map[string]string{
			"amd64": "https://github.com/fatedier/frp/releases/download/v0.72.1/frp_0.72.1_linux_amd64.tar.gz",
			"arm64": "https://github.com/fatedier/frp/releases/download/v0.72.1/frp_0.72.1_linux_arm64.tar.gz",
		},
		Sum: map[string]string{
			"amd64": "2cd1ea94ad059d457d52a74a5346fa7807ed196187405e834f5547df20ee4394",
			"arm64": "3e871c34999cc25a20078fe3ccd3e58c6bdd339abe7a07320c5431cb08f0ce2d",
		},
	},
	"backhaul": {
		Bin: "backhaul", Version: "v0.7.2", Extract: "tar.gz", Member: "backhaul",
		URL: map[string]string{
			"amd64": "https://github.com/Musixal/Backhaul/releases/download/v0.7.2/backhaul_linux_amd64.tar.gz",
			"arm64": "https://github.com/Musixal/Backhaul/releases/download/v0.7.2/backhaul_linux_arm64.tar.gz",
		},
		Sum: map[string]string{
			"amd64": "57bf95c2eabeddb1152d2e94ac42f4310883ce0fb909ee2a57bd53503b2dabbc",
			"arm64": "9a424c97ff16fc3f682e8314c418790d2b5bf3136e008edbb6cd402ea00999f6",
		},
	},
}

// Path is where program `name` is (or would be) installed.
func Path(name string) string {
	p := Catalog[name]
	return filepath.Join(update.LibDir, p.Bin)
}

// Ensure makes sure program `name` is installed and matches its pinned hash,
// downloading it if needed. It returns the installed path.
func Ensure(ctx context.Context, name string, logf func(string, ...any)) (string, error) {
	p, ok := Catalog[name]
	if !ok {
		return "", fmt.Errorf("unknown addon %q", name)
	}
	arch := runtime.GOARCH
	url, sum := p.URL[arch], p.Sum[arch]
	if url == "" || sum == "" {
		return "", fmt.Errorf("%s has no build for %s", name, arch)
	}
	dst := filepath.Join(update.LibDir, p.Bin)
	archive, whole := verifyInstalled(dst)
	if whole && archive == sum {
		return dst, nil // already the pinned build
	}

	// One download per program, shared by everyone who needs it and not tied to
	// the carrier that asked first: a carrier is restarted after about a minute
	// without a connection, which would start a slow download over every time.
	mu.Lock()
	f := flights[name]
	if f == nil {
		f = &flight{done: make(chan struct{})}
		flights[name] = f
		go func() {
			if logf != nil {
				logf("fetching %s %s for %s", name, p.Version, arch)
			}
			f.err = install(p, url, sum, dst)
			mu.Lock()
			delete(flights, name)
			mu.Unlock()
			close(f.done)
		}()
	}
	mu.Unlock()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-f.done:
	}
	if f.err == nil {
		return dst, nil
	}
	// GitHub may be blocked where the entry is: an earlier version that was
	// checked when it was installed, and is unchanged, still works.
	if whole {
		if logf != nil {
			logf("cannot fetch %s %s (%v); using the earlier version in %s", name, p.Version, f.err, dst)
		}
		return dst, nil
	}
	return "", fmt.Errorf("cannot fetch %s: %w (download %s elsewhere, copy it to this server and run: fastlane addon install FILE)", name, f.err, url)
}

// InstallFile installs the programs of a download that was copied to this
// server. The file is recognised by its pinned SHA-256; any other is refused.
func InstallFile(file string) ([]string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	sum := sha256hex(data)
	var done []string
	for name, p := range Catalog {
		if p.Sum[runtime.GOARCH] != sum {
			continue
		}
		if err := put(p, data, sum, filepath.Join(update.LibDir, p.Bin)); err != nil {
			return done, err
		}
		done = append(done, name)
	}
	if len(done) == 0 {
		return nil, fmt.Errorf("%s (sha256 %s) is none of the downloads this version of FastLane accepts; see: fastlane addon list", file, sum)
	}
	slices.Sort(done)
	return done, nil
}

type flight struct {
	done chan struct{}
	err  error
}

var (
	mu      sync.Mutex
	flights = map[string]*flight{}
)

func install(p Program, url, sum, dst string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	data, err := download(ctx, url)
	if err != nil {
		return err
	}
	if sha256hex(data) != sum {
		return errors.New("checksum mismatch (refusing to install)")
	}
	return put(p, data, sum, dst)
}

// put takes the program out of a checked download and moves it into place.
func put(p Program, data []byte, sum, dst string) error {
	bin, err := extract(data, p)
	if err != nil {
		return err
	}
	if err := isProgram(bin); err != nil {
		return fmt.Errorf("%s: %w", p.Bin, err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, bin, 0o755); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return err
	}
	return mark(dst, sum, sha256hex(bin))
}

// isProgram checks that b is a Linux program for this CPU.
func isProgram(b []byte) error {
	f, err := elf.NewFile(bytes.NewReader(b))
	if err != nil {
		return errors.New("not a Linux program")
	}
	want := map[string]elf.Machine{"amd64": elf.EM_X86_64, "arm64": elf.EM_AARCH64}[runtime.GOARCH]
	if f.Machine != want {
		return fmt.Errorf("a program for another CPU (%v)", f.Machine)
	}
	return nil
}

// mark records, next to a program, the hash of the download it came from and
// its own.
func mark(dst, archive, bin string) error {
	return os.WriteFile(dst+".sum", []byte(archive+" "+bin+"\n"), 0o644)
}

// verifyInstalled returns the hash of the download dst came from, and whether
// dst is still what was installed then.
func verifyInstalled(dst string) (archive string, whole bool) {
	rec, err := os.ReadFile(dst + ".sum")
	if err != nil {
		return "", false
	}
	b, err := os.ReadFile(dst)
	if err != nil {
		return "", false
	}
	switch f := strings.Fields(string(rec)); len(f) {
	case 1: // up to v1.2.0 only the download's hash was kept
		mark(dst, f[0], sha256hex(b))
		return f[0], true
	case 2:
		return f[0], f[1] == sha256hex(b)
	}
	return "", false
}

func sha256hex(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func download(ctx context.Context, url string) ([]byte, error) {
	d := &net.Dialer{Timeout: 15 * time.Second}
	c := &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, DialContext: d.DialContext,
		TLSHandshakeTimeout: 15 * time.Second, ResponseHeaderTimeout: 30 * time.Second}}
	defer c.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload+1))
	if len(b) > maxDownload {
		return nil, fmt.Errorf("GET %s: larger than %d MB", url, maxDownload>>20)
	}
	return b, err
}

const maxDownload = 200 << 20

func extract(data []byte, p Program) ([]byte, error) {
	member := p.Member
	if member == "" {
		member = p.Bin
	}
	var walk func([]byte, func(string, os.FileMode, io.Reader) error) error
	switch p.Extract {
	case "", "none":
		return data, nil
	case "tar.gz":
		walk = unpack.TarGz
	case "zip":
		walk = unpack.Zip
	default:
		return nil, errors.New("unknown extract type")
	}
	var out []byte
	err := walk(data, func(name string, _ os.FileMode, r io.Reader) (err error) {
		if path.Base(name) != member {
			return nil
		}
		if out != nil {
			return fmt.Errorf("%s is in the archive twice", member)
		}
		out, err = io.ReadAll(r)
		return err
	})
	if err == nil && len(out) == 0 {
		err = fmt.Errorf("%s not found in the archive", member)
	}
	return out, err
}
