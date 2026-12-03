//go:build unix

package testrun

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// lockEvidence takes an advisory lock on an evidence file:
// exclusive for writers, shared for readers. Returns the releaser.
func lockEvidence(f *os.File, exclusive bool) (func(), error) {
	flag := unix.LOCK_SH
	if exclusive {
		flag = unix.LOCK_EX
	}
	if err := unix.Flock(int(f.Fd()), flag); err != nil {
		return nil, fmt.Errorf("testrun: evidence lock: %w", err)
	}
	return func() { _ = unix.Flock(int(f.Fd()), unix.LOCK_UN) }, nil
}
