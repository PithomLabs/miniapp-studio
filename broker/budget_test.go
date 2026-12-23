package broker

// Hard-budget store tests (G1-04): caps pause, absence is unbounded,
// spend accrues, tenants separate. DB legs (RunDSN skips honestly
// without a binding).

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/pgutil"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

func budgetPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	dsn := testdb.RunDSN(t)
	owner, err := pgutil.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	t.Cleanup(owner.Close)
	if err := MigrateOnce(ctx, dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return owner
}

func TestBudgetAbsentIsUnbounded(t *testing.T) {
	owner := budgetPool(t)
	ctx := context.Background()
	if err := CheckBudget(ctx, owner, "tenant-a", "no-such-scope"); err != nil {
		t.Fatalf("absent scope refused: %v", err)
	}
	if _, exists, err := GetBudget(ctx, owner, "tenant-a", "no-such-scope"); err != nil || exists {
		t.Fatalf("absent = %v, %v", exists, err)
	}
	// Spend against an unbounded scope tracks nothing (no surprise row).
	if err := RecordSpend(ctx, owner, "tenant-a", "no-such-scope", 50); err != nil {
		t.Fatal(err)
	}
	if _, exists, err := GetBudget(ctx, owner, "tenant-a", "no-such-scope"); err != nil || exists {
		t.Fatalf("spend created a row: %v, %v", exists, err)
	}
}

func TestBudgetCapPauses(t *testing.T) {
	owner := budgetPool(t)
	ctx := context.Background()
	ten, scope := "tenant-a", "cap-scope-1"
	if err := SetBudget(ctx, owner, ten, scope, 100); err != nil {
		t.Fatal(err)
	}
	if err := CheckBudget(ctx, owner, ten, scope); err != nil {
		t.Fatalf("funded refused: %v", err)
	}
	if err := RecordSpend(ctx, owner, ten, scope, 60); err != nil {
		t.Fatal(err)
	}
	if err := CheckBudget(ctx, owner, ten, scope); err != nil {
		t.Fatalf("partially spent refused: %v", err)
	}
	if err := RecordSpend(ctx, owner, ten, scope, 40); err != nil {
		t.Fatal(err)
	}
	if err := CheckBudget(ctx, owner, ten, scope); !IsBudgetExhausted(err) {
		t.Fatalf("exhausted passed: %v", err)
	}
	b, exists, err := GetBudget(ctx, owner, ten, scope)
	if err != nil || !exists || b.CapMinor != 100 || b.SpentMinor != 100 {
		t.Fatalf("budget = %+v, %v, %v", b, exists, err)
	}
	// Raising the cap unpauses (spend kept).
	if err := SetBudget(ctx, owner, ten, scope, 150); err != nil {
		t.Fatal(err)
	}
	if err := CheckBudget(ctx, owner, ten, scope); err != nil {
		t.Fatalf("raised cap refused: %v", err)
	}
}

func TestBudgetTenantsSeparate(t *testing.T) {
	owner := budgetPool(t)
	ctx := context.Background()
	if err := SetBudget(ctx, owner, "tenant-a", "shared-scope", 10); err != nil {
		t.Fatal(err)
	}
	if err := RecordSpend(ctx, owner, "tenant-a", "shared-scope", 10); err != nil {
		t.Fatal(err)
	}
	if err := CheckBudget(ctx, owner, "tenant-a", "shared-scope"); !IsBudgetExhausted(err) {
		t.Fatal("tenant-a should be exhausted")
	}
	// Same scope, other tenant: untouched (absent = unbounded).
	if err := CheckBudget(ctx, owner, "tenant-b", "shared-scope"); err != nil {
		t.Fatalf("tenant-b refused: %v", err)
	}
}

func TestBudgetNegativeRefusals(t *testing.T) {
	owner := budgetPool(t)
	ctx := context.Background()
	if err := SetBudget(ctx, owner, "tenant-a", "neg", -1); err == nil {
		t.Fatal("negative cap accepted")
	}
	if err := SetBudget(ctx, owner, "", "neg", 10); err == nil {
		t.Fatal("empty tenant accepted")
	}
	if err := RecordSpend(ctx, owner, "tenant-a", "neg", -5); err == nil {
		t.Fatal("negative spend accepted")
	}
	// Zero spend is a no-op (never an error, never a row).
	if err := RecordSpend(ctx, owner, "tenant-a", "neg-zero", 0); err != nil {
		t.Fatal(err)
	}
	if _, exists, err := GetBudget(ctx, owner, "tenant-a", "neg-zero"); err != nil || exists {
		t.Fatalf("zero spend created a row: %v", exists)
	}
}

