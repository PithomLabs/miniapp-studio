package grants

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/pgutil"
	"github.com/PithomLabs/miniapp-studio/receipts"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

type testPools struct {
	owner *pgxpool.Pool
	app   *pgxpool.Pool
}

func setup(t *testing.T) testPools {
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
	if err := dbenv.GrantTestPrivileges(ctx, owner); err != nil {
		t.Fatalf("GrantTestPrivileges: %v", err)
	}
	app, err := pgutil.NewPool(ctx, testdb.AppDSN(t, dsn), 0)
	if err != nil {
		t.Fatalf("app pool: %v", err)
	}
	t.Cleanup(app.Close)
	return testPools{owner: owner, app: app}
}

// workload provisions an active binding and returns it. Grant
// subjects are stable bindings (like operators), NOT ephemeral
// identity instances: this helper proves the binding row is live
// (exists + active) via direct SQL. (v0.2.0 G0: replaces the removed
// store.UpsertWorkloadBinding helper and the sessions-backed
// IssueWorkload call, whose token output no caller observed.)
func workload(t *testing.T, p testPools, tenant, binding string) string {
	t.Helper()
	setBinding(t, p, tenant, binding, true)
	return binding
}

// setBinding writes one workload_bindings row (owner pool) and proves it
// reads back with the requested active flag.
func setBinding(t *testing.T, p testPools, tenant, binding string, active bool) {
	t.Helper()
	ctx := context.Background()
	if _, err := p.owner.Exec(ctx, `INSERT INTO studio.workload_bindings AS b (tenant_id, binding_id, active) VALUES ($1, $2, $3) ON CONFLICT (tenant_id, binding_id) DO UPDATE SET active = $3`, tenant, binding, active); err != nil {
		t.Fatalf("binding: %v", err)
	}
	var live bool
	if err := p.owner.QueryRow(ctx, `SELECT active FROM studio.workload_bindings WHERE tenant_id = $1 AND binding_id = $2`, tenant, binding).Scan(&live); err != nil || live != active {
		t.Fatalf("binding not live: live=%v err=%v", live, err)
	}
}

func testStore(p testPools) *Store {
	return New(p.app).WithEmitter(receipts.New(p.app))
}

// ceremonize registers a fresh single-use ceremony for (tn, grant)
// through the privileged owner path and returns its id. approvalRef
// carries test provenance into the ledger row.
func ceremonize(t *testing.T, p testPools, tn, grantID, approvalRef string) string {
	t.Helper()
	c, err := RegisterCeremony(context.Background(), p.owner, tn, grantID, "test-actor", CeremonyPurpose, approvalRef)
	if err != nil {
		t.Fatalf("RegisterCeremony: %v", err)
	}
	return c
}

// mustActivate registers a fresh ceremony and activates the grant.
func mustActivate(t *testing.T, s *Store, p testPools, tn, grantID, approvalRef string) {
	t.Helper()
	if _, err := s.Activate(context.Background(), tn, grantID, ceremonize(t, p, tn, grantID, approvalRef), "test-actor"); err != nil {
		t.Fatalf("Activate: %v", err)
	}
}

// expireGrant lapses a grant's expiry to the past (owner UPDATE).
// Activation now refuses already-expired grants (K2-L2), so tests
// needing active-but-expired rows activate first, then lapse.
func expireGrant(t *testing.T, p testPools, tn, grantID string) {
	t.Helper()
	if _, err := p.owner.Exec(context.Background(),
		`UPDATE studio.capability_grants SET expires_at = now() - interval '1 second' WHERE tenant_id = $1 AND id = $2`,
		tn, grantID); err != nil {
		t.Fatal(err)
	}
}

// TestGrantRejectsNulDBFree pins Go-side fail-fast: NUL-bearing
// refs are refused by validation before any SQL runs (nil pool
// would panic if touched). The DB needs no NUL CHECK clause —
// chr(0) is unevaluatable in PostgreSQL and the text type rejects
// NUL input natively.
func TestGrantRejectsNulDBFree(t *testing.T) {
	s := New(nil)
	ctx := context.Background()
	for _, tc := range []struct {
		name string
		call func() error
	}{
		{"object", func() error {
			_, err := s.Request(ctx, "t", SubjectWorkload, "b", "a\x00b", []string{"read"}, nil, "test")
			return err
		}},
		{"subject", func() error {
			_, err := s.Request(ctx, "t", SubjectWorkload, "a\x00b", "obj", []string{"read"}, nil, "test")
			return err
		}},
		{"operation", func() error {
			_, err := s.Request(ctx, "t", SubjectWorkload, "b", "obj", []string{"a\x00b"}, nil, "test")
			return err
		}},
		{"ceremony", func() error {
			_, err := s.Activate(ctx, "t", "id", "a\x00b", "test-actor")
			return err
		}},
	} {
		err := tc.call()
		if err == nil {
			t.Fatalf("%s: NUL accepted", tc.name)
		}
		// Activate folds all ceremony shape failures into
		// ErrCeremonyRequired; still pre-SQL fail-fast.
		if msg := err.Error(); !strings.Contains(msg, "bad ") && !strings.Contains(msg, "ceremony") {
			t.Fatalf("%s: wrong refusal %v (want shape check)", tc.name, err)
		}
	}
}

