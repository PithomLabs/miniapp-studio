package admit

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCoverageDeterminismProbe is the exact H2 probe-3 regression:
// a nested Class-D file with time.Now() under files ["*.go"] must
// fail loudly. Narrow globs yield exactly the coverage finding (the
// file is unscanned — so NO determinism finding either: silence
// becomes a finding, not a scan).
func TestCoverageDeterminismProbe(t *testing.T) {
	fs := checkFixture(t, "fail-coverage-determinism")
	if len(fs) != 1 || fs[0].Rule != "coverage/uncovered" {
		t.Fatalf("findings: %v", fs)
	}
	if fs[0].File != filepath.Join("sub", "flow.go") {
		t.Fatalf("wrong file: %v", fs[0])
	}
}

// TestCoverageTransportProbe pins the coverage rule over the
// transport check's domain: an unmatched dialing helper fails via
// coverage (no transport finding — unscanned, not clean).
func TestCoverageTransportProbe(t *testing.T) {
	fs := checkFixture(t, "fail-coverage-transport")
	if len(fs) != 1 || fs[0].Rule != "coverage/uncovered" {
		t.Fatalf("findings: %v", fs)
	}
	if fs[0].File != filepath.Join("sub", "dial.go") {
		t.Fatalf("wrong file: %v", fs[0])
	}
}

// TestCoverageKernelProbe pins the coverage rule over the kernel
// seal's domain: an unmatched raw-stores construction fails via
// coverage (no seal finding — unscanned, not clean).
func TestCoverageKernelProbe(t *testing.T) {
	// The fixture's Kernel module is the real local checkout, so pin this
	// repository as the framework root: composition is genuine and the only
	// expected finding stays the coverage one.
	fs, err := checkFixtureEx(t, "fail-coverage-kernel", CheckOptions{FrameworkRoot: ".."})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 1 || fs[0].Rule != "coverage/uncovered" {
		t.Fatalf("findings: %v", fs)
	}
	if fs[0].File != filepath.Join("sub", "raw.go") {
		t.Fatalf("wrong file: %v", fs[0])
	}
}

// TestCoverageWideFlip proves each fixture's violation is live (not
// a vacuous shape): widening the manifest to **/*.go moves the
// verdict from coverage/uncovered to the check's own domain finding,
// with coverage silent (everything matched).
func TestCoverageWideFlip(t *testing.T) {
	for _, tc := range []struct {
		name     string
		manifest string
		wantRule string // prefix of the expected domain finding
		wantFile string
	}{
		{"determinism", `{"id":"x","owner":"t","workflows":[{"id":"run","class":"D","substrate":"pgnative","database":"neon","role":"2b","target":"machine","files":["**/*.go"],"crash_tests":["crash_test.go"]}]}`,
			"determinism", "flow.go"},
		{"transport", `{"id":"x","owner":"t","workflows":[{"id":"tick","class":"B","substrate":"river","database":"neon","role":"2b","target":"machine","files":["**/*.go"]}]}`,
			"transport/", "dial.go"},
		{"kernel", `{"id":"x","owner":"t","workflows":[{"id":"tick","class":"B","substrate":"river","database":"neon","role":"2b","target":"machine","files":["**/*.go"]}],"allow_modules":["github.com/PithomLabs/miniapp-studio/kernel","github.com/jackc","golang.org/x"]}`,
			"seal/", "raw.go"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join("testdata", "fail-coverage-"+tc.name)
			fs, err := Check([]byte(tc.manifest), dir)
			if err != nil {
				t.Fatalf("check error: %v", err)
			}
			if len(fs) == 0 {
				t.Fatalf("widened globs admitted the violation silently")
			}
			sawDomain := false
			for _, f := range fs {
				if strings.HasPrefix(f.Rule, "coverage/") {
					t.Fatalf("coverage fired on matched files: %v", fs)
				}
				if strings.HasPrefix(f.Rule, tc.wantRule) && strings.HasSuffix(f.File, tc.wantFile) {
					sawDomain = true
				}
			}
			if !sawDomain {
				t.Fatalf("no %s finding on %s: %v", tc.wantRule, tc.wantFile, fs)
			}
		})
	}
}

// TestCoverageEmptyFilesProbe pins N1: a workflow with an empty Files
// list must not pass vacuously — the compiled handler flags as
// uncovered (and no glob-scoped check sees it, so no domain finding
// either: one finding total, loud refusal).
func TestCoverageEmptyFilesProbe(t *testing.T) {
	fs := checkFixture(t, "fail-coverage-empty-files")
	if len(fs) != 1 || fs[0].Rule != "coverage/uncovered" {
		t.Fatalf("findings: %v", fs)
	}
	if fs[0].File != "handler.go" {
		t.Fatalf("wrong file: %v", fs[0])
	}
}

// TestCoverageNoWorkflowsProbe pins N1's second shape: zero workflows
// with applicable compiled files present must not pass vacuously.
func TestCoverageNoWorkflowsProbe(t *testing.T) {
	fs := checkFixture(t, "fail-coverage-no-workflows")
	if len(fs) != 1 || fs[0].Rule != "coverage/uncovered" {
		t.Fatalf("findings: %v", fs)
	}
	if fs[0].File != "handler.go" {
		t.Fatalf("wrong file: %v", fs[0])
	}
}

