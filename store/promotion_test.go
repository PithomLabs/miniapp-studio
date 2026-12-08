package store_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

// promoWorld provisions two migrated scratch DBs (source +
// destination) on the test endpoint (Docker local gate or
// Neon T2 — same mechanics, both proven).
func promoWorld(t *testing.T) (src, dst *pgxpool.Pool) {
	t.Helper()
	src = migrateScratch(t, testdb.ScratchDSN(t))
	dst = migrateScratch(t, testdb.ScratchDSN(t))
	return src, dst
}

// seedPromo seeds the 7 SOS tables for tenant (tag-derived
// IDs keep tenants distinct; shapes mirror the dry-run
// seed, which stays untouched as V2P1-08 evidence).
func seedPromo(t *testing.T, pool *pgxpool.Pool, tenant, tag string) {
	t.Helper()
	ctx := context.Background()
	uuid := func(c byte) string {
		s := strings.Repeat(string([]byte{c}), 32)
		return s[0:8] + "-" + s[8:12] + "-4" + s[13:16] + "-8" + s[17:20] + "-" + s[20:32]
	}
	stmts := []string{
		fmt.Sprintf(`INSERT INTO studio.projects (tenant_id, id, name, workspace) VALUES ('%s', 'p-%s', 'P', '/w')`, tenant, tag),
		fmt.Sprintf(`INSERT INTO studio.intents (tenant_id, id, project_id, title, state, version, digest, idempotency_key)
			VALUES ('%s', 'i-%s', 'p-%s', 't', 'approved', 1, '%s', '%s')`, tenant, tag, tag, strings.Repeat("a", 64), uuid('1')),
		fmt.Sprintf(`INSERT INTO studio.plans (tenant_id, id, intent_id, version, plan_digest, state, idempotency_key)
			VALUES ('%s', 'pl-%s', 'i-%s', 1, '%s', 'proposed', '%s')`, tenant, tag, tag, strings.Repeat("b", 64), uuid('2')),
		fmt.Sprintf(`INSERT INTO studio.approval_requests (tenant_id, id, project_id, subject_type, subject_id, subject_digest, state, expires_at, idempotency_key)
			VALUES ('%s', '%s', 'p-%s', 'plan', 'pl-%s', '%s', 'pending', now() + interval '15 minutes', '%s')`,
			tenant, uuid('3'), tag, tag, strings.Repeat("b", 64), uuid('4')),
		fmt.Sprintf(`INSERT INTO studio.skill_versions (tenant_id, name, version, fingerprint, activated)
			VALUES ('%s', 'intent.extract', '1.0.0', 'sha256:x', true)`, tenant),
		fmt.Sprintf(`INSERT INTO studio.operators (tenant_id, binding_id, active) VALUES ('%s', 'op-1', true)`, tenant),
		fmt.Sprintf(`INSERT INTO studio.capability_grants (tenant_id, id, subject_type, subject_id, object, operations, state)
			VALUES ('%s', 'g-%s', 'operator', 'op-1', 'blob', ARRAY['read'], 'active')`, tenant, tag),
		fmt.Sprintf(`INSERT INTO studio.orch_budgets (tenant_id, scope, unit, ceiling, consumed)
			VALUES ('%s', 'plan', 'minor', 10000, 500)`, tenant),
	}
	for i, s := range stmts {
		if _, err := pool.Exec(ctx, s); err != nil {
			t.Fatalf("seed %d: %v", i, err)
		}
	}
}

// mustRev reads the live schema revision (never hardcoded —
// the pin is match-between-ends, not a magic number).
func mustRev(t *testing.T, pool *pgxpool.Pool) uint {
	t.Helper()
	rev, dirty, err := store.CurrentVersion(context.Background(), pool)
	if err != nil || dirty {
		t.Fatalf("rev = %d dirty=%v err=%v", rev, dirty, err)
	}
	return rev
}

