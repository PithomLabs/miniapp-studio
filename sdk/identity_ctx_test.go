package sdk

// GG-25-2: invocation identity is runtime-supplied, read-only and present on
// every execution context (Reader, Writer, Task, Item). Absence stays
// distinguishable so identity-dependent handlers can fail closed.

import (
	"context"
	"testing"
	"time"
)

func TestInvocationIdentityAcrossContexts(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	id := InvocationIdentity{Tenant: "ten1", Principal: "user-1", Kind: "human", Strength: "oidc"}
	if !id.Present() {
		t.Fatal("complete identity reported absent")
	}
	for name, v := range map[string]any{
		"reader": NewReaderWithIdentity(ctx, &fakeDB{}, now, id),
		"writer": NewWriterWithIdentity(ctx, &fakeDB{}, now, id),
		"task":   NewTask("ten1", "user-1", TaskHooks{}),
		"item":   NewItem("ten1", "user-1", "rec-1", TaskHooks{}),
	} {
		if got := TenantOf(v); got != "ten1" {
			t.Errorf("%s tenant = %q", name, got)
		}
		if got := PrincipalOf(v); got != "user-1" {
			t.Errorf("%s principal = %q", name, got)
		}
		carrier := v.(identityCarrier).Identity()
		switch name {
		case "reader", "writer":
			if carrier.Kind != "human" || carrier.Strength != "oidc" {
				t.Errorf("%s assurance = %q/%q", name, carrier.Kind, carrier.Strength)
			}
		default:
			// Task/Item constructors carry no assurance in this contract.
			if carrier.Kind != "" || carrier.Strength != "" {
				t.Errorf("%s invented assurance %q/%q", name, carrier.Kind, carrier.Strength)
			}
		}
	}
}

func TestIdentityAbsenceIsDistinguishable(t *testing.T) {
	now := time.Now()
	for name, v := range map[string]any{
		"reader": NewReader(context.Background(), &fakeDB{}, now),
		"writer": NewWriter(context.Background(), &fakeDB{}, now),
	} {
		c, ok := v.(identityCarrier)
		if !ok {
			t.Fatalf("%s does not carry identity", name)
		}
		if c.Identity().Present() {
			t.Errorf("%s reported a present identity", name)
		}
		if TenantOf(v) != "" || PrincipalOf(v) != "" {
			t.Errorf("%s absence not empty", name)
		}
	}
	// Foreign values never panic and carry no identity.
	if TenantOf(struct{}{}) != "" || PrincipalOf(42) != "" {
		t.Fatal("foreign value reported identity")
	}
}

func TestPartialIdentityPanics(t *testing.T) {
	now := time.Now()
	for name, fn := range map[string]func(){
		"reader tenant only": func() { NewReaderWithIdentity(context.Background(), &fakeDB{}, now, InvocationIdentity{Tenant: "t"}) },
		"reader principal only": func() {
			NewReaderWithIdentity(context.Background(), &fakeDB{}, now, InvocationIdentity{Principal: "p"})
		},
		"writer tenant only": func() { NewWriterWithIdentity(context.Background(), &fakeDB{}, now, InvocationIdentity{Tenant: "t"}) },
		"writer principal only": func() {
			NewWriterWithIdentity(context.Background(), &fakeDB{}, now, InvocationIdentity{Principal: "p"})
		},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: accepted a half identity", name)
				}
			}()
			fn()
		}()
	}
}

// TestIdentityIsNotReadFromContext proves the accessor is bound to the
// engine-constructed value and not to arbitrary context values. (The SDK is
// stdlib-only and never reads the t1/kernel identity channels; the runtime is
// the sole supplier through the constructors.)
func TestIdentityIsNotReadFromContext(t *testing.T) {
	ctx := context.WithValue(context.Background(), "tenant", "attacker")
	r := NewReaderWithIdentity(ctx, &fakeDB{}, time.Now(), InvocationIdentity{Tenant: "ten1", Principal: "u1"})
	if TenantOf(r) != "ten1" || PrincipalOf(r) != "u1" {
		t.Fatalf("context overrode identity: %q/%q", TenantOf(r), PrincipalOf(r))
	}
	// The accessor returns a copy: mutating it cannot change the context.
	got := r.Identity()
	got.Tenant = "evil"
	if TenantOf(r) != "ten1" {
		t.Fatal("identity is mutable through the accessor")
	}
}
