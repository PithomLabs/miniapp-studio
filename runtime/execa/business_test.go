package execa

// GG-25-4 acceptance: the domain-authorization seam runs inside the executor,
// after canonical K3 authorization (and strength), before the approval consume
// and the handler, on the executor's own tenant-armed transaction. It can only
// deny.
//
// DB legs need TEST_MINIAPP_DATABASE_URL and skip honestly without it.

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

// fakeBusiness records the request and reads the tenant GUC from the supplied
// transaction (proving it is the executor's transaction, not a second one).
type fakeBusiness struct {
	calls int
	req   sdk.DomainRequest
	guc   string
	err   error
}

func (f *fakeBusiness) AuthorizeDomain(ctx context.Context, req sdk.DomainRequest) error {
	f.calls++
	f.req = req
	_ = req.DB.QueryRow(ctx, `SELECT current_setting('app.tenant_id', true)`).Scan(&f.guc)
	return f.err
}

type fakeApproval struct {
	calls int
	err   error
}

func (f *fakeApproval) Authorize(context.Context, pgx.Tx, ApprovalRequest) error {
	f.calls++
	return f.err
}

func TestDomainAuthorizerQuery(t *testing.T) {
	pool := testPool(t)
	app := sdk.New("biz-test")
	ran := 0
	handler := func(_ sdk.Reader, in testIn) (testOut, error) {
		ran++
		return testOut{Key: in.ID}, nil
	}
	q := sdk.Query[testIn, testOut](app, "t.biz", sdk.Spec[testIn]{Permission: "t.read"},
		sdk.Unkeyed(), handler)
	biz := &fakeBusiness{}
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: allowAll(t, "t.biz"),
		App: app, Domain: biz})
	if err != nil {
		t.Fatal(err)
	}
	op := QueryOp[testIn, testOut]{Ref: q, Spec: sdk.Spec[testIn]{Permission: "t.read"}, Handler: handler}
	ctx, in := context.Background(), testIn{ID: "x"}
	if _, err := InvokeQuery(ctx, e, op, "ten1", "u1", in); err != nil {
		t.Fatal(err)
	}
	if ran != 1 || biz.calls != 1 {
		t.Fatalf("ran=%d calls=%d, want 1/1", ran, biz.calls)
	}
	if biz.req.Tenant != "ten1" || biz.req.Principal != "u1" || biz.req.Operation != "t.biz" ||
		biz.req.Kind != "" || biz.req.Strength != "" || biz.req.Input != in {
		t.Fatalf("business request = %+v", biz.req)
	}
	if biz.guc != "ten1" {
		t.Fatalf("authorizer saw tenant GUC %q, want the executor's ten1", biz.guc)
	}

	// A refusal denies and never runs the handler.
	biz.err = fmt.Errorf("%w: no scope", sdk.ErrDomainDenied)
	before := ran
	if _, err := InvokeQuery(ctx, e, op, "ten1", "u1", in); !errors.Is(err, ErrDenied) {
		t.Fatalf("refusal err = %v, want ErrDenied", err)
	}
	if ran != before {
		t.Fatal("handler ran after a domain refusal")
	}

	// Any other failure is an infrastructure hold, fail closed, and the
	// handler never runs.
	biz.err = errors.New("authorization store down")
	before = ran
	if _, err := InvokeQuery(ctx, e, op, "ten1", "u1", in); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("infra err = %v, want ErrUnavailable", err)
	}
	if ran != before {
		t.Fatal("handler ran after an authorization infrastructure failure")
	}

	// Canonical K3 denial runs first: the domain seam is never consulted.
	deny, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: authz.NewStaticPolicy(nil),
		App: app, Domain: biz})
	if err != nil {
		t.Fatal(err)
	}
	biz.calls = 0
	if _, err := InvokeQuery(ctx, deny, op, "ten1", "u1", in); !errors.Is(err, ErrDenied) {
		t.Fatalf("K3 denial err = %v", err)
	}
	if biz.calls != 0 {
		t.Fatal("domain authorizer ran after a K3 denial")
	}
}

func TestDomainAuthorizerBeforeApproval(t *testing.T) {
	pool := testPool(t)
	app, _, c := testApp(t)
	ran := 0
	biz := &fakeBusiness{err: fmt.Errorf("%w: scope denied", sdk.ErrDomainDenied)}
	apr := &fakeApproval{}
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: allowAll(t, "t.put"),
		App: app, Domain: biz, Approval: apr})
	if err != nil {
		t.Fatal(err)
	}
	op := CommandOp[testIn, testOut]{Ref: c,
		Spec: sdk.Spec[testIn]{Permission: "t.write", LogicalKey: func(in testIn) string { return "k:" + in.ID }},
		Handler: func(_ sdk.Writer, in testIn) (testOut, error) {
			ran++
			return testOut{Key: in.ID}, nil
		},
		ApprovalBinding: func(testIn) ApprovalBinding { return ApprovalBinding{ID: "apr-1", Revision: 1} }}
	if _, err := InvokeCommand(context.Background(), e, op, "ten1", "u1", testIn{ID: "cmd"}); !errors.Is(err, ErrDenied) {
		t.Fatalf("err = %v, want ErrDenied", err)
	}
	if apr.calls != 0 {
		t.Fatal("approval was consumed before the domain authorization decision")
	}
	if ran != 0 {
		t.Fatal("handler ran after a domain refusal")
	}
	if biz.guc != "ten1" {
		t.Fatalf("authorizer GUC = %q, want ten1", biz.guc)
	}
}
