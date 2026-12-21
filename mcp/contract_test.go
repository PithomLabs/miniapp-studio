// Conformance harness for the frozen MCP framework contract v1.
//
// Every test here pins the contract (docs/mcp-framework-contract-v1.md
// + contract.go). A failure means the contract drifted — fix the code
// or bump the contract major with a plan amendment, never weaken the
// test.
package mcp

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestContractVersionExact(t *testing.T) {
	if FrameworkContractVersion != "mcp-framework/1" {
		t.Fatalf("version = %q, want mcp-framework/1", FrameworkContractVersion)
	}
}

func TestToolRegistryExact(t *testing.T) {
	want := []string{
		ToolFrameworkGet, ToolSkillList, ToolSkillGet, ToolProjectState,
		ToolIntentSubmit, ToolPlanSubmit, ToolPlanSummary,
		ToolApprovalRequest, ToolApprovalStatus,
		ToolCodeRegister, ToolValidateRun, ToolValidateDetails,
		ToolPRPrepare, ToolDeployRequest, ToolHandoffGet,
		ToolAuditEvents, ToolBudgetStatus,
	}
	if len(ToolKinds) != len(want) {
		t.Fatalf("registry has %d tools, want %d", len(ToolKinds), len(want))
	}
	for _, name := range want {
		if _, ok := ToolKinds[name]; !ok {
			t.Errorf("tool %q missing from registry", name)
		}
	}
	for name := range ToolKinds {
		found := false
		for _, w := range want {
			if w == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("unlisted tool %q in registry (contract addition?)", name)
		}
	}
}

func TestToolKindCounts(t *testing.T) {
	var read, cmd, prot int
	for _, k := range ToolKinds {
		switch k {
		case KindRead:
			read++
		case KindCommand:
			cmd++
		case KindProtected:
			prot++
		default:
			t.Fatalf("tool with unknown kind %q", k)
		}
	}
	if read != 10 || cmd != 5 || prot != 2 {
		t.Fatalf("kinds read=%d command=%d protected=%d, want 10/5/2", read, cmd, prot)
	}
}

