package river

// Fencing middleware tests (RT2). RED-first: constructor validation, tenant
// gates, claim state machine, and Studio tenant lookup must fail until
// tenant.go implements them. Hermetic: Memory K6 store + fake auth/querier.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river/rivertype"
)

type fakeAuth struct {
	deny map[string]bool
	err  error
}

func (f fakeAuth) VerifyTenant(_ context.Context, tenantID string) error {
	if f.err != nil {
		return f.err
	}
	if f.deny[tenantID] {
		return ErrTenantUnknown
	}
	return nil
}

func testMiddleware(t *testing.T, auth TenantAuth, store idempotency.Store) *FencingMiddleware {
	t.Helper()
	mw, err := NewFencingMiddleware(FencingConfig{
		Auth: auth, Claims: store, LeaseTTL: time.Minute,
	})
	if err != nil {
		t.Fatalf("NewFencingMiddleware: %v", err)
	}
	return mw
}

func jobRow(id int64, tenantJSON string) *rivertype.JobRow {
	return &rivertype.JobRow{ID: id, Kind: "test-job", EncodedArgs: []byte(tenantJSON)}
}

func TestFencing_ConstructorValidates(t *testing.T) {
	store := idempotency.NewMemory()
	if _, err := NewFencingMiddleware(FencingConfig{Claims: store, LeaseTTL: time.Minute}); err == nil {
		t.Error("nil auth must fail")
	}
	if _, err := NewFencingMiddleware(FencingConfig{Auth: fakeAuth{}, LeaseTTL: time.Minute}); err == nil {
		t.Error("nil store must fail")
	}
	if _, err := NewFencingMiddleware(FencingConfig{Auth: fakeAuth{}, Claims: store}); err == nil {
		t.Error("non-positive TTL must fail")
	}
}

func TestFencing_MissingTenantCancels(t *testing.T) {
	mw := testMiddleware(t, fakeAuth{}, idempotency.NewMemory())
	ran := false
	err := mw.Work(context.Background(), jobRow(1, `{"other":1}`), func(context.Context) error {
		ran = true
		return nil
	})
	if err == nil || ran {
		t.Fatalf("missing tenant must cancel without running: err=%v ran=%v", err, ran)
	}
}

func TestFencing_ForgedTenantCancels(t *testing.T) {
	mw := testMiddleware(t, fakeAuth{deny: map[string]bool{"evil": true}}, idempotency.NewMemory())
	ran := false
	err := mw.Work(context.Background(), jobRow(2, `{"tenant_id":"evil"}`), func(context.Context) error {
		ran = true
		return nil
	})
	if err == nil || ran {
		t.Fatalf("forged tenant must cancel without running: err=%v ran=%v", err, ran)
	}
}

func TestFencing_InfraErrorRetries(t *testing.T) {
	mw := testMiddleware(t, fakeAuth{err: errors.New("db down")}, idempotency.NewMemory())
	err := mw.Work(context.Background(), jobRow(3, `{"tenant_id":"t"}`), func(context.Context) error {
		t.Error("inner must not run on infra failure")
		return nil
	})
	if err == nil || strings.Contains(err.Error(), "cancel") {
		t.Errorf("infra failure must return retryable error, got: %v", err)
	}
}

func TestFencing_HeldRunsAndCompletes(t *testing.T) {
	store := idempotency.NewMemory()
	mw := testMiddleware(t, fakeAuth{}, store)
	ran := false
	err := mw.Work(context.Background(), jobRow(4, `{"tenant_id":"t"}`), func(ctx context.Context) error {
		ran = true
		if TenantFromContext(ctx) != "t" {
			t.Error("tenant missing from work context")
		}
		return nil
	})
	if err != nil || !ran {
		t.Fatalf("held claim must run: err=%v ran=%v", err, ran)
	}
	out, err := store.Lookup(context.Background(), idempotency.Key{Tenant: "t", Namespace: "river/test-job", Key: "4"})
	if err != nil || !out.Completed {
		t.Errorf("completed outcome must be recorded: out=%+v err=%v", out, err)
	}
}

func TestFencing_DecidedSkips(t *testing.T) {
	ctx := context.Background()
	store := idempotency.NewMemory()
	mw := testMiddleware(t, fakeAuth{}, store)
	run := func() (bool, error) {
		ran := false
		err := mw.Work(ctx, jobRow(5, `{"tenant_id":"t"}`), func(context.Context) error {
			ran = true
			return nil
		})
		return ran, err
	}
	if ran, err := run(); err != nil || !ran {
		t.Fatalf("first run must execute: err=%v ran=%v", err, ran)
	}
	if ran, err := run(); err != nil || ran {
		t.Errorf("redelivery of decided job must skip: err=%v ran=%v", err, ran)
	}
}