func countAudit(t *testing.T, p testPools, tenant, action string) int {
	t.Helper()
	var n int
	if err := p.owner.QueryRow(context.Background(),
		`SELECT count(*) FROM app.audit_events WHERE tenant_id = $1 AND action = $2`,
		tenant, action).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestGrantLifecycleDB proves the full pending→active→revoking→revoked
// path: activation needs ceremony, active allows, revoking denies
// immediately, revoked is terminal.
func TestGrantLifecycleDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	const tn = "k2-lifecycle"
	sub := workload(t, p, tn, "mini-a")
	s := testStore(p)

	g, err := s.Request(ctx, tn, SubjectWorkload, sub, "box:file:9", []string{"read"}, nil, "test")
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	if g.State != StatePending || g.ID == "" || g.Version != 1 {
		t.Fatalf("request = %+v", g)
	}
	if err := s.Evaluate(ctx, tn, SubjectWorkload, sub, "box:file:9", "read"); err == nil {
		t.Fatal("pending grant allowed")
	}

	// Activation without ceremony is refused, grant stays pending.
	if _, err := s.Activate(ctx, tn, g.ID, "", "test-actor"); err == nil {
		t.Fatal("ceremony-less activation allowed")
	}
	mustActivate(t, s, p, tn, g.ID, "approve:1")
	if err := s.Evaluate(ctx, tn, SubjectWorkload, sub, "box:file:9", "read"); err != nil {
		t.Fatalf("active grant denied: %v", err)
	}
	var denied *DeniedError
	if err := s.Evaluate(ctx, tn, SubjectWorkload, sub, "box:file:9", "write"); !errors.As(err, &denied) {
		t.Fatalf("unlisted operation = %v, want DeniedError", err)
	}

	if _, err := s.Revoke(ctx, tn, g.ID, "test-actor"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if err := s.Evaluate(ctx, tn, SubjectWorkload, sub, "box:file:9", "read"); !errors.As(err, &denied) {
		t.Fatalf("revoking grant = %v, want DeniedError", err)
	}
	if _, err := s.Settle(ctx, tn, g.ID, "test-actor"); err != nil {
		t.Fatalf("Settle: %v", err)
	}
	if err := s.Evaluate(ctx, tn, SubjectWorkload, sub, "box:file:9", "read"); !errors.As(err, &denied) {
		t.Fatalf("revoked grant = %v, want DeniedError", err)
	}
	for _, action := range []string{"grant.requested", "grant.activated", "grant.revoked", "grant.settled"} {
		if n := countAudit(t, p, tn, action); n != 1 {
			t.Fatalf("%s left %d audit rows, want 1", action, n)
		}
	}
	if n := countAudit(t, p, tn, "grant.evaluated"); n < 5 {
		t.Fatalf("grant.evaluated left %d audit rows, want >= 5", n)
	}
}

// TestGrantIllegalTransitionsDB proves the transition table: every
// out-of-order move is an explicit error, never a silent no-op.
func TestGrantIllegalTransitionsDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	const tn = "k2-illegal"
	sub := workload(t, p, tn, "mini-b")
	s := testStore(p)

	g, err := s.Request(ctx, tn, SubjectWorkload, sub, "slack:ch:1", []string{"post"}, nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Settle(ctx, tn, g.ID, "test-actor"); err == nil {
		t.Fatal("Settle on pending succeeded")
	}
	mustActivate(t, s, p, tn, g.ID, "approve:2")
	// Double activation fails on STATE even with a fresh valid
	// ceremony — the state gate precedes consumption.
	if _, err := s.Activate(ctx, tn, g.ID, ceremonize(t, p, tn, g.ID, "approve:3"), "test-actor"); err == nil {
		t.Fatal("double Activate succeeded")
	}
	if _, err := s.Settle(ctx, tn, g.ID, "test-actor"); err == nil {
		t.Fatal("Settle on active succeeded")
	}
	if _, err := s.Revoke(ctx, tn, g.ID, "test-actor"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Revoke(ctx, tn, g.ID, "test-actor"); err == nil {
		t.Fatal("double Revoke succeeded")
	}
	if _, err := s.Activate(ctx, tn, g.ID, ceremonize(t, p, tn, g.ID, "approve:4"), "test-actor"); err == nil {
		t.Fatal("Activate on revoking succeeded")
	}
	if _, err := s.Settle(ctx, tn, g.ID, "test-actor"); err != nil {
		t.Fatal(err)
	}
	for _, op := range []func() error{
		func() error {
			_, err := s.Activate(ctx, tn, g.ID, ceremonize(t, p, tn, g.ID, "approve:5"), "test-actor")
			return err
		},
		func() error { _, err := s.Revoke(ctx, tn, g.ID, "test-actor"); return err },
	} {
		if err := op(); err == nil {
			t.Fatal("transition out of revoked succeeded")
		}
	}
	// K2-L2: settling an already-revoked grant is idempotent
	// success — same version, no duplicate settle audit.
	got, err := s.Settle(ctx, tn, g.ID, "test-actor")
	if err != nil {
		t.Fatalf("idempotent Settle: %v", err)
	}
	if got.Version != 4 { // request(1) → activate(2) → revoke(3) → settle(4), then no-op
		t.Fatalf("idempotent Settle version = %d, want 4", got.Version)
	}
	if n := countAudit(t, p, tn, "grant.settled"); n != 1 {
		t.Fatalf("grant.settled rows = %d, want 1", n)
	}
	// Bogus grant id: explicit not-found, not silent success.
	for _, op := range []func() error{
		func() error {
			_, err := s.Activate(ctx, tn, "00000000-0000-0000-0000-000000000000", "ceremony:x", "test-actor")
			return err
		},
		func() error {
			_, err := s.Revoke(ctx, tn, "00000000-0000-0000-0000-000000000000", "test-actor")
			return err
		},
		func() error {
			_, err := s.Settle(ctx, tn, "00000000-0000-0000-0000-000000000000", "test-actor")
			return err
		},
	} {
		if err := op(); !errors.Is(err, ErrNotFound) {
			t.Fatalf("bogus id = %v, want ErrNotFound", err)
		}
	}
}

// TestGrantExpiryDB proves expiry denies at a DB-time boundary: a
// grant whose expires_at has passed can never allow, even active.
func TestGrantExpiryDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	const tn = "k2-expiry"
	sub := workload(t, p, tn, "mini-c")
	s := testStore(p)

	past := time.Now().Add(-time.Minute)
	g, err := s.Request(ctx, tn, SubjectWorkload, sub, "box:file:1", []string{"read"}, &past, "test")
	if err != nil {
		t.Fatal(err)
	}
	// K2-L2: activating an already-expired grant is refused on
	// database time — with an UNREGISTERED ref, proving the expiry
	// gate precedes ceremony verification.
	if _, err := s.Activate(ctx, tn, g.ID, "ceremony:unused", "test-actor"); !errors.Is(err, ErrExpired) {
		t.Fatalf("activate-expired = %v, want ErrExpired", err)
	}
	// An active grant that lapses denies at evaluation: activate
	// while valid, lapse, then decide.
	future0 := time.Now().Add(time.Hour)
	gl, err := s.Request(ctx, tn, SubjectWorkload, sub, "box:file:1", []string{"read"}, &future0, "test")
	if err != nil {
		t.Fatal(err)
	}
	mustActivate(t, s, p, tn, gl.ID, "approve:6")
	expireGrant(t, p, tn, gl.ID)
	var denied *DeniedError
	if err := s.Evaluate(ctx, tn, SubjectWorkload, sub, "box:file:1", "read"); !errors.As(err, &denied) {
		t.Fatalf("expired grant = %v, want DeniedError", err)
	} else if denied.Reason != DeniedExpired {
		t.Fatalf("reason = %q, want %q", denied.Reason, DeniedExpired)
	}
	// A grant that expires in the future still allows.
	future := time.Now().Add(time.Hour)
	g2, err := s.Request(ctx, tn, SubjectWorkload, sub, "box:file:2", []string{"read"}, &future, "test")
	if err != nil {
		t.Fatal(err)
	}
	mustActivate(t, s, p, tn, g2.ID, "approve:7")
	if err := s.Evaluate(ctx, tn, SubjectWorkload, sub, "box:file:2", "read"); err != nil {
		t.Fatalf("unexpired grant denied: %v", err)
	}

	// EvaluateTx is Evaluate on the caller's tenant-armed transaction: the
	// SAME decision for the same inputs, with no second connection.
	parity := func(object string) {
		t.Helper()
		evalErr := s.Evaluate(ctx, tn, SubjectWorkload, sub, object, "read")
		tx, err := p.app.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tn); err != nil {
			t.Fatal(err)
		}
		id, txErr := s.EvaluateTx(ctx, tx, tn, SubjectWorkload, sub, object, "read")
		if (evalErr != nil) != (txErr != nil) {
			t.Fatalf("%s: Evaluate=%v EvaluateTx=%v", object, evalErr, txErr)
		}
		var a, b *DeniedError
		if errors.As(evalErr, &a) != errors.As(txErr, &b) || (a != nil && a.Reason != b.Reason) {
			t.Fatalf("%s: reason drift Evaluate=%v EvaluateTx=%v", object, evalErr, txErr)
		}
		if txErr == nil && id == "" {
			t.Fatalf("%s: allowed without a grant id", object)
		}
	}
	parity("box:file:2")    // allowed
	parity("box:file:1")    // expired active
	parity("box:file:none") // no grant
	// A transaction armed for another tenant is refused before any decision.
	tx, err := p.app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', 'other-tenant', true)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.EvaluateTx(ctx, tx, tn, SubjectWorkload, sub, "box:file:2", "read"); err == nil {
		t.Fatal("EvaluateTx accepted a mismatched tenant context")
	}

	// The canonical refusal recorder persists a domain refusal as a framework
	// receipt in its own tenant transaction, and the chain still verifies.
	if err := NewRefusalRecorder(p.app).RecordRefusal(ctx, sdk.DomainRefusal{
		Tenant: tn, Principal: sub, Operation: "op:test", LogicalKey: "attempt-1",
		Reason: "denied: no scope\x00and more",
	}); err != nil {
		t.Fatal(err)
	}
	var action, outcome, object string
	if err := pgutil.InTenantTx(ctx, p.app, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT action, outcome, object FROM studio.receipts_chain
WHERE tenant_id = $1 ORDER BY seq DESC LIMIT 1`, tn).Scan(&action, &outcome, &object)
	}); err != nil || action != "grant.refused" || outcome != "deny" || object != "op:test" {
		t.Fatalf("refusal receipt = %q/%q/%q, %v", action, outcome, object, err)
	}
	var principal, attempt, reason string
	if err := pgutil.InTenantTx(ctx, p.app, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT details->>'principal', details->>'attempt', details->>'reason'
FROM app.audit_events WHERE tenant_id = $1 AND action = 'grant.refused' ORDER BY id DESC LIMIT 1`,
			tn).Scan(&principal, &attempt, &reason)
	}); err != nil || principal != sub || attempt != "attempt-1" || strings.ContainsRune(reason, 0) {
		t.Fatalf("refusal provenance = %q/%q/%q, %v", principal, attempt, reason, err)
	}
	if rep, err := receipts.VerifyChain(ctx, p.app, tn); err != nil || !rep.OK() {
		t.Fatalf("receipts chain = %+v, %v", rep, err)
	}
}

