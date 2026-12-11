package fly

// G4-07 egress tests: owned-layer policy validation/default-deny,
// runtime fail-closed application, and provider-without-applier
// refusal. (Machine-side admission denial lives in admit.)

import (
	"context"
	"testing"
)

func TestValidateNetworkPolicy(t *testing.T) {
	good := []NetworkPolicy{
		DefaultDenyNetworkPolicy(),
		{Rules: []NetworkPolicyRule{{Domain: "api.example.com", Action: "allow"}, {Domain: "*", Action: "deny"}}},
		{Rules: []NetworkPolicyRule{{Domain: "*.example.com", Action: "allow"}}},
	}
	for i, p := range good {
		// deny-all must be sole rule: adjust case 2 (deny * not sole is invalid) -> handled below
		_ = i
		if i == 1 {
			continue // replaced below
		}
		if err := ValidateNetworkPolicy(p); err != nil {
			t.Fatalf("good[%d] rejected: %v", i, err)
		}
	}
	bad := []NetworkPolicy{
		{Rules: []NetworkPolicyRule{{Domain: "*", Action: "allow"}}},                                    // allow-all
		{Rules: []NetworkPolicyRule{{Domain: "", Action: "allow"}}},                                     // empty domain
		{Rules: []NetworkPolicyRule{{Domain: "x.com", Action: "permit"}}},                               // bad action
		{Rules: []NetworkPolicyRule{{Domain: "a.*.com", Action: "allow"}}},                              // misplaced wildcard
		{Rules: []NetworkPolicyRule{{Domain: "*", Action: "deny"}, {Domain: "x.com", Action: "allow"}}}, // deny-all not sole
	}
	for i, p := range bad {
		if err := ValidateNetworkPolicy(p); err == nil {
			t.Fatalf("bad[%d] accepted: %+v", i, p)
		}
	}
	// Normalize: empty -> default deny; valid passthrough.
	n, err := NormalizeNetworkPolicy(NetworkPolicy{})
	if err != nil || len(n.Rules) != 1 || n.Rules[0].Domain != "*" || n.Rules[0].Action != "deny" {
		t.Fatalf("normalize empty = %+v err=%v, want deny-all", n, err)
	}
}

func TestSpriteRuntimeEgressRestrictedAppliesPolicy(t *testing.T) {
	prov := NewFakeLifecycleProvider()
	lc := NewLifecycle(prov, DecisionAuthorizer{}, &MemoryRecorder{}, SystemClock{})
	rt := NewSpriteRuntime(lc, prov, nil, nil)
	spec := SpriteSpec{App: "demo", Tenant: "tenant-a", EgressRestricted: true}
	auth := testTurnAuth()
	ctx := context.Background()
	if err := rt.RunTurn(ctx, spec, auth, func(_ context.Context, _ string, _ uint64) error { return nil }); err != nil {
		t.Fatal(err)
	}
	pol, ok := prov.Policies[spec.SpriteName()]
	if !ok {
		t.Fatal("egress policy never applied to provider")
	}
	if len(pol.Rules) != 1 || pol.Rules[0].Domain != "*" || pol.Rules[0].Action != "deny" {
		t.Fatalf("applied policy = %+v, want default deny-all", pol)
	}
	// Invalid custom policy fails the turn closed at provision.
	prov2 := NewFakeLifecycleProvider()
	lc2 := NewLifecycle(prov2, DecisionAuthorizer{}, &MemoryRecorder{}, SystemClock{})
	rt2 := NewSpriteRuntime(lc2, prov2, nil, nil)
	badSpec := SpriteSpec{App: "demo", Tenant: "tenant-b", EgressRestricted: true,
		EgressPolicy: &NetworkPolicy{Rules: []NetworkPolicyRule{{Domain: "*", Action: "allow"}}}}
	if err := rt2.RunTurn(ctx, badSpec, auth, func(_ context.Context, _ string, _ uint64) error { return nil }); err == nil {
		t.Fatal("allow-all egress policy accepted at provision")
	}
}

type noApplierProvider struct{ *FakeLifecycleProvider }

func TestSpriteRuntimeEgressRestrictedFailsClosedWithoutApplier(t *testing.T) {
	inner := NewFakeLifecycleProvider()
	// Wrap in a type that does NOT expose SetNetworkPolicy: embedding
	// would promote it, so use a minimal forwarding provider instead.
	prov := &noApplierAdapter{inner: inner}
	lc := NewLifecycle(prov, DecisionAuthorizer{}, &MemoryRecorder{}, SystemClock{})
	rt := NewSpriteRuntime(lc, prov, nil, nil)
	spec := SpriteSpec{App: "demo", Tenant: "tenant-a", EgressRestricted: true}
	auth := testTurnAuth()
	err := rt.RunTurn(context.Background(), spec, auth, func(_ context.Context, _ string, _ uint64) error { return nil })
	if err == nil {
		t.Fatal("egress-restricted turn accepted without applier (must fail closed)")
	}
}

// noApplierAdapter forwards LifecycleProvider but hides
// SetNetworkPolicy (distinct type, explicit methods).
type noApplierAdapter struct{ inner *FakeLifecycleProvider }

func (a *noApplierAdapter) Name() string { return fakeName(a.inner) }
func (a *noApplierAdapter) Provision(ctx context.Context, name string, opts SpriteOptions) error {
	return a.inner.Provision(ctx, name, opts)
}
func (a *noApplierAdapter) Destroy(ctx context.Context, name string) error {
	return a.inner.Destroy(ctx, name)
}
func (a *noApplierAdapter) Describe(ctx context.Context, name string) (bool, error) {
	return a.inner.Describe(ctx, name)
}
func (a *noApplierAdapter) SetPower(ctx context.Context, name string, awake bool) error {
	return a.inner.SetPower(ctx, name, awake)
}
func (a *noApplierAdapter) Attach(ctx context.Context, name string) error {
	return a.inner.Attach(ctx, name)
}
func (a *noApplierAdapter) Detach(ctx context.Context, name string) error {
	return a.inner.Detach(ctx, name)
}
func fakeName(f *FakeLifecycleProvider) string { return f.Name() }
