package execa

// GG-25-2 acceptance: the Class A execution contexts carry the runtime's
// verified invocation identity, and that identity is attribution only -
// authorization and RLS stay independently authoritative.
//
// DB legs need TEST_MINIAPP_DATABASE_URL and skip honestly without it.

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/tenantctx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

// mutablePolicy flips its verdict to model a membership/grant revocation
// between two invocations.
type mutablePolicy struct{ allow bool }

func (p *mutablePolicy) Allows(context.Context, authz.Permission) (bool, error) {
	return p.allow, nil
}

func TestQueryHandlerSeesTrustedIdentity(t *testing.T) {
	pool := testPool(t)
	app := sdk.New("identity-test")
	var seen sdk.InvocationIdentity
	runs := 0
	handler := func(ctx sdk.Reader, in testIn) (testOut, error) {
		runs++
		seen = ctx.Identity()
		return testOut{Key: in.ID}, nil
	}
	q := sdk.Query[testIn, testOut](app, "t.who",
		sdk.Spec[testIn]{Permission: "t.read", RequiredStrength: "oidc"}, sdk.Unkeyed(), handler)
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: allowAll(t, "t.who"), App: app})
	if err != nil {
		t.Fatal(err)
	}
	op := QueryOp[testIn, testOut]{Ref: q,
		Spec: sdk.Spec[testIn]{Permission: "t.read", RequiredStrength: "oidc"}, Handler: handler}
	ctx := tenantctx.InstallAssurance(context.Background(), "workload", "oidc")
	if _, err := InvokeQuery(ctx, e, op, "ten1", "u1", testIn{ID: "a"}); err != nil {
		t.Fatal(err)
	}
	if seen.Tenant != "ten1" || seen.Principal != "u1" || !seen.Present() {
		t.Fatalf("handler identity = %+v, want ten1/u1", seen)
	}
	if seen.Kind != "workload" || seen.Strength != "oidc" {
		t.Fatalf("handler assurance = %q/%q, want ingress-installed workload/oidc", seen.Kind, seen.Strength)
	}
	// Insufficient strength denies through the authorization path.
	if _, err := InvokeQuery(tenantctx.InstallAssurance(context.Background(), "human", "session"),
		e, op, "ten1", "u1", testIn{ID: "b"}); !errors.Is(err, ErrDenied) {
		t.Fatalf("insufficient strength err = %v, want ErrDenied", err)
	}
	// Absent assurance is unknown, never implicitly sufficient.
	if _, err := InvokeQuery(context.Background(), e, op, "ten1", "u1", testIn{ID: "b2"}); !errors.Is(err, ErrDenied) {
		t.Fatalf("absent assurance err = %v, want ErrDenied", err)
	}
	// Satisfied strength never substitutes for a denying grant.
	eDeny, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: authz.NewStaticPolicy(nil), App: app})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := InvokeQuery(ctx, eDeny, op, "ten1", "u1", testIn{ID: "b3"}); !errors.Is(err, ErrDenied) {
		t.Fatalf("strength-without-grant err = %v, want ErrDenied", err)
	}
	if runs != 1 {
		t.Fatalf("handler runs = %d, want 1 (denied calls must not run)", runs)
	}
	// A hand-built Spec cannot drop the registered requirement.
	weaker := op
	weaker.Spec.RequiredStrength = ""
	if _, err := InvokeQuery(ctx, e, weaker, "ten1", "u1", testIn{ID: "c"}); !errors.Is(err, ErrInternal) {
		t.Fatalf("weakened spec err = %v, want ErrInternal", err)
	}
}

func TestQueryIdentityMismatchDenied(t *testing.T) {
	pool := testPool(t)
	app, q, _ := testApp(t)
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: allowAll(t, "t.get"), App: app})
	if err != nil {
		t.Fatal(err)
	}
	ran := false
	op := QueryOp[testIn, testOut]{Ref: q, Spec: sdk.Spec[testIn]{Permission: "t.read"},
		Handler: func(ctx sdk.Reader, in testIn) (testOut, error) { ran = true; return testOut{}, nil }}
	// The runtime already installed tenB; the caller claims ten1.
	ctx := tenantctx.Install(context.Background(), "tenB", "u1")
	if _, err := InvokeQuery(ctx, e, op, "ten1", "u1", testIn{}); !errors.Is(err, ErrDenied) {
		t.Fatalf("mismatched tenant err = %v, want ErrDenied", err)
	}
	if ran {
		t.Fatal("handler ran under a contradictory identity")
	}
}

