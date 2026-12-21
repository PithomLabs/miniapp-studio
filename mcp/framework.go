// Framework MCP tools (v2.2 skeleton): framework_get, skill_list,
// skill_get, project_state. Read-only; zero durable writes (pinned
// by tests). Handlers delegate to services (skills catalog,
// ProjectReader) — no SQL in this package (ADR-0002).
package mcp

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ProjectStateData is the assembled §8.3 state response shape
// (service-owned assembly; this package only transports it).
// Approvals carries open (pending) requests so a resumed
// session finds its ceremony; Validations/PR/Deployment stay
// empty until V2P2-05/V2P3 exist to fill them.
type ProjectStateData struct {
	ProjectID   string         `json:"project_id"`
	Workspace   string         `json:"workspace"`
	Profile     string         `json:"profile"`
	Framework   map[string]any `json:"framework,omitempty"`
	GrantedCaps []any          `json:"granted_caps"`
	Intent      map[string]any `json:"intent,omitempty"`
	Plan        map[string]any `json:"plan,omitempty"`
	Budget      map[string]any `json:"budget,omitempty"`
	Approvals   []any          `json:"approvals"`
	Validations []any          `json:"validations"`
	PR          map[string]any `json:"pr,omitempty"`
	Deployment  map[string]any `json:"deployment,omitempty"`
	Blockers    []string       `json:"blockers"`
	AllowedNext []string       `json:"allowed_next"`
}

// ProjectReader serves project state reads. Implemented in server/
// (pool access + tenant scoping); injected via SetProjectReader.
// Single read method by construction — there is no write path to
// misuse, asserted by the zero-write negatives.
type ProjectReader interface {
	ProjectState(ctx context.Context, tenant, projectID string) (ProjectStateData, error)
}

// SetProjectReader binds the SOS read service. Nil means project
// reads fail closed with unproven (misconfiguration, never silent).
func (a *Adapter) SetProjectReader(r ProjectReader) { a.projects = r }

// IntentSubmission is one framework intent submission (service
// input). Agent/AuthorityKind/AuthorityID attribute the audit
// row; the handler derives them from the principal, never
// client input.
type IntentSubmission struct {
	ProjectID     string
	Agent         string
	AuthorityKind string
	AuthorityID   string
	IdemKey       string
	Title         string
	Narrative     string
	BusinessCtx   map[string]any
}

// IntentReceipt is the stored outcome.
type IntentReceipt struct {
	ID        string
	Version   int64
	Digest    string
	State     string
	Duplicate bool
}

// IntentService persists intents. Implemented in server/
// (pool access + tenant scoping); injected via
// SetIntentService. Reads keep their own narrower
// ProjectReader — commands never ride the read binding.
type IntentService interface {
	SubmitIntent(ctx context.Context, tenant string, sub IntentSubmission) (IntentReceipt, error)
}

// SetIntentService binds the SOS intent service. Nil means
// intent.submit fails closed (misconfiguration, never
// silent, never an unbound write).
func (a *Adapter) SetIntentService(s IntentService) { a.intents = s }

// PlanSubmission is one framework plan submission. Attribution
// is principal-derived, like intents.
type PlanSubmission struct {
	ProjectID     string
	Agent         string
	AuthorityKind string
	AuthorityID   string
	IdemKey       string
	IntentID      string
	IntentVersion int64
	Markdown      string
	Classes       []string
	Capabilities  []string
	BudgetAsk     *int64
}

// PlanReceipt is the stored plan outcome.
type PlanReceipt struct {
	ID        string
	Version   int64
	Digest    string
	State     string
	Summary   string
	Duplicate bool
}

// PlanService persists plans and serves cached summaries.
// Implemented in server/; injected via SetPlanService.
type PlanService interface {
	SubmitPlan(ctx context.Context, tenant string, sub PlanSubmission) (PlanReceipt, error)
	PlanSummary(ctx context.Context, tenant, planID string, version int64) (string, error)
}

// SetPlanService binds the SOS plan service. Nil fails
// closed on both submit and summary.
func (a *Adapter) SetPlanService(s PlanService) { a.plans = s }

// ApprovalSubmission is one framework approval request. The
// caller nominates a subject DIGEST, never a row id: Studio
// resolves the digest against stored facts and refuses
// unknown digests (substitution defense). Scopes describe
// the ask and are pinned on the request.
type ApprovalSubmission struct {
	ProjectID     string
	Agent         string
	AuthorityKind string
	AuthorityID   string
	IdemKey       string
	SubjectType   string
	SubjectDigest string
	Scopes        []string
}

// ApprovalReceipt is the opened (or converged) request.
type ApprovalReceipt struct {
	ID        string
	State     string
	ExpiresAt string
	URL       string
	Scopes    []string
	Duplicate bool
}

// ApprovalStatus is one request's human verdict. Agents read
// it; no path lets them set it.
type ApprovalStatus struct {
	ID       string
	State    string
	Approver string
	Digest   string
}

