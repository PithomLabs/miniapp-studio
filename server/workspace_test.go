package server

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

func workspaceTestServer(t *testing.T) *Server {
	t.Helper()
	ctx := context.Background()
	dsn := testdb.RunDSN(t)
	testdb.FrameworkBaseline(t, dsn)
	pool, err := store.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := store.MigrateOnce(ctx, dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if err := dbenv.GrantTestPrivileges(ctx, pool); err != nil {
		t.Fatalf("GrantTestPrivileges: %v", err)
	}
	return &Server{pool: pool}
}

func ownedWorktree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := approve.RecordOwner(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRegisterWorkspace(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant := "t-ws-reg"
	dir := ownedWorktree(t)

	// Create: binds the canonical path to a new project row.
	if err := s.RegisterWorkspace(ctx, tenant, "p1", "Demo", dir); err != nil {
		t.Fatalf("register: %v", err)
	}
	st, err := s.ProjectState(ctx, tenant, "p1")
	if err != nil {
		t.Fatalf("state: %v", err)
	}
	canon, _ := filepath.EvalSymlinks(dir)
	if st.Workspace != canon {
		t.Fatalf("workspace = %q, want %q", st.Workspace, canon)
	}

	// Re-declare: re-binds (owner moved checkout), bumps version, one row.
	dir2 := ownedWorktree(t)
	if err := s.RegisterWorkspace(ctx, tenant, "p1", "Demo", dir2); err != nil {
		t.Fatalf("rebind: %v", err)
	}
	pool := s.pool
	var n int
	var version int64
	var ws string
	err = pool.QueryRow(ctx, `SELECT count(*), max(version), max(workspace)
		FROM studio.projects WHERE tenant_id = $1 AND id = $2`,
		tenant, "p1").Scan(&n, &version, &ws)
	if err != nil {
		t.Fatal(err)
	}
	canon2, _ := filepath.EvalSymlinks(dir2)
	if n != 1 || version != 2 || ws != canon2 {
		t.Fatalf("rows=%d version=%d ws=%q, want 1/2/%q", n, version, ws, canon2)
	}

	// Refusals: empty tenant/project/name, bad path, missing
	// owner record, foreign UID.
	if err := s.RegisterWorkspace(ctx, "", "p2", "x", dir); err == nil {
		t.Fatal("empty tenant accepted")
	}
	if err := s.RegisterWorkspace(ctx, tenant, "", "x", dir); err == nil {
		t.Fatal("empty project accepted")
	}
	if err := s.RegisterWorkspace(ctx, tenant, "p2", "", dir); err == nil {
		t.Fatal("empty name accepted")
	}
	if err := s.RegisterWorkspace(ctx, tenant, "p2", "x", filepath.Join(dir, "absent")); err == nil {
		t.Fatal("missing path accepted")
	}
	bare := t.TempDir() // no owner record
	if err := s.RegisterWorkspace(ctx, tenant, "p2", "x", bare); err == nil {
		t.Fatal("unowned worktree accepted")
	}
	foreign := t.TempDir()
	if err := os.MkdirAll(filepath.Join(foreign, ".studio"), 0o700); err != nil {
		t.Fatal(err)
	}
	rec := `{"uid":4294967294,"username":"nobody-here"}`
	if err := os.WriteFile(filepath.Join(foreign, ".studio", "owner.json"), []byte(rec+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.RegisterWorkspace(ctx, tenant, "p2", "x", foreign); err == nil {
		t.Fatal("foreign-UID worktree accepted")
	}
}
