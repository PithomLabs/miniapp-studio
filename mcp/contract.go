// Package mcp framework contract v1 (frozen).
//
// This file is the machine-readable half of
// docs/mcp-framework-contract-v1.md: tool names, request/response
// shapes, error codes, and the kind registry. Frozen: any change
// requires a contract major bump + plan amendment. Additive minor
// fields only, and readers must tolerate unknown fields on
// RESPONSES (requests reject them — strict decode).
package mcp

import (
	"fmt"
	"regexp"
)

// FrameworkContractVersion is returned by every framework.get
// response. Agents must check it before any other call and refuse
// on major mismatch.
const FrameworkContractVersion = "mcp-framework/1"

// SupportedClasses is the ONE advertised API v3 class set (A–D).
// framework_get and project_state both consume it; a test pins it, so
// the two surfaces cannot drift into separate literals.
func SupportedClasses() []string {
	return []string{"A", "B", "C", "D"}
}

// Frozen framework tool names (17 — the registry test asserts
// exactly this set, no more, no fewer).
const (
	ToolFrameworkGet    = "framework_get"
	ToolSkillList       = "skill_list"
	ToolSkillGet        = "skill_get"
	ToolProjectState    = "project_state"
	ToolIntentSubmit    = "intent_submit"
	ToolPlanSubmit      = "plan_submit"
	ToolPlanSummary     = "plan_summary"
	ToolApprovalRequest = "approval_request"
	ToolApprovalStatus  = "approval_status"
	ToolCodeRegister    = "code_register"
	ToolValidateRun     = "validate_run"
	ToolValidateDetails = "validate_details"
	ToolPRPrepare       = "pr_prepare"
	ToolDeployRequest   = "deploy_request"
	ToolHandoffGet      = "handoff_get"
	ToolAuditEvents     = "audit_events"
	ToolBudgetStatus    = "budget_status"
)

// ToolKind classifies enforcement: READ (zero durable writes),
// COMMAND (idempotent durable op), PROTECTED (COMMAND + human
// approval + budget + evidence gates).
type ToolKind string

const (
	KindRead      ToolKind = "read"
	KindCommand   ToolKind = "command"
	KindProtected ToolKind = "protected"
)

// ToolKinds maps every frozen tool to exactly one kind.
var ToolKinds = map[string]ToolKind{
	ToolFrameworkGet:    KindRead,
	ToolSkillList:       KindRead,
	ToolSkillGet:        KindRead,
	ToolProjectState:    KindRead,
	ToolIntentSubmit:    KindCommand,
	ToolPlanSubmit:      KindCommand,
	ToolPlanSummary:     KindRead,
	ToolApprovalRequest: KindCommand,
	ToolApprovalStatus:  KindRead,
	ToolCodeRegister:    KindCommand,
	ToolValidateRun:     KindCommand,
	ToolValidateDetails: KindRead,
	ToolPRPrepare:       KindProtected,
	ToolDeployRequest:   KindProtected,
	ToolHandoffGet:      KindRead,
	ToolAuditEvents:     KindRead,
	ToolBudgetStatus:    KindRead,
}

// ErrorCode is the frozen failure vocabulary. Framework tools
// return failures as MCP error results whose text body is exactly
// {"code","message","details"?}. Legacy tools keep their existing
// text errors (T2-pinned) — this envelope is framework-only.
type ErrorCode string

const (
	ErrDenied       ErrorCode = "denied"
	ErrNeedsApprove ErrorCode = "needs-approval"
	ErrNotFound     ErrorCode = "not-found"
	ErrStale        ErrorCode = "stale"
	ErrConflict     ErrorCode = "conflict"
	ErrUnproven     ErrorCode = "unproven"
	ErrInvalid      ErrorCode = "invalid"
	ErrInternal     ErrorCode = "internal"
)

