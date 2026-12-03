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
	cred := "cred-live-a"
	if tenant == "t-live-b" {
		cred = "cred-live-b"
	}
	a, err := NewAdapter(liveInvoker(h, cred), Principal{Tenant: tenant, Class: ClassTenantRead}, NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	return a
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
