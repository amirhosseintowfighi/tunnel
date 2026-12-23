// Package addon fetches the external tunnel programs (Xray, FRP, Backhaul) on
// demand instead of bundling them in the FastLane release. Each is pinned to a
// version and a per-architecture SHA-256; a download whose hash does not match
// is refused. Files land in update.LibDir, which the carrier's FindBin
// searches.
package addon

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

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
	if ok, _ := verifyInstalled(dst, sum); ok {
		return dst, nil // already the pinned build (its .sum marker records the source hash)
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
	// GitHub may be blocked where the entry is: a copy the operator put there
	// by hand, or an earlier version, still works.
	if have := installed(p.Bin, dst); have != "" {
		if logf != nil {
			logf("cannot fetch %s %s (%v); using %s", name, p.Version, f.err, have)
		}
		return have, nil
	}
	return "", fmt.Errorf("cannot fetch %s: %w (download %s elsewhere, unpack it and copy the program to %s)", name, f.err, url, dst)
}

type flight struct {
	done chan struct{}
	err  error
}

var (
	mu      sync.Mutex
	flights = map[string]*flight{}
)

// installed finds the program without looking at its version.
func installed(bin, dst string) string {
	if st, err := os.Stat(dst); err == nil && st.Mode().IsRegular() {
		if st.Mode()&0o111 == 0 {
			os.Chmod(dst, 0o755)
		}
		return dst
	}
	if p, err := exec.LookPath(bin); err == nil {
		return p
	}
	return ""
}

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
	bin, err := extract(data, p)
	if err != nil {
		return err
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
	return os.WriteFile(dst+".sum", []byte(sum), 0o644)
}

// verifyInstalled checks whether the already-installed binary came from the
// pinned download, using the recorded source hash in <bin>.sum.
func verifyInstalled(dst, sum string) (bool, error) {
	rec, err := os.ReadFile(dst + ".sum")
	if err != nil {
		return false, err
	}
	if string(bytes.TrimSpace(rec)) != sum {
		return false, nil
	}
	if _, err := os.Stat(dst); err != nil {
		return false, err
	}
	return true, nil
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
	return io.ReadAll(io.LimitReader(resp.Body, 200<<20))
}

func extract(data []byte, p Program) ([]byte, error) {
	member := p.Member
	if member == "" {
		member = p.Bin
	}
	switch p.Extract {
	case "", "none":
		return data, nil
	case "tar.gz":
		gz, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		tr := tar.NewReader(gz)
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, err
			}
			if filepath.Base(h.Name) == member {
				return io.ReadAll(io.LimitReader(tr, 200<<20))
			}
		}
		return nil, fmt.Errorf("%s not found in archive", member)
	case "zip":
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, err
		}
		for _, f := range zr.File {
			if filepath.Base(f.Name) == member {
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				defer rc.Close()
				return io.ReadAll(io.LimitReader(rc, 200<<20))
			}
		}
		return nil, fmt.Errorf("%s not found in zip", member)
	}
	return nil, errors.New("unknown extract type")
}