// TestGrantConcurrencyDB proves optimistic concurrency: racing
// Activate calls settle exactly one winner; racing Revoke/Settle
// settle exactly one transition, never a lost update.
func TestGrantConcurrencyDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	const tn = "k2-race"
	sub := workload(t, p, tn, "mini-d")
	s := testStore(p)

	g, err := s.Request(ctx, tn, SubjectWorkload, sub, "box:file:3", []string{"read"}, nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	// One shared ceremony across all racers: exactly one activation
	// may consume it (the state gate serializes; the loser set must
	// not double-consume).
	raceC := ceremonize(t, p, tn, g.ID, "race:1")
	var wins int
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := s.Activate(ctx, tn, g.ID, raceC, "test-actor"); err == nil {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("concurrent Activate produced %d winners, want 1", wins)
	}

	// Revoke vs Settle race on a second grant: Revoke must win first
	// (Settle only follows revoking); run many Revokes, one must win.
	g2, err := s.Request(ctx, tn, SubjectWorkload, sub, "box:file:4", []string{"read"}, nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	mustActivate(t, s, p, tn, g2.ID, "race:2")
	wins = 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Revoke(ctx, tn, g2.ID, "test-actor"); err == nil {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("concurrent Revoke produced %d winners, want 1", wins)
	}
	var version int
	if err := p.owner.QueryRow(ctx,
		`SELECT version FROM studio.capability_grants WHERE tenant_id = $1 AND id = $2`,
		tn, g2.ID).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != 3 { // request(1) → activate(2) → revoke(3)
		t.Fatalf("version = %d, want 3", version)
	}
}

// TestGrantCrossTenantDB proves isolation: tenant B sees nothing of
// tenant A's grants — evaluate denies, transitions refuse, RLS hides.
func TestGrantCrossTenantDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	subA := workload(t, p, "k2-tenant-a", "mini-e")
	subB := workload(t, p, "k2-tenant-b", "mini-e")
	s := testStore(p)

	g, err := s.Request(ctx, "k2-tenant-a", SubjectWorkload, subA, "box:file:5", []string{"read"}, nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	mustActivate(t, s, p, "k2-tenant-a", g.ID, "approve:8")
	var denied *DeniedError
	if err := s.Evaluate(ctx, "k2-tenant-b", SubjectWorkload, subB, "box:file:5", "read"); !errors.As(err, &denied) {
		t.Fatalf("cross-tenant evaluate = %v, want DeniedError", err)
	}
	if _, err := s.Revoke(ctx, "k2-tenant-b", g.ID, "test-actor"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-tenant revoke = %v, want ErrNotFound", err)
	}
	// Tenant A's grant is untouched and still allows.
	if err := s.Evaluate(ctx, "k2-tenant-a", SubjectWorkload, subA, "box:file:5", "read"); err != nil {
		t.Fatalf("own grant denied after cross-tenant attempt: %v", err)
	}
}

// TestGrantRefusedDB proves fail-closed inputs: service subjects are
// refused loudly, malformed requests are rejected, revoked workload
// subjects deny.
func TestGrantRefusedDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	const tn = "k2-refused"
	sub := workload(t, p, tn, "mini-f")
	s := testStore(p)

	if _, err := s.Request(ctx, tn, SubjectService, "cron", "box:file:6", []string{"read"}, nil, "test"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("service subject = %v, want ErrUnsupported", err)
	}
	if _, err := s.Request(ctx, tn, SubjectWorkload, sub, "box:file:6", nil, nil, "test"); err == nil {
		t.Fatal("empty operations accepted")
	}
	if _, err := s.Request(ctx, tn, "alien", sub, "box:file:6", []string{"read"}, nil, "test"); err == nil {
		t.Fatal("unknown subject type accepted")
	}
	if _, err := s.Request(ctx, "", SubjectWorkload, sub, "box:file:6", []string{"read"}, nil, "test"); err == nil {
		t.Fatal("empty tenant accepted")
	}
	// Ghost subject (valid type, never provisioned) → refused at
	// Request, fail fast. No grant row is created for phantoms.
	if _, err := s.Request(ctx, tn, SubjectWorkload, "ghost-subject", "box:file:7", []string{"read"}, nil, "test"); !errors.Is(err, ErrUnknownSubject) {
		t.Fatalf("ghost subject = %v, want ErrUnknownSubject", err)
	}
	// Deactivated binding denies even with an active grant: subject
	// liveness is re-checked on every evaluation (revoking a single
	// token kills authentication — K1's LookupWorkload — while the
	// grant layer authorizes the binding itself).
	g, err := s.Request(ctx, tn, SubjectWorkload, sub, "box:file:8", []string{"read"}, nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	mustActivate(t, s, p, tn, g.ID, "approve:9")
	if err := s.Evaluate(ctx, tn, SubjectWorkload, sub, "box:file:8", "read"); err != nil {
		t.Fatalf("active grant denied before deactivation: %v", err)
	}
	setBinding(t, p, tn, sub, false)
	var denied *DeniedError
	if err := s.Evaluate(ctx, tn, SubjectWorkload, sub, "box:file:8", "read"); !errors.As(err, &denied) {
		t.Fatalf("deactivated subject = %v, want DeniedError", err)
	} else if denied.Reason != DeniedSubject {
		t.Fatalf("reason = %q, want %q", denied.Reason, DeniedSubject)
	}
}

// TestGrantErrorClassificationDBFree proves K2-M1: operational
// database failures are never reported as ErrNotFound. A closed pool
// fails every transition with its cause preserved, and evaluation
// still denies (non-nil error, never allow).
func TestGrantErrorClassificationDBFree(t *testing.T) {
	ctx := context.Background()
	pool, err := pgutil.NewPool(ctx, "postgres://u:p@127.0.0.1:1/x?sslmode=disable", 1)
	if err != nil {
		t.Fatal(err)
	}
	pool.Close() // deterministic failure, zero network
	s := New(pool)

	for _, tc := range []struct {
		name string
		call func() error
	}{
		{"activate", func() error {
			_, err := s.Activate(ctx, "t", "id", "ceremony:x", "test-actor")
			return err
		}},
		{"revoke", func() error {
			_, err := s.Revoke(ctx, "t", "id", "test-actor")
			return err
		}},
		{"settle", func() error {
			_, err := s.Settle(ctx, "t", "id", "test-actor")
			return err
		}},
		{"request", func() error {
			_, err := s.Request(ctx, "t", SubjectWorkload, "b", "o", []string{"read"}, nil, "test")
			return err
		}},
	} {
		err := tc.call()
		if err == nil {
			t.Fatalf("%s: closed pool succeeded", tc.name)
		}
		if errors.Is(err, ErrNotFound) {
			t.Fatalf("%s: operational failure mapped to ErrNotFound: %v", tc.name, err)
		}
		if !strings.Contains(strings.ToLower(err.Error()), "closed") {
			t.Fatalf("%s: cause not preserved: %v", tc.name, err)
		}
	}
	if err := s.Evaluate(ctx, "t", SubjectWorkload, "b", "o", "read"); err == nil {
		t.Fatal("closed-pool evaluation allowed")
	}
}

// TestGrantMultiGrantDB proves K2-H1 existential authorization: an
// active, unexpired matching grant authorizes no matter how many
// newer non-authorizing rows shadow it, and refusals name the true
// failure mode. Each case runs in an isolated tenant. Assertions are
// on outcome + reason (tie-proof); representative identity is pinned
// separately by TestGrantDeterministicDB.
func TestGrantMultiGrantDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	s := testStore(p)
	past := time.Now().Add(-time.Hour)
	future := time.Now().Add(time.Hour)

	req := func(tn, sub, obj string, exp *time.Time) string {
		t.Helper()
		g, err := s.Request(ctx, tn, SubjectWorkload, sub, obj, []string{"read"}, exp, "test")
		if err != nil {
			t.Fatal(err)
		}
		return g.ID
	}
	act := func(tn, id, ref string) {
		t.Helper()
		mustActivate(t, s, p, tn, id, ref)
	}
	// actLapsed builds an active-but-expired row: activation
	// refuses pre-expired grants (K2-L2), so lapse after.
	actLapsed := func(tn, sub, ref string) {
		t.Helper()
		id := req(tn, sub, "o", nil)
		act(tn, id, ref)
		expireGrant(t, p, tn, id)
	}
	rev := func(tn, id string) {
		t.Helper()
		if _, err := s.Revoke(ctx, tn, id, "test-actor"); err != nil {
			t.Fatal(err)
		}
	}

	type setupFn func(tn, sub string)
	cases := []struct {
		name       string
		setup      setupFn
		wantAllow  bool
		wantReason string
	}{
		{"older active + newer expired", func(tn, sub string) {
			act(tn, req(tn, sub, "o", nil), "ceremony:h1:1")
			actLapsed(tn, sub, "ceremony:h1:2")
		}, true, ""},
		{"older active + newer pending", func(tn, sub string) {
			act(tn, req(tn, sub, "o", nil), "ceremony:h1:3")
			req(tn, sub, "o", nil)
		}, true, ""},
		{"older active + newer revoking", func(tn, sub string) {
			act(tn, req(tn, sub, "o", nil), "ceremony:h1:4")
			g := req(tn, sub, "o", nil)
			act(tn, g, "ceremony:h1:5")
			rev(tn, g)
		}, true, ""},
		{"newer active + older expired", func(tn, sub string) {
			actLapsed(tn, sub, "ceremony:h1:6")
			act(tn, req(tn, sub, "o", nil), "ceremony:h1:7")
		}, true, ""},
		{"multiple valid", func(tn, sub string) {
			act(tn, req(tn, sub, "o", nil), "ceremony:h1:8")
			act(tn, req(tn, sub, "o", &future), "ceremony:h1:9")
		}, true, ""},
		{"null expiry + expired", func(tn, sub string) {
			actLapsed(tn, sub, "ceremony:h1:10")
			act(tn, req(tn, sub, "o", nil), "ceremony:h1:11")
		}, true, ""},
		{"only expired", func(tn, sub string) {
			actLapsed(tn, sub, "ceremony:h1:12")
			actLapsed(tn, sub, "ceremony:h1:13")
		}, false, DeniedExpired},
		{"only pending", func(tn, sub string) {
			req(tn, sub, "o", nil)
			req(tn, sub, "o", nil)
		}, false, DeniedState},
		{"only revoking", func(tn, sub string) {
			g := req(tn, sub, "o", nil)
			act(tn, g, "ceremony:h1:14")
			rev(tn, g)
		}, false, DeniedState},
		{"pending expired reports state", func(tn, sub string) {
			req(tn, sub, "o", &past) // never activated: state gates before expiry
		}, false, DeniedState},
		{"no match", func(tn, sub string) {}, false, DeniedNoGrant},
		{"other object no match", func(tn, sub string) {
			act(tn, req(tn, sub, "elsewhere", nil), "ceremony:h1:15")
		}, false, DeniedNoGrant},
	}
	for _, tc := range cases {
		tn := "k2-h1-" + strings.ReplaceAll(strings.ToLower(tc.name), " ", "-")
		sub := workload(t, p, tn, "mini-h1")
		tc.setup(tn, sub)
		err := s.Evaluate(ctx, tn, SubjectWorkload, sub, "o", "read")
		if tc.wantAllow {
			if err != nil {
				t.Fatalf("%s: denied: %v", tc.name, err)
			}
			continue
		}
		var denied *DeniedError
		if !errors.As(err, &denied) {
			t.Fatalf("%s: = %v, want DeniedError", tc.name, err)
		}
		if denied.Reason != tc.wantReason {
			t.Fatalf("%s: reason = %q, want %q", tc.name, denied.Reason, tc.wantReason)
		}
	}
	// Operation tuple exactness: grant covers "read" only; "write"
	// on the same object is no-grant, not state confusion.
	tn := "k2-h1-op-tuple"
	sub := workload(t, p, tn, "mini-h1")
	if _, err := s.Request(ctx, tn, SubjectWorkload, sub, "o", []string{"read"}, nil, "test"); err != nil {
		t.Fatal(err)
	}
	var denied *DeniedError
	if err := s.Evaluate(ctx, tn, SubjectWorkload, sub, "o", "write"); !errors.As(err, &denied) {
		t.Fatalf("op mismatch = %v, want DeniedError", err)
	} else if denied.Reason != DeniedNoGrant {
		t.Fatalf("op mismatch reason = %q, want %q", denied.Reason, DeniedNoGrant)
	}
}

