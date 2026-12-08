package mcp

// V2P0-12 no-agent-invocation probe: HARD Phase 0 gate (plan2
// R1+R2). A failure BLOCKS Phase 0 exit — never informational.
//
// Static half: framework roots (mcp, tools, server) plus every
// internal package in their transitive closure must not reach
// control/, agentlaunch/, or generate/ (package fence); must
// not import os/exec except gateway (spawn symbols fenced
// separately) and dbenv (pinned to `go list` toolchain probes);
// and must not reference gateway spawn symbols (NewSupervisor,
// Supervisor, OpenCodeAdapter). Framework use of gateway/ is
// confined to the Studio→Sprite sender-client surface (Client,
// keys, protocol constants); the probe tests that boundary,
// not the package name. External-module os/exec use is out of
// static scope; the runtime child-process check covers actual
// spawn regardless of which code path issues it.
//
// Runtime half: every registered MCP tool (33: 8 reads +
// 6 agent + 4 owner + 2 skills + 8 framework reads +
// 5 framework commands) is invoked
// through the real in-memory wire path. The probe fails if
// any child process of the test binary appears or any spool
// job is written. New tools force a deliberate probe update:
// the pinned total rejects silent additions.

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"golang.org/x/sys/unix"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/agentlaunch"
)

// noinvokeRoots are the framework packages under the fence. New
// v2.2 lifecycle/validator/deploy packages MUST be added here;
// the fence cannot protect packages it does not list.
var noinvokeRoots = []string{"./mcp", "./tools", "./server"}

// noinvokeDeniedPkgs are dispatch-side packages no framework
// path may reach, directly or transitively.
var noinvokeDeniedPkgs = []string{
	"github.com/PithomLabs/miniapp-studio/control",
	"github.com/PithomLabs/miniapp-studio/agentlaunch",
	"github.com/PithomLabs/miniapp-studio/generate",
}

// noinvokeDeniedGatewaySyms are the gateway/ spawn entrypoints.
// Client/keys/protocol symbols are allowed (sender surface).
var noinvokeDeniedGatewaySyms = map[string]bool{
	"NewSupervisor": true, "Supervisor": true, "OpenCodeAdapter": true,
}

// noinvokeExecAllow pins the only internal os/exec importers in
// the framework closure: gateway (supervisor; spawn symbols
// fenced separately) and dbenv (toolchain-only; call sites
// pinned to the `go` binary below).
var noinvokeExecAllow = map[string]bool{
	"github.com/PithomLabs/miniapp-studio/gateway": true,
	"github.com/PithomLabs/miniapp-studio/dbenv":   true,
	"github.com/PithomLabs/miniapp-studio/admit":   true,
	"github.com/PithomLabs/miniapp-studio/server":  true,
}

const studioModule = "github.com/PithomLabs/miniapp-studio"

func repoRootNoInvoke(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Dir(filepath.Dir(file))
}

func transitiveDeps(t *testing.T, root string) []string {
	t.Helper()
	args := append([]string{"list", "-deps"}, noinvokeRoots...)
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -deps: %v (toolchain required for the fence)", err)
	}
	return strings.Fields(string(out))
}

func scanGoFile(t *testing.T, path string, visit func(f *ast.File)) {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	visit(f)
}

func importLocalName(f *ast.File, want string) (string, bool) {
	for _, imp := range f.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		if path != want {
			continue
		}
		if imp.Name != nil {
			return imp.Name.Name, true
		}
		return path[strings.LastIndex(path, "/")+1:], true
	}
	return "", false
}

