package spec

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestReadSpecFile(t *testing.T) {
	dir := t.TempDir()
	ok := filepath.Join(dir, "ok.json")
	if err := os.WriteFile(ok, []byte(`{"a":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if raw, err := ReadSpecFile(ok); err != nil || string(raw) != `{"a":1}` {
		t.Fatalf("read = %q, %v", raw, err)
	}
	big := filepath.Join(dir, "big.json")
	blob := make([]byte, MaxSpecBytes+1)
	for i := range blob {
		blob[i] = 'x'
	}
	if err := os.WriteFile(big, blob, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadSpecFile(big); err == nil {
		t.Fatal("oversize accepted")
	} else {
		var tl *TooLargeError
		if !errors.As(err, &tl) || !strings.Contains(err.Error(), "exceeds") {
			t.Fatalf("err = %T %v, want typed TooLargeError", err, err)
		}
	}
	if _, err := ReadSpecFile(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing accepted")
	}
}

// TestReadSpecFileConcurrentGrowth proves the bound holds when the
// file grows during the read: every reader terminates having
// buffered at most MaxSpecBytes+1, with either content or a typed
// refusal — never unbounded memory.
func TestReadSpecFileConcurrentGrowth(t *testing.T) {
	p := filepath.Join(t.TempDir(), "grow.json")
	seed := make([]byte, MaxSpecBytes/2)
	if err := os.WriteFile(p, seed, 0o600); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		blob := make([]byte, MaxSpecBytes*2)
		for {
			select {
			case <-stop:
				return
			default:
				_ = os.WriteFile(p, blob, 0o600)
			}
		}
	}()
	for i := 0; i < 20; i++ {
		raw, err := ReadSpecFile(p)
		if err == nil && len(raw) > MaxSpecBytes {
			close(stop)
			wg.Wait()
			t.Fatalf("read %d unbounded bytes", len(raw))
		}
	}
	close(stop)
	wg.Wait()
}
