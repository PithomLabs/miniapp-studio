package availability

import (
	"context"
	"errors"
	"testing"

	"github.com/PithomLabs/miniapp-studio/attest"
	"github.com/PithomLabs/miniapp-studio/automation"
	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/r0"
)

type fakeManifest struct{ tools []ToolRef }

func (f fakeManifest) Tools() []ToolRef { return f.tools }

type fakeBindings struct{ bound map[string]bool }

func (f fakeBindings) Bound(name string) bool { return f.bound[name] }

type fakeConns struct {
	have map[string]bool
	err  error
}

func (f fakeConns) HasConnection(_ context.Context, provider, ref string) (bool, error) {
	return f.have[provider+"\x00"+ref], f.err
}

type fakeCreds struct {
	enrolled, revoked map[string]bool
	seenTenant        string
	err               error
}

func (f *fakeCreds) CredentialState(_ context.Context, tenant, provider string) (bool, bool, error) {
	f.seenTenant = tenant
	return f.enrolled[provider], f.revoked[provider], f.err
}

type fakeAttest struct {
	live       []attest.Attestation
	seenTenant string
	err        error
}

func (f *fakeAttest) Live(_ context.Context, tenant string) ([]attest.Attestation, error) {
	f.seenTenant = tenant
	return f.live, f.err
}

func pin() automation.Pin {
	return automation.Pin{Capability: "party.contact.upsert", Version: "1.0.0", Provider: "hubspot", Ref: "conn-1", Contract: "hubspot/3.1.0"}
}

func fullResolver() (*Resolver, *fakeCreds, *fakeAttest) {
	creds := &fakeCreds{enrolled: map[string]bool{"hubspot": true}, revoked: map[string]bool{}}
	att := &fakeAttest{live: []attest.Attestation{{Provider: "hubspot", Ref: "conn-1", Subject: attest.SubjectConnection}}}
	r, err := New(
		fakeManifest{tools: []ToolRef{{Name: "party.contact.upsert", Version: "1.0.0"}}},
		fakeBindings{bound: map[string]bool{"party.contact.upsert": true}},
		fakeConns{have: map[string]bool{"hubspot\x00conn-1": true}},
		creds, att,
	)
	if err != nil {
		panic(err)
	}
	return r, creds, att
}

func TestResolveLadder(t *testing.T) {
	ctx := context.Background()
	r, _, _ := fullResolver()
	st, reason, err := r.Resolve(ctx, "t1", pin())
	if err != nil || st != r0.AvailabilityAttested {
		t.Fatalf("full ladder = %s %q %v", st, reason, err)
	}
	if !st.Invocable() {
		t.Fatal("attested must be invocable")
	}
}

func TestResolveStops(t *testing.T) {
	ctx := context.Background()
	p := pin()
	cases := []struct {
		name string
		mut  func(*fakeManifest, *fakeBindings, *fakeConns, *fakeCreds, *fakeAttest)
		want r0.Availability
	}{
		{"unregistered", func(m *fakeManifest, _ *fakeBindings, _ *fakeConns, _ *fakeCreds, _ *fakeAttest) {
			m.tools = nil
		}, r0.AvailabilityUnavailable},
		{"version-unknown", func(m *fakeManifest, _ *fakeBindings, _ *fakeConns, _ *fakeCreds, _ *fakeAttest) {
			m.tools = []ToolRef{{Name: "party.contact.upsert", Version: "2.0.0"}}
		}, r0.AvailabilityRegistered},
		{"no-connection", func(_ *fakeManifest, _ *fakeBindings, c *fakeConns, _ *fakeCreds, _ *fakeAttest) {
			c.have = map[string]bool{}
		}, r0.AvailabilityRegistered},
		{"unbound", func(_ *fakeManifest, b *fakeBindings, _ *fakeConns, _ *fakeCreds, _ *fakeAttest) {
			b.bound = map[string]bool{}
		}, r0.AvailabilityConnected},
		{"unenrolled", func(_ *fakeManifest, _ *fakeBindings, _ *fakeConns, c *fakeCreds, _ *fakeAttest) {
			c.enrolled = map[string]bool{}
		}, r0.AvailabilitySupported},
		{"revoked", func(_ *fakeManifest, _ *fakeBindings, _ *fakeConns, c *fakeCreds, _ *fakeAttest) {
			c.revoked = map[string]bool{"hubspot": true}
		}, r0.AvailabilityRevoked},
		{"unattested", func(_ *fakeManifest, _ *fakeBindings, _ *fakeConns, _ *fakeCreds, a *fakeAttest) {
			a.live = nil
		}, r0.AvailabilityCredentialed},
		{"wrong-subject", func(_ *fakeManifest, _ *fakeBindings, _ *fakeConns, _ *fakeCreds, a *fakeAttest) {
			a.live = []attest.Attestation{{Provider: "hubspot", Ref: "conn-1", Subject: "other"}}
		}, r0.AvailabilityCredentialed},
	}
	for _, tc := range cases {
		m := &fakeManifest{tools: []ToolRef{{Name: "party.contact.upsert", Version: "1.0.0"}}}
		b := &fakeBindings{bound: map[string]bool{"party.contact.upsert": true}}
		c := &fakeConns{have: map[string]bool{"hubspot\x00conn-1": true}}
		cr := &fakeCreds{enrolled: map[string]bool{"hubspot": true}, revoked: map[string]bool{}}
		a := &fakeAttest{live: []attest.Attestation{{Provider: "hubspot", Ref: "conn-1", Subject: attest.SubjectConnection}}}
		tc.mut(m, b, c, cr, a)
		r, err := New(m, b, c, cr, a)
		if err != nil {
			t.Fatal(err)
		}
		st, reason, err := r.Resolve(ctx, "t1", p)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if st != tc.want {
			t.Errorf("%s = %s (%q), want %s", tc.name, st, reason, tc.want)
		}
		if st.Invocable() {
			t.Errorf("%s unexpectedly invocable", tc.name)
		}
	}
}