// TestGrantDeterministicDB proves identical-timestamp candidates
// cannot flap: repeated evaluations select the same representative
// row (observed via the grant id in each decision's audit details).
func TestGrantDeterministicDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	s := testStore(p)

	pin := func(tn string) {
		t.Helper()
		if _, err := p.owner.Exec(ctx,
			`UPDATE studio.capability_grants SET updated_at = '2026-01-01 00:00:00+00' WHERE tenant_id = $1`, tn); err != nil {
			t.Fatal(err)
		}
	}
	reps := func(tn string) []string {
		t.Helper()
		rows, err := p.owner.Query(ctx,
			`SELECT details->>'grant' FROM app.audit_events WHERE tenant_id = $1 AND action = 'grant.evaluated' ORDER BY id`, tn)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var g string
			if err := rows.Scan(&g); err != nil {
				t.Fatal(err)
			}
			out = append(out, g)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}

	// Two valid grants, same timestamp: allow every time, same winner.
	tn := "k2-h1-det-allow"
	sub := workload(t, p, tn, "mini-h1d")
	for _, ref := range []string{"h1d:1", "h1d:2"} {
		g, err := s.Request(ctx, tn, SubjectWorkload, sub, "o", []string{"read"}, nil, "test")
		if err != nil {
			t.Fatal(err)
		}
		mustActivate(t, s, p, tn, g.ID, ref)
	}
	pin(tn)
	for i := 0; i < 5; i++ {
		if err := s.Evaluate(ctx, tn, SubjectWorkload, sub, "o", "read"); err != nil {
			t.Fatalf("eval %d denied: %v", i, err)
		}
	}
	got := reps(tn)
	if len(got) != 5 {
		t.Fatalf("want 5 decision rows, got %d", len(got))
	}
	for _, g := range got[1:] {
		if g != got[0] {
			t.Fatalf("representative flapped: %v", got)
		}
	}

	// Two expired grants, same timestamp: same denial, same row.
	tn2 := "k2-h1-det-deny"
	sub2 := workload(t, p, tn2, "mini-h1d")
	for _, ref := range []string{"h1d:3", "h1d:4"} {
		g, err := s.Request(ctx, tn2, SubjectWorkload, sub2, "o", []string{"read"}, nil, "test")
		if err != nil {
			t.Fatal(err)
		}
		mustActivate(t, s, p, tn2, g.ID, ref)
		expireGrant(t, p, tn2, g.ID)
	}
	pin(tn2)
	for i := 0; i < 5; i++ {
		var denied *DeniedError
		if err := s.Evaluate(ctx, tn2, SubjectWorkload, sub2, "o", "read"); !errors.As(err, &denied) {
			t.Fatalf("eval %d = %v, want DeniedError", i, err)
		} else if denied.Reason != DeniedExpired {
			t.Fatalf("eval %d reason = %q, want expired", i, denied.Reason)
		}
	}
	got2 := reps(tn2)
	if len(got2) != 5 {
		t.Fatalf("want 5 decision rows, got %d", len(got2))
	}
	for _, g := range got2[1:] {
		if g != got2[0] {
			t.Fatalf("representative flapped: %v", got2)
		}
	}
}

