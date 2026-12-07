package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/PithomLabs/miniapp-studio/tools"
)

// T1: the §4.7 actor × tool matrix, identity injection, assignment
// scoping, and every adversarial denial — over the real in-memory MCP
// wire path with a scripted canonical backend (no database).

// scriptInvoker routes Invoke by canonical tool name and logs every
// call. Denied calls must never appear here.
type scriptInvoker struct {
	results map[string]map[string]any
	errs    map[string]error
	calls   []scriptCall
}

type scriptCall struct {
	tenant string
	tool   string
	input  any
	key    string
}

func (f *scriptInvoker) Invoke(_ context.Context, tenant, tool string, input any, key string) (map[string]any, error) {
	f.calls = append(f.calls, scriptCall{tenant, tool, input, key})
	if err, ok := f.errs[tool]; ok {
		return nil, err
	}
	if res, ok := f.results[tool]; ok {
		return res, nil
	}
	return map[string]any{"ok": true}, nil
}

func ownerPrincipal() Principal {
	return Principal{Tenant: "t-mcp-a", Class: ClassOwnerControl, Label: "owner-test"}
}

func workerPrincipal() Principal {
	return Principal{Tenant: "t-mcp-a", Class: ClassAgentWorker, Label: "worker-test", AgentID: "w-1"}
}

