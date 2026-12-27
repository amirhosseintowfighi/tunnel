// Package unpack reads tar.gz and zip archives that came over the network. It
// hands out regular files only and refuses anything a release archive has no
// use for: paths that leave the target, links, devices, repeated names,
// encrypted members, and more data than expected (decompression bombs).
package unpack

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	maxFiles = 10000
	maxFile  = 256 << 20
	maxTotal = 768 << 20
	maxRatio = 200 // unpacked size / archive size
)

var small = int64(1 << 20) // smaller archives may unpack to as much as this size could

type guard struct {
	seen  map[string]bool
	left  int64
	files int
}

func newGuard(size int) *guard {
	return &guard{seen: map[string]bool{}, left: min(maxTotal, max(int64(size), small)*maxRatio)}
}

// name checks a member's path and returns it cleaned.
func (g *guard) name(n string) (string, error) {
	if g.files++; g.files > maxFiles {
		return "", errors.New("too many files in archive")
	}
	c := path.Clean(n)
	if n == "" || strings.ContainsAny(n, "\\\x00") || path.IsAbs(n) || c == ".." || strings.HasPrefix(c, "../") {
		return "", fmt.Errorf("bad path in archive: %q", n)
	}
	if g.seen[c] {
		return "", fmt.Errorf("%q is in the archive twice", n)
	}
	g.seen[c] = true
	return c, nil
}

// file passes a member's data to fn, within the limits.
func (g *guard) file(name string, mode os.FileMode, r io.Reader, fn func(string, os.FileMode, io.Reader) error) error {
	allow := min(maxFile, g.left)
	l := &io.LimitedReader{R: r, N: allow + 1}
	if err := fn(name, mode, l); err != nil {
		return err
	}
	if l.N == 0 {
		return fmt.Errorf("%q unpacks to more data than expected", name)
	}
	g.left -= allow + 1 - l.N
	return nil
}

// TarGz calls fn for every regular file, in order.
func TarGz(data []byte, fn func(name string, mode os.FileMode, r io.Reader) error) error {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	g := newGuard(len(data))
	// members that are skipped, and headers, count too
	all := &io.LimitedReader{R: zr, N: g.left + small*64}
	tr := tar.NewReader(all)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			if all.N <= 0 {
				return errors.New("the archive unpacks to more data than expected")
			}
			return err
		}
		n, err := g.name(h.Name)
		if err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeDir:
		case tar.TypeReg:
			if err := g.file(n, os.FileMode(h.Mode)&0o777, tr, fn); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%q in the archive is not a regular file", h.Name)
		}
	}
}

// Zip calls fn for every regular file, in order.
func Zip(data []byte, fn func(name string, mode os.FileMode, r io.Reader) error) error {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	g := newGuard(len(data))
	for _, f := range zr.File {
		n, err := g.name(f.Name)
		if err != nil {
			return err
		}
		switch {
		case f.Flags&1 != 0:
			return fmt.Errorf("%q in the archive is encrypted", f.Name)
		case f.Mode().IsDir():
			continue
		case !f.Mode().IsRegular():
			return fmt.Errorf("%q in the archive is not a regular file", f.Name)
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		err = g.file(n, f.Mode().Perm(), r, fn)
		r.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// To returns a function for TarGz and Zip that writes the files below dir,
// which must be a new, empty directory.
func To(dir string) func(string, os.FileMode, io.Reader) error {
	return func(name string, mode os.FileMode, r io.Reader) error {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_EXCL, mode&0o755|0o600)
		if err != nil {
			return err
		}
		_, err = io.Copy(f, r)
		if e := f.Close(); err == nil {
			err = e
		}
		return err
	}
}
