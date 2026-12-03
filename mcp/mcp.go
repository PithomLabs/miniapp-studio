// Package mcp is the Studio MCP adapter (WU-MCP2: reads plus scoped
// owner-control and agent-worker operations).
//
// It exposes a bounded set of canonical Studio tools plus read-only
// skill-catalog tools over MCP transports. It is an adapter, not an
// authority: every tool delegates to the Invoker (production:
// Server.RunTool), handlers never touch Neon/SQL directly, and the
// §4.7 key-class matrix gates the surface (tenant-read reads,
// owner-control lifecycle mutations, agent-worker assignment work).
//
// Transports share one handler path: stdio is served today (ADR-0002);
// the Streamable HTTP constructor exists for reuse when a client
// requires it. No approval, merge, deploy, shell, SQL, filesystem, or
// Fly tools exist here, and secret values never cross this package.
package mcp

import (
	"context"
)

// Key classes from the §4.7 actor × tool matrix.
const (
	ClassTenantRead   = "tenant-read"
	ClassOwnerControl = "owner-control"
	ClassAgentWorker  = "agent-worker"
)

// Principal is the authenticated MCP session identity, resolved
// server-side from the presented credential. Tenant and agent identity
// always originate here, never from tool input.
type Principal struct {
	Tenant string
	Class  string
	// Label is a non-identifying key label for audit/debugging.
	Label string
	// AgentID is the registered worker identity, set only for
	// agent-worker principals. It is injected into canonical agent
	// input server-side; callers cannot supply or override it.
	AgentID string
}

// Invoker invokes one canonical Studio tool for a server-derived tenant.
// Production binds Server.RunTool; tests bind fakes or a test service.
type Invoker interface {
	Invoke(ctx context.Context, tenant, tool string, input any, key string) (map[string]any, error)
}
