package testrun

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/admit"
)

// crashWorkspace builds a temp Go workspace with a Class D crash
// suite (passing or failing per crashBody).
func crashWorkspace(t *testing.T, crashBody string) string {
	t.Helper()
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("CGO_ENABLED", "1")
	dir := t.TempDir()
	files := map[string]string{
		"miniapp.json": `{"id":"crashapp","owner":"t","workflows":[{"id":"flow","class":"D","substrate":"pgnative","database":"neon","files":["flow.go"],"crash_tests":["crash_test.go"]}],"allow_modules":["github.com/PithomLabs/miniapp-studio/t1"]}`,
		"go.mod":       "module fixture.local/crashapp\n\ngo 1.24\n\nrequire github.com/PithomLabs/miniapp-studio/t1 v0.0.0\n\nreplace github.com/PithomLabs/miniapp-studio/t1 => ./stubs/t1\n",
		// Durable marker import (blank): the D+pgnative declaration
		// requires a studio-durable edge in a workflow file.
		"flow.go": "package main\n\nimport _ \"github.com/PithomLabs/miniapp-studio/t1/durable\"\n\nfunc Stable(x int) int { return x * 2 }\n",
		"crash_test.go": "package main\n\nimport \"testing\"\n\nfunc TestCrashRestart(t *testing.T) {\n" +
			crashBody + "\n}\n",
		"stubs/t1/go.mod":         "module github.com/PithomLabs/miniapp-studio/t1\n\ngo 1.24\n",
		"stubs/t1/durable/doc.go": "package durable\n",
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

// TestRunCrashTestsGreen pins the runner's evidence: canonical
// command, live digests + config, covered files, passing verdict,
// and local-dev grade (v0 has no trusted runner).
func TestRunCrashTestsGreen(t *testing.T) {
	dir := crashWorkspace(t, "\tif Stable(21) != 42 {\n\t\tt.Fatal(\"unstable\")\n\t}")
	rep, err := RunCrashTests(dir)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if rep.Verdict() != "passed" {
		t.Fatalf("verdict = %q", rep.Verdict())
	}
	if rep.Grade != admit.GradeLocalDev {
		t.Fatalf("grade = %q", rep.Grade)
	}
	if rep.BuildDigest == "" || rep.TestDigest == "" || rep.Toolchain == "" {
		t.Fatalf("provenance missing: %+v", rep)
	}
	if len(rep.TestCommand) != 4 || rep.TestCommand[0] != "go" || rep.TestCommand[1] != "test" || rep.TestCommand[2] != "-count=1" {
		t.Fatalf("command = %v", rep.TestCommand)
	}
	if len(rep.CrashFiles) != 1 || rep.CrashFiles[0] != "crash_test.go" {
		t.Fatalf("files = %v", rep.CrashFiles)
	}
	if len(rep.Checks) != 1 || rep.Checks[0].Workflow != "flow" || rep.Checks[0].Class != "D" ||
		rep.Checks[0].Status != StatusPass || rep.Checks[0].Level != LevelCrash {
		t.Fatalf("checks = %+v", rep.Checks)
	}
	// The evidence verifies through the real gate (dev iteration).
	raw, _ := os.ReadFile(filepath.Join(dir, "miniapp.json"))
	ev := CrashEvidenceForTest(rep)
	fs, err := admit.CheckEx(raw, dir, admit.CheckOptions{
		AppID: "crashapp", Owner: "t", Crash: ev, RequireCrash: true,
	})
	if err != nil || len(fs) != 0 {
		t.Fatalf("gate: %v %v", fs, err)
	}
}

// CrashEvidenceForTest adapts a Report exactly like the CLI does
// (shared projection — the test proves what the CLI consumes).
func CrashEvidenceForTest(rep Report) *admit.CrashEvidence {
	ev := &admit.CrashEvidence{
		BuildDigest: rep.BuildDigest, TestDigest: rep.TestDigest,
		Toolchain: rep.Toolchain, Goflags: rep.Goflags, Tags: rep.Tags,
		Command: rep.TestCommand, Grade: rep.Grade, Verdict: rep.Verdict(),
		Files: rep.CrashFiles,
	}
	for _, c := range rep.Checks {
		ev.Checks = append(ev.Checks, admit.CrashCheck{
			Workflow: c.Workflow, Class: c.Class, Status: string(c.Status),
		})
	}
	return ev
}

// TestRunCrashTestsFailing pins honest failure: a red suite is a Go
// nil error with verdict failed (the gate refuses it, the runner
// reports it).
func TestRunCrashTestsFailing(t *testing.T) {
	dir := crashWorkspace(t, "\tt.Fatal(\"boom\")")
	rep, err := RunCrashTests(dir)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if rep.Verdict() != "failed" {
		t.Fatalf("verdict = %q", rep.Verdict())
	}
	if rep.Grade != admit.GradeLocalDev || rep.BuildDigest == "" {
		t.Fatalf("provenance missing: %+v", rep)
	}
}

// TestRunCrashTestsNone pins the no-scope error: workspaces without
// declared crash tests cannot produce crash evidence.
func TestRunCrashTestsNone(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"miniapp.json": `{"id":"x","owner":"t","workflows":[{"id":"run","class":"A","files":["*.go"]}]}`,
		"go.mod":       "module fixture.local/nocrasch\n\ngo 1.24\n",
		"main.go":      "package main\n\nfunc main() {}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := RunCrashTests(dir); err == nil || !strings.Contains(err.Error(), "no Class D crash_tests") {
		t.Fatalf("err = %v", err)
	}
}

// TestCrashEvidenceStore pins the storage boundary: 0600 report
// OUTSIDE the workspace, byte-identical round-trip, jailed app IDs,
// honest missing/corrupt reads.
func TestCrashEvidenceStore(t *testing.T) {
	root := t.TempDir()
	ws := filepath.Join(root, "crashapp")
	if err := os.Mkdir(ws, 0o755); err != nil {
		t.Fatal(err)
	}
	rep := Report{AppID: "crashapp", At: "2026-01-01T00:00:00Z",
		Checks: []Check{{Name: "crash flow", Level: LevelCrash, Status: StatusPass, Workflow: "flow", Class: "D"}},
		Grade:  admit.GradeLocalDev}
	if err := WriteCrashReport(root, "crashapp", rep); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".studio-evidence", "crashapp", "crash-report.json")
	st, err := os.Stat(path)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("report = %v, mode = %v", err, st)
	}
	if rel, _ := filepath.Rel(ws, path); rel == "." || !strings.HasPrefix(rel, "..") {
		t.Fatalf("evidence inside the workspace: %s", path)
	}
	got, err := ReadCrashReport(root, "crashapp")
	if err != nil {
		t.Fatal(err)
	}
	if got.Verdict() != "passed" || got.Grade != admit.GradeLocalDev || len(got.Checks) != 1 {
		t.Fatalf("round trip = %+v", got)
	}
	if _, err := ReadCrashReport(root, "ghost"); !os.IsNotExist(err) {
		t.Fatalf("missing err = %v", err)
	}
	if err := os.WriteFile(path, []byte("{nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadCrashReport(root, "crashapp"); err == nil || !strings.Contains(err.Error(), "decode") {
		t.Fatalf("corrupt err = %v", err)
	}
	for _, bad := range []string{"", ".", "..", "a/b", "a\\b", "../x"} {
		if err := WriteCrashReport(root, bad, rep); err == nil {
			t.Fatalf("unsafe app id %q accepted", bad)
		}
		if _, err := ReadCrashReport(root, bad); err == nil {
			t.Fatalf("unsafe app id %q read", bad)
		}
	}
}
