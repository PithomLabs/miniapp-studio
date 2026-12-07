package mcp

import (
	"context"
	"strings"
	"testing"
)

type stubValidateService struct {
	runCalls     int
	detailsCalls int
	last         ValidateSubmission
	rec          ValidateReceipt
	det          ValidateDetails
	err          error
}

func (s *stubValidateService) ValidateRun(_ context.Context, tenant string, sub ValidateSubmission) (ValidateReceipt, error) {
	s.runCalls++
	s.last = sub
	if s.err != nil {
		return ValidateReceipt{}, s.err
	}
	if tenant == "" {
		panic("empty tenant reached the service")
	}
	return s.rec, nil
}

func (s *stubValidateService) ValidateDetails(_ context.Context, tenant, runID, check string) (ValidateDetails, error) {
	s.detailsCalls++
	if s.err != nil {
		return ValidateDetails{}, s.err
	}
	if tenant == "" || runID == "" {
		panic("empty tenant/run reached the service")
	}
	return s.det, nil
}

func validateArgs() map[string]any {
	return map[string]any{
		"project_id":      "p1",
		"idempotency_key": "123e4567-e89b-42d3-a456-426614174000",
		"snapshot_id":     "sha256:" + strings.Repeat("e", 64),
		"validator_set":   "full",
	}
}

func boundValidateAdapter(t *testing.T, p Principal, svc *stubValidateService) *Adapter {
	t.Helper()
	a, err := NewAdapter(&fakeInvoker{result: map[string]any{"ok": true}}, p, NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a.SetValidateService(svc)
	return a
}

func TestValidateRunWire(t *testing.T) {
	for _, princ := range []Principal{ownerPrincipal(), workerPrincipal()} {
		svc := &stubValidateService{rec: ValidateReceipt{RunID: "r1", State: "passed"}}
		res := callTool(t, boundValidateAdapter(t, princ, svc), ToolValidateRun, validateArgs())
		if res.IsError {
			t.Fatalf("%s: %s", princ.Class, resultText(t, res))
		}
		if svc.runCalls != 1 {
			t.Fatalf("%s: calls = %d", princ.Class, svc.runCalls)
		}
		if svc.last.ValidatorSet != "full" {
			t.Fatalf("%s: submission = %+v", princ.Class, svc.last)
		}
		if svc.last.AuthorityKind != princ.Class {
			t.Fatalf("%s: authority = %q", princ.Class, svc.last.AuthorityKind)
		}
	}
}

func TestValidateRunDenials(t *testing.T) {
	svc := &stubValidateService{}
	res := callTool(t, boundValidateAdapter(t, testPrincipal(), svc), ToolValidateRun, validateArgs())
	if !res.IsError || !strings.Contains(resultText(t, res), "denied") {
		t.Fatalf("tenant-read: %v %q, want denied", res.IsError, resultText(t, res))
	}
	if svc.runCalls != 0 {
		t.Fatal("denied call reached the service")
	}
	badSet := validateArgs()
	badSet["validator_set"] = "turbo"
	svc2 := &stubValidateService{}
	res = callTool(t, boundValidateAdapter(t, ownerPrincipal(), svc2), ToolValidateRun, badSet)
	if !res.IsError {
		t.Fatal("bad validator_set accepted")
	}
	if svc2.runCalls != 0 {
		t.Fatal("bad shape reached the service")
	}
	a, err := NewAdapter(&fakeInvoker{}, ownerPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	res = callTool(t, a, ToolValidateRun, validateArgs())
	if !res.IsError || !strings.Contains(resultText(t, res), "unproven") {
		t.Fatalf("unbound: %v %q, want unproven", res.IsError, resultText(t, res))
	}
}

func TestValidateDetailsWire(t *testing.T) {
	for _, princ := range []Principal{testPrincipal(), ownerPrincipal(), workerPrincipal()} {
		svc := &stubValidateService{det: ValidateDetails{RunID: "r1", State: "passed"}}
		res := callTool(t, boundValidateAdapter(t, princ, svc), ToolValidateDetails, map[string]any{"run_id": "r1", "check": "go-test"})
		if res.IsError {
			t.Fatalf("%s: %s", princ.Class, resultText(t, res))
		}
		if svc.detailsCalls != 1 {
			t.Fatalf("%s: calls = %d", princ.Class, svc.detailsCalls)
		}
	}
	svc := &stubValidateService{}
	res := callTool(t, boundValidateAdapter(t, testPrincipal(), svc), ToolValidateDetails, map[string]any{})
	if !res.IsError {
		t.Fatal("empty run_id accepted")
	}
	a, err := NewAdapter(&fakeInvoker{}, testPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	res = callTool(t, a, ToolValidateDetails, map[string]any{"run_id": "r1"})
	if !res.IsError || !strings.Contains(resultText(t, res), "unproven") {
		t.Fatalf("unbound: %v %q, want unproven", res.IsError, resultText(t, res))
	}
}