// ApprovalService opens requests and reports verdicts.
// Decisions arrive only through the ceremony-gated
// server.CompleteApproval, which no MCP path reaches.
type ApprovalService interface {
	RequestApproval(ctx context.Context, tenant string, sub ApprovalSubmission) (ApprovalReceipt, error)
	ApprovalStatus(ctx context.Context, tenant, requestID string) (ApprovalStatus, error)
}

// SetApprovalService binds the SOS approval service. Nil
// fails closed on both tools.
func (a *Adapter) SetApprovalService(s ApprovalService) { a.approvals = s }

// BudgetStatusData is the envelope vs spend response. Measured
// rows are Studio-metered; Estimate is explicitly unmeasured.
type BudgetStatusData struct {
	Envelope bool           `json:"envelope"`
	Measured []any          `json:"measured"`
	Estimate map[string]any `json:"estimate"`
}

// BudgetService reads budget state. Implemented in server/;
// injected via SetBudgetService.
type BudgetService interface {
	BudgetStatus(ctx context.Context, tenant, projectID string) (BudgetStatusData, error)
}

// BudgetDimension is one agent execution-envelope dimension charged at the
// MCP boundary (PH3-07). The names map to the orch envelope dimensions in the
// server binding; mcp owns no budget state.
type BudgetDimension string

const (
	BudgetTurn     BudgetDimension = "turn"
	BudgetToolCall BudgetDimension = "tool_call"
	BudgetPeerCall BudgetDimension = "peer_call"
	BudgetFanout   BudgetDimension = "fanout"
)

// BudgetGate enforces the agent execution envelope before a tool dispatches.
// Consume MUST be atomic and tenant-scoped; a missing or exhausted envelope
// returns a non-nil error and the tool must not execute. It never grants.
type BudgetGate interface {
	Consume(ctx context.Context, tenant string, dims ...BudgetDimension) error
}

// SetBudgetGate binds the agent execution-envelope gate. Nil means no gate
// is bound: the §4.7 class matrix still decides the call, but nothing is
// charged. The production MCP serve always binds one; tests that are not
// about budgets may leave it nil.
func (a *Adapter) SetBudgetGate(g BudgetGate) { a.budgetGate = g }

// budgetDimsFor maps one dispatched tool of the given kind to the
// dimensions it charges. Every agent tool call costs one turn and one tool
// call; command and protected tools additionally cross the peer boundary.
// Fan-out is enforced where fan-out actually happens (batch/flow
// execution), not here.
func budgetDimsFor(kind ToolKind) []BudgetDimension {
	dims := []BudgetDimension{BudgetTurn, BudgetToolCall}
	if kind != KindRead {
		dims = append(dims, BudgetPeerCall)
	}
	return dims
}

// chargeAgentBudget is the ONE adapter-side enforcement point for the agent
// execution envelope (PH3-07): every registered tool passes through it
// exactly once, before its handler. Agent-worker calls are charged; other
// classes are outside this budget policy; budget_status stays read-only.
// A nil gate means the composition bound none (the class matrix still
// applies); the production MCP serve always binds one.
func (a *Adapter) chargeAgentBudget(ctx context.Context, name string, kind ToolKind) *mcp.CallToolResult {
	if a.princ.Class != ClassAgentWorker || name == ToolBudgetStatus {
		return nil
	}
	if a.budgetGate == nil {
		return nil
	}
	if err := a.budgetGate.Consume(ctx, a.princ.Tenant, budgetDimsFor(kind)...); err != nil {
		a.auditDeny(name, "budget")
		return frameworkError(ErrDenied, "budget refused")
	}
	return nil
}

// SetBudgetService binds the SOS budget service. Nil fails closed.
func (a *Adapter) SetBudgetService(s BudgetService) { a.budget = s }

// CodeSubmission is one framework source registration.
type CodeSubmission struct {
	ProjectID     string
	Agent         string
	AuthorityKind string
	AuthorityID   string
	IdemKey       string
	Path          string
	PlanID        string
	PlanVersion   int64
}

// CodeReceipt is the stored snapshot outcome.
type CodeReceipt struct {
	SnapshotID string
	Digest     string
	Manifest   string
	FileCount  int
	Duplicate  bool
}

// CodeService snapshots workspace source. Implemented in
// server/; injected via SetCodeService.
type CodeService interface {
	RegisterCode(ctx context.Context, tenant string, sub CodeSubmission) (CodeReceipt, error)
}

// SetCodeService binds the SOS code service. Nil fails closed.
func (a *Adapter) SetCodeService(s CodeService) { a.code = s }

// ValidateSubmission is one framework validation run request.
type ValidateSubmission struct {
	ProjectID     string
	Agent         string
	AuthorityKind string
	AuthorityID   string
	IdemKey       string
	SnapshotID    string
	ValidatorSet  string
}

// CheckVerdict is one check outcome (no evidence bytes).
type CheckVerdict struct {
	Name    string
	Version string
	Verdict string
}

