package mcp

import (
	"context"
	"strings"
	"testing"
)

type stubCodeService struct {
	calls int
	last  CodeSubmission
	rec   CodeReceipt
	err   error
}

func (s *stubCodeService) RegisterCode(_ context.Context, tenant string, sub CodeSubmission) (CodeReceipt, error) {
	s.calls++
	s.last = sub
	if s.err != nil {
		return CodeReceipt{}, s.err
	}
	if tenant == "" {
		panic("empty tenant reached the service")
	}
	return s.rec, nil
}

func codeArgs() map[string]any {
	return map[string]any{
		"project_id":      "p1",
		"idempotency_key": "123e4567-e89b-42d3-a456-426614174000",
		"path":            "app",
		"plan_id":         "pl1",
		"plan_version":    1,
	}
}

func TestCodeRegisterWire(t *testing.T) {
	for _, princ := range []Principal{ownerPrincipal(), workerPrincipal()} {
		svc := &stubCodeService{rec: CodeReceipt{SnapshotID: "sha256:" + strings.Repeat("d", 64), Digest: "sha256:" + strings.Repeat("d", 64), FileCount: 3}}
		a, err := NewAdapter(&fakeInvoker{result: map[string]any{"ok": true}}, princ, NewCatalog(t.TempDir()))
		if err != nil {
			t.Fatal(err)
		}
		a.SetCodeService(svc)
		res := callTool(t, a, ToolCodeRegister, codeArgs())
		if res.IsError {
			t.Fatalf("%s: %s", princ.Class, resultText(t, res))
		}
		if svc.calls != 1 {
			t.Fatalf("%s: calls = %d", princ.Class, svc.calls)
		}
		if svc.last.Path != "app" || svc.last.PlanVersion != 1 {
			t.Fatalf("%s: submission = %+v", princ.Class, svc.last)
		}
		if svc.last.AuthorityKind != princ.Class {
			t.Fatalf("%s: authority = %q", princ.Class, svc.last.AuthorityKind)
		}
	}
}

func TestCodeRegisterDenials(t *testing.T) {
	svc := &stubCodeService{}
	a, err := NewAdapter(&fakeInvoker{}, testPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a.SetCodeService(svc)
	res := callTool(t, a, ToolCodeRegister, codeArgs())
	if !res.IsError || !strings.Contains(resultText(t, res), "denied") {
		t.Fatalf("tenant-read: %v %q, want denied", res.IsError, resultText(t, res))
	}
	if svc.calls != 0 {
		t.Fatal("denied call reached the service")
	}
	badVer := codeArgs()
	badVer["plan_version"] = 0
	svc2 := &stubCodeService{}
	a2, err := NewAdapter(&fakeInvoker{}, ownerPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a2.SetCodeService(svc2)
	res = callTool(t, a2, ToolCodeRegister, badVer)
	if !res.IsError {
		t.Fatal("plan_version 0 accepted")
	}
	if svc2.calls != 0 {
		t.Fatal("bad shape reached the service")
	}
	a3, err := NewAdapter(&fakeInvoker{}, ownerPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	res = callTool(t, a3, ToolCodeRegister, codeArgs())
	if !res.IsError || !strings.Contains(resultText(t, res), "unproven") {
		t.Fatalf("unbound: %v %q, want unproven", res.IsError, resultText(t, res))
	}
}