func matrixAdapter(t *testing.T, inv Invoker, princ Principal) (*Adapter, *bytes.Buffer) {
	t.Helper()
	a, err := NewAdapter(inv, princ, NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	var audit bytes.Buffer
	a.audit = &audit
	return a, &audit
}

func TestMatrixDenials(t *testing.T) {
	agentArgs := map[string]map[string]any{
		"agent_claim_next":        {},
		"agent_heartbeat":         {"build_id": "b1", "generation": 1},
		"agent_report_progress":   {"build_id": "b1", "generation": 1, "body": "halfway"},
		"agent_submit_result":     {"build_id": "b1", "generation": 1, "digest": "sha256:x", "outcome": "completed"},
		"agent_ack_cancel":        {"build_id": "b1"},
		"agent_assignment_status": {},
	}
	agentCanonical := map[string]string{
		"agent_claim_next": tools.ToolAgentClaimNext, "agent_heartbeat": tools.ToolAgentHeartbeat,
		"agent_report_progress": tools.ToolAgentReportProgress, "agent_submit_result": tools.ToolAgentSubmitResult,
		"agent_ack_cancel": tools.ToolAgentAckCancel, "agent_assignment_status": tools.ToolAgentAssignmentStatus,
	}
	ownerArgs := map[string]map[string]any{
		"conversation_create": {"title": "t"},
		"message_send":        {"conversation_id": "c1", "body": "hi owner"},
		"build_create":        {"conversation_id": "c1"},
		"build_cancel":        {"build_id": "b1"},
	}
	ownerCanonical := map[string]string{
		"conversation_create": tools.ToolConversationCreate, "message_send": tools.ToolMessageSend,
		"build_create": tools.ToolBuildCreate, "build_cancel": tools.ToolBuildCancel,
	}
	readArgs := map[string]map[string]any{
		"build_status": {"build_id": "b1"},
		"skills_list":  {},
	}

	// tenant-read: reads allowed; every mutation denied.
	for name, args := range agentArgs {
		inv := &scriptInvoker{}
		a, audit := matrixAdapter(t, inv, testPrincipal())
		res := callTool(t, a, name, args)
		if !res.IsError || resultText(t, res) != "mcp: denied" {
			t.Fatalf("read×%s = %v %q, want denied", name, res.IsError, resultText(t, res))
		}
		if len(inv.calls) != 0 {
			t.Fatalf("read×%s delegated %d calls", name, len(inv.calls))
		}
		assertDenyAudit(t, audit, testPrincipal(), agentCanonical[name], "class")
	}
	for name, args := range ownerArgs {
		inv := &scriptInvoker{}
		a, audit := matrixAdapter(t, inv, testPrincipal())
		res := callTool(t, a, name, args)
		if !res.IsError || resultText(t, res) != "mcp: denied" {
			t.Fatalf("read×%s = denied want, got %q", name, resultText(t, res))
		}
		if len(inv.calls) != 0 {
			t.Fatalf("read×%s delegated", name)
		}
		assertDenyAudit(t, audit, testPrincipal(), ownerCanonical[name], "class")
	}
	for name, args := range readArgs {
		inv := &scriptInvoker{results: map[string]map[string]any{}}
		a, _ := matrixAdapter(t, inv, testPrincipal())
		res := callTool(t, a, name, args)
		if res.IsError {
			t.Fatalf("read×%s errored: %s", name, resultText(t, res))
		}
	}

	// owner-control: reads + owner ops allowed; agent ops denied
	// (the owner key cannot act as a worker).
	for name, args := range agentArgs {
		inv := &scriptInvoker{}
		a, audit := matrixAdapter(t, inv, ownerPrincipal())
		res := callTool(t, a, name, args)
		if !res.IsError || resultText(t, res) != "mcp: denied" {
			t.Fatalf("owner×%s = %q, want denied", name, resultText(t, res))
		}
		if len(inv.calls) != 0 {
			t.Fatalf("owner×%s delegated", name)
		}
		assertDenyAudit(t, audit, ownerPrincipal(), agentCanonical[name], "class")
	}
	for name, args := range ownerArgs {
		inv := &scriptInvoker{}
		a, _ := matrixAdapter(t, inv, ownerPrincipal())
		res := callTool(t, a, name, args)
		if res.IsError {
			t.Fatalf("owner×%s errored: %s", name, resultText(t, res))
		}
		if len(inv.calls) != 1 || inv.calls[0].tenant != "t-mcp-a" || inv.calls[0].tool != ownerCanonical[name] {
			t.Fatalf("owner×%s calls = %+v", name, inv.calls)
		}
	}
	a, _ := matrixAdapter(t, &scriptInvoker{}, ownerPrincipal())
	if res := callTool(t, a, "build_status", map[string]any{"build_id": "b1"}); res.IsError {
		t.Fatalf("owner×build_status errored: %s", resultText(t, res))
	}

	// agent-worker: agent ops allowed; owner ops denied (no Owner
	// attribution, no self-answer path, no lifecycle mutation).
	for name, args := range ownerArgs {
		inv := &scriptInvoker{}
		a, audit := matrixAdapter(t, inv, workerPrincipal())
		res := callTool(t, a, name, args)
		if !res.IsError || resultText(t, res) != "mcp: denied" {
			t.Fatalf("worker×%s = %q, want denied", name, resultText(t, res))
		}
		if len(inv.calls) != 0 {
			t.Fatalf("worker×%s delegated", name)
		}
		assertDenyAudit(t, audit, workerPrincipal(), ownerCanonical[name], "class")
	}
	for name, args := range agentArgs {
		inv := &scriptInvoker{}
		a, _ := matrixAdapter(t, inv, workerPrincipal())
		res := callTool(t, a, name, args)
		if res.IsError {
			t.Fatalf("worker×%s errored: %s", name, resultText(t, res))
		}
		if len(inv.calls) != 1 || inv.calls[0].tool != agentCanonical[name] {
			t.Fatalf("worker×%s calls = %+v", name, inv.calls)
		}
		got, ok := inv.calls[0].input.(map[string]any)
		if !ok || got["agent_id"] != "w-1" {
			t.Fatalf("worker×%s input = %v, want injected agent_id", name, inv.calls[0].input)
		}
	}
}

func assertDenyAudit(t *testing.T, audit *bytes.Buffer, princ Principal, canonical, reason string) {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(audit.String()), "\n")
	if len(lines) != 1 || lines[0] == "" {
		t.Fatalf("audit lines = %d, want exactly 1", len(lines))
	}
	var line map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &line); err != nil {
		t.Fatalf("audit not JSON: %v", lines[0])
	}
	if line["event"] != "mcp.deny" || line["tenant"] != princ.Tenant ||
		line["class"] != princ.Class || line["label"] != princ.Label ||
		line["tool"] != canonical || line["reason"] != reason {
		t.Fatalf("audit = %v", line)
	}
	if _, ok := line["ts"]; !ok {
		t.Fatal("audit lacks ts")
	}
	// Nothing sensitive or input-shaped may appear.
	joined, _ := json.Marshal(line)
	for _, bad := range []string{"b1", "c1", "hi owner", "halfway", "sha256", "w-1", "key", "token", "secret"} {
		if strings.Contains(string(joined), bad) {
			t.Fatalf("audit leaks %q: %s", bad, joined)
		}
	}
}

