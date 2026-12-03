package admit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// validEvidence builds qualifying crash evidence for a fixture dir:
// live digests + config, canonical command + files, passing verdict.
// Callers corrupt one axis per failure mode.
func validEvidence(t *testing.T, dir, grade string) *CrashEvidence {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	m, err := DecodeManifest(raw)
	if err != nil {
		t.Fatal(err)
	}
	live, err := Digest(dir, "")
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	argv, files, err := CanonicalCrashCommand(dir, m)
	if err != nil {
		t.Fatalf("canonical: %v", err)
	}
	ev := &CrashEvidence{
		BuildDigest: live.BuildDigest, TestDigest: live.TestDigest,
		Toolchain: live.Config.Toolchain, Goflags: live.Config.GOFLAGS,
		Tags: live.Config.Tags, Command: argv,
		Grade: grade, Verdict: "passed", Files: files,
	}
	for _, w := range m.Workflows {
		if w.Class == "D" {
			ev.Checks = append(ev.Checks, CrashCheck{Workflow: w.ID, Class: "D", Status: "pass"})
		}
	}
	return ev
}

func checkExFixture(t *testing.T, name string, o CheckOptions) []Finding {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name, "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	findings, err := CheckEx(raw, filepath.Join("testdata", name), o)
	if err != nil {
		t.Fatalf("%s: check error: %v", name, err)
	}
	return findings
}

func onlyRule(t *testing.T, fs []Finding, rule string) {
	t.Helper()
	if len(fs) != 1 || fs[0].Rule != rule {
		t.Fatalf("findings: %v, want exactly [%s]", fs, rule)
	}
}

// TestManifestTrailingData pins strict decoding: trailing JSON after
// the document refuses (a second manifest smuggled in the same read).
func TestManifestTrailingData(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "pass-basic", "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Check(append(raw, []byte(`{"id":"smuggled","owner":"x"}`)...), "testdata/pass-basic"); err == nil ||
		!strings.Contains(err.Error(), "trailing data") {
		t.Fatalf("err = %v", err)
	}
	// Trailing whitespace is fine (not data).
	if _, err := Check(append(raw, '\n'), "testdata/pass-basic"); err != nil {
		t.Fatalf("whitespace refused: %v", err)
	}
	if _, err := Summarize(append(raw, []byte(`{}`)...), nil, "testdata/pass-basic"); err == nil ||
		!strings.Contains(err.Error(), "trailing data") {
		t.Fatalf("summary err = %v", err)
	}
}

// TestManifestIdentity pins the cross-check: self-declared id/owner
// must match the app under review (review renders them as
// attribution, so they are never trusted).
func TestManifestIdentity(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "pass-basic", "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := CheckEx(raw, "testdata/pass-basic", CheckOptions{AppID: "pass-basic", Owner: "t"})
	if err != nil || len(fs) != 0 {
		t.Fatalf("findings: %v err: %v", fs, err)
	}
	fs, err = CheckEx(raw, "testdata/pass-basic", CheckOptions{AppID: "other", Owner: "t"})
	if err != nil {
		t.Fatal(err)
	}
	onlyRule(t, fs, "manifest/identity")
	fs, err = CheckEx(raw, "testdata/pass-basic", CheckOptions{AppID: "pass-basic", Owner: "mallory"})
	if err != nil {
		t.Fatal(err)
	}
	onlyRule(t, fs, "manifest/identity")
}

