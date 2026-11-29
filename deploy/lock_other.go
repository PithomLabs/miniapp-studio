//go:build !unix

package deploy

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var otherMu sync.Mutex
var otherLocks = map[string]*sync.Mutex{}

// Lock serializes deployment operations per workspace within this
// process only (non-unix fallback: no cross-process flock). Concurrent
// broker processes on such platforms must be avoided by operations.
func Lock(workspace string) (func(), error) {
	dir := filepath.Join(workspace, ".studio")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("deploy: state dir: %w", err)
	}
	otherMu.Lock()
	mu, ok := otherLocks[workspace]
	if !ok {
		mu = &sync.Mutex{}
		otherLocks[workspace] = mu
	}
	otherMu.Unlock()
	mu.Lock()
	return mu.Unlock, nil
}
