package mcp

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"strings"
	"testing"
)

type stubApprovalService struct {
	requestCalls int
	statusCalls  int
	last         ApprovalSubmission
	rec          ApprovalReceipt
	status       ApprovalStatus
	err          error
}

func (s *stubApprovalService) RequestApproval(_ context.Context, tenant string, sub ApprovalSubmission) (ApprovalReceipt, error) {
	s.requestCalls++
	s.last = sub
	if s.err != nil {
		return ApprovalReceipt{}, s.err
	}
	if tenant == "" {
		panic("empty tenant reached the service")
	}
	return s.rec, nil
}

func (s *stubApprovalService) ApprovalStatus(_ context.Context, tenant, requestID string) (ApprovalStatus, error) {
	s.statusCalls++
	if s.err != nil {
		return ApprovalStatus{}, s.err
	}
	if tenant == "" || requestID == "" {
		panic("empty tenant/request reached the service")
	}
	return s.status, nil
}

func approvalArgs() map[string]any {
	return map[string]any{
		"project_id":      "p1",
		"idempotency_key": "123e4567-e89b-42d3-a456-426614174000",
		"subject_type":    "plan",
		"subject_digest":  strings.Repeat("c", 64),
		"scopes":          []any{"implement"},
	}
}

func boundApprovalAdapter(t *testing.T, p Principal, svc *stubApprovalService) *Adapter {
	t.Helper()
	a, err := NewAdapter(&fakeInvoker{result: map[string]any{"ok": true}}, p, NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a.SetApprovalService(svc)
	return a
}

func TestApprovalRequestWire(t *testing.T) {
	for _, princ := range []Principal{ownerPrincipal(), workerPrincipal()} {
		svc := &stubApprovalService{rec: ApprovalReceipt{ID: "a1", State: "pending", ExpiresAt: "2030-01-01T00:00:00Z", URL: "/v1/approvals/t/a1"}}
		res := callTool(t, boundApprovalAdapter(t, princ, svc), ToolApprovalRequest, approvalArgs())
		if res.IsError {
			t.Fatalf("%s: %s", princ.Class, resultText(t, res))
		}
		if svc.requestCalls != 1 {
			t.Fatalf("%s: service calls = %d", princ.Class, svc.requestCalls)
		}
		if svc.last.SubjectDigest != strings.Repeat("c", 64) {
			t.Fatalf("%s: submission = %+v", princ.Class, svc.last)
		}
		if svc.last.AuthorityKind != princ.Class {
			t.Fatalf("%s: authority = %q", princ.Class, svc.last.AuthorityKind)
		}
	}
}

func TestApprovalRequestDenials(t *testing.T) {
	svc := &stubApprovalService{}
	res := callTool(t, boundApprovalAdapter(t, testPrincipal(), svc), ToolApprovalRequest, approvalArgs())
	if !res.IsError || !strings.Contains(resultText(t, res), "denied") {
		t.Fatalf("tenant-read: %v %q, want denied", res.IsError, resultText(t, res))
	}
	if svc.requestCalls != 0 {
		t.Fatal("denied call reached the service")
	}
	badDigest := approvalArgs()
	badDigest["subject_digest"] = "zzz"
	badType := approvalArgs()
	badType["subject_type"] = "crew"
	for i, args := range []map[string]any{badDigest, badType} {
		svc := &stubApprovalService{}
		res := callTool(t, boundApprovalAdapter(t, ownerPrincipal(), svc), ToolApprovalRequest, args)
		if !res.IsError {
			t.Fatalf("bad[%d] accepted", i)
		}
		if svc.requestCalls != 0 {
			t.Fatalf("bad[%d] reached the service", i)
		}
	}
	a, err := NewAdapter(&fakeInvoker{}, ownerPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	res = callTool(t, a, ToolApprovalRequest, approvalArgs())
	if !res.IsError || !strings.Contains(resultText(t, res), "unproven") {
		t.Fatalf("unbound: %v %q, want unproven", res.IsError, resultText(t, res))
	}
}

func TestApprovalStatusWire(t *testing.T) {
	for _, princ := range []Principal{testPrincipal(), ownerPrincipal(), workerPrincipal()} {
		svc := &stubApprovalService{status: ApprovalStatus{ID: "a1", State: "approved", Approver: "o", Digest: "d"}}
		res := callTool(t, boundApprovalAdapter(t, princ, svc), ToolApprovalStatus, map[string]any{"approval_id": "a1"})
		if res.IsError {
			t.Fatalf("%s: %s", princ.Class, resultText(t, res))
		}
		if svc.statusCalls != 1 {
			t.Fatalf("%s: status calls = %d", princ.Class, svc.statusCalls)
		}
	}
	svc := &stubApprovalService{}
	res := callTool(t, boundApprovalAdapter(t, testPrincipal(), svc), ToolApprovalStatus, map[string]any{})
	if !res.IsError {
		t.Fatal("empty approval_id accepted")
	}
	a, err := NewAdapter(&fakeInvoker{}, testPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	res = callTool(t, a, ToolApprovalStatus, map[string]any{"approval_id": "a1"})
	if !res.IsError || !strings.Contains(resultText(t, res), "unproven") {
		t.Fatalf("unbound: %v %q, want unproven", res.IsError, resultText(t, res))
	}
}

// TestNoCompleteApprovalFromMCP is an AST fence: no production
// code in this package may reference CompleteApproval (verdicts
// arrive only through the ceremony-gated server path, which no
// MCP tool reaches). Fails with file:line on violation.
func TestNoCompleteApprovalFromMCP(t *testing.T) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(fi fs.FileInfo) bool {
		return strings.HasSuffix(fi.Name(), ".go") && !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range pkgs {
		for path, f := range pkg.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if sel.Sel.Name == "CompleteApproval" {
					t.Errorf("%s: MCP package references CompleteApproval (verdict path fenced)", fset.Position(sel.Pos()))
				}
				return true
			})
			_ = path
		}
	}
}
