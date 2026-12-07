package server

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/mcp"
)

type fakeBackend struct {
	availableErr error
	outputs      []CheckOutput
	calls        int
}

func (f *fakeBackend) Name() string { return "fake:test" }
func (f *fakeBackend) Available(ctx context.Context) error {
	if f.availableErr != nil {
		return f.availableErr
	}
	return nil
}
func (f *fakeBackend) Run(ctx context.Context, treeDir string) ([]CheckOutput, error) {
	f.calls++
	if _, err := os.Stat(filepath.Join(treeDir, "miniapp.json")); err != nil {
		return nil, err
	}
	return f.outputs, nil
}

// validateWorld builds tenant + project + approved plan and
// returns a helper registering trees rooted at worktree.
func validateWorld(t *testing.T, s *Server, tenant, project string) (worktree, planID string, planVersion int64) {
	t.Helper()
	return validateWorldClasses(t, s, tenant, project, "A")
}

func validateWorldClasses(t *testing.T, s *Server, tenant, project string, classes ...string) (worktree, planID string, planVersion int64) {
	t.Helper()
	worktree, planID, planVersion = registerWorldClasses(t, s, tenant, project, classes...)
	s.validateBackend = &fakeBackend{outputs: []CheckOutput{
		{Name: "go-build", Version: "fake", Verdict: "pass", Evidence: "ok"},
	}}
	return worktree, planID, planVersion
}