func TestAgentIdentityInjection(t *testing.T) {
	inv := &scriptInvoker{}
	a, _ := matrixAdapter(t, inv, workerPrincipal())
	res := callTool(t, a, "agent_claim_next", map[string]any{})
	if res.IsError {
		t.Fatalf("claim errored: %s", resultText(t, res))
	}
	if len(inv.calls) != 1 {
		t.Fatalf("calls = %d", len(inv.calls))
	}
	got, ok := inv.calls[0].input.(map[string]any)
	if !ok {
		t.Fatalf("input type %T", inv.calls[0].input)
	}
	if len(got) != 1 || got["agent_id"] != "w-1" {
		t.Fatalf("input = %v, want exactly injected agent_id", got)
	}
	if inv.calls[0].tenant != "t-mcp-a" || inv.calls[0].key == "" {
		t.Fatalf("call = %+v", inv.calls[0])
	}

	// Caller-supplied identity is an unknown field: rejected, never
	// delegated, never trusted.
	for _, args := range []map[string]any{
		{"agent_id": "w-evil"},
		{"tenant": "t-evil"},
		{"agent_id": "w-1", "tenant": "t-mcp-a"},
	} {
		inv := &scriptInvoker{}
		a, _ := matrixAdapter(t, inv, workerPrincipal())
		res := callTool(t, a, "agent_claim_next", args)
		if !res.IsError || resultText(t, res) != "mcp: invalid arguments" {
			t.Fatalf("args %v = %q, want invalid arguments", args, resultText(t, res))
		}
		if len(inv.calls) != 0 {
			t.Fatalf("args %v delegated", args)
		}
	}
	// Same for every other agent tool (heartbeat shown; the strict
	// path is shared).
	inv2 := &scriptInvoker{}
	a2, _ := matrixAdapter(t, inv2, workerPrincipal())
	res = callTool(t, a2, "agent_heartbeat",
		map[string]any{"build_id": "b1", "generation": 1, "agent_id": "w-evil"})
	if !res.IsError || len(inv2.calls) != 0 {
		t.Fatal("caller agent_id on heartbeat accepted or delegated")
	}
}

