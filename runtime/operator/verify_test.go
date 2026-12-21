package operator

// PH4-11 verifier tests on disposable PG18 (newOpWorld migrates the kernel
// stores): a clean receipt/audit/journal set verifies, unilateral rewrites and
// deletions are detected, and a credential canary is reported without its
// value. Needs TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
)

const verifyTenant = "t-verify"

type seededAttempt struct {
	attempt  int
	outcome  string
	evidence string
}

// seedEffect writes the journal row, receipts and cross-linked audit rows for
// one effect, exactly like the atomic decider does.
func seedEffect(t *testing.T, pool *pgxpool.Pool, ns, op, finalState string, attempts []seededAttempt) {
	t.Helper()
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO kernel_effects (tenant, namespace, op, state, version)
VALUES ($1,$2,$3,$4,$5)`, verifyTenant, ns, op, finalState, len(attempts)+1); err != nil {
		t.Fatal(err)
	}
	for _, a := range attempts {
		digest := minirun.EffectDigest(journal.Key{Tenant: verifyTenant, Namespace: ns, Key: op},
			a.attempt, a.outcome, a.evidence)
		ev, _ := json.Marshal(map[string]string{"evidence": a.evidence})
		if _, err := pool.Exec(ctx, `INSERT INTO kernel_receipts
(tenant, namespace, op, attempt, outcome, evidence, actor, digest)
VALUES ($1,$2,$3,$4,$5,$6,'u1',$7)`, verifyTenant, ns, op, a.attempt, a.outcome, string(ev), digest); err != nil {
			t.Fatal(err)
		}
		corr := verifyTenant + "/" + ns + "/" + op + "/attempt-" + strconv.Itoa(a.attempt)
		if _, err := pool.Exec(ctx, `INSERT INTO kernel_audit_events
(tenant, actor, action, outcome, details, object, correlation_id, provenance, digest)
VALUES ($1,'u1','effect.decided','ok',$2,'obj',$3,'kernel/minirun',$4)`,
			verifyTenant, map[string]string{"op": op}, corr, digest); err != nil {
			t.Fatal(err)
		}
	}
}

func cleanAttempts() []seededAttempt {
	return []seededAttempt{
		{attempt: 1, outcome: "FAILED", evidence: "not-applied: provider 503"},
		{attempt: 2, outcome: "CONFIRMED", evidence: "ok: response summary"},
	}
}

func requireFinding(t *testing.T, findings []Finding, kind, substr string) {
	t.Helper()
	for _, f := range findings {
		if f.Kind == kind && strings.Contains(f.Detail, substr) {
			return
		}
	}
	t.Fatalf("no %s finding containing %q in %v", kind, substr, findings)
}

func TestVerifyCleanSet(t *testing.T) {
	w := newOpWorld(t)
	seedEffect(t, w.pool, "fx.job", "e1", "CONFIRMED", cleanAttempts())
	got, err := VerifyReceipts(context.Background(), w.pool, verifyTenant)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("clean set reported %v", got)
	}
}

func TestVerifyDetectsTamper(t *testing.T) {
	ctx := context.Background()
	t.Run("receipt rewrite", func(t *testing.T) {
		w := newOpWorld(t)
		seedEffect(t, w.pool, "fx.job", "e1", "CONFIRMED", cleanAttempts())
		if _, err := w.pool.Exec(ctx, `UPDATE kernel_receipts SET outcome = 'FORGED'
WHERE tenant = $1 AND op = 'e1' AND attempt = 2`, verifyTenant); err != nil {
			t.Fatal(err)
		}
		got, err := VerifyReceipts(ctx, w.pool, verifyTenant)
		if err != nil {
			t.Fatal(err)
		}
		requireFinding(t, got, FindingTamper, "does not match its digest")
	})
	t.Run("receipt delete", func(t *testing.T) {
		w := newOpWorld(t)
		seedEffect(t, w.pool, "fx.job", "e1", "CONFIRMED", cleanAttempts())
		if _, err := w.pool.Exec(ctx, `DELETE FROM kernel_receipts
WHERE tenant = $1 AND op = 'e1' AND attempt = 2`, verifyTenant); err != nil {
			t.Fatal(err)
		}
		got, err := VerifyReceipts(ctx, w.pool, verifyTenant)
		if err != nil {
			t.Fatal(err)
		}
		requireFinding(t, got, FindingTamper, "has no receipt")
	})
	t.Run("audit digest rewrite", func(t *testing.T) {
		w := newOpWorld(t)
		seedEffect(t, w.pool, "fx.job", "e1", "CONFIRMED", cleanAttempts())
		if _, err := w.pool.Exec(ctx, `UPDATE kernel_audit_events SET digest = repeat('a',64)
WHERE tenant = $1 AND action = 'effect.decided' AND correlation_id LIKE '%attempt-2'`, verifyTenant); err != nil {
			t.Fatal(err)
		}
		got, err := VerifyReceipts(ctx, w.pool, verifyTenant)
		if err != nil {
			t.Fatal(err)
		}
		requireFinding(t, got, FindingTamper, "no K4 audit event cross-links")
	})
	t.Run("resolved effect accepted", func(t *testing.T) {
		w := newOpWorld(t)
		seedEffect(t, w.pool, "fx.job", "e1", "CONFIRMED",
			[]seededAttempt{{attempt: 1, outcome: "UNKNOWN", evidence: "unknown: timeout"}})
		if _, err := w.pool.Exec(ctx, `UPDATE kernel_effects SET resolved_evidence = 'reconciled: provider applied'
WHERE tenant = $1 AND op = 'e1'`, verifyTenant); err != nil {
			t.Fatal(err)
		}
		got, err := VerifyReceipts(ctx, w.pool, verifyTenant)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 {
			t.Fatalf("resolved effect reported %v", got)
		}
	})
	t.Run("unresolved mismatch still detected", func(t *testing.T) {
		w := newOpWorld(t)
		seedEffect(t, w.pool, "fx.job", "e1", "CONFIRMED",
			[]seededAttempt{{attempt: 1, outcome: "UNKNOWN", evidence: "unknown: timeout"}})
		got, err := VerifyReceipts(ctx, w.pool, verifyTenant)
		if err != nil {
			t.Fatal(err)
		}
		requireFinding(t, got, FindingTamper, "journal state")
	})
	t.Run("journal rewrite", func(t *testing.T) {
		w := newOpWorld(t)
		seedEffect(t, w.pool, "fx.job", "e1", "CONFIRMED", cleanAttempts())
		if _, err := w.pool.Exec(ctx, `UPDATE kernel_effects SET state = 'FAILED'
WHERE tenant = $1 AND op = 'e1'`, verifyTenant); err != nil {
			t.Fatal(err)
		}
		got, err := VerifyReceipts(ctx, w.pool, verifyTenant)
		if err != nil {
			t.Fatal(err)
		}
		requireFinding(t, got, FindingTamper, "journal state")
	})
}

func TestVerifyDetectsCredentialCanary(t *testing.T) {
	w := newOpWorld(t)
	canary := "sk-live-abcdefghijklmnopqrstuvwx"
	seedEffect(t, w.pool, "fx.job", "e1", "CONFIRMED",
		[]seededAttempt{{attempt: 1, outcome: "CONFIRMED", evidence: "ok " + canary}})
	got, err := VerifyReceipts(context.Background(), w.pool, verifyTenant)
	if err != nil {
		t.Fatal(err)
	}
	requireFinding(t, got, FindingLeak, "credential-shaped span")
	for _, f := range got {
		if strings.Contains(f.Detail, canary) {
			t.Fatalf("finding leaked the canary value: %s", f.Detail)
		}
	}
}

func TestVerifyRefusesEmptyTenant(t *testing.T) {
	if _, err := VerifyReceipts(context.Background(), nil, ""); err == nil {
		t.Fatal("empty tenant accepted")
	}
}

// TestVerifyReceiptsMethodAuthorizes: the operator action requires the role
// grant and writes one attributed audit row.
func TestVerifyReceiptsMethodAuthorizes(t *testing.T) {
	w := newOpWorld(t)
	seedEffect(t, w.pool, "fx.job", "e1", "CONFIRMED", cleanAttempts())
	ctx := context.Background()
	findings, err := w.op.VerifyReceipts(ctx, verifyTenant, "op-alice")
	if err != nil || len(findings) != 0 {
		t.Fatalf("verify = %v, %v", findings, err)
	}
	if _, err := w.op.VerifyReceipts(ctx, verifyTenant, "op-bob"); err == nil {
		t.Fatal("unauthorized actor accepted")
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM kernel_audit_events
WHERE action = 'op.verifyreceipts' AND actor = 'op-alice'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("audit rows = %d, want 1", n)
	}
}
