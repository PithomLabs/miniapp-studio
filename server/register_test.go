package server

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

// registerWorld builds tenant + budget + owned worktree +
// registered project + approved intent + approved plan,
// returning the worktree and plan identity.
func registerWorld(t *testing.T, s *Server, tenant, project string) (worktree, planID string, planVersion int64) {
	t.Helper()
	return registerWorldClasses(t, s, tenant, project, "A")
}

// registerWorldClasses seeds the standard world with an explicit
// plan class set (versioned-op fixtures need B-or-broader plans
// for plan-class-coherence).
func registerWorldClasses(t *testing.T, s *Server, tenant, project string, classes ...string) (worktree, planID string, planVersion int64) {
	t.Helper()
	ctx := context.Background()
	seedBudgetAndProject(t, s, tenant, project)
	if err := orch.SetCeiling(ctx, s.pool, tenant, "plan", orch.UnitMinor, 100000); err != nil {
		t.Fatal(err)
	}
	worktree = t.TempDir()
	if err := approve.RecordOwner(worktree); err != nil {
		t.Fatal(err)
	}
	if err := s.RegisterWorkspace(ctx, tenant, project, "P", worktree); err != nil {
		t.Fatal(err)
	}
	in := testSubmit(project)
	in.IdemKey = testUUID(t)
	ires, err := s.SubmitIntent(ctx, tenant, in)
	if err != nil {
		t.Fatal(err)
	}
	approveSubject(t, s, tenant, project, "intent", ires.ID, ires.Digest)
	if err := store.UpsertOperator(ctx, s.pool, tenant, "op-1", true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO studio.capability_grants
		(tenant_id, id, subject_type, subject_id, object, operations, state)
		VALUES ($1, $2, 'operator', 'op-1', 'blob', ARRAY['read'], 'active')`,
		tenant, testUUID(t)); err != nil {
		t.Fatal(err)
	}
	psub := testPlanSub(project, ires.ID)
	psub.IdemKey = testUUID(t)
	psub.Classes = classes
	pres, err := s.SubmitPlan(ctx, tenant, psub)
	if err != nil {
		t.Fatal(err)
	}
	approveSubject(t, s, tenant, project, "plan", pres.ID, pres.Digest)
	return worktree, pres.ID, pres.Version
}

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func testCodeSub(project, plan string, version int64) mcp.CodeSubmission {
	return mcp.CodeSubmission{
		ProjectID: project,
		Agent:     "test-agent", AuthorityKind: "agent-worker", AuthorityID: "w-1",
		IdemKey: "", Path: "app", PlanID: plan, PlanVersion: version,
	}
}

func TestRegisterCode(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-reg", "p-reg"
	worktree, planID, planVersion := registerWorld(t, s, tenant, project)
	appDir := filepath.Join(worktree, "app")
	writeTree(t, appDir, map[string]string{
		"miniapp.json": `{"id":"demo","owner":"t"}`,
		"go.mod":       "module demo\n\ngo 1.24\n",
		"main.go":      "package main\n\nfunc main() {}\n",
		"sub/util.go":  "package sub\n",
		"vendor/x.go":  "package x\n",
		".hidden/y.go": "package y\n",
	})

	sub := testCodeSub(project, planID, planVersion)
	sub.IdemKey = testUUID(t)
	rec, err := s.RegisterCode(ctx, tenant, sub)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if rec.SnapshotID != rec.Digest || len(rec.Digest) != 71 {
		t.Fatalf("receipt = %+v", rec)
	}
	if rec.FileCount != 5 {
		t.Fatalf("file_count = %d, want 5 (vendor INCLUDED in identity, dotfiles excluded)", rec.FileCount)
	}
	var man struct {
		Files []struct {
			Path   string `json:"path"`
			Sha256 string `json:"sha256"`
			Size   int    `json:"size"`
		} `json:"files"`
	}
	if err := json.Unmarshal([]byte(rec.Manifest), &man); err != nil {
		t.Fatal(err)
	}
	if len(man.Files) != 5 || man.Files[0].Path != "go.mod" {
		t.Fatalf("manifest = %+v (want sorted, vendor included)", man.Files)
	}
	// Bytes persisted and audit written.
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM studio.snapshot_files
		WHERE tenant_id = $1 AND snapshot_digest = $2`, tenant, rec.Digest).Scan(&n); err != nil || n != 5 {
		t.Fatalf("file rows = %d (err=%v)", n, err)
	}
	var audits int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM app.audit_events
		WHERE tenant_id = $1 AND tool = 'code.register'`, tenant).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("audit rows = %d", audits)
	}

	// Redelivery converges; same-bytes-different-key dedupes.
	sub2 := testCodeSub(project, planID, planVersion)
	sub2.IdemKey = sub.IdemKey
	rec2, err := s.RegisterCode(ctx, tenant, sub2)
	if err != nil {
		t.Fatalf("redeliver: %v", err)
	}
	if !rec2.Duplicate || rec2.Digest != rec.Digest {
		t.Fatalf("redeliver = %+v", rec2)
	}
	sub3 := testCodeSub(project, planID, planVersion)
	sub3.IdemKey = testUUID(t)
	rec3, err := s.RegisterCode(ctx, tenant, sub3)
	if err != nil {
		t.Fatalf("dedupe: %v", err)
	}
	if !rec3.Duplicate || rec3.SnapshotID != rec.SnapshotID {
		t.Fatalf("dedupe = %+v", rec3)
	}

	// Mutation re-registers under a NEW digest; the old
	// snapshot bytes are untouched (immutability).
	if err := os.WriteFile(filepath.Join(appDir, "main.go"), []byte("package main\n\nfunc main() { println(1) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub4 := testCodeSub(project, planID, planVersion)
	sub4.IdemKey = testUUID(t)
	rec4, err := s.RegisterCode(ctx, tenant, sub4)
	if err != nil {
		t.Fatalf("reregister: %v", err)
	}
	if rec4.Digest == rec.Digest || rec4.Duplicate {
		t.Fatalf("mutated tree converged: %+v", rec4)
	}
	var oldBytes []byte
	if err := s.pool.QueryRow(ctx, `SELECT bytes FROM studio.snapshot_files
		WHERE tenant_id = $1 AND snapshot_digest = $2 AND path = 'main.go'`,
		tenant, rec.Digest).Scan(&oldBytes); err != nil {
		t.Fatal(err)
	}
	if string(oldBytes) != "package main\n\nfunc main() {}\n" {
		t.Fatal("original snapshot bytes changed")
	}

	// Refusals.
	cases := map[string]func(*mcp.CodeSubmission){
		"escape":        func(p *mcp.CodeSubmission) { p.Path = "../.." },
		"absolute-out":  func(p *mcp.CodeSubmission) { p.Path = "/etc" },
		"stale version": func(p *mcp.CodeSubmission) { p.PlanVersion = planVersion + 1 },
		"unknown plan":  func(p *mcp.CodeSubmission) { p.PlanID = "nope" },
		"empty key":     func(p *mcp.CodeSubmission) { p.IdemKey = "" },
	}
	for name, mut := range cases {
		sub := testCodeSub(project, planID, planVersion)
		sub.IdemKey = testUUID(t)
		mut(&sub)
		if _, err := s.RegisterCode(ctx, tenant, sub); err == nil {
			t.Fatalf("%s accepted", name)
		}
	}
	// Unbound workspace refuses.
	if _, err := s.pool.Exec(ctx, `INSERT INTO studio.projects (tenant_id, id, name) VALUES ($1, 'p-nows', 'x')`, tenant); err != nil {
		t.Fatal(err)
	}
	nows := testCodeSub("p-nows", planID, planVersion)
	nows.IdemKey = testUUID(t)
	if _, err := s.RegisterCode(ctx, tenant, nows); err == nil {
		t.Fatal("unbound workspace accepted")
	}
	// Symlink escape inside the tree refuses (A07).
	linkDir := filepath.Join(worktree, "evil")
	if err := os.Mkdir(linkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/etc/hostname", filepath.Join(linkDir, "sneaky")); err != nil {
		t.Fatal(err)
	}
	evil := testCodeSub(project, planID, planVersion)
	evil.IdemKey = testUUID(t)
	evil.Path = "evil"
	if _, err := s.RegisterCode(ctx, tenant, evil); err == nil {
		t.Fatal("symlink escape accepted")
	}
}
