package migrate

// F-05 release migrator battery: versioned application, history,
// checksums, locking, drift, baseline, rollback, manifest pin.
// DB legs need TEST_MINIAPP_DATABASE_URL (disposable Docker PG).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/execb"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func mapRegistry(t *testing.T, files map[string]string) *Registry {
	t.Helper()
	fsys := fstest.MapFS{}
	for name, body := range files {
		fsys["migrations/"+name] = &fstest.MapFile{Data: []byte(body)}
	}
	reg, err := NewRegistry([]ModuleFS{{Module: "fx", FS: fsys, Dir: "migrations"}})
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func TestRegistryValidation(t *testing.T) {
	good := map[string]string{
		"000001_a.sql": "CREATE TABLE t1 (id INT PRIMARY KEY);",
		"000002_b.sql": "CREATE TABLE t2 (id INT PRIMARY KEY);",
	}
	reg := mapRegistry(t, good)
	if len(reg.Migrations) != 2 || reg.Migrations[0].Version != 1 || reg.Migrations[1].Version != 2 {
		t.Fatalf("order = %+v", reg.Migrations)
	}
	sum := sha256.Sum256([]byte(good["000001_a.sql"]))
	if reg.Migrations[0].Sum != hex.EncodeToString(sum[:]) {
		t.Fatal("checksum mismatch")
	}
	bads := map[string]map[string]string{
		"bad-name":   {"01_a.sql": "CREATE TABLE t1 (id INT);"},
		"gap":        {"000001_a.sql": "CREATE TABLE t1 (id INT);", "000003_b.sql": "CREATE TABLE t2 (id INT);"},
		"nonone":     {"000002_b.sql": "CREATE TABLE t2 (id INT);"},
		"empty":      {"000001_a.sql": "  \n"},
		"concurrent": {"000001_a.sql": "CREATE INDEX CONCURRENTLY i ON t1 (id);"},
	}
	for name, files := range bads {
		fsys := fstest.MapFS{}
		for fn, body := range files {
			fsys["migrations/"+fn] = &fstest.MapFile{Data: []byte(body)}
		}
		if _, err := NewRegistry([]ModuleFS{{Module: "fx", FS: fsys, Dir: "migrations"}}); err == nil {
			t.Errorf("%s: ACCEPTED (must refuse)", name)
		}
	}
	if _, err := NewRegistry([]ModuleFS{{Module: "nope", FS: fstest.MapFS{}, Dir: "migrations"}}); err == nil {
		t.Error("unknown module ACCEPTED")
	}
}

func TestHistoryTableStable(t *testing.T) {
	for _, col := range []string{"module", "version", "name", "checksum", "applied_at", "baselined", "actor", "reason"} {
		if !strings.Contains(historyDDL, col) {
			t.Fatalf("history DDL lost column %q", col)
		}
	}
	if !strings.Contains(historyDDL, "PRIMARY KEY (module, version)") {
		t.Fatal("history PK changed")
	}
}

func freshDB(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	// Serial-suite contract: packages share ONE disposable DB and
	// earlier packages (fx/execa/execb) leave real miniapp_% tables
	// behind. The pre-history guard counts those, so migrate legs
	// must reset to a table-free state first — otherwise every leg
	// sees a "pre-history database". Later packages re-run their
	// own MigrateTestDB, so dropping here is safe. No FKs reference
	// miniapp tables (verified: no REFERENCES in migrations/),
	// so CASCADE cannot escape to river/kernel tables.
	ctx := context.Background()
	_, _ = pool.Exec(ctx, `DO $$ DECLARE r RECORD; BEGIN
FOR r IN SELECT tablename FROM pg_tables WHERE schemaname = 'public'
AND (tablename LIKE 'miniapp\_%' ESCAPE '\' OR tablename LIKE 'mig\_probe\_%' ESCAPE '\') LOOP
EXECUTE 'DROP TABLE IF EXISTS ' || quote_ident(r.tablename) || ' CASCADE';
END LOOP; END $$;`)
}

func probeRegistry(t *testing.T) *Registry {
	t.Helper()
	return mapRegistry(t, map[string]string{
		"000001_a.sql": "CREATE TABLE mig_probe_a (id INT PRIMARY KEY);",
		"000002_b.sql": "CREATE TABLE mig_probe_b (id INT PRIMARY KEY);",
	})
}

