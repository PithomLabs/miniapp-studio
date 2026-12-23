package execa

// PH2-06 reference approval policy: every binding is enforced in-transaction,
// consumption is one-time, and a denied attempt leaves the approval untouched.

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

func insertApproval(t *testing.T, pool *pgxpool.Pool, id, principal, subject, perm, digest string, rev uint64, consumed bool, expires time.Time) {
	t.Helper()
	insertApprovalFor(t, pool, "t", id, principal, subject, perm, digest, rev, consumed, expires)
}

func insertApprovalFor(t *testing.T, pool *pgxpool.Pool, tenant, id, principal, subject, perm, digest string, rev uint64, consumed bool, expires time.Time) {
	t.Helper()
	var consumedAt any
	if consumed {
		consumedAt = time.Now()
	}
	if _, err := pool.Exec(context.Background(), `INSERT INTO miniapp_approval_records
(tenant_id, approval_id, principal, subject_id, revision, digest, permission, consumed_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (tenant_id, approval_id) DO UPDATE SET consumed_at = EXCLUDED.consumed_at`,
		tenant, id, principal, subject, rev, digest, perm, consumedAt, expires); err != nil {
		t.Fatal(err)
	}
}

func TestReferenceApprovalPolicy(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE miniapp_approval_records`); err != nil {
		t.Fatal(err)
	}
	expires := time.Now().Add(time.Hour)
	base := ApprovalRequest{Tenant: "t", Principal: "u1", Operation: "t.put", LogicalKey: "k:1",
		InputFingerprint: "sha256:fp", Permission: "t.write", ApprovalRef: "ap-ok", Revision: 7}

	try := func(req ApprovalRequest) error {
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		return (ReferenceApprovalPolicy{}).Authorize(ctx, tx, req)
	}

	// Success consumes exactly once (committed transaction).
	insertApproval(t, pool, "ap-ok", "u1", "t.put:k:1", "t.write", "sha256:fp", 7, false, expires)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := (ReferenceApprovalPolicy{}).Authorize(ctx, tx, base); err != nil {
		t.Fatalf("valid approval denied: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := try(base); err == nil {
		t.Fatal("already-consumed approval accepted")
	}

	// Rollback: a denied attempt must not consume the approval.
	insertApproval(t, pool, "ap-rb", "u1", "t.put:k:1", "t.write", "sha256:fp", 7, false, expires)
	wrong := base
	wrong.ApprovalRef = "ap-rb"
	wrong.Principal = "u2"
	if err := try(wrong); err == nil {
		t.Fatal("wrong principal accepted")
	}
	right := wrong
	right.Principal = "u1"
	if err := try(right); err != nil {
		t.Fatalf("denied attempt consumed the approval: %v", err)
	}

	cases := []struct {
		name string
		mut  func(*ApprovalRequest)
	}{
		{"wrong tenant", func(r *ApprovalRequest) { r.Tenant = "other" }},
		{"wrong principal", func(r *ApprovalRequest) { r.Principal = "u2" }},
		{"wrong subject", func(r *ApprovalRequest) { r.LogicalKey = "k:2" }},
		{"wrong revision", func(r *ApprovalRequest) { r.Revision = 8 }},
		{"wrong digest", func(r *ApprovalRequest) { r.InputFingerprint = "sha256:other" }},
		{"wrong permission", func(r *ApprovalRequest) { r.Permission = "t.read" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id := "ap-" + strings.ReplaceAll(tc.name, " ", "-")
			insertApproval(t, pool, id, "u1", "t.put:k:1", "t.write", "sha256:fp", 7, false, expires)
			req := base
			req.ApprovalRef = id
			tc.mut(&req)
			if err := try(req); err == nil {
				t.Fatalf("%s accepted", tc.name)
			}
		})
	}

	insertApproval(t, pool, "ap-exp", "u1", "t.put:k:1", "t.write", "sha256:fp", 7, false, time.Now().Add(-time.Minute))
	req := base
	req.ApprovalRef = "ap-exp"
	if err := try(req); err == nil {
		t.Fatal("expired approval accepted")
	}
	req.ApprovalRef = "ap-missing"
	if err := try(req); err == nil {
		t.Fatal("missing approval accepted")
	}
}

// TestCommandApprovalEndToEnd is the PH2-09 core row: a denied approval runs
// no handler and writes no result, and a valid approval executes once.
func TestCommandApprovalEndToEnd(t *testing.T) {
	pool := testPool(t)
	app, _, c := testApp(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE miniapp_approval_records`); err != nil {
		t.Fatal(err)
	}
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: allowAll(t, "t.put"), App: app,
		Approval: ReferenceApprovalPolicy{}})
	if err != nil {
		t.Fatal(err)
	}
	var runs atomic.Int32
	op := func(ref string) CommandOp[testIn, testOut] {
		return CommandOp[testIn, testOut]{Ref: c,
			Spec: sdk.Spec[testIn]{Permission: "t.write",
				LogicalKey: func(in testIn) string { return "k:" + in.ID }},
			ApprovalBinding: func(in testIn) ApprovalBinding {
				return ApprovalBinding{ID: ref, Revision: 1}
			},
			Handler: func(ctx sdk.Writer, in testIn) (testOut, error) {
				runs.Add(1)
				return testOut{Key: in.ID}, nil
			}}
	}
	in := testIn{ID: "ap-e2e", Value: 1}
	if _, err := InvokeCommand(ctx, e, op("missing"), "ten1", "u1", in); err == nil {
		t.Fatal("unapproved command executed")
	}
	if runs.Load() != 0 {
		t.Fatal("handler ran without an approval")
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_command_results WHERE logical_key = 'k:ap-e2e'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("result rows after denial = %d", n)
	}
	fp, err := fingerprint(c.Name(), in)
	if err != nil {
		t.Fatal(err)
	}
	insertApprovalFor(t, pool, "ten1", "ap-e2e", "u1", c.Name()+":k:ap-e2e", "t.write", fp, 1, false, time.Now().Add(time.Hour))
	out, err := InvokeCommand(ctx, e, op("ap-e2e"), "ten1", "u1", in)
	if err != nil {
		t.Fatalf("approved command: %v", err)
	}
	if runs.Load() != 1 || out.Key != in.ID {
		t.Fatalf("runs=%d out=%+v", runs.Load(), out)
	}
	// Dedup replay returns the recorded result without re-running the handler
	// (and without needing the consumed approval again).
	if _, err := InvokeCommand(ctx, e, op("ap-e2e"), "ten1", "u1", in); err != nil {
		t.Fatalf("dedup replay: %v", err)
	}
	if runs.Load() != 1 {
		t.Fatalf("handler re-ran on replay: %d", runs.Load())
	}
}

