package main

// PH3-07 end-to-end budget enforcement:
//
//	MCP in-memory client
//	 → KeyRing.Authenticate (real agent-worker principal)
//	 → mcp.Adapter registration wrapper (chargeAgentBudget)
//	 → mcpBudgetGate
//	 → server.ConsumeAgentBudget
//	 → store.InTenantTx → orch.ConsumeEnvelope → studio.orch_budgets
//
// The gate is the production binding; the adapter and MCP server are the
// production ones; the budget rows are the existing tenant-scoped
// authority. No second ledger or parallel budget service is introduced.
// DB legs need TEST_DATABASE_URL (Docker PG18) and skip honestly without it.

import (
	"context"
	"crypto/sha256"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/server"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

const (
	budgetE2ETenant = "t-budget-e2e"
	budgetE2EOther  = "t-budget-other"
	budgetE2EProj   = "p-budget-e2e"
)

// countingInvoker observes whether a tool reached the canonical dispatch
// path. A budget-denied call must never increment it.
type countingInvoker struct {
	inner mcp.Invoker
	calls int
}

func (c *countingInvoker) Invoke(ctx context.Context, tenant, tool string, input any, key string) (map[string]any, error) {
	c.calls++
	return c.inner.Invoke(ctx, tenant, tool, input, key)
}

// countingProjects observes whether the adapter handler ran. A
// budget-denied call must never increment it.
type countingProjects struct {
	inner mcp.ProjectReader
	calls int
}

func (c *countingProjects) ProjectState(ctx context.Context, tenant, projectID string) (mcp.ProjectStateData, error) {
	c.calls++
	return c.inner.ProjectState(ctx, tenant, projectID)
}

func budgetE2EOwnerPool(t *testing.T, dsn string) *pgxpool.Pool {
	t.Helper()
	pool, err := store.NewPool(context.Background(), dsn, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// budgetE2EServer boots the production server composition on the disposable
// run database (same shape as TestServeHappyPath). The MCP tenant is backed
// by one framework credential so canonical agent tools can dispatch.
func budgetE2EServer(t *testing.T, appDSN, tenant string) *server.Server {
	t.Helper()
	keys := writeSecret(t, "framework-keys.json", fmt.Sprintf(
		`{"budget-svc":{"agent":"budget-agent","kind":"service","id":"budget-svc","tenant":%q}}`, tenant))
	grants := writeSecret(t, "framework-grants.json", fmt.Sprintf(
		`{%q:{"studio-runner":"autonomous","studio":"autonomous"}}`, tenant))
	cfg := server.Config{
		ListenAddr:      "127.0.0.1:0",
		DatabaseURL:     appDSN,
		FrameworkKeys:   keys,
		FrameworkGrants: grants,
		Operators: []server.Operator{{
			Tenant: tenant, Binding: "budget-op", FrameworkCredential: "budget-svc",
		}},
	}
	srv, err := server.New(context.Background(), cfg, server.Options{})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	t.Cleanup(func() {
		if err := srv.Close(); err != nil {
			t.Errorf("server close: %v", err)
		}
	})
	return srv
}

// budgetE2EAdapter builds the production adapter with the production gate.
func budgetE2EAdapter(t *testing.T, srv *server.Server, princ mcp.Principal, inv *countingInvoker, projects *countingProjects) *mcp.Adapter {
	t.Helper()
	a, err := mcp.NewAdapter(inv, princ, mcp.NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a.SetBudgetGate(mcpBudgetGate{srv})
	a.SetBudgetService(srv)
	a.SetProjectReader(projects)
	return a
}

const (
	budgetE2EWorkerRaw = "budget-worker-raw-credential"
	budgetE2EOwnerRaw  = "budget-owner-raw-credential"
	budgetE2EReaderRaw = "budget-reader-raw-credential"
)

// budgetE2ERing builds one real keys file covering every class, loaded
// through the production secure opener, so principals are authenticated
// exactly as a deployed client is.
func budgetE2ERing(t *testing.T) *mcp.KeyRing {
	t.Helper()
	hash := func(raw string) string {
		sum := sha256.Sum256([]byte(raw))
		return fmt.Sprintf("%x", sum)
	}
	keys := fmt.Sprintf(`{"keys":[
		{"key_sha256":%q,"tenant":%q,"class":"agent-worker","label":"budget-worker","agent_id":"w-budget"},
		{"key_sha256":%q,"tenant":%q,"class":"owner-control","label":"budget-owner"},
		{"key_sha256":%q,"tenant":%q,"class":"tenant-read","label":"budget-reader"}
	]}`,
		hash(budgetE2EWorkerRaw), budgetE2ETenant,
		hash(budgetE2EOwnerRaw), budgetE2ETenant,
		hash(budgetE2EReaderRaw), budgetE2ETenant)
	ring, err := mcp.LoadKeysFile(writeSecret(t, "mcp-keys.json", keys))
	if err != nil {
		t.Fatal(err)
	}
	return ring
}

func budgetE2EPrincipal(t *testing.T, ring *mcp.KeyRing, raw string) mcp.Principal {
	t.Helper()
	princ, err := ring.Authenticate(raw)
	if err != nil {
		t.Fatal(err)
	}
	return princ
}

// openBudgetSession serves the adapter over a real in-memory MCP
// client/server pair: the exact wire path a client uses, minus the process.
func openBudgetSession(t *testing.T, a *mcp.Adapter) *mcpsdk.ClientSession {
	t.Helper()
	ctx := context.Background()
	srv, err := a.Server()
	if err != nil {
		t.Fatal(err)
	}
	ct, st := mcpsdk.NewInMemoryTransports()
	go func() { _ = srv.Run(ctx, st) }()
	cs, err := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "budget-e2e", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func budgetE2ECall(t *testing.T, cs *mcpsdk.ClientSession, name string, args map[string]any) *mcpsdk.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func budgetE2EText(t *testing.T, res *mcpsdk.CallToolResult) string {
	t.Helper()
	if len(res.Content) != 1 {
		t.Fatalf("content parts = %d", len(res.Content))
	}
	tc, ok := res.Content[0].(*mcpsdk.TextContent)
	if !ok {
		t.Fatalf("content type %T", res.Content[0])
	}
	return tc.Text
}

func budgetE2EDenied(t *testing.T, res *mcpsdk.CallToolResult) {
	t.Helper()
	if !res.IsError {
		t.Fatalf("call was not refused: %s", budgetE2EText(t, res))
	}
	if got := budgetE2EText(t, res); got != `{"code":"denied","message":"budget refused"}` {
		t.Fatalf("refusal = %q, want the budget denial envelope", got)
	}
}

// budgetE2EConsumed reads the envelope through its production read API.
func budgetE2EConsumed(t *testing.T, pool *pgxpool.Pool, tenant string) map[orch.EnvelopeDimension]int64 {
	t.Helper()
	entries, err := orch.EnvelopeStatus(context.Background(), pool, tenant)
	if err != nil {
		t.Fatal(err)
	}
	out := make(map[orch.EnvelopeDimension]int64, len(entries))
	for _, e := range entries {
		out[e.Dimension] = e.Consumed
	}
	return out
}

func budgetE2EWantConsumed(t *testing.T, got map[orch.EnvelopeDimension]int64, want map[orch.EnvelopeDimension]int64) {
	t.Helper()
	for _, d := range orch.EnvelopeDimensions() {
		if got[d] != want[d] {
			t.Fatalf("%s consumed = %d, want %d (all: %v)", d, got[d], want[d], got)
		}
	}
}

func TestMCPAgentBudgetEndToEnd(t *testing.T) {
	dsn := provisionDB(t)
	ctx := context.Background()
	owner := budgetE2EOwnerPool(t, dsn)
	clean := func() {
		for _, tenant := range []string{budgetE2ETenant, budgetE2EOther} {
			if _, err := owner.Exec(ctx, `DELETE FROM studio.orch_budgets WHERE tenant_id = $1`, tenant); err != nil {
				t.Fatalf("clean budgets: %v", err)
			}
			if _, err := owner.Exec(ctx, `DELETE FROM studio.projects WHERE tenant_id = $1`, tenant); err != nil {
				t.Fatalf("clean projects: %v", err)
			}
		}
	}
	clean()
	t.Cleanup(clean)

	srv := budgetE2EServer(t, testdb.AppDSN(t, dsn), budgetE2ETenant)
	dir := t.TempDir()
	if err := approve.RecordOwner(dir); err != nil {
		t.Fatal(err)
	}
	if err := srv.RegisterWorkspace(ctx, budgetE2ETenant, budgetE2EProj, "Budget E2E", dir); err != nil {
		t.Fatalf("register workspace: %v", err)
	}

	ring := budgetE2ERing(t)
	worker := budgetE2EPrincipal(t, ring, budgetE2EWorkerRaw)
	ownerPrinc := budgetE2EPrincipal(t, ring, budgetE2EOwnerRaw)
	reader := budgetE2EPrincipal(t, ring, budgetE2EReaderRaw)
	if worker.Class != mcp.ClassAgentWorker || worker.AgentID != "w-budget" {
		t.Fatalf("worker principal = %+v", worker)
	}

	inv := &countingInvoker{inner: serverInvoker{srv}}
	projects := &countingProjects{inner: srv}
	wa := budgetE2EAdapter(t, srv, worker, inv, projects)
	oa := budgetE2EAdapter(t, srv, ownerPrinc, inv, projects)
	ra := budgetE2EAdapter(t, srv, reader, inv, projects)

	ws := openBudgetSession(t, wa)
	os := openBudgetSession(t, oa)
	rs := openBudgetSession(t, ra)

	// 1. Missing envelope is denied, and nothing executed.
	budgetE2EDenied(t, budgetE2ECall(t, ws, mcp.ToolProjectState, map[string]any{"project_id": budgetE2EProj}))
	if projects.calls != 0 || inv.calls != 0 {
		t.Fatalf("missing-envelope denial executed handler=%d provider=%d", projects.calls, inv.calls)
	}
	budgetE2EWantConsumed(t, budgetE2EConsumed(t, owner, budgetE2ETenant), nil)

	// A complete envelope: all ten dimensions provisioned; the three the
	// adapter charges are tight enough to exhaust deliberately.
	for _, d := range orch.EnvelopeDimensions() {
		if err := orch.SetEnvelopeCeiling(ctx, owner, budgetE2ETenant, d, 10); err != nil {
			t.Fatal(err)
		}
	}
	if err := orch.SetEnvelopeCeiling(ctx, owner, budgetE2ETenant, orch.DimTurns, 3); err != nil {
		t.Fatal(err)
	}
	if err := orch.SetEnvelopeCeiling(ctx, owner, budgetE2ETenant, orch.DimToolCalls, 3); err != nil {
		t.Fatal(err)
	}
	if err := orch.SetEnvelopeCeiling(ctx, owner, budgetE2ETenant, orch.DimPeerCalls, 1); err != nil {
		t.Fatal(err)
	}
	// A second tenant's envelope must stay untouched by every call below.
	if err := orch.SetEnvelopeCeiling(ctx, owner, budgetE2EOther, orch.DimTurns, 5); err != nil {
		t.Fatal(err)
	}

	// A read charges exactly one turn and one tool call.
	if res := budgetE2ECall(t, ws, mcp.ToolProjectState, map[string]any{"project_id": budgetE2EProj}); res.IsError {
		t.Fatalf("budgeted read refused: %s", budgetE2EText(t, res))
	}
	budgetE2EWantConsumed(t, budgetE2EConsumed(t, owner, budgetE2ETenant), map[orch.EnvelopeDimension]int64{
		orch.DimTurns: 1, orch.DimToolCalls: 1,
	})

	// A command additionally crosses the peer boundary, once.
	if res := budgetE2ECall(t, ws, "agent_claim_next", map[string]any{}); res.IsError {
		t.Fatalf("budgeted command refused: %s", budgetE2EText(t, res))
	}
	if inv.calls != 1 {
		t.Fatalf("command dispatched %d times, want 1", inv.calls)
	}
	budgetE2EWantConsumed(t, budgetE2EConsumed(t, owner, budgetE2ETenant), map[orch.EnvelopeDimension]int64{
		orch.DimTurns: 2, orch.DimToolCalls: 2, orch.DimPeerCalls: 1,
	})

	// 2. Exhausted envelope is denied before the handler.
	if err := orch.SetEnvelopeCeiling(ctx, owner, budgetE2ETenant, orch.DimTurns, 2); err != nil {
		t.Fatal(err)
	}
	budgetE2EDenied(t, budgetE2ECall(t, ws, mcp.ToolProjectState, map[string]any{"project_id": budgetE2EProj}))
	// 4. The refusal is atomic: no partial charge of the other dimension.
	budgetE2EWantConsumed(t, budgetE2EConsumed(t, owner, budgetE2ETenant), map[orch.EnvelopeDimension]int64{
		orch.DimTurns: 2, orch.DimToolCalls: 2, orch.DimPeerCalls: 1,
	})
	// 3. Denied calls never execute their handler.
	if projects.calls != 1 {
		t.Fatalf("exhausted read executed handler %d times, want 1 (the allowed read)", projects.calls)
	}

	// 5. budget_status reports and never consumes.
	before := budgetE2EConsumed(t, owner, budgetE2ETenant)
	if res := budgetE2ECall(t, ws, mcp.ToolBudgetStatus, map[string]any{"project_id": budgetE2EProj}); res.IsError {
		t.Fatalf("budget_status refused: %s", budgetE2EText(t, res))
	}
	budgetE2EWantConsumed(t, budgetE2EConsumed(t, owner, budgetE2ETenant), before)

	// 3 (command half). An exhausted command never reaches the provider.
	budgetE2EDenied(t, budgetE2ECall(t, ws, "agent_claim_next", map[string]any{}))
	if inv.calls != 1 {
		t.Fatalf("exhausted command dispatched %d times, want 1", inv.calls)
	}

	// 6. Non-agent execution classes are uncharged and unaffected.
	for name, cs := range map[string]*mcpsdk.ClientSession{"owner-control": os, "tenant-read": rs} {
		if res := budgetE2ECall(t, cs, mcp.ToolFrameworkGet, map[string]any{}); res.IsError {
			t.Fatalf("%s refused: %s", name, budgetE2EText(t, res))
		}
	}
	budgetE2EWantConsumed(t, budgetE2EConsumed(t, owner, budgetE2ETenant), before)

	// Tenant aggregate: the other tenant's envelope never moved.
	otherConsumed := budgetE2EConsumed(t, owner, budgetE2EOther)
	if otherConsumed[orch.DimTurns] != 0 {
		t.Fatalf("other tenant consumed = %v", otherConsumed)
	}

	// 7. The adapter charges only its own dimensions, exactly once each:
	// fx-owned dimensions (tokens, spend, wall-clock, …) stay untouched.
	for _, d := range []orch.EnvelopeDimension{
		orch.DimFanout, orch.DimConcurrency, orch.DimRetries, orch.DimRecursion,
		orch.DimWallClock, orch.DimTokens, orch.DimSpend,
	} {
		if got := before[d]; got != 0 {
			t.Fatalf("adapter charged fx-owned dimension %s = %d", d, got)
		}
	}
}
