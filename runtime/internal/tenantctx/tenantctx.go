// Package tenantctx is the single ambient-tenant channel for the v3
// runtime (F-01). It wraps t1/identity with the runtime's trust
// rules; exactly one package may define them, so every boundary
// behaves identically (divergence here would be a hole).
//
// Rules:
//   - Install: used ONLY at trust boundaries with verified values
//     (ingress args, intake-verified worker args, static trigger
//     bindings, explicit hook/attempt tenants). Overwrites.
//   - VerifyInstall: for call sites holding an explicit trusted
//     tenant alongside an ambient one. Absent ambient identity is
//     installed; present-but-different ambient tenant DENIES
//     (confused deputy — two trusted sources disagreeing is a bug,
//     failed closed, never silently resolved).
//   - VerifyInstallIdentity reconciles BOTH the tenant and the
//     principal: either contradiction denies (the same
//     confused-deputy rule), and an absent ambient identity is
//     installed from the trusted pair.
//   - Tenant resolution for checks reads ambient identity and
//     denies on absence (see GrantStore). Miniapp code can never
//     install (internal package — unimportable outside runtime).
package tenantctx

import (
	"context"
	"fmt"

	t1identity "github.com/PithomLabs/miniapp-studio/t1/identity"
)

// Install attaches verified identity. See package doc for the
// call-site contract (verified values only).
func Install(ctx context.Context, tenant, principal string) context.Context {
	return t1identity.WithIdentity(ctx, t1identity.Identity{Tenant: tenant, Principal: principal})
}

// VerifyInstall reconciles an explicit trusted tenant with ambient
// identity. Returns ctx carrying tenant, or error on mismatch.
func VerifyInstall(ctx context.Context, tenant string) (context.Context, error) {
	if tenant == "" {
		return nil, fmt.Errorf("tenantctx: explicit tenant required")
	}
	if id, ok := t1identity.FromContext(ctx); ok && id.Tenant != "" && id.Tenant != tenant {
		return nil, fmt.Errorf("tenantctx: ambient tenant %q contradicts trusted tenant %q", id.Tenant, tenant)
	}
	id, _ := t1identity.FromContext(ctx)
	return Install(ctx, tenant, id.Principal), nil
}

// VerifyInstallIdentity is VerifyInstall plus principal reconciliation: an
// ambient identity whose tenant OR principal contradicts the trusted pair
// denies (two trusted sources disagreeing is a bug, never silently resolved).
// Absent ambient identity installs the trusted pair.
func VerifyInstallIdentity(ctx context.Context, tenant, principal string) (context.Context, error) {
	if tenant == "" || principal == "" {
		return nil, fmt.Errorf("tenantctx: explicit tenant and principal required")
	}
	if id, ok := t1identity.FromContext(ctx); ok {
		if id.Tenant != "" && id.Tenant != tenant {
			return nil, fmt.Errorf("tenantctx: ambient tenant %q contradicts trusted tenant %q", id.Tenant, tenant)
		}
		if id.Principal != "" && id.Principal != principal {
			return nil, fmt.Errorf("tenantctx: ambient principal %q contradicts trusted principal %q", id.Principal, principal)
		}
	}
	return Install(ctx, tenant, principal), nil
}

// Resolve returns the ambient tenant ("", false when absent or
// invalid). Check paths deny on false.
func Resolve(ctx context.Context) (string, bool) {
	id, ok := t1identity.FromContext(ctx)
	if !ok {
		return "", false
	}
	if err := id.Validate(); err != nil {
		return "", false
	}
	return id.Tenant, true
}