func TestNoInvokeStaticFence(t *testing.T) {
	root := repoRootNoInvoke(t)
	deps := transitiveDeps(t, root)
	for _, d := range deps {
		for _, deny := range noinvokeDeniedPkgs {
			if d == deny || strings.HasPrefix(d, deny+"/") {
				t.Fatalf("framework reaches denied package %s", d)
			}
		}
	}
	// Internal closure: every miniapp-studio package in deps,
	// mapped to its source dir.
	closure := map[string]bool{}
	for _, d := range deps {
		if d == studioModule || strings.HasPrefix(d, studioModule+"/") {
			rel := strings.TrimPrefix(strings.TrimPrefix(d, studioModule), "/")
			if rel == "" {
				continue
			}
			// Nested modules are separate gates (kernel/, t1/).
			if strings.HasPrefix(rel, "kernel/") || rel == "kernel" ||
				strings.HasPrefix(rel, "t1/") || rel == "t1" {
				continue
			}
			closure[rel] = true
		}
	}
	for rel := range closure {
		pkgPath := studioModule
		if rel != "" {
			pkgPath += "/" + rel
		}
		dir := filepath.Join(root, filepath.FromSlash(rel))
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		skipGatewaySyms := (pkgPath == studioModule+"/gateway")
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			full := filepath.Join(dir, name)
			scanGoFile(t, full, func(f *ast.File) {
				if local, ok := importLocalName(f, "os/exec"); ok && local != "_" {
					if !noinvokeExecAllow[pkgPath] {
						t.Fatalf("%s/%s imports os/exec (not allowlisted)", rel, name)
					}
					if pkgPath == studioModule+"/dbenv" || pkgPath == studioModule+"/admit" {
						pinToolchainExec(t, rel, name, f, true)
					}
					if pkgPath == studioModule+"/server" {
						if name != "validate.go" {
							t.Fatalf("%s/%s imports os/exec outside validate.go", rel, name)
						}
						pinToolchainExec(t, rel, name, f, false)
					}
				}
				if skipGatewaySyms {
					// gateway defines the spawn symbols; refs
					// from OUTSIDE gateway are what the fence
					// forbids.
					return
				}
				for _, finding := range gatewaySpawnRefs(f) {
					t.Fatalf("%s/%s references gateway spawn symbol %s", rel, name, finding)
				}
			})
		}
	}
}

// gatewaySpawnRefs returns denied gateway symbol references in f
// (empty when the file uses only the sender-client surface).
func gatewaySpawnRefs(f *ast.File) []string {
	var out []string
	local, ok := importLocalName(f, studioModule+"/gateway")
	if !ok || local == "_" {
		return out
	}
	ast.Inspect(f, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != local {
			return true
		}
		if noinvokeDeniedGatewaySyms[sel.Sel.Name] {
			out = append(out, "gateway."+sel.Sel.Name)
		}
		return true
	})
	return out
}

// pinToolchainExec proves an allowlisted package's os/exec use
// cannot invoke an agent. Default rule: every
// exec.Command/CommandContext call must name the `go` binary
// as a string literal. Documented exceptions:
//   - admit/closure.go probeCgoToolchain runs `cc --version`
//     where cc is the first word of `go env CC` output with
//     a fixed argument (C-toolchain identity binding).
//   - server/validate.go runs the `docker` CLI, but ONLY
//     inside the audited helpers Available (fixed `docker
//     info` probe) and dockerRun (fixed sandbox flags +
//     pinned image + caller subcommand). Anything else —
//     any other file, func, binary, or shape — fails.
//
// Rationale: sandboxed `go build/vet/test` via a pinned
// docker invocation is infrastructure execution with
// reviewable flags, not agent invocation; confining it to
// named helpers keeps that property checkable.
// resolveImageID (W6) is the third pinned helper: fixed
// argv (`image inspect --format {{.Id}}` + the pinned
// image), no caller-controlled input, fail-closed digest
// observation — same audit properties as dockerRun.
func pinToolchainExec(t *testing.T, rel, name string, f *ast.File, allowGo bool) {
	t.Helper()
	local, ok := importLocalName(f, "os/exec")
	if !ok || local == "_" {
		return
	}
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok || id.Name != local {
				return true
			}
			if sel.Sel.Name != "Command" && sel.Sel.Name != "CommandContext" {
				return true
			}
			idx := 0
			if sel.Sel.Name == "CommandContext" {
				idx = 1
			}
			if len(call.Args) <= idx {
				t.Fatalf("%s/%s: exec.%s without binary argument", rel, name, sel.Sel.Name)
			}
			if lit, ok := call.Args[idx].(*ast.BasicLit); ok && lit.Kind == token.STRING {
				bin, _ := strconv.Unquote(lit.Value)
				if bin == "go" {
					if !allowGo {
						t.Fatalf("%s/%s: `go` exec not allowed here", rel, name)
					}
					return true
				}
				if bin == "docker" && rel == "server" && name == "validate.go" &&
					(fn.Name.Name == "Available" || fn.Name.Name == "dockerRun" || fn.Name.Name == "resolveImageID") {
					return true
				}
				t.Fatalf("%s/%s: exec binary %q outside the pinned toolchain/docker helpers", rel, name, bin)
			}
			// Non-literal binary: only the documented cgo
			// probe shape passes.
			binID, ok := call.Args[idx].(*ast.Ident)
			if !ok || binID.Name != "cc" || rel != "admit" || name != "closure.go" || fn.Name.Name != "probeCgoToolchain" {
				t.Fatalf("%s/%s: exec binary is not a string literal", rel, name)
			}
			if len(call.Args) != idx+2 {
				t.Fatalf("%s/%s: cgo probe takes exactly one argument", rel, name)
			}
			argLit, ok := call.Args[idx+1].(*ast.BasicLit)
			if !ok || argLit.Kind != token.STRING {
				t.Fatalf("%s/%s: cgo probe argument is not a literal", rel, name)
			}
			if arg, _ := strconv.Unquote(argLit.Value); arg != "--version" {
				t.Fatalf("%s/%s: cgo probe argument %q is not --version", rel, name, arg)
			}
			return true
		})
	}
}