// ValidateReceipt is the run outcome (checks included when finished).
type ValidateReceipt struct {
	RunID  string
	State  string
	Checks []CheckVerdict
	Joined bool
}

// CheckEvidence is one check with machine evidence.
type CheckEvidence struct {
	Name     string
	Version  string
	Verdict  string
	Evidence string
}

// ValidateDetails is the evidence response.
type ValidateDetails struct {
	RunID  string
	State  string
	Checks []CheckEvidence
}

// ValidateService runs validations and reads evidence.
// Implemented in server/; injected via SetValidateService.
type ValidateService interface {
	ValidateRun(ctx context.Context, tenant string, sub ValidateSubmission) (ValidateReceipt, error)
	ValidateDetails(ctx context.Context, tenant, runID, check string) (ValidateDetails, error)
}

// SetValidateService binds the SOS validate service. Nil fails closed.
func (a *Adapter) SetValidateService(s ValidateService) { a.validate = s }

// ServiceError carries a typed service failure across the
// adapter boundary: services SHOULD return it for
// denied/conflict/stale/not-found outcomes so callers get
// actionable contract codes. Msg is agent-visible and MUST
// be agent-safe (no DSNs, tokens, paths, or internals);
// anything else maps to internal via mapServiceError.
type ServiceError struct {
	Code ErrorCode
	Msg  string
}

func (e *ServiceError) Error() string { return string(e.Code) + ": " + e.Msg }

// mapServiceError renders a service failure: typed codes
// pass through with the service's agent-safe message,
// untyped failures become internal (fail closed, never
// leak internals).
func mapServiceError(op string, err error) *mcp.CallToolResult {
	var se *ServiceError
	if errors.As(err, &se) {
		switch se.Code {
		case ErrDenied, ErrConflict, ErrStale, ErrNotFound, ErrInvalid:
			return frameworkError(se.Code, se.Msg)
		}
	}
	return frameworkError(ErrInternal, op+" failed")
}

// PrSubmission carries a validated pr_prepare call.
type PrSubmission struct {
	ProjectID  string
	IdemKey    string
	SnapshotID string
}

// PrReceipt is the prepared-PR reference.
type PrReceipt struct {
	Number  int    `json:"number"`
	URL     string `json:"url"`
	HeadSHA string `json:"head_sha"`
}

// PrService prepares evidence-bound PRs. Implemented by the
// V2P3-02 operator; injected via SetPrService. Typed
// failures SHOULD use ServiceError (denied/conflict/stale).
type PrService interface {
	PreparePR(ctx context.Context, tenant string, sub PrSubmission) (PrReceipt, error)
}

func (a *Adapter) SetPrService(s PrService) { a.pr = s }

// DeploySubmission carries a validated deploy_request call.
type DeploySubmission struct {
	ProjectID   string
	IdemKey     string
	Environment string
	MergeSHA    string
	ApprovalID  string
}

// DeployReceipt is the recorded deployment reference.
type DeployReceipt struct {
	DeploymentID string `json:"deployment_id"`
	State        string `json:"state"`
}

// DeployService records production deploys. Implemented by
// the V2P3-05 operator; injected via SetDeployService.
// Typed failures SHOULD use ServiceError.
type DeployService interface {
	RequestDeploy(ctx context.Context, tenant string, sub DeploySubmission) (DeployReceipt, error)
}

func (a *Adapter) SetDeployService(s DeployService) { a.deploy = s }

// HandoffPacket is the deployment packet (V2P3-06): bound
// identities plus rollback target. Populated by the deploy
// operator; read-only here.
type HandoffPacket struct {
	DeploymentID string `json:"deployment_id"`
	State        string `json:"state"`
	Snapshot     string `json:"snapshot"`
	MergeSHA     string `json:"merge_sha"`
	Rollback     string `json:"rollback"`
}

// HandoffService serves deployment packets. Implemented by
// the V2P3-06 operator; injected via SetHandoffService.
type HandoffService interface {
	GetHandoff(ctx context.Context, tenant, deploymentID string) (HandoffPacket, error)
}

func (a *Adapter) SetHandoffService(s HandoffService) { a.handoff = s }

// AuditEvent is one authoritative event row (agent-safe
// projection: values that reach agents must already be
// value-free — the M10 evidence rule holds here too).
type AuditEvent struct {
	Seq     int64  `json:"seq"`
	At      string `json:"at"`
	Tool    string `json:"tool"`
	Action  string `json:"action"`
	Outcome string `json:"outcome"`
	Detail  string `json:"detail"`
}

// AuditEvents is one page of authoritative events.
type AuditEvents struct {
	Events     []AuditEvent `json:"events"`
	NextCursor string       `json:"next_cursor,omitempty"`
}

// AuditService pages authoritative events. Implemented in
// server/ over app.audit_events; injected via
// SetAuditService.
type AuditService interface {
	AuditEvents(ctx context.Context, tenant, projectID string, limit int, cursor string) (AuditEvents, error)
}

