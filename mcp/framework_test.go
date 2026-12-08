// Skeleton behavior tests: the four Phase 0 framework tools over a
// real in-memory client/server session (exact wire path), plus
// schema-parity and zero-write negatives.
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type stubProjects struct {
	calls int
	data  ProjectStateData
	err   error
}

func (s *stubProjects) ProjectState(_ context.Context, tenant, projectID string) (ProjectStateData, error) {
	s.calls++
	if s.err != nil {
		return ProjectStateData{}, s.err
	}
	d := s.data
	d.ProjectID = projectID
	return d, nil
}

func writeFixtureSkill(t *testing.T, root, name, version string) {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	meta := fmt.Sprintf(`{"name":%q,"version":%q,"description":"fixture","inputs":[],"outputs":[],"permissions":[],"acceptance":[],"risk":"low","trust":"test","placement":"repo"}`, name, version)
	if err := os.WriteFile(filepath.Join(dir, "skill.json"), []byte(meta), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# fixture\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixtureAdapter(t *testing.T) (*Adapter, *fakeInvoker, *stubProjects, string) {
	t.Helper()
	root := t.TempDir()
	writeFixtureSkill(t, root, "scaffold", "1.2.0")
	inv := &fakeInvoker{}
	a, err := NewAdapter(inv, testPrincipal(), NewCatalog(root))
	if err != nil {
		t.Fatal(err)
	}
	stub := &stubProjects{data: ProjectStateData{Workspace: "/w", Blockers: []string{}, AllowedNext: []string{"intent.submit"}}}
	a.SetProjectReader(stub)
	return a, inv, stub, root
}

func TestFrameworkToolsRegistered(t *testing.T) {
	want := map[string]bool{
		ToolFrameworkGet: false, ToolSkillList: false,
		ToolSkillGet: false, ToolProjectState: false,
		ToolPlanSummary: false, ToolApprovalStatus: false,
		ToolBudgetStatus: false, ToolValidateDetails: false,
		ToolHandoffGet: false, ToolAuditEvents: false,
	}
	if len(frameworkTools) != len(want) {
		t.Fatalf("framework table has %d tools, want %d", len(frameworkTools), len(want))
	}
	for _, def := range frameworkTools {
		if _, ok := want[def.name]; !ok {
			t.Fatalf("unexpected framework tool %q", def.name)
		}
		want[def.name] = true
	}
}

func TestFrameworkGet(t *testing.T) {
	a, _, _, _ := fixtureAdapter(t)
	res := callTool(t, a, ToolFrameworkGet, map[string]any{})
	if res.IsError {
		t.Fatalf("error: %s", resultText(t, res))
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(resultText(t, res)), &out); err != nil {
		t.Fatal(err)
	}
	if out["contract_version"] != FrameworkContractVersion {
		t.Fatalf("contract_version = %v", out["contract_version"])
	}
	for k, want := range map[string]string{"api_v3": "v3", "t1_catalogue": "v0.1.0-locked", "kernel": "v0.1.0"} {
		if out[k] != want {
			t.Errorf("%s = %v, want %s", k, out[k], want)
		}
	}
}

func TestSkillListGet(t *testing.T) {
	a, _, _, _ := fixtureAdapter(t)
	res := callTool(t, a, ToolSkillList, map[string]any{})
	if res.IsError {
		t.Fatalf("list error: %s", resultText(t, res))
	}
	var list struct {
		Skills []SkillSummary `json:"skills"`
	}
	if err := json.Unmarshal([]byte(resultText(t, res)), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Skills) != 1 || list.Skills[0].Name != "scaffold" || list.Skills[0].Version != "1.2.0" {
		t.Fatalf("list = %+v", list)
	}
	if !strings.HasPrefix(list.Skills[0].Fingerprint, "sha256:") {
		t.Fatalf("fingerprint = %q", list.Skills[0].Fingerprint)
	}
	res = callTool(t, a, ToolSkillGet, map[string]any{"name": "scaffold"})
	if res.IsError {
		t.Fatalf("get error: %s", resultText(t, res))
	}
	if !strings.Contains(resultText(t, res), "# fixture") {
		t.Fatal("skill content missing")
	}
	res = callTool(t, a, ToolSkillGet, map[string]any{"name": "nope"})
	assertEnvelope(t, res, ErrNotFound)
	res = callTool(t, a, ToolSkillGet, map[string]any{"name": "scaffold", "version": "9.9.9"})
	assertEnvelope(t, res, ErrNotFound)
}

func TestProjectState(t *testing.T) {
	a, _, stub, _ := fixtureAdapter(t)
	res := callTool(t, a, ToolProjectState, map[string]any{"project_id": "p1"})
	if res.IsError {
		t.Fatalf("error: %s", resultText(t, res))
	}
	var out ProjectStateData
	if err := json.Unmarshal([]byte(resultText(t, res)), &out); err != nil {
		t.Fatal(err)
	}
	if out.ProjectID != "p1" || out.Workspace != "/w" || len(out.AllowedNext) != 1 {
		t.Fatalf("state = %+v", out)
	}
	if stub.calls != 1 {
		t.Fatalf("reader calls = %d, want 1", stub.calls)
	}
	res = callTool(t, a, ToolProjectState, map[string]any{})
	assertEnvelope(t, res, ErrInvalid)
}

func TestProjectStateUnprovenWithoutStore(t *testing.T) {
	inv := &fakeInvoker{}
	a, err := NewAdapter(inv, testPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	res := callTool(t, a, ToolProjectState, map[string]any{"project_id": "p1"})
	assertEnvelope(t, res, ErrUnproven)
}

func TestFrameworkUnknownTool(t *testing.T) {
	a, _, _, _ := fixtureAdapter(t)
	res, err := a.callFramework(context.Background(), "nope.missing", &mcp.CallToolRequest{})
	if err != nil {
		t.Fatal(err)
	}
	assertEnvelope(t, res, ErrInvalid)
}

func assertEnvelope(t *testing.T, res *mcp.CallToolResult, want ErrorCode) {
	t.Helper()
	if !res.IsError {
		t.Fatalf("IsError=false, want error envelope %s", want)
	}
	var env ErrorEnvelope
	if err := json.Unmarshal([]byte(resultText(t, res)), &env); err != nil {
		t.Fatalf("envelope unparseable: %s", resultText(t, res))
	}
	if env.Code != want {
		t.Fatalf("code = %s, want %s (%s)", env.Code, want, env.Message)
	}
}

// TestFrameworkSchemasMirrorContract pins the advertised MCP input
// schemas to the frozen Go request structs: property names must
// equal json tags exactly (no drift in either direction).
func TestFrameworkSchemasMirrorContract(t *testing.T) {
	byName := map[string]map[string]any{}
	for _, def := range frameworkTools {
		props, _ := def.schema["properties"].(map[string]any)
		byName[def.name] = props
	}
	type requestTypes struct {
		tool string
		v    any
		req  []string
	}
	cases := []requestTypes{
		{ToolFrameworkGet, FrameworkGetRequest{}, nil},
		{ToolSkillList, SkillListRequest{}, nil},
		{ToolSkillGet, SkillGetRequest{}, []string{"name"}},
		{ToolProjectState, ProjectStateRequest{}, []string{"project_id"}},
	}
	for _, c := range cases {
		props, ok := byName[c.tool]
		if !ok {
			t.Fatalf("tool %s not in framework table", c.tool)
		}
		tags := map[string]bool{}
		rt := reflect.TypeOf(c.v)
		for i := 0; i < rt.NumField(); i++ {
			tag := strings.Split(rt.Field(i).Tag.Get("json"), ",")[0]
			if tag != "" && tag != "-" {
				tags[tag] = true
			}
		}
		if len(props) != len(tags) {
			t.Fatalf("%s: schema props %v vs struct tags %v", c.tool, keysOf(props), keysOfBool(tags))
		}
		for k := range tags {
			if _, ok := props[k]; !ok {
				t.Fatalf("%s: struct tag %q missing from schema", c.tool, k)
			}
		}
		for _, def := range frameworkTools {
			if def.name != c.tool {
				continue
			}
			var required []string
			switch r := def.schema["required"].(type) {
			case []string:
				required = r
			case nil:
			default:
				t.Fatalf("%s: required has odd shape %T", c.tool, r)
			}
			if len(required) != len(c.req) {
				t.Fatalf("%s: required %v, want %v", c.tool, required, c.req)
			}
			for i := range required {
				if required[i] != c.req[i] {
					t.Fatalf("%s: required %v, want %v", c.tool, required, c.req)
				}
			}
		}
	}
}

func keysOf(m map[string]any) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	return out
}

func keysOfBool(m map[string]bool) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	return out
}

