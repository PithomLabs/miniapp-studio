package store_test

// Promotion dry-run prototype (plan2 V2P1-08): manifest build
// + verify mechanics ONLY — never cited as cutover evidence
// (R3). A test file deliberately: proof tooling must never
// look like shipped product (V2P0-04 precedent); V2P3-03
// promotes this into the real governed operator.
//
// Flow: two disposable Neon run DBs (source seeded with SOS
// rows, destination empty-but-migrated). Build the ADR-0012
// manifest from source, verify against destination, and
// prove zero cutover (destination holds zero SOS rows
// after). Declared-hosted (T2:): needs the bound branch.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

// dryRunTables are the SOS authority tables the manifest
// covers, in dependency order. webauthn_credentials is
// DELIBERATELY excluded (auth material never travels in a
// manifest); anything secret-bearing is out by construction.
var dryRunTables = []struct {
	table string
	pk    string // tenant-scoped PK columns after tenant_id
}{
	{"studio.projects", "id"},
	{"studio.intents", "id"},
	{"studio.plans", "id"},
	{"studio.approval_requests", "id"},
	{"studio.skill_versions", "name, version"},
	{"studio.capability_grants", "id"},
	{"studio.orch_budgets", "scope, unit"},
}

type dryScope struct {
	Table    string   `json:"table"`
	IDs      []string `json:"stable_ids"`
	Count    int      `json:"count"`
	Checksum string   `json:"checksum"`
}

type dryManifest struct {
	Version      string     `json:"manifest_version"`
	SourceRev    uint       `json:"source_schema_revision"`
	DestRev      uint       `json:"dest_schema_revision"`
	Scopes       []dryScope `json:"scopes"`
	IdemKeys     []string   `json:"idem_keys"`
	Conflicts    string     `json:"conflict_policy"`
	CutoverEmpty bool       `json:"cutover_freeze_empty"`
}

func migrateScratch(t *testing.T, dsn string) *pgxpool.Pool {
	t.Helper()
	pool, err := migrateScratchE(t, dsn)
	if err != nil {
		t.Fatal(err)
	}
	return pool
}

// migrateScratchE is the goroutine-safe form (no t.Fatal off
// the test goroutine; cleanup registered by the caller path).
// Note: t.Cleanup from a non-test goroutine is allowed —
// cleanup funcs run at test end regardless of registrar.
func migrateScratchE(t *testing.T, dsn string) (*pgxpool.Pool, error) {
	t.Helper()
	ctx := context.Background()
	testdb.FrameworkBaseline(t, dsn)
	pool, err := store.NewPool(ctx, dsn, 0)
	if err != nil {
		return nil, err
	}
	t.Cleanup(pool.Close)
	if err := store.MigrateOnce(ctx, dsn, testdb.Policy(t)); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	if err := dbenv.GrantTestPrivileges(ctx, pool); err != nil {
		return nil, fmt.Errorf("grants: %w", err)
	}
	return pool, nil
}

func seedDrySource(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	stmts := []string{
		`INSERT INTO studio.projects (tenant_id, id, name, workspace) VALUES ('t-dry', 'p-dry', 'P', '/w')`,
		`INSERT INTO studio.intents (tenant_id, id, project_id, title, state, version, digest, idempotency_key)
			VALUES ('t-dry', 'i-dry', 'p-dry', 't', 'approved', 1, '` + strings.Repeat("a", 64) + `', '11111111-1111-4111-8111-111111111111')`,
		`INSERT INTO studio.plans (tenant_id, id, intent_id, version, plan_digest, state, idempotency_key)
			VALUES ('t-dry', 'pl-dry', 'i-dry', 1, '` + strings.Repeat("b", 64) + `', 'proposed', '22222222-2222-4222-8222-222222222222')`,
		`INSERT INTO studio.approval_requests (tenant_id, id, project_id, subject_type, subject_id, subject_digest, state, expires_at, idempotency_key)
			VALUES ('t-dry', '33333333-3333-4333-8333-333333333333', 'p-dry', 'plan', 'pl-dry', '` + strings.Repeat("b", 64) + `', 'pending', now() + interval '15 minutes', '44444444-4444-4444-8444-444444444444')`,
		`INSERT INTO studio.skill_versions (tenant_id, name, version, fingerprint, activated)
			VALUES ('t-dry', 'intent.extract', '1.0.0', 'sha256:x', true)`,
		`INSERT INTO studio.operators (tenant_id, binding_id, active) VALUES ('t-dry', 'op-1', true)`,
		`INSERT INTO studio.capability_grants (tenant_id, id, subject_type, subject_id, object, operations, state)
			VALUES ('t-dry', 'g-dry', 'operator', 'op-1', 'blob', ARRAY['read'], 'active')`,
		`INSERT INTO studio.orch_budgets (tenant_id, scope, unit, ceiling, consumed)
			VALUES ('t-dry', 'plan', 'minor', 10000, 500)`,
	}
	for i, s := range stmts {
		if _, err := pool.Exec(ctx, s); err != nil {
			t.Fatalf("seed %d: %v", i, err)
		}
	}
}

