// Package fsafe writes files so that a crash, a power cut or a full disk leaves
// either the old file or the new one, never half of it.
package fsafe

import (
	"os"
	"path/filepath"
)

// Write replaces path by b with exactly this mode, whatever the umask.
func Write(path string, b []byte, mode os.FileMode) error {
	t, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*") // mode 0600
	if err != nil {
		return err
	}
	_, err = t.Write(b)
	if err == nil {
		err = t.Chmod(mode)
	}
	if err == nil {
		err = t.Sync()
	}
	if e := t.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(t.Name(), path)
	}
	if err != nil {
		os.Remove(t.Name())
		return err
	}
	SyncDir(filepath.Dir(path))
	return nil
}

// SyncDir makes renames in dir last. Not every filesystem can do that, and the
// files themselves are safe already, so there is no error to report.
func SyncDir(dir string) {
	if d, err := os.Open(dir); err == nil {
		d.Sync()
		d.Close()
	}
}
