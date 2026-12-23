package operator

// Budget reservation reconciliation battery (R-2): every refusal and both
// mutation happy paths, correlated through the kernel journal store. DB legs
// need TEST_MINIAPP_DATABASE_URL (the runtime Docker PG18 lane) and skip
// honestly without it.

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/broker"
	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/pgutil"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
)

func budgetGrants() authz.Policy {
	return authz.NewStaticPolicy([]authz.Grant{
		{Subject: "op-alice", Object: "operator", Operation: "budgetreconcile"},
		{Subject: "op-alice", Object: "operator", Operation: "budgetsettle"},
		{Subject: "op-alice", Object: "operator", Operation: "budgetrelease"},
		{Subject: "op-alice", Object: "operator", Operation: "budgetvoid"},
	})
}

// budgetWorld extends the operator world with the broker schema and an
// operator role policy covering the budget verbs (same lane scaffolding as
// runtime/fx's budget composition test).
func budgetWorld(t *testing.T) *opWorld {
	t.Helper()
	w := newOpWorld(t)
	ctx := context.Background()
	dsn := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	pol, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	modDir, err := dbenv.FrameworkModuleDir(ctx, ".")
	if err != nil {
		t.Fatal(err)
	}
	if err := dbenv.ApplyFrameworkBaseline(ctx, dsn, modDir, pol); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	if err := dbenv.EnsureLiveRole(ctx, w.pool); err != nil {
		t.Fatalf("live role: %v", err)
	}
	if err := broker.Migrate(ctx, dsn, pol); err != nil {
		t.Fatalf("broker migrate: %v", err)
	}
	if _, err := w.pool.Exec(ctx,
		`TRUNCATE studio.broker_budget_reservations, studio.broker_budgets`); err != nil {
		t.Fatalf("truncate broker: %v", err)
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	op, err := New(ctx, Config{Pool: w.pool, Auth: budgetGrants(), DevStudioRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(op.Close)
	w.op = op
	return w
}

// reserveHold seeds one budget row and one retained reservation.
func reserveHold(t *testing.T, w *opWorld, tenant, scope, id string, amount int64) {
	t.Helper()
	ctx := context.Background()
	if err := broker.SetBudget(ctx, w.pool, tenant, scope, 1000); err != nil {
		t.Fatal(err)
	}
	if _, err := broker.Reserve(ctx, w.pool, tenant, scope, id, amount); err != nil {
		t.Fatalf("reserve %s: %v", id, err)
	}
}

// stageEffect walks one journal effect to state via the public K5 API:
// PENDING (open only), ATTEMPTING (open + begin), or a decided terminal.
func stageEffect(t *testing.T, w *opWorld, tenant, ns, key, state string) journal.Key {
	t.Helper()
	ctx := context.Background()
	k := journal.Key{Tenant: tenant, Namespace: ns, Key: key}
	js := w.ks.Journal()
	if _, err := js.Open(ctx, k); err != nil {
		t.Fatalf("open: %v", err)
	}
	if state == journal.StatePending {
		return k
	}
	a, err := js.BeginAttempt(ctx, k)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if state == journal.StateAttempting {
		return k
	}
	if err := js.Decide(ctx, k, a.Number, state, "test decision"); err != nil {
		t.Fatalf("decide %s: %v", state, err)
	}
	return k
}

// reservationID renders fx's reservation identity for one effect attempt.
func reservationID(tenant, ns, key string) string {
	return fmt.Sprintf("%s/%s/%s/attempt-1/try-1", tenant, ns, key)
}

// reservationIDAttempt renders one attempt's reservation identity.
func reservationIDAttempt(tenant, ns, key string, attempt int) string {
	return fmt.Sprintf("%s/%s/%s/attempt-%d/try-1", tenant, ns, key, attempt)
}

// reservationSnapshot records every reservation state (all tenants) so
// read-only and refused paths can prove zero mutation.
func reservationSnapshot(t *testing.T, w *opWorld) map[string]string {
	t.Helper()
	rows, err := w.pool.Query(context.Background(),
		`SELECT tenant_id || '|' || reservation_id, state FROM studio.broker_budget_reservations`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, state string
		if err := rows.Scan(&id, &state); err != nil {
			t.Fatal(err)
		}
		out[id] = state
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// reservationState reads one reservation's state ("" when absent).
func reservationState(t *testing.T, w *opWorld, tenant, id string) string {
	t.Helper()
	rows, err := broker.ListReservations(context.Background(), w.pool, tenant, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.ReservationID == id {
			return r.State
		}
	}
	return ""
}

// reservedMinor reads the budget row's outstanding hold.
func reservedMinor(t *testing.T, w *opWorld, tenant, scope string) int64 {
	t.Helper()
	var n int64
	if err := w.pool.QueryRow(context.Background(),
		`SELECT reserved_minor FROM studio.broker_budgets WHERE tenant_id = $1 AND scope = $2`,
		tenant, scope).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestBudgetReconcile: every recommendation from the correlated effect state,
// zero mutation, tenant isolation, role gate.
func TestBudgetReconcile(t *testing.T) {
	w := budgetWorld(t)
	ctx := context.Background()
	cases := []struct {
		key   string
		state string // "" = no journal effect
		want  string
	}{
		{"confirmed", journal.StateConfirmed, BudgetRecommendSettle},
		{"failed", journal.StateFailed, BudgetRecommendRelease},
		{"unknown", journal.StateUnknown, BudgetRecommendHold},
		{"inflight", journal.StateAttempting, BudgetRecommendHold},
		{"unstarted", journal.StatePending, BudgetRecommendHold},
		{"absent", "", BudgetRecommendHold},
	}
	for i, c := range cases {
		if c.state != "" {
			stageEffect(t, w, "tenA", "ns", c.key, c.state)
		}
		reserveHold(t, w, "tenA", "reconcile-scope", reservationID("tenA", "ns", c.key), int64(10*(i+1)))
	}
	// A malformed id reports unknown (never acts); a foreign tenant's hold is invisible.
	reserveHold(t, w, "tenA", "reconcile-scope", "garbage-id", 5)
	reserveHold(t, w, "tenB", "reconcile-scope", reservationID("tenB", "ns", "confirmed"), 7)
	before := reservationSnapshot(t, w)
	rows, err := w.op.BudgetReconcile(ctx, "tenA", "op-alice")
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]BudgetReconciliation{}
	for _, r := range rows {
		byID[r.ReservationID] = r
		if r.ReservationID == reservationID("tenB", "ns", "confirmed") {
			t.Fatal("cross-tenant reservation listed")
		}
	}
	for _, c := range cases {
		got, ok := byID[reservationID("tenA", "ns", c.key)]
		if !ok {
			t.Fatalf("reservation %s missing from report", c.key)
		}
		if got.Recommendation != c.want {
			t.Fatalf("%s recommendation = %q (want %q; reason %q)", c.key, got.Recommendation, c.want, got.Reason)
		}
		if got.State != broker.ReservationReserved || got.AmountMinor == 0 || got.CreatedAt.IsZero() {
			t.Fatalf("%s row = %+v", c.key, got)
		}
		if got.Attempt != 1 || got.Try != 1 {
			t.Fatalf("%s identity = attempt %d try %d (want 1/1)", c.key, got.Attempt, got.Try)
		}
		if c.state == "" {
			if got.EffectState != "" {
				t.Fatalf("%s effect = %q (want absent)", c.key, got.EffectState)
			}
		} else if got.EffectState != c.state {
			t.Fatalf("%s effect = %q (want %q)", c.key, got.EffectState, c.state)
		}
	}
	if mal, ok := byID["garbage-id"]; !ok || mal.Recommendation != BudgetRecommendUnknown {
		t.Fatalf("malformed id report = %+v, %v", mal, ok)
	}
	// Read-only: every reservation state is unchanged.
	after := reservationSnapshot(t, w)
	for id, state := range before {
		if after[id] != state {
			t.Fatalf("reconcile mutated %s: %s → %s", id, state, after[id])
		}
	}
	if len(after) != len(before) {
		t.Fatalf("reconcile changed row count: %d → %d", len(before), len(after))
	}
	// Role gate.
	if _, err := w.op.BudgetReconcile(ctx, "tenA", "nobody"); err == nil {
		t.Fatal("unroled reconcile ACCEPTED")
	}
}

// TestBudgetSettle: settle only on CONFIRMED, with evidence and bounded actual.
func TestBudgetSettle(t *testing.T) {
	w := budgetWorld(t)
	ctx := context.Background()
	// Happy path: CONFIRMED effect, held 100, actual 40.
	id := reservationID("tenA", "ns", "ok")
	stageEffect(t, w, "tenA", "ns", "ok", journal.StateConfirmed)
	reserveHold(t, w, "tenA", "settle-scope", id, 100)
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", id, 40, "provider receipt R-1"); err != nil {
		t.Fatal(err)
	}
	if got := reservationState(t, w, "tenA", id); got != broker.ReservationSettled {
		t.Fatalf("state = %q", got)
	}
	if n := reservedMinor(t, w, "tenA", "settle-scope"); n != 0 {
		t.Fatalf("reserved_minor = %d (want 0 after settle)", n)
	}
	b, exists, err := broker.GetBudget(ctx, w.pool, "tenA", "settle-scope")
	if err != nil || !exists || b.SpentMinor != 40 {
		t.Fatalf("budget = %+v, %v, %v", b, exists, err)
	}
	// Idempotent replay: broker no-ops a settled reservation.
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", id, 40, "replay"); err != nil {
		t.Fatalf("re-settle: %v", err)
	}

	// Evidence and amount refusals (effect is CONFIRMED throughout).
	id2 := reservationID("tenA", "ns", "bounded")
	stageEffect(t, w, "tenA", "ns", "bounded", journal.StateConfirmed)
	reserveHold(t, w, "tenA", "settle-scope", id2, 50)
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", id2, 10, "  "); err == nil {
		t.Fatal("evidence-less settle ACCEPTED")
	}
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", id2, -1, "ev"); err == nil {
		t.Fatal("negative settle ACCEPTED")
	}
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", id2, 51, "ev"); err == nil {
		t.Fatal("settle above held ACCEPTED")
	}
	if got := reservationState(t, w, "tenA", id2); got != broker.ReservationReserved {
		t.Fatalf("refused settle mutated state to %q", got)
	}

	// Effect-state refusals.
	for _, c := range []struct{ key, state string }{
		{"failed-effect", journal.StateFailed},
		{"unknown-effect", journal.StateUnknown},
		{"inflight-effect", journal.StateAttempting},
	} {
		rid := reservationID("tenA", "ns", c.key)
		stageEffect(t, w, "tenA", "ns", c.key, c.state)
		reserveHold(t, w, "tenA", "settle-scope", rid, 10)
		if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", rid, 5, "ev"); err == nil {
			t.Fatalf("settle with effect %s ACCEPTED", c.state)
		}
	}
	absent := reservationID("tenA", "ns", "no-effect")
	reserveHold(t, w, "tenA", "settle-scope", absent, 10)
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", absent, 5, "ev"); err == nil {
		t.Fatal("settle without a journal effect ACCEPTED")
	}

	// Cross-tenant, malformed, role.
	foreign := reservationID("tenB", "ns", "ok")
	reserveHold(t, w, "tenB", "settle-scope", foreign, 10)
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", foreign, 5, "ev"); err == nil {
		t.Fatal("cross-tenant settle ACCEPTED")
	}
	if got := reservationState(t, w, "tenB", foreign); got != broker.ReservationReserved {
		t.Fatalf("cross-tenant settle mutated state to %q", got)
	}
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", "garbage", 5, "ev"); err == nil {
		t.Fatal("malformed reservation id ACCEPTED")
	}
	if err := w.op.BudgetSettle(ctx, "tenA", "nobody", id2, 5, "ev"); err == nil {
		t.Fatal("unroled settle ACCEPTED")
	}
}

