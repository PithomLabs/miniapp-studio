// Package mcp is the Studio MCP adapter (WU-MCP1, read-only).
//
// It exposes a bounded set of canonical Studio read tools plus
// read-only skill-catalog tools over MCP transports. It is an adapter,
// not an authority: every canonical read delegates to the Invoker
// (production: Server.RunTool), handlers never touch Neon/SQL directly,
// and key classes gate the surface (tenant-read only in WU-MCP1;
// owner-control/agent-worker arrive with WU-MCP2).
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
// server-side from the presented credential. Tenant always originates
// here, never from tool input.
type Principal struct {
	Tenant string
	Class  string
	// Label is a non-identifying key label for audit/debugging.
	Label string
}

// Invoker invokes one canonical Studio tool for a server-derived tenant.
// Production binds Server.RunTool; tests bind fakes or a test service.
type Invoker interface {
	Invoke(ctx context.Context, tenant, tool string, input any, key string) (map[string]any, error)
}
