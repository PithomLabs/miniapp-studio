package agentlaunch

import (
	"fmt"
	"os"
	"path/filepath"
)

// probeFileName is the fixed self-test artifact: no secrets, no job
// content, removed after each probe (best effort).
const probeFileName = ".studio-write-probe"

// SelfTest verifies the declared filesystem contract BEFORE opencode
// starts, under the exact confinement of the caller: for each
// directory the agent runtime legitimately writes, it performs a
// real create/write/read/delete cycle. The first failure names the
// exact path and errno and stops the launch — a precise signal
// instead of another bootstrap→dispatch→journal round trip.
//
// Probed: $HOME, the XDG config/data/cache defaults (the agent env
// sets HOME without XDG overrides, so Bun/opencode resolve here),
// the job workdir, the temp dir, and the spool job dir (empty in
// stdin mode: skipped). This tests the contract, not a prediction
// of every future plugin path.
func SelfTest(home, workDir, spoolJobDir, tmpdir string) error {
	dirs := []struct {
		what string
		path string
	}{
		{"home", home},
		{"xdg-config", filepath.Join(home, ".config")},
		{"xdg-data", filepath.Join(home, ".local", "share")},
		{"xdg-cache", filepath.Join(home, ".cache")},
		{"workdir", workDir},
		{"tmpdir", tmpdir},
	}
	if spoolJobDir != "" {
		dirs = append(dirs, struct {
			what string
			path string
		}{"spool-jobdir", spoolJobDir})
	}
	for _, d := range dirs {
		if d.path == "" {
			return fmt.Errorf("agentlaunch: self-test: empty %s path", d.what)
		}
		if err := os.MkdirAll(d.path, 0o700); err != nil {
			return fmt.Errorf("agentlaunch: self-test: %s %s: mkdir: %w", d.what, d.path, err)
		}
		probe := filepath.Join(d.path, probeFileName)
		if err := os.WriteFile(probe, []byte("probe\n"), 0o600); err != nil {
			return fmt.Errorf("agentlaunch: self-test: %s %s: write: %w", d.what, d.path, err)
		}
		if _, err := os.ReadFile(probe); err != nil {
			_ = os.Remove(probe)
			return fmt.Errorf("agentlaunch: self-test: %s %s: read: %w", d.what, d.path, err)
		}
		if err := os.Remove(probe); err != nil {
			return fmt.Errorf("agentlaunch: self-test: %s %s: delete: %w", d.what, d.path, err)
		}
	}
	return nil
}