// TestBudgetRelease: release only on FAILED or no attempt; UNKNOWN never.
func TestBudgetRelease(t *testing.T) {
	w := budgetWorld(t)
	ctx := context.Background()
	// FAILED effect → release returns the hold.
	id := reservationID("tenA", "ns", "failed")
	stageEffect(t, w, "tenA", "ns", "failed", journal.StateFailed)
	reserveHold(t, w, "tenA", "release-scope", id, 100)
	if err := w.op.BudgetRelease(ctx, "tenA", "op-alice", id, "provider says not applied"); err != nil {
		t.Fatal(err)
	}
	if got := reservationState(t, w, "tenA", id); got != broker.ReservationReleased {
		t.Fatalf("state = %q", got)
	}
	if n := reservedMinor(t, w, "tenA", "release-scope"); n != 0 {
		t.Fatalf("reserved_minor = %d (want 0 after release)", n)
	}
	b, _, err := broker.GetBudget(ctx, w.pool, "tenA", "release-scope")
	if err != nil || b.SpentMinor != 0 {
		t.Fatalf("budget = %+v, %v (release must not spend)", b, err)
	}
	// Absent effect → release (nothing could have been recorded as sent).
	absent := reservationID("tenA", "ns", "absent")
	reserveHold(t, w, "tenA", "release-scope", absent, 20)
	if err := w.op.BudgetRelease(ctx, "tenA", "op-alice", absent, "no journal row"); err != nil {
		t.Fatalf("absent release: %v", err)
	}
	// Effect opened but never attempted (zero attempt rows) → release.
	pending := reservationID("tenA", "ns", "pending")
	stageEffect(t, w, "tenA", "ns", "pending", journal.StatePending)
	reserveHold(t, w, "tenA", "release-scope", pending, 20)
	if err := w.op.BudgetRelease(ctx, "tenA", "op-alice", pending, "never attempted"); err != nil {
		t.Fatalf("zero-attempt release: %v", err)
	}

	// UNKNOWN is quarantine: never released, never mutated.
	unknown := reservationID("tenA", "ns", "unknown")
	stageEffect(t, w, "tenA", "ns", "unknown", journal.StateUnknown)
	reserveHold(t, w, "tenA", "release-scope", unknown, 30)
	if err := w.op.BudgetRelease(ctx, "tenA", "op-alice", unknown, "guess"); err == nil {
		t.Fatal("UNKNOWN release ACCEPTED")
	}
	if got := reservationState(t, w, "tenA", unknown); got != broker.ReservationReserved {
		t.Fatalf("UNKNOWN release mutated state to %q", got)
	}
	// CONFIRMED and in-flight effects refuse too.
	for _, c := range []struct{ key, state string }{
		{"confirmed", journal.StateConfirmed},
		{"inflight", journal.StateAttempting},
	} {
		rid := reservationID("tenA", "ns", c.key)
		stageEffect(t, w, "tenA", "ns", c.key, c.state)
		reserveHold(t, w, "tenA", "release-scope", rid, 10)
		if err := w.op.BudgetRelease(ctx, "tenA", "op-alice", rid, "ev"); err == nil {
			t.Fatalf("release with effect %s ACCEPTED", c.state)
		}
	}
	// Evidence, tenant, id, role.
	id2 := reservationID("tenA", "ns", "failed-2")
	stageEffect(t, w, "tenA", "ns", "failed-2", journal.StateFailed)
	reserveHold(t, w, "tenA", "release-scope", id2, 10)
	if err := w.op.BudgetRelease(ctx, "tenA", "op-alice", id2, " "); err == nil {
		t.Fatal("evidence-less release ACCEPTED")
	}
	foreign := reservationID("tenB", "ns", "failed-2")
	stageEffect(t, w, "tenB", "ns", "failed-2", journal.StateFailed)
	reserveHold(t, w, "tenB", "release-scope", foreign, 10)
	if err := w.op.BudgetRelease(ctx, "tenA", "op-alice", foreign, "ev"); err == nil {
		t.Fatal("cross-tenant release ACCEPTED")
	}
	if got := reservationState(t, w, "tenB", foreign); got != broker.ReservationReserved {
		t.Fatalf("cross-tenant release mutated state to %q", got)
	}
	if err := w.op.BudgetRelease(ctx, "tenA", "op-alice", "garbage", "ev"); err == nil {
		t.Fatal("malformed reservation id ACCEPTED")
	}
	if err := w.op.BudgetRelease(ctx, "tenA", "nobody", id2, "ev"); err == nil {
		t.Fatal("unroled release ACCEPTED")
	}
}