func (a *Adapter) SetAuditService(s AuditService) { a.events = s }

// frameworkError renders a typed contract failure envelope.
func frameworkError(code ErrorCode, msg string) *mcp.CallToolResult {
	raw, _ := json.Marshal(ErrorEnvelope{Code: code, Message: msg})
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: string(raw)}},
	}
}

var frameworkTools = []struct {
	name        string
	description string
	schema      map[string]any
}{
	{ToolFrameworkGet, "Versioned Studio framework facts (read-only).",
		map[string]any{"type": "object", "properties": map[string]any{}}},
	{ToolSkillList, "List activated skill metadata (read-only).",
		map[string]any{"type": "object", "properties": map[string]any{}}},
	{ToolSkillGet, "Read one activated skill with content (read-only).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"name":    map[string]any{"type": "string", "maxLength": 128},
				"version": map[string]any{"type": "string", "maxLength": 32},
			},
			"required": []string{"name"}}},
	{ToolProjectState, "Read durable project state snapshot (read-only).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"project_id": map[string]any{"type": "string"},
			},
			"required": []string{"project_id"}}},
	{ToolPlanSummary, "Read the cached Studio-rendered plan summary (read-only).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"plan_id": map[string]any{"type": "string"},
				"version": map[string]any{"type": "integer"},
			},
			"required": []string{"plan_id"}}},
	{ToolBudgetStatus, "Read budget envelope, Studio-measured spend, and the marked agent-spend estimate (read-only).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"project_id": map[string]any{"type": "string"},
			},
			"required": []string{"project_id"}}},
	{ToolValidateDetails, "Read machine evidence for a validation run (read-only).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"run_id": map[string]any{"type": "string"},
				"check":  map[string]any{"type": "string"},
			},
			"required": []string{"run_id"}}},
	{ToolApprovalStatus, "Read one approval request's human verdict (read-only; never agent-settable).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"approval_id": map[string]any{"type": "string"},
			},
			"required": []string{"approval_id"}}},
	{ToolHandoffGet, "Read one deployment packet (read-only).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"deployment_id": map[string]any{"type": "string"},
			},
			"required": []string{"deployment_id"}}},
	{ToolAuditEvents, "Page authoritative audit events, newest first (read-only).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"project_id": map[string]any{"type": "string"},
				"limit":      map[string]any{"type": "integer"},
				"cursor":     map[string]any{"type": "string"},
			},
			"required": []string{"project_id"}}},
}

// frameworkCommands are the mutating framework tools, kept in
// their own table so reads and commands can never be confused
// at registration (reads carry "(framework read-only)", these
// carry "(framework command)").
var frameworkCommands = []struct {
	name        string
	description string
	schema      map[string]any
}{
	{ToolIntentSubmit, "Freeze a new intent version 1 (idempotent command).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"project_id":         map[string]any{"type": "string"},
				"idempotency_key":    map[string]any{"type": "string"},
				"title":              map[string]any{"type": "string", "maxLength": 200},
				"narrative_markdown": map[string]any{"type": "string", "maxLength": 32768},
				"business_context":   map[string]any{"type": "object"},
			},
			"required": []string{"project_id", "idempotency_key", "title"}}},
	{ToolPlanSubmit, "Freeze a new plan version against an approved intent (idempotent command).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"project_id":      map[string]any{"type": "string"},
				"idempotency_key": map[string]any{"type": "string"},
				"intent_id":       map[string]any{"type": "string"},
				"intent_version":  map[string]any{"type": "integer"},
				"plan_markdown":   map[string]any{"type": "string", "maxLength": 65536},
				"classes":         map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"capabilities":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"budget_ask":      map[string]any{"type": "integer"},
			},
			"required": []string{"project_id", "idempotency_key", "intent_id", "intent_version"}}},
	{ToolValidateRun, "Execute validators against a registered snapshot, joining an active run (idempotent command).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"project_id":      map[string]any{"type": "string"},
				"idempotency_key": map[string]any{"type": "string"},
				"snapshot_id":     map[string]any{"type": "string"},
				"validator_set":   map[string]any{"type": "string"},
			},
			"required": []string{"project_id", "idempotency_key", "snapshot_id"}}},
	{ToolPRPrepare, "Prepare an evidence-bound PR from a validated snapshot (owner-control only, idempotent command).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"project_id":      map[string]any{"type": "string"},
				"idempotency_key": map[string]any{"type": "string"},
				"snapshot_id":     map[string]any{"type": "string"},
			},
			"required": []string{"project_id", "idempotency_key", "snapshot_id"}}},
	{ToolDeployRequest, "Record a production deploy of a merge SHA (owner-control only, idempotent command).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"project_id":      map[string]any{"type": "string"},
				"idempotency_key": map[string]any{"type": "string"},
				"environment":     map[string]any{"type": "string"},
				"merge_sha":       map[string]any{"type": "string"},
				"approval_id":     map[string]any{"type": "string"},
			},
			"required": []string{"project_id", "idempotency_key", "environment", "merge_sha", "approval_id"}}},
	{ToolCodeRegister, "Snapshot workspace source against an approved plan version (idempotent command).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"project_id":      map[string]any{"type": "string"},
				"idempotency_key": map[string]any{"type": "string"},
				"path":            map[string]any{"type": "string"},
				"plan_id":         map[string]any{"type": "string"},
				"plan_version":    map[string]any{"type": "integer"},
			},
			"required": []string{"project_id", "idempotency_key", "path", "plan_id", "plan_version"}}},
	{ToolApprovalRequest, "Open a human approval ceremony for a Studio-known subject digest (idempotent command).",
		map[string]any{"type": "object",
			"properties": map[string]any{
				"project_id":      map[string]any{"type": "string"},
				"idempotency_key": map[string]any{"type": "string"},
				"subject_type":    map[string]any{"type": "string"},
				"subject_digest":  map[string]any{"type": "string"},
				"scopes":          map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			},
			"required": []string{"project_id", "idempotency_key", "subject_type", "subject_digest"}}},
}