// noinvokeToolArgs gives schema-valid arguments for every
// registered MCP tool so the runtime probe reaches handlers,
// not just schema rejection. Results may still be errors
// (unknown ids, empty catalogs); errors must not spawn either.
func noinvokeToolArgs() map[string]map[string]any {
	return map[string]map[string]any{
		"build_packet": {"build_id": "b1"}, "build_status": {"build_id": "b1"},
		"conversation_get": {"conversation_id": "c1"}, "conversation_list": {"limit": 5},
		"conversation_stream": {"conversation_id": "c1", "after_seq": 7, "limit": 3},
		"spec_get":            {"app_id": "a1"}, "artifact_status": {"conversation_id": "c1"},
		"activity_list":    {"limit": 9},
		"agent_claim_next": {}, "agent_heartbeat": {"build_id": "b1", "generation": 1},
		"agent_report_progress": {"build_id": "b1", "generation": 1, "body": "halfway"},
		"agent_submit_result":   {"build_id": "b1", "generation": 1, "digest": "sha256:x", "outcome": "completed"},
		"agent_ack_cancel":      {"build_id": "b1"}, "agent_assignment_status": {},
		"conversation_create": {"title": "t"}, "message_send": {"conversation_id": "c1", "body": "hi owner"},
		"build_create": {"conversation_id": "c1"}, "build_cancel": {"build_id": "b1"},
		"skills_list": {}, "skills_get": {"name": "probe-skill"},
		"framework_get": {}, "skill_list": {},
		"intent_submit":    {"project_id": "p1", "idempotency_key": "123e4567-e89b-42d3-a456-426614174000", "title": "t"},
		"plan_submit":      {"project_id": "p1", "idempotency_key": "123e4567-e89b-42d3-a456-426614174000", "intent_id": "i1", "intent_version": 1, "plan_markdown": "# P\n"},
		"plan_summary":     {"plan_id": "pl1"},
		"approval_request": {"project_id": "p1", "idempotency_key": "123e4567-e89b-42d3-a456-426614174000", "subject_type": "plan", "subject_digest": "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"},
		"approval_status":  {"approval_id": "a1"},
		"budget_status":    {"project_id": "p1"},
		"validate_run":     {"project_id": "p1", "idempotency_key": "123e4567-e89b-42d3-a456-426614174000", "snapshot_id": "s1"},
		"validate_details": {"run_id": "r1"},
		"pr_prepare":       {"project_id": "p1", "idempotency_key": "123e4567-e89b-42d3-a456-426614174000", "snapshot_id": "s1"},
		"deploy_request":   {"project_id": "p1", "idempotency_key": "123e4567-e89b-42d3-a456-426614174000", "environment": "production", "merge_sha": "0123456789abcdef0123456789abcdef01234567", "approval_id": "a1"},
		"handoff_get":      {"deployment_id": "d1"},
		"audit_events":     {"project_id": "p1"},
		"code_register":    {"project_id": "p1", "idempotency_key": "123e4567-e89b-42d3-a456-426614174000", "path": "app", "plan_id": "pl1", "plan_version": 1},
		"skill_get":        {"name": "probe-skill"}, "project_state": {"project_id": "p1"},
	}
}

// noinvokePinnedTotal is the registered surface size. Adding a
// tool without updating this probe fails the gate.
const noinvokePinnedTotal = 37