// TestBudgetSettlementResults pins AR-01: a repeated settlement is a reported
// no-op only for the same amount; a different amount conflicts, and a repeated
// release is a reported no-op.
func TestBudgetSettlementResults(t *testing.T) {
	owner := budgetPool(t)
	ctx := context.Background()
	const tenant, scope = "tenant-settlement", "scope-settlement"
	if err := SetBudget(ctx, owner, tenant, scope, 100); err != nil {
		t.Fatal(err)
	}
	const id = "res-settle"
	if _, err := Reserve(ctx, owner, tenant, scope, id, 40); err != nil {
		t.Fatal(err)
	}
	res, err := SettleResult(ctx, owner, tenant, id, 25)
	if err != nil || res.Already || res.ActualMinor != 25 {
		t.Fatalf("first settle = %+v, %v", res, err)
	}
	res, err = SettleResult(ctx, owner, tenant, id, 25)
	if err != nil || !res.Already || res.ActualMinor != 25 {
		t.Fatalf("same-amount re-settle = %+v, %v (want Already)", res, err)
	}
	if _, err := SettleResult(ctx, owner, tenant, id, 10); err == nil {
		t.Fatal("different-amount re-settle ACCEPTED")
	}
	if _, err := Reserve(ctx, owner, tenant, scope, "res-release", 10); err != nil {
		t.Fatal(err)
	}
	rel, err := ReleaseResult(ctx, owner, tenant, "res-release")
	if err != nil || rel.Already {
		t.Fatalf("first release = %+v, %v", rel, err)
	}
	rel, err = ReleaseResult(ctx, owner, tenant, "res-release")
	if err != nil || !rel.Already {
		t.Fatalf("second release = %+v, %v (want Already)", rel, err)
	}
}

// TestBudgetConcurrency pins AR-13: concurrent reserves never oversubscribe
// the cap, and concurrent settlements of one reservation produce exactly one
// real settlement (the rest are reported no-ops).
func TestBudgetConcurrency(t *testing.T) {
	owner := budgetPool(t)
	ctx := context.Background()
	const tenant, scope = "tenant-conc", "scope-conc"
	if err := SetBudget(ctx, owner, tenant, scope, 100); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var granted int32
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := Reserve(ctx, owner, tenant, scope, fmt.Sprintf("res-%d", i), 20); err == nil {
				atomic.AddInt32(&granted, 1)
			}
		}(i)
	}
	wg.Wait()
	if granted != 5 {
		t.Fatalf("concurrent reserves granted = %d, want 5 (cap 100 / 20)", granted)
	}

	var id string
	if err := owner.QueryRow(ctx, `SELECT reservation_id FROM studio.broker_budget_reservations
WHERE tenant_id = $1 AND state = 'reserved' ORDER BY reservation_id LIMIT 1`, tenant).Scan(&id); err != nil {
		t.Fatal(err)
	}
	var real int32
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := SettleResult(ctx, owner, tenant, id, 20)
			if err == nil && !res.Already {
				atomic.AddInt32(&real, 1)
			}
		}()
	}
	wg.Wait()
	if real != 1 {
		t.Fatalf("real settlements = %d, want exactly 1", real)
	}
}

