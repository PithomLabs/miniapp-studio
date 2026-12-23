package tenantctx

// Trust-boundary rules: Install only at boundaries, VerifyInstall denies a
// contradicting ambient tenant, Resolve denies absence/invalidity.

import (
	"context"
	"testing"

	t1identity "github.com/PithomLabs/miniapp-studio/t1/identity"
)

func TestInstallVerifyResolve(t *testing.T) {
	ctx := context.Background()
	if _, ok := Resolve(ctx); ok {
		t.Fatal("empty context resolved a tenant")
	}
	ctx = Install(ctx, "ten1", "u1")
	if got, ok := Resolve(ctx); !ok || got != "ten1" {
		t.Fatalf("resolve = %q %v", got, ok)
	}
	// Matching explicit tenant keeps the principal.
	ctx2, err := VerifyInstall(ctx, "ten1")
	if err != nil {
		t.Fatalf("matching verify: %v", err)
	}
	if id, ok := t1identity.FromContext(ctx2); !ok || id.Principal != "u1" {
		t.Fatalf("principal lost: %+v %v", id, ok)
	}
	// A contradicting ambient tenant is a confused deputy: deny.
	if _, err := VerifyInstall(ctx, "ten2"); err == nil {
		t.Fatal("ambient/explicit tenant disagreement accepted")
	}
	// Empty explicit tenant is refused.
	if _, err := VerifyInstall(ctx, ""); err == nil {
		t.Fatal("empty explicit tenant accepted")
	}
	// Absent ambient identity: VerifyInstall installs the trusted tenant.
	ctx3, err := VerifyInstall(context.Background(), "ten9")
	if err != nil {
		t.Fatalf("install at boundary: %v", err)
	}
	if got, ok := Resolve(ctx3); !ok || got != "ten9" {
		t.Fatalf("resolve installed = %q %v", got, ok)
	}
	// Install overwrites only by contract at a boundary (documented).
	ctx4 := Install(ctx, "ten2", "u2")
	if got, _ := Resolve(ctx4); got != "ten2" {
		t.Fatalf("boundary reinstall = %q", got)
	}
	// Assurance rides alongside identity: absent by default, installed only
	// at a trusted boundary, never replacing the identity.
	if _, ok := AssuranceFrom(context.Background()); ok {
		t.Fatal("empty context resolved assurance")
	}
	ctx5 := InstallAssurance(ctx, "workload", "oidc")
	if a, ok := AssuranceFrom(ctx5); !ok || a.Kind != "workload" || a.Strength != "oidc" {
		t.Fatalf("assurance = %+v %v", a, ok)
	}
	if got, _ := Resolve(ctx5); got != "ten1" {
		t.Fatalf("assurance replaced identity: %q", got)
	}
}

// TestVerifyInstallIdentityMatrix pins the principal rule: the tenant check is
// the same as VerifyInstall and the principal check is strictly stricter than
// the old overwrite (a contradiction denies; it never silently prefers one).
func TestVerifyInstallIdentityMatrix(t *testing.T) {
	base := Install(context.Background(), "ten1", "u1")
	if got, err := VerifyInstallIdentity(context.Background(), "ten1", "u1"); err != nil {
		t.Fatalf("absent ambient: %v", err)
	} else if id, _ := t1identity.FromContext(got); id.Tenant != "ten1" || id.Principal != "u1" {
		t.Fatalf("absent ambient installed %+v", id)
	}
	if _, err := VerifyInstallIdentity(base, "ten1", "u1"); err != nil {
		t.Fatalf("matching: %v", err)
	}
	for name, tc := range map[string]struct{ tenant, principal string }{
		"tenant contradiction":    {"ten2", "u1"},
		"principal contradiction": {"ten1", "u2"},
		"both contradict":         {"ten2", "u2"},
		"empty tenant":            {"", "u1"},
		"empty principal":         {"ten1", ""},
	} {
		if _, err := VerifyInstallIdentity(base, tc.tenant, tc.principal); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// Ambient identity with no principal: the trusted principal is installed.
	ctx := t1identity.WithIdentity(context.Background(), t1identity.Identity{Tenant: "ten1"})
	got, err := VerifyInstallIdentity(ctx, "ten1", "u1")
	if err != nil {
		t.Fatal(err)
	}
	if id, ok := t1identity.FromContext(got); !ok || id.Principal != "u1" {
		t.Fatalf("principal not installed: %+v %v", id, ok)
	}
}
