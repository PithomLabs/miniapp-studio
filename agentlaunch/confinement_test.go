package agentlaunch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSelfTestPass(t *testing.T) {
	home := t.TempDir()
	work := filepath.Join(home, "work", "job-1")
	spool := filepath.Join(t.TempDir(), "job-1")
	if err := os.MkdirAll(spool, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := SelfTest(home, work, spool, t.TempDir()); err != nil {
		t.Fatalf("SelfTest: %v", err)
	}
	// No probe artifacts left behind.
	for _, dir := range []string{home, filepath.Join(home, ".config"),
		filepath.Join(home, ".local", "share"), filepath.Join(home, ".cache"),
		work, spool} {
		if _, err := os.Stat(filepath.Join(dir, probeFileName)); !os.IsNotExist(err) {
			t.Fatalf("probe leftover in %s", dir)
		}
	}
	// Empty spool dir is skipped (stdin mode), not an error.
	if err := SelfTest(home, work, "", t.TempDir()); err != nil {
		t.Fatalf("SelfTest without spool: %v", err)
	}
}

func TestSelfTestNamesFailingPath(t *testing.T) {
	home := t.TempDir()
	work := filepath.Join(home, "work", "job-1")
	// Block the XDG cache path with an unreadable file (simulates EROFS).
	blocker := filepath.Join(home, ".cache")
	if err := os.WriteFile(blocker, []byte("x"), 0o400); err != nil {
		t.Fatal(err)
	}
	err := SelfTest(home, work, "", t.TempDir())
	if err == nil {
		t.Fatal("blocked cache dir passed")
	}
	if !strings.Contains(err.Error(), blocker) {
		t.Fatalf("error %q does not name the failing path %q", err, blocker)
	}
	if !strings.Contains(err.Error(), "xdg-cache") {
		t.Fatalf("error %q does not name the failing area", err)
	}
	// Empty home fails closed, never probes "".
	if err := SelfTest("", work, "", t.TempDir()); err == nil {
		t.Fatal("empty home accepted")
	}
}
