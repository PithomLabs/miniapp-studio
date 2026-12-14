package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/mod/sumdb/dirhash"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestCatalogIsTheFrameworkFamily(t *testing.T) {
	cat, err := Catalog(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		RootModule,
		RootModule + "/kernel",
		RootModule + "/runtime",
		RootModule + "/sdk",
		RootModule + "/t1",
	}
	if len(cat) != len(want) {
		t.Fatalf("catalog = %+v, want %d modules", cat, len(want))
	}
	for i := range want {
		if cat[i].Path != want[i] {
			t.Fatalf("catalog[%d] = %s, want %s", i, cat[i].Path, want[i])
		}
	}
}

func TestLockIsDeterministicAndComplete(t *testing.T) {
	root := repoRoot(t)
	first, err := Generate(root, "v0.2.1")
	if err != nil {
		t.Fatal(err)
	}
	second, err := Generate(root, "v0.2.1")
	if err != nil {
		t.Fatal(err)
	}
	a, err := Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Marshal(second)
	if !bytes.Equal(a, b) {
		t.Fatal("regeneration is not deterministic")
	}
	if first.Release != "v0.2.1" || first.Format != 1 {
		t.Fatalf("bad header: %+v", first)
	}
	seenRoot := false
	for _, m := range first.Modules {
		if m.Path == RootModule {
			seenRoot = true
			if m.Sum != "" {
				t.Fatal("the root module must not carry its own checksum")
			}
			if m.Tag != "v0.2.1" {
				t.Fatalf("root tag = %q", m.Tag)
			}
			continue
		}
		if !strings.HasPrefix(m.Sum, "h1:") {
			t.Fatalf("%s: missing canonical checksum (%q)", m.Path, m.Sum)
		}
		if !strings.HasSuffix(m.Tag, "/v0.2.1") {
			t.Fatalf("%s: tag = %q", m.Path, m.Tag)
		}
	}
	if !seenRoot {
		t.Fatal("root module absent from the lock")
	}
}

// TestNestedSumMatchesIndependentDirhash cross-checks the zip-based sum with
// the independent directory hash for nested modules (no nested modules inside
// them, so both must agree).
func TestNestedSumMatchesIndependentDirhash(t *testing.T) {
	root := repoRoot(t)
	cat, err := Catalog(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range cat {
		if m.Path == RootModule {
			continue
		}
		// The canonical archive layout (root LICENSE injected when absent)
		// is what both the zip path and the independent dir path must hash.
		work, cleanup, err := archiveDir(root, m.Path, m.Dir)
		if err != nil {
			t.Fatal(err)
		}
		want, err := dirhash.HashDir(work, m.Path+"@v0.2.1", dirhash.DefaultHash)
		cleanup()
		if err != nil {
			t.Fatal(err)
		}
		got, err := ModuleSum(root, m.Path, "v0.2.1", m.Dir)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("%s: zip sum %s != dirhash %s", m.Path, got, want)
		}
	}
}

func TestVerifyDetectsDrift(t *testing.T) {
	root := repoRoot(t)
	out := filepath.Join(t.TempDir(), "modules.lock")
	if err := run([]string{"-root", root, "-out", out}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"-root", root, "-out", out, "-verify"}, io.Discard); err != nil {
		t.Fatalf("fresh lock failed verification: %v", err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, append(raw, []byte(" ")...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"-root", root, "-out", out, "-verify"}, io.Discard); err == nil {
		t.Fatal("drifted lock passed verification")
	}
}
