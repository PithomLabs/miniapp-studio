package grants

import (
	"context"
	"errors"
	"testing"

	"github.com/PithomLabs/miniapp-studio/receipts"
)

// verifierFunc adapts a plain function to ActorVerifier so tests can
// record calls and choose verdicts inline.
type verifierFunc func(ctx context.Context, tenant, actor string) error

func (f verifierFunc) VerifyActor(ctx context.Context, tenant, actor string) error {
	return f(ctx, tenant, actor)
}

// countGrants counts capability_grants rows for one tenant through
// the owner pool (RLS-independent proof of what was persisted).
func countGrants(t *testing.T, p testPools, tenant string) int {
	t.Helper()
	var n int
	if err := p.owner.QueryRow(context.Background(),
		`SELECT count(*) FROM studio.capability_grants WHERE tenant_id = $1`, tenant).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// requestedAttribution maps authority_id → authority_kind for every
// grant.requested receipt of one tenant.
func requestedAttribution(t *testing.T, p testPools, tenant string) map[string]string {
	t.Helper()
	rows, err := p.owner.Query(context.Background(),
		`SELECT authority_id, authority_kind FROM app.audit_events
		 WHERE tenant_id = $1 AND action = 'grant.requested'`, tenant)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	got := map[string]string{}
	for rows.Next() {
		var id, kind string
		if err := rows.Scan(&id, &kind); err != nil {
			t.Fatal(err)
		}
		got[id] = kind
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return got
}

// TestGrantAuthenticatedActorDB proves the authenticated-actor
// contract end to end: no verifier refuses with nothing persisted, a
// rejecting verifier refuses the same way, an accepting verifier
// records the grant with an "authenticated" receipt, and the
// asserted path neither consults the verifier nor changes kind.
func TestGrantAuthenticatedActorDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	const tn = "k2-auth-actor"
	sub := workload(t, p, tn, "mini-auth")
	s := testStore(p)

	request := func(obj string, actor Actor) error {
		t.Helper()
		_, err := s.RequestAs(ctx, tn, SubjectWorkload, sub, obj, []string{"read"}, nil, actor)
		return err
	}

	// No verifier bound: an authenticated claim is refused with the
	// typed error before any SQL, so no grant row and no receipt.
	if err := request("box:file:1", Actor{ID: "boss-auth", Authenticated: true}); !errors.Is(err, ErrActorUnverified) {
		t.Fatalf("no verifier: err = %v, want ErrActorUnverified", err)
	}
	if n := countGrants(t, p, tn); n != 0 {
		t.Fatalf("no verifier: %d grant rows, want 0", n)
	}
	if n := countAudit(t, p, tn, "grant.requested"); n != 0 {
		t.Fatalf("no verifier: %d receipts, want 0", n)
	}

	// Bound verifier rejects: same refusal, still nothing persisted.
	reject := errors.New("caller not attested")
	s.SetActorVerifier(verifierFunc(func(context.Context, string, string) error { return reject }))
	err := request("box:file:1", Actor{ID: "boss-auth", Authenticated: true})
	if !errors.Is(err, ErrActorUnverified) {
		t.Fatalf("rejected verifier: err = %v, want ErrActorUnverified", err)
	}
	if !errors.Is(err, reject) {
		t.Fatalf("rejected verifier: cause lost: %v", err)
	}
	if n := countGrants(t, p, tn); n != 0 {
		t.Fatalf("rejected verifier: %d grant rows, want 0", n)
	}
	if n := countAudit(t, p, tn, "grant.requested"); n != 0 {
		t.Fatalf("rejected verifier: %d receipts, want 0", n)
	}

	// Accepting verifier: the grant is recorded and attributed as
	// authenticated to the actor the verifier saw.
	var verified []string
	s.SetActorVerifier(verifierFunc(func(_ context.Context, tenant, actor string) error {
		verified = append(verified, tenant+"/"+actor)
		return nil
	}))
	g, err := s.RequestAs(ctx, tn, SubjectWorkload, sub, "box:file:1", []string{"read"}, nil,
		Actor{ID: "boss-auth", Authenticated: true})
	if err != nil {
		t.Fatalf("accepted verifier: %v", err)
	}
	if g.State != StatePending || g.Version != 1 || g.Tenant != tn {
		t.Fatalf("accepted verifier: grant = %+v", g)
	}
	if len(verified) != 1 || verified[0] != tn+"/boss-auth" {
		t.Fatalf("verifier saw %v, want [%s/boss-auth]", verified, tn)
	}

	// Asserted path unchanged: no verifier consultation and the
	// receipt keeps kind "asserted".
	if _, err := s.Request(ctx, tn, SubjectWorkload, sub, "box:file:2", []string{"read"}, nil, "boss-asserted"); err != nil {
		t.Fatalf("asserted request: %v", err)
	}
	if len(verified) != 1 {
		t.Fatalf("asserted path consulted the verifier: %v", verified)
	}

	got := requestedAttribution(t, p, tn)
	want := map[string]string{
		"boss-auth":     receipts.AuthorityAuthenticated,
		"boss-asserted": receipts.AuthorityAsserted,
	}
	for id, kind := range want {
		if got[id] != kind {
			t.Fatalf("attribution[%q] = %q, want %q (all: %v)", id, got[id], kind, got)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("attribution = %v, want exactly %v", got, want)
	}

	// The actor ID is the persisted created_by in both cases.
	for id, obj := range map[string]string{"boss-auth": "box:file:1", "boss-asserted": "box:file:2"} {
		var cb string
		if err := p.owner.QueryRow(ctx,
			`SELECT created_by FROM studio.capability_grants WHERE tenant_id = $1 AND object = $2`,
			tn, obj).Scan(&cb); err != nil {
			t.Fatal(err)
		}
		if cb != id {
			t.Fatalf("created_by for %s = %q, want %q", obj, cb, id)
		}
	}
}

// TestGrantVerifierTenantDB proves the verifier is asked about
// exactly the trusted tenant of the request: the tenant argument is
// the Store call's tenant, and a refused tenant never reaches the
// verifier at all.
func TestGrantVerifierTenantDB(t *testing.T) {
	p := setup(t)
	ctx := context.Background()
	const tn = "k2-auth-tenant"
	sub := workload(t, p, tn, "mini-auth-t")
	s := testStore(p)

	var seen []string
	s.SetActorVerifier(verifierFunc(func(_ context.Context, tenant, actor string) error {
		seen = append(seen, tenant+"/"+actor)
		return nil
	}))
	if _, err := s.RequestAs(ctx, tn, SubjectWorkload, sub, "box:file:1", []string{"read"}, nil,
		Actor{ID: "ingress-principal", Authenticated: true}); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 1 || seen[0] != tn+"/ingress-principal" {
		t.Fatalf("verifier saw %v, want [%s/ingress-principal]", seen, tn)
	}
	// The reserved namespace is refused before the verifier runs.
	if _, err := s.RequestAs(ctx, reservedNamespace, SubjectWorkload, sub, "box:file:2", []string{"read"}, nil,
		Actor{ID: "ingress-principal", Authenticated: true}); err == nil {
		t.Fatal("reserved tenant accepted")
	}
	if len(seen) != 1 {
		t.Fatalf("verifier saw a refused tenant: %v", seen)
	}
}

// TestGrantRequestAsValidationDBFree proves the authenticated-actor
// gates fail fast without touching the database (nil pool would
// panic if SQL were reached): actor ID shape is checked like the
// existing created_by, a missing verifier refuses, a rejecting
// verifier refuses, and nil clears a bound verifier.
func TestGrantRequestAsValidationDBFree(t *testing.T) {
	ctx := context.Background()
	s := New(nil)
	request := func(actor Actor) error {
		t.Helper()
		_, err := s.RequestAs(ctx, "t", SubjectWorkload, "b", "o", []string{"read"}, nil, actor)
		return err
	}

	for _, actor := range []Actor{
		{ID: ""},
		{ID: "a\x00b"},
		{ID: "", Authenticated: true},
		{ID: "a\x00b", Authenticated: true},
	} {
		if err := request(actor); err == nil {
			t.Fatalf("actor %+v accepted", actor)
		} else if errors.Is(err, ErrActorUnverified) {
			t.Fatalf("actor %+v: shape gate ran after the verifier gate: %v", actor, err)
		}
	}
	if err := request(Actor{ID: "a", Authenticated: true}); !errors.Is(err, ErrActorUnverified) {
		t.Fatalf("unbound verifier: err = %v, want ErrActorUnverified", err)
	}
	s.SetActorVerifier(verifierFunc(func(context.Context, string, string) error { return errors.New("no") }))
	if err := request(Actor{ID: "a", Authenticated: true}); !errors.Is(err, ErrActorUnverified) {
		t.Fatalf("rejecting verifier: err = %v, want ErrActorUnverified", err)
	}
	s.SetActorVerifier(nil)
	if err := request(Actor{ID: "a", Authenticated: true}); !errors.Is(err, ErrActorUnverified) {
		t.Fatalf("cleared verifier: err = %v, want ErrActorUnverified", err)
	}
	// A typed-nil verifier is not a verifier.
	var typedNil *nilVerifier
	s.SetActorVerifier(typedNil)
	if err := request(Actor{ID: "a", Authenticated: true}); !errors.Is(err, ErrActorUnverified) {
		t.Fatalf("typed-nil verifier: err = %v, want ErrActorUnverified", err)
	}
}

// nilVerifier is a nil-safe verifier used to prove typed-nil detection.
type nilVerifier struct{}

func (*nilVerifier) VerifyActor(context.Context, string, string) error { return nil }