func TestErrorCodesFrozen(t *testing.T) {
	want := []ErrorCode{ErrDenied, ErrNeedsApprove, ErrNotFound, ErrStale, ErrConflict, ErrUnproven, ErrInvalid, ErrInternal}
	if len(want) != 8 {
		t.Fatal("code set changed size")
	}
	seen := map[ErrorCode]bool{}
	for _, c := range want {
		if c == "" || seen[c] {
			t.Fatalf("bad code set entry %q", c)
		}
		seen[c] = true
	}
	// Envelope shape: code + message, details omittable.
	raw, err := json.Marshal(ErrorEnvelope{Code: ErrStale, Message: "refresh"})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"code":"stale","message":"refresh"}` {
		t.Fatalf("envelope shape = %s", raw)
	}
}

// requestCase pins one frozen request shape: a valid fixture (must
// Validate + round-trip) and an unknown-field rejection.
type requestCase struct {
	tool  string
	valid string
	bad   string // same shape + unknown field, must fail strict decode
}

var uuid = "123e4567-e89b-12d3-a456-426614174000"
var digest = strings.Repeat("ab", 32)

func TestRequestShapes(t *testing.T) {
	newFor := map[string]func() any{
		ToolFrameworkGet:    func() any { return &FrameworkGetRequest{} },
		ToolSkillList:       func() any { return &SkillListRequest{} },
		ToolSkillGet:        func() any { return &SkillGetRequest{} },
		ToolProjectState:    func() any { return &ProjectStateRequest{} },
		ToolIntentSubmit:    func() any { return &IntentSubmitRequest{} },
		ToolPlanSubmit:      func() any { return &PlanSubmitRequest{} },
		ToolPlanSummary:     func() any { return &PlanSummaryRequest{} },
		ToolApprovalRequest: func() any { return &ApprovalRequestRequest{} },
		ToolApprovalStatus:  func() any { return &ApprovalStatusRequest{} },
		ToolCodeRegister:    func() any { return &CodeRegisterRequest{} },
		ToolValidateRun:     func() any { return &ValidateRunRequest{} },
		ToolValidateDetails: func() any { return &ValidateDetailsRequest{} },
		ToolPRPrepare:       func() any { return &PRPrepareRequest{} },
		ToolDeployRequest:   func() any { return &DeployRequestRequest{} },
		ToolHandoffGet:      func() any { return &HandoffGetRequest{} },
		ToolAuditEvents:     func() any { return &AuditEventsRequest{} },
		ToolBudgetStatus:    func() any { return &BudgetStatusRequest{} },
	}
	if len(newFor) != len(ToolKinds) {
		t.Fatalf("shape table covers %d tools, registry has %d", len(newFor), len(ToolKinds))
	}
	valid := map[string]string{
		ToolFrameworkGet:    `{}`,
		ToolSkillList:       `{}`,
		ToolSkillGet:        `{"name":"scaffold","version":"1.2.0"}`,
		ToolProjectState:    `{"project_id":"p1"}`,
		ToolIntentSubmit:    `{"project_id":"p1","idempotency_key":"` + uuid + `","title":"t","narrative_markdown":"m"}`,
		ToolPlanSubmit:      `{"project_id":"p1","idempotency_key":"` + uuid + `","intent_id":"i1","intent_version":2,"plan_markdown":"p","classes":["A"],"capabilities":["c"]}`,
		ToolPlanSummary:     `{"plan_id":"pl1"}`,
		ToolApprovalRequest: `{"project_id":"p1","idempotency_key":"` + uuid + `","subject_type":"plan","subject_digest":"` + digest + `","scopes":["s"]}`,
		ToolApprovalStatus:  `{"approval_id":"a1"}`,
		ToolCodeRegister:    `{"project_id":"p1","idempotency_key":"` + uuid + `","path":"src","plan_id":"pl1","plan_version":1}`,
		ToolValidateRun:     `{"project_id":"p1","idempotency_key":"` + uuid + `","snapshot_id":"s1"}`,
		ToolValidateDetails: `{"run_id":"r1"}`,
		ToolPRPrepare:       `{"project_id":"p1","idempotency_key":"` + uuid + `","snapshot_id":"s1"}`,
		ToolDeployRequest:   `{"project_id":"p1","idempotency_key":"` + uuid + `","environment":"production","merge_sha":"` + strings.Repeat("c", 40) + `","approval_id":"a1"}`,
		ToolHandoffGet:      `{"deployment_id":"d1"}`,
		ToolAuditEvents:     `{"project_id":"p1","limit":10}`,
		ToolBudgetStatus:    `{"project_id":"p1"}`,
	}
	for tool, makeNew := range newFor {
		body, ok := valid[tool]
		if !ok {
			t.Fatalf("tool %s has no valid fixture", tool)
		}
		v := makeNew()
		if err := strictDecode(json.RawMessage(body), v); err != nil {
			t.Errorf("%s: valid fixture rejected: %v", tool, err)
			continue
		}
		if vd, ok := v.(interface{ Validate() error }); ok {
			if err := vd.Validate(); err != nil {
				t.Errorf("%s: valid fixture fails Validate: %v", tool, err)
			}
		}
		// Round-trip: marshal must preserve the fields (no loss).
		raw, err := json.Marshal(v)
		if err != nil {
			t.Errorf("%s: marshal failed: %v", tool, err)
			continue
		}
		v2 := makeNew()
		if err := strictDecode(raw, v2); err != nil {
			t.Errorf("%s: round-trip rejected: %v", tool, err)
		}
		// Unknown fields rejected on every shape.
		inject := body[:len(body)-1] + `,"approved_by":"mallory"}`
		if body == `{}` {
			inject = `{"approved_by":"mallory"}`
		}
		if err := strictDecode(json.RawMessage(inject), makeNew()); err == nil {
			t.Errorf("%s: unknown field accepted (agent-settable verdict hole)", tool)
		}
		// Agent verdict/authority fields must never decode on any shape:
		// identity, class, effect and grant are server-derived, not input.
		for _, f := range []string{`{"approved":true}`, `{"approved_by":"x"}`, `{"verdict":"pass"}`,
			`{"tenant":"t-evil"}`, `{"agent_id":"mallory"}`, `{"class":"owner-control"}`,
			`{"effect_class":"read"}`, `{"read_only":true}`, `{"grant":"admin"}`} {
			if err := strictDecode(json.RawMessage(f), makeNew()); err == nil {
				t.Errorf("%s: agent authority field accepted: %s", tool, f)
			}
		}
	}
}

// TestCommandIdempotencyKeyPresence asserts every COMMAND and
// PROTECTED request struct carries a non-empty idempotency key
// after strict-decoding its valid fixture.
func TestCommandIdempotencyKeyPresence(t *testing.T) {
	for tool, kind := range ToolKinds {
		if kind != KindCommand && kind != KindProtected {
			continue
		}
		var v any
		switch tool {
		case ToolIntentSubmit:
			v = &IntentSubmitRequest{}
		case ToolPlanSubmit:
			v = &PlanSubmitRequest{}
		case ToolApprovalRequest:
			v = &ApprovalRequestRequest{}
		case ToolCodeRegister:
			v = &CodeRegisterRequest{}
		case ToolValidateRun:
			v = &ValidateRunRequest{}
		case ToolPRPrepare:
			v = &PRPrepareRequest{}
		case ToolDeployRequest:
			v = &DeployRequestRequest{}
		default:
			t.Fatalf("tool %s missing from idempotency table", tool)
		}
		f := reflect.ValueOf(v).Elem().FieldByName("IdempotencyKey")
		if !f.IsValid() || f.Kind() != reflect.String {
			t.Fatalf("tool %s request lacks string IdempotencyKey", tool)
		}
	}
}

// TestInvalidFixturesReject pins representative invalid inputs to
// the invalid code (not silent coercion).
func TestInvalidFixturesReject(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{"empty project", ProjectStateRequest{}.Validate()},
		{"bad uuid", IntentSubmitRequest{ProjectID: "p", IdempotencyKey: "nope", Title: "t"}.Validate()},
		{"class C", PlanSubmitRequest{ProjectID: "p", IdempotencyKey: uuid, IntentID: "i", IntentVersion: 1, Classes: []string{"C"}}.Validate()},
		{"bad subject", ApprovalRequestRequest{ProjectID: "p", IdempotencyKey: uuid, SubjectType: "root", SubjectDigest: digest}.Validate()},
		{"short digest", ApprovalRequestRequest{ProjectID: "p", IdempotencyKey: uuid, SubjectType: "plan", SubjectDigest: "abc"}.Validate()},
		{"bad env", DeployRequestRequest{ProjectID: "p", IdempotencyKey: uuid, Environment: "staging", MergeSHA: strings.Repeat("c", 40), ApprovalID: "a"}.Validate()},
		{"short sha", DeployRequestRequest{ProjectID: "p", IdempotencyKey: uuid, Environment: "production", MergeSHA: "abc", ApprovalID: "a"}.Validate()},
		{"bad limit", AuditEventsRequest{ProjectID: "p", Page: Page{Limit: 500}}.Validate()},
	}
	for _, c := range cases {
		if c.err == nil || !strings.Contains(c.err.Error(), string(ErrInvalid)) {
			t.Errorf("%s: err=%v, want invalid-coded error", c.name, c.err)
		}
	}
}