func schemaRev(t *testing.T, pool *pgxpool.Pool) uint {
	t.Helper()
	version, dirty, err := store.CurrentVersion(context.Background(), pool)
	if err != nil {
		t.Fatal(err)
	}
	if dirty {
		t.Fatal("schema dirty")
	}
	return version
}

func buildScope(t *testing.T, pool *pgxpool.Pool, table, pk string) dryScope {
	t.Helper()
	ctx := context.Background()
	// Canonical row bytes: to_jsonb in table column order,
	// rows ordered by PK. Stable across reads by construction.
	q := fmt.Sprintf(`SELECT to_jsonb(t.*)::text FROM %s t WHERE tenant_id = 't-dry' ORDER BY %s`, table,
		strings.Join(strings.Split(pk, ", "), ", "))
	rows, err := pool.Query(ctx, q)
	if err != nil {
		t.Fatalf("scope %s: %v", table, err)
	}
	defer rows.Close()
	h := sha256.New()
	var ids []string
	count := 0
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(raw), &obj); err != nil {
			t.Fatal(err)
		}
		idParts := []string{}
		for _, col := range strings.Split(pk, ", ") {
			idParts = append(idParts, fmt.Sprintf("%v", obj[strings.TrimSpace(col)]))
		}
		ids = append(ids, strings.Join(idParts, "|"))
		h.Write([]byte(raw))
		h.Write([]byte{0})
		count++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if ids == nil {
		ids = []string{}
	}
	return dryScope{Table: table, IDs: ids, Count: count, Checksum: "sha256:" + hex.EncodeToString(h.Sum(nil))}
}

