// Framework MCP tools (v2.2 skeleton): framework_get, skill_list,
// skill_get, project_state. Read-only; zero durable writes (pinned
// by tests). Handlers delegate to services (skills catalog,
// ProjectReader) — no SQL in this package (ADR-0002).
package mcp

import (
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ProjectStateData is the assembled §8.3 state response shape
// (service-owned assembly; this package only transports it).
type ProjectStateData struct {
	ProjectID   string         `json:"project_id"`
	Workspace   string         `json:"workspace"`
	Intent      map[string]any `json:"intent,omitempty"`
	Plan        map[string]any `json:"plan,omitempty"`
	Budget      map[string]any `json:"budget,omitempty"`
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
}

func (a *Adapter) callFramework(ctx context.Context, name string, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Skeleton reads serve every validated principal class; tenant
	// binding comes from the principal, never client input. Command
	// tools will add per-call class gates here.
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
	default:
		return frameworkError(ErrInvalid, "unknown framework tool"), nil
	}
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
		Classes:         []string{"A", "B"},
		Templates:       []TemplateRef{},
		Policies:        "deny-by-default; human approval for protected ops; budgets enforced (v2.2 §10)",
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
