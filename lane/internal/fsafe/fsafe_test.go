package fsafe

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestWrite(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "f")
	os.WriteFile(p, []byte("old"), 0o644)
	if err := Write(p, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(p); st.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", st.Mode())
	}
	// many writers and a reader: always one whole version
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				if err := Write(p, bytes.Repeat([]byte{byte('a' + i)}, 50000), 0o600); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	for run := true; run; {
		select {
		case <-done:
			run = false
		default:
		}
		b, err := os.ReadFile(p)
		if err != nil || len(b) != 3 && (len(b) != 50000 || !bytes.Equal(b, bytes.Repeat(b[:1], 50000))) {
			t.Fatalf("half a file: %d bytes, %v", len(b), err)
		}
	}
	// a failure leaves the target and no litter
	os.Mkdir(filepath.Join(d, "dir"), 0o755)
	if Write(filepath.Join(d, "dir"), []byte("x"), 0o600) == nil {
		t.Fatal("a directory was replaced")
	}
	if e, _ := os.ReadDir(d); len(e) != 2 {
		t.Fatalf("left behind: %v", e)
	}
}

// Writers and readers at the same time: a reader sees one whole file, always.
func TestWriteAtOnce(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f")
	body := func(i int) []byte { return bytes.Repeat([]byte{byte('a' + i)}, 50000+i) }
	if err := Write(p, body(0), 0o600); err != nil {
		t.Fatal(err)
	}
	var writers, readers sync.WaitGroup
	stop := make(chan struct{})
	for i := range 8 {
		writers.Go(func() {
			for range 20 {
				if err := Write(p, body(i), 0o600); err != nil {
					t.Error(err)
				}
			}
		})
	}
	for range 4 {
		readers.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				b, err := os.ReadFile(p)
				if err != nil || len(b) < 50000 || !bytes.Equal(b, body(int(b[0]-'a'))) {
					t.Errorf("half a file: %d bytes, %v", len(b), err)
					return
				}
			}
		})
	}
	writers.Wait()
	close(stop)
	readers.Wait()
	if l, _ := os.ReadDir(filepath.Dir(p)); len(l) != 1 {
		t.Errorf("%d files left", len(l))
	}
}
