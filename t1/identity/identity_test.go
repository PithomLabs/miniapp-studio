package identity

import (
	"context"
	"testing"
)

func TestIdentity_ContextRoundTrip(t *testing.T) {
	id := Identity{Tenant: "acme", Principal: "op-1", Workload: "worker-3", ExecutionID: "ex-9"}
	ctx := WithIdentity(context.Background(), id)
	got, ok := FromContext(ctx)
	if !ok || got != id {
		t.Fatalf("round trip = %+v,%v want %+v,true", got, ok, id)
	}
	if _, ok := FromContext(context.Background()); ok {
		t.Fatal("empty ctx must yield ok=false")
	}
}

func TestIdentity_Validate(t *testing.T) {
	if err := (Identity{Tenant: "t"}).Validate(); err != nil {
		t.Fatalf("tenant-only must validate: %v", err)
	}
	if err := (Identity{}).Validate(); err == nil {
		t.Fatal("empty identity must not validate")
	}
	if err := (Identity{Tenant: "t", Delegated: true}).Validate(); err == nil {
		t.Fatal("delegated without DelegatedBy must not validate")
	}
}

func TestIdentity_CarrierRoundTrip(t *testing.T) {
	id := Identity{Tenant: "acme", Principal: "op-1", Workload: "w", ExecutionID: "ex-1", Delegated: true, DelegatedBy: "root"}
	ctx := WithIdentity(context.Background(), id)
	c := map[string]string{}
	Inject(ctx, c)
	back, ok := FromContext(Extract(c))
	if !ok || back != id {
		t.Fatalf("carrier round trip = %+v,%v", back, ok)
	}
	if _, ok := FromContext(Extract(map[string]string{})); ok {
		t.Fatal("empty carrier must yield ok=false")
	}
	Inject(context.Background(), nil) // must not panic
}

func TestIdentity_RequireTenant(t *testing.T) {
	ctx := WithIdentity(context.Background(), Identity{Tenant: "acme"})
	if got, err := RequireTenant(ctx); err != nil || got != "acme" {
		t.Fatalf("RequireTenant = %q,%v", got, err)
	}
	if _, err := RequireTenant(context.Background()); err == nil {
		t.Fatal("RequireTenant without identity must fail")
	}
}

func TestIdentity_Delegate(t *testing.T) {
	parent := WithIdentity(context.Background(), Identity{Tenant: "acme", Principal: "root"})
	child, err := Delegate(parent, "agent-7")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := FromContext(child)
	if !got.Delegated || got.DelegatedBy != "root" || got.Principal != "agent-7" || got.Tenant != "acme" {
		t.Fatalf("delegated = %+v", got)
	}
	if _, err := Delegate(context.Background(), "x"); err == nil {
		t.Fatal("delegate without parent identity must fail")
	}
}