func TestQueryAuthorizationRevocationDenied(t *testing.T) {
	pool := testPool(t)
	app, q, _ := testApp(t)
	pol := &mutablePolicy{allow: true}
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: pol, App: app})
	if err != nil {
		t.Fatal(err)
	}
	runs := 0
	op := QueryOp[testIn, testOut]{Ref: q, Spec: sdk.Spec[testIn]{Permission: "t.read"},
		Handler: func(ctx sdk.Reader, in testIn) (testOut, error) {
			runs++
			if ctx.Identity().Tenant != "ten1" {
				t.Fatalf("identity lost: %+v", ctx.Identity())
			}
			return testOut{}, nil
		}}
	ctx := context.Background()
	if _, err := InvokeQuery(ctx, e, op, "ten1", "u1", testIn{}); err != nil {
		t.Fatal(err)
	}
	pol.allow = false // revoked between operations
	if _, err := InvokeQuery(ctx, e, op, "ten1", "u1", testIn{}); !errors.Is(err, ErrDenied) {
		t.Fatalf("post-revocation err = %v, want ErrDenied", err)
	}
	if runs != 1 {
		t.Fatalf("handler runs = %d, want 1 (the revoked call must not run)", runs)
	}
}

// TestQueryRLSAppRoleTenantIsolation proves the tenant transaction context
// remains independently enforced: run as the restricted application role and
// read another tenant's rows, which forced RLS must hide.
func TestQueryRLSAppRoleTenantIsolation(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	if err := mtest.EnsureAppTestRole(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := mtest.GrantAppTestDML(ctx, pool, "miniapp_command_results"); err != nil {
		t.Fatal(err)
	}
	appPool, err := pgxpool.New(ctx, mtest.AppDSN(t, "TEST_MINIAPP_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(appPool.Close)
	for _, tenant := range []string{"rls-tenant-a", "rls-tenant-b"} {
		rows := 1
		if tenant == "rls-tenant-b" {
			rows = 2
		}
		for i := 0; i < rows; i++ {
			if _, err := pool.Exec(ctx, `INSERT INTO miniapp_command_results
(tenant_id, operation, logical_key, input_fingerprint, result)
VALUES ($1,'t.rls',$2,'fp','{}')`, tenant, fmt.Sprintf("key-%s-%d", tenant, i)); err != nil {
				t.Fatal(err)
			}
		}
	}
	app := sdk.New("rls-test")
	var seenRows int
	var seenTenant, seenVisible string
	op := QueryOp[testIn, testOut]{Ref: sdk.Query[testIn, testOut](app, "t.rls",
		sdk.Spec[testIn]{Permission: "t.read"}, sdk.Unkeyed(),
		func(ctx sdk.Reader, in testIn) (testOut, error) {
			seenTenant = ctx.Identity().Tenant
			if err := ctx.DB().QueryRow(context.Background(),
				`SELECT count(*) FROM miniapp_command_results`).Scan(&seenRows); err != nil {
				return testOut{}, err
			}
			return testOut{}, ctx.DB().QueryRow(context.Background(),
				`SELECT tenant_id FROM miniapp_command_results ORDER BY tenant_id LIMIT 1`).Scan(&seenVisible)
		}),
		Spec: sdk.Spec[testIn]{Permission: "t.read"},
		Handler: func(ctx sdk.Reader, in testIn) (testOut, error) {
			seenTenant = ctx.Identity().Tenant
			if err := ctx.DB().QueryRow(context.Background(),
				`SELECT count(*) FROM miniapp_command_results`).Scan(&seenRows); err != nil {
				return testOut{}, err
			}
			return testOut{}, ctx.DB().QueryRow(context.Background(),
				`SELECT tenant_id FROM miniapp_command_results ORDER BY tenant_id LIMIT 1`).Scan(&seenVisible)
		}}
	e, err := New(Config{Pool: appPool, Pol: policy.Default(), Auth: allowAll(t, "t.rls"), App: app})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := InvokeQuery(ctx, e, op, "rls-tenant-a", "u1", testIn{}); err != nil {
		t.Fatal(err)
	}
	// A's 1 row must be the only visible row: B has 2, so a wrong/absent
	// GUC cannot satisfy this assertion.
	if seenTenant != "rls-tenant-a" || seenRows != 1 || seenVisible != "rls-tenant-a" {
		t.Fatalf("tenant=%q rows=%d visible=%q, want rls-tenant-a/1/rls-tenant-a",
			seenTenant, seenRows, seenVisible)
	}
	// Cross-tenant INSERT under the app role is refused by WITH CHECK.
	ptx, err := appPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ptx.Rollback(ctx) }()
	if _, err := ptx.Exec(ctx, "SELECT set_config('app.tenant_id', 'rls-tenant-b', true)"); err != nil {
		t.Fatal(err)
	}
	_, insErr := ptx.Exec(ctx, `INSERT INTO miniapp_command_results
(tenant_id, operation, logical_key, input_fingerprint, result)
VALUES ('rls-tenant-a','t.rls','cross','fp','{}')`)
	var pgErr *pgconn.PgError
	if !errors.As(insErr, &pgErr) || pgErr.Code != "42501" {
		t.Fatalf("cross-tenant INSERT err = %v, want RLS SQLSTATE 42501", insErr)
	}
}

func TestQueryPrincipalMismatchDenied(t *testing.T) {
	pool := testPool(t)
	app, q, _ := testApp(t)
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: allowAll(t, "t.get"), App: app})
	if err != nil {
		t.Fatal(err)
	}
	ran := false
	op := QueryOp[testIn, testOut]{Ref: q, Spec: sdk.Spec[testIn]{Permission: "t.read"},
		Handler: func(ctx sdk.Reader, in testIn) (testOut, error) { ran = true; return testOut{}, nil }}
	// Same tenant, different already-verified ambient principal: refuse,
	// exactly like the tenant contradiction (never silently overwrite).
	ctx := tenantctx.Install(context.Background(), "ten1", "attacker")
	if _, err := InvokeQuery(ctx, e, op, "ten1", "u1", testIn{}); !errors.Is(err, ErrDenied) {
		t.Fatalf("mismatched principal err = %v, want ErrDenied", err)
	}
	if ran {
		t.Fatal("handler ran under a contradictory principal")
	}
}

