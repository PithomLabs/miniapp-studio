package mcp

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type stubPrService struct {
	calls int
	last  PrSubmission
	rec   PrReceipt
	err   error
}

func (s *stubPrService) PreparePR(_ context.Context, tenant string, sub PrSubmission) (PrReceipt, error) {
	s.calls++
	s.last = sub
	if s.err != nil {
		return PrReceipt{}, s.err
	}
	if tenant == "" {
		panic("empty tenant reached the service")
	}
	return s.rec, nil
}

func prArgs() map[string]any {
	return map[string]any{
		"project_id":      "p1",
		"idempotency_key": "123e4567-e89b-42d3-a456-426614174000",
		"snapshot_id":     "s1",
	}
}

func boundPrAdapter(t *testing.T, p Principal, svc *stubPrService) *Adapter {
	t.Helper()
	a, err := NewAdapter(&fakeInvoker{result: map[string]any{"ok": true}}, p, NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a.SetPrService(svc)
	return a
}

func TestPrPrepareWire(t *testing.T) {
	svc := &stubPrService{rec: PrReceipt{Number: 7, URL: "https://example.test/pr/7", HeadSHA: strings.Repeat("a", 40)}}
	res := callTool(t, boundPrAdapter(t, ownerPrincipal(), svc), ToolPRPrepare, prArgs())
	if res.IsError {
		t.Fatalf("owner: %s", resultText(t, res))
	}
	if svc.calls != 1 {
		t.Fatalf("service calls = %d", svc.calls)
	}
	if svc.last.ProjectID != "p1" || svc.last.SnapshotID != "s1" {
		t.Fatalf("submission = %+v", svc.last)
	}
	if !strings.Contains(resultText(t, res), "pr/7") {
		t.Fatalf("receipt missing: %s", resultText(t, res))
	}
}

func TestPrPrepareDenials(t *testing.T) {
	for _, p := range []Principal{workerPrincipal(), testPrincipal()} {
		svc := &stubPrService{}
		res := callTool(t, boundPrAdapter(t, p, svc), ToolPRPrepare, prArgs())
		if !res.IsError || !strings.Contains(resultText(t, res), "denied") {
			t.Fatalf("%s: %v %q, want denied", p.Class, res.IsError, resultText(t, res))
		}
		if svc.calls != 0 {
			t.Fatalf("%s: denied call reached the service", p.Class)
		}
	}
	bad := []map[string]any{
		{},
		{"project_id": "p1"},
		{"project_id": "p1", "idempotency_key": "not-a-uuid", "snapshot_id": "s1"},
	}
	for i, args := range bad {
		svc := &stubPrService{}
		res := callTool(t, boundPrAdapter(t, ownerPrincipal(), svc), ToolPRPrepare, args)
		if !res.IsError || !strings.Contains(resultText(t, res), "invalid") {
			t.Fatalf("bad[%d]: %v %q, want invalid", i, res.IsError, resultText(t, res))
		}
		if svc.calls != 0 {
			t.Fatalf("bad[%d]: invalid call reached the service", i)
		}
	}
}

func TestPrPrepareUnbound(t *testing.T) {
	a, err := NewAdapter(&fakeInvoker{result: map[string]any{"ok": true}}, ownerPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	res := callTool(t, a, ToolPRPrepare, prArgs())
	if !res.IsError || !strings.Contains(resultText(t, res), "unproven") {
		t.Fatalf("got %v %q, want unproven", res.IsError, resultText(t, res))
	}
}

func TestPrPrepareTypedErrors(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{&ServiceError{Code: ErrDenied, Msg: "no merge policy"}, "denied"},
		{&ServiceError{Code: ErrConflict, Msg: "head moved"}, "conflict"},
		{errors.New("boom"), "internal"},
	} {
		svc := &stubPrService{err: tc.err}
		res := callTool(t, boundPrAdapter(t, ownerPrincipal(), svc), ToolPRPrepare, prArgs())
		if !res.IsError || !strings.Contains(resultText(t, res), tc.want) {
			t.Fatalf("err=%v: got %q, want %q", tc.err, resultText(t, res), tc.want)
		}
	}
}
