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
}
