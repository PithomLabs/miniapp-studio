package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppTestSuite(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	var buf bytes.Buffer
	err := runAppTo([]string{"test", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
	var env AppEnvelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	// All executed checks pass; read-only + live-effect gap honestly.
	if env.State != "tested" || env.Test != "inconclusive" || env.NextAction != NextRequestReview {
		t.Fatalf("envelope = %+v", env)
	}
	if _, err := os.Stat(filepath.Join(root, "invoice-review", ".studio", "test-report.json")); err != nil {
		t.Fatalf("report not persisted: %v", err)
	}
}

func TestAppTestText(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	var buf bytes.Buffer
	err := runAppTo([]string{"test", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v\n%s", err, buf.String())
	}
	for _, want := range []string{"Test results for invoice-review", "[fixture]", "[dry-run]",
		"Not covered by this run:", "sample data", "G-01"} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("report missing %q:\n%s", want, buf.String())
		}
	}
}

func TestAppTestSingle(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	var buf bytes.Buffer
	err := runAppTo([]string{"test", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root, "--fixture", "one-pending-invoice", "--workflow", "prepare_review",
		"--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
	var env AppEnvelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	// Single scoped pair: fully asserted, gaps disclosed.
	if env.Test != "passed_with_gaps" {
		t.Fatalf("envelope = %+v", env)
	}
}

func TestAppTestGuards(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	// Split flags.
	var buf bytes.Buffer
	err := runAppTo([]string{"test", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root, "--fixture", "one-pending-invoice"}, &buf)
	if exitCodeOf(err) != AppExitUsage {
		t.Fatalf("split flags exit = %v", err)
	}
	// Unknown names.
	var buf2 bytes.Buffer
	err = runAppTo([]string{"test", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root, "--fixture", "nope", "--workflow", "prepare_review"}, &buf2)
	if exitCodeOf(err) != AppExitUsage {
		t.Fatalf("unknown fixture exit = %v", err)
	}
}

func TestReviewFlagsCorruptReport(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	studio := filepath.Join(root, "invoice-review", ".studio")
	if err := os.MkdirAll(studio, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(studio, "test-report.json"), []byte("{corrupt"), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := runAppTo([]string{"review", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf); exitCodeOf(err) != AppExitOK {
		t.Fatalf("review exit = %v", err)
	}
	var env AppEnvelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Test != "unreadable report" {
		t.Fatalf("test = %q, want unreadable report", env.Test)
	}
}

func TestReviewReflectsTestStatus(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	review := func() AppEnvelope {
		var buf bytes.Buffer
		if err := runAppTo([]string{"review", "--app-id", "invoice-review", "--owner", "acme-workspace",
			"--dir", root, "--format", "json"}, &buf); exitCodeOf(err) != AppExitOK {
			t.Fatalf("review exit = %v", err)
		}
		var env AppEnvelope
		if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
			t.Fatal(err)
		}
		return env
	}
	if env := review(); env.Test != "not_run" {
		t.Fatalf("before test: %q", env.Test)
	}
	var tbuf bytes.Buffer
	if err := runAppTo([]string{"test", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root}, &tbuf); exitCodeOf(err) != AppExitOK {
		t.Fatalf("test exit = %v", err)
	}
	if env := review(); env.Test != "inconclusive" {
		t.Fatalf("after test: %q", env.Test)
	}
	// Mutate the spec (still valid): the report goes stale.
	specPath := filepath.Join(root, "invoice-review", "miniappspec.json")
	raw, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["app"].(map[string]any)["description"] = "edited"
	out, _ := json.Marshal(doc)
	if err := os.WriteFile(specPath, out, 0o600); err != nil {
		t.Fatal(err)
	}
	if env := review(); env.Test != "stale report" {
		t.Fatalf("after edit: %q", env.Test)
	}
}

// TestAppTestCrashIntegration pins the M14 writer: a Class D
// workspace's `test` run executes the crash suite and persists
// local-dev evidence OUTSIDE the workspace; the envelope folds the
// crash verdict in.
func TestAppTestCrashIntegration(t *testing.T) {
	root := dWorkspace(t, "m14test", "\tif Stable(21) != 42 {\n\t\tt.Fatal(\"unstable\")\n\t}")
	var buf bytes.Buffer
	err := runAppTo([]string{"test", "--app-id", "m14test", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
	var env AppEnvelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	// Fixtures are inconclusive (gaps) while crash is passed:
	// worst-wins folds to inconclusive.
	if env.Test != "inconclusive" {
		t.Fatalf("envelope Test = %q", env.Test)
	}
	evPath := filepath.Join(root, ".studio-evidence", "m14test", "crash-report.json")
	raw, err := os.ReadFile(evPath)
	if err != nil {
		t.Fatalf("evidence not persisted: %v", err)
	}
	if !strings.Contains(string(raw), `"grade": "local-dev"`) {
		t.Fatalf("evidence grade wrong: %.200s", raw)
	}
	if _, err := os.Stat(filepath.Join(root, "m14test", ".studio-evidence")); !os.IsNotExist(err) {
		t.Fatal("evidence leaked into the workspace")
	}
}

// TestAppTestCrashFailing pins honest crash failure: a red crash
// suite fails the verb with verdict failed.
func TestAppTestCrashFailing(t *testing.T) {
	root := dWorkspace(t, "m14fail", "\tt.Fatal(\"boom\")")
	var buf bytes.Buffer
	err := runAppTo([]string{"test", "--app-id", "m14fail", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitError {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
	var env AppEnvelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Test != "failed" {
		t.Fatalf("envelope Test = %q", env.Test)
	}
}
