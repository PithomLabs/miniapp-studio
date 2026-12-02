package availability

import (
	"context"
	"crypto/rand"
	"testing"

	"github.com/PithomLabs/miniapp-studio/attest"
	"github.com/PithomLabs/miniapp-studio/automation"
	"github.com/PithomLabs/miniapp-studio/broker"
	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/r0"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

func testResolver(t *testing.T) (*Resolver, *broker.Broker, *attest.Service) {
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
	var kek [32]byte
	if _, err := rand.Read(kek[:]); err != nil {
		t.Fatal(err)
	}
	b, err := broker.New(kek[:], app, nil)
	if err != nil {
		t.Fatal(err)
	}
	att, err := attest.New(app)
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(
		fakeManifest{tools: []ToolRef{{Name: "party.contact.upsert", Version: "1.0.0"}}},
		fakeBindings{bound: map[string]bool{"party.contact.upsert": true}},
		fakeConns{have: map[string]bool{"hubspot\x00conn-1": true}},
		b, att,
	)
	if err != nil {
		t.Fatal(err)
	}
	return r, b, att
}

func TestResolveLiveLadder(t *testing.T) {
	r, b, att := testResolver(t)
	ctx := context.Background()
	p := automation.Pin{Capability: "party.contact.upsert", Version: "1.0.0", Provider: "hubspot", Ref: "conn-1", Contract: "hubspot/3.1.0"}
	st, _, err := r.Resolve(ctx, "tenant-av-1", p)
	if err != nil || st != r0.AvailabilitySupported {
		t.Fatalf("unenrolled = %s %v, want supported", st, err)
	}
	if err := b.Enroll(ctx, "tenant-av-1", "hubspot", []byte("refresh-fixture")); err != nil {
		t.Fatalf("Enroll: %v", err)
	}
	st, _, err = r.Resolve(ctx, "tenant-av-1", p)
	if err != nil || st != r0.AvailabilityCredentialed {
		t.Fatalf("enrolled = %s %v, want credentialed", st, err)
	}
	if _, err := att.Record(ctx, "tenant-av-1", attest.SubjectConnection, "hubspot", "conn-1", "op-a", "fixture", 0); err != nil {
		t.Fatal(err)
	}
	st, _, err = r.Resolve(ctx, "tenant-av-1", p)
	if err != nil || st != r0.AvailabilityAttested {
		t.Fatalf("attested = %s %v, want attested", st, err)
	}
	if err := b.Revoke(ctx, "tenant-av-1", "hubspot"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	st, _, err = r.Resolve(ctx, "tenant-av-1", p)
	if err != nil || st != r0.AvailabilityRevoked {
		t.Fatalf("revoked = %s %v, want revoked", st, err)
	}
}

// TestResolveTenantIsolatedLive proves against real tables that
// tenant-A's enrollment plus attestation never makes the same
// pin invocable for tenant-B, even though the (org-level, faked
// here) connection is shared.
func TestResolveTenantIsolatedLive(t *testing.T) {
	r, b, att := testResolver(t)
	ctx := context.Background()
	p := automation.Pin{Capability: "party.contact.upsert", Version: "1.0.0", Provider: "hubspot", Ref: "conn-1", Contract: "hubspot/3.1.0"}
	if err := b.Enroll(ctx, "tenant-av-a", "hubspot", []byte("refresh-a")); err != nil {
		t.Fatalf("Enroll A: %v", err)
	}
	if _, err := att.Record(ctx, "tenant-av-a", attest.SubjectConnection, "hubspot", "conn-1", "op-a", "fixture", 0); err != nil {
		t.Fatalf("Record A: %v", err)
	}
	st, _, err := r.Resolve(ctx, "tenant-av-a", p)
	if err != nil || st != r0.AvailabilityAttested {
		t.Fatalf("tenant A = %s %v", st, err)
	}
	st, _, err = r.Resolve(ctx, "tenant-av-b", p)
	if err != nil {
		t.Fatalf("tenant B error: %v", err)
	}
	if st.Invocable() {
		t.Fatalf("tenant B invocable: %s", st)
	}
	if st != r0.AvailabilitySupported {
		t.Fatalf("tenant B = %s, want supported", st)
	}
}

func TestCredentialState(t *testing.T) {
	_, b, _ := testResolver(t)
	ctx := context.Background()
	enrolled, revoked, err := b.CredentialState(ctx, "tenant-av-2", "hubspot")
	if err != nil || enrolled || revoked {
		t.Fatalf("fresh = %v %v %v", enrolled, revoked, err)
	}
	if err := b.Enroll(ctx, "tenant-av-2", "hubspot", []byte("r")); err != nil {
		t.Fatal(err)
	}
	enrolled, revoked, err = b.CredentialState(ctx, "tenant-av-2", "hubspot")
	if err != nil || !enrolled || revoked {
		t.Fatalf("enrolled = %v %v %v", enrolled, revoked, err)
	}
	if err := b.Revoke(ctx, "tenant-av-2", "hubspot"); err != nil {
		t.Fatal(err)
	}
	enrolled, revoked, err = b.CredentialState(ctx, "tenant-av-2", "hubspot")
	if err != nil || !enrolled || !revoked {
		t.Fatalf("revoked = %v %v %v", enrolled, revoked, err)
	}
}