func TestAgentReadScope(t *testing.T) {
	scopeResult := func() map[string]any {
		return map[string]any{"assignments": []any{
			map[string]any{"build_id": "b-own", "conversation_id": "c-own", "application_id": "app-own"},
		}}
	}
	// Own-assignment reads pass all three scope shapes.
	for _, tc := range []struct {
		mcp  string
		args map[string]any
		want string
	}{
		{"build_status", map[string]any{"build_id": "b-own"}, tools.ToolBuildStatus},
		{"build_packet", map[string]any{"build_id": "b-own"}, tools.ToolBuildPacket},
		{"conversation_get", map[string]any{"conversation_id": "c-own"}, tools.ToolConversationGet},
		{"conversation_stream", map[string]any{"conversation_id": "c-own", "after_seq": 0}, tools.ToolConversationStream},
		{"artifact_status", map[string]any{"conversation_id": "c-own"}, tools.ToolArtifactStatus},
		{"spec_get", map[string]any{"app_id": "app-own"}, tools.ToolSpecGet},
	} {
		inv := &scriptInvoker{results: map[string]map[string]any{
			tools.ToolAgentAssignmentStatus: scopeResult(),
			tc.want:                         {"ok": true},
		}}
		a, _ := matrixAdapter(t, inv, workerPrincipal())
		res := callTool(t, a, tc.mcp, tc.args)
		if res.IsError {
			t.Fatalf("own×%s errored: %s", tc.mcp, resultText(t, res))
		}
		if len(inv.calls) != 2 || inv.calls[0].tool != tools.ToolAgentAssignmentStatus || inv.calls[1].tool != tc.want {
			t.Fatalf("own×%s calls = %+v", tc.mcp, inv.calls)
		}
		if inv.calls[0].input.(map[string]any)["agent_id"] != "w-1" {
			t.Fatalf("scope fetch lost agent injection: %+v", inv.calls[0])
		}
	}
	// Foreign-assignment reads are denied with reason scope.
	for _, tc := range []struct {
		mcp  string
		args map[string]any
		want string
	}{
		{"build_status", map[string]any{"build_id": "b-other"}, tools.ToolBuildStatus},
		{"conversation_get", map[string]any{"conversation_id": "c-other"}, tools.ToolConversationGet},
		{"spec_get", map[string]any{"app_id": "app-other"}, tools.ToolSpecGet},
	} {
		inv := &scriptInvoker{results: map[string]map[string]any{
			tools.ToolAgentAssignmentStatus: scopeResult(),
		}}
		a, audit := matrixAdapter(t, inv, workerPrincipal())
		res := callTool(t, a, tc.mcp, tc.args)
		if !res.IsError || resultText(t, res) != "mcp: denied" {
			t.Fatalf("foreign×%s = %q, want denied", tc.mcp, resultText(t, res))
		}
		// Scope fetch ran; the guarded read never delegated.
		if len(inv.calls) != 1 || inv.calls[0].tool != tools.ToolAgentAssignmentStatus {
			t.Fatalf("foreign×%s calls = %+v", tc.mcp, inv.calls)
		}
		assertDenyAudit(t, audit, workerPrincipal(), tc.want, "scope")
	}
	// Tenant-wide enumeration is unscopable: denied without a scope fetch.
	for _, tc := range []struct {
		mcp  string
		args map[string]any
		want string
	}{
		{"conversation_list", map[string]any{"limit": 5}, tools.ToolConversationList},
		{"activity_list", map[string]any{"limit": 5}, tools.ToolActivityList},
	} {
		inv := &scriptInvoker{}
		a, audit := matrixAdapter(t, inv, workerPrincipal())
		res := callTool(t, a, tc.mcp, tc.args)
		if !res.IsError || resultText(t, res) != "mcp: denied" {
			t.Fatalf("enum×%s = %q, want denied", tc.mcp, resultText(t, res))
		}
		if len(inv.calls) != 0 {
			t.Fatalf("enum×%s delegated", tc.mcp)
		}
		assertDenyAudit(t, audit, workerPrincipal(), tc.want, "unscopable-read")
	}
	// No assignments: every scoped read denies.
	inv := &scriptInvoker{results: map[string]map[string]any{
		tools.ToolAgentAssignmentStatus: {"assignments": []any{}},
	}}
	a, _ := matrixAdapter(t, inv, workerPrincipal())
	res := callTool(t, a, "build_status", map[string]any{"build_id": "b-own"})
	if !res.IsError || resultText(t, res) != "mcp: denied" {
		t.Fatalf("no-assignment read = %q, want denied", resultText(t, res))
	}
	// Scope fetch failure fails closed.
	inv = &scriptInvoker{errs: map[string]error{tools.ToolAgentAssignmentStatus: errTestCanonical}}
	a, audit := matrixAdapter(t, inv, workerPrincipal())
	res = callTool(t, a, "build_status", map[string]any{"build_id": "b-own"})
	if !res.IsError || resultText(t, res) != "mcp: denied" {
		t.Fatalf("scope-error read = %q, want denied", resultText(t, res))
	}
	assertDenyAudit(t, audit, workerPrincipal(), tools.ToolBuildStatus, "scope-unavailable")
	// Non-worker classes never pay the scope fetch.
	inv = &scriptInvoker{}
	a, _ = matrixAdapter(t, inv, testPrincipal())
	res = callTool(t, a, "build_status", map[string]any{"build_id": "b-any"})
	if res.IsError {
		t.Fatalf("read×build_status errored: %s", resultText(t, res))
	}
	if len(inv.calls) != 1 || inv.calls[0].tool != tools.ToolBuildStatus {
		t.Fatalf("read calls = %+v", inv.calls)
	}
}

