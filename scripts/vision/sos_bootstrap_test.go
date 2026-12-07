// Proof test for the v2.2 SOS bootstrap (V2P0-04): migrates an empty
// database to latest (incl. 000055 SOS core) and verifies the applied
// version. Invoked by scripts/vision/sos-bootstrap.sh with
// SOS_BOOTSTRAP_DSN set (a run-pattern database on a disposable
// container). A test file deliberately: proof tooling must never
// look like shipped product to the dbenv import guards.
package vision

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/jackc/pgx/v5"
)

func TestVisionSOSBootstrap(t *testing.T) {
	dsn := os.Getenv("SOS_BOOTSTRAP_DSN")
	if dsn == "" {
		// Missing-env verdict is SKIP, never FAIL (standing
		// tri-state rule): without a provisioned DSN there is
		// nothing to verify. Pinned in the hermetic skip
		// allowlist — still visible, still enforced.
		t.Skip("SOS_BOOTSTRAP_DSN unset (run via task vision:sos:bootstrap)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	pol, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatalf("policy: %v", err)
	}
	modDir, err := dbenv.FrameworkModuleDir(ctx, "../..")
	if err != nil {
		t.Fatalf("frameworkdir: %v", err)
	}
	if err := dbenv.ApplyFrameworkBaseline(ctx, dsn, modDir, pol); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	if err := dbenv.EnsureClusterRoles(ctx, dsn, pol); err != nil {
		t.Fatalf("roles: %v", err)
	}
	if err := store.Migrate(ctx, dsn, pol); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	latest, err := store.LatestVersion()
	if err != nil {
		t.Fatalf("latest: %v", err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer conn.Close(context.Background())
	var version int64
	var dirty bool
	if err := conn.QueryRow(ctx, `SELECT version, dirty FROM public.studio_schema_migrations`).Scan(&version, &dirty); err != nil {
		t.Fatalf("readback: %v", err)
	}
	t.Logf("migrated=ok applied_version=%d dirty=%v chain_latest=%d", version, dirty, latest)
	if dirty || uint64(version) != uint64(latest) {
		t.Fatalf("version=%d dirty=%v latest=%d", version, dirty, latest)
	}
}