func (a *Adapter) callFramework(ctx context.Context, name string, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Skeleton reads serve every validated principal class; tenant
	// binding comes from the principal, never client input.
	// KindProtected tools (contract ToolKinds) are owner-control
	// only, enforced centrally here so no future protected tool
	// can forget its gate. Unknown names have no kind and fall
	// through to the default below (behavior unchanged).
	if ToolKinds[name] == KindProtected && a.princ.Class != ClassOwnerControl {
		a.auditDeny(name, "class")
		return frameworkError(ErrDenied, "denied"), nil
	}
	// Agent execution envelope (PH3-07) is charged by the registration
	// wrapper in Server() before any handler runs, exactly once per call.
	_ = a.princ
	switch name {
	case ToolFrameworkGet:
		return a.frameworkGet(ctx, req)
	case ToolSkillList:
		return a.skillList(ctx, req)
	case ToolSkillGet:
		return a.skillGet(ctx, req)
	case ToolProjectState:
		return a.projectState(ctx, req)
	case ToolIntentSubmit:
		return a.intentSubmit(ctx, req)
	case ToolPlanSubmit:
		return a.planSubmit(ctx, req)
	case ToolPlanSummary:
		return a.planSummary(ctx, req)
	case ToolApprovalRequest:
		return a.approvalRequest(ctx, req)
	case ToolApprovalStatus:
		return a.approvalStatus(ctx, req)
	case ToolBudgetStatus:
		return a.budgetStatus(ctx, req)
	case ToolCodeRegister:
		return a.codeRegister(ctx, req)
	case ToolValidateRun:
		return a.validateRun(ctx, req)
	case ToolValidateDetails:
		return a.validateDetails(ctx, req)
	case ToolPRPrepare:
		return a.prPrepare(ctx, req)
	case ToolDeployRequest:
		return a.deployRequest(ctx, req)
	case ToolHandoffGet:
		return a.handoffGet(ctx, req)
	case ToolAuditEvents:
		return a.auditEvents(ctx, req)
	default:
		return frameworkError(ErrInvalid, "unknown framework tool"), nil
	}
}

// planSubmit freezes one plan version: owner-control and
// agent-worker only (same rationale as intents). The service
// enforces intent-approval currency, class support,
// capability-envelope coverage, and version supersession.
func (a *Adapter) planSubmit(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if a.princ.Class != ClassOwnerControl && a.princ.Class != ClassAgentWorker {
		a.auditDeny(ToolPlanSubmit, "class")
		return frameworkError(ErrDenied, "denied"), nil
	}
	var in PlanSubmitRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if a.plans == nil {
		return frameworkError(ErrUnproven, "plan service unbound"), nil
	}
	agent, authorityID := a.princ.Label, a.princ.Label
	if a.princ.Class == ClassAgentWorker {
		agent, authorityID = a.princ.AgentID, a.princ.AgentID
	}
	rec, err := a.plans.SubmitPlan(ctx, a.princ.Tenant, PlanSubmission{
		ProjectID: in.ProjectID, Agent: agent,
		AuthorityKind: a.princ.Class, AuthorityID: authorityID,
		IdemKey: in.IdempotencyKey, IntentID: in.IntentID,
		IntentVersion: int64(in.IntentVersion), Markdown: in.PlanMarkdown,
		Classes: in.Classes, Capabilities: in.Capabilities, BudgetAsk: in.BudgetAsk,
	})
	if err != nil {
		return frameworkError(ErrInternal, "plan submit failed"), nil
	}
	return toolJSON(map[string]any{
		"plan_id": rec.ID, "version": rec.Version,
		"digest": rec.Digest, "state": rec.State,
		"summary": rec.Summary, "duplicate": rec.Duplicate,
	})
}