// TestGrantActorValidationDBFree proves K2-M2 input gates fail fast:
// empty or malformed actor attribution is refused before any SQL
// (nil pool would panic if reached).
func TestGrantActorValidationDBFree(t *testing.T) {
	ctx := context.Background()
	s := New(nil)
	if _, err := s.Request(ctx, "t", SubjectWorkload, "b", "o", []string{"read"}, nil, ""); err == nil {
		t.Fatal("empty created_by accepted")
	}
	if _, err := s.Request(ctx, "t", SubjectWorkload, "b", "o", []string{"read"}, nil, "a\x00b"); err == nil {
		t.Fatal("NUL created_by accepted")
	}
	for _, tc := range []struct {
		name string
		call func(actor string) error
	}{
		{"activate", func(a string) error {
			_, err := s.Activate(ctx, "t", "id", "ceremony:x", a)
			return err
		}},
		{"revoke", func(a string) error {
			_, err := s.Revoke(ctx, "t", "id", a)
			return err
		}},
		{"settle", func(a string) error {
			_, err := s.Settle(ctx, "t", "id", a)
			return err
		}},
	} {
		if err := tc.call(""); err == nil {
			t.Fatalf("%s: empty actor accepted", tc.name)
		}
		if err := tc.call("a\x00b"); err == nil {
			t.Fatalf("%s: NUL actor accepted", tc.name)
		}
	}
}