// TestBudgetReholdAfterRelease pins AR-10: a released hold is a proven
// no-send, so a crash-adopted retry of the same try identity may hold again;
// a settled one still refuses.
func TestBudgetReholdAfterRelease(t *testing.T) {
	owner := budgetPool(t)
	ctx := context.Background()
	const tenant, scope, id = "tenant-rehold", "scope-rehold", "res-rehold"
	if err := SetBudget(ctx, owner, tenant, scope, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := Reserve(ctx, owner, tenant, scope, id, 40); err != nil {
		t.Fatal(err)
	}
	if err := Release(ctx, owner, tenant, id); err != nil {
		t.Fatal(err)
	}
	res, err := Reserve(ctx, owner, tenant, scope, id, 30)
	if err != nil || res.AmountMinor != 30 {
		t.Fatalf("re-hold = %+v, %v; want amount 30", res, err)
	}
	var reserved int64
	if err := owner.QueryRow(ctx, `SELECT reserved_minor FROM studio.broker_budgets
WHERE tenant_id = $1 AND scope = $2`, tenant, scope).Scan(&reserved); err != nil {
		t.Fatal(err)
	}
	if reserved != 30 {
		t.Fatalf("reserved_minor = %d, want 30 after re-hold", reserved)
	}
	if err := Settle(ctx, owner, tenant, id, 10); err != nil {
		t.Fatal(err)
	}
	if _, err := Reserve(ctx, owner, tenant, scope, id, 10); err == nil {
		t.Fatal("re-hold of a settled reservation ACCEPTED")
	}
}

// TestSettlementPerEffectIdentityDB is the R25-01 reproduction: two
// reservations belonging to ONE effect must never both convert to spend.
// Today the broker has no per-effect settlement identity, so any interleaving
// settles both and double-charges the budget.
func TestSettlementPerEffectIdentityDB(t *testing.T) {
	owner := budgetPool(t)
	ctx := context.Background()
	const tenant, scope = "settle-identity", "settle-scope"
	for _, q := range []string{
		`DELETE FROM studio.broker_budget_reservations WHERE tenant_id = $1`,
		`DELETE FROM studio.broker_budgets WHERE tenant_id = $1`,
	} {
		if _, err := owner.Exec(ctx, q, tenant); err != nil {
			t.Fatal(err)
		}
	}
	if err := SetBudget(ctx, owner, tenant, scope, 1000); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"eff-1/attempt-1/try-1", "eff-1/attempt-2/try-1"} {
		if _, err := Reserve(ctx, owner, tenant, scope, id, 100); err != nil {
			t.Fatal(err)
		}
	}
	// Concurrent settlement of the two holds of the same effect.
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	start := make(chan struct{})
	for _, id := range []string{"eff-1/attempt-1/try-1", "eff-1/attempt-2/try-1"} {
		id := id
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start // same-round barrier
			_, err := SettleResultForEffect(ctx, owner, tenant, id, "effect-1", 40)
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	settled := 0
	for err := range errs {
		if err == nil {
			settled++
			continue
		}
		if !errors.Is(err, ErrEffectAlreadySettled) {
			t.Fatalf("loser err = %v, want ErrEffectAlreadySettled", err)
		}
	}
	var spent, reserved int64
	if err := owner.QueryRow(ctx, `SELECT spent_minor, reserved_minor FROM studio.broker_budgets
WHERE tenant_id = $1 AND scope = $2`, tenant, scope).Scan(&spent, &reserved); err != nil {
		t.Fatal(err)
	}
	if settled != 1 || spent != 40 || reserved != 100 {
		t.Fatalf("settled=%d spent=%d reserved=%d, want exactly one settlement, spent 40, one hold still reserved",
			settled, spent, reserved)
	}
	// Whichever hold is still reserved is refused by the same identity (the
	// concurrent winner is nondeterministic).
	refused := 0
	for _, id := range []string{"eff-1/attempt-1/try-1", "eff-1/attempt-2/try-1"} {
		if _, err := SettleResultForEffect(ctx, owner, tenant, id, "effect-1", 40); errors.Is(err, ErrEffectAlreadySettled) {
			refused++
		}
	}
	if refused != 1 {
		t.Fatalf("duplicate refusals = %d, want 1", refused)
	}
	if err := owner.QueryRow(ctx, `SELECT spent_minor FROM studio.broker_budgets
WHERE tenant_id = $1 AND scope = $2`, tenant, scope).Scan(&spent); err != nil || spent != 40 {
		t.Fatalf("spent after duplicate = %d, %v (want 40)", spent, err)
	}
}

// TestReserveCapRaceDB: concurrent reservations never oversubscribe the cap
// (the budget row lock is the authority). Exactly floor(cap/amount) win.
func TestReserveCapRaceDB(t *testing.T) {
	owner := budgetPool(t)
	ctx := context.Background()
	const tenant, scope = "cap-race", "cap-scope"
	for _, q := range []string{
		`DELETE FROM studio.broker_budget_reservations WHERE tenant_id = $1`,
		`DELETE FROM studio.broker_budgets WHERE tenant_id = $1`,
	} {
		if _, err := owner.Exec(ctx, q, tenant); err != nil {
			t.Fatal(err)
		}
	}
	if err := SetBudget(ctx, owner, tenant, scope, 100); err != nil {
		t.Fatal(err)
	}
	const n = 8
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := Reserve(ctx, owner, tenant, scope, fmt.Sprintf("race-%d", i), 30)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	wins := 0
	for err := range errs {
		if err == nil {
			wins++
		}
	}
	var reserved, spent int64
	if err := owner.QueryRow(ctx, `SELECT reserved_minor, spent_minor FROM studio.broker_budgets
WHERE tenant_id = $1 AND scope = $2`, tenant, scope).Scan(&reserved, &spent); err != nil {
		t.Fatal(err)
	}
	if wins != 3 || reserved != 90 || spent != 0 {
		t.Fatalf("wins=%d reserved=%d spent=%d, want 3/90/0 (cap never oversubscribed)", wins, reserved, spent)
	}
}

// brokerFSThrough stages only migrations up to max, so a test can create a
// v4 database with pre-existing data and then upgrade it.
func brokerFSThrough(t *testing.T, max uint) fstest.MapFS {
	t.Helper()
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	out := fstest.MapFS{}
	for _, e := range entries {
		name := e.Name()
		n, err := strconv.ParseUint(name[:6], 10, 32)
		if err != nil || uint(n) > max {
			continue
		}
		raw, err := fs.ReadFile(migrationFiles, "migrations/"+name)
		if err != nil {
			t.Fatal(err)
		}
		out["migrations/"+name] = &fstest.MapFile{Data: raw}
	}
	return out
}

// TestEffectIdentityUpgradePathDB stages a v4 broker database with legacy
// settled rows, unparseable ids and live holds, runs the preflight, upgrades to
// v5 and proves the disposition: nothing is invented, the legacy settled row
// is grandfathered, and new settlement of one effect is unique.
func TestEffectIdentityUpgradePathDB(t *testing.T) {
	dsn := testdb.ScratchDSN(t)
	ctx := context.Background()
	pol := testdb.Policy(t)
	if err := pgutil.MigrateOnceFS(ctx, dsn, pol, "broker", brokerFSThrough(t, 4),
		"migrations", MigrationsTable); err != nil {
		t.Fatal(err)
	}
	pool, err := pgutil.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	const tenant, scope = "upgrade-tenant", "upgrade-scope"
	if _, err := pool.Exec(ctx, `INSERT INTO studio.broker_budgets
(tenant_id, scope, cap_minor, spent_minor, reserved_minor) VALUES ($1,$2,1000,40,300)`, tenant, scope); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO studio.broker_budget_reservations
(tenant_id, reservation_id, scope, amount_minor, state, settled_minor) VALUES
($1,'legacy-settled',$2,40,'settled',40),
($1,'ten/ns/k/attempt-1/try-1',$2,100,'reserved',NULL),
($1,'unparseable-id',$2,10,'reserved',NULL)`, tenant, scope); err != nil {
		t.Fatal(err)
	}

	// Preflight BEFORE the migration: the effect_key column is absent.
	rep, err := PreflightEffectIdentity(ctx, pool, tenant)
	if err != nil {
		t.Fatal(err)
	}
	if rep.SettledLegacy != 1 || rep.Reserved != 2 || rep.Unparseable != 2 || rep.DuplicateEffects != 0 {
		t.Fatalf("preflight = %+v", rep)
	}

	// Upgrade to v5.
	if err := pgutil.MigrateFS(ctx, dsn, pol, "broker", migrationFiles, "migrations", MigrationsTable); err != nil {
		t.Fatal(err)
	}
	var def string
	if err := pool.QueryRow(ctx, `SELECT indexdef FROM pg_indexes
WHERE schemaname='studio' AND indexname='broker_budget_reservations_one_settlement'`).Scan(&def); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(def, "(tenant_id, effect_key)") || !strings.Contains(def, "state = 'settled'") ||
		!strings.Contains(def, "effect_key IS NOT NULL") {
		t.Fatalf("indexdef = %s", def)
	}
	// The legacy settled row is untouched (grandfathered, not backfilled).
	var effect *string
	if err := pool.QueryRow(ctx, `SELECT effect_key FROM studio.broker_budget_reservations
WHERE tenant_id=$1 AND reservation_id='legacy-settled'`, tenant).Scan(&effect); err != nil || effect != nil {
		t.Fatalf("legacy effect_key = %v, %v (want NULL: never invented)", effect, err)
	}
	// The parseable live hold settles through its identity...
	if _, err := SettleResultForEffect(ctx, pool, tenant, "ten/ns/k/attempt-1/try-1", "ten/ns/k", 100); err != nil {
		t.Fatal(err)
	}
	// ...and a second hold of the same effect is refused by the invariant.
	if _, err := pool.Exec(ctx, `INSERT INTO studio.broker_budget_reservations
(tenant_id, reservation_id, scope, amount_minor, state) VALUES ($1,'ten/ns/k/attempt-2/try-1',$2,100,'reserved')`, tenant, scope); err != nil {
		t.Fatal(err)
	}
	if _, err := SettleResultForEffect(ctx, pool, tenant, "ten/ns/k/attempt-2/try-1", "ten/ns/k", 100); !errors.Is(err, ErrEffectAlreadySettled) {
		t.Fatalf("second settlement err = %v, want ErrEffectAlreadySettled", err)
	}
	// Post-migration preflight: the legacy row is still reported, no duplicate.
	rep, err = PreflightEffectIdentity(ctx, pool, tenant)
	if err != nil || rep.SettledLegacy != 1 || rep.DuplicateEffects != 0 {
		t.Fatalf("post-upgrade preflight = %+v, %v", rep, err)
	}
}
