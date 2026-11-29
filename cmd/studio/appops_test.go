package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/gateway"
)

// deployLocal runs approve + deploy-request against the local backend,
// returning the release id.
func deployLocal(t *testing.T, root, appID string) string {
	t.Helper()
	rec := approveForTest(t, root, appID, "deploy", "local", "")
	var buf bytes.Buffer
	if err := runAppTo([]string{"deploy-request", "--app-id", appID, "--owner", "acme-workspace",
		"--target", "local", "--dir", root, "--approval", rec}, &buf); exitCodeOf(err) != AppExitOK {
		t.Fatalf("deploy: %v\n%s", err, buf.String())
	}
	ws := filepath.Join(root, appID)
	link, err := os.Readlink(filepath.Join(ws, ".studio", "local-backend", "current-invoice-review"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimPrefix(link, "releases/")
}

func localBackend(t *testing.T, root, appID string) string {
	t.Helper()
	return filepath.Join(root, appID, ".studio", "local-backend")
}

func TestRunReleaseVerb(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	rel := deployLocal(t, root, "invoice-review")
	backend := localBackend(t, root, "invoice-review")
	var buf bytes.Buffer
	err := runAppTo([]string{"run-release", "--backend-dir", backend, "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--fixture", "one-pending-invoice", "--workflow", "prepare_review",
		"--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("run-release: %v\n%s", err, buf.String())
	}
	var env AppEnvelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.State != "ran" || env.RunID == "" || !strings.HasPrefix(env.Deployment, rel) {
		t.Fatalf("envelope = %+v", env)
	}
	var text bytes.Buffer
	if err := runAppTo([]string{"run-release", "--backend-dir", backend, "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--fixture", "escalation-watch", "--workflow", "escalate"}, &text); exitCodeOf(err) != AppExitOK {
		t.Fatalf("run-release text: %v\n%s", err, text.String())
	}
	if !strings.Contains(text.String(), "release: "+rel) {
		t.Fatalf("text missing identity:\n%s", text.String())
	}
}

func TestRunReleaseVerifyOnly(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	rel := deployLocal(t, root, "invoice-review")
	backend := localBackend(t, root, "invoice-review")
	var buf bytes.Buffer
	err := runAppTo([]string{"run-release", "--backend-dir", backend,
		"--app-id", "invoice-review", "--owner", "acme-workspace",
		"--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("verify-only: %v\n%s", err, buf.String())
	}
	var env AppEnvelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.State != "verified" || env.Deployment != rel {
		t.Fatalf("envelope = %+v", env)
	}
	// No run record is written by verification.
	var lb bytes.Buffer
	if err := runAppTo([]string{"runs", "--app-id", "invoice-review",
		"--dir", root, "--target", "local"}, &lb); exitCodeOf(err) != AppExitOK {
		t.Fatal(err)
	}
	if !strings.Contains(lb.String(), "no runs yet") {
		t.Fatalf("runs:\n%s", lb.String())
	}
	// Wrong tenant refused without executing.
	var buf2 bytes.Buffer
	err = runAppTo([]string{"run-release", "--backend-dir", backend,
		"--app-id", "invoice-review", "--owner", "evil-tenant"}, &buf2)
	if exitCodeOf(err) != AppExitError {
		t.Fatalf("cross-tenant verify exit = %v", err)
	}
}

func TestRunReleaseGuards(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	backend := localBackend(t, root, "invoice-review")
	// Nothing deployed.
	var buf bytes.Buffer
	err := runAppTo([]string{"run-release", "--backend-dir", backend, "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--fixture", "one-pending-invoice", "--workflow", "prepare_review"}, &buf)
	if exitCodeOf(err) != AppExitError || !strings.Contains(buf.String(), "nothing deployed") {
		t.Fatalf("exit = %v, out = %q", err, buf.String())
	}
	rel := deployLocal(t, root, "invoice-review")
	_ = rel
	// Unknown names.
	var buf2 bytes.Buffer
	err = runAppTo([]string{"run-release", "--backend-dir", backend, "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--fixture", "nope", "--workflow", "prepare_review"}, &buf2)
	if exitCodeOf(err) != AppExitError {
		t.Fatalf("unknown fixture exit = %v", err)
	}
	// Missing flags.
	var buf3 bytes.Buffer
	err = runAppTo([]string{"run-release", "--backend-dir", backend}, &buf3)
	if exitCodeOf(err) != AppExitUsage {
		t.Fatalf("missing flags exit = %v", err)
	}
}

func TestStatusLifecycle(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	status := func() StatusDoc {
		var buf bytes.Buffer
		if err := runAppTo([]string{"status", "--app-id", "invoice-review",
			"--dir", root, "--target", "local", "--format", "json"}, &buf); exitCodeOf(err) != AppExitOK {
			t.Fatalf("status: %v\n%s", err, buf.String())
		}
		var doc StatusDoc
		if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
			t.Fatal(err)
		}
		return doc
	}
	if doc := status(); doc.Lifecycle != "not deployed" || doc.Spec != "valid" || doc.Test != "not_run" {
		t.Fatalf("fresh: %+v", doc)
	}
	var tb bytes.Buffer
	if err := runAppTo([]string{"test", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root}, &tb); exitCodeOf(err) != AppExitOK {
		t.Fatal(err)
	}
	approveForTest(t, root, "invoice-review", "deploy", "local", "")
	if doc := status(); doc.Test != "inconclusive" || doc.Approvals != 1 {
		t.Fatalf("after test+approve: %+v", doc)
	}
	rel := deployLocal(t, root, "invoice-review")
	_ = rel
	if doc := status(); !strings.HasPrefix(doc.Lifecycle, "running ") || doc.Service != "running" {
		t.Fatalf("after deploy: %+v", doc)
	}
	backend := localBackend(t, root, "invoice-review")
	var rb bytes.Buffer
	if err := runAppTo([]string{"run-release", "--backend-dir", backend, "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--fixture", "one-pending-invoice", "--workflow", "prepare_review"}, &rb); exitCodeOf(err) != AppExitOK {
		t.Fatal(err)
	}
	if doc := status(); doc.Runs != 1 {
		t.Fatalf("after run: %+v", doc)
	}
	stopRec := approveForTest(t, root, "invoice-review", "stop", "local", "")
	var sb bytes.Buffer
	if err := runAppTo([]string{"stop", "--app-id", "invoice-review", "--target", "local",
		"--dir", root, "--approval", stopRec}, &sb); exitCodeOf(err) != AppExitOK {
		t.Fatalf("stop: %v\n%s", err, sb.String())
	}
	if doc := status(); !strings.HasPrefix(doc.Lifecycle, "stopped ") {
		t.Fatalf("after stop: %+v", doc)
	}
	// Text card renders the same state readably.
	var text bytes.Buffer
	if err := runAppTo([]string{"status", "--app-id", "invoice-review",
		"--dir", root, "--target", "local"}, &text); exitCodeOf(err) != AppExitOK {
		t.Fatal(err)
	}
	if !strings.Contains(text.String(), "stopped ") || !strings.Contains(text.String(), "runs: 1") {
		t.Fatalf("card:\n%s", text.String())
	}
}

func TestRunsLogs(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	deployLocal(t, root, "invoice-review")
	backend := localBackend(t, root, "invoice-review")
	var rb bytes.Buffer
	if err := runAppTo([]string{"run-release", "--backend-dir", backend, "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--fixture", "one-pending-invoice", "--workflow", "prepare_review"}, &rb); exitCodeOf(err) != AppExitOK {
		t.Fatal(err)
	}
	var lb bytes.Buffer
	if err := runAppTo([]string{"runs", "--app-id", "invoice-review",
		"--dir", root, "--target", "local"}, &lb); exitCodeOf(err) != AppExitOK {
		t.Fatalf("runs: %v\n%s", err, lb.String())
	}
	if !strings.Contains(lb.String(), "prepare_review/one-pending-invoice") {
		t.Fatalf("runs:\n%s", lb.String())
	}
	runID := strings.Fields(lb.String())[0]
	var lg bytes.Buffer
	if err := runAppTo([]string{"logs", "--app-id", "invoice-review", "--dir", root,
		"--target", "local", "--run", runID}, &lg); exitCodeOf(err) != AppExitOK {
		t.Fatalf("logs: %v\n%s", err, lg.String())
	}
	if !strings.Contains(lg.String(), "release: ") || !strings.Contains(lg.String(), "outputs: ") {
		t.Fatalf("logs:\n%s", lg.String())
	}
	var lg2 bytes.Buffer
	if err := runAppTo([]string{"logs", "--app-id", "invoice-review", "--dir", root,
		"--target", "local", "--run", "deadbeef", "--format", "json"}, &lg2); exitCodeOf(err) != AppExitError {
		t.Fatalf("unknown run exit = %v", err)
	}
}

func TestOpsVerbsRejectTraversal(t *testing.T) {
	root := t.TempDir()
	for _, verb := range []string{"status", "runs", "logs"} {
		args := []string{verb, "--app-id", "../evil", "--dir", root, "--target", "local"}
		if verb == "logs" {
			args = append(args, "--run", "abc")
		}
		var buf bytes.Buffer
		if err := runAppTo(args, &buf); exitCodeOf(err) != AppExitUsage {
			t.Fatalf("%s accepted traversal id", verb)
		}
	}
	var buf bytes.Buffer
	if err := runAppTo([]string{"deploy-request", "--app-id", "..", "--owner", "o",
		"--target", "local", "--dir", root}, &buf); exitCodeOf(err) != AppExitUsage {
		t.Fatalf("deploy-request accepted traversal id")
	}
}

func TestSpriteReadsNeedLive(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	var buf bytes.Buffer
	if err := runAppTo([]string{"status", "--app-id", "invoice-review",
		"--dir", root, "--target", "sprite"}, &buf); exitCodeOf(err) != AppExitOK {
		t.Fatalf("status exit = %v", err)
	}
	if !strings.Contains(buf.String(), "--live") {
		t.Fatalf("status:\n%s", buf.String())
	}
	var buf2 bytes.Buffer
	if err := runAppTo([]string{"runs", "--app-id", "invoice-review",
		"--dir", root, "--target", "sprite"}, &buf2); exitCodeOf(err) != AppExitError {
		t.Fatalf("runs exit = %v", err)
	}
}

func TestAppGenerateVerb(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	f := gateway.NewFakeAdapter()
	scriptWizardDone(t, f)
	swapWizardAgent(t, f)
	root := t.TempDir()
	// init first.
	var ib bytes.Buffer
	if err := runAppTo([]string{"init", "--app-id", "invoice-review", "--dir", root}, &ib); exitCodeOf(err) != AppExitOK {
		t.Fatalf("init: %v\n%s", err, ib.String())
	}
	var buf bytes.Buffer
	if err := runAppTo([]string{"generate", "--intent", "Review invoices", "--app-id", "invoice-review",
		"--owner", "acme-workspace", "--model", "openrouter/test-model", "--dir", root, "--format", "json"}, &buf); exitCodeOf(err) != AppExitOK {
		t.Fatalf("generate: %v\n%s", err, buf.String())
	}
	var env AppEnvelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.State != "generated" || env.NextAction != NextRunValidate || env.SpecDigest == "" {
		t.Fatalf("envelope = %+v", env)
	}
	// Generated spec validates.
	var vb bytes.Buffer
	if err := runAppTo([]string{"validate", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root}, &vb); exitCodeOf(err) != AppExitOK {
		t.Fatalf("validate after generate: %v\n%s", err, vb.String())
	}
	// Regeneration refuses without explicit delete.
	swapWizardAgent(t, f)
	var buf2 bytes.Buffer
	if err := runAppTo([]string{"generate", "--intent", "Again", "--app-id", "invoice-review",
		"--owner", "acme-workspace", "--model", "openrouter/test-model", "--dir", root}, &buf2); exitCodeOf(err) != AppExitError {
		t.Fatalf("regen exit = %v", err)
	}
	// Missing workspace refuses.
	var buf3 bytes.Buffer
	if err := runAppTo([]string{"generate", "--intent", "x", "--app-id", "ghost",
		"--owner", "acme-workspace", "--model", "openrouter/test-model", "--dir", root}, &buf3); exitCodeOf(err) != AppExitError {
		t.Fatalf("ghost exit = %v", err)
	}
}
