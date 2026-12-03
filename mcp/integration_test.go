package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp/auth"
	"github.com/PithomLabs/miniapp/contract"
	"github.com/PithomLabs/miniapp/registry"
	"github.com/PithomLabs/miniapp/runtime"
	"github.com/PithomLabs/miniapp/testkit"
	"github.com/PithomLabs/miniapp/testkit/stack"

	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
	"github.com/PithomLabs/miniapp-studio/tools"
)

// T2: the MCP adapter over a real Service on a disposable run
// database. Skips honestly without TEST_DATABASE_URL, like every
// other suite using testdb.RunDSN.

type liveHarness struct {
	svc *runtime.Service
}

func setupLive(t *testing.T) liveHarness {
	t.Helper()
	ctx := context.Background()
	dsn := testdb.RunDSN(t)
	if err := store.MigrateOnce(ctx, dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	owner, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.Close)
	for _, stmt := range []string{
		`TRUNCATE app.invocations, app.audit_events`,
		`TRUNCATE studio.sessions, studio.operators, studio.apps, studio.app_specs, studio.deployments, studio.runs`,
		// prompt_bundles/prompt_bundle_blobs ride along: migration 000046
		// added prompt_bundle_blobs → artifact_blobs, and TRUNCATE
		// refuses a table referenced from outside the statement.
		`TRUNCATE studio.conversations, studio.messages, studio.builds, studio.turns, studio.questions, studio.commands, studio.events, studio.conversation_stream, studio.artifacts, studio.approvals, studio.artifact_blobs, studio.artifact_verifications, studio.artifact_test_runs, studio.checkpoints, studio.prompt_bundles, studio.prompt_bundle_blobs`,
	} {
		if _, err := owner.Exec(ctx, stmt); err != nil {
			t.Fatalf("truncate: %v", err)
		}
	}
	binding := func(agent, tenant string) auth.Binding {
		return auth.Binding{AgentID: agent, Authority: contract.Authority{
			Kind: contract.AuthorityUser, ID: agent, TenantID: tenant,
		}}
	}
	policy := auth.NewPolicy(
		map[string]auth.Binding{
			"cred-live-a": binding("agent-a", "t-live-a"),
			"cred-live-b": binding("agent-b", "t-live-b"),
		},
		map[string]map[string]contract.TrustMode{
			"t-live-a": {tools.MiniappID: contract.TrustAutonomous},
			"t-live-b": {tools.MiniappID: contract.TrustAutonomous},
		},
	)
	st := stack.Assemble(t, stack.Config{
		DB:     &testkit.DB{Pool: owner, DSN: dsn},
		Policy: policy,
		Register: func(t *testing.T, reg *registry.Registry) {
			if err := tools.Register(reg, tools.Deps{
				Sprites:    fly.NewFakeSpriteManager(),
				Connectors: fly.NewFakeConnectorManager(),
			}); err != nil {
				t.Fatalf("register tools: %v", err)
			}
		},
	})
	return liveHarness{svc: st.Svc}
}

// liveInvoker adapts runtime.Service to the MCP Invoker contract the
// same way production wires Server.RunTool: tenant in, credential
// resolved server-side, fresh key per call.
func liveInvoker(h liveHarness, cred string) Invoker {
	return InvokerFunc(func(ctx context.Context, tenant, tool string, input any, key string) (map[string]any, error) {
		raw, err := json.Marshal(input)
		if err != nil {
			return nil, err
		}
		out, err := h.svc.Invoke(ctx, runtime.InvokeRequest{
			MiniappID: tools.MiniappID, Version: tools.Version, Tool: tool,
			Input: raw, IdempotencyKey: key,
			Credential: cred, RequestedTrust: contract.TrustAutonomous,
		})
		if err != nil {
			return nil, err
		}
		if out.Status != contract.RunSucceeded {
			return nil, errInvokeStatus(tool, out.Status)
		}
		var decoded map[string]any
		if err := json.Unmarshal(out.Result, &decoded); err != nil {
			return nil, err
		}
		return decoded, nil
	})
}

// InvokerFunc adapts a function to the Invoker interface.
type InvokerFunc func(ctx context.Context, tenant, tool string, input any, key string) (map[string]any, error)

func (f InvokerFunc) Invoke(ctx context.Context, tenant, tool string, input any, key string) (map[string]any, error) {
	return f(ctx, tenant, tool, input, key)
}

func errInvokeStatus(tool string, status contract.RunStatus) error {
	return &invokeStatusError{tool: tool, status: status}
}

type invokeStatusError struct {
	tool   string
	status contract.RunStatus
}

func (e *invokeStatusError) Error() string {
	return "mcp: " + e.tool + ": status " + string(e.status)
}

func liveAdapter(t *testing.T, h liveHarness, tenant string) *Adapter {
	t.Helper()
	return liveAdapterAs(t, h, tenant, ClassTenantRead, "")
}