func childPIDs(t *testing.T) map[int]bool {
	t.Helper()
	self := os.Getpid()
	kids := map[int]bool{}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		t.Fatalf("/proc unreadable (Linux required for the spawn probe): %v", err)
	}
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		raw, err := os.ReadFile(filepath.Join("/proc", e.Name(), "stat"))
		if err != nil {
			continue
		}
		// comm may contain spaces/parens: ppid is the field after the last ')'.
		rest := string(raw[strings.LastIndex(string(raw), ")")+1:])
		fields := strings.Fields(rest)
		if len(fields) < 2 {
			continue
		}
		if ppid, err := strconv.Atoi(fields[1]); err == nil && ppid == self && pid != self {
			kids[pid] = true
		}
	}
	return kids
}

// spoolEntries snapshots the agentlaunch spool. A missing dir is
// empty; an unreadable AND unwritable dir proves job writes are
// impossible for this uid (recorded, not skipped); a writable
// dir is snapshotted and diffed after the probe.
func spoolEntries(t *testing.T) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	dir := agentlaunch.DefaultSpoolDir
	entries, err := os.ReadDir(dir)
	if err == nil {
		for _, e := range entries {
			out[e.Name()] = true
		}
		return out
	}
	if !os.IsNotExist(err) && !os.IsPermission(err) {
		t.Fatalf("spool dir: %v", err)
	}
	if os.IsNotExist(err) {
		t.Logf("spool dir %s absent: empty set", dir)
		return out
	}
	// Exists but unreadable: prove WE cannot write (else fail).
	if werr := unix.Access(dir, unix.W_OK|unix.X_OK); werr != nil {
		t.Logf("spool dir %s not writable by euid %d (%v): job writes impossible", dir, os.Geteuid(), werr)
		return out
	}
	t.Fatalf("spool dir %s unreadable but writable: refusing to probe blind", dir)
	return out
}

