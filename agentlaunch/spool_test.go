package agentlaunch

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestValidJobID(t *testing.T) {
	for _, good := range []string{"job-0123456789abcdef", "a", strings.Repeat("z", 64)} {
		if !ValidJobID(good) {
			t.Errorf("ValidJobID(%q) = false, want true", good)
		}
	}
	for _, bad := range []string{"", "../x", "a/b", "a b", "job-*.service", strings.Repeat("z", 65)} {
		if ValidJobID(bad) {
			t.Errorf("ValidJobID(%q) = true, want false", bad)
		}
	}
}

func TestSpoolPathsRefuseTraversal(t *testing.T) {
	spool := t.TempDir()
	if _, err := JobDirFor(spool, "../escape"); err == nil {
		t.Fatal("traversal id accepted for job dir")
	}
	if _, err := JobFileFor(spool, "a/b"); err == nil {
		t.Fatal("slash id accepted for job file")
	}
	if _, err := ResultFileFor("", "job-1"); err == nil {
		t.Fatal("empty spool accepted")
	}
	if _, err := JobDirFor("relative/spool", "job-1"); err == nil {
		t.Fatal("relative spool accepted")
	}
	dir, err := JobDirFor(spool, "job-abc")
	if err != nil {
		t.Fatal(err)
	}
	if dir != filepath.Join(spool, "job-abc") {
		t.Fatalf("dir = %q", dir)
	}
}

// mkspool mirrors the production spool root: 2730 with setgid, so job
// dirs inherit the group + bit exactly as they do under the service.
func mkspool(t *testing.T) string {
	t.Helper()
	spool := t.TempDir()
	if err := os.Chmod(spool, os.ModeSetgid|0o730); err != nil {
		t.Fatal(err)
	}
	return spool
}

func TestWriteJobFileExclusive(t *testing.T) {
	old := syscall.Umask(0o007) // production unit value
	defer syscall.Umask(old)
	spool := mkspool(t)
	body := []byte(`{"job":"job-1"}`)
	if err := WriteJobFile(spool, "job-1", body); err != nil {
		t.Fatalf("first write: %v", err)
	}
	// Replay / duplicate dispatch must fail, never overwrite.
	if err := WriteJobFile(spool, "job-1", []byte(`{"job":"evil"}`)); err == nil {
		t.Fatal("second write accepted, want collision refusal")
	}
	raw, err := os.ReadFile(filepath.Join(spool, "job-1", "job.json"))
	if err != nil || string(raw) != string(body) {
		t.Fatalf("job file = %q, %v; want original bytes", raw, err)
	}
	fi, _ := os.Stat(filepath.Join(spool, "job-1", "job.json"))
	if fi.Mode().Perm() != 0o640 {
		t.Fatalf("job mode = %o, want 640", fi.Mode().Perm())
	}
	if err := WriteJobFile(spool, "../x", body); err == nil {
		t.Fatal("traversal id wrote a file")
	}
	if err := WriteJobFile(spool, "job-2", nil); err == nil {
		t.Fatal("empty job accepted")
	}
}

// TestWriteJobFileModeUnderUmask is the Step 1 regression pair. Under
// the production umask 0007 (unit UMask=), the staged job dir lands
// exactly 2770 with setgid retained — no chmod exists on this path
// (a chmod would silently lose setgid via the CAP_FSETID rule).
// Under 0022 the stat assert refuses to stage rather than produce a
// dir the agent cannot fully use.
func TestWriteJobFileModeUnderUmask(t *testing.T) {
	old := syscall.Umask(0o007)
	defer syscall.Umask(old)
	spool := mkspool(t)
	if err := WriteJobFile(spool, "job-umask1", []byte(`{"job":"x"}`)); err != nil {
		t.Fatalf("write under 0007: %v", err)
	}
	dir := filepath.Join(spool, "job-umask1")
	fi, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o770 {
		t.Fatalf("job dir perm = %04o, want 0770 (group-writable)", fi.Mode().Perm())
	}
	if fi.Mode()&os.ModeSetgid == 0 {
		t.Fatal("job dir lost setgid (group inheritance broken)")
	}
	// The agent-side contract: O_EXCL result creation inside the dir.
	res, err := os.OpenFile(filepath.Join(dir, "result.json"),
		os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		t.Fatalf("agent-style result create: %v", err)
	}
	_ = res.Close()
}

func TestWriteJobFileRefusesWrongUmask(t *testing.T) {
	old := syscall.Umask(0o022)
	defer syscall.Umask(old)
	spool := mkspool(t)
	err := WriteJobFile(spool, "job-umask2", []byte(`{"job":"x"}`))
	if err == nil || !strings.Contains(err.Error(), "refusing to stage") {
		t.Fatalf("err = %v, want fail-closed refusal under 0022", err)
	}
	if _, serr := os.Stat(filepath.Join(spool, "job-umask2")); !os.IsNotExist(serr) {
		t.Fatal("refused staging left a job dir behind")
	}
}

func TestReadResultFile(t *testing.T) {
	spool := t.TempDir()
	if _, found, err := ReadResultFile(spool, "job-1"); err != nil || found {
		t.Fatalf("missing result = found=%v err=%v, want not-found", found, err)
	}
	dir := filepath.Join(spool, "job-1")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := []byte(`{"spec":"e30=","digest":"sha256:x"}`)
	if err := os.WriteFile(filepath.Join(dir, "result.json"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	raw, found, err := ReadResultFile(spool, "job-1")
	if err != nil || !found || string(raw) != string(body) {
		t.Fatalf("result = %q found=%v err=%v", raw, found, err)
	}
	big := make([]byte, MaxResultBytes+1)
	if err := os.WriteFile(filepath.Join(dir, "result.json"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ReadResultFile(spool, "job-1"); err == nil {
		t.Fatal("oversized result accepted")
	}
	if _, _, err := ReadResultFile(spool, "../x"); err == nil {
		t.Fatal("traversal id read attempted")
	}
}