func TestOwnerIdempotencyKey(t *testing.T) {
	// Supplied keys pass through verbatim (redelivery control).
	inv := &scriptInvoker{}
	a, _ := matrixAdapter(t, inv, ownerPrincipal())
	res := callTool(t, a, "build_cancel", map[string]any{"build_id": "b1", "idempotency_key": "owner-k-1"})
	if res.IsError {
		t.Fatalf("cancel errored: %s", resultText(t, res))
	}
	if len(inv.calls) != 1 || inv.calls[0].key != "owner-k-1" {
		t.Fatalf("calls = %+v", inv.calls)
	}
	got := inv.calls[0].input.(map[string]any)
	if _, ok := got["idempotency_key"]; ok {
		t.Fatalf("envelope key leaked into canonical input: %v", got)
	}
	// Absent keys are minted fresh per call.
	inv = &scriptInvoker{}
	a, _ = matrixAdapter(t, inv, ownerPrincipal())
	if res := callTool(t, a, "build_cancel", map[string]any{"build_id": "b1"}); res.IsError {
		t.Fatalf("cancel errored: %s", resultText(t, res))
	}
	if res := callTool(t, a, "build_cancel", map[string]any{"build_id": "b1"}); res.IsError {
		t.Fatalf("cancel errored: %s", resultText(t, res))
	}
	if len(inv.calls) != 2 || inv.calls[0].key == "" || inv.calls[0].key == inv.calls[1].key {
		t.Fatalf("minted keys = %+v", inv.calls)
	}
	// Malformed keys fail closed.
	for _, k := range []any{"", strings.Repeat("k", 129), 42} {
		inv := &scriptInvoker{}
		a, _ := matrixAdapter(t, inv, ownerPrincipal())
		res := callTool(t, a, "build_cancel", map[string]any{"build_id": "b1", "idempotency_key": k})
		if !res.IsError || len(inv.calls) != 0 {
			t.Fatalf("key %v accepted or delegated", k)
		}
	}
}

func TestSubmitIdempotencyKey(t *testing.T) {
	base := map[string]any{"build_id": "b1", "generation": 1, "digest": "sha256:x", "outcome": "completed"}
	inv := &scriptInvoker{}
	a, _ := matrixAdapter(t, inv, workerPrincipal())
	args := map[string]any{}
	for k, v := range base {
		args[k] = v
	}
	args["idempotency_key"] = "submit-k-9"
	if res := callTool(t, a, "agent_submit_result", args); res.IsError {
		t.Fatalf("submit errored: %s", resultText(t, res))
	}
	if len(inv.calls) != 1 || inv.calls[0].key != "submit-k-9" {
		t.Fatalf("calls = %+v", inv.calls)
	}
	// Every other agent tool rejects the envelope key.
	for _, name := range []string{"agent_claim_next", "agent_heartbeat", "agent_report_progress", "agent_ack_cancel", "agent_assignment_status"} {
		inv := &scriptInvoker{}
		a, _ := matrixAdapter(t, inv, workerPrincipal())
		args := map[string]any{"idempotency_key": "k"}
		switch name {
		case "agent_heartbeat", "agent_report_progress":
			args["build_id"] = "b1"
			args["generation"] = 1
			if name == "agent_report_progress" {
				args["body"] = "x"
			}
		case "agent_ack_cancel":
			args["build_id"] = "b1"
		}
		res := callTool(t, a, name, args)
		if !res.IsError || len(inv.calls) != 0 {
			t.Fatalf("%s accepted envelope key", name)
		}
	}
	// Reads reject it too.
	inv = &scriptInvoker{}
	a, _ = matrixAdapter(t, inv, testPrincipal())
	res := callTool(t, a, "build_status", map[string]any{"build_id": "b1", "idempotency_key": "k"})
	if !res.IsError || len(inv.calls) != 0 {
		t.Fatal("read accepted envelope key")
	}
}

