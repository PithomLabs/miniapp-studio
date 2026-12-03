package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/PithomLabs/miniapp-studio/tools"
)

// WU-MCP2: the §4.7 actor × tool matrix over canonical services.
//
// Key classes are disjoint by construction. The authenticated
// credential determines the maximum tool set; canonical services
// perform the final state/lease/authorization checks. Agent identity
// is server-derived from the keys file and injected into canonical
// input here — caller-supplied agent_id/tenant is rejected as an
// unknown field before delegation is attempted.

// agentTools maps MCP agent-worker tools to canonical agent tools.
// MCP names use underscores (the protocol name charset excludes dots).
var agentTools = []struct {
	mcpName     string
	canonical   string
	description string
}{
	{"agent_claim_next", tools.ToolAgentClaimNext, "Atomically claim the next eligible local-agent build (assignment-scoped worker only)."},
	{"agent_heartbeat", tools.ToolAgentHeartbeat, "Renew the current assignment lease and read the cancel signal."},
	{"agent_report_progress", tools.ToolAgentReportProgress, "Append bounded progress evidence under the current lease."},
	{"agent_submit_result", tools.ToolAgentSubmitResult, "Submit one result through the authenticated intake."},
	{"agent_ack_cancel", tools.ToolAgentAckCancel, "Acknowledge cooperative stop for the caller's own cancelled assignment."},
	{"agent_assignment_status", tools.ToolAgentAssignmentStatus, "Read the caller's own assignment lease and lifecycle."},
}

// ownerTools maps MCP owner-control tools to canonical lifecycle tools.
var ownerTools = []struct {
	mcpName     string
	canonical   string
	description string
}{
	{"conversation_create", tools.ToolConversationCreate, "Open one conversation (Owner attribution only)."},
	{"message_send", tools.ToolMessageSend, "Append one Owner message and ensure an open build, atomically."},
	{"build_create", tools.ToolBuildCreate, "Open one build on a conversation with turn 1."},
	{"build_cancel", tools.ToolBuildCancel, "Cancel one build, closing turns and withdrawing questions."},
}

// agentClientSchema is the caller-visible shape of a canonical agent
// tool: the canonical schema MINUS agent_id (server-injected) plus, for
// submit only, the MCP-envelope idempotency_key. Drift from canonical
// is pinned by TestAgentSchemasMatchCanonicalMinusAgentID.
func agentClientSchema(canonical string) (json.RawMessage, error) {
	var shape string
	switch canonical {
	case tools.ToolAgentClaimNext:
		shape = `{"type":"object","properties":{},"additionalProperties":false}`
	case tools.ToolAgentHeartbeat:
		shape = `{"type":"object","properties":{"build_id":{"type":"string","maxLength":128},"generation":{"type":"integer"}},"required":["build_id","generation"],"additionalProperties":false}`
	case tools.ToolAgentReportProgress:
		shape = `{"type":"object","properties":{"build_id":{"type":"string","maxLength":128},"generation":{"type":"integer"},"body":{"type":"string","maxLength":8192},"event_id":{"type":"string","maxLength":128}},"required":["build_id","generation","body"],"additionalProperties":false}`
	case tools.ToolAgentSubmitResult:
		shape = `{"type":"object","properties":{"build_id":{"type":"string","maxLength":128},"generation":{"type":"integer"},"digest":{"type":"string","maxLength":128},"outcome":{"type":"string","maxLength":16},"summary":{"type":"string","maxLength":4096},"artifacts":{"type":"array","maxItems":64},"event_id":{"type":"string","maxLength":128},"idempotency_key":{"type":"string","maxLength":128}},"required":["build_id","generation","digest","outcome"],"additionalProperties":false}`
	case tools.ToolAgentAckCancel:
		shape = `{"type":"object","properties":{"build_id":{"type":"string","maxLength":128}},"required":["build_id"],"additionalProperties":false}`
	case tools.ToolAgentAssignmentStatus:
		shape = `{"type":"object","properties":{"build_id":{"type":"string","maxLength":128}},"additionalProperties":false}`
	default:
		return nil, fmt.Errorf("mcp: no client schema for %s", canonical)
	}
	return json.RawMessage(shape), nil
}

// maxClientKeyBytes bounds a caller-supplied idempotency key.
const maxClientKeyBytes = 128

