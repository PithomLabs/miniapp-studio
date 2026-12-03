package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Adapter binds one authenticated principal to the canonical tools.
// Handlers are pure request/response functions shared by every
// transport; stdio serves today, Streamable HTTP reuses this exact
// path when a client requires it.
type Adapter struct {
	inv    Invoker
	princ  Principal
	skills *Catalog
}

// NewAdapter builds the read-only adapter. Only tenant-read
// principals are servable in WU-MCP1; anything else is refused here
// so no tool can run under the wrong class.
func NewAdapter(inv Invoker, princ Principal, skills *Catalog) (*Adapter, error) {
	if inv == nil {
		return nil, fmt.Errorf("mcp: invoker is required")
	}
	if princ.Tenant == "" {
		return nil, fmt.Errorf("mcp: tenant is required")
	}
	if princ.Class != ClassTenantRead {
		return nil, fmt.Errorf("mcp: denied: key class not enabled")
	}
	if skills == nil {
		skills = NewCatalog("")
	}
	return &Adapter{inv: inv, princ: princ, skills: skills}, nil
}

// Server builds the MCP server with the WU-MCP1 read surface:
// canonical reads plus skill-catalog reads. No mutation, approval,
// merge, deploy, shell, SQL, filesystem, or Fly tools exist here.
func (a *Adapter) Server() (*mcp.Server, error) {
	s := mcp.NewServer(&mcp.Implementation{Name: "miniapp-studio", Version: "1.0.0"}, nil)
	for _, def := range readTools {
		schema, err := canonicalSchema(def.canonical)
		if err != nil {
			return nil, err
		}
		canonical := def.canonical
		s.AddTool(&mcp.Tool{Name: def.mcpName, Description: def.description + " (read-only)", InputSchema: schema},
			func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				return a.callRead(ctx, canonical, req)
			})
	}
	s.AddTool(&mcp.Tool{Name: "skills_list", Description: "List approved skill metadata (read-only).",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{}}},
		func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return a.callSkillsList(ctx, req)
		})
	s.AddTool(&mcp.Tool{Name: "skills_get", Description: "Read one approved skill with content (read-only).",
		InputSchema: map[string]any{"type": "object",
			"properties": map[string]any{"name": map[string]any{"type": "string", "maxLength": 64}},
			"required":   []string{"name"}}},
		func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return a.callSkillsGet(ctx, req)
		})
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
	out, err := invokeRead(ctx, a.inv, a.princ, canonical, raw)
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
