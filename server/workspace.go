package server

// Workspace registration for the v2.2 framework surface
// (plan2 V2P1-01). The owner declares a user-owned worktree;
// Studio validates the path (shared admit helper, also used
// by the V2P2-04 snapshotter), verifies the caller's owner
// record on that worktree, and binds the canonical path to
// the project row. Re-declaration re-binds (owner moved
// their checkout) with a version bump — never a silent
// no-op, never a second row.

import (
	"context"
	"fmt"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/jackc/pgx/v5"
)

// RegisterWorkspace binds a declared worktree to a project,
// creating the project row when absent. All writes run
// tenant-scoped; foreign-tenant projects are unreachable,
// not merely denied.
func (s *Server) RegisterWorkspace(ctx context.Context, tenant, projectID, name, path string) error {
	if tenant == "" || projectID == "" {
		return fmt.Errorf("server: register workspace requires tenant and project")
	}
	if name == "" {
		return fmt.Errorf("server: register workspace requires a project name")
	}
	canon, err := admit.ResolveWorkspaceRoot(path)
	if err != nil {
		return err
	}
	if err := approve.CheckOwner(canon); err != nil {
		return err
	}
	return store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO studio.projects (tenant_id, id, name, workspace)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (tenant_id, id) DO UPDATE SET workspace = excluded.workspace,
				updated_at = now(), version = studio.projects.version + 1`,
			tenant, projectID, name, canon)
		return err
	})
}
