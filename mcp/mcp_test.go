package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/PithomLabs/miniapp-studio/tools"
)

// fakeInvoker records delegation for assertions.
type fakeInvoker struct {
	tenant string
	tool   string
	input  any
	key    string
	calls  int
	result map[string]any
	err    error
}

func (f *fakeInvoker) Invoke(_ context.Context, tenant, tool string, input any, key string) (map[string]any, error) {
	f.tenant, f.tool, f.input, f.key = tenant, tool, input, key
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.result, nil
}

func testPrincipal() Principal {
	return Principal{Tenant: "t-mcp-a", Class: ClassTenantRead, Label: "test"}
}

func testAdapter(t *testing.T, inv *fakeInvoker) *Adapter {
	t.Helper()
	a, err := NewAdapter(inv, testPrincipal(), NewCatalog(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func writeKeysFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "keys.json")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func hashKey(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func TestAuthAcceptsListedKey(t *testing.T) {
	p := writeKeysFile(t, `{"keys":[{"key_sha256":"`+hashKey("k1")+`","tenant":"t-a","class":"tenant-read","label":"l1"}]}`)
	ring, err := LoadKeysFile(p)
	if err != nil {
		t.Fatal(err)
	}
	princ, err := ring.Authenticate("k1")
	if err != nil {
		t.Fatal(err)
	}
	if princ.Tenant != "t-a" || princ.Class != ClassTenantRead || princ.Label != "l1" {
		t.Fatalf("principal = %+v", princ)
	}
}

func TestAuthDenials(t *testing.T) {
	p := writeKeysFile(t, `{"keys":[
		{"key_sha256":"`+hashKey("good")+`","tenant":"t-a","class":"tenant-read"},
		{"key_sha256":"`+hashKey("owner")+`","tenant":"t-a","class":"owner-control"},
		{"key_sha256":"`+hashKey("worker")+`","tenant":"t-a","class":"agent-worker"}]}`)
	ring, err := LoadKeysFile(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		raw  string
		want string
	}{
		{"unknown", "nope", "unauthenticated"},
		{"empty", "", "unauthenticated"},
		{"wrong-case", "GOOD", "unauthenticated"},
		{"owner-class", "owner", "not enabled"},
		{"worker-class", "worker", "not enabled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ring.Authenticate(tc.raw)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
			if strings.Contains(err.Error(), tc.raw) && tc.raw != "" {
				t.Fatalf("credential echoed in error: %v", err)
			}
		})
	}
}

func TestKeysFileValidation(t *testing.T) {
	h := hashKey("k")
	goodEntry := `{"key_sha256":"` + h + `","tenant":"t","class":"tenant-read"}`
	for _, tc := range []struct {
		name    string
		content string
	}{
		{"not-json", `{"keys": [`},
		{"unknown-field", `{"keys":[` + goodEntry + `],"extra":1}`},
		{"empty-list", `{"keys":[]}`},
		{"bad-hex", `{"keys":[{"key_sha256":"zz","tenant":"t","class":"tenant-read"}]}`},
		{"short-hex", `{"keys":[{"key_sha256":"abcd","tenant":"t","class":"tenant-read"}]}`},
		{"dup-hash", `{"keys":[` + goodEntry + `,` + goodEntry + `]}`},
		{"empty-tenant", `{"keys":[{"key_sha256":"` + h + `","tenant":"","class":"tenant-read"}]}`},
		{"unknown-class", `{"keys":[{"key_sha256":"` + h + `","tenant":"t","class":"root"}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := LoadKeysFile(writeKeysFile(t, tc.content)); err == nil {
				t.Fatalf("%s accepted", tc.name)
			}
		})
	}
}

func TestKeysFilePermsRefused(t *testing.T) {
	p := filepath.Join(t.TempDir(), "keys.json")
	if err := os.WriteFile(p, []byte(`{"keys":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadKeysFile(p); err == nil {
		t.Fatal("world-readable keys file accepted")
	}
}

func TestKeysFileMissing(t *testing.T) {
	if _, err := LoadKeysFile(filepath.Join(t.TempDir(), "absent.json")); err == nil {
		t.Fatal("missing keys file accepted")
	}
	if _, err := LoadKeysFile(""); err == nil {
		t.Fatal("empty keys path accepted")
	}
}

func TestResolveCredentialMatrix(t *testing.T) {
	secret := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(secret, []byte("  filekey\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvKeyFile, secret)
	t.Setenv(EnvKey, "")
	got, err := ResolveCredential()
	if err != nil || got != "filekey" {
		t.Fatalf("file = %q, %v", got, err)
	}

	t.Setenv(EnvKeyFile, filepath.Join(t.TempDir(), "absent"))
	t.Setenv(EnvKey, "")
	if _, err := ResolveCredential(); err == nil {
		t.Fatal("absent key file accepted")
	}

	os.Unsetenv(EnvKeyFile)
	t.Setenv(EnvKey, "envkey")
	got, err = ResolveCredential()
	if err != nil || got != "envkey" {
		t.Fatalf("env = %q, %v", got, err)
	}

	t.Setenv(EnvKeyFile, secret)
	t.Setenv(EnvKey, "envkey")
	if _, err := ResolveCredential(); err == nil {
		t.Fatal("both credential sources accepted")
	}

	os.Unsetenv(EnvKeyFile)
	t.Setenv(EnvKey, "")
	if _, err := ResolveCredential(); err == nil {
		t.Fatal("no credential source accepted")
	}
}

func TestNewAdapterDeniesWrongClass(t *testing.T) {
	inv := &fakeInvoker{}
	if _, err := NewAdapter(nil, testPrincipal(), nil); err == nil {
		t.Fatal("nil invoker accepted")
	}
	bad := testPrincipal()
	bad.Tenant = ""
	if _, err := NewAdapter(inv, bad, nil); err == nil {
		t.Fatal("empty tenant accepted")
	}
	for _, class := range []string{ClassOwnerControl, ClassAgentWorker, "root", ""} {
		bad := testPrincipal()
		bad.Class = class
		if _, err := NewAdapter(inv, bad, nil); err == nil {
			t.Fatalf("class %q accepted", class)
		}
	}
}

func TestStrictDecode(t *testing.T) {
	var out map[string]any
	if err := strictDecode(json.RawMessage(`{"a":1}`), &out); err != nil {
		t.Fatalf("valid rejected: %v", err)
	}
	var st struct {
		A int `json:"a"`
	}
	if err := strictDecode(json.RawMessage(`{"a":1,"b":2}`), &st); err == nil {
		t.Fatal("unknown field accepted")
	}
	if err := strictDecode(json.RawMessage(`{"a":1} {"a":2}`), &st); err == nil {
		t.Fatal("trailing data accepted")
	}
	if err := strictDecode(json.RawMessage(`not json`), &st); err == nil {
		t.Fatal("malformed accepted")
	}
	if err := strictDecode(nil, &st); err != nil {
		t.Fatalf("empty rejected: %v", err)
	}
}

// callTool drives one MCP tool through a real in-memory client/server
// session: the exact wire path real clients use, minus the process.
func callTool(t *testing.T, a *Adapter, name string, args any) *mcp.CallToolResult {
	t.Helper()
	ctx := context.Background()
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
	defer cs.Close()
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func resultText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if len(res.Content) != 1 {
		t.Fatalf("content parts = %d", len(res.Content))
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content type %T", res.Content[0])
	}
	return tc.Text
}

func TestEveryReadDelegatesWithServerTenant(t *testing.T) {
	cases := []struct {
		mcpName   string
		canonical string
		args      map[string]any
	}{
		{"build_packet", tools.ToolBuildPacket, map[string]any{"build_id": "b1"}},
		{"build_status", tools.ToolBuildStatus, map[string]any{"build_id": "b1"}},
		{"conversation_get", tools.ToolConversationGet, map[string]any{"conversation_id": "c1"}},
		{"conversation_list", tools.ToolConversationList, map[string]any{"limit": 5}},
		{"conversation_stream", tools.ToolConversationStream, map[string]any{"conversation_id": "c1", "after_seq": 7, "limit": 3}},
		{"spec_get", tools.ToolSpecGet, map[string]any{"app_id": "a1"}},
		{"artifact_status", tools.ToolArtifactStatus, map[string]any{"conversation_id": "c1"}},
		{"activity_list", tools.ToolActivityList, map[string]any{"limit": 9}},
	}
	for _, tc := range cases {
		t.Run(tc.mcpName, func(t *testing.T) {
			inv := &fakeInvoker{result: map[string]any{"ok": true}}
			res := callTool(t, testAdapter(t, inv), tc.mcpName, tc.args)
			if res.IsError {
				t.Fatalf("isError: %s", resultText(t, res))
			}
			if inv.calls != 1 {
				t.Fatalf("invocations = %d", inv.calls)
			}
			if inv.tenant != "t-mcp-a" {
				t.Fatalf("tenant = %q (must be server-derived)", inv.tenant)
			}
			if inv.tool != tc.canonical {
				t.Fatalf("tool = %q, want %q", inv.tool, tc.canonical)
			}
			if inv.key == "" {
				t.Fatal("empty idempotency key")
			}
			got, ok := inv.input.(map[string]any)
			if !ok {
				t.Fatalf("input type %T", inv.input)
			}
			for k, v := range tc.args {
				// JSON round trip: compare by re-encoded form.
				wantRaw, _ := json.Marshal(v)
				gotRaw, _ := json.Marshal(got[k])
				if string(gotRaw) != string(wantRaw) {
					t.Fatalf("input[%s] = %s, want %s", k, gotRaw, wantRaw)
				}
			}
			// Passthrough is byte-loyal: the adapter adds nothing.
			var decoded map[string]any
			if err := json.Unmarshal([]byte(resultText(t, res)), &decoded); err != nil {
				t.Fatal(err)
			}
			if decoded["ok"] != true || len(decoded) != 1 {
				t.Fatalf("shaped output = %v", decoded)
			}
		})
	}
}

func TestCallerTenantIsIgnored(t *testing.T) {
	inv := &fakeInvoker{result: map[string]any{}}
	// A tenant field is not in any canonical schema: strict decode
	// rejects it before delegation is even attempted.
	res := callTool(t, testAdapter(t, inv), "build_status",
		map[string]any{"build_id": "b1", "tenant": "t-evil"})
	if !res.IsError {
		t.Fatal("caller tenant accepted")
	}
	if inv.calls != 0 {
		t.Fatal("rejected input still delegated")
	}
}

func TestToolErrorsAreSafe(t *testing.T) {
	// Canonical failure surfaces with tool context, no input excerpt.
	fail := &fakeInvoker{err: errTestCanonical}
	res := callTool(t, testAdapter(t, fail), "build_status", map[string]any{"build_id": "b1"})
	if !res.IsError {
		t.Fatal("canonical failure not surfaced as tool error")
	}
	text := resultText(t, res)
	if !strings.Contains(text, tools.ToolBuildStatus) {
		t.Fatalf("missing tool context: %q", text)
	}
	if strings.Contains(text, "b1") {
		t.Fatalf("input excerpt leaked: %q", text)
	}
	// Malformed input is a fixed string.
	res = callTool(t, testAdapter(t, &fakeInvoker{result: map[string]any{}}), "build_status",
		map[string]any{"build_id": "b1", "zzz": 1})
	if !res.IsError || resultText(t, res) != "mcp: invalid arguments" {
		t.Fatalf("got %v", resultText(t, res))
	}
}

type testError string

func (e testError) Error() string { return string(e) }

const errTestCanonical = testError("studio: not found")

func TestToolSchemasMatchCanonical(t *testing.T) {
	ctx := context.Background()
	a := testAdapter(t, &fakeInvoker{})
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
	defer cs.Close()
	listed, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	// 8 canonical reads + skills_list + skills_get.
	if len(listed.Tools) != 10 {
		t.Fatalf("tools = %d, want 10", len(listed.Tools))
	}
	seen := map[string]bool{}
	for _, tl := range listed.Tools {
		seen[tl.Name] = true
	}
	for _, mcpName := range []string{"build_packet", "build_status", "conversation_get",
		"conversation_list", "conversation_stream", "spec_get", "artifact_status",
		"activity_list", "skills_list", "skills_get"} {
		if !seen[mcpName] {
			t.Fatalf("missing tool %s (have %v)", mcpName, seen)
		}
	}
	for _, def := range readTools {
		var found bool
		for _, tl := range listed.Tools {
			if tl.Name != def.mcpName {
				continue
			}
			found = true
			var schMap map[string]any
			raw, err := json.Marshal(tl.InputSchema)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(raw, &schMap); err != nil {
				t.Fatal(err)
			}
			want, ok := tools.InputSchema(def.canonical)
			if !ok {
				t.Fatalf("no canonical schema for %s", def.canonical)
			}
			var wantMap map[string]any
			if err := json.Unmarshal(want, &wantMap); err != nil {
				t.Fatal(err)
			}
			wantJSON, _ := json.Marshal(wantMap)
			gotJSON, _ := json.Marshal(schMap)
			if string(wantJSON) != string(gotJSON) {
				t.Fatalf("schema drift for %s:\ncanonical: %s\nmcp: %s", def.mcpName, wantJSON, gotJSON)
			}
		}
		if !found {
			t.Fatalf("tool %s not listed", def.mcpName)
		}
	}
}

func TestMissingRequiredKeyRefused(t *testing.T) {
	inv := &fakeInvoker{result: map[string]any{}}
	res := callTool(t, testAdapter(t, inv), "build_status", map[string]any{})
	if !res.IsError {
		t.Fatal("missing build_id accepted")
	}
	if inv.calls != 0 {
		t.Fatal("rejected input still delegated")
	}
}

func TestUnknownToolRefused(t *testing.T) {
	ctx := context.Background()
	a := testAdapter(t, &fakeInvoker{})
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
	defer cs.Close()
	// No mutation/approval/deploy surface exists to call.
	for _, name := range []string{"message_send", "build_cancel", "question_answer", "artifact_decide", "deploy_provision", "spec_save"} {
		_, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name})
		if err == nil {
			t.Fatalf("tool %s callable", name)
		}
	}
}
