package mcp

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type stubDeployService struct {
	calls int
	last  DeploySubmission
	rec   DeployReceipt
	err   error
}

func (s *stubDeployService) RequestDeploy(_ context.Context, tenant string, sub DeploySubmission) (DeployReceipt, error) {
	s.calls++
	s.last = sub
	if s.err != nil {
		return DeployReceipt{}, s.err
	}
	if tenant == "" {
		panic("empty tenant reached the service")
	}
	return s.rec, nil
}

func deployArgs() map[string]any {
	return map[string]any{
		"project_id":      "p1",
		"idempotency_key": "123e4567-e89b-42d3-a456-426614174000",
		"environment":     "production",
		"merge_sha":       "0123456789abcdef0123456789abcdef01234567",
		"approval_id":     "a1",
	}
}

func boundDeployAdapter(t *testing.T, p Principal, svc *stubDeployService) *Adapter {
	t.Helper()
	a, err := NewAdapter(&fakeInvoker{result: map[string]any{"ok": true}}, p, NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a.SetDeployService(svc)
	return a
}

func TestDeployRequestWire(t *testing.T) {
	svc := &stubDeployService{rec: DeployReceipt{DeploymentID: "d1", State: "recorded"}}
	res := callTool(t, boundDeployAdapter(t, ownerPrincipal(), svc), ToolDeployRequest, deployArgs())
	if res.IsError {
		t.Fatalf("owner: %s", resultText(t, res))
	}
	if svc.calls != 1 {
		t.Fatalf("service calls = %d", svc.calls)
	}
	if svc.last.ApprovalID != "a1" || svc.last.Environment != "production" {
		t.Fatalf("submission = %+v", svc.last)
	}
	if !strings.Contains(resultText(t, res), "d1") {
		t.Fatalf("receipt missing id: %s", resultText(t, res))
	}
}

func TestDeployRequestDenials(t *testing.T) {
	for _, p := range []Principal{workerPrincipal(), testPrincipal()} {
		svc := &stubDeployService{}
		res := callTool(t, boundDeployAdapter(t, p, svc), ToolDeployRequest, deployArgs())
		if !res.IsError || !strings.Contains(resultText(t, res), "denied") {
			t.Fatalf("%s: %v %q, want denied", p.Class, res.IsError, resultText(t, res))
		}
		if svc.calls != 0 {
			t.Fatalf("%s: denied call reached the service", p.Class)
		}
	}
	bad := []map[string]any{
		{},
		{"project_id": "p1", "idempotency_key": "123e4567-e89b-42d3-a456-426614174000", "environment": "staging", "merge_sha": "0123456789abcdef0123456789abcdef01234567", "approval_id": "a1"},
		{"project_id": "p1", "idempotency_key": "123e4567-e89b-42d3-a456-426614174000", "environment": "production", "merge_sha": "short", "approval_id": "a1"},
		{"project_id": "p1", "idempotency_key": "123e4567-e89b-42d3-a456-426614174000", "environment": "production", "merge_sha": "0123456789abcdef0123456789abcdef01234567"},
	}
	for i, args := range bad {
		svc := &stubDeployService{}
		res := callTool(t, boundDeployAdapter(t, ownerPrincipal(), svc), ToolDeployRequest, args)
		if !res.IsError || !strings.Contains(resultText(t, res), "invalid") {
			t.Fatalf("bad[%d]: %v %q, want invalid", i, res.IsError, resultText(t, res))
		}
		if svc.calls != 0 {
			t.Fatalf("bad[%d]: invalid call reached the service", i)
		}
	}
}

func TestDeployRequestUnbound(t *testing.T) {
	a, err := NewAdapter(&fakeInvoker{result: map[string]any{"ok": true}}, ownerPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	res := callTool(t, a, ToolDeployRequest, deployArgs())
	if !res.IsError || !strings.Contains(resultText(t, res), "unproven") {
		t.Fatalf("got %v %q, want unproven", res.IsError, resultText(t, res))
	}
}

func TestDeployRequestTypedErrors(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{&ServiceError{Code: ErrStale, Msg: "head moved since approval"}, "stale"},
		{&ServiceError{Code: ErrConflict, Msg: "deploy already recorded"}, "conflict"},
		{errors.New("boom"), "internal"},
	} {
		svc := &stubDeployService{err: tc.err}
		res := callTool(t, boundDeployAdapter(t, ownerPrincipal(), svc), ToolDeployRequest, deployArgs())
		if !res.IsError || !strings.Contains(resultText(t, res), tc.want) {
			t.Fatalf("err=%v: got %q, want %q", tc.err, resultText(t, res), tc.want)
		}
	}
}
