package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// withEnvelopeKey advertises the MCP-envelope idempotency_key beside a
// canonical owner schema. If the canonical shape ever stops being a
// plain properties object, the raw schema passes through unchanged
// (the handler still strips the envelope key first).
func withEnvelopeKey(schema json.RawMessage) json.RawMessage {
	var doc struct {
		Type       string         `json:"type"`
		Properties map[string]any `json:"properties"`
		Required   []string       `json:"required"`
	}
	if err := json.Unmarshal(schema, &doc); err != nil || doc.Properties == nil {
		return schema
	}
	doc.Properties["idempotency_key"] = map[string]any{"type": "string", "maxLength": 128}
	out := map[string]any{
		"type": "object", "properties": doc.Properties,
		"additionalProperties": false,
	}
	// A nil Required must stay absent: emitting "required":null is
	// invalid JSON Schema and strict clients reject the whole list.
	if doc.Required != nil {
		out["required"] = doc.Required
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return schema
	}
	return raw
}

// Adapter binds one authenticated principal to the canonical tools.
// Handlers are pure request/response functions shared by every
// transport; stdio serves today, Streamable HTTP reuses this exact
// path when a client requires it.
type Adapter struct {
	inv    Invoker
	princ  Principal
	skills *Catalog
	// projects serves v2.2 project_state reads. Nil fails closed
	// (unproven); bound via SetProjectReader by serve wiring.
	projects ProjectReader
	// intents serves v2.2 intent_submit commands. Nil fails
	// closed (unproven); bound via SetIntentService by serve
	// wiring. Commands never share the read binding.
	intents IntentService
	// plans serves v2.2 plan_submit commands and plan_summary
	// reads (one service per domain area; the read/command
	// split holds at the tool tables and class gates).
	plans PlanService
	// approvals serves v2.2 approval_request commands and
	// approval_status reads. Decisions arrive only through
	// the ceremony-gated server path, which no MCP tool
	// reaches.
	approvals ApprovalService
	// budget serves v2.2 budget_status reads.
	budget BudgetService
	// budgetGate charges the agent execution envelope before dispatch
	// (PH3-07). Nil binds no gate; the production MCP serve always sets one.
	budgetGate BudgetGate
	// code serves v2.2 code_register commands.
	code CodeService
	// validate serves v2.2 validate_run commands and
	// validate_details reads.
	validate ValidateService
	// pr serves v2.2 pr_prepare commands. Nil fails closed
	// (unproven); bound when V2P3-02 lands the PR operator.
	pr PrService
	// deploy serves v2.2 deploy_request commands. Nil fails
	// closed (unproven); bound when V2P3-05 lands the deploy
	// operator.
	deploy DeployService
	// handoff serves v2.2 handoff_get reads. Nil fails closed
	// (unproven); bound when V2P3-06 lands the handoff packet.
	handoff HandoffService
	// events serves v2.2 audit_events reads (real reader
	// over app.audit_events; bound by serve wiring).
	events AuditService
	// audit receives matrix-denial lines. Nil means process stderr
	// (never the protocol stream); tests substitute a buffer.
	audit io.Writer
}

// NewAdapter builds the §4.7-matrix adapter. Every key class is
// servable; unknown classes and agent-worker principals without a
// registered agent identity are refused here so no tool can run
// under a malformed identity.
func NewAdapter(inv Invoker, princ Principal, skills *Catalog) (*Adapter, error) {
	if inv == nil {
		return nil, fmt.Errorf("mcp: invoker is required")
	}
	if princ.Tenant == "" {
		return nil, fmt.Errorf("mcp: tenant is required")
	}
	switch princ.Class {
	case ClassTenantRead, ClassOwnerControl:
	case ClassAgentWorker:
		if princ.AgentID == "" {
			return nil, fmt.Errorf("mcp: agent identity is required")
		}
	default:
		return nil, fmt.Errorf("mcp: denied: unknown key class")
	}
	if skills == nil {
		skills = NewCatalog("")
	}
	return &Adapter{inv: inv, princ: princ, skills: skills, audit: os.Stderr}, nil
}

