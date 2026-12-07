package store

import (
	"context"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/testdb"
	"github.com/jackc/pgx/v5"
)

// TestSOSNeonCompatDB is the V2P0-11 schema-compat proof: the full
// migration chain (incl. 000055 SOS core) applies cleanly on an
// isolated Neon run database, with SOS tables, forced RLS, and
// least-privilege grants intact. Declared-hosted: skips T2: under
// the local gate (Docker equivalence was proven by V2P0-04).
func TestSOSNeonCompatDB(t *testing.T) {
	pol, err := dbenv.PolicyFromEnv()
	if err != nil {
		t.Skipf("T2: Neon compat needs a bound Neon branch: %v", err)
	}
	if pol.IsLocalTest() {
		t.Skip("T2: Neon compat needs a Neon (not local-test) policy")
	}
	dsn := testdb.RunDSN(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if err := Migrate(ctx, dsn, pol); err != nil {
		t.Fatalf("migrate on Neon: %v", err)
	}
	latest, err := LatestVersion()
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
	if dirty || uint64(version) != uint64(latest) {
		t.Fatalf("version=%d dirty=%v latest=%d", version, dirty, latest)
	}
	var major int
	if err := conn.QueryRow(ctx, `SELECT current_setting('server_version_num')::int / 10000`).Scan(&major); err != nil {
		t.Fatalf("pg major: %v", err)
	}
	if major != 18 {
		t.Fatalf("pg major=%d, want 18", major)
	}
	for _, tbl := range []string{"projects", "intents", "plans", "skill_versions"} {
		var rls, forced bool
		err := conn.QueryRow(ctx, `SELECT relrowsecurity, relforcerowsecurity FROM pg_class WHERE relnamespace='studio'::regnamespace AND relname=$1`, tbl).Scan(&rls, &forced)
		if err != nil {
			t.Fatalf("SOS table studio.%s: %v", tbl, err)
		}
		if !rls || !forced {
			t.Fatalf("studio.%s rls=%v forced=%v, want both true", tbl, rls, forced)
		}
		var n int
		err = conn.QueryRow(ctx, `SELECT count(*) FROM information_schema.role_table_grants WHERE table_schema='studio' AND table_name=$1 AND grantee='studio_app' AND privilege_type IN ('SELECT','INSERT','UPDATE')`, tbl).Scan(&n)
		if err != nil || n != 3 {
			t.Fatalf("studio.%s studio_app grants=%d (err=%v), want 3", tbl, n, err)
		}
	}
	t.Logf("neon-compat=ok version=%d pgmajor=%d sos_tables=4 rls=forced grants=ok", version, major)
}