// TestConcurrentApprovalConsume pins AR-13: two concurrent commands presenting
// the same durable approval cannot both execute it.
func TestConcurrentApprovalConsume(t *testing.T) {
	pool := testPool(t)
	app, _, c := testApp(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE miniapp_approval_records`); err != nil {
		t.Fatal(err)
	}
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: allowAll(t, "t.put"), App: app,
		Approval: ReferenceApprovalPolicy{}})
	if err != nil {
		t.Fatal(err)
	}
	var runs atomic.Int32
	op := CommandOp[testIn, testOut]{Ref: c,
		Spec: sdk.Spec[testIn]{Permission: "t.write",
			LogicalKey: func(in testIn) string { return "k:" + in.ID }},
		ApprovalBinding: func(in testIn) ApprovalBinding { return ApprovalBinding{ID: "ap-conc", Revision: 1} },
		Handler: func(ctx sdk.Writer, in testIn) (testOut, error) {
			runs.Add(1)
			return testOut{Key: in.ID}, nil
		}}
	in := testIn{ID: "ap-conc", Value: 1}
	fp, err := fingerprint(c.Name(), in)
	if err != nil {
		t.Fatal(err)
	}
	insertApprovalFor(t, pool, "ten1", "ap-conc", "u1", c.Name()+":k:ap-conc", "t.write", fp, 1, false, time.Now().Add(time.Hour))
	var wg sync.WaitGroup
	var ok, denied int32
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := InvokeCommand(ctx, e, op, "ten1", "u1", in); err == nil {
				atomic.AddInt32(&ok, 1)
			} else {
				atomic.AddInt32(&denied, 1)
			}
		}()
	}
	wg.Wait()
	// The runtime converges duplicates onto one recorded outcome: both
	// callers see success, but the handler and the approval execute once.
	if ok != 2 || denied != 0 {
		t.Fatalf("ok=%d denied=%d, want 2 converged / 0 denied", ok, denied)
	}
	if runs.Load() != 1 {
		t.Fatalf("handler runs = %d, want 1", runs.Load())
	}
	var consumed bool
	if err := pool.QueryRow(ctx, `SELECT consumed_at IS NOT NULL FROM miniapp_approval_records
WHERE tenant_id = 'ten1' AND approval_id = 'ap-conc'`).Scan(&consumed); err != nil {
		t.Fatal(err)
	}
	if !consumed {
		t.Fatal("approval was not consumed")
	}
}