// planSummary serves the cached Studio rendering to every
// validated principal class (read-only; tenant binding from
// the principal).
func (a *Adapter) planSummary(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var in PlanSummaryRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if a.plans == nil {
		return frameworkError(ErrUnproven, "plan service unbound"), nil
	}
	summary, err := a.plans.PlanSummary(ctx, a.princ.Tenant, in.PlanID, int64(in.Version))
	if err != nil {
		return frameworkError(ErrInvalid, "unknown plan"), nil
	}
	return toolJSON(map[string]any{"plan_id": in.PlanID, "summary": summary})
}

// intentSubmit is the first framework COMMAND: owner-control
// and agent-worker principals may freeze intents (the user's
// agent drives submission); tenant-read and anything else is
// denied and audited. Tenant and attribution come from the
// principal, never client input.
func (a *Adapter) intentSubmit(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if a.princ.Class != ClassOwnerControl && a.princ.Class != ClassAgentWorker {
		a.auditDeny(ToolIntentSubmit, "class")
		return frameworkError(ErrDenied, "denied"), nil
	}
	var in IntentSubmitRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if a.intents == nil {
		return frameworkError(ErrUnproven, "intent service unbound"), nil
	}
	agent, authorityID := a.princ.Label, a.princ.Label
	if a.princ.Class == ClassAgentWorker {
		agent, authorityID = a.princ.AgentID, a.princ.AgentID
	}
	rec, err := a.intents.SubmitIntent(ctx, a.princ.Tenant, IntentSubmission{
		ProjectID: in.ProjectID, Agent: agent,
		AuthorityKind: a.princ.Class, AuthorityID: authorityID,
		IdemKey: in.IdempotencyKey, Title: in.Title,
		Narrative: in.NarrativeMarkdown, BusinessCtx: in.BusinessContext,
	})
	if err != nil {
		return frameworkError(ErrInternal, "intent submit failed"), nil
	}
	return toolJSON(map[string]any{
		"intent_id": rec.ID, "version": rec.Version,
		"digest": rec.Digest, "state": rec.State, "duplicate": rec.Duplicate,
	})
}

func (a *Adapter) frameworkGet(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var in FrameworkGetRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	_ = ctx
	return toolJSON(FrameworkGetResponse{
		ContractVersion: FrameworkContractVersion,
		APIV3:           "v3",
		T1Catalogue:     "v0.1.0-locked",
		Kernel:          "v0.1.0", // released kernel powering K1–K8; pinned by test
		Classes:         SupportedClasses(),
		Templates:       []TemplateRef{},
		Policies:        "deny-by-default; human approval for protected ops; budgets enforced (v2.2 §10); Studio is domain-agnostic: it governs Miniapp development and never models business domains (ADR-0017)",
		Validators:      []ValidatorRef{},
	})
}

func (a *Adapter) skillList(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var in SkillListRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	_ = ctx
	skills, err := a.skills.List()
	if err != nil {
		return frameworkError(ErrInternal, "skill catalogue unavailable"), nil
	}
	out := SkillListResponse{Skills: []SkillSummary{}}
	for _, s := range skills {
		out.Skills = append(out.Skills, SkillSummary{
			Name: s.Meta.Name, Version: s.Meta.Version,
			Summary: s.Meta.Description, Placement: s.Meta.Placement,
			Fingerprint: s.Digest,
		})
	}
	return toolJSON(out)
}

func (a *Adapter) skillGet(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var in SkillGetRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	_ = ctx
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, err.Error()), nil
	}
	s, err := a.skills.Get(in.Name)
	if err != nil {
		return frameworkError(ErrNotFound, "unknown skill"), nil
	}
	if in.Version != "" && in.Version != s.Meta.Version {
		return frameworkError(ErrNotFound, "unknown skill version"), nil
	}
	return toolJSON(map[string]any{
		"name": s.Meta.Name, "version": s.Meta.Version,
		"description": s.Meta.Description, "digest": s.Digest,
		"inputs": s.Meta.Inputs, "outputs": s.Meta.Outputs,
		"permissions": s.Meta.Permissions, "acceptance": s.Meta.Acceptance,
		"risk": s.Meta.Risk, "trust": s.Meta.Trust, "placement": s.Meta.Placement,
		"content": s.Content, "fingerprint": s.Digest,
	})
}

func (a *Adapter) projectState(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var in ProjectStateRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, err.Error()), nil
	}
	if a.projects == nil {
		return frameworkError(ErrUnproven, "project state unavailable (no store bound)"), nil
	}
	data, err := a.projects.ProjectState(ctx, a.princ.Tenant, in.ProjectID)
	if err != nil {
		return frameworkError(ErrNotFound, "unknown project"), nil
	}
	return toolJSON(data)
}

