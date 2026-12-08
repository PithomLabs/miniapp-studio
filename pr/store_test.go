package pr

import (
	"context"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

// readerWorld migrates a scratch DB and seeds one passing
// full run (2 checks) for tenant t-pr (dry-run pattern:
// baseline, pool, migrate, seed).
func readerWorld(t *testing.T) (*pgxpool.Pool, string) {
	t.Helper()
	ctx := context.Background()
	dsn := testdb.RunDSN(t)
	snap := "sha256:" + strings.Repeat("c", 64)
	testdb.FrameworkBaseline(t, dsn)
	pool, err := store.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := store.MigrateOnce(ctx, dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	seeds := []string{
		`INSERT INTO studio.projects (tenant_id, id, name, workspace) VALUES ('t-pr', 'p-pr', 'P', '/w')`,
		`INSERT INTO studio.intents (tenant_id, id, project_id, title, state, version, digest, idempotency_key)
			VALUES ('t-pr', 'i-pr', 'p-pr', 't', 'approved', 1, '` + strings.Repeat("a", 64) + `', '11111111-1111-4111-8111-111111111111')`,
		`INSERT INTO studio.plans (tenant_id, id, intent_id, version, plan_digest, state, idempotency_key)
			VALUES ('t-pr', 'plan-1', 'i-pr', 1, 'sha256:plan', 'proposed', '22222222-2222-4222-8222-222222222222')`,
		`INSERT INTO studio.source_snapshots (tenant_id, digest, project_id, plan_id, plan_version, manifest, file_count)
			VALUES ('t-pr', '` + snap + `', 'p-pr', 'plan-1', 1, '{"files":[]}', 0)`,
		`INSERT INTO studio.validation_runs (tenant_id, id, project_id, snapshot_digest, validator_set, state, finished_at)
			VALUES ('t-pr', 'run-1', 'p-pr', '` + snap + `', 'full', 'passed', now())`,
		`INSERT INTO studio.validation_checks (tenant_id, run_id, name, version, verdict)
			VALUES ('t-pr', 'run-1', 'go-vet', 'go1.24', 'pass'),
			       ('t-pr', 'run-1', 'go-test', 'go1.24', 'pass')`,
	}
	for i, s := range seeds {
		if _, err := pool.Exec(ctx, s); err != nil {
			t.Fatalf("seed %d: %v", i, err)
		}
	}
	return pool, snap
}

func TestStoreReader(t *testing.T) {
	pool, snap := readerWorld(t)
	r := &StoreReader{Pool: pool}
	cur, err := r.CurrentEvidence(context.Background(), "t-pr", snap, "plan-1")
	if err != nil {
		t.Fatal(err)
	}
	if cur.RunID != "run-1" || cur.PlanDigest != "sha256:plan" || len(cur.Checks) != 2 {
		t.Fatalf("current = %+v", cur)
	}
	// Other tenants see nothing (RLS).
	if _, err := r.CurrentEvidence(context.Background(), "t-evil", snap, "plan-1"); err == nil {
		t.Fatal("cross-tenant evidence readable (want refusal)")
	}
	// Unknown snapshot refuses (no evidence, typed).
	unknown := "sha256:" + strings.Repeat("d", 64)
	if _, err := r.CurrentEvidence(context.Background(), "t-pr", unknown, "plan-1"); err == nil {
		t.Fatal("unknown snapshot returned evidence (want refusal)")
	}
}