// Server builds the MCP server with the full WU-MCP2 surface:
// canonical reads, agent-worker tools, owner-control tools, plus
// skill-catalog reads. Every tool is registered for every class and
// the matrix denies per call, so denials are explicit, uniform, and
// auditable. No approval, merge, deploy, shell, SQL, filesystem, or
// Fly tools exist here.
func (a *Adapter) Server() (*mcp.Server, error) {
	s := mcp.NewServer(&mcp.Implementation{Name: "miniapp-studio", Version: "1.0.0"}, nil)
	// addTool is the single registration path: every tool is wrapped by the
	// agent execution-envelope gate exactly once, so no tool (present or
	// future) can be dispatched outside the budget policy.
	addTool := func(tool *mcp.Tool, kind ToolKind, h func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error)) {
		s.AddTool(tool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if res := a.chargeAgentBudget(ctx, tool.Name, kind); res != nil {
				return res, nil
			}
			return h(ctx, req)
		})
	}
	for _, def := range readTools {
		schema, err := canonicalSchema(def.canonical)
		if err != nil {
			return nil, err
		}
		canonical := def.canonical
		addTool(&mcp.Tool{Name: def.mcpName, Description: def.description + " (read-only)", InputSchema: schema},
			KindRead,
			func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				return a.callRead(ctx, canonical, req)
			})
	}
	for _, def := range agentTools {
		schema, err := agentClientSchema(def.canonical)
		if err != nil {
			return nil, err
		}
		canonical := def.canonical
		addTool(&mcp.Tool{Name: def.mcpName, Description: def.description + " (agent-worker only)", InputSchema: schema},
			KindCommand,
			func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				return a.callAgent(ctx, canonical, req)
			})
	}
	for _, def := range ownerTools {
		schema, err := canonicalSchema(def.canonical)
		if err != nil {
			return nil, err
		}
		// Owner mutations accept the envelope idempotency_key on top
		// of the canonical shape; advertise it so strict clients send
		// it knowingly. The handler strips it before canonical check.
		schema = withEnvelopeKey(schema)
		canonical := def.canonical
		addTool(&mcp.Tool{Name: def.mcpName, Description: def.description + " (owner-control only)", InputSchema: schema},
			KindCommand,
			func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				return a.callOwner(ctx, canonical, req)
			})
	}
	addTool(&mcp.Tool{Name: "skills_list", Description: "List approved skill metadata (read-only).",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{}}},
		KindRead,
		func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return a.callSkillsList(ctx, req)
		})
	addTool(&mcp.Tool{Name: "skills_get", Description: "Read one approved skill with content (read-only).",
		InputSchema: map[string]any{"type": "object",
			"properties": map[string]any{"name": map[string]any{"type": "string", "maxLength": 64}},
			"required":   []string{"name"}}},
		KindRead,
		func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return a.callSkillsGet(ctx, req)
		})
	for _, def := range frameworkTools {
		name := def.name
		addTool(&mcp.Tool{Name: def.name, Description: def.description + " (framework read-only).",
			InputSchema: def.schema},
			ToolKinds[def.name],
			func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				return a.callFramework(ctx, name, req)
			})
	}
	for _, def := range frameworkCommands {
		name := def.name
		addTool(&mcp.Tool{Name: def.name, Description: def.description + " (framework command).",
			InputSchema: def.schema},
			ToolKinds[def.name],
			func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				return a.callFramework(ctx, name, req)
			})
	}
	return s, nil
}

// RunStdio serves one session on stdin/stdout. The process carries a
// single principal resolved at startup; multi-tenant fan-out means
// multiple processes, never multiplexed identities.
func RunStdio(ctx context.Context, s *mcp.Server) error {
	return s.Run(ctx, &mcp.StdioTransport{})
}

// HTTPHandler returns a Streamable HTTP handler over the same
// adapter. Unexposed in WU-MCP1 (no served route); it exists so a
// future loopback route shares the authorization and service path
// instead of inventing a second one.
func (a *Adapter) HTTPHandler() (*mcp.StreamableHTTPHandler, error) {
	s, err := a.Server()
	if err != nil {
		return nil, err
	}
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, nil), nil
}

func toolError(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...)}},
	}
}

func toolJSON(v any) (*mcp.CallToolResult, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return toolError("mcp: encode failed"), nil
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(raw)}},
	}, nil
}

// argumentsOf extracts the raw argument object for strict decoding.
func argumentsOf(req *mcp.CallToolRequest) json.RawMessage {
	if req == nil || req.Params.Arguments == nil {
		return json.RawMessage("{}")
	}
	raw, err := json.Marshal(req.Params.Arguments)
	if err != nil {
		return nil
	}
	return raw
}

func (a *Adapter) callRead(ctx context.Context, canonical string, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	raw := argumentsOf(req)
	if raw == nil {
		return toolError("mcp: invalid arguments"), nil
	}
	out, err := invokeScopedRead(ctx, a, canonical, raw)
	if err != nil {
		return toolError("%v", err), nil
	}
	return toolJSON(out)
}

func (a *Adapter) callAgent(ctx context.Context, canonical string, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	raw := argumentsOf(req)
	if raw == nil {
		return toolError("mcp: invalid arguments"), nil
	}
	out, err := invokeAgent(ctx, a, canonical, raw)
	if err != nil {
		return toolError("%v", err), nil
	}
	return toolJSON(out)
}

func (a *Adapter) callOwner(ctx context.Context, canonical string, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	raw := argumentsOf(req)
	if raw == nil {
		return toolError("mcp: invalid arguments"), nil
	}
	out, err := invokeOwner(ctx, a, canonical, raw)
	if err != nil {
		return toolError("%v", err), nil
	}
	return toolJSON(out)
}

func (a *Adapter) callSkillsList(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var empty struct{}
	if err := strictDecode(argumentsOf(req), &empty); err != nil {
		return toolError("mcp: invalid arguments"), nil
	}
	skills, err := a.skills.List()
	if err != nil {
		return toolError("mcp: skills unavailable"), nil
	}
	type listed struct {
		Name        string `json:"name"`
		Version     string `json:"version"`
		Description string `json:"description"`
		Digest      string `json:"digest"`
	}
	out := make([]listed, 0, len(skills))
	for _, s := range skills {
		out = append(out, listed{Name: s.Meta.Name, Version: s.Meta.Version, Description: s.Meta.Description, Digest: s.Digest})
	}
	return toolJSON(map[string]any{"skills": out})
}

func (a *Adapter) callSkillsGet(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var in struct {
		Name string `json:"name"`
	}
	if err := strictDecode(argumentsOf(req), &in); err != nil {
		return toolError("mcp: invalid arguments"), nil
	}
	s, err := a.skills.Get(in.Name)
	if err != nil {
		return toolError("mcp: skill not found"), nil
	}
	return toolJSON(map[string]any{
		"name": s.Meta.Name, "version": s.Meta.Version,
		"description": s.Meta.Description, "digest": s.Digest,
		"inputs": s.Meta.Inputs, "outputs": s.Meta.Outputs,
		"permissions": s.Meta.Permissions, "acceptance": s.Meta.Acceptance,
		"risk": s.Meta.Risk, "trust": s.Meta.Trust, "placement": s.Meta.Placement,
		"content": s.Content,
	})
}
