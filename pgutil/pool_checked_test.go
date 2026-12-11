package pgutil

// G2-06 NewPoolChecked unification pin: the checked pool is
// built from dbenv.PoolConfig (policy-enforced, TLS-pinned)
// plus tenant hook + MaxConns — never the raw DSN string.
// Hermetic: pgxpool construction does not dial.

import (
	"context"
	"testing"

	"github.com/PithomLabs/miniapp-studio/dbenv"
)

func TestNewPoolCheckedPinsTLS(t *testing.T) {
	pol := dbenv.EndpointPolicy{
		ProjectID: "proj_test",
		BranchID:  "br_test",
		Hosts:     []string{"ep-test-0001.invalid"},
	}
	ctx := context.Background()
	pool, err := NewPoolChecked(ctx, "postgres://u:p@ep-test-0001.invalid:5432/neondb?sslmode=verify-full", 7, pol)
	if err != nil {
		t.Fatalf("NewPoolChecked: %v", err)
	}
	defer pool.Close()
	cfg := pool.Config()
	if cfg.MaxConns != 7 {
		t.Errorf("MaxConns = %d, want 7 (explicit)", cfg.MaxConns)
	}
	if cfg.AfterRelease == nil {
		t.Error("AfterRelease hook missing (tenant hygiene)")
	}
	tls := cfg.ConnConfig.TLSConfig
	if tls == nil {
		t.Fatal("TLSConfig nil — checked pool must pin verifying TLS (G2-06)")
	}
	if tls.ServerName != "ep-test-0001.invalid" {
		t.Errorf("TLS ServerName = %q, want bound branch host", tls.ServerName)
	}
	if len(tls.RootCAs.Subjects()) == 0 && tls.InsecureSkipVerify {
		t.Error("TLS config does not verify (no roots and insecure)")
	}

	// Default MaxConns when unspecified.
	pool2, err := NewPoolChecked(ctx, "postgres://u:p@ep-test-0001.invalid:5432/neondb?sslmode=verify-full", 0, pol)
	if err != nil {
		t.Fatal(err)
	}
	defer pool2.Close()
	if pool2.Config().MaxConns != 4 {
		t.Errorf("default MaxConns = %d, want 4", pool2.Config().MaxConns)
	}
}

func TestNewPoolCheckedRefusals(t *testing.T) {
	ctx := context.Background()
	pol := dbenv.EndpointPolicy{
		ProjectID: "proj_test",
		BranchID:  "br_test",
		Hosts:     []string{"ep-test-0001.invalid", "db.fly.dev"},
	}
	// Managed host refused even though pinned (G2-06 deny
	// flows through PoolConfig -> CheckEndpoint).
	if _, err := NewPoolChecked(ctx, "postgres://u:p@db.fly.dev:5432/x?sslmode=verify-full", 0, pol); err == nil {
		t.Error("managed host accepted by checked pool")
	}
	// Weak TLS refused.
	if _, err := NewPoolChecked(ctx, "postgres://u:p@ep-test-0001.invalid:5432/x?sslmode=require", 0, pol); err == nil {
		t.Error("weak TLS accepted by checked pool")
	}
	// Test-local policy refused on the production checked path.
	local, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewPoolChecked(ctx, "postgres://u:p@127.0.0.1:5432/x?sslmode=disable", 0, local); err == nil {
		t.Error("test-local policy accepted on checked (production) path")
	}
}