func writeMiniapp(t *testing.T, dir, permission string) {
	t.Helper()
	body := `package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var app = miniapp.New("demo")

type In struct{ ID string }

var _ = miniapp.Command[In, string](app, "estimate.create",
	miniapp.Spec[In]{
		Permission: "` + permission + `",
		LogicalKey: func(in In) string { return "estimate:" + in.ID },
	},
	func(ctx miniapp.Writer, in In) (string, error) { return in.ID, nil },
)
`
	writeTree(t, dir, map[string]string{"main.go": body})
	files, err := admit.ListFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	dc, findings, err := admit.DeriveContract(dir, files)
	if err != nil || len(findings) > 0 {
		t.Fatalf("derive: %v %v", findings, err)
	}
	dj, _ := json.Marshal(dc)
	var dcMap map[string]any
	_ = json.Unmarshal(dj, &dcMap)
	dcMap["fingerprint"] = dc.Fingerprint()
	man := map[string]any{
		"id": "demo", "owner": "t",
		"workflows": []any{map[string]any{
			"id": "main", "class": "A", "substrate": "go", "database": "neon",
			"files": []string{"*.go"},
		}},
		"contract": dcMap,
	}
	raw, _ := json.Marshal(man)
	if err := os.WriteFile(filepath.Join(dir, "miniapp.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func registerTree(t *testing.T, s *Server, tenant, project, plan string, version int64, tree string) mcp.CodeReceipt {
	t.Helper()
	sub := testCodeSub(project, plan, version)
	sub.IdemKey = testUUID(t)
	sub.Path = tree
	rec, err := s.RegisterCode(context.Background(), tenant, sub)
	if err != nil {
		t.Fatalf("register %s: %v", tree, err)
	}
	return rec
}

func testValidateSub(project, snapshot string) mcp.ValidateSubmission {
	return mcp.ValidateSubmission{
		ProjectID: project,
		Agent:     "test-agent", AuthorityKind: "agent-worker", AuthorityID: "w-1",
		IdemKey: "", SnapshotID: snapshot, ValidatorSet: "default",
	}
}

func TestValidateRunDefault(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-val", "p-val"
	worktree, planID, planVersion := validateWorld(t, s, tenant, project)
	appDir := filepath.Join(worktree, "app")
	writeMiniapp(t, appDir, "estimate.create")
	rec := registerTree(t, s, tenant, project, planID, planVersion, "app")
	// Vacuity guard: the stored derived contract must hold the
	// fixture op — empty contracts make every check pass for
	// nothing (fixture must import the real SDK path).
	var stored string
	if err := s.pool.QueryRow(ctx, `SELECT derived_contract::text FROM studio.source_snapshots
		WHERE tenant_id = $1 AND digest = $2`, tenant, rec.Digest).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stored, "estimate.create") {
		t.Fatalf("stored derived contract lacks the fixture op: %s", stored)
	}

	sub := testValidateSub(project, rec.Digest)
	sub.IdemKey = testUUID(t)
	out, err := s.ValidateRun(ctx, tenant, sub)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if out.State != "passed" {
		t.Fatalf("state = %q, checks = %+v", out.State, out.Checks)
	}
	names := map[string]string{}
	for _, c := range out.Checks {
		names[c.Name] = c.Verdict
	}
	for _, want := range []string{"verify/v3-admission", "verify/derived-match", "contract-continuity", "plan-class-coherence"} {
		if names[want] != "pass" {
			t.Fatalf("checks = %v, want %s pass", names, want)
		}
	}
	if len(out.Checks) != 4 {
		t.Fatalf("default set = %d checks, want 4", len(out.Checks))
	}
	// Details expose machine evidence.
	det, err := s.ValidateDetails(ctx, tenant, out.RunID, "")
	if err != nil {
		t.Fatal(err)
	}
	if det.State != "passed" || len(det.Checks) != 4 {
		t.Fatalf("details = %+v", det)
	}
	one, err := s.ValidateDetails(ctx, tenant, out.RunID, "contract-continuity")
	if err != nil || len(one.Checks) != 1 {
		t.Fatalf("named details = %+v %v", one, err)
	}
	if _, err := s.ValidateDetails(ctx, tenant, out.RunID, "nope"); err == nil {
		t.Fatal("unknown check accepted")
	}
	// Redelivery converges on the finished run.
	sub2 := testValidateSub(project, rec.Digest)
	sub2.IdemKey = sub.IdemKey
	out2, err := s.ValidateRun(ctx, tenant, sub2)
	if err != nil {
		t.Fatalf("redeliver: %v", err)
	}
	if !out2.Joined || out2.RunID != out.RunID {
		t.Fatalf("redeliver = %+v", out2)
	}
	// Unknown snapshot refuses.
	bad := testValidateSub(project, "sha256:"+strings.Repeat("0", 64))
	bad.IdemKey = testUUID(t)
	if _, err := s.ValidateRun(ctx, tenant, bad); err == nil {
		t.Fatal("unknown snapshot accepted")
	}
}

func TestValidateRunJoin(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-val-join", "p-val-join"
	worktree, planID, planVersion := validateWorld(t, s, tenant, project)
	appDir := filepath.Join(worktree, "app")
	writeMiniapp(t, appDir, "estimate.create")
	rec := registerTree(t, s, tenant, project, planID, planVersion, "app")
	// Simulate an in-flight run (inserted directly).
	if _, err := s.pool.Exec(ctx, `INSERT INTO studio.validation_runs
		(tenant_id, id, project_id, snapshot_digest, validator_set, state, idempotency_key)
		VALUES ($1, 'run-active', $2, $3, 'default', 'running', $4)`,
		tenant, project, rec.Digest, testUUID(t)); err != nil {
		t.Fatal(err)
	}
	sub := testValidateSub(project, rec.Digest)
	sub.IdemKey = testUUID(t)
	out, err := s.ValidateRun(ctx, tenant, sub)
	if err != nil {
		t.Fatalf("join: %v", err)
	}
	if !out.Joined || out.RunID != "run-active" || out.State != "running" {
		t.Fatalf("join = %+v (forked instead of joining)", out)
	}
	if len(out.Checks) != 0 {
		t.Fatalf("joined running run reports checks: %+v", out.Checks)
	}
}

func writeMiniappJob(t *testing.T, dir, permission string, version int64) {
	t.Helper()
	body := `package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var app = miniapp.New("demo")

var mailer miniapp.CapabilityRef

type In struct{ ID string }

var _ = miniapp.Job(app, "followup.send",
	miniapp.Spec[In]{
		Permission: "` + permission + `",
		LogicalKey: func(in In) string { return in.ID },
		Version:    %d,
	},
	func(ctx miniapp.Task, in In) error { return nil },
)
`
	writeTree(t, dir, map[string]string{"main.go": fmt.Sprintf(body, version)})
	regenContract(t, dir)
}

// regenContract derives + embeds the declared contract for dir.
func regenContract(t *testing.T, dir string) {
	t.Helper()
	files, err := admit.ListFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	dc, findings, err := admit.DeriveContract(dir, files)
	if err != nil || len(findings) > 0 {
		t.Fatalf("derive: %v %v", findings, err)
	}
	dj, _ := json.Marshal(dc)
	var dcMap map[string]any
	_ = json.Unmarshal(dj, &dcMap)
	dcMap["fingerprint"] = dc.Fingerprint()
	man := map[string]any{
		"id": "demo", "owner": "t",
		"workflows": []any{map[string]any{
			"id": "main", "class": "B", "substrate": "river", "database": "neon",
			"files": []string{"*.go"},
		}},
		"contract": dcMap,
	}
	raw, _ := json.Marshal(man)
	if err := os.WriteFile(filepath.Join(dir, "miniapp.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestValidateContractContinuity(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-val-cont", "p-val-cont"
	worktree, planID, planVersion := validateWorldClasses(t, s, tenant, project, "A", "B")
	runFor := func(tree string) mcp.ValidateReceipt {
		t.Helper()
		rec := registerTree(t, s, tenant, project, planID, planVersion, tree)
		sub := testValidateSub(project, rec.Digest)
		sub.IdemKey = testUUID(t)
		out, err := s.ValidateRun(ctx, tenant, sub)
		if err != nil {
			t.Fatalf("run %s: %v", tree, err)
		}
		return out
	}
	// v1: baseline (no ancestor → continuity passes).
	writeMiniappJob(t, filepath.Join(worktree, "v1"), "followup.execute", 1)
	out1 := runFor("v1")
	if out1.State != "passed" {
		t.Fatalf("v1 state = %q", out1.State)
	}
	// v2: same op Version 1, changed permission → bypass FAIL.
	writeMiniappJob(t, filepath.Join(worktree, "v2"), "followup.execute.evil", 1)
	out2 := runFor("v2")
	if out2.State != "failed" {
		t.Fatalf("version-reuse state = %q, want failed", out2.State)
	}
	found := false
	for _, c := range out2.Checks {
		if c.Name == "contract-continuity" && c.Verdict == "fail" {
			found = true
		}
	}
	if !found {
		t.Fatalf("continuity verdict missing: %+v", out2.Checks)
	}
	// v3: bumped op Version 2, changed permission → PASS.
	writeMiniappJob(t, filepath.Join(worktree, "v3"), "followup.execute.evil", 2)
	out3 := runFor("v3")
	if out3.State != "passed" {
		t.Fatalf("version-bump state = %q, checks = %+v", out3.State, out3.Checks)
	}
}

func TestValidateRunFullBackend(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-val-full", "p-val-full"
	worktree, planID, planVersion := validateWorld(t, s, tenant, project)
	fb := &fakeBackend{outputs: []CheckOutput{
		{Name: "go-build", Version: "fake", Verdict: "pass", Evidence: "ok"},
		{Name: "go-test", Version: "fake", Verdict: "fail", Evidence: "boom"},
	}}
	s.validateBackend = fb
	appDir := filepath.Join(worktree, "app")
	writeMiniapp(t, appDir, "estimate.create")
	rec := registerTree(t, s, tenant, project, planID, planVersion, "app")
	sub := testValidateSub(project, rec.Digest)
	sub.IdemKey = testUUID(t)
	sub.ValidatorSet = "full"
	out, err := s.ValidateRun(ctx, tenant, sub)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if out.State != "failed" {
		t.Fatalf("state = %q (backend fail must fail the run)", out.State)
	}
	if fb.calls != 1 {
		t.Fatalf("backend calls = %d", fb.calls)
	}
	// Backend unavailable → run refuses before creating rows.
	s.validateBackend = &fakeBackend{availableErr: context.DeadlineExceeded}
	sub2 := testValidateSub(project, rec.Digest)
	sub2.IdemKey = testUUID(t)
	sub2.ValidatorSet = "full"
	if _, err := s.ValidateRun(ctx, tenant, sub2); err == nil {
		t.Fatal("unavailable backend accepted")
	}
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM studio.validation_runs
		WHERE tenant_id = $1`, tenant).Scan(&n); err != nil || n != 1 {
		t.Fatalf("run rows = %d (refused run must not persist)", n)
	}
}

// TestDockerSandboxReal proves the local disposable backend
// executes a real go toolchain in an ephemeral network-less
// container. Requires Docker (present on the gate); skips
// with reason elsewhere — and the skip is reported, never
// claimed as proof.
func TestDockerSandboxReal(t *testing.T) {
	ctx := context.Background()
	be := NewDockerSandbox()
	if err := be.Available(ctx); err != nil {
		t.Skipf("docker unavailable, sandbox unproven here: %v", err)
	}
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod":  "module demovalidate\n\ngo 1.24\n",
		"main.go": "package main\n\nfunc main() {}\n",
	})
	outs, err := be.Run(ctx, dir)
	if err != nil {
		t.Fatalf("backend: %v", err)
	}
	if len(outs) != 4 {
		t.Fatalf("checks = %d, want 4 (sandbox.spec + 3 go checks)", len(outs))
	}
	for _, o := range outs {
		if o.Verdict != "pass" {
			t.Fatalf("%s: %s\n%s", o.Name, o.Verdict, o.Evidence)
		}
		if !strings.Contains(outs[1].Evidence, "go version") {
			t.Fatalf("go-version evidence = %q", outs[1].Evidence)
		}
	}
	// Failing code fails its check (red is real, not default-pass).
	writeTree(t, dir, map[string]string{
		"broken.go": "package main\n\nfunc broken( {\n",
	})
	outs, err = be.Run(ctx, dir)
	if err != nil {
		t.Fatalf("backend: %v", err)
	}
	failed := false
	for _, o := range outs {
		if o.Verdict == "fail" {
			failed = true
		}
	}
	if !failed {
		t.Fatal("broken code passed all backend checks")
	}
}

// TestSpriteBackendClosed proves the credential-gated stub
// refuses without executing, simulating, or faking anything.
func TestSpriteBackendClosed(t *testing.T) {
	be := NewSpriteBackend()
	if err := be.Available(context.Background()); err == nil {
		t.Fatal("unconfigured sprites backend available")
	}
	if _, err := be.Run(context.Background(), t.TempDir()); err == nil {
		t.Fatal("unconfigured sprites backend ran")
	}
}