func TestFencing_LiveLeaseSnoozes(t *testing.T) {
	store := idempotency.NewMemory()
	mw := testMiddleware(t, fakeAuth{}, store)
	// Simulate a live lease held elsewhere: claim directly with long TTL.
	k := idempotency.Key{Tenant: "t", Namespace: "river/test-job", Key: "6"}
	if _, _, err := store.Claim(context.Background(), k, time.Hour); err != nil {
		t.Fatal(err)
	}
	ran := false
	err := mw.Work(context.Background(), jobRow(6, `{"tenant_id":"t"}`), func(context.Context) error {
		ran = true
		return nil
	})
	if err == nil || ran {
		t.Fatalf("live lease must defer without running: err=%v ran=%v", err, ran)
	}
}

type fakeQuerier struct {
	rows map[string]bool
	err  error
}

type fakeRow struct {
	present bool
	err     error
}

func (r fakeRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if !r.present {
		return pgx.ErrNoRows
	}
	if len(dest) > 0 {
		if b, ok := dest[0].(*bool); ok {
			*b = true
		}
	}
	return nil
}

func (q fakeQuerier) QueryRow(_ context.Context, _ string, args ...any) pgx.Row {
	if q.err != nil {
		return fakeRow{err: q.err}
	}
	id, _ := args[0].(string)
	return fakeRow{present: q.rows[id]}
}

func TestFencing_CrossTenantIsolation(t *testing.T) {
	// Same job ID, two tenants: independent claims, both execute, and a
	// decision for one never skips the other (key space partitioned).
	ctx := context.Background()
	store := idempotency.NewMemory()
	mw := testMiddleware(t, fakeAuth{}, store)
	run := func(id int64, tenant string) (bool, error) {
		ran := false
		err := mw.Work(ctx, jobRow(id, `{"tenant_id":"`+tenant+`"}`), func(context.Context) error {
			ran = true
			return nil
		})
		return ran, err
	}
	if ran, err := run(7, "alice"); err != nil || !ran {
		t.Fatalf("alice must execute: err=%v ran=%v", err, ran)
	}
	if ran, err := run(7, "mallory"); err != nil || !ran {
		t.Fatalf("mallory must execute independently: err=%v ran=%v", err, ran)
	}
	if ran, err := run(7, "alice"); err != nil || ran {
		t.Errorf("alice redelivery must skip (decided): err=%v ran=%v", err, ran)
	}
}

func TestFencing_NoContextLeakAcrossJobs(t *testing.T) {
	// Sequential invocations must not leak tenant context into each other
	// or into the caller's context.
	ctx := context.Background()
	store := idempotency.NewMemory()
	mw := testMiddleware(t, fakeAuth{}, store)
	seen := ""
	_ = mw.Work(ctx, jobRow(8, `{"tenant_id":"t1"}`), func(c context.Context) error {
		seen = TenantFromContext(c)
		return nil
	})
	if seen != "t1" {
		t.Fatalf("inner ctx must carry t1, got %q", seen)
	}
	if got := TenantFromContext(ctx); got != "" {
		t.Errorf("caller ctx leaked tenant %q", got)
	}
	_ = mw.Work(ctx, jobRow(9, `{"tenant_id":"t2"}`), func(c context.Context) error {
		seen = TenantFromContext(c)
		return nil
	})
	if seen != "t2" {
		t.Errorf("second job must see t2, got %q", seen)
	}
}

func TestTenantActive(t *testing.T) {
	ctx := context.Background()
	q := fakeQuerier{rows: map[string]bool{"t1": true}}
	ok, err := TenantActive(ctx, q, "t1")
	if err != nil || !ok {
		t.Errorf("active tenant must verify: ok=%v err=%v", ok, err)
	}
	ok, err = TenantActive(ctx, q, "ghost")
	if err != nil || ok {
		t.Errorf("unknown tenant must return false,nil: ok=%v err=%v", ok, err)
	}
	ok, err = TenantActive(ctx, q, "")
	if err != nil || ok {
		t.Errorf("blank tenant must return false,nil: ok=%v err=%v", ok, err)
	}
	qerr := fakeQuerier{err: errors.New("conn refused")}
	if _, err := TenantActive(ctx, qerr, "t1"); err == nil {
		t.Error("query failure must surface, not read as inactive")
	}
}