func TestAgentSchemasMatchCanonicalMinusAgentID(t *testing.T) {
	for _, def := range agentTools {
		client, err := agentClientSchema(def.canonical)
		if err != nil {
			t.Fatal(err)
		}
		var cDoc, kDoc struct {
			Properties map[string]any `json:"properties"`
			Required   []string       `json:"required"`
		}
		want, ok := tools.InputSchema(def.canonical)
		if !ok {
			t.Fatalf("no canonical schema for %s", def.canonical)
		}
		if err := json.Unmarshal(want, &cDoc); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(client, &kDoc); err != nil {
			t.Fatal(err)
		}
		// Client props minus the envelope key must equal canonical
		// props minus agent_id exactly: no drift either direction.
		clientProps := map[string]bool{}
		for name := range kDoc.Properties {
			if name != "idempotency_key" {
				clientProps[name] = true
			}
		}
		if def.canonical == tools.ToolAgentSubmitResult {
			if _, ok := kDoc.Properties["idempotency_key"]; !ok {
				t.Fatalf("%s: client lacks envelope idempotency_key", def.mcpName)
			}
		} else if len(clientProps) != len(kDoc.Properties) {
			t.Fatalf("%s: non-submit client carries envelope key", def.mcpName)
		}
		canonProps := map[string]bool{}
		for name := range cDoc.Properties {
			if name != "agent_id" {
				canonProps[name] = true
			}
		}
		if _, ok := cDoc.Properties["agent_id"]; !ok {
			t.Fatalf("%s: canonical lacks agent_id", def.mcpName)
		}
		if len(clientProps) != len(canonProps) {
			t.Fatalf("%s prop count: client %d != canonical %d",
				def.mcpName, len(clientProps), len(canonProps))
		}
		for name := range clientProps {
			if !canonProps[name] {
				t.Fatalf("%s: client prop %q not canonical", def.mcpName, name)
			}
		}
		// Required: canonical required minus agent_id equals client.
		var wantReq []string
		for _, r := range cDoc.Required {
			if r != "agent_id" {
				wantReq = append(wantReq, r)
			}
		}
		if len(wantReq) != len(kDoc.Required) {
			t.Fatalf("%s required: %v != %v", def.mcpName, kDoc.Required, wantReq)
		}
		have := map[string]bool{}
		for _, r := range kDoc.Required {
			have[r] = true
		}
		for _, r := range wantReq {
			if !have[r] {
				t.Fatalf("%s required lacks %q", def.mcpName, r)
			}
		}
	}
}

func TestShippedWorkerSkillLoads(t *testing.T) {
	// The worker-loop contract ships in the approved catalog and
	// serves through the same loader clients use.
	cat := NewCatalog("../skills/catalog")
	skills, err := cat.List()
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, s := range skills {
		if s.Meta.Name == "studio-agent-worker" {
			found = true
			if s.Digest == "" || s.Meta.Version == "" {
				t.Fatalf("skill = %+v", s.Meta)
			}
		}
	}
	if !found {
		t.Fatal("studio-agent-worker missing from shipped catalog")
	}
	got, err := cat.Get("studio-agent-worker")
	if err != nil || got.Content == "" {
		t.Fatalf("get = %v, content bytes", err)
	}
	for _, must := range []string{"agent_claim_next", "agent_heartbeat", "agent_ack_cancel", "agent_submit_result"} {
		if !strings.Contains(got.Content, must) {
			t.Fatalf("worker skill omits %s", must)
		}
	}
}

func TestHumanOnlyBoundaryUnreachable(t *testing.T) {
	// Decision-capable tools (record a verdict, merge, deploy,
	// self-answer) have no MCP surface for ANY class: the tools
	// do not exist, so no key can reach them. approval_request
	// (OPENS a ceremony) and approval_status (READS a verdict)
	// are explicitly allowed by plan2 §7 — requesting and
	// reading are not deciding — and their no-setter property
	// is proven by the approval wire tests. Likewise
	// deploy_request (RECORDS a deploy ask for the V2P3-05
	// operator, owner-control only) is allowed by the frozen
	// contract — requesting is not executing — so the fence
	// names the forbidden deploy_* siblings explicitly
	// instead of banning the "deploy" substring.
	ctx := context.Background()
	for _, princ := range []Principal{testPrincipal(), ownerPrincipal(), workerPrincipal()} {
		a, err := NewAdapter(&scriptInvoker{}, princ, NewCatalog(t.TempDir()))
		if err != nil {
			t.Fatal(err)
		}
		srv, err := a.Server()
		if err != nil {
			t.Fatal(err)
		}
		ct, st := mcp.NewInMemoryTransports()
		go func() { _ = srv.Run(ctx, st) }()
		cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(ctx, ct, nil)
		if err != nil {
			t.Fatal(err)
		}
		listed, err := cs.ListTools(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, tl := range listed.Tools {
			lower := strings.ToLower(tl.Name)
			for _, bad := range []string{"approval_complete", "approval_decide", "approval_approve", "approval_deny", "merge", "deploy_execute", "deploy_approve", "deploy_provision", "answer", "decide", "attest", "provision", "upgrade", "ingest"} {
				if strings.Contains(lower, bad) {
					cs.Close()
					t.Fatalf("class %s exposes %q (%s)", princ.Class, tl.Name, tl.Description)
				}
			}
		}
		cs.Close()
	}
}