// TestGrantLifecycleShapesDB proves K2-L2 struct consistency:
// Revoke and Settle return complete authoritative state — subject,
// object, operations, expiry, state, version — exactly like
// Request and Activate (no sparse structs).
func TestGrantLifecycleShapesDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	s := testStore(p)
	const tn = "k2-l2"
	sub := workload(t, p, tn, "mini-l2")

	g, err := s.Request(ctx, tn, SubjectWorkload, sub, "box:file:1", []string{"read", "write"}, nil, "m2-req")
	if err != nil {
		t.Fatal(err)
	}
	mustActivate(t, s, p, tn, g.ID, "l2:1")
	r, err := s.Revoke(ctx, tn, g.ID, "test-actor")
	if err != nil {
		t.Fatal(err)
	}
	if r.Subject != SubjectWorkload || r.SubjectID != sub || r.Object != "box:file:1" {
		t.Fatalf("revoke struct = %+v, want full identity", r)
	}
	if len(r.Operations) != 2 || r.Operations[0] != "read" || r.Operations[1] != "write" {
		t.Fatalf("revoke ops = %v, want [read write]", r.Operations)
	}
	if r.State != StateRevoking || r.Version != 3 || r.ExpiresAt != nil {
		t.Fatalf("revoke struct = %+v, want revoking v3 nil-expiry", r)
	}
	st, err := s.Settle(ctx, tn, g.ID, "test-actor")
	if err != nil {
		t.Fatal(err)
	}
	if st.Subject != SubjectWorkload || st.SubjectID != sub || st.Object != "box:file:1" {
		t.Fatalf("settle struct = %+v, want full identity", st)
	}
	if len(st.Operations) != 2 || st.State != StateRevoked || st.Version != 4 {
		t.Fatalf("settle struct = %+v, want revoked v4", st)
	}
}

