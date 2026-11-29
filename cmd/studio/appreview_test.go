package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/deploy"
	"github.com/PithomLabs/miniapp-studio/runner"
	"github.com/PithomLabs/miniapp-studio/spec"
)

// setupWorkspace copies the golden spec into a workspace with a live
// owner record, returning the root.
func setupWorkspace(t *testing.T, appID string) string {
	t.Helper()
	raw, err := os.ReadFile("../../spec/testdata/valid_invoice_review.json")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	dir := filepath.Join(root, appID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if appID == "invoice-review" {
		if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	} else {
		// Rewrite the app id so identity checks stay meaningful.
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		doc["app"].(map[string]any)["id"] = appID
		doc["app"].(map[string]any)["slug"] = appID
		out, _ := json.Marshal(doc)
		if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), out, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := approve.RecordOwner(dir); err != nil {
		t.Fatal(err)
	}
	return root
}

func decodeEnvelope(t *testing.T, buf *bytes.Buffer) AppEnvelope {
	t.Helper()
	var env AppEnvelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("not an envelope: %v\n%s", err, buf.String())
	}
	return env
}

func TestAppValidatePass(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	var buf bytes.Buffer
	err := runAppTo([]string{"validate", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
	env := decodeEnvelope(t, &buf)
	if env.State != "valid" || env.SpecDigest == "" || env.SpecVersion != 1 ||
		env.Validation != "passed" || env.NextAction != NextRequestReview {
		t.Fatalf("envelope = %+v", env)
	}
}

func TestAppValidateRejects(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "broken")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), []byte(`{"app":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	err := runAppTo([]string{"validate", "--app-id", "broken", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitError {
		t.Fatalf("exit = %v", err)
	}
	env := decodeEnvelope(t, &buf)
	if env.Error.Code != AppErrValidation || env.NextAction != NextFixSpec {
		t.Fatalf("envelope = %+v", env)
	}
}

// TestOwnerErrorQuoted proves tenant-mismatch errors escape owner
// strings (%q): even a hostile value cannot emit raw controls.
func TestOwnerErrorQuoted(t *testing.T) {
	err := (&appOwnerError{want: "a\x1b[31m\nb", got: "c\rd"}).Error()
	if strings.ContainsAny(err, "\x1b\r\n") {
		t.Fatalf("owner error leaks controls: %q", err)
	}
	if !strings.Contains(err, "a\\x1b") {
		t.Fatalf("owner error not quoted: %q", err)
	}
}

func TestAppValidateRefusesOversize(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "big")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	blob := make([]byte, spec.MaxSpecBytes+1)
	for i := range blob {
		blob[i] = 'x'
	}
	if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), blob, 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	err := runAppTo([]string{"validate", "--app-id", "big", "--owner", "t",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitError || !strings.Contains(buf.String(), "exceeds") {
		t.Fatalf("exit = %v, out = %.200q", err, buf.String())
	}
}

func TestAppValidateTenantMismatch(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	var buf bytes.Buffer
	err := runAppTo([]string{"validate", "--app-id", "invoice-review", "--owner", "other-tenant",
		"--dir", root, "--format", "json"}, &buf)
	env := decodeEnvelope(t, &buf)
	if exitCodeOf(err) != AppExitError || env.Error.Code != AppErrUnauthorized {
		t.Fatalf("exit = %v, envelope = %+v", err, env)
	}
}

func TestAppReviewCard(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	var buf bytes.Buffer
	err := runAppTo([]string{"review", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v\n%s", err, buf.String())
	}
	for _, want := range []string{"Invoice Review Desk", "Can read:", "Tenant: acme-workspace", "validation: passed"} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("card missing %q:\n%s", want, buf.String())
		}
	}
}

func TestAppReviewJSON(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	var buf bytes.Buffer
	err := runAppTo([]string{"review", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v", err)
	}
	env := decodeEnvelope(t, &buf)
	if env.State != "review_ready" || env.NextAction != NextRequestApproval || env.SpecDigest == "" {
		t.Fatalf("envelope = %+v", env)
	}
}

func swapApproveTerminal(t *testing.T, term bool, stdin string) {
	t.Helper()
	oldT, oldS := approveTerminal, newApproveStdin
	approveTerminal = func() bool { return term }
	newApproveStdin = func() io.Reader { return strings.NewReader(stdin) }
	t.Cleanup(func() { approveTerminal, newApproveStdin = oldT, oldS })
}

func approvalFingerprint(t *testing.T, root string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, "invoice-review", "miniappspec.json"))
	if err != nil {
		t.Fatal(err)
	}
	admitted, err := runner.Admit(raw, "acme-workspace")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := admitted.Spec()
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := deploy.Build(filepath.Join(root, "invoice-review"))
	if err != nil {
		t.Fatal(err)
	}
	b := approve.Binding{AppID: "invoice-review", SpecDigest: admitted.Hash(),
		Target: "sprite", Operation: "deploy", Permissions: approve.PermissionsOf(parsed),
		BundleDigest: bundle.Digest}
	return b.Short()
}

func TestAppApproveCeremony(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	fp := approvalFingerprint(t, root)
	swapApproveTerminal(t, true, "approve "+fp+"\n")
	var buf bytes.Buffer
	err := runAppTo([]string{"approve", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--operation", "deploy", "--target", "sprite", "--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
	env := decodeEnvelope(t, &buf)
	if env.State != "approved" || env.NextAction != NextRunDeploy {
		t.Fatalf("envelope = %+v", env)
	}
	rec, err := approve.ReadFile(filepath.Join(root, "invoice-review", ".studio", "approvals", "deploy-"+fp+".json"))
	if err != nil {
		t.Fatalf("record missing: %v", err)
	}
	// The stored record verifies against live inputs.
	raw, _ := os.ReadFile(filepath.Join(root, "invoice-review", "miniappspec.json"))
	admitted, _ := runner.Admit(raw, "acme-workspace")
	parsed, _ := admitted.Spec()
	bundle, err := deploy.Build(filepath.Join(root, "invoice-review"))
	if err != nil {
		t.Fatal(err)
	}
	live, err := approve.LiveBinding(parsed, "sprite", "deploy", bundle.Digest)
	if err != nil {
		t.Fatal(err)
	}
	if err := approve.Verify(rec, live); err != nil {
		t.Fatalf("record does not verify: %v", err)
	}
}

func TestAppApproveRefusals(t *testing.T) {
	t.Run("non-terminal", func(t *testing.T) {
		root := setupWorkspace(t, "invoice-review")
		fp := approvalFingerprint(t, root)
		swapApproveTerminal(t, false, "approve "+fp+"\n")
		var buf bytes.Buffer
		err := runAppTo([]string{"approve", "--app-id", "invoice-review", "--owner", "acme-workspace",
			"--operation", "deploy", "--target", "sprite", "--dir", root}, &buf)
		if exitCodeOf(err) != AppExitError || !strings.Contains(buf.String(), "interactive terminal") {
			t.Fatalf("exit = %v, out = %q", err, buf.String())
		}
	})
	t.Run("wrong text", func(t *testing.T) {
		root := setupWorkspace(t, "invoice-review")
		swapApproveTerminal(t, true, "approve 000000000000\n")
		var buf bytes.Buffer
		err := runAppTo([]string{"approve", "--app-id", "invoice-review", "--owner", "acme-workspace",
			"--operation", "deploy", "--target", "sprite", "--dir", root}, &buf)
		if exitCodeOf(err) != AppExitError || !strings.Contains(buf.String(), "mismatch") {
			t.Fatalf("exit = %v, out = %q", err, buf.String())
		}
	})
	t.Run("no owner record", func(t *testing.T) {
		raw, err := os.ReadFile("../../spec/testdata/valid_invoice_review.json")
		if err != nil {
			t.Fatal(err)
		}
		root := t.TempDir()
		dir := filepath.Join(root, "invoice-review")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), raw, 0o600); err != nil {
			t.Fatal(err)
		}
		// Deliberately no owner record.
		swapApproveTerminal(t, true, "approve 000000000000\n")
		var buf bytes.Buffer
		err = runAppTo([]string{"approve", "--app-id", "invoice-review", "--owner", "acme-workspace",
			"--operation", "deploy", "--target", "sprite", "--dir", root}, &buf)
		if exitCodeOf(err) != AppExitError || !strings.Contains(buf.String(), "no owner record") {
			t.Fatalf("exit = %v, out = %q", err, buf.String())
		}
	})
	t.Run("invalid spec, no ceremony", func(t *testing.T) {
		root := t.TempDir()
		dir := filepath.Join(root, "broken")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), []byte(`{"app":{}}`), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := approve.RecordOwner(dir); err != nil {
			t.Fatal(err)
		}
		swapApproveTerminal(t, true, "approve 000000000000\n")
		var buf bytes.Buffer
		err := runAppTo([]string{"approve", "--app-id", "broken", "--owner", "acme-workspace",
			"--operation", "deploy", "--target", "sprite", "--dir", root, "--format", "json"}, &buf)
		env := decodeEnvelope(t, &buf)
		if exitCodeOf(err) != AppExitError || env.Error.Code != AppErrValidation {
			t.Fatalf("exit = %v, envelope = %+v", err, env)
		}
		if _, serr := os.Stat(filepath.Join(dir, ".studio", "approvals")); !os.IsNotExist(serr) {
			t.Fatal("approval record written for invalid spec")
		}
	})
	t.Run("bad target", func(t *testing.T) {
		root := setupWorkspace(t, "invoice-review")
		var buf bytes.Buffer
		err := runAppTo([]string{"approve", "--app-id", "invoice-review", "--owner", "acme-workspace",
			"--operation", "deploy", "--target", "mars", "--dir", root}, &buf)
		if exitCodeOf(err) != AppExitUsage {
			t.Fatalf("exit = %v", err)
		}
	})
}