func dstCount(t *testing.T, dst *pgxpool.Pool, table, tenant string) int {
	t.Helper()
	var n int
	if err := dst.QueryRow(context.Background(),
		fmt.Sprintf(`SELECT count(*) FROM %s WHERE tenant_id = $1`, table), tenant).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPromotionTablesPinned(t *testing.T) {
	// Structural: exactly the 7 SOS tables, dependency
	// order, no auth material — webauthn excluded by
	// allowlist (not denylist), never by accident.
	want := []string{
		"studio.projects", "studio.intents", "studio.plans",
		"studio.approval_requests", "studio.skill_versions",
		"studio.capability_grants", "studio.orch_budgets",
	}
	if len(store.PromotionTables) != len(want) {
		t.Fatalf("tables = %d (want %d)", len(store.PromotionTables), len(want))
	}
	for i, tbl := range store.PromotionTables {
		if tbl.Name != want[i] {
			t.Fatalf("tables[%d] = %s (want %s)", i, tbl.Name, want[i])
		}
		if len(tbl.PK) == 0 || len(tbl.Columns) == 0 {
			t.Fatalf("table %s lacks PK/columns pin", tbl.Name)
		}
	}
}

func TestPromotionBuildDeterministic(t *testing.T) {
	src, _ := promoWorld(t)
	seedPromo(t, src, "t-promo", "a")
	ctx := context.Background()
	dstRev := mustRev(t, src)
	m1, err := store.BuildPromotionManifest(ctx, src, "t-promo", dstRev, "idem-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	m2, err := store.BuildPromotionManifest(ctx, src, "t-promo", dstRev, "idem-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if m1.Digest != m2.Digest {
		t.Fatal("manifest digest unstable across rebuilds")
	}
	if len(m1.Scopes) != 7 {
		t.Fatalf("scopes = %d (want 7)", len(m1.Scopes))
	}
	for _, sc := range m1.Scopes {
		if sc.Count == 0 || sc.Checksum == "" || len(sc.IDs) != sc.Count {
			t.Fatalf("scope %+v meaningless", sc)
		}
	}
	if err := m1.VerifyDigest(); err != nil {
		t.Fatalf("fresh manifest rejected: %v", err)
	}
	tampered := m1
	tampered.Scopes[0].Count++
	if err := tampered.VerifyDigest(); err == nil {
		t.Fatal("tampered manifest verified (want refusal)")
	}
	// Unknown conflict policy refused at build.
	if _, err := store.BuildPromotionManifest(ctx, src, "t-promo", dstRev, "idem-2",
		map[string]string{"studio.projects": "merge-theirs"}); err == nil {
		t.Fatal("unknown conflict policy accepted (want refusal)")
	}
	// Schema revision mismatch refused at build.
	if _, err := store.BuildPromotionManifest(ctx, src, "t-promo", dstRev+1, "idem-3", nil); err == nil {
		t.Fatal("schema mismatch accepted (want refusal)")
	}
}

func TestPromotionPreflight(t *testing.T) {
	src, dst := promoWorld(t)
	seedPromo(t, src, "t-promo", "a")
	ctx := context.Background()
	man, err := store.BuildPromotionManifest(ctx, src, "t-promo", mustRev(t, src), "idem-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	// Empty dest: green.
	if err := store.PreflightPromotion(ctx, dst, "t-promo", man); err != nil {
		t.Fatalf("empty-dest preflight: %v", err)
	}
	// Foreign row under refuse: conflict abort, dest untouched.
	if _, err := dst.Exec(ctx, `INSERT INTO studio.projects (tenant_id, id, name, workspace)
		VALUES ('t-promo', 'p-foreign', 'F', '/f')`); err != nil {
		t.Fatal(err)
	}
	if err := store.PreflightPromotion(ctx, dst, "t-promo", man); err == nil {
		t.Fatal("foreign row passed preflight (want conflict abort)")
	}
	if n := dstCount(t, dst, "studio.projects", "t-promo"); n != 1 {
		t.Fatalf("preflight mutated dest (count=%d)", n)
	}
	// Unmigrated dest refuses (schema match, not just policy).
	rawPool, err := store.NewPool(ctx, testdb.ScratchDSN(t), 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(rawPool.Close)
	if err := store.PreflightPromotion(ctx, rawPool, "t-promo", man); err == nil {
		t.Fatal("unmigrated dest passed preflight (want schema refusal)")
	}
}

func TestPromotionImportIdempotent(t *testing.T) {
	src, dst := promoWorld(t)
	seedPromo(t, src, "t-promo", "a")
	ctx := context.Background()
	man, err := store.BuildPromotionManifest(ctx, src, "t-promo", mustRev(t, src), "idem-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.PreflightPromotion(ctx, dst, "t-promo", man); err != nil {
		t.Fatal(err)
	}
	n1, err := store.ImportPromotion(ctx, src, dst, "t-promo", man, nil)
	if err != nil {
		t.Fatal(err)
	}
	if n1 != 7 {
		t.Fatalf("imported = %d rows (want 7: one per table)", n1)
	}
	if err := store.VerifyPromotion(ctx, dst, "t-promo", man); err != nil {
		t.Fatalf("verify after import: %v", err)
	}
	// Re-run converges: zero new rows, verify still green.
	n2, err := store.ImportPromotion(ctx, src, dst, "t-promo", man, nil)
	if err != nil {
		t.Fatal(err)
	}
	if n2 != 0 {
		t.Fatalf("re-import added %d rows (want 0 — never duplicates)", n2)
	}
	if err := store.VerifyPromotion(ctx, dst, "t-promo", man); err != nil {
		t.Fatalf("verify after re-import: %v", err)
	}
}

func TestPromotionResumeAfterInterruption(t *testing.T) {
	src, dst := promoWorld(t)
	seedPromo(t, src, "t-promo", "a")
	ctx := context.Background()
	man, err := store.BuildPromotionManifest(ctx, src, "t-promo", mustRev(t, src), "idem-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	// Crash after the 2nd table (fault hook).
	var done int
	hooks := &store.ImportHooks{AfterTable: func(table string) error {
		done++
		if done == 2 {
			return fmt.Errorf("injected crash after %s", table)
		}
		return nil
	}}
	if _, err := store.ImportPromotion(ctx, src, dst, "t-promo", man, hooks); err == nil {
		t.Fatal("injected crash swallowed (want error)")
	}
	// Resume converges: no dupes, exact counts, verify green.
	n, err := store.ImportPromotion(ctx, src, dst, "t-promo", man, nil)
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 {
		t.Fatalf("resume imported %d rows (want 5: the remaining tables)", n)
	}
	if err := store.VerifyPromotion(ctx, dst, "t-promo", man); err != nil {
		t.Fatalf("verify after resume: %v", err)
	}
	for _, tbl := range store.PromotionTables {
		if n := dstCount(t, dst, tbl.Name, "t-promo"); n != 1 {
			t.Fatalf("%s count = %d (want exactly 1 — no dupes)", tbl.Name, n)
		}
	}
}

func TestPromotionChecksumMismatch(t *testing.T) {
	src, dst := promoWorld(t)
	seedPromo(t, src, "t-promo", "a")
	ctx := context.Background()
	man, err := store.BuildPromotionManifest(ctx, src, "t-promo", mustRev(t, src), "idem-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.ImportPromotion(ctx, src, dst, "t-promo", man, nil); err != nil {
		t.Fatal(err)
	}
	// Tamper one dest row post-import.
	if _, err := dst.Exec(ctx, `UPDATE studio.intents SET title = 'tampered' WHERE tenant_id = 't-promo'`); err != nil {
		t.Fatal(err)
	}
	if err := store.VerifyPromotion(ctx, dst, "t-promo", man); err == nil {
		t.Fatal("tampered dest verified (want checksum refusal — never partial)")
	}
}

func TestPromotionConflictPolicies(t *testing.T) {
	ctx := context.Background()
	// keep-destination: dest extras tolerated + intact.
	src, dst := promoWorld(t)
	seedPromo(t, src, "t-promo", "a")
	if _, err := dst.Exec(ctx, `INSERT INTO studio.projects (tenant_id, id, name, workspace)
		VALUES ('t-promo', 'p-keep', 'KEEP', '/k')`); err != nil {
		t.Fatal(err)
	}
	man, err := store.BuildPromotionManifest(ctx, src, "t-promo", mustRev(t, src), "idem-keep",
		map[string]string{"studio.projects": store.ConflictKeepDestination})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.PreflightPromotion(ctx, dst, "t-promo", man); err != nil {
		t.Fatalf("keep preflight: %v", err)
	}
	if _, err := store.ImportPromotion(ctx, src, dst, "t-promo", man, nil); err != nil {
		t.Fatal(err)
	}
	if err := store.VerifyPromotion(ctx, dst, "t-promo", man); err != nil {
		t.Fatalf("keep verify: %v", err)
	}
	if n := dstCount(t, dst, "studio.projects", "t-promo"); n != 2 {
		t.Fatalf("projects = %d (want source + kept extra)", n)
	}
	// take-source: dest row overwritten + recorded.
	src2, dst2 := promoWorld(t)
	seedPromo(t, src2, "t-promo", "a")
	if _, err := dst2.Exec(ctx, `INSERT INTO studio.projects (tenant_id, id, name, workspace)
		VALUES ('t-promo', 'p-a', 'STALE', '/s')`); err != nil {
		t.Fatal(err)
	}
	man2, err := store.BuildPromotionManifest(ctx, src2, "t-promo", mustRev(t, src2), "idem-take",
		map[string]string{"studio.projects": store.ConflictTakeSource})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.ImportPromotion(ctx, src2, dst2, "t-promo", man2, nil); err != nil {
		t.Fatal(err)
	}
	if err := store.VerifyPromotion(ctx, dst2, "t-promo", man2); err != nil {
		t.Fatalf("take verify: %v", err)
	}
	var name string
	if err := dst2.QueryRow(ctx, `SELECT name FROM studio.projects WHERE tenant_id = 't-promo' AND id = 'p-a'`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "P" {
		t.Fatalf("row not overwritten (name=%q)", name)
	}
	overwritten, err := store.PromotionOverwrites(ctx, dst2, "t-promo", "idem-take")
	if err != nil {
		t.Fatal(err)
	}
	if len(overwritten) != 1 {
		t.Fatalf("overwritten audit = %v (want the 1 replaced row)", overwritten)
	}
}

func TestPromotionConcurrentFreeze(t *testing.T) {
	src, _ := promoWorld(t)
	ctx := context.Background()
	release, err := store.FreezePromotion(ctx, src, "t-promo")
	if err != nil {
		t.Fatal(err)
	}
	// A second holder (or any cooperating writer) is fenced.
	if err := store.CheckPromotionFreeze(ctx, src, "t-promo"); err == nil {
		release()
		t.Fatal("freeze not held (want fenced)")
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if _, err := store.FreezePromotion(ctx, src, "t-promo"); err == nil {
			t.Error("concurrent freeze acquired (want fenced)")
		}
	}()
	wg.Wait()
	release()
	if err := store.CheckPromotionFreeze(ctx, src, "t-promo"); err != nil {
		t.Fatalf("freeze stuck after release: %v", err)
	}
}

func TestPromotionExcludesWebauthn(t *testing.T) {
	src, dst := promoWorld(t)
	seedPromo(t, src, "t-promo", "a")
	ctx := context.Background()
	if _, err := src.Exec(ctx, `INSERT INTO studio.webauthn_credentials
		(tenant_id, credential_id, owner_binding, public_x, public_y)
		VALUES ('t-promo', 'cred-1', 'op-1', 'x', 'y')`); err != nil {
		t.Fatal(err)
	}
	_, err := store.RunPromotion(ctx, src, dst, "t-promo", "idem-1", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if n := dstCount(t, dst, "studio.webauthn_credentials", "t-promo"); n != 0 {
		t.Fatalf("auth material traveled (count=%d)", n)
	}
}

func TestPromotionTenantIsolation(t *testing.T) {
	src, dst := promoWorld(t)
	seedPromo(t, src, "t-a", "a")
	seedPromo(t, src, "t-b", "b")
	ctx := context.Background()
	if _, err := store.RunPromotion(ctx, src, dst, "t-a", "idem-1", nil, false); err != nil {
		t.Fatal(err)
	}
	for _, tbl := range store.PromotionTables {
		if n := dstCount(t, dst, tbl.Name, "t-b"); n != 0 {
			t.Fatalf("%s leaked tenant B rows (%d)", tbl.Name, n)
		}
		if n := dstCount(t, dst, tbl.Name, "t-a"); n != 1 {
			t.Fatalf("%s tenant A count = %d (want 1)", tbl.Name, n)
		}
	}
}

func TestPromotionRehearsalDocker(t *testing.T) {
	// THE governed-path rehearsal (Docker leg): freeze held
	// across the window, interruption injected + resumed,
	// checksums + FK + counts green, record done.
	src, dst := promoWorld(t)
	seedPromo(t, src, "t-promo", "a")
	ctx := context.Background()
	var sawFreeze bool
	var crashed bool
	hooks := &store.ImportHooks{AfterTable: func(table string) error {
		if err := store.CheckPromotionFreeze(ctx, src, "t-promo"); err == nil {
			t.Errorf("freeze not held during import of %s", table)
		} else {
			sawFreeze = true
		}
		if !crashed {
			crashed = true
			return fmt.Errorf("injected rehearsal crash")
		}
		return nil
	}}
	_, err := store.RunPromotionHooks(ctx, src, dst, "t-promo", "idem-rehearse", nil, true, hooks)
	if err == nil {
		t.Fatal("injected crash swallowed (want error)")
	}
	man, err := store.RunPromotion(ctx, src, dst, "t-promo", "idem-rehearse", nil, true)
	if err != nil {
		t.Fatalf("resume run: %v", err)
	}
	if !sawFreeze {
		t.Fatal("freeze window never observed during import")
	}
	status, err := store.PromotionStatus(ctx, dst, "t-promo", "idem-rehearse")
	if err != nil || status != "done" {
		t.Fatalf("promotion record = %q %v (want done)", status, err)
	}
	if err := store.VerifyPromotion(ctx, dst, "t-promo", man); err != nil {
		t.Fatalf("final verify: %v", err)
	}
}

func TestPromotionRehearsalNeon(t *testing.T) {
	// T2 hosted leg: identical rehearsal on a disposable Neon
	// branch. Skips honestly without a Neon binding (owner-
	// terminal narrow suite); REFUSES production branches
	// mechanically (never an unproven cutover surface).
	pol, err := dbenv.PolicyFromEnv()
	if err != nil {
		t.Skipf("T2: Neon rehearsal needs a bound branch: %v", err)
	}
	if pol.IsLocalTest() {
		t.Skip("T2: Neon rehearsal needs a Neon (not local-test) policy")
	}
	if err := dbenv.RefuseProductionBranch(pol); err != nil {
		t.Fatalf("refusing non-disposable branch: %v", err)
	}
	src, dst := promoWorld(t)
	seedPromo(t, src, "t-promo", "a")
	ctx := context.Background()
	man, err := store.RunPromotion(ctx, src, dst, "t-promo", "idem-neon", nil, true)
	if err != nil {
		t.Fatalf("neon rehearsal: %v", err)
	}
	if err := store.VerifyPromotion(ctx, dst, "t-promo", man); err != nil {
		t.Fatalf("neon final verify: %v", err)
	}
}