func TestCommandHandlerSeesTrustedIdentity(t *testing.T) {
	pool := testPool(t)
	app := sdk.New("command-identity-test")
	var seen sdk.InvocationIdentity
	handler := func(ctx sdk.Writer, in testIn) (testOut, error) {
		seen = ctx.Identity()
		return testOut{Key: in.ID}, nil
	}
	ref := sdk.Command[testIn, testOut](app, "t.gov",
		sdk.Spec[testIn]{Permission: "t.write", RequiredStrength: "oidc",
			LogicalKey: func(in testIn) string { return "k:" + in.ID }}, handler)
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: allowAll(t, "t.gov"), App: app})
	if err != nil {
		t.Fatal(err)
	}
	op := CommandOp[testIn, testOut]{Ref: ref,
		Spec: sdk.Spec[testIn]{Permission: "t.write", RequiredStrength: "oidc",
			LogicalKey: func(in testIn) string { return "k:" + in.ID }}, Handler: handler}
	if _, err := InvokeCommand(tenantctx.InstallAssurance(context.Background(), "human", "oidc"),
		e, op, "ten1", "u1", testIn{ID: "cmd-id"}); err != nil {
		t.Fatal(err)
	}
	if seen.Tenant != "ten1" || seen.Principal != "u1" || !seen.Present() {
		t.Fatalf("command identity = %+v, want ten1/u1", seen)
	}
	if seen.Kind != "human" || seen.Strength != "oidc" {
		t.Fatalf("command assurance = %q/%q", seen.Kind, seen.Strength)
	}
	// The same engine refuses an operation whose strength is insufficient.
	if _, err := InvokeCommand(tenantctx.InstallAssurance(context.Background(), "human", "session"),
		e, op, "ten1", "u1", testIn{ID: "cmd-id-2"}); !errors.Is(err, ErrDenied) {
		t.Fatalf("command insufficient strength err = %v, want ErrDenied", err)
	}
}