// ErrorEnvelope is the wire shape for framework failures.
type ErrorEnvelope struct {
	Code    ErrorCode      `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

var (
	hex64Re = regexp.MustCompile(`^[0-9a-f]{64}$`)
	uuidRe  = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

func validDigest(s string) bool { return hex64Re.MatchString(s) }
func validUUID(s string) bool   { return uuidRe.MatchString(s) }

// FrameworkGetRequest is empty: framework facts need no input.
type FrameworkGetRequest struct{}

// FrameworkGetResponse is the versioned public-facts root.
type FrameworkGetResponse struct {
	ContractVersion string         `json:"contract_version"`
	APIV3           string         `json:"api_v3"`
	T1Catalogue     string         `json:"t1_catalogue"`
	Kernel          string         `json:"kernel"`
	Classes         []string       `json:"classes"`
	Templates       []TemplateRef  `json:"templates"`
	Policies        string         `json:"policies"`
	Validators      []ValidatorRef `json:"validators"`
}

// TemplateRef names one canonical template revision.
type TemplateRef struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

// ValidatorRef names one validator revision.
type ValidatorRef struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// SkillListRequest is empty (no filters in v1).
type SkillListRequest struct{}

// SkillSummary is one activated skill's metadata.
type SkillSummary struct {
	Name         string `json:"name"`
	Version      string `json:"version"`
	Summary      string `json:"summary"`
	Placement    string `json:"placement"`
	FrameworkMin string `json:"framework_min"`
	Fingerprint  string `json:"fingerprint"`
}

// SkillListResponse lists activated skills only.
type SkillListResponse struct {
	Skills []SkillSummary `json:"skills"`
}

// SkillGetRequest fetches one skill version (default latest activated).
type SkillGetRequest struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
}

func (r SkillGetRequest) Validate() error {
	if r.Name == "" || len(r.Name) > 128 {
		return fmt.Errorf("%s: skill name required (<=128)", ErrInvalid)
	}
	return nil
}

// ProjectStateRequest asks the §8.3 state response.
type ProjectStateRequest struct {
	ProjectID string `json:"project_id"`
}

func (r ProjectStateRequest) Validate() error {
	if r.ProjectID == "" {
		return fmt.Errorf("%s: project_id required", ErrInvalid)
	}
	return nil
}

// IntentSubmitRequest freezes a new intent (version 1).
type IntentSubmitRequest struct {
	ProjectID         string         `json:"project_id"`
	IdempotencyKey    string         `json:"idempotency_key"`
	Title             string         `json:"title"`
	NarrativeMarkdown string         `json:"narrative_markdown"`
	BusinessContext   map[string]any `json:"business_context,omitempty"`
}

func (r IntentSubmitRequest) Validate() error {
	if r.ProjectID == "" {
		return fmt.Errorf("%s: project_id required", ErrInvalid)
	}
	if !validUUID(r.IdempotencyKey) {
		return fmt.Errorf("%s: idempotency_key must be UUID v4", ErrInvalid)
	}
	if r.Title == "" || len(r.Title) > 200 {
		return fmt.Errorf("%s: title required (<=200)", ErrInvalid)
	}
	if len(r.NarrativeMarkdown) > 32*1024 {
		return fmt.Errorf("%s: narrative_markdown over 32KiB", ErrInvalid)
	}
	return nil
}

// PlanSubmitRequest versions a plan against an approved intent.
type PlanSubmitRequest struct {
	ProjectID      string   `json:"project_id"`
	IdempotencyKey string   `json:"idempotency_key"`
	IntentID       string   `json:"intent_id"`
	IntentVersion  int      `json:"intent_version"`
	PlanMarkdown   string   `json:"plan_markdown"`
	Classes        []string `json:"classes"`
	Capabilities   []string `json:"capabilities"`
	BudgetAsk      *int64   `json:"budget_ask,omitempty"`
}

func (r PlanSubmitRequest) Validate() error {
	if r.ProjectID == "" || r.IntentID == "" {
		return fmt.Errorf("%s: project_id and intent_id required", ErrInvalid)
	}
	if !validUUID(r.IdempotencyKey) {
		return fmt.Errorf("%s: idempotency_key must be UUID v4", ErrInvalid)
	}
	if r.IntentVersion < 1 {
		return fmt.Errorf("%s: intent_version must be >= 1", ErrInvalid)
	}
	if len(r.PlanMarkdown) > 64*1024 {
		return fmt.Errorf("%s: plan_markdown over 64KiB", ErrInvalid)
	}
	for _, c := range r.Classes {
		if c != "A" && c != "B" {
			return fmt.Errorf("%s: unsupported class %q (MVP: A, B)", ErrInvalid, c)
		}
	}
	if r.BudgetAsk != nil && *r.BudgetAsk < 0 {
		return fmt.Errorf("%s: budget_ask must be non-negative minor units", ErrInvalid)
	}
	return nil
}

// PlanSummaryRequest reads the cached Studio summary.
type PlanSummaryRequest struct {
	PlanID  string `json:"plan_id"`
	Version int    `json:"version,omitempty"`
}

func (r PlanSummaryRequest) Validate() error {
	if r.PlanID == "" {
		return fmt.Errorf("%s: plan_id required", ErrInvalid)
	}
	return nil
}

// ApprovalRequestRequest opens a human approval request.
type ApprovalRequestRequest struct {
	ProjectID      string   `json:"project_id"`
	IdempotencyKey string   `json:"idempotency_key"`
	SubjectType    string   `json:"subject_type"`
	SubjectDigest  string   `json:"subject_digest"`
	Scopes         []string `json:"scopes"`
}

func (r ApprovalRequestRequest) Validate() error {
	if r.ProjectID == "" {
		return fmt.Errorf("%s: project_id required", ErrInvalid)
	}
	if !validUUID(r.IdempotencyKey) {
		return fmt.Errorf("%s: idempotency_key must be UUID v4", ErrInvalid)
	}
	switch r.SubjectType {
	case "intent", "plan", "capability", "deploy":
	default:
		return fmt.Errorf("%s: bad subject_type %q", ErrInvalid, r.SubjectType)
	}
	if !validDigest(r.SubjectDigest) {
		return fmt.Errorf("%s: subject_digest must be sha256 hex", ErrInvalid)
	}
	return nil
}

// ApprovalStatusRequest reads one request's human verdict.
type ApprovalStatusRequest struct {
	ApprovalID string `json:"approval_id"`
}

func (r ApprovalStatusRequest) Validate() error {
	if r.ApprovalID == "" {
		return fmt.Errorf("%s: approval_id required", ErrInvalid)
	}
	return nil
}

// CodeRegisterRequest snapshots workspace bytes immutably.
type CodeRegisterRequest struct {
	ProjectID      string `json:"project_id"`
	IdempotencyKey string `json:"idempotency_key"`
	Path           string `json:"path"`
	PlanID         string `json:"plan_id"`
	PlanVersion    int    `json:"plan_version"`
}

func (r CodeRegisterRequest) Validate() error {
	if r.ProjectID == "" || r.Path == "" || r.PlanID == "" {
		return fmt.Errorf("%s: project_id, path and plan_id required", ErrInvalid)
	}
	if !validUUID(r.IdempotencyKey) {
		return fmt.Errorf("%s: idempotency_key must be UUID v4", ErrInvalid)
	}
	if r.PlanVersion < 1 {
		return fmt.Errorf("%s: plan_version must be >= 1", ErrInvalid)
	}
	return nil
}

// ValidateRunRequest starts (or joins) a validation run.
type ValidateRunRequest struct {
	ProjectID      string `json:"project_id"`
	IdempotencyKey string `json:"idempotency_key"`
	SnapshotID     string `json:"snapshot_id"`
	ValidatorSet   string `json:"validator_set,omitempty"`
}

func (r ValidateRunRequest) Validate() error {
	if r.ProjectID == "" || r.SnapshotID == "" {
		return fmt.Errorf("%s: project_id and snapshot_id required", ErrInvalid)
	}
	if !validUUID(r.IdempotencyKey) {
		return fmt.Errorf("%s: idempotency_key must be UUID v4", ErrInvalid)
	}
	if r.ValidatorSet != "" && r.ValidatorSet != "default" && r.ValidatorSet != "full" {
		return fmt.Errorf("%s: validator_set must be default|full", ErrInvalid)
	}
	return nil
}

// ValidateDetailsRequest reads machine evidence for a run.
type ValidateDetailsRequest struct {
	RunID string `json:"run_id"`
	Check string `json:"check,omitempty"`
}

func (r ValidateDetailsRequest) Validate() error {
	if r.RunID == "" {
		return fmt.Errorf("%s: run_id required", ErrInvalid)
	}
	return nil
}

// PRPrepareRequest prepares (or returns) the evidence PR.
type PRPrepareRequest struct {
	ProjectID      string `json:"project_id"`
	IdempotencyKey string `json:"idempotency_key"`
	SnapshotID     string `json:"snapshot_id"`
}

func (r PRPrepareRequest) Validate() error {
	if r.ProjectID == "" || r.SnapshotID == "" {
		return fmt.Errorf("%s: project_id and snapshot_id required", ErrInvalid)
	}
	if !validUUID(r.IdempotencyKey) {
		return fmt.Errorf("%s: idempotency_key must be UUID v4", ErrInvalid)
	}
	return nil
}

// DeployRequestRequest requests a production deploy of a merge SHA.
type DeployRequestRequest struct {
	ProjectID      string `json:"project_id"`
	IdempotencyKey string `json:"idempotency_key"`
	Environment    string `json:"environment"`
	MergeSHA       string `json:"merge_sha"`
	ApprovalID     string `json:"approval_id"`
}

func (r DeployRequestRequest) Validate() error {
	if r.ProjectID == "" || r.ApprovalID == "" {
		return fmt.Errorf("%s: project_id and approval_id required", ErrInvalid)
	}
	if !validUUID(r.IdempotencyKey) {
		return fmt.Errorf("%s: idempotency_key must be UUID v4", ErrInvalid)
	}
	if r.Environment != "production" {
		return fmt.Errorf("%s: environment must be production", ErrInvalid)
	}
	if len(r.MergeSHA) != 40 {
		return fmt.Errorf("%s: merge_sha must be a full commit SHA", ErrInvalid)
	}
	return nil
}

// HandoffGetRequest reads the deployment packet.
type HandoffGetRequest struct {
	DeploymentID string `json:"deployment_id"`
}

func (r HandoffGetRequest) Validate() error {
	if r.DeploymentID == "" {
		return fmt.Errorf("%s: deployment_id required", ErrInvalid)
	}
	return nil
}

// Page carries bounded pagination (limit 1..100, default 50).
type Page struct {
	Limit  int    `json:"limit,omitempty"`
	Cursor string `json:"cursor,omitempty"`
}

func (p Page) validate() error {
	if p.Limit < 0 || p.Limit > 100 {
		return fmt.Errorf("%s: limit must be 1..100", ErrInvalid)
	}
	return nil
}

// AuditEventsRequest pages authoritative events.
type AuditEventsRequest struct {
	ProjectID string `json:"project_id"`
	Page      `json:",inline"`
}

func (r AuditEventsRequest) Validate() error {
	if r.ProjectID == "" {
		return fmt.Errorf("%s: project_id required", ErrInvalid)
	}
	return r.Page.validate()
}

// BudgetStatusRequest reads envelope vs measured spend.
type BudgetStatusRequest struct {
	ProjectID string `json:"project_id"`
}

func (r BudgetStatusRequest) Validate() error {
	if r.ProjectID == "" {
		return fmt.Errorf("%s: project_id required", ErrInvalid)
	}
	return nil
}
