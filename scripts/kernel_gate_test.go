package scripts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestKernelT1GateShape pins the L1 gate wiring mechanically: the T1
// task must run the whole module (`./...`, covering dryrun and every
// memory suite) under `-race`. A narrowed package list or a dropped
// race flag fails here before it can silently shrink coverage.
func TestKernelT1GateShape(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "Taskfile.kernel.yml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	testAt := strings.Index(text, "\n  test:\n")
	if testAt < 0 {
		t.Fatal("Taskfile.kernel.yml lacks a test task")
	}
	// Slice to the next top-level task (two-space indent ends it).
	rest := text[testAt+len("\n  test:\n"):]
	end := strings.Index(rest, "\n  test:db:")
	if end < 0 {
		t.Fatal("test task has no test:db successor (unexpected layout)")
	}
	block := rest[:end]
	if !strings.Contains(block, "go test ./...") {
		t.Fatalf("T1 gate narrowed (want `go test ./...`):\n%s", block)
	}
	if !strings.Contains(block, "-race") {
		t.Fatalf("T1 gate lost -race:\n%s", block)
	}
	if strings.Contains(block, "./kerneltest/ ./identity/") {
		t.Fatalf("T1 gate still carries the narrowed package list:\n%s", block)
	}
}

// TestTaskfilesUseCommandNotCmd pins the `command -v` spelling
// (`cmd` is not a POSIX shell builtin — the env tasks would fail on
// every Linux/macOS runner).
func TestTaskfilesUseCommandNotCmd(t *testing.T) {
	root := repoRoot(t)
	for _, f := range []string{"Taskfile.kernel.yml", "Taskfile.miniapp1.yml"} {
		raw, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(raw), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "- cmd -v") || trimmed == "cmd -v" {
				t.Fatalf("%s still uses `cmd -v`: %q", f, line)
			}
		}
	}
}