// approvalRequest opens a human approval ceremony: owner and
// agent-worker may ask; tenant-read is denied and audited.
// The service resolves the nominated digest and refuses
// unknown ones — the handler adds no interpretation.
func (a *Adapter) approvalRequest(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if a.princ.Class != ClassOwnerControl && a.princ.Class != ClassAgentWorker {
		a.auditDeny(ToolApprovalRequest, "class")
		return frameworkError(ErrDenied, "denied"), nil
	}
	var in ApprovalRequestRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if a.approvals == nil {
		return frameworkError(ErrUnproven, "approval service unbound"), nil
	}
	agent, authorityID := a.princ.Label, a.princ.Label
	if a.princ.Class == ClassAgentWorker {
		agent, authorityID = a.princ.AgentID, a.princ.AgentID
	}
	rec, err := a.approvals.RequestApproval(ctx, a.princ.Tenant, ApprovalSubmission{
		ProjectID: in.ProjectID, Agent: agent,
		AuthorityKind: a.princ.Class, AuthorityID: authorityID,
		IdemKey: in.IdempotencyKey, SubjectType: in.SubjectType,
		SubjectDigest: in.SubjectDigest, Scopes: in.Scopes,
	})
	if err != nil {
		return frameworkError(ErrInternal, "approval request failed"), nil
	}
	return toolJSON(map[string]any{
		"approval_id": rec.ID, "state": rec.State,
		"expires_at": rec.ExpiresAt, "url": rec.URL,
		"scopes": rec.Scopes, "duplicate": rec.Duplicate,
	})
}

// approvalStatus reports the human verdict to every validated
// class. Verdicts are set only by the ceremony-gated server
// path — this handler has no setter, by construction.
func (a *Adapter) approvalStatus(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var in ApprovalStatusRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if a.approvals == nil {
		return frameworkError(ErrUnproven, "approval service unbound"), nil
	}
	st, err := a.approvals.ApprovalStatus(ctx, a.princ.Tenant, in.ApprovalID)
	if err != nil {
		return frameworkError(ErrInvalid, "unknown approval"), nil
	}
	return toolJSON(map[string]any{
		"approval_id": st.ID, "state": st.State,
		"approver": st.Approver, "digest": st.Digest,
	})
}

// budgetStatus serves envelope vs spend to every validated
// class (read-only; tenant binding from the principal).
func (a *Adapter) budgetStatus(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var in BudgetStatusRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if a.budget == nil {
		return frameworkError(ErrUnproven, "budget service unbound"), nil
	}
	data, err := a.budget.BudgetStatus(ctx, a.princ.Tenant, in.ProjectID)
	if err != nil {
		return frameworkError(ErrInvalid, "unknown project"), nil
	}
	return toolJSON(map[string]any{
		"envelope": data.Envelope, "measured": data.Measured, "estimate": data.Estimate,
	})
}

// codeRegister snapshots workspace source: owner-control and
// agent-worker only (the implementing agent registers what it
// wrote); tenant-read is denied and audited.
func (a *Adapter) codeRegister(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if a.princ.Class != ClassOwnerControl && a.princ.Class != ClassAgentWorker {
		a.auditDeny(ToolCodeRegister, "class")
		return frameworkError(ErrDenied, "denied"), nil
	}
	var in CodeRegisterRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if a.code == nil {
		return frameworkError(ErrUnproven, "code service unbound"), nil
	}
	agent, authorityID := a.princ.Label, a.princ.Label
	if a.princ.Class == ClassAgentWorker {
		agent, authorityID = a.princ.AgentID, a.princ.AgentID
	}
	rec, err := a.code.RegisterCode(ctx, a.princ.Tenant, CodeSubmission{
		ProjectID: in.ProjectID, Agent: agent,
		AuthorityKind: a.princ.Class, AuthorityID: authorityID,
		IdemKey: in.IdempotencyKey, Path: in.Path,
		PlanID: in.PlanID, PlanVersion: int64(in.PlanVersion),
	})
	if err != nil {
		return frameworkError(ErrInternal, "code register failed"), nil
	}
	return toolJSON(map[string]any{
		"snapshot_id": rec.SnapshotID, "digest": rec.Digest,
		"manifest": rec.Manifest, "file_count": rec.FileCount,
		"duplicate": rec.Duplicate,
	})
}

// validateRun executes (or joins) a validation run: owner and
// agent-worker may trigger; tenant-read is denied and audited.
func (a *Adapter) validateRun(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if a.princ.Class != ClassOwnerControl && a.princ.Class != ClassAgentWorker {
		a.auditDeny(ToolValidateRun, "class")
		return frameworkError(ErrDenied, "denied"), nil
	}
	var in ValidateRunRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if a.validate == nil {
		return frameworkError(ErrUnproven, "validate service unbound"), nil
	}
	agent, authorityID := a.princ.Label, a.princ.Label
	if a.princ.Class == ClassAgentWorker {
		agent, authorityID = a.princ.AgentID, a.princ.AgentID
	}
	rec, err := a.validate.ValidateRun(ctx, a.princ.Tenant, ValidateSubmission{
		ProjectID: in.ProjectID, Agent: agent,
		AuthorityKind: a.princ.Class, AuthorityID: authorityID,
		IdemKey: in.IdempotencyKey, SnapshotID: in.SnapshotID,
		ValidatorSet: in.ValidatorSet,
	})
	if err != nil {
		return frameworkError(ErrInternal, "validate run failed"), nil
	}
	checks := make([]any, len(rec.Checks))
	for i, c := range rec.Checks {
		checks[i] = map[string]any{"name": c.Name, "version": c.Version, "verdict": c.Verdict}
	}
	return toolJSON(map[string]any{
		"run_id": rec.RunID, "state": rec.State,
		"checks": checks, "joined": rec.Joined,
	})
}