// TestBudgetReleaseEvidenceFloor covers the adversarial findings: an
// ambiguous reservation id resolves through the journal, an absent effect is
// only releaseable when no attempt was ever authorized, and refusals are
// audited.
func TestBudgetReleaseEvidenceFloor(t *testing.T) {
	w := budgetWorld(t)
	ctx := context.Background()

	// 1. Slashed namespace: the id's split is ambiguous, the journal decides.
	slashID := "tenA/a/b/k/attempt-1/try-1"
	stageEffect(t, w, "tenA", "a/b", "k", journal.StateConfirmed)
	reserveHold(t, w, "tenA", "slash-scope", slashID, 30)
	rows, err := w.op.BudgetReconcile(ctx, "tenA", "op-alice")
	if err != nil {
		t.Fatal(err)
	}
	var rec *BudgetReconciliation
	for i := range rows {
		if rows[i].ReservationID == slashID {
			rec = &rows[i]
		}
	}
	if rec == nil || rec.EffectState != journal.StateConfirmed || rec.Recommendation != BudgetRecommendSettle {
		t.Fatalf("slash reconciliation = %+v", rec)
	}
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", slashID, 20, "ev"); err != nil {
		t.Fatalf("slash settle: %v", err)
	}

	// 2. No effect row, but an attempt WAS authorized: release refuses.
	authzOnly := reservationID("tenA", "ns", "authz-only")
	reserveHold(t, w, "tenA", "release-scope", authzOnly, 20)
	if err := pgutil.InTenantTx(ctx, w.pool, "tenA", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO miniapp_effect_attempt_authz
(tenant, namespace, op_key, attempt, principal, version, request_digest) VALUES ($1,$2,$3,1,'p',1,repeat('a',64))`,
			"tenA", "ns", "authz-only")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := w.op.BudgetRelease(ctx, "tenA", "op-alice", authzOnly, "guess"); err == nil {
		t.Fatal("release without proof of no-send ACCEPTED")
	}
	if got := reservationState(t, w, "tenA", authzOnly); got != broker.ReservationReserved {
		t.Fatalf("refused release mutated state to %q", got)
	}

	// 3. Refusals are audited.
	if err := w.op.BudgetRelease(ctx, "tenA", "op-alice", "garbage", "ev"); err == nil {
		t.Fatal("malformed id ACCEPTED")
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM kernel_audit_events
WHERE tenant = 'tenA' AND action = 'op.budgetrelease' AND outcome = 'refused'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("refused release left no audit row")
	}
}

// TestBudgetSettleOnlyConfirmingAttempt pins AR-01: two retained holds for one
// confirmed effect can never both settle, and no-op settlements are audited
// distinctly from real ones.
func TestBudgetSettleOnlyConfirmingAttempt(t *testing.T) {
	w := budgetWorld(t)
	ctx := context.Background()
	stageEffect(t, w, "tenA", "ns", "multi", journal.StateConfirmed)
	older := reservationIDAttempt("tenA", "ns", "multi", 1)
	newer := reservationIDAttempt("tenA", "ns", "multi", 2)
	reserveHold(t, w, "tenA", "multi-scope", older, 10)
	reserveHold(t, w, "tenA", "multi-scope", newer, 10)

	rows, err := w.op.BudgetReconcile(ctx, "tenA", "op-alice")
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]BudgetReconciliation{}
	for _, r := range rows {
		byID[r.ReservationID] = r
	}
	if got := byID[older].Recommendation; got != BudgetRecommendHold {
		t.Fatalf("older hold recommendation = %q, want hold (duplicate)", got)
	}
	if got := byID[newer].Recommendation; got != BudgetRecommendSettle {
		t.Fatalf("newer hold recommendation = %q, want settle (primary)", got)
	}
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", newer, 10, "ev"); err != nil {
		t.Fatal(err)
	}
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", older, 10, "ev"); err == nil {
		t.Fatal("settled a second hold for the same effect (double charge)")
	}
	// Same amount again: a reported no-op, never a second "ok" audit.
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", newer, 10, "ev"); err != nil {
		t.Fatal(err)
	}
	count := func(outcome string) int {
		t.Helper()
		var n int
		if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM kernel_audit_events
WHERE action = 'op.budgetsettle' AND outcome = $1`, outcome).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if got := count("ok"); got != 1 {
		t.Fatalf("ok settlements = %d, want 1", got)
	}
	if got := count("already-settled"); got != 1 {
		t.Fatalf("already-settled audits = %d, want 1", got)
	}
	// A different amount is a conflict, not a silent success.
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", newer, 5, "ev"); err == nil {
		t.Fatal("different-amount re-settle accepted")
	}
}