// splitClientKey extracts the MCP-envelope idempotency_key (owner
// tools and agent_submit_result only): validated, bounded, and removed
// from the canonical input shape. Absent means the adapter mints one
// fresh key per call.
func splitClientKey(args map[string]any) (key string, err error) {
	raw, ok := args["idempotency_key"]
	if !ok {
		return newOpKey()
	}
	s, ok := raw.(string)
	if !ok || s == "" || len(s) > maxClientKeyBytes {
		return "", fmt.Errorf("mcp: invalid arguments")
	}
	delete(args, "idempotency_key")
	return s, nil
}

// classAllows reports whether princ's key class may reach a canonical
// tool at all. Agent-worker reads need a further per-call assignment
// scope check (scopeAgentRead); everything else is decided here.
func classAllows(princ Principal, canonical string) bool {
	for _, def := range readTools {
		if def.canonical == canonical {
			return true // all classes may read; agents are scoped per call
		}
	}
	for _, def := range agentTools {
		if def.canonical == canonical {
			return princ.Class == ClassAgentWorker
		}
	}
	for _, def := range ownerTools {
		if def.canonical == canonical {
			return princ.Class == ClassOwnerControl
		}
	}
	return false
}

// auditDeny records one matrix denial as a single JSON line: tenant,
// class, non-identifying label, tool, and fixed reason. No input
// excerpts, no secret material, ever. The writer defaults to stderr
// (never the protocol stream); tests capture it.
func (a *Adapter) auditDeny(tool, reason string) {
	w := a.audit
	if w == nil {
		w = os.Stderr
	}
	line, err := json.Marshal(map[string]string{
		"ts": time.Now().UTC().Format(time.RFC3339), "event": "mcp.deny",
		"tenant": a.princ.Tenant, "class": a.princ.Class, "label": a.princ.Label,
		"tool": tool, "reason": reason,
	})
	if err != nil {
		return
	}
	line = append(line, '\n')
	_, _ = w.Write(line)
}

func denyResult(a *Adapter, canonical, reason string) (map[string]any, error) {
	a.auditDeny(canonical, reason)
	return nil, fmt.Errorf("mcp: denied")
}

// invokeAgent strict-decodes caller arguments against the client
// schema, injects the server-derived agent_id, and delegates. A
// caller-supplied agent_id is an unknown field and is rejected.
func invokeAgent(ctx context.Context, a *Adapter, canonical string, args json.RawMessage) (map[string]any, error) {
	if a.princ.Class != ClassAgentWorker {
		return denyResult(a, canonical, "class")
	}
	if a.princ.AgentID == "" {
		return denyResult(a, canonical, "no-agent")
	}
	schema, err := agentClientSchema(canonical)
	if err != nil {
		return nil, err
	}
	var shaped map[string]any
	if err := strictDecode(args, &shaped); err != nil {
		return nil, err
	}
	if err := checkKeys(shaped, schema); err != nil {
		return nil, err
	}
	key := ""
	if canonical == tools.ToolAgentSubmitResult {
		if key, err = splitClientKey(shaped); err != nil {
			return nil, err
		}
	} else if _, ok := shaped["idempotency_key"]; ok {
		return nil, fmt.Errorf("mcp: invalid arguments")
	} else if key, err = newOpKey(); err != nil {
		return nil, err
	}
	shaped["agent_id"] = a.princ.AgentID
	out, err := a.inv.Invoke(ctx, a.princ.Tenant, canonical, shaped, key)
	if err != nil {
		return nil, fmt.Errorf("mcp: %s: %v", canonical, err)
	}
	return out, nil
}

// invokeOwner delegates one owner-control mutation. Caller arguments
// follow the canonical schema exactly, plus the optional envelope
// idempotency_key. Owner actor attribution comes from the framework
// credential bound to the tenant server-side.
func invokeOwner(ctx context.Context, a *Adapter, canonical string, args json.RawMessage) (map[string]any, error) {
	if a.princ.Class != ClassOwnerControl {
		return denyResult(a, canonical, "class")
	}
	schema, err := canonicalSchema(canonical)
	if err != nil {
		return nil, err
	}
	var shaped map[string]any
	if err := strictDecode(args, &shaped); err != nil {
		return nil, err
	}
	key, err := splitClientKey(shaped)
	if err != nil {
		return nil, err
	}
	if err := checkKeys(shaped, schema); err != nil {
		return nil, err
	}
	out, err := a.inv.Invoke(ctx, a.princ.Tenant, canonical, shaped, key)
	if err != nil {
		return nil, fmt.Errorf("mcp: %s: %v", canonical, err)
	}
	return out, nil
}

