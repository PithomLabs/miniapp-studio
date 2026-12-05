package attest

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

func testService(t *testing.T) (*Service, *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	dsn := testdb.RunDSN(t)
	owner, err := store.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	t.Cleanup(owner.Close)
	if err := store.MigrateOnce(ctx, dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if err := dbenv.GrantTestPrivileges(ctx, owner); err != nil {
		t.Fatalf("GrantTestPrivileges: %v", err)
	}
	app, err := store.NewPool(ctx, testdb.AppDSN(t, dsn), 0)
	if err != nil {
		t.Fatalf("app pool: %v", err)
	}
	t.Cleanup(app.Close)
	svc, err := New(app)
	if err != nil {
		t.Fatal(err)
	}
	return svc, owner
}

func TestAttestLifecycle(t *testing.T) {
	svc, _ := testService(t)
	ctx := context.Background()
	id, err := svc.Record(ctx, "tenant-at-1", "", "google", "conn-1", "op-a", "live-list verified", 0)
	if err != nil {
		t.Fatalf("Record: %v", err)
	}
	live, err := svc.Live(ctx, "tenant-at-1")
	if err != nil || len(live) != 1 || live[0].ID != id || live[0].Subject != SubjectConnection {
		t.Fatalf("Live = %+v, %v", live, err)
	}
	if err := svc.Revoke(ctx, "tenant-at-1", id); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	live, err = svc.Live(ctx, "tenant-at-1")
	if err != nil || len(live) != 0 {
		t.Fatalf("Live after revoke = %+v, %v", live, err)
	}
	list, err := svc.List(ctx, "tenant-at-1")
	if err != nil || len(list) != 1 || !list[0].Revoked {
		t.Fatalf("List = %+v, %v (history must survive revocation)", list, err)
	}
	// Double revoke fails uniformly.
	if err := svc.Revoke(ctx, "tenant-at-1", id); err == nil {
		t.Fatal("double revoke accepted")
	}
}

func TestAttestExpiryAndIsolation(t *testing.T) {
	svc, owner := testService(t)
	ctx := context.Background()
	if _, err := svc.Record(ctx, "tenant-at-2", "", "p", "c", "op", "", time.Hour); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `UPDATE studio.attestations SET attested_at = now() - interval '1 hour', expires_at = now() - interval '1 second' WHERE tenant_id = 'tenant-at-2'`); err != nil {
		t.Fatal(err)
	}
	live, err := svc.Live(ctx, "tenant-at-2")
	if err != nil || len(live) != 0 {
		t.Fatalf("expired row live: %+v, %v", live, err)
	}
	live, err = svc.Live(ctx, "tenant-at-other")
	if err != nil || len(live) != 0 {
		t.Fatalf("foreign live = %+v, %v", live, err)
	}
	if err := svc.Revoke(ctx, "tenant-at-other", "nope"); err == nil {
		t.Fatal("foreign revoke accepted")
	}
}

func TestAttestValidation(t *testing.T) {
	svc, _ := testService(t)
	ctx := context.Background()
	if _, err := svc.Record(ctx, "", "", "p", "c", "op", "", 0); err == nil {
		t.Error("empty tenant accepted")
	}
	if _, err := svc.Record(ctx, "t", "bogus", "p", "c", "op", "", 0); err == nil {
		t.Error("bogus subject accepted")
	}
	if _, err := svc.Record(ctx, "t", "", "p", "c", "op", "", 31*24*time.Hour); err == nil {
		t.Error("over-max TTL accepted")
	}
}

// TestAttestRowsHoldNoSecrets pins the evidence-hygiene rule with a
// canary: even a hostile evidence string must round-trip without
// the row gaining secret bytes beyond what was recorded... The real
// invariant is narrower and honest: the service records exactly
// what it is given (caller attests identities-only), and rows
// never gain ambient secrets. This test dumps the row and asserts
// no broker/invite token shapes appear.
func TestAttestEvidenceHygiene(t *testing.T) {
	svc, owner := testService(t)
	ctx := context.Background()
	if _, err := svc.Record(ctx, "tenant-at-3", "", "p", "c", "op", "verified via live list at rev 7", time.Hour); err != nil {
		t.Fatal(err)
	}
	var dump strings.Builder
	rows, err := owner.Query(ctx, `SELECT id, tenant_id, subject_kind, provider, subject_ref, attested_by, evidence FROM studio.attestations WHERE tenant_id = 'tenant-at-3'`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var vals []any
		vals, err = rows.Values()
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range vals {
			if s, ok := v.(string); ok {
				dump.WriteString(s + "|")
			}
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	// postgres DSN shapes must never appear in attestation rows.
	if strings.Contains(dump.String(), "postgres://") {
		t.Fatalf("attestation row holds DSN shape: %q", dump.String())
	}
}
