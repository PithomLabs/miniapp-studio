package mcp

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type stubHandoffService struct {
	calls int
	last  string
	pkt   HandoffPacket
	err   error
}

func (s *stubHandoffService) GetHandoff(_ context.Context, tenant, deploymentID string) (HandoffPacket, error) {
	s.calls++
	s.last = deploymentID
	if s.err != nil {
		return HandoffPacket{}, s.err
	}
	if tenant == "" {
		panic("empty tenant reached the service")
	}
	return s.pkt, nil
}

func boundHandoffAdapter(t *testing.T, p Principal, svc *stubHandoffService) *Adapter {
	t.Helper()
	a, err := NewAdapter(&fakeInvoker{result: map[string]any{"ok": true}}, p, NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a.SetHandoffService(svc)
	return a
}

func TestHandoffGetWire(t *testing.T) {
	for _, princ := range []Principal{testPrincipal(), workerPrincipal(), ownerPrincipal()} {
		svc := &stubHandoffService{pkt: HandoffPacket{DeploymentID: "d1", State: "healthy", Snapshot: "s", MergeSHA: strings.Repeat("b", 40), Rollback: "d0"}}
		res := callTool(t, boundHandoffAdapter(t, princ, svc), ToolHandoffGet, map[string]any{"deployment_id": "d1"})
		if res.IsError {
			t.Fatalf("%s: %s", princ.Class, resultText(t, res))
		}
		if svc.calls != 1 || svc.last != "d1" {
			t.Fatalf("%s: calls=%d last=%q", princ.Class, svc.calls, svc.last)
		}
		if !strings.Contains(resultText(t, res), "d0") {
			t.Fatalf("%s: packet missing rollback: %s", princ.Class, resultText(t, res))
		}
	}
}

func TestHandoffGetDenials(t *testing.T) {
	svc := &stubHandoffService{}
	res := callTool(t, boundHandoffAdapter(t, testPrincipal(), svc), ToolHandoffGet, map[string]any{})
	if !res.IsError || !strings.Contains(resultText(t, res), "invalid") {
		t.Fatalf("got %v %q, want invalid", res.IsError, resultText(t, res))
	}
	if svc.calls != 0 {
		t.Fatal("invalid call reached the service")
	}
}

func TestHandoffGetUnbound(t *testing.T) {
	a, err := NewAdapter(&fakeInvoker{result: map[string]any{"ok": true}}, testPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	res := callTool(t, a, ToolHandoffGet, map[string]any{"deployment_id": "d1"})
	if !res.IsError || !strings.Contains(resultText(t, res), "unproven") {
		t.Fatalf("got %v %q, want unproven", res.IsError, resultText(t, res))
	}
}

func TestHandoffGetTypedErrors(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{&ServiceError{Code: ErrNotFound, Msg: "unknown deployment"}, "not-found"},
		{errors.New("boom"), "internal"},
	} {
		svc := &stubHandoffService{err: tc.err}
		res := callTool(t, boundHandoffAdapter(t, testPrincipal(), svc), ToolHandoffGet, map[string]any{"deployment_id": "d1"})
		if !res.IsError || !strings.Contains(resultText(t, res), tc.want) {
			t.Fatalf("err=%v: got %q, want %q", tc.err, resultText(t, res), tc.want)
		}
	}
}