func TestPromotionDryRunDB(t *testing.T) {
	pol, err := dbenv.PolicyFromEnv()
	if err != nil {
		t.Skipf("T2: dry-run needs a bound Neon branch: %v", err)
	}
	if pol.IsLocalTest() {
		t.Skip("T2: dry-run needs a Neon (not local-test) policy")
	}
	ctx := context.Background()
	// Source and destination provision concurrently: two full
	// migration chains over the hosted link exceed the suite
	// timeout sequentially, and the databases are independent.
	srcDSN, dstDSN := testdb.ScratchDSN(t), testdb.ScratchDSN(t)
	var src, dst *pgxpool.Pool
	var wg sync.WaitGroup
	errs := make([]error, 2)
	wg.Add(2)
	go func() { defer wg.Done(); src, errs[0] = migrateScratchE(t, srcDSN) }()
	go func() { defer wg.Done(); dst, errs[1] = migrateScratchE(t, dstDSN) }()
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatalf("provision: %v", err)
		}
	}
	seedDrySource(t, src)

	// BUILD: manifest from source.
	srcRev := schemaRev(t, src)
	dstRev := schemaRev(t, dst)
	if srcRev != dstRev {
		t.Fatalf("schema rev %d vs %d: refuse (must match both ends)", srcRev, dstRev)
	}
	man := dryManifest{
		Version: "studio-promotion/v1", SourceRev: srcRev, DestRev: dstRev,
		Conflicts: "abort", CutoverEmpty: true,
		IdemKeys: []string{"55555555-5555-4555-8555-555555555555"},
	}
	for _, tbl := range dryRunTables {
		man.Scopes = append(man.Scopes, buildScope(t, src, tbl.table, tbl.pk))
	}
	// Every scope carries rows (the seed must be meaningful).
	for _, sc := range man.Scopes {
		if sc.Count == 0 {
			t.Fatalf("scope %s empty: seed or scope query broken", sc.Table)
		}
	}
	// Determinism: rebuild and compare checksums.
	for i, tbl := range dryRunTables {
		again := buildScope(t, src, tbl.table, tbl.pk)
		if again.Checksum != man.Scopes[i].Checksum {
			t.Fatalf("scope %s checksum unstable", tbl.table)
		}
	}
	raw, _ := json.MarshalIndent(man, "", "  ")
	t.Logf("dry-run manifest:\n%s", raw)

	// VERIFY against destination (reads only): destination must
	// not already hold tenant rows (conflict policy abort).
	for _, sc := range man.Scopes {
		var n int
		if err := dst.QueryRow(ctx, fmt.Sprintf(
			`SELECT count(*) FROM %s WHERE tenant_id = 't-dry'`, sc.Table)).Scan(&n); err != nil {
			t.Fatalf("verify %s: %v", sc.Table, err)
		}
		if n != 0 {
			t.Fatalf("verify %s: destination holds %d rows (conflict: abort)", sc.Table, n)
		}
	}
	// FK expectations inside the manifest, resolved from the
	// manifest's own stable-id sets (not by trusting source):
	// every plan intent_id ∈ intent IDs, every intent
	// project_id ∈ project IDs, every approval subject
	// digest matches a pinned plan/intent digest.
	ids := map[string]map[string]bool{}
	for _, sc := range man.Scopes {
		set := map[string]bool{}
		for _, id := range sc.IDs {
			set[id] = true
		}
		ids[sc.Table] = set
	}
	var planIntent, intentProject, apprDigest, apprType, apprSubject string
	if err := src.QueryRow(ctx, `SELECT intent_id FROM studio.plans WHERE tenant_id = 't-dry' AND id = 'pl-dry'`).Scan(&planIntent); err != nil {
		t.Fatal(err)
	}
	if !ids["studio.intents"][planIntent] {
		t.Fatalf("plan intent %q missing from manifest", planIntent)
	}
	if err := src.QueryRow(ctx, `SELECT project_id FROM studio.intents WHERE tenant_id = 't-dry' AND id = 'i-dry'`).Scan(&intentProject); err != nil {
		t.Fatal(err)
	}
	if !ids["studio.projects"][intentProject] {
		t.Fatalf("intent project %q missing from manifest", intentProject)
	}
	if err := src.QueryRow(ctx, `SELECT subject_type, subject_id, subject_digest FROM studio.approval_requests WHERE tenant_id = 't-dry'`).Scan(&apprType, &apprSubject, &apprDigest); err != nil {
		t.Fatal(err)
	}
	var liveDigest string
	q := `SELECT plan_digest FROM studio.plans WHERE tenant_id = 't-dry' AND id = $1`
	if apprType == "intent" {
		q = `SELECT digest FROM studio.intents WHERE tenant_id = 't-dry' AND id = $1`
	}
	if err := src.QueryRow(ctx, q, apprSubject).Scan(&liveDigest); err != nil || liveDigest != apprDigest {
		t.Fatalf("approval subject digest mismatch (err=%v)", err)
	}

	// ZERO CUTOVER: destination holds zero SOS rows after verify.
	for _, tbl := range dryRunTables {
		var n int
		if err := dst.QueryRow(ctx, fmt.Sprintf(
			`SELECT count(*) FROM %s`, tbl.table)).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("CUTOVER: destination %s holds %d rows", tbl.table, n)
		}
	}
	t.Log("dry-run PASS: manifest built + verified, zero rows moved (mechanics only, never cutover evidence)")
}
