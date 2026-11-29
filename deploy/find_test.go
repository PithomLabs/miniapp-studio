package deploy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeApproval(t *testing.T, dir, name string, consumed bool) string {
	t.Helper()
	adir := filepath.Join(dir, ".studio", "approvals")
	if err := os.MkdirAll(adir, 0o700); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(adir, name)
	if err := os.WriteFile(p, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if consumed {
		if err := os.WriteFile(p+".consumed", []byte{}, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Distinct mtimes for determinism.
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(p, past, past); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFindApproval(t *testing.T) {
	t.Run("none", func(t *testing.T) {
		if _, err := FindApproval(t.TempDir(), "deploy"); err == nil {
			t.Fatal("found phantom approval")
		}
	})
	t.Run("single", func(t *testing.T) {
		dir := t.TempDir()
		want := writeApproval(t, dir, "deploy-abc.json", false)
		writeApproval(t, dir, "deploy-old.json", true)
		writeApproval(t, dir, "stop-abc.json", false)
		got, err := FindApproval(dir, "deploy")
		if err != nil || got != want {
			t.Fatalf("got %q, %v", got, err)
		}
	})
	t.Run("ambiguous", func(t *testing.T) {
		dir := t.TempDir()
		writeApproval(t, dir, "deploy-a.json", false)
		writeApproval(t, dir, "deploy-b.json", false)
		_, err := FindApproval(dir, "deploy")
		if err == nil || !strings.Contains(err.Error(), "disambiguate") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("all consumed", func(t *testing.T) {
		dir := t.TempDir()
		writeApproval(t, dir, "deploy-a.json", true)
		if _, err := FindApproval(dir, "deploy"); err == nil {
			t.Fatal("consumed approval offered")
		}
	})
}
