//go:build unix

package deploy

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// Lock serializes deployment operations per workspace across processes
// (advisory flock on a workspace lock file). The returned func releases.
func Lock(workspace string) (func(), error) {
	dir := filepath.Join(workspace, ".studio")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("deploy: state dir: %w", err)
	}
	f, err := os.OpenFile(filepath.Join(dir, "deploy.lock"), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("deploy: lock file: %w", err)
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("deploy: lock: %w", err)
	}
	return func() { _ = f.Close() }, nil
}
