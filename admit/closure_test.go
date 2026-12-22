package admit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// requireCC skips cgo digest cases when no C compiler is reachable:
// the digest binds the real compiler identity, which cannot be
// proven without one.
func requireCC(t *testing.T) {
	t.Helper()
	out, err := exec.Command("go", "env", "CC").Output()
	if err != nil {
		t.Skipf("go env CC failed: %v", err)
	}
	fields := strings.Fields(strings.TrimSpace(string(out)))
	if len(fields) == 0 {
		t.Skip("no C compiler configured")
	}
	if _, err := exec.LookPath(fields[0]); err != nil {
		t.Skipf("no C compiler (%s): cgo digest case pending", fields[0])
	}
}

// closureFixture builds a single-module Go workspace under a temp dir.
// Callers mutate copies per case; every Digest runs the real toolchain
// (hermetic: no network, local toolchain, workspace mode off, cgo on).
func closureFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("CGO_ENABLED", "1")
	dir := t.TempDir()
	if _, ok := files["go.mod"]; !ok {
		files["go.mod"] = "module fixture.local/closure\n\ngo 1.24\n"
	}
	if _, ok := files["miniapp.json"]; !ok {
		files["miniapp.json"] = `{"id":"closure","owner":"t","workflows":[]}`
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func digestMust(t *testing.T, dir, tags string) *Closure {
	t.Helper()
	c, err := Digest(dir, tags)
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	return c
}

func copyTree(t *testing.T, src string) string {
	t.Helper()
	dst := t.TempDir()
	var walk func(rel string)
	walk = func(rel string) {
		es, err := os.ReadDir(filepath.Join(src, rel))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range es {
			sp := filepath.Join(src, rel, e.Name())
			dp := filepath.Join(dst, rel, e.Name())
			if e.IsDir() {
				if err := os.MkdirAll(dp, 0o755); err != nil {
					t.Fatal(err)
				}
				walk(filepath.Join(rel, e.Name()))
				continue
			}
			raw, err := os.ReadFile(sp)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(dp, raw, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	walk("")
	return dst
}

func mutate(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

const closureMain = "package main\n\nfunc main() {}\n"

// richFixture carries one file per closure category: plain Go, embed
// asset, assembly, tagged file, and the four test-only categories
// (incl. both test-embed forms). Cgo files arrive via cgoAddon (the
// digest binds the real compiler identity for those).
func richFixture() map[string]string {
	return map[string]string{
		"main.go":        closureMain,
		"asset.txt":      "v1\n",
		"embed.go":       "package main\n\nimport _ \"embed\"\n\n//go:embed asset.txt\nvar asset string\n",
		"asm.s":          "TEXT ·Add(SB),$0-24\n\tRET\n",
		"tagged.go":      "//go:build tagfoo\n\npackage main\n\nfunc tagged() {}\n",
		"main_test.go":   "package main\n\nimport _ \"embed\"\n\n//go:embed testasset.txt\nvar testAsset string\n\nfunc helper() {}\n",
		"testasset.txt":  "t1\n",
		"x_test.go":      "package main_test\n\nimport _ \"embed\"\n\n//go:embed xtestasset.txt\nvar xTestAsset string\n\nfunc xhelper() {}\n",
		"xtestasset.txt": "x1\n",
	}
}

// cgoAddon adds the cgo triple (.go + .c + .h) to a fixture map.
func cgoAddon(files map[string]string) map[string]string {
	files["cgo.go"] = "package main\n\nimport \"C\"\n\nfunc cfn() {}\n"
	files["bridge.c"] = "int bv = 1;\n"
	files["bridge.h"] = "int bv;\n"
	return files
}

// TestDigestDeterministic pins byte-identical digests + file lists
// across runs of one snapshot.
func TestDigestDeterministic(t *testing.T) {
	dir := closureFixture(t, richFixture())
	a := digestMust(t, dir, "")
	b := digestMust(t, dir, "")
	if a.BuildDigest != b.BuildDigest || a.TestDigest != b.TestDigest {
		t.Fatalf("digests differ: %+v vs %+v", a, b)
	}
	if len(a.Files) != len(b.Files) || len(a.TestFiles) != len(b.TestFiles) {
		t.Fatalf("file lists differ in length")
	}
	for i := range a.Files {
		if a.Files[i] != b.Files[i] {
			t.Fatalf("file %d differs", i)
		}
	}
}

// TestDigestBuildMutationMatrix pins that every build-input category
// invalidates the build digest: one case EACH for go.mod, embed
// asset, CGo file, header, assembly, build-tag flip, GOFLAGS change,
// and plain Go source.
func TestDigestBuildMutationMatrix(t *testing.T) {
	base := digestMust(t, closureFixture(t, richFixture()), "")
	cases := []struct {
		name   string
		mutate func(t *testing.T, dir string)
		tags   string
	}{
		{"gomod", func(t *testing.T, dir string) {
			mutate(t, dir, "go.mod", "module fixture.local/closure\n\ngo 1.24\n\n// moved\n")
		}, ""},
		{"embed-asset", func(t *testing.T, dir string) {
			mutate(t, dir, "asset.txt", "v2\n")
		}, ""},
		{"assembly", func(t *testing.T, dir string) {
			mutate(t, dir, "asm.s", "TEXT ·Add(SB),$0-24\n\tNOP\n\tRET\n")
		}, ""},
		{"go-source", func(t *testing.T, dir string) {
			mutate(t, dir, "main.go", "package main\n\nfunc main() { println(1) }\n")
		}, ""},
		{"manifest", func(t *testing.T, dir string) {
			mutate(t, dir, "miniapp.json", `{"id":"closure","owner":"t2","workflows":[]}`)
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := closureFixture(t, richFixture())
			tc.mutate(t, dir)
			got := digestMust(t, dir, tc.tags)
			if got.BuildDigest == base.BuildDigest {
				t.Fatalf("%s mutation left the build digest unchanged", tc.name)
			}
		})
	}
	t.Run("build-tag-flip", func(t *testing.T) {
		dir := closureFixture(t, richFixture())
		a := digestMust(t, dir, "tagfoo")
		b := digestMust(t, dir, "tagbar")
		if a.BuildDigest == b.BuildDigest {
			t.Fatal("tag flip left the build digest unchanged")
		}
		// The tagged file joins the closure only under its tag.
		found := false
		for _, f := range a.Files {
			if f.Path == "tagged.go" {
				found = true
			}
		}
		if !found {
			t.Fatalf("tagged.go missing under tagfoo: %v", a.Files)
		}
		for _, f := range b.Files {
			if f.Path == "tagged.go" {
				t.Fatalf("tagged.go present without its tag: %v", b.Files)
			}
		}
	})
	t.Run("goflags-change", func(t *testing.T) {
		flags := "-mod=mod"
		if os.Getenv("GOFLAGS") == flags {
			flags = "-mod=readonly"
		}
		t.Setenv("GOFLAGS", flags)
		dir := closureFixture(t, richFixture())
		got := digestMust(t, dir, "")
		if got.BuildDigest == base.BuildDigest {
			t.Fatal("GOFLAGS change left the build digest unchanged")
		}
	})
	t.Run("cgo-file", func(t *testing.T) {
		requireCC(t)
		cgoBase := digestMust(t, closureFixture(t, cgoAddon(richFixture())), "")
		dir := closureFixture(t, cgoAddon(richFixture()))
		mutate(t, dir, "bridge.c", "int bv = 2;\n")
		got := digestMust(t, dir, "")
		if got.BuildDigest == cgoBase.BuildDigest {
			t.Fatal("cgo mutation left the build digest unchanged")
		}
	})
	t.Run("header", func(t *testing.T) {
		requireCC(t)
		cgoBase := digestMust(t, closureFixture(t, cgoAddon(richFixture())), "")
		dir := closureFixture(t, cgoAddon(richFixture()))
		mutate(t, dir, "bridge.h", "int bv;\nint extra;\n")
		got := digestMust(t, dir, "")
		if got.BuildDigest == cgoBase.BuildDigest {
			t.Fatal("header mutation left the build digest unchanged")
		}
	})
}

// TestDigestTestClosureSeparation pins the independent test closure:
// test-source changes move ONLY the test digest, and all four
// test-only categories (TestGoFiles, XTestGoFiles, TestEmbedFiles,
// XTestEmbedFiles) are covered.
func TestDigestTestClosureSeparation(t *testing.T) {
	dir := closureFixture(t, richFixture())
	base := digestMust(t, dir, "")
	for _, f := range base.Files {
		if strings.Contains(f.Path, "[") || strings.Contains(f.Path, ".test") {
			t.Fatalf("synthetic test variant leaked into build files: %q", f.Path)
		}
	}
	for _, f := range base.TestFiles {
		if strings.HasPrefix(f.Path, "external:") {
			t.Fatalf("dependency test file leaked into test closure: %q", f.Path)
		}
	}
	paths := map[string]bool{}
	for _, f := range base.TestFiles {
		paths[f.Path] = true
	}
	for _, want := range []string{"main_test.go", "x_test.go", "testasset.txt", "xtestasset.txt"} {
		if !paths[want] {
			t.Fatalf("test closure missing %s: %v", want, base.TestFiles)
		}
	}
	for _, name := range []string{"main_test.go", "x_test.go", "testasset.txt", "xtestasset.txt"} {
		alt := copyTree(t, dir)
		raw, err := os.ReadFile(filepath.Join(alt, name))
		if err != nil {
			t.Fatal(err)
		}
		mutate(t, alt, name, string(raw)+"\n// moved\n")
		got := digestMust(t, alt, "")
		if got.TestDigest == base.TestDigest {
			t.Fatalf("%s mutation left the test digest unchanged", name)
		}
		if got.BuildDigest != base.BuildDigest {
			t.Fatalf("%s mutation moved the BUILD digest (closures not independent)", name)
		}
	}
}

// TestDigestCgoToolchain pins the conditional C binding: pure-Go
// closures record cgo-unused without a compiler probe; cgo closures
// bind the compiler identity.
func TestDigestCgoToolchain(t *testing.T) {
	pure := digestMust(t, closureFixture(t, map[string]string{"main.go": closureMain}), "")
	if pure.Config.CgoToolchain != "cgo-unused" {
		t.Fatalf("pure-Go toolchain = %q", pure.Config.CgoToolchain)
	}
	requireCC(t)
	cgo := digestMust(t, closureFixture(t, cgoAddon(richFixture())), "")
	if cgo.Config.CgoToolchain == "" || cgo.Config.CgoToolchain == "cgo-unused" {
		t.Fatalf("cgo closure toolchain = %q", cgo.Config.CgoToolchain)
	}
	if !strings.Contains(cgo.Config.CgoToolchain, "version=") {
		t.Fatalf("cgo toolchain lacks version: %q", cgo.Config.CgoToolchain)
	}
}

// TestDigestRejects pins fail-closed configurations: outside replaces
// (absolute + escaping relative), workspace mode, and explicit
// module/overlay files. Inside-workspace replaces stay admittable.
func TestDigestRejects(t *testing.T) {
	t.Run("absolute-replace-outside", func(t *testing.T) {
		dir := closureFixture(t, map[string]string{
			"main.go": closureMain,
			"go.mod":  "module fixture.local/closure\n\ngo 1.24\n\nreplace example.com/dep => /tmp/outside\n",
		})
		if _, err := Digest(dir, ""); err == nil || !strings.Contains(err.Error(), "outside the workspace") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("relative-replace-escapes", func(t *testing.T) {
		dir := closureFixture(t, map[string]string{
			"main.go": closureMain,
			"go.mod":  "module fixture.local/closure\n\ngo 1.24\n\nreplace example.com/dep => ../outside\n",
		})
		if _, err := Digest(dir, ""); err == nil || !strings.Contains(err.Error(), "outside the workspace") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("inside-replace-admits", func(t *testing.T) {
		dir := closureFixture(t, map[string]string{
			"main.go":    closureMain,
			"sub/go.mod": "module example.com/dep\n\ngo 1.24\n",
			"sub/dep.go": "package dep\n",
			"go.mod":     "module fixture.local/closure\n\ngo 1.24\n\nreplace example.com/dep => ./sub\n",
		})
		if _, err := Digest(dir, ""); err != nil {
			t.Fatalf("inside replace refused: %v", err)
		}
	})
	t.Run("go-work", func(t *testing.T) {
		dir := closureFixture(t, map[string]string{
			"main.go": closureMain,
			"go.work": "go 1.24\n\nuse .\n",
		})
		if _, err := Digest(dir, ""); err == nil || !strings.Contains(err.Error(), "go.work") {
			t.Fatalf("err = %v", err)
		}
	})
	for _, flags := range []string{"-modfile=/tmp/x.mod", "-modfile /tmp/x.mod", "-overlay=/tmp/x.json", "-overlay /tmp/x.json"} {
		t.Run("goflags-"+strings.ReplaceAll(flags, " ", "_"), func(t *testing.T) {
			t.Setenv("GOFLAGS", flags)
			dir := closureFixture(t, map[string]string{"main.go": closureMain})
			if _, err := Digest(dir, ""); err == nil || !strings.Contains(err.Error(), "not admittable") {
				t.Fatalf("err = %v", err)
			}
		})
	}
	t.Run("no-manifest", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module fixture.local/noman\n\ngo 1.24\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Digest(dir, ""); err == nil {
			t.Fatal("manifest-less workspace digested")
		}
	})
	t.Run("no-module", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "miniapp.json"), []byte(`{"id":"x","owner":"t"}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Digest(dir, ""); err == nil {
			t.Fatal("module-less workspace digested")
		}
	})
}

// TestValidationRoundTrip pins the record lifecycle: write/read,
// match on identical snapshots, distinct mismatch causes, format
// guard, and plane-side re-verification over an extracted tree.
func TestValidationRoundTrip(t *testing.T) {
	dir := closureFixture(t, richFixture())
	base := digestMust(t, dir, "")
	ws := t.TempDir()
	for _, name := range []string{"main.go", "asset.txt", "embed.go", "asm.s", "tagged.go", "main_test.go", "testasset.txt", "x_test.go", "xtestasset.txt", "go.mod", "miniapp.json"} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(ws, name), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := WriteValidation(ws, "closure", base, "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if !ValidationExists(ws) {
		t.Fatal("record not found after write")
	}
	rec, err := ReadValidation(ws)
	if err != nil {
		t.Fatal(err)
	}
	if rec.BuildDigest != base.BuildDigest || rec.TestDigest != base.TestDigest {
		t.Fatal("record digests differ from closure")
	}
	live := digestMust(t, ws, "")
	if err := rec.Matches(live); err != nil {
		t.Fatalf("identical snapshot mismatches: %v", err)
	}
	if err := rec.TestMatches(live); err != nil {
		t.Fatalf("identical test snapshot mismatches: %v", err)
	}
	mutate(t, ws, "main.go", closureMain+"\n// drift\n")
	drifted := digestMust(t, ws, "")
	if err := rec.Matches(drifted); err == nil || !strings.Contains(err.Error(), "changed since validate") {
		t.Fatalf("drift err = %v", err)
	}
	mutate(t, ws, "main.go", closureMain)
	mutate(t, ws, "main_test.go", "package main\n\n// drift\n")
	testDrifted := digestMust(t, ws, "")
	if err := rec.TestMatches(testDrifted); err == nil || !strings.Contains(err.Error(), "test sources changed") {
		t.Fatalf("test drift err = %v", err)
	}
	if err := rec.Matches(testDrifted); err != nil {
		t.Fatalf("test-only drift trips build match: %v", err)
	}
	// Format guard: tampered format refuses.
	raw, _ := os.ReadFile(filepath.Join(ws, ".studio", "validation.json"))
	if err := os.WriteFile(filepath.Join(ws, ".studio", "validation.json"), []byte(`{"format":"bogus"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadValidation(ws); err == nil || !strings.Contains(err.Error(), "format") {
		t.Fatalf("format err = %v", err)
	}
	if err := os.WriteFile(filepath.Join(ws, ".studio", "validation.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	// Missing record refuses with the validate-first pointer.
	if _, err := ReadValidation(t.TempDir()); err == nil || !strings.Contains(err.Error(), "run validate first") {
		t.Fatalf("missing err = %v", err)
	}
	// Plane-side: an extracted identical tree verifies; a tampered
	// one refuses.
	mutate(t, ws, "main_test.go", "package main\n\nimport _ \"embed\"\n\n//go:embed testasset.txt\nvar testAsset string\n\nfunc helper() {}\n")
	extracted := copyTree(t, ws)
	rec2, err := ReadValidation(ws)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyExtracted(extracted, rec2); err != nil {
		t.Fatalf("extracted verify: %v", err)
	}
	mutate(t, extracted, "asset.txt", "tampered\n")
	if err := VerifyExtracted(extracted, rec2); err == nil {
		t.Fatal("tampered extraction verified")
	}
}

// TestHasGoFilesErrPropagatesWalkError pins N3: an unreadable directory
// must surface as an error, never as "no Go files" (which would silently
// skip an execution plane). HasGoFiles stays the lossy compatibility form.
func TestHasGoFilesErrPropagatesWalkError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions; the walk error is not reproducible")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ok.go"), []byte("package ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(dir, "locked")
	if err := os.Mkdir(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	if ok, err := HasGoFilesErr(dir); err == nil {
		t.Fatalf("HasGoFilesErr = %v, nil; want a propagated walk error", ok)
	}
	// The clean subtree still reports honestly.
	if ok, err := HasGoFilesErr(t.TempDir()); err != nil || ok {
		t.Fatalf("empty dir = %v, %v; want false, nil", ok, err)
	}
}
