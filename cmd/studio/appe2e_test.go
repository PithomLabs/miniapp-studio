package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/deploy"
	"github.com/PithomLabs/miniapp-studio/gateway"
)

// TestGoldenPathE2E is the S8 proof: intent → generation → validation →
// testing → review → approval → deployment → execution → stop →
// rollback, through the real CLI surface on a local backend with a
// scripted builder agent. Live sprites stay owner-gated (runbook item).
func TestGoldenPathE2E(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	f := gateway.NewFakeAdapter()
	scriptWizardDone(t, f)
	swapWizardAgent(t, f)
	root := t.TempDir()
	const app, owner = "invoice-review", "acme-workspace"

	run := func(args ...string) string {
		t.Helper()
		var buf bytes.Buffer
		if err := runAppTo(args, &buf); exitCodeOf(err) != AppExitOK {
			t.Fatalf("%v: %v\n%s", args, err, buf.String())
		}
		return buf.String()
	}
	runJSON := func(args ...string) AppEnvelope {
		t.Helper()
		var buf bytes.Buffer
		full := append(args, "--format", "json")
		if err := runAppTo(full, &buf); exitCodeOf(err) != AppExitOK {
			t.Fatalf("%v: %v\n%s", args, err, buf.String())
		}
		var env AppEnvelope
		if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
			t.Fatalf("%v: not an envelope: %v\n%s", args, err, buf.String())
		}
		return env
	}

	// 1. Scaffold + generate from intent.
	run("init", "--app-id", app, "--dir", root)
	env := runJSON("generate", "--intent", "Review invoices against purchase orders and ask before recording anything.",
		"--app-id", app, "--owner", owner, "--model", "openrouter/test-model", "--dir", root)
	if env.State != "generated" {
		t.Fatalf("generate: %+v", env)
	}
	// 2. Validate + test + review.
	env = runJSON("validate", "--app-id", app, "--owner", owner, "--dir", root)
	if env.State != "valid" {
		t.Fatalf("validate: %+v", env)
	}
	env = runJSON("test", "--app-id", app, "--owner", owner, "--dir", root)
	if env.Test != "inconclusive" {
		t.Fatalf("test: %+v", env)
	}
	card := run("review", "--app-id", app, "--owner", owner, "--dir", root)
	if !strings.Contains(card, "Review invoices against purchase orders") {
		t.Fatalf("review card:\n%s", card)
	}
	// 3. Approve + deploy r1.
	rec1 := approveForTest(t, root, app, "deploy", "local", "")
	env = runJSON("deploy-request", "--app-id", app, "--owner", owner,
		"--target", "local", "--dir", root, "--approval", rec1)
	if env.State != "deployed" {
		t.Fatalf("deploy: %+v", env)
	}
	r1 := strings.TrimSuffix(strings.TrimPrefix(env.Deployment, ""), " running")
	backend := filepath.Join(root, app, ".studio", "local-backend")
	// 4. Execute the deployed release; prove identity end to end.
	var rb bytes.Buffer
	if err := runAppTo([]string{"run-release", "--backend-dir", backend, "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--fixture", "one-pending-invoice", "--workflow", "prepare_review",
		"--format", "json"}, &rb); exitCodeOf(err) != AppExitOK {
		t.Fatalf("run-release: %v\n%s", err, rb.String())
	}
	var renv AppEnvelope
	if err := json.Unmarshal(rb.Bytes(), &renv); err != nil {
		t.Fatal(err)
	}
	if renv.State != "ran" || renv.RunID == "" {
		t.Fatalf("run envelope = %+v", renv)
	}
	var sb bytes.Buffer
	if err := runAppTo([]string{"status", "--app-id", app, "--dir", root,
		"--target", "local"}, &sb); exitCodeOf(err) != AppExitOK {
		t.Fatalf("status: %v", err)
	}
	if !strings.Contains(sb.String(), "running "+r1) || !strings.Contains(sb.String(), "runs: 1") {
		t.Fatalf("status:\n%s", sb.String())
	}
	var lb bytes.Buffer
	if err := runAppTo([]string{"logs", "--app-id", app, "--dir", root,
		"--target", "local", "--run", renv.RunID}, &lb); exitCodeOf(err) != AppExitOK {
		t.Fatalf("logs: %v", err)
	}
	if !strings.Contains(lb.String(), "release: "+r1) {
		t.Fatalf("logs:\n%s", lb.String())
	}
	// 5. Stop, then prove stopped state.
	stopRec := approveForTest(t, root, app, "stop", "local", "")
	env = runJSON("stop", "--app-id", app, "--target", "local", "--dir", root, "--approval", stopRec)
	if env.State != "stopped" {
		t.Fatalf("stop: %+v", env)
	}
	// 6. Second release + rollback to r1.
	specPath := filepath.Join(root, app, "miniappspec.json")
	raw, _ := os.ReadFile(specPath)
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["app"].(map[string]any)["description"] = "v2"
	out, _ := json.Marshal(doc)
	if err := os.WriteFile(specPath, out, 0o600); err != nil {
		t.Fatal(err)
	}
	rec2 := approveForTest(t, root, app, "deploy", "local", "")
	env = runJSON("deploy-request", "--app-id", app, "--owner", owner,
		"--target", "local", "--dir", root, "--approval", rec2)
	if env.State != "deployed" {
		t.Fatalf("deploy r2: %+v", env)
	}
	rbRec := approveForTest(t, root, app, "rollback", "local", r1)
	env = runJSON("rollback", "--app-id", app, "--target", "local",
		"--dir", root, "--release", r1, "--approval", rbRec)
	if env.State != "rolled_back" {
		t.Fatalf("rollback: %+v", env)
	}
	// 7. Receipts record the whole journey.
	all, err := deploy.ListReceipts(filepath.Join(root, app))
	if err != nil {
		t.Fatal(err)
	}
	var ops []string
	for _, r := range all {
		ops = append(ops, r.Operation)
	}
	for _, want := range []string{"deploy", "stop", "deploy", "rollback"} {
		found := false
		for _, op := range ops {
			if op == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("ops %v missing %q", ops, want)
		}
	}
}
