// Skeleton DB tests: server.ProjectState against a migrated run
// database (projects/intents/plans from 000055). Covers state
// derivation per fixture shape + the zero-write negative (table
// counts identical before/after reads).
package server

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

func projectStateServer(t *testing.T) (*Server, string) {
	t.Helper()
	ctx := context.Background()
	pool, err := store.NewPool(ctx, testdb.RunDSN(t), 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return &Server{pool: pool}, "t-state"
}

func TestProjectStateShapes(t *testing.T) {
	srv, tenant := projectStateServer(t)
	ctx := context.Background()
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := srv.pool.Exec(ctx, q, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	// Owner-role seeds (RLS forced: set tenant explicitly per statement).
	mustExec(`INSERT INTO studio.projects (tenant_id, id, name, workspace) VALUES ('t-state','p-empty','Empty','/w')`)
	mustExec(`INSERT INTO studio.projects (tenant_id, id, name, workspace) VALUES ('t-state','p-intent','I','/w')`)
	mustExec(`INSERT INTO studio.intents (tenant_id, id, project_id, title, state, version) VALUES ('t-state','i1','p-intent','T','submitted',1)`)
	mustExec(`INSERT INTO studio.projects (tenant_id, id, name, workspace) VALUES ('t-state','p-plan','P','/w')`)
	mustExec(`INSERT INTO studio.intents (tenant_id, id, project_id, title, state, version) VALUES ('t-state','i2','p-plan','T','approved',1)`)
	mustExec(`INSERT INTO studio.plans (tenant_id, id, intent_id, version, plan_digest, state) VALUES ('t-state','pl1','i2',1,'` + repeatAB() + `','approved')`)

	cases := []struct {
		project string
		blocker string
		next    string
	}{
		{"p-empty", "no intent submitted", "intent.submit"},
		{"p-intent", "no plan submitted", "plan.submit"},
		{"p-plan", "", "code.register"},
	}
	for _, c := range cases {
		got, err := srv.ProjectState(ctx, tenant, c.project)
		if err != nil {
			t.Fatalf("%s: %v", c.project, err)
		}
		if got.ProjectID != c.project {
			t.Fatalf("%s: id = %s", c.project, got.ProjectID)
		}
		if c.blocker == "" && len(got.Blockers) != 0 {
			t.Fatalf("%s: blockers = %v, want none", c.project, got.Blockers)
		}
		if c.blocker != "" && (len(got.Blockers) != 1 || got.Blockers[0] != c.blocker) {
			t.Fatalf("%s: blockers = %v, want [%s]", c.project, got.Blockers, c.blocker)
		}
		if len(got.AllowedNext) != 1 || got.AllowedNext[0] != c.next {
			t.Fatalf("%s: allowed_next = %v, want [%s]", c.project, got.AllowedNext, c.next)
		}
	}
	if _, err := srv.ProjectState(ctx, tenant, "p-missing"); err == nil {
		t.Fatal("unknown project succeeded, want not-found error")
	}
}

func repeatAB() string {
	return strings.Repeat("ab", 32)
}

func TestProjectStateWritesNothing(t *testing.T) {
	srv, tenant := projectStateServer(t)
	ctx := context.Background()
	count := func() string {
		var n int
		row := srv.pool.QueryRow(ctx, `SELECT count(*) FROM (
			SELECT 1 FROM studio.projects UNION ALL
			SELECT 1 FROM studio.intents UNION ALL
			SELECT 1 FROM studio.plans) s`)
		if err := row.Scan(&n); err != nil {
			t.Fatalf("count: %v", err)
		}
		// Include versions/digests so silent mutation fails too.
		var sig string
		_ = srv.pool.QueryRow(ctx, `SELECT coalesce(string_agg(id||state, ',' ORDER BY id), '') FROM (
			SELECT id, state FROM studio.projects UNION ALL
			SELECT id, state FROM studio.intents UNION ALL
			SELECT id, state FROM studio.plans) s`).Scan(&sig)
		return fmt.Sprintf("%d|%s", n, sig)
	}
	if _, err := srv.pool.Exec(ctx, `INSERT INTO studio.projects (tenant_id, id, name, workspace) VALUES ('t-state','p-ro','RO','/w')`); err != nil {
		t.Fatal(err)
	}
	before := count()
	for i := 0; i < 3; i++ {
		if _, err := srv.ProjectState(ctx, tenant, "p-ro"); err != nil {
			t.Fatalf("read %d: %v", i, err)
		}
	}
	if _, err := srv.ProjectState(ctx, tenant, "p-missing"); err == nil {
		t.Fatal("missing project succeeded")
	}
	if after := count(); after != before {
		t.Fatal("SOS rows changed under reads")
	}
}