// TestCoverageMulticlassPass pins the union design's key property:
// a file matched by ANY workflow's globs belongs to a declared
// workflow (per-check class scoping applies within) — multi-class
// workspaces with complete globs stay clean, no false positives.
func TestCoverageMulticlassPass(t *testing.T) {
	fs, err := checkFixtureEx(t, "pass-coverage-multiclass", CheckOptions{
		FrameworkRoot: filepath.Join("testdata", "pass-coverage-multiclass", ".stubs"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 0 {
		t.Fatalf("findings: %v", fs)
	}
}

// TestCoverageFindingsPure pins the set-difference exhaustively
// without a toolchain: matched files pass, unmatched fail, union
// across workflows, empty inputs stay silent.
func TestCoverageFindingsPure(t *testing.T) {
	files := []string{"main.go", "sub/flow.go", "flow/wf.go"}
	for _, tc := range []struct {
		name    string
		globs   []string
		uncover []string
	}{
		{"all-covered", []string{"**/*.go"}, nil},
		{"top-only", []string{"*.go"}, []string{"sub/flow.go", "flow/wf.go"}},
		{"union", []string{"*.go", "flow/*.go"}, []string{"sub/flow.go"}},
		{"exact", []string{"main.go", "sub/flow.go", "flow/wf.go"}, nil},
		{"empty-globs", nil, []string{"main.go", "sub/flow.go", "flow/wf.go"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := coverageFindings(files, tc.globs)
			if len(fs) != len(tc.uncover) {
				t.Fatalf("findings: %v", fs)
			}
			for i, f := range fs {
				if f.Rule != "coverage/uncovered" || f.File != tc.uncover[i] {
					t.Fatalf("finding %d: %v", i, f)
				}
			}
		})
	}
	if fs := coverageFindings(nil, []string{"*.go"}); len(fs) != 0 {
		t.Fatalf("empty file set flagged: %v", fs)
	}
}

// TestCoverageUnverifiable pins the fail-closed enumeration branch:
// when the closure cannot be listed, admission carries a
// coverage/unverifiable finding instead of silently skipping
// coverage. The list seam fails deterministically (no fake go,
// no ordering hacks); production wiring stays listClosure.
func TestCoverageUnverifiable(t *testing.T) {
	old := listPackagesForCoverage
	listPackagesForCoverage = func(abs, tags, goflags string) ([]listPackage, error) {
		return nil, errors.New("toolchains down (drill)")
	}
	t.Cleanup(func() { listPackagesForCoverage = old })
	raw, err := os.ReadFile(filepath.Join("testdata", "pass-basic", "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := Check(raw, filepath.Join("testdata", "pass-basic"))
	if err != nil {
		t.Fatalf("check error: %v", err)
	}
	if len(fs) != 1 || fs[0].Rule != "coverage/unverifiable" {
		t.Fatalf("findings: %v", fs)
	}
}

// TestCoverageBuildFilesNoMod pins the module gate: without a
// readable go.mod the file set is unknowable (an error, which
// checkCoverage renders as coverage/unverifiable).
func TestCoverageBuildFilesNoMod(t *testing.T) {
	if _, err := coverageBuildFiles(t.TempDir(), ""); err == nil {
		t.Fatal("mod-less dir enumerated")
	}
}

// TestCoverageEffectiveGoflags pins N2: when a Go environment file
// supplies build-affecting GOFLAGS, digest and coverage enumerate
// the SAME applicable closure. The tag-gated file is nested with
// top-level globs precisely so textual matching cannot decide the
// case: with the tag active the file is compiled and must flag as
// uncovered; without it the file is not compiled and the verdict is
// clean. GOENV always points at a temp file (never `go env -w`,
// never the operator's real env file); ambient GOFLAGS is unset for
// hermeticity (admit tests run sequentially).
func TestCoverageEffectiveGoflags(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	oldFlags, hadFlags := os.LookupEnv("GOFLAGS")
	if err := os.Unsetenv("GOFLAGS"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if hadFlags {
			os.Setenv("GOFLAGS", oldFlags)
		}
	})
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("miniapp.json", `{"id":"g","owner":"t","workflows":[{"id":"run","class":"A","substrate":"go","database":"neon","role":"2b","target":"machine","files":["*.go"]}]}`)
	write("go.mod", "module fixture.local/goflags\n\ngo 1.24\n")
	write("main.go", "package main\n\nfunc main() {}\n")
	write("sub/feat.go", "//go:build feat\n\npackage sub\n\nimport \"time\"\n\nfunc F() { _ = time.Now() }\n")
	raw, err := os.ReadFile(filepath.Join(dir, "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	bound := func() bool {
		t.Helper()
		c, err := Digest(dir, "")
		if err != nil {
			t.Fatalf("digest: %v", err)
		}
		for _, f := range c.Files {
			if f.Path == "sub/feat.go" {
				return true
			}
		}
		return false
	}
	installGoenv := func(content string) {
		t.Helper()
		envFile := filepath.Join(t.TempDir(), "goenv")
		if err := os.WriteFile(envFile, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("GOENV", envFile)
	}

	// Tag active via env file: bound AND uncovered (agreement).
	installGoenv("GOFLAGS=-tags=feat\n")
	if !bound() {
		t.Fatal("digest does not bind sub/feat.go under -tags=feat")
	}
	fs, err := Check(raw, dir)
	if err != nil {
		t.Fatalf("check error: %v", err)
	}
	if len(fs) != 1 || fs[0].Rule != "coverage/uncovered" || fs[0].File != filepath.Join("sub", "feat.go") {
		t.Fatalf("tagged findings: %v", fs)
	}

	// Tag absent: not compiled, verdict clean (agreement).
	installGoenv("")
	if bound() {
		t.Fatal("digest binds sub/feat.go without the tag")
	}
	if fs, err := Check(raw, dir); err != nil || len(fs) != 0 {
		t.Fatalf("untagged: %v %v", fs, err)
	}
}
