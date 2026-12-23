package execa

// R-4/ARD-7 activation pin: the governed Class A constructor cannot
// produce an executor without a durable approval policy. Hermetic
// (construction only); the policy's transactional behavior lives in
// approval_test.go on the PG18 lane.

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

func TestGovernedRequiresApprovalPolicy(t *testing.T) {
	app, _, _ := testApp(t)
	cfg := Config{Pool: &pgxpool.Pool{}, Pol: policy.Default(), Auth: allowAll(t, "t.put"), App: app}
	if _, err := NewGoverned(cfg); err == nil {
		t.Fatal("NewGoverned built an executor with no approval policy")
	}
	cfg.Approval = ReferenceApprovalPolicy{}
	e, err := NewGoverned(cfg)
	if err != nil {
		t.Fatalf("NewGoverned with the reference policy: %v", err)
	}
	if e.approval == nil {
		t.Fatal("governed executor lost its approval policy")
	}
	// A typed-nil policy is not a policy: it must be refused, not panic later.
	var typedNil *nilApproval
	cfg.Approval = typedNil
	if _, err := NewGoverned(cfg); err == nil {
		t.Fatal("NewGoverned accepted a typed-nil approval policy")
	}
}

// nilApproval is a nil-safe policy used to prove typed-nil detection.
type nilApproval struct{}

func (*nilApproval) Authorize(context.Context, pgx.Tx, ApprovalRequest) error { return nil }