// TestGrantActorAuditDB proves K2-M2 honest attribution: every
// lifecycle receipt names its caller-supplied actor with kind
// "asserted" (never authenticated, never invented), evaluations are
// attributed to the system engine, and no event defaults to the old
// hardcoded local-operator.
func TestGrantActorAuditDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	s := testStore(p)
	const tn = "k2-m2"
	sub := workload(t, p, tn, "mini-m2")

	g, err := s.Request(ctx, tn, SubjectWorkload, sub, "box:file:1", []string{"read"}, nil, "m2-req")
	if err != nil {
		t.Fatal(err)
	}
	c, err := RegisterCeremony(ctx, p.owner, tn, g.ID, "m2-boss", CeremonyPurpose, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Activate(ctx, tn, g.ID, c, "m2-act"); err != nil {
		t.Fatal(err)
	}
	if err := s.Evaluate(ctx, tn, SubjectWorkload, sub, "box:file:1", "read"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Revoke(ctx, tn, g.ID, "m2-rev"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Settle(ctx, tn, g.ID, "m2-set"); err != nil {
		t.Fatal(err)
	}
	rows, err := p.owner.Query(ctx,
		`SELECT action, authority_kind, authority_id FROM app.audit_events WHERE tenant_id = $1 AND action LIKE 'grant.%'`, tn)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	want := map[string][2]string{
		"grant.requested": {"asserted", "m2-req"},
		"grant.activated": {"asserted", "m2-act"},
		"grant.evaluated": {"system", "studio-grants"},
		"grant.revoked":   {"asserted", "m2-rev"},
		"grant.settled":   {"asserted", "m2-set"},
	}
	seen := map[string]int{}
	for rows.Next() {
		var action, kind, id string
		if err := rows.Scan(&action, &kind, &id); err != nil {
			t.Fatal(err)
		}
		seen[action]++
		w, ok := want[action]
		if !ok {
			t.Fatalf("unexpected grant action %q", action)
		}
		if kind != w[0] || id != w[1] {
			t.Fatalf("%s attribution = (%q,%q), want (%q,%q)", action, kind, id, w[0], w[1])
		}
		if id == "local-operator" {
			t.Fatalf("%s still defaults to local-operator", action)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for action := range want {
		if seen[action] != 1 {
			t.Fatalf("%s appears %d times, want 1", action, seen[action])
		}
	}
	// created_by persisted on the row itself.
	var cb string
	if err := p.owner.QueryRow(ctx,
		`SELECT created_by FROM studio.capability_grants WHERE tenant_id = $1 AND id = $2`, tn, g.ID).Scan(&cb); err != nil {
		t.Fatal(err)
	}
	if cb != "m2-req" {
		t.Fatalf("created_by = %q, want m2-req", cb)
	}
}

// TestGrantCeremonyValidationDBFree proves registration input
// validation fails fast without touching the database (nil pool
// would panic if reached).
func TestGrantCeremonyValidationDBFree(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name                 string
		tenant, grant, actor string
		purpose, approval    string
	}{
		{"empty tenant", "", "g", "a", CeremonyPurpose, ""},
		{"empty grant", "t", "", "a", CeremonyPurpose, ""},
		{"empty actor", "t", "g", "", CeremonyPurpose, ""},
		{"empty purpose", "t", "g", "a", "", ""},
		{"long purpose", "t", "g", "a", strings.Repeat("p", 65), ""},
		{"nul actor", "t", "g", "a\x00b", CeremonyPurpose, ""},
	} {
		if _, err := RegisterCeremony(ctx, nil, tc.tenant, tc.grant, tc.actor, tc.purpose, tc.approval); err == nil {
			t.Fatalf("%s: accepted", tc.name)
		}
	}
}

// TestGrantCeremonyDB proves K2-H2 verification: only a registered,
// unconsumed, exactly-bound ceremony activates, and every forgery
// shape is refused with its true verdict.
func TestGrantCeremonyDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	s := testStore(p)
	const tn = "k2-h2"
	sub := workload(t, p, tn, "mini-h2")

	newGrant := func(obj string) string {
		t.Helper()
		g, err := s.Request(ctx, tn, SubjectWorkload, sub, obj, []string{"read"}, nil, "test")
		if err != nil {
			t.Fatal(err)
		}
		return g.ID
	}
	reg := func(grant, actor, purpose, approval string) string {
		t.Helper()
		c, err := RegisterCeremony(ctx, p.owner, tn, grant, actor, purpose, approval)
		if err != nil {
			t.Fatalf("RegisterCeremony: %v", err)
		}
		return c
	}
	wantVerdict := func(grant, ref, want string) {
		t.Helper()
		var cerr *CeremonyError
		if _, err := s.Activate(ctx, tn, grant, ref, "h2-actor"); !errors.As(err, &cerr) {
			t.Fatalf("ref %q: = %v, want CeremonyError", ref, err)
		} else if cerr.Reason != want {
			t.Fatalf("ref %q: reason = %q, want %q", ref, cerr.Reason, want)
		}
	}
	consumed := func(c string) bool {
		t.Helper()
		var n int
		if err := p.owner.QueryRow(ctx,
			`SELECT count(*) FROM studio.grant_ceremonies WHERE id = $1 AND consumed_at IS NOT NULL`, c).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n == 1
	}
	stateOf := func(grant string) string {
		t.Helper()
		var st string
		if err := p.owner.QueryRow(ctx,
			`SELECT state FROM studio.capability_grants WHERE tenant_id = $1 AND id = $2`, tn, grant).Scan(&st); err != nil {
			t.Fatal(err)
		}
		return st
	}

	// Missing ceremony: shape gate, before any SQL verdict.
	if _, err := s.Activate(ctx, tn, newGrant("m"), "", "test-actor"); !errors.Is(err, ErrCeremonyRequired) {
		t.Fatalf("empty ref = %v, want ErrCeremonyRequired", err)
	}
	// Unknown + arbitrary strings: verification, not presence.
	g := newGrant("u")
	wantVerdict(g, "deadbeefdeadbeefdeadbeefdeadbeef", CeremonyUnknown)
	wantVerdict(g, "forged-string", CeremonyUnknown)
	if stateOf(g) != StatePending {
		t.Fatal("failed activation transitioned the grant")
	}
	// Wrong purpose: registered, but not an activation ceremony.
	gp := newGrant("p")
	wantVerdict(gp, reg(gp, "boss", "read-only", ""), CeremonyPurposeX)
	// Other-grant substitution: refused, ceremony left unconsumed.
	g1, g2 := newGrant("g1"), newGrant("g2")
	c1 := reg(g1, "boss", CeremonyPurpose, "approve:f1")
	wantVerdict(g2, c1, CeremonyGrant)
	if consumed(c1) {
		t.Fatal("substituted ceremony consumed")
	}
	if stateOf(g2) != StatePending {
		t.Fatal("substitution transitioned the wrong grant")
	}
	// Valid activation: consumes, binds ref, records provenance.
	if _, err := s.Activate(ctx, tn, g1, c1, "h2-actor"); err != nil {
		t.Fatalf("valid activation: %v", err)
	}
	if !consumed(c1) {
		t.Fatal("valid ceremony not consumed")
	}
	var ref, actor, approval string
	if err := p.owner.QueryRow(ctx,
		`SELECT g.ceremony_ref, c.actor, c.approval_ref
		 FROM studio.capability_grants g JOIN studio.grant_ceremonies c
		   ON c.id = g.ceremony_ref
		 WHERE g.tenant_id = $1 AND g.id = $2`, tn, g1).Scan(&ref, &actor, &approval); err != nil {
		t.Fatal(err)
	}
	if ref != c1 || actor != "boss" || approval != "approve:f1" {
		t.Fatalf("provenance = (%q,%q,%q)", ref, actor, approval)
	}
	// Replay: the consumed ceremony activates nothing further.
	wantVerdict(g2, c1, CeremonyConsumed)
	// Tampered fingerprint: consume-then-compare fails, and the
	// rollback leaves BOTH the ceremony unconsumed and the grant
	// pending (atomicity proof, not just refusal proof).
	gt := newGrant("t")
	ct := reg(gt, "boss", CeremonyPurpose, "")
	if _, err := p.owner.Exec(ctx,
		`UPDATE studio.grant_ceremonies SET fingerprint = 'tampered' WHERE id = $1`, ct); err != nil {
		t.Fatal(err)
	}
	wantVerdict(gt, ct, CeremonyTampered)
	if consumed(ct) {
		t.Fatal("tampered ceremony consumed despite rollback")
	}
	if stateOf(gt) != StatePending {
		t.Fatal("tampered activation transitioned the grant")
	}
}

// TestGrantCeremonyTenantDB proves cross-tenant substitution fails:
// a ceremony minted in tenant A activates nothing in tenant B.
func TestGrantCeremonyTenantDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	s := testStore(p)
	subA := workload(t, p, "k2-h2-ta", "mini-h2")
	subB := workload(t, p, "k2-h2-tb", "mini-h2")

	gA, err := s.Request(ctx, "k2-h2-ta", SubjectWorkload, subA, "o", []string{"read"}, nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	gB, err := s.Request(ctx, "k2-h2-tb", SubjectWorkload, subB, "o", []string{"read"}, nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	cA, err := RegisterCeremony(ctx, p.owner, "k2-h2-ta", gA.ID, "boss", CeremonyPurpose, "")
	if err != nil {
		t.Fatal(err)
	}
	var cerr *CeremonyError
	if _, err := s.Activate(ctx, "k2-h2-tb", gB.ID, cA, "h2-actor"); !errors.As(err, &cerr) {
		t.Fatalf("cross-tenant = %v, want CeremonyError", err)
	} else if cerr.Reason != CeremonyTenant {
		t.Fatalf("cross-tenant reason = %q, want %q", cerr.Reason, CeremonyTenant)
	}
	var n int
	if err := p.owner.QueryRow(ctx,
		`SELECT count(*) FROM studio.grant_ceremonies WHERE id = $1 AND consumed_at IS NOT NULL`, cA).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("cross-tenant attempt consumed the ceremony")
	}
}

// TestGrantCeremonyPrivilegeDB proves R3.1/R3.4 by privilege, not
// convention: the application role can neither register ceremonies
// nor touch the ledger table directly (complement to parity rows).
func TestGrantCeremonyPrivilegeDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	s := testStore(p)
	sub := workload(t, p, "k2-h2-priv", "mini-h2")
	g, err := s.Request(ctx, "k2-h2-priv", SubjectWorkload, sub, "o", []string{"read"}, nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	try := func(name, sql string, args ...any) {
		t.Helper()
		if _, err := p.app.Exec(ctx, sql, args...); err == nil {
			t.Fatalf("%s: app-role write succeeded", name)
		} else if !strings.Contains(strings.ToLower(err.Error()), "permission denied") {
			t.Fatalf("%s: wrong error: %v", name, err)
		}
	}
	try("register", `SELECT studio.ceremony_register('f','k2-h2-priv',$1,'mallory','grant-activate','fp','')`, g.ID)
	try("insert", `INSERT INTO studio.grant_ceremonies (id, tenant_id, grant_id, actor, purpose, fingerprint) VALUES ('f','k2-h2-priv',$1,'m','grant-activate','fp')`, g.ID)
	try("update", `UPDATE studio.grant_ceremonies SET consumed_at = now() WHERE tenant_id = 'k2-h2-priv'`)
	try("delete", `DELETE FROM studio.grant_ceremonies WHERE tenant_id = 'k2-h2-priv'`)
	if _, err := p.app.Exec(ctx, `SELECT 1 FROM studio.grant_ceremonies`); err == nil {
		t.Fatal("app-role ledger SELECT succeeded")
	} else if !strings.Contains(strings.ToLower(err.Error()), "permission denied") {
		t.Fatalf("select: wrong error: %v", err)
	}
	// ...while the privileged path still works (proves the test
	// setup, not just the denials).
	if _, err := RegisterCeremony(ctx, p.owner, "k2-h2-priv", g.ID, "boss", CeremonyPurpose, ""); err != nil {
		t.Fatalf("owner registration: %v", err)
	}
}

// TestGrantCeremonyRaceDB proves single-use under a cross-grant race:
// one ceremony presented for two grants concurrently activates
// exactly one of them; the loser is refused and nothing double-spends.
func TestGrantCeremonyRaceDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	s := testStore(p)
	const tn = "k2-h2-race"
	sub := workload(t, p, tn, "mini-h2")
	mk := func(obj string) string {
		t.Helper()
		g, err := s.Request(ctx, tn, SubjectWorkload, sub, obj, []string{"read"}, nil, "test")
		if err != nil {
			t.Fatal(err)
		}
		return g.ID
	}
	g1, g2 := mk("r1"), mk("r2")
	c, err := RegisterCeremony(ctx, p.owner, tn, g1, "boss", CeremonyPurpose, "")
	if err != nil {
		t.Fatal(err)
	}
	var wins int
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			target := g1
			if i%2 == 1 {
				target = g2
			}
			if _, err := s.Activate(ctx, tn, target, c, "test-actor"); err == nil {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("cross-grant race produced %d winners, want 1", wins)
	}
	var s1, s2 string
	if err := p.owner.QueryRow(ctx,
		`SELECT state FROM studio.capability_grants WHERE tenant_id = $1 AND id = $2`, tn, g1).Scan(&s1); err != nil {
		t.Fatal(err)
	}
	if err := p.owner.QueryRow(ctx,
		`SELECT state FROM studio.capability_grants WHERE tenant_id = $1 AND id = $2`, tn, g2).Scan(&s2); err != nil {
		t.Fatal(err)
	}
	if s1 != StateActive || s2 != StatePending {
		t.Fatalf("states = (%q,%q), want (active,pending)", s1, s2)
	}
}

// TestGrantAuditCleanDB proves audit rows carry the grant decision
// trail and never credentials: no token material in any details.
func TestGrantAuditCleanDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	const tn = "k2-audit"
	sub := workload(t, p, tn, "mini-g")
	s := testStore(p)

	g, err := s.Request(ctx, tn, SubjectWorkload, sub, "box:file:9", []string{"read"}, nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	mustActivate(t, s, p, tn, g.ID, "approve:11")
	_ = s.Evaluate(ctx, tn, SubjectWorkload, sub, "box:file:9", "read")
	rows, err := p.owner.Query(ctx,
		`SELECT action, details::text FROM app.audit_events WHERE tenant_id = $1 AND action LIKE 'grant.%'`, tn)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var n int
	for rows.Next() {
		var action, details string
		if err := rows.Scan(&action, &details); err != nil {
			t.Fatal(err)
		}
		n++
		lower := strings.ToLower(details)
		for _, tell := range []string{"token", "secret", "password", "bearer"} {
			if strings.Contains(lower, tell) {
				t.Fatalf("%s details leak %q: %s", action, tell, details)
			}
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if n < 3 {
		t.Fatalf("only %d grant audit rows, want >= 3", n)
	}
}
