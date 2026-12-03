//go:build !unix

package testrun

import (
	"os"
	"sync"
)

var crashMu sync.Mutex

// lockEvidence serializes evidence access within this process only
// (non-unix fallback: no cross-process flock).
func lockEvidence(_ *os.File, _ bool) (func(), error) {
	crashMu.Lock()
	return crashMu.Unlock, nil
}
