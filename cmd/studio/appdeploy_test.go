package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/deploy"
	"github.com/PithomLabs/miniapp-studio/runner"
)

// approveForTest runs the ceremony non-interactively against a terminal
// double, returning the record path.
func approveForTest(t *testing.T, root, appID, op, target, extra string) string {
	t.Helper()
	// Compute the expected fingerprint the way the CLI binds it.
	ws := filepath.Join(root, appID)
	var live approve.Binding
	switch op {
	case "deploy":
		raw, err := os.ReadFile(filepath.Join(ws, "miniappspec.json"))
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
		bundle, err := deploy.Build(ws)
		if err != nil {
			t.Fatal(err)
		}
		live, err = approve.LiveBinding(parsed, target, op, bundle.Digest)
		if err != nil {
			t.Fatal(err)
		}
	case "stop":
		dep, err := deploy.LatestDeploy(ws, target)
		if err != nil {
			t.Fatal(err)
		}
		live = approve.Binding{AppID: dep.AppID, SpecDigest: dep.SpecDigest, Target: target,
			Operation: op, Permissions: dep.Permissions, BundleDigest: dep.BundleDigest}
	case "rollback":
		want, err := deploy.FindRelease(ws, extra)
		if err != nil {
			t.Fatal(err)
		}
		live = approve.Binding{AppID: want.AppID, SpecDigest: want.SpecDigest, Target: target,
			Operation: op, Permissions: want.Permissions, BundleDigest: want.BundleDigest}
	}
	swapApproveTerminal(t, true, "approve "+live.Fingerprint()[:12]+"\n")
	args := []string{"approve", "--app-id", appID, "--operation", op, "--target", target, "--dir", root}
	if op == "deploy" {
		args = append(args, "--owner", "acme-workspace")
	}
	if op == "rollback" {
		args = append(args, "--release", extra)
	}
	var buf bytes.Buffer
	if err := runAppTo(args, &buf); exitCodeOf(err) != AppExitOK {
		t.Fatalf("approve %s: %v\n%s", op, err, buf.String())
	}
	path := filepath.Join(ws, ".studio", "approvals", op+"-"+live.Fingerprint()[:12]+".json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("record missing: %v", err)
	}
	return path
}