// TestNoSendProofArmsTenantContext is the structural regression for AR-06:
// every database call in the proof must run inside InTenantTx (receiver tx),
// never on the bare pool or an alias (forced RLS would hide rows and the
// proof would fail open).
func TestNoSendProofArmsTenantContext(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "budget.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var fn *ast.FuncDecl
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == "noSendProof" {
			fn = fd
		}
	}
	if fn == nil {
		t.Fatal("noSendProof not found")
	}
	armed, bare := false, false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		switch sel.Sel.Name {
		case "InTenantTx":
			armed = true
		case "QueryRow", "Query", "Exec":
			if id, ok := sel.X.(*ast.Ident); !ok || id.Name != "tx" {
				bare = true
			}
		}
		return true
	})
	if !armed || bare {
		t.Fatalf("noSendProof must read inside InTenantTx through tx (armed=%v bareOrAliased=%v)", armed, bare)
	}
}

// TestBudgetVoidDuplicateHold is the R25-01 stranded-hold recovery: once one
// hold of a confirmed effect is settled, a duplicate reserved hold is voided
// (no spend), and only then is nothing left reserved.
func TestBudgetVoidDuplicateHold(t *testing.T) {
	w := budgetWorld(t)
	ctx := context.Background()
	const h1 = "tenA/ns/dup/attempt-1/try-1"
	const h2 = "tenA/ns/dup/attempt-2/try-1"
	stageEffect(t, w, "tenA", "ns", "dup", journal.StateConfirmed)
	reserveHold(t, w, "tenA", "void-scope", h1, 100)
	reserveHold(t, w, "tenA", "void-scope", h2, 100)

	// No settled sibling yet: voiding would destroy the only hold.
	if err := w.op.BudgetVoid(ctx, "tenA", "op-alice", h2, "premature"); err == nil {
		t.Fatal("voided without a settled sibling")
	}
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", h1, 40, "provider receipt"); err != nil {
		t.Fatal(err)
	}
	// Held-effect replay: settling the same hold again is an idempotent no-op.
	if err := w.op.BudgetSettle(ctx, "tenA", "op-alice", h1, 40, "replay"); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if err := w.op.BudgetVoid(ctx, "tenA", "op-alice", h2, "duplicate hold of one send"); err != nil {
		t.Fatal(err)
	}
	if n := reservedMinor(t, w, "tenA", "void-scope"); n != 0 {
		t.Fatalf("stranded reserved = %d, want 0", n)
	}
	b, exists, err := broker.GetBudget(ctx, w.pool, "tenA", "void-scope")
	if err != nil || !exists || b.SpentMinor != 40 {
		t.Fatalf("budget = %+v %v %v, want spent 40", b, exists, err)
	}
	// The settled hold is never voidable, and a void is one-shot.
	if err := w.op.BudgetVoid(ctx, "tenA", "op-alice", h1, "ev"); err == nil {
		t.Fatal("voided the settled hold")
	}
	if err := w.op.BudgetVoid(ctx, "tenA", "op-alice", h2, "ev"); err == nil {
		t.Fatal("voided a released hold twice")
	}
	// The role gate applies.
	if err := w.op.BudgetVoid(ctx, "tenA", "nobody", h2, "ev"); err == nil {
		t.Fatal("unroled void accepted")
	}
}
