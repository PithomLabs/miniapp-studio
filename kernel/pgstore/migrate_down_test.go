package pgstore

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
)

// TestDownThenMigrateConverges (L4): every down migration deletes
// its version row, so a down-stack followed by Migrate re-applies
// cleanly (no phantom versions skipping missing tables). The down
// runner is test-only (downs stay unembedded, operator-invoked);
// the test reads them from the source tree like an operator would.
func TestDownThenMigrateConverges(t *testing.T) {
	st, ctx := testStore(t)
	truncateRunner(t, st)
	downs := []string{
		"migrations/000008_rls.down.sql",
		"migrations/000007_tick_controls.down.sql",
		"migrations/000006_typing.down.sql",
		"migrations/000005_cursors.down.sql",
		"migrations/000004_fences.down.sql",
		"migrations/000003_cursors.down.sql",
		"migrations/000002_effects.down.sql",
		"migrations/000001_core.down.sql",
	}
	for _, f := range downs {
		sql, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if _, err := st.pool.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("apply %s: %v", f, err)
		}
	}
	var versions int
	if err := st.pool.QueryRow(ctx, `SELECT count(*) FROM kernel_schema_migrations`).Scan(&versions); err != nil {
		t.Fatalf("version count: %v", err)
	}
	if versions != 0 {
		t.Fatalf("versions=%d after full down-stack, want 0 (phantom rows)", versions)
	}
	if _, err := st.pool.Exec(ctx, `SELECT 1 FROM kernel_effects`); err == nil {
		t.Fatal("kernel_effects survives its down migration")
	} else if !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("unexpected effects error: %v", err)
	}
	// Re-migrate converges: all eight versions re-recorded, stores work.
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("re-migrate: %v", err)
	}
	if err := st.pool.QueryRow(ctx, `SELECT count(*) FROM kernel_schema_migrations`).Scan(&versions); err != nil {
		t.Fatalf("version count: %v", err)
	}
	if versions != 8 {
		t.Fatalf("versions=%d after re-migrate, want 8", versions)
	}
	held, _, err := st.Idempotency().Claim(context.Background(),
		idempotency.Key{Tenant: "t", Namespace: "down-smoke", Key: "k"}, time.Minute)
	if err != nil || !held {
		t.Fatalf("post-migrate claim held=%v err=%v", held, err)
	}
	truncateRunner(t, st)
}
