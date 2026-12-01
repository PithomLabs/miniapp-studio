//go:build unix

package main

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// lockOperatorsFile serializes operators-file read-modify-write across
// processes via an advisory flock on a sidecar lock file. The sidecar
// (not the target) is locked because tmp+rename replaces the target
// inode — a lock on the target itself would not survive replacement.
// The returned func releases (close); callers must defer it.
func lockOperatorsFile(path string) (func(), error) {
	f, err := os.OpenFile(path+".lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("provision: operators lock: %w", err)
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("provision: operators lock: %w", err)
	}
	return func() { _ = f.Close() }, nil
}