// assignmentScope is the agent-worker read scope: the builds,
// conversations, and applications of the caller's own assignments.
type assignmentScope struct {
	builds map[string]bool
	convs  map[string]bool
	apps   map[string]bool
}

// fetchScope resolves the caller's current assignment scope through the
// canonical assignment_status read. Any failure fails closed (deny).
func fetchScope(ctx context.Context, a *Adapter) (assignmentScope, error) {
	scope := assignmentScope{builds: map[string]bool{}, convs: map[string]bool{}, apps: map[string]bool{}}
	key, err := newOpKey()
	if err != nil {
		return scope, err
	}
	out, err := a.inv.Invoke(ctx, a.princ.Tenant, tools.ToolAgentAssignmentStatus,
		map[string]any{"agent_id": a.princ.AgentID}, key)
	if err != nil {
		return scope, err
	}
	raw, _ := out["assignments"].([]any)
	for _, entry := range raw {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		if s, _ := m["build_id"].(string); s != "" {
			scope.builds[s] = true
		}
		if s, _ := m["conversation_id"].(string); s != "" {
			scope.convs[s] = true
		}
		if s, _ := m["application_id"].(string); s != "" {
			// Builds carry the owner's raw application reference
			// (often empty); a spec read must name one bound to
			// the caller's own assignment.
			scope.apps[s] = true
		}
	}
	return scope, nil
}

// scopeAgentRead enforces the matrix's assignment-only rule for
// agent-worker reads: the scoping argument must name one of the
// caller's own assignments. Tenant-wide enumeration tools
// (conversation_list, activity_list) carry no scope argument and are
// denied for agents — fail closed, matrix-consistent.
func scopeAgentRead(ctx context.Context, a *Adapter, canonical string, shaped map[string]any) error {
	scopeParam := ""
	switch canonical {
	case tools.ToolBuildPacket, tools.ToolBuildStatus:
		scopeParam = "build_id"
	case tools.ToolConversationGet, tools.ToolConversationStream, tools.ToolArtifactStatus:
		scopeParam = "conversation_id"
	case tools.ToolSpecGet:
		scopeParam = "app_id"
	default:
		a.auditDeny(canonical, "unscopable-read")
		return fmt.Errorf("mcp: denied")
	}
	want, _ := shaped[scopeParam].(string)
	if want == "" {
		return fmt.Errorf("mcp: invalid arguments")
	}
	scope, err := fetchScope(ctx, a)
	if err != nil {
		a.auditDeny(canonical, "scope-unavailable")
		return fmt.Errorf("mcp: denied")
	}
	var ok bool
	switch scopeParam {
	case "build_id":
		ok = scope.builds[want]
	case "conversation_id":
		ok = scope.convs[want]
	case "app_id":
		ok = scope.apps[want]
	}
	if !ok {
		a.auditDeny(canonical, "scope")
		return fmt.Errorf("mcp: denied")
	}
	return nil
}

// invokeScopedRead is invokeRead plus the agent-worker assignment scope
// gate. tenant-read and owner-control keep full tenant scope.
func invokeScopedRead(ctx context.Context, a *Adapter, canonical string, args json.RawMessage) (map[string]any, error) {
	if a.princ.Class == ClassAgentWorker {
		schema, err := canonicalSchema(canonical)
		if err != nil {
			return nil, err
		}
		var shaped map[string]any
		if err := strictDecode(args, &shaped); err != nil {
			return nil, err
		}
		if err := checkKeys(shaped, schema); err != nil {
			return nil, err
		}
		if err := scopeAgentRead(ctx, a, canonical, shaped); err != nil {
			return nil, err
		}
	}
	return invokeRead(ctx, a.inv, a.princ, canonical, args)
}

// ensure io is referenced for the audit writer type.
var _ io.Writer = (*os.File)(nil)
