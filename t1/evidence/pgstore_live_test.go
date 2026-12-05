package evidence

// Live PG proofs. Every test gates on testdb.RunDSN (skips without
// TEST_DATABASE_URL + NEON_* policy) with unique tenants per run.
// NEVER label these PASS without executing them against Neon.

import (
	"context"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/testdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

func livePool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testdb.RunDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := MigrateUp(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestPGEvidenceConformance(t *testing.T) {
	pool := livePool(t)
	Conformance(t, "pg-"+time.Now().UTC().Format("150405.000000000"), func() Store {
		s, err := NewPGStore(pool)
		if err != nil {
			t.Fatal(err)
		}
		return s
	})
}

func TestPGMigrateRerunEmpty(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testdb.RunDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := MigrateUp(ctx, pool); err != nil {
		t.Fatal(err)
	}
	second, err := MigrateUp(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 0 {
		t.Fatalf("rerun applied %v, want empty", second)
	}
}