// TestFrameworkReadsWriteNothing: invoker never touched, fixture
// bytes identical, repeated calls byte-identical.
func TestFrameworkReadsWriteNothing(t *testing.T) {
	a, inv, _, root := fixtureAdapter(t)
	before := readTree(t, root)
	r1 := resultText(t, callTool(t, a, ToolFrameworkGet, map[string]any{}))
	r2 := resultText(t, callTool(t, a, ToolFrameworkGet, map[string]any{}))
	if r1 != r2 {
		t.Fatal("framework.get not repeatable")
	}
	_ = resultText(t, callTool(t, a, ToolSkillList, map[string]any{}))
	_ = resultText(t, callTool(t, a, ToolSkillGet, map[string]any{"name": "scaffold"}))
	_ = resultText(t, callTool(t, a, ToolProjectState, map[string]any{"project_id": "p1"}))
	if inv.calls != 0 {
		t.Fatalf("invoker calls = %d, want 0 (reads must not dispatch)", inv.calls)
	}
	after := readTree(t, root)
	if before != after {
		t.Fatal("catalog bytes changed under reads")
	}
}

func readTree(t *testing.T, root string) string {
	t.Helper()
	var sb strings.Builder
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		files, err := os.ReadDir(filepath.Join(root, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			b, err := os.ReadFile(filepath.Join(root, e.Name(), f.Name()))
			if err != nil {
				t.Fatal(err)
			}
			sb.WriteString(e.Name() + "/" + f.Name() + "=" + string(b) + "\n")
		}
	}
	return sb.String()
}