func TestDeployRequestLocalLifecycle(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	rec := approveForTest(t, root, "invoice-review", "deploy", "local", "")
	var buf bytes.Buffer
	err := runAppTo([]string{"deploy-request", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--target", "local", "--dir", root, "--approval", rec, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("deploy-request: %v\n%s", err, buf.String())
	}
	var env AppEnvelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.State != "deployed" || !strings.HasSuffix(env.Deployment, " running") {
		t.Fatalf("envelope = %+v", env)
	}
	// Release exists on the local backend with atomic current.
	backend := filepath.Join(root, "invoice-review", ".studio", "local-backend")
	link, err := os.Readlink(filepath.Join(backend, "current-invoice-review"))
	if err != nil || !strings.HasPrefix(link, "releases/") {
		t.Fatalf("current = %q, %v", link, err)
	}
	// Replay with the same record refuses.
	var buf2 bytes.Buffer
	err = runAppTo([]string{"deploy-request", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--target", "local", "--dir", root, "--approval", rec}, &buf2)
	if exitCodeOf(err) != AppExitError || !strings.Contains(buf2.String(), "already consumed") {
		t.Fatalf("replay exit = %v, out = %q", err, buf2.String())
	}
}

func TestDeployRequestNeedsApproval(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	var buf bytes.Buffer
	err := runAppTo([]string{"deploy-request", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--target", "local", "--dir", root, "--format", "json"}, &buf)
	var env AppEnvelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if exitCodeOf(err) != AppExitError || env.Error.Code != AppErrUnauthorized || env.NextAction != NextRequestApproval {
		t.Fatalf("exit = %v, envelope = %+v", err, env)
	}
}

func TestStopRollbackLifecycle(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	ws := filepath.Join(root, "invoice-review")
	// Deploy r1.
	rec1 := approveForTest(t, root, "invoice-review", "deploy", "local", "")
	var b1 bytes.Buffer
	if err := runAppTo([]string{"deploy-request", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--target", "local", "--dir", root, "--approval", rec1}, &b1); exitCodeOf(err) != AppExitOK {
		t.Fatalf("deploy r1: %v\n%s", err, b1.String())
	}
	dep1, err := deploy.LatestDeploy(ws, "local")
	if err != nil {
		t.Fatal(err)
	}
	// Stop it.
	stopRec := approveForTest(t, root, "invoice-review", "stop", "local", "")
	var b2 bytes.Buffer
	if err := runAppTo([]string{"stop", "--app-id", "invoice-review", "--target", "local",
		"--dir", root, "--approval", stopRec, "--format", "json"}, &b2); exitCodeOf(err) != AppExitOK {
		t.Fatalf("stop: %v\n%s", err, b2.String())
	}
	var env AppEnvelope
	if err := json.Unmarshal(b2.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.State != "stopped" || env.Deployment != "stopped" {
		t.Fatalf("envelope = %+v", env)
	}
	// Deploy r2 (mutate spec so the bundle moves).
	specPath := filepath.Join(ws, "miniappspec.json")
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
	rec2 := approveForTest(t, root, "invoice-review", "deploy", "local", "")
	var b3 bytes.Buffer
	if err := runAppTo([]string{"deploy-request", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--target", "local", "--dir", root, "--approval", rec2}, &b3); exitCodeOf(err) != AppExitOK {
		t.Fatalf("deploy r2: %v\n%s", err, b3.String())
	}
	// Roll back to r1.
	rbRec := approveForTest(t, root, "invoice-review", "rollback", "local", dep1.RelID)
	var b4 bytes.Buffer
	if err := runAppTo([]string{"rollback", "--app-id", "invoice-review", "--target", "local",
		"--dir", root, "--release", dep1.RelID, "--approval", rbRec, "--format", "json"}, &b4); exitCodeOf(err) != AppExitOK {
		t.Fatalf("rollback: %v\n%s", err, b4.String())
	}
	var env4 AppEnvelope
	if err := json.Unmarshal(b4.Bytes(), &env4); err != nil {
		t.Fatal(err)
	}
	if env4.State != "rolled_back" || !strings.HasPrefix(env4.Deployment, dep1.RelID) {
		t.Fatalf("envelope = %+v", env4)
	}
	link, err := os.Readlink(filepath.Join(ws, ".studio", "local-backend", "current-invoice-review"))
	if err != nil || link != "releases/"+dep1.RelID {
		t.Fatalf("current = %q, %v", link, err)
	}
}

func TestDeployGuards(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	// P1-4 fail-closed: sprite mutations refuse before TTY/token
	// handling, with the reason unambiguous — even with a terminal
	// and a valid token file present.
	t.Run("sprite mutations disabled", func(t *testing.T) {
		swapApproveTerminal(t, true, "")
		tok := filepath.Join(root, "token.txt")
		if err := os.WriteFile(tok, []byte("sekrit"), 0o600); err != nil {
			t.Fatal(err)
		}
		for verb, extra := range map[string][]string{
			"deploy-request": {"--owner", "acme-workspace"},
			"stop":           {},
			"rollback":       {"--release", "nogit-0123456789ab"},
		} {
			args := []string{verb, "--app-id", "invoice-review", "--target", "sprite",
				"--sprite", "s", "--sprites-token-file", tok, "--dir", root}
			args = append(args, extra...)
			var buf bytes.Buffer
			err := runAppTo(args, &buf)
			if exitCodeOf(err) != AppExitError || !strings.Contains(buf.String(), "P1-4") {
				t.Fatalf("%s: exit = %v, out = %q", verb, err, buf.String())
			}
		}
	})
	t.Run("machine refused", func(t *testing.T) {
		var buf bytes.Buffer
		err := runAppTo([]string{"deploy-request", "--app-id", "invoice-review", "--owner", "acme-workspace",
			"--target", "machine", "--dir", root}, &buf)
		if exitCodeOf(err) != AppExitUsage || !strings.Contains(buf.String(), "not implemented") {
			t.Fatalf("exit = %v, out = %q", err, buf.String())
		}
	})
	t.Run("loose token refused on live reads", func(t *testing.T) {
		swapApproveTerminal(t, true, "")
		tok := filepath.Join(root, "token-loose.txt")
		if err := os.WriteFile(tok, []byte("sekrit"), 0o644); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		err := runAppTo([]string{"status", "--app-id", "invoice-review",
			"--target", "sprite", "--live", "--sprite", "s", "--sprites-token-file", tok, "--dir", root}, &buf)
		if exitCodeOf(err) != AppExitOK || !strings.Contains(buf.String(), "0600") {
			t.Fatalf("exit = %v, out = %q", err, buf.String())
		}
	})
	t.Run("approve machine refused", func(t *testing.T) {
		var buf bytes.Buffer
		err := runAppTo([]string{"approve", "--app-id", "invoice-review", "--owner", "acme-workspace",
			"--operation", "deploy", "--target", "machine", "--dir", root}, &buf)
		if exitCodeOf(err) != AppExitUsage {
			t.Fatalf("exit = %v", err)
		}
	})
	t.Run("approve stop without deploy conflicts", func(t *testing.T) {
		var buf bytes.Buffer
		err := runAppTo([]string{"approve", "--app-id", "invoice-review",
			"--operation", "stop", "--target", "local", "--dir", root, "--format", "json"}, &buf)
		var env AppEnvelope
		if uerr := json.Unmarshal(buf.Bytes(), &env); uerr != nil {
			t.Fatal(uerr)
		}
		if exitCodeOf(err) != AppExitError || env.Error.Code != AppErrConflict {
			t.Fatalf("exit = %v, envelope = %+v", err, env)
		}
	})
	t.Run("rollback needs release", func(t *testing.T) {
		var buf bytes.Buffer
		err := runAppTo([]string{"rollback", "--app-id", "invoice-review", "--target", "local", "--dir", root}, &buf)
		if exitCodeOf(err) != AppExitUsage {
			t.Fatalf("exit = %v", err)
		}
	})
}

func TestLoadStrictTokenTable(t *testing.T) {
	dir := t.TempDir()
	mk := func(name, content string, mode os.FileMode) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
		return p
	}
	good := mk("token", "tok-abc-123\n", 0o600)
	if got, err := loadStrictToken(good); err != nil || got != "tok-abc-123" {
		t.Errorf("valid 0600: got %q, %v", got, err)
	}
	target := mk("target", "tok-abc-123\n", 0o600)
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{
		"symlink":  link,
		"0644":     mk("loose", "tok-abc-123\n", 0o644),
		"missing":  filepath.Join(dir, "missing"),
		"empty":    mk("empty", "", 0o600),
		"oversize": mk("big", strings.Repeat("x", 17*1024), 0o600),
	} {
		if got, err := loadStrictToken(path); err == nil {
			t.Errorf("%s accepted with %q, want refusal", name, got)
		} else if strings.Contains(err.Error(), "tok-abc-123") {
			t.Errorf("%s error leaks bytes: %v", name, err)
		}
	}
}