func TestResolveRejects(t *testing.T) {
	ctx := context.Background()
	r, _, _ := fullResolver()
	if _, _, err := r.Resolve(ctx, "", pin()); err == nil {
		t.Error("empty tenant accepted")
	}
	bad := pin()
	bad.Ref = ""
	if _, _, err := r.Resolve(ctx, "t1", bad); err == nil {
		t.Error("ref-less pin accepted")
	}
	if _, err := New(nil, fakeBindings{}, fakeConns{}, &fakeCreds{}, &fakeAttest{}); err == nil {
		t.Error("nil source accepted")
	}
}

func TestResolveForwardsTenant(t *testing.T) {
	ctx := context.Background()
	r, creds, att := fullResolver()
	if _, _, err := r.Resolve(ctx, "tenant-xyz", pin()); err != nil {
		t.Fatal(err)
	}
	if creds.seenTenant != "tenant-xyz" || att.seenTenant != "tenant-xyz" {
		t.Errorf("tenant not forwarded: %q %q", creds.seenTenant, att.seenTenant)
	}
}

func TestResolvePropagatesSourceErrors(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	c := &fakeConns{err: boom}
	r, _ := New(fakeManifest{tools: []ToolRef{{Name: "party.contact.upsert", Version: "1.0.0"}}},
		fakeBindings{bound: map[string]bool{"party.contact.upsert": true}},
		c, &fakeCreds{}, &fakeAttest{})
	if _, _, err := r.Resolve(ctx, "t1", pin()); !errors.Is(err, boom) {
		t.Fatalf("source error = %v, want boom", err)
	}
}

type stubMgr struct{ conns []fly.Connection }

func (s stubMgr) ListConnections(_ context.Context, _ string) ([]fly.Connection, error) {
	return s.conns, nil
}
func (s stubMgr) CreateCustomAPI(_ context.Context, _ fly.CustomAPIRequest) (fly.Connection, error) {
	return fly.Connection{}, nil
}
func (s stubMgr) TestCustomAPI(_ context.Context, _ fly.CustomAPITestRequest) (fly.CustomAPITestResult, error) {
	return fly.CustomAPITestResult{}, nil
}
func (s stubMgr) UpdateCustomAPI(_ context.Context, _ string, _ fly.CustomAPIUpdateRequest) error {
	return nil
}

type tenantCreds struct {
	enrolled map[string]bool // tenant -> enrolled
	revoked  map[string]bool
}

func (f tenantCreds) CredentialState(_ context.Context, tenant, provider string) (bool, bool, error) {
	if provider != "hubspot" {
		return false, false, nil
	}
	return f.enrolled[tenant], f.revoked[tenant], nil
}

type tenantAttest struct {
	live map[string][]attest.Attestation // tenant -> live rows
}

func (f tenantAttest) Live(_ context.Context, tenant string) ([]attest.Attestation, error) {
	return f.live[tenant], nil
}

// TestOrgConnectorNeedsTenantAuth proves the WP-R2 boundary: a
// shared Fly organization connector only ever advances
// resolution through non-invocable states. Invocability
// requires the resolving tenant's own credential enrollment
// plus a live attestation — another tenant's authorization
// never leaks across, even with identical pins and connections.
func TestOrgConnectorNeedsTenantAuth(t *testing.T) {
	ctx := context.Background()
	p := pin()
	r, err := New(
		fakeManifest{tools: []ToolRef{{Name: "party.contact.upsert", Version: "1.0.0"}}},
		fakeBindings{bound: map[string]bool{"party.contact.upsert": true}},
		fakeConns{have: map[string]bool{"hubspot\x00conn-1": true}},
		tenantCreds{enrolled: map[string]bool{"tenant-a": true}},
		tenantAttest{live: map[string][]attest.Attestation{
			"tenant-a": {{Provider: "hubspot", Ref: "conn-1", Subject: attest.SubjectConnection}},
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	st, _, err := r.Resolve(ctx, "tenant-a", p)
	if err != nil || st != r0.AvailabilityAttested {
		t.Fatalf("authorized tenant = %s %v", st, err)
	}
	st, reason, err := r.Resolve(ctx, "tenant-b", p)
	if err != nil {
		t.Fatalf("unauthorized tenant error: %v", err)
	}
	if st.Invocable() {
		t.Fatalf("unauthorized tenant invocable: %s", st)
	}
	if st != r0.AvailabilitySupported {
		t.Fatalf("unauthorized tenant = %s (%q), want supported", st, reason)
	}
}

func TestFlyConnectionsMatch(t *testing.T) {
	ctx := context.Background()
	fc := FlyConnections{Mgr: stubMgr{conns: []fly.Connection{{ID: "conn-1", Provider: "hubspot"}}}}
	ok, err := fc.HasConnection(ctx, "hubspot", "conn-1")
	if err != nil || !ok {
		t.Fatalf("match = %v %v", ok, err)
	}
	ok, err = fc.HasConnection(ctx, "hubspot", "conn-2")
	if err != nil || ok {
		t.Fatalf("wrong ref = %v %v", ok, err)
	}
	ok, err = fc.HasConnection(ctx, "other", "conn-1")
	if err != nil || ok {
		t.Fatalf("wrong provider = %v %v", ok, err)
	}
	if _, err := (FlyConnections{}).HasConnection(ctx, "hubspot", "conn-1"); err == nil {
		t.Error("nil manager accepted")
	}
}