// validateDetails serves run evidence to every validated class.
func (a *Adapter) validateDetails(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var in ValidateDetailsRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if a.validate == nil {
		return frameworkError(ErrUnproven, "validate service unbound"), nil
	}
	data, err := a.validate.ValidateDetails(ctx, a.princ.Tenant, in.RunID, in.Check)
	if err != nil {
		return frameworkError(ErrInvalid, "unknown run or check"), nil
	}
	checks := make([]any, len(data.Checks))
	for i, c := range data.Checks {
		checks[i] = map[string]any{"name": c.Name, "version": c.Version,
			"verdict": c.Verdict, "evidence": c.Evidence}
	}
	return toolJSON(map[string]any{
		"run_id": data.RunID, "state": data.State, "checks": checks,
	})
}

// prPrepare prepares an evidence-bound PR: owner-control only
// (central KindProtected gate in callFramework) + strict
// contract validation. Unbound service fails closed
// (unproven) until V2P3-02 lands the operator.
func (a *Adapter) prPrepare(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var in PRPrepareRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if a.pr == nil {
		return frameworkError(ErrUnproven, "pr service unbound"), nil
	}
	rec, err := a.pr.PreparePR(ctx, a.princ.Tenant, PrSubmission{
		ProjectID: in.ProjectID, IdemKey: in.IdempotencyKey, SnapshotID: in.SnapshotID,
	})
	if err != nil {
		return mapServiceError("pr prepare", err), nil
	}
	return toolJSON(map[string]any{
		"number": rec.Number, "url": rec.URL, "head_sha": rec.HeadSHA,
	})
}

// deployRequest records a production deploy: owner-control
// only (central KindProtected gate) + strict contract
// validation. Unbound service fails closed (unproven)
// until V2P3-05 lands the operator.
func (a *Adapter) deployRequest(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var in DeployRequestRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if a.deploy == nil {
		return frameworkError(ErrUnproven, "deploy service unbound"), nil
	}
	rec, err := a.deploy.RequestDeploy(ctx, a.princ.Tenant, DeploySubmission{
		ProjectID: in.ProjectID, IdemKey: in.IdempotencyKey,
		Environment: in.Environment, MergeSHA: in.MergeSHA, ApprovalID: in.ApprovalID,
	})
	if err != nil {
		return mapServiceError("deploy request", err), nil
	}
	return toolJSON(map[string]any{
		"deployment_id": rec.DeploymentID, "state": rec.State,
	})
}

// handoffGet serves one deployment packet to every validated
// class (read-only). Unbound service fails closed (unproven)
// until V2P3-06 lands the packet.
func (a *Adapter) handoffGet(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var in HandoffGetRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if a.handoff == nil {
		return frameworkError(ErrUnproven, "handoff service unbound"), nil
	}
	data, err := a.handoff.GetHandoff(ctx, a.princ.Tenant, in.DeploymentID)
	if err != nil {
		return mapServiceError("handoff get", err), nil
	}
	return toolJSON(map[string]any{
		"deployment_id": data.DeploymentID, "state": data.State,
		"snapshot": data.Snapshot, "merge_sha": data.MergeSHA, "rollback": data.Rollback,
	})
}

// auditEvents pages authoritative audit events to every
// validated class (read-only, zero durable writes).
func (a *Adapter) auditEvents(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var in AuditEventsRequest
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if err := in.Validate(); err != nil {
		return frameworkError(ErrInvalid, "invalid arguments"), nil
	}
	if a.events == nil {
		return frameworkError(ErrUnproven, "audit service unbound"), nil
	}
	limit := in.Limit
	if limit == 0 {
		limit = 50
	}
	data, err := a.events.AuditEvents(ctx, a.princ.Tenant, in.ProjectID, limit, in.Cursor)
	if err != nil {
		return mapServiceError("audit events", err), nil
	}
	events := make([]any, len(data.Events))
	for i, e := range data.Events {
		events[i] = map[string]any{
			"seq": e.Seq, "at": e.At, "tool": e.Tool,
			"action": e.Action, "outcome": e.Outcome, "detail": e.Detail,
		}
	}
	return toolJSON(map[string]any{
		"events": events, "next_cursor": data.NextCursor,
	})
}