func TestMigrateFreshInstall(t *testing.T) {
	pool := testPool(t)
	freshDB(t, pool)
	ctx := context.Background()
	reg := probeRegistry(t)
	applied, err := Migrate(ctx, pool, reg)
	if err != nil {
		t.Fatal(err)
	}
	if len(applied) != 2 {
		t.Fatalf("applied = %d", len(applied))
	}
	var tables, history int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables
WHERE table_name IN ('mig_probe_a','mig_probe_b')`).Scan(&tables); err != nil || tables != 2 {
		t.Fatalf("tables = %d", tables)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_schema_migrations`).Scan(&history); err != nil || history != 2 {
		t.Fatalf("history = %d", history)
	}
	// Idempotent rerun applies nothing.
	again, err := Migrate(ctx, pool, reg)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 0 {
		t.Fatalf("rerun applied %d", len(again))
	}
	if err := Verify(ctx, pool, reg); err != nil {
		t.Fatalf("verify: %v", err)
	}
}

func TestMigrateConcurrentMigrators(t *testing.T) {
	pool := testPool(t)
	freshDB(t, pool)
	ctx := context.Background()
	reg := probeRegistry(t)
	var wg sync.WaitGroup
	errs := make([]error, 2)
	counts := make([]int, 2)
	start := make(chan struct{})
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			<-start
			applied, err := Migrate(ctx, pool, reg)
			errs[n], counts[n] = err, len(applied)
		}(i)
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("migrator %d: %v", i, err)
		}
	}
	if counts[0]+counts[1] != 2 {
		t.Fatalf("applied counts = %v (want total 2, single application)", counts)
	}
	var history int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_schema_migrations`).Scan(&history); err != nil || history != 2 {
		t.Fatalf("history = %d", history)
	}
}

func TestMigrateChecksumDrift(t *testing.T) {
	pool := testPool(t)
	freshDB(t, pool)
	ctx := context.Background()
	reg := probeRegistry(t)
	if _, err := Migrate(ctx, pool, reg); err != nil {
		t.Fatal(err)
	}
	// Tamper with an applied migration's recorded checksum (simulates
	// a shipped-file edit after deploy).
	if _, err := pool.Exec(ctx, `UPDATE miniapp_schema_migrations SET checksum = 'deadbeef'