func liveAdapterAs(t *testing.T, h liveHarness, tenant, class, agent string) *Adapter {
	t.Helper()
	cred := "cred-live-a"
	if tenant == "t-live-b" {
		cred = "cred-live-b"
	}
	a, err := NewAdapter(liveInvoker(h, cred),
		Principal{Tenant: tenant, Class: class, AgentID: agent}, NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// T2: the full bidirectional agent loop over MCP + a real service on
// a disposable run database — owner creates, worker claims, progress
// flows, result advances the canonical lifecycle, and a second build
// exercises the Owner-cancel → observe → ack path.
func TestLiveAgentCycle(t *testing.T) {
	h := setupLive(t)
	owner := liveAdapterAs(t, h, "t-live-a", ClassOwnerControl, "")
	worker := liveAdapterAs(t, h, "t-live-a", ClassAgentWorker, "w-live-1")

	mustCall := func(a *Adapter, name string, args map[string]any) map[string]any {
		t.Helper()
		res := callTool(t, a, name, args)
		if res.IsError {
			t.Fatalf("%s: %s", name, resultText(t, res))
		}
		var decoded map[string]any
		if err := json.Unmarshal([]byte(resultText(t, res)), &decoded); err != nil {
			t.Fatal(err)
		}
		return decoded
	}
	mustDeny := func(a *Adapter, name string, args map[string]any) {
		t.Helper()
		res := callTool(t, a, name, args)
		if !res.IsError || resultText(t, res) != "mcp: denied" {
			t.Fatalf("%s: got %q, want denied", name, resultText(t, res))
		}
	}

	// Submit leg: owner opens conversation + build over MCP.
	conv := mustCall(owner, "conversation_create", map[string]any{"title": "mcp2-live"})
	convID, _ := conv["conversation_id"].(string)
	if convID == "" {
		t.Fatalf("conversation = %v", conv)
	}
	build := mustCall(owner, "build_create", map[string]any{"conversation_id": convID})
	buildID, _ := build["build_id"].(string)
	if buildID == "" {
		t.Fatalf("build = %v", build)
	}
	// Worker matrix denials hold against the live backend too: no
	// Owner attribution, no lifecycle mutation, no self-answer path.
	mustDeny(worker, "message_send", map[string]any{"conversation_id": convID, "body": "I approve"})
	mustDeny(worker, "build_cancel", map[string]any{"build_id": buildID})
	mustDeny(worker, "conversation_create", map[string]any{"title": "rogue"})
	mustDeny(owner, "agent_claim_next", map[string]any{})

	// Claim → heartbeat → progress → scoped read.
	claim := mustCall(worker, "agent_claim_next", map[string]any{})
	if claim["assigned"] != true || claim["build_id"] != buildID {
		t.Fatalf("claim = %v", claim)
	}
	gen, _ := claim["generation"].(float64)
	digest, _ := claim["assignment_digest"].(string)
	if digest == "" {
		t.Fatalf("claim lacks digest: %v", claim)
	}
	hb := mustCall(worker, "agent_heartbeat", map[string]any{"build_id": buildID, "generation": gen})
	if hb["fenced"] != false || hb["cancel"] != false {
		t.Fatalf("heartbeat = %v", hb)
	}
	prog := mustCall(worker, "agent_report_progress",
		map[string]any{"build_id": buildID, "generation": gen, "body": "live progress"})
	if prog["recorded"] != true {
		t.Fatalf("progress = %v", prog)
	}
	status := mustCall(worker, "build_status", map[string]any{"build_id": buildID})
	if status["status"] != "running" {
		t.Fatalf("worker scoped read = %v", status)
	}
	mustDeny(worker, "build_status", map[string]any{"build_id": "b-foreign"})

	// Submit advances the canonical lifecycle to succeeded.
	submit := mustCall(worker, "agent_submit_result", map[string]any{
		"build_id": buildID, "generation": gen, "digest": digest,
		"outcome": "completed", "summary": "live done"})
	if submit["build_status"] != "succeeded" {
		t.Fatalf("submit = %v", submit)
	}
	final := mustCall(owner, "build_status", map[string]any{"build_id": buildID})
	if final["status"] != "succeeded" {
		t.Fatalf("final = %v", final)
	}

	// Cancel leg: second build, owner cancels, worker observes + acks.
	build2 := mustCall(owner, "build_create", map[string]any{"conversation_id": convID})
	buildID2, _ := build2["build_id"].(string)
	claim2 := mustCall(worker, "agent_claim_next", map[string]any{})
	if claim2["build_id"] != buildID2 {
		t.Fatalf("claim2 = %v", claim2)
	}
	gen2, _ := claim2["generation"].(float64)
	cancelled := mustCall(owner, "build_cancel", map[string]any{"build_id": buildID2})
	if cancelled["status"] != "cancelled" {
		t.Fatalf("cancel = %v", cancelled)
	}
	hb2 := mustCall(worker, "agent_heartbeat", map[string]any{"build_id": buildID2, "generation": gen2})
	if hb2["cancel"] != true {
		t.Fatalf("post-cancel heartbeat = %v", hb2)
	}
	ack := mustCall(worker, "agent_ack_cancel", map[string]any{"build_id": buildID2})
	if ack["acknowledged"] != true {
		t.Fatalf("ack = %v", ack)
	}
	// Post-cancel submit is rejected through the same wire path.
	res := callTool(t, worker, "agent_submit_result", map[string]any{
		"build_id": buildID2, "generation": gen2, "digest": claim2["assignment_digest"],
		"outcome": "completed"})
	if !res.IsError || !strings.Contains(resultText(t, res), "cancelled") {
		t.Fatalf("post-cancel submit = %q", resultText(t, res))
	}
}

// T2: cross-tenant agent isolation over the live backend — a worker in
// tenant B cannot see or touch tenant A's assignment.
func TestLiveAgentTenantIsolation(t *testing.T) {
	h := setupLive(t)
	ownerA := liveAdapterAs(t, h, "t-live-a", ClassOwnerControl, "")
	workerB := liveAdapterAs(t, h, "t-live-b", ClassAgentWorker, "w-live-b")
	res := callTool(t, ownerA, "conversation_create", map[string]any{"title": "a-only"})
	if res.IsError {
		t.Fatalf("create: %s", resultText(t, res))
	}
	var conv map[string]any
	if err := json.Unmarshal([]byte(resultText(t, res)), &conv); err != nil {
		t.Fatal(err)
	}
	res = callTool(t, ownerA, "build_create", map[string]any{"conversation_id": conv["conversation_id"]})
	if res.IsError {
		t.Fatalf("build: %s", resultText(t, res))
	}
	// B's worker finds no work (A's build is invisible, not denied).
	res = callTool(t, workerB, "agent_claim_next", map[string]any{})
	if res.IsError {
		t.Fatalf("b claim: %s", resultText(t, res))
	}
	var claim map[string]any
	if err := json.Unmarshal([]byte(resultText(t, res)), &claim); err != nil {
		t.Fatal(err)
	}
	if claim["assigned"] != false {
		t.Fatalf("cross-tenant claim assigned: %v", claim)
	}
}

func TestLiveReadDelegation(t *testing.T) {
	h := setupLive(t)
	a := liveAdapter(t, h, "t-live-a")
	// Empty tenant reads succeed with empty shapes (no oracle).
	res := callTool(t, a, "conversation_list", map[string]any{"limit": 5})
	if res.IsError {
		t.Fatalf("list: %s", resultText(t, res))
	}
	res = callTool(t, a, "activity_list", map[string]any{"limit": 5})
	if res.IsError {
		t.Fatalf("activity: %s", resultText(t, res))
	}
	// Unknown build reads fail identically (no existence oracle) and
	// carry no input excerpts or database internals.
	res = callTool(t, a, "build_status", map[string]any{"build_id": "missing"})
	if !res.IsError {
		t.Fatal("missing build read succeeded")
	}
	text := resultText(t, res)
	if strings.Contains(text, "missing") || strings.Contains(text, "SQL") || strings.Contains(text, "pq:") {
		t.Fatalf("unsafe error text: %q", text)
	}
}

func TestLiveTenantIsolation(t *testing.T) {
	h := setupLive(t)
	ctx := context.Background()
	// Tenant A creates a conversation through the canonical tool.
	raw, err := json.Marshal(map[string]any{"title": "a-private"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := h.svc.Invoke(ctx, runtime.InvokeRequest{
		MiniappID: tools.MiniappID, Version: tools.Version, Tool: tools.ToolConversationCreate,
		Input: raw, IdempotencyKey: "mcp-t2-a1", Credential: "cred-live-a",
		RequestedTrust: contract.TrustAutonomous,
	})
	if err != nil || out.Status != contract.RunSucceeded {
		t.Fatalf("setup create: %v %v", out.Status, err)
	}
	var created map[string]any
	if err := json.Unmarshal(out.Result, &created); err != nil {
		t.Fatal(err)
	}
	id, _ := created["conversation_id"].(string)
	if id == "" {
		// Fall back to whatever id field the tool returns.
		raw, _ := json.Marshal(created)
		t.Fatalf("no conversation id in %s", raw)
	}
	// Tenant B reads it through MCP: identical not-found, no leak.
	res := callTool(t, liveAdapter(t, h, "t-live-b"), "conversation_get", map[string]any{"conversation_id": id})
	if !res.IsError {
		t.Fatal("cross-tenant read succeeded")
	}
	// Tenant A reads it fine.
	res = callTool(t, liveAdapter(t, h, "t-live-a"), "conversation_get", map[string]any{"conversation_id": id})
	if res.IsError {
		t.Fatalf("own read failed: %s", resultText(t, res))
	}
}
