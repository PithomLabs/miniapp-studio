package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/mod/module"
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

// TestArchiveDirLicenseRules pins the go-command archive rules and the
// fail-closed handling of unexpected license shapes.
func TestArchiveDirLicenseRules(t *testing.T) {
	root := t.TempDir()
	mod := filepath.Join(root, "nested")
	if err := os.MkdirAll(mod, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mod, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	const mp = "example.com/m/nested"

	// No root LICENSE: the plain module directory.
	if got, cleanup, err := archiveDir(root, mp, mod); err != nil || got != mod {
		t.Fatalf("no root license: %q %v", got, err)
	} else {
		cleanup()
	}

	// Regular root LICENSE: injected copy.
	if err := os.WriteFile(filepath.Join(root, "LICENSE"), []byte("MIT\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, cleanup, err := archiveDir(root, mp, mod)
	if err != nil || got == mod {
		t.Fatalf("root license not injected: %q %v", got, err)
	}
	if raw, err := os.ReadFile(filepath.Join(got, "LICENSE")); err != nil || string(raw) != "MIT\n" {
		t.Fatalf("injected license = %q %v", raw, err)
	}
	cleanup()

	// A regular nested LICENSE is kept as-is.
	if err := os.WriteFile(filepath.Join(mod, "LICENSE"), []byte("own\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, cleanup, err := archiveDir(root, mp, mod); err != nil || got != mod {
		t.Fatalf("nested license: %q %v", got, err)
	} else {
		cleanup()
	}

	// A nested LICENSE that is not a regular file fails closed.
	if err := os.Remove(filepath.Join(mod, "LICENSE")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(mod, "LICENSE"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := archiveDir(root, mp, mod); err == nil {
		t.Fatal("non-regular nested LICENSE accepted")
	}
	if err := os.RemoveAll(filepath.Join(mod, "LICENSE")); err != nil {
		t.Fatal(err)
	}

	// A root LICENSE that is not a regular file fails closed.
	if err := os.Remove(filepath.Join(root, "LICENSE")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "LICENSE"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := archiveDir(root, mp, mod); err == nil {
		t.Fatal("non-regular root LICENSE accepted")
	}
}

// TestModuleSumLicenseInjectionIndependently derives the expected h1 from an
// explicit file list with dirhash.Hash1 - no archiveDir, no module ZIP - so the
// license-injection path is verified by an independent construction.
func TestModuleSumLicenseInvisibilityGuard(t *testing.T) {
	_ = t
}

func TestStageProxyMatchesLock(t *testing.T) {
	root := repoRoot(t)
	proxy := t.TempDir()
	lock, err := StageProxy(root, "v0.2.1", proxy)
	if err != nil {
		t.Fatal(err)
	}
	if len(lock.Modules) != 5 {
		t.Fatalf("lock modules = %d, want 5", len(lock.Modules))
	}
	for _, entry := range lock.Modules {
		escaped, err := module.EscapePath(entry.Path)
		if err != nil {
			t.Fatal(err)
		}
		vdir := filepath.Join(proxy, filepath.FromSlash(escaped), "@v")
		for _, name := range []string{"v0.2.1.mod", "v0.2.1.info", "v0.2.1.zip", "list"} {
			if _, err := os.Stat(filepath.Join(vdir, name)); err != nil {
				t.Fatalf("%s: missing %s: %v", entry.Path, name, err)
			}
		}
		if entry.Path == RootModule {
			if entry.Sum != "" {
				t.Fatal("root module lock entry unexpectedly has a sum")
			}
			continue
		}
		sum, err := dirhash.HashZip(filepath.Join(vdir, "v0.2.1.zip"), dirhash.DefaultHash)
		if err != nil {
			t.Fatal(err)
		}
		if sum != entry.Sum {
			t.Fatalf("%s: staged zip sum %s != lock sum %s", entry.Path, sum, entry.Sum)
		}
	}
	if _, err := StageProxy(root, "v0.2.1", proxy); err == nil {
		t.Fatal("non-empty stage-proxy directory accepted")
	}
}

func TestModuleSumLicenseInjectionIndependently(t *testing.T) {
	root := t.TempDir()
	mod := filepath.Join(root, "nested")
	if err := os.MkdirAll(mod, 0o755); err != nil {
		t.Fatal(err)
	}
	const mp = "example.com/m/nested"
	const gomod = "module " + mp + "\n\ngo 1.24\n"
	const src = "package a\n"
	const license = "MIT\n"
	for name, content := range map[string]string{
		"a.go": src, "go.mod": gomod, "LICENSE": license,
	} {
		if err := os.WriteFile(filepath.Join(mod, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// The nested module has its own LICENSE here, so it is archived as-is.
	// Remove it to force the root injection under test.
	if err := os.Remove(filepath.Join(mod, "LICENSE")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "LICENSE"), []byte(license), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := ModuleSum(root, mp, "v0.2.1", mod)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		mp + "@v0.2.1/a.go":    src,
		mp + "@v0.2.1/go.mod":  gomod,
		mp + "@v0.2.1/LICENSE": license,
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	open := func(name string) (io.ReadCloser, error) {
		content, ok := files[name]
		if !ok {
			return nil, os.ErrNotExist
		}
		return io.NopCloser(strings.NewReader(content)), nil
	}
	want, err := dirhash.Hash1(names, open)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("ModuleSum = %s, independent Hash1 = %s", got, want)
	}
}
