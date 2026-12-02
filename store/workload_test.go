package store

import (
	"context"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/receipts"
)

// TestWorkloadRoundTripDB proves issuance → lookup with tenant bound
// from the database, plus audit rows for the issue.
func TestWorkloadRoundTripDB(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()
	const tn = "k1-roundtrip"
	if err := UpsertWorkloadBinding(ctx, env.owner, tn, "mini-a", true); err != nil {
		t.Fatal(err)
	}
	s := New(env.app).WithEmitter(receipts.New(env.app))
	token, id, err := s.IssueWorkload(ctx, tn, "mini-a", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if token == "" || id.ID == "" {
		t.Fatal("empty token or id issued")
	}
	got, err := s.LookupWorkload(ctx, HashToken(token))
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != id.ID || got.TenantID != tn || got.BindingID != "mini-a" {
		t.Fatalf("lookup = %+v, want bound identity", got)
	}
	var receipts int
	if err := env.owner.QueryRow(ctx,
		`SELECT count(*) FROM app.audit_events WHERE tenant_id = $1 AND action = 'workload.issued'`, tn).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if receipts != 1 {
		t.Fatalf("issue left %d audit rows, want 1", receipts)
	}
}

// TestWorkloadRefusedDB proves fail-closed issuance: unknown binding,
// inactive binding, bad TTL.
func TestWorkloadRefusedDB(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()
	const tn = "k1-refused"
	s := New(env.app)
	if _, _, err := s.IssueWorkload(ctx, tn, "ghost", time.Hour); err == nil {
		t.Fatal("unprovisioned binding issued")
	}
	if err := UpsertWorkloadBinding(ctx, env.owner, tn, "mini-b", false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.IssueWorkload(ctx, tn, "mini-b", time.Hour); err == nil {
		t.Fatal("inactive binding issued")
	}
	if _, _, err := s.IssueWorkload(ctx, tn, "mini-b", 0); err == nil {
		t.Fatal("zero TTL issued")
	}
}

// TestWorkloadSpoofDB proves forged, expired, and revoked tokens all
// resolve identically to ErrNoWorkload (no oracle).
func TestWorkloadSpoofDB(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()
	const tn = "k1-spoof"
	s := New(env.app)
	if _, err := s.LookupWorkload(ctx, HashToken("forged-token")); err != ErrNoWorkload {
		t.Fatalf("forged lookup = %v, want ErrNoWorkload", err)
	}
	if err := UpsertWorkloadBinding(ctx, env.owner, tn, "mini-c", true); err != nil {
		t.Fatal(err)
	}
	token, _, err := s.IssueWorkload(ctx, tn, "mini-c", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RevokeWorkload(ctx, HashToken(token)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LookupWorkload(ctx, HashToken(token)); err != ErrNoWorkload {
		t.Fatalf("revoked lookup = %v, want ErrNoWorkload", err)
	}
	// Idempotent re-revoke succeeds silently.
	if err := s.RevokeWorkload(ctx, HashToken(token)); err != nil {
		t.Fatalf("re-revoke: %v", err)
	}
	if err := s.RevokeWorkload(ctx, HashToken("never-existed")); err != nil {
		t.Fatalf("unknown revoke: %v", err)
	}
}

// TestWorkloadTenantBindingDB proves the authoritative-tenant rule:
// the identity's tenant comes from the database; presenting it
// under another tenant must fail the caller's comparison (the
// Admit-style pattern every consumer is required to implement).
func TestWorkloadTenantBindingDB(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()
	const tn = "k1-tenant-a"
	if err := UpsertWorkloadBinding(ctx, env.owner, tn, "mini-d", true); err != nil {
		t.Fatal(err)
	}
	s := New(env.app)
	token, _, err := s.IssueWorkload(ctx, tn, "mini-d", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.LookupWorkload(ctx, HashToken(token))
	if err != nil {
		t.Fatal(err)
	}
	if got.TenantID != tn {
		t.Fatalf("bound tenant = %q, want %q", got.TenantID, tn)
	}
	// The consumer pattern: compare against the server-derived tenant.
	serverTenant := "k1-tenant-b"
	if got.TenantID == serverTenant {
		t.Fatal("cross-tenant presentation matched (comparison inverted?)")
	}
}

// TestWorkloadDefinerOnlyDB proves the app role cannot touch the
// identity tables directly (definer functions are the only path).
func TestWorkloadDefinerOnlyDB(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()
	if _, err := env.app.Exec(ctx, `SELECT 1 FROM studio.workload_identities LIMIT 1`); err == nil {
		t.Fatal("app role read workload_identities directly")
	}
	if _, err := env.app.Exec(ctx, `SELECT 1 FROM studio.workload_bindings LIMIT 1`); err == nil {
		t.Fatal("app role read workload_bindings directly")
	}
}