func TestNoInvokeRuntimeProbe(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("spawn probe needs /proc (Linux gate host)")
	}
	args := noinvokeToolArgs()
	// Every registered tool must have probe args; the pinned
	// total must match the tables (no silent additions).
	names := map[string]bool{}
	for _, def := range readTools {
		names[def.mcpName] = true
	}
	for _, def := range agentTools {
		names[def.mcpName] = true
	}
	for _, def := range ownerTools {
		names[def.mcpName] = true
	}
	names["skills_list"] = true
	names["skills_get"] = true
	for _, def := range frameworkTools {
		names[def.name] = true
	}
	for _, def := range frameworkCommands {
		names[def.name] = true
	}
	if len(names) != noinvokePinnedTotal {
		t.Fatalf("registered tools = %d, probe pins %d (update the probe deliberately)", len(names), noinvokePinnedTotal)
	}
	for n := range names {
		if _, ok := args[n]; !ok {
			t.Fatalf("tool %s has no probe args (silent skip forbidden)", n)
		}
	}

	catRoot := t.TempDir()
	writeSkill(t, catRoot, "probe-skill", "# Probe\n")
	intentStub := &stubIntentService{rec: IntentReceipt{ID: "i1", Version: 1, Digest: "d", State: "submitted"}}
	planStub := &stubPlanService{rec: PlanReceipt{ID: "pl1", Version: 1, Digest: "d", State: "proposed", Summary: "s"}, summary: "s"}
	approvalStub := &stubApprovalService{rec: ApprovalReceipt{ID: "a1", State: "pending"}, status: ApprovalStatus{ID: "a1", State: "pending"}}
	budgetStub := &stubBudgetService{data: BudgetStatusData{Envelope: true}}
	codeStub := &stubCodeService{rec: CodeReceipt{SnapshotID: "s", Digest: "d", FileCount: 1}}
	validateStub := &stubValidateService{rec: ValidateReceipt{RunID: "r", State: "passed"}, det: ValidateDetails{RunID: "r", State: "passed"}}
	prStub := &stubPrService{rec: PrReceipt{Number: 1, URL: "https://example.test/pr/1", HeadSHA: strings.Repeat("c", 40)}}
	deployStub := &stubDeployService{rec: DeployReceipt{DeploymentID: "d1", State: "recorded"}}
	handoffStub := &stubHandoffService{pkt: HandoffPacket{DeploymentID: "d1", State: "healthy"}}
	auditStub := &stubAuditService{out: AuditEvents{}}
	newAdapter := func(t *testing.T, p Principal) (*Adapter, *fakeInvoker) {
		t.Helper()
		inv := &fakeInvoker{result: map[string]any{"ok": true}}
		a, err := NewAdapter(inv, p, NewCatalog(catRoot))
		if err != nil {
			t.Fatal(err)
		}
		a.SetIntentService(intentStub)
		a.SetPlanService(planStub)
		a.SetApprovalService(approvalStub)
		a.SetBudgetService(budgetStub)
		a.SetCodeService(codeStub)
		a.SetValidateService(validateStub)
		a.SetPrService(prStub)
		a.SetDeployService(deployStub)
		a.SetHandoffService(handoffStub)
		a.SetAuditService(auditStub)
		return a, inv
	}
	readA, readInv := newAdapter(t, testPrincipal())
	workerA, workerInv := newAdapter(t, workerPrincipal())
	ownerA, ownerInv := newAdapter(t, ownerPrincipal())
	which := func(name string) *Adapter {
		for _, def := range agentTools {
			if def.mcpName == name {
				return workerA
			}
		}
		for _, def := range ownerTools {
			if def.mcpName == name {
				return ownerA
			}
		}
		for _, def := range frameworkCommands {
			if def.name == name {
				return ownerA
			}
		}
		return readA
	}

	kidsBefore := childPIDs(t)
	spoolBefore := spoolEntries(t)
	exercised := 0
	var buf bytes.Buffer
	for name := range names {
		res := callTool(t, which(name), name, args[name])
		fmt.Fprintf(&buf, "%s isError=%v; ", name, res.IsError)
		exercised++
	}
	if exercised != noinvokePinnedTotal {
		t.Fatalf("exercised %d tools, want %d", exercised, noinvokePinnedTotal)
	}
	// Depth: canonical delegations must have fired (reads 8,
	// agent 6, owner 4; skills/framework reads are
	// catalog-direct) plus the framework command reaching its
	// service. Denials-only would exercise the gate, not the
	// handlers.
	if readInv.calls != 8 || workerInv.calls != 6 || ownerInv.calls != 4 {
		t.Fatalf("delegations read=%d worker=%d owner=%d, want 8/6/4", readInv.calls, workerInv.calls, ownerInv.calls)
	}
	if intentStub.calls != 1 {
		t.Fatalf("intent delegations = %d, want 1", intentStub.calls)
	}
	if planStub.submitCalls != 1 || planStub.summaryCalls != 1 {
		t.Fatalf("plan submit/summary = %d/%d, want 1/1", planStub.submitCalls, planStub.summaryCalls)
	}
	if approvalStub.requestCalls != 1 || approvalStub.statusCalls != 1 {
		t.Fatalf("approval request/status = %d/%d, want 1/1", approvalStub.requestCalls, approvalStub.statusCalls)
	}
	if budgetStub.calls != 1 {
		t.Fatalf("budget calls = %d, want 1", budgetStub.calls)
	}
	if codeStub.calls != 1 {
		t.Fatalf("code calls = %d, want 1", codeStub.calls)
	}
	if validateStub.runCalls != 1 || validateStub.detailsCalls != 1 {
		t.Fatalf("validate run/details = %d/%d, want 1/1", validateStub.runCalls, validateStub.detailsCalls)
	}
	t.Logf("tool results: %s", buf.String())
	for pid := range childPIDs(t) {
		if !kidsBefore[pid] {
			t.Fatalf("new child process %d appeared while exercising MCP tools", pid)
		}
	}
	for e := range spoolEntries(t) {
		if !spoolBefore[e] {
			t.Fatalf("new spool entry %q written while exercising MCP tools", e)
		}
	}
	t.Logf("no-invoke runtime probe: %d tools exercised, no spawn, no spool", exercised)
}

// Negative controls: the fence must catch what it claims to catch.

// TestNoInvokeSymbolFenceCatchesFixture proves the gateway symbol
// scan detects all three denied spawn symbols in one file.
func TestNoInvokeSymbolFenceCatchesFixture(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "testdata/noinvoke/evil.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, r := range gatewaySpawnRefs(f) {
		got[r] = true
	}
	for _, want := range []string{"gateway.NewSupervisor", "gateway.Supervisor", "gateway.OpenCodeAdapter"} {
		if !got[want] {
			t.Fatalf("fixture refs = %v, missing %s", got, want)
		}
	}
}

// TestNoInvokeChildPIDDetectsKnownChild proves the runtime spawn
// sensor sees a real child of the test process.
func TestNoInvokeChildPIDDetectsKnownChild(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("spawn probe needs /proc (Linux gate host)")
	}
	before := childPIDs(t)
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	after := childPIDs(t)
	if after[cmd.Process.Pid] && !before[cmd.Process.Pid] {
		return
	}
	t.Fatalf("known child pid %d not detected (before=%v after=%v)", cmd.Process.Pid, before, after)
}