// TestReadManifestFile pins read-error classes: absent means absent;
// anything else fails closed (never mistaken for absent).
func TestReadManifestFile(t *testing.T) {
	dir := t.TempDir()
	if _, present, err := ReadManifestFile(dir); err != nil || present {
		t.Fatalf("absent = %v, %v", present, err)
	}
	// A manifest path that cannot be read as a file (directory in
	// the way) is an error, not absence — root-proof (no chmod).
	if err := os.Mkdir(filepath.Join(dir, "miniapp.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ReadManifestFile(dir); err == nil {
		t.Fatal("unreadable manifest treated as absent")
	}
}

// TestCrashProofMatrix pins every M14 failure mode with one crafted
// report each, plus the green paths: valid local-dev passes dev
// iteration (grade unenforced); valid security-grade passes the H1
// gate (enforced); local-dev fails the enforced gate.
func TestCrashProofMatrix(t *testing.T) {
	dir := filepath.Join("testdata", "pass-crashproof")
	base := func() CheckOptions {
		return CheckOptions{AppID: "pass-crashproof", Owner: "t", RequireCrash: true}
	}
	run := func(t *testing.T, o CheckOptions) []Finding {
		raw, err := os.ReadFile(filepath.Join(dir, "miniapp.json"))
		if err != nil {
			t.Fatal(err)
		}
		fs, err := CheckEx(raw, dir, o)
		if err != nil {
			t.Fatalf("check error: %v", err)
		}
		return fs
	}
	t.Run("missing", func(t *testing.T) {
		o := base()
		onlyRule(t, run(t, o), "crash-evidence/missing")
	})
	t.Run("stale-build", func(t *testing.T) {
		o := base()
		o.Crash = validEvidence(t, dir, GradeLocalDev)
		o.Crash.BuildDigest = strings.Repeat("0", 64)
		onlyRule(t, run(t, o), "crash-evidence/stale")
	})
	t.Run("stale-test", func(t *testing.T) {
		o := base()
		o.Crash = validEvidence(t, dir, GradeLocalDev)
		o.Crash.TestDigest = strings.Repeat("0", 64)
		onlyRule(t, run(t, o), "crash-evidence/stale")
	})
	t.Run("forged-config", func(t *testing.T) {
		o := base()
		o.Crash = validEvidence(t, dir, GradeLocalDev)
		o.Crash.Toolchain = "go version go9.9.9 test"
		onlyRule(t, run(t, o), "crash-evidence/forged")
	})
	t.Run("forged-files", func(t *testing.T) {
		o := base()
		o.Crash = validEvidence(t, dir, GradeLocalDev)
		o.Crash.Files = []string{"something-else_test.go"}
		onlyRule(t, run(t, o), "crash-evidence/forged")
	})
	t.Run("forged-grade", func(t *testing.T) {
		o := base()
		o.Crash = validEvidence(t, dir, "trust-me")
		onlyRule(t, run(t, o), "crash-evidence/forged")
	})
	t.Run("incomplete", func(t *testing.T) {
		o := base()
		o.Crash = validEvidence(t, dir, GradeLocalDev)
		o.Crash.Checks = nil
		onlyRule(t, run(t, o), "crash-evidence/incomplete")
	})
	t.Run("command-mismatch", func(t *testing.T) {
		o := base()
		o.Crash = validEvidence(t, dir, GradeLocalDev)
		o.Crash.Command = []string{"go", "test", "-count=1", "-run", "OnlyOne", "."}
		onlyRule(t, run(t, o), "crash-evidence/command-mismatch")
	})
	t.Run("failed-verdict", func(t *testing.T) {
		o := base()
		o.Crash = validEvidence(t, dir, GradeLocalDev)
		o.Crash.Verdict = "failed"
		onlyRule(t, run(t, o), "crash-evidence/failed")
	})
	t.Run("workspace-untrusted", func(t *testing.T) {
		o := base()
		o.Crash = validEvidence(t, dir, GradeSecurity)
		o.Crash.FromWorkspace = true
		onlyRule(t, run(t, o), "crash-evidence/untrusted")
	})
	t.Run("dev-iteration-green", func(t *testing.T) {
		o := base()
		o.Crash = validEvidence(t, dir, GradeLocalDev)
		if fs := run(t, o); len(fs) != 0 {
			t.Fatalf("local-dev dev iteration refused: %v", fs)
		}
	})
	t.Run("gate-grade-refused", func(t *testing.T) {
		o := base()
		o.EnforceGrade = true
		o.Crash = validEvidence(t, dir, GradeLocalDev)
		onlyRule(t, run(t, o), "crash-evidence/grade")
	})
	t.Run("gate-security-green", func(t *testing.T) {
		o := base()
		o.EnforceGrade = true
		o.Crash = validEvidence(t, dir, GradeSecurity)
		if fs := run(t, o); len(fs) != 0 {
			t.Fatalf("security-grade gate refused: %v", fs)
		}
	})
}

// TestCrashNonTest pins the glob-shape rule: crash globs sweeping
// non-test sources are a manifest bug.
func TestCrashNonTest(t *testing.T) {
	dir := filepath.Join("testdata", "fail-crash-nontest")
	raw, err := os.ReadFile(filepath.Join(dir, "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	o := CheckOptions{AppID: "fail-crash-nontest", Owner: "t", RequireCrash: true,
		Crash: validEvidence(t, dir, GradeLocalDev)}
	fs, err := CheckEx(raw, dir, o)
	if err != nil {
		t.Fatalf("check error: %v", err)
	}
	onlyRule(t, fs, "crash-tests/non-test")
}

// TestCanonicalCrashCommand pins the shared derivation: sorted unique
// dirs under go test -count=1, plus the covered file set.
func TestCanonicalCrashCommand(t *testing.T) {
	dir := filepath.Join("testdata", "pass-crashproof")
	raw, err := os.ReadFile(filepath.Join(dir, "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	m, err := DecodeManifest(raw)
	if err != nil {
		t.Fatal(err)
	}
	argv, files, err := CanonicalCrashCommand(dir, m)
	if err != nil {
		t.Fatal(err)
	}
	if len(argv) != 4 || argv[0] != "go" || argv[1] != "test" || argv[2] != "-count=1" || argv[3] != "." {
		t.Fatalf("argv = %v", argv)
	}
	if len(files) != 1 || files[0] != "crash_test.go" {
		t.Fatalf("files = %v", files)
	}
}
