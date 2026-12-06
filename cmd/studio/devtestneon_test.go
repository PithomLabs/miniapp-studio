package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestVerifyDockerProof_Refusals(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyDockerProof(root, filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Error("missing proof accepted, want refusal")
	}
	red := filepath.Join(t.TempDir(), "red.json")
	if err := os.WriteFile(red, []byte(`{"exit_code":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := verifyDockerProof(root, red); err == nil {
		t.Error("red proof accepted, want refusal")
	}
	stale := filepath.Join(t.TempDir(), "stale.json")
	if err := os.WriteFile(stale, []byte(`{"exit_code":0,"git_head":"deadbeef","source_fingerprint_sha256":"00"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := verifyDockerProof(root, stale); err == nil {
		t.Error("stale proof accepted, want refusal")
	}
}

func TestResolveLatestProof_MissingPointer(t *testing.T) {
	if _, err := resolveLatestProof(t.TempDir(), ""); err == nil {
		t.Error("missing pointer accepted, want refusal naming dev:test")
	}
}

func TestNarrowSuiteCoversDeclaredHosted(t *testing.T) {
	// Anti-drift guard (adversarial P7-5 finding): the narrow -run
	// regex is hand-maintained, exactly the class that rotted the
	// TRUNCATE list. Every test whose source skips with a T2:
	// reason must match narrowNeonRun, or the suite silently drops
	// hosted proofs. Scans *_test.go repo-wide (root module only;
	// kernel/t1/miniapps are separate modules with own gates).
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	re, err := regexp.Compile(narrowNeonRun)
	if err != nil {
		t.Fatalf("narrow regex invalid: %v", err)
	}
	var uncovered []string
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if !strings.HasSuffix(info.Name(), "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		if strings.HasPrefix(rel, "kernel"+string(filepath.Separator)) ||
			strings.HasPrefix(rel, "t1"+string(filepath.Separator)) ||
			strings.HasPrefix(rel, "miniapps"+string(filepath.Separator)) {
			return nil
		}
		// The guard names its own patterns; it never skips itself.
		if rel == filepath.Join("cmd", "studio", "devtestneon_test.go") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		current := ""
		funcRe := regexp.MustCompile(`^func (Test[A-Za-z0-9_]+)\(`)
		for _, line := range strings.Split(string(raw), "\n") {
			if m := funcRe.FindStringSubmatch(line); m != nil {
				current = m[1]
			}
			// Only real skip CALLS count (mechanism tests name
			// "T2:" in fixtures without skipping on it). The
			// requireNeonBinding helper skips T2: on behalf of
			// its callers, so calls to it count as declared.
			declares := (strings.Contains(line, ".Skip(") || strings.Contains(line, ".Skipf(")) &&
				strings.Contains(line, `"T2:`)
			declares = declares || strings.Contains(line, "requireNeonBinding(t)")
			if declares && current != "" {
				if !re.MatchString(current) {
					uncovered = append(uncovered, rel+":"+current)
				}
			}
		}
		return nil
	})
	if len(uncovered) > 0 {
		t.Fatalf("T2:-declared tests missing from narrow suite -run:\n%s", strings.Join(uncovered, "\n"))
	}
}