WHERE module = 'fx' AND version = 1`); err != nil {
		t.Fatal(err)
	}
	if err := Verify(ctx, pool, reg); err == nil {
		t.Fatal("drifted history VERIFIED (must fail)")
	} else if !strings.Contains(err.Error(), "DRIFT") {
		t.Fatalf("err = %v (want drift wording)", err)
	}
	if _, err := Migrate(ctx, pool, reg); err == nil {
		t.Fatal("migrate over drift ACCEPTED (must refuse)")
	}
}

func TestMigratePreHistoryRefusal(t *testing.T) {
	pool := testPool(t)
	freshDB(t, pool)
	ctx := context.Background()
	// Simulate a pre-history Miniapp DB: tables exist, no history.
	if _, err := pool.Exec(ctx, `CREATE TABLE miniapp_legacy_probe (id INT PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DROP TABLE IF EXISTS miniapp_legacy_probe`) })
	reg := probeRegistry(t)
	if err := Verify(ctx, pool, reg); err == nil {
		t.Fatal("pre-history state VERIFIED (must refuse)")
	} else if !strings.Contains(err.Error(), "Baseline") {
		t.Fatalf("err = %v (want baseline direction)", err)
	}
}

func TestMigrateBaseline(t *testing.T) {
	pool := testPool(t)
	freshDB(t, pool)
	ctx := context.Background()
	reg := probeRegistry(t)
	// Unattested baseline refused.
	if err := Baseline(ctx, pool, reg, "fx", 1, "", ""); err == nil {
		t.Fatal("unattested baseline ACCEPTED")
	}
	if err := Baseline(ctx, pool, reg, "fx", 9, "op", "x"); err == nil {
		t.Fatal("unknown-target baseline ACCEPTED")
	}
	if err := Baseline(ctx, pool, reg, "fx", 1, "op-alice", "pre-history DB attested at v1"); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	// Second baseline over non-empty history refused.
	if err := Baseline(ctx, pool, reg, "fx", 1, "op-alice", "again"); err == nil {
		t.Fatal("re-baseline ACCEPTED")
	}
	// Upgrade path continues from the baseline: v2 applies.
	applied, err := Migrate(ctx, pool, reg)
	if err != nil {
		t.Fatal(err)
	}
	if len(applied) != 1 || applied[0].Version != 2 {
		t.Fatalf("applied = %+v (want v2 only)", applied)
	}
	var based bool
	if err := pool.QueryRow(ctx, `SELECT baselined FROM miniapp_schema_migrations
WHERE module = 'fx' AND version = 1`).Scan(&based); err != nil || !based {
		t.Fatalf("v1 baselined = %v", based)
	}
}

func TestMigrateFailureRollback(t *testing.T) {
	pool := testPool(t)
	freshDB(t, pool)
	ctx := context.Background()
	reg := mapRegistry(t, map[string]string{
		"000001_a.sql": "CREATE TABLE mig_probe_a (id INT PRIMARY KEY);",
		"000002_b.sql": "CREATE TABLE mig_probe_b (id INT PRIMARY KEY); INVALID SQL HERE;",
	})
	_, err := Migrate(ctx, pool, reg)
	if err == nil {
		t.Fatal("broken migration ACCEPTED")
	}
	// v1 committed (own tx), v2 fully rolled back: no table, no history row.
	var tables, history int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_name = 'mig_probe_b'`).Scan(&tables)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_schema_migrations WHERE module = 'fx' AND version = 2`).Scan(&history)
	if tables != 0 || history != 0 {
		t.Fatalf("partial v2 state: tables=%d history=%d", tables, history)
	}
	var v1 int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_schema_migrations WHERE module = 'fx' AND version = 1`).Scan(&v1)
	if v1 != 1 {
		t.Fatal("v1 should have committed")
	}
}

func TestMigrateUnknownApplied(t *testing.T) {
	pool := testPool(t)
	freshDB(t, pool)
	ctx := context.Background()
	reg := probeRegistry(t)
	if _, err := Migrate(ctx, pool, reg); err != nil {
		t.Fatal(err)
	}
	// A newer binary applied v3; this binary only knows v1–v2.
	if _, err := pool.Exec(ctx, `INSERT INTO miniapp_schema_migrations
(module, version, name, checksum) VALUES ('fx', 3, 'future', 'x')`); err != nil {
		t.Fatal(err)
	}
	if err := Verify(ctx, pool, reg); err == nil {
		t.Fatal("newer-DB state VERIFIED (must refuse)")
	} else if !strings.Contains(err.Error(), "too old") {
		t.Fatalf("err = %v", err)
	}
}

func TestManifestMatchesEmbedded(t *testing.T) {
	// Checked-in manifest pins the shipped migration contents:
	// any .sql edit/add/remove fails here until the manifest is
	// deliberately updated in the same diff (reviewable change).
	raw, err := os.ReadFile("manifest.json")
	if err != nil {
		t.Fatalf("manifest.json missing (checked-in pin required): %v", err)
	}
	var pinned []struct {
		Module  string `json:"module"`
		Version int    `json:"version"`
		Name    string `json:"name"`
		SHA256  string `json:"sha256"`
	}
	if err := json.Unmarshal(raw, &pinned); err != nil {
		t.Fatal(err)
	}
	reg, err := NewRegistry([]ModuleFS{
		{Module: "fx", FS: fx.MigrationFiles(), Dir: "migrations"},
		{Module: "execa", FS: execa.MigrationFiles(), Dir: "migrations"},
		{Module: "execb", FS: execb.MigrationFiles(), Dir: "migrations"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(pinned) != len(reg.Migrations) {
		t.Fatalf("manifest has %d entries, embedded has %d (update manifest.json deliberately)", len(pinned), len(reg.Migrations))
	}
	for i, p := range pinned {
		m := reg.Migrations[i]
		if p.Module != m.Module || p.Version != m.Version || p.Name != m.Name || p.SHA256 != m.Sum {
			t.Fatalf("entry %d: manifest %+v != embedded %s@%s", i, p, m.ID(), m.Sum)
		}
	}
}
