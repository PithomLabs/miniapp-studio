package generate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/gateway"
	"github.com/PithomLabs/miniapp-studio/spec"
)

func loadValidSpec(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("../spec/testdata/valid_invoice_review.json")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func testRequest() Request {
	return Request{
		Intent:    "Review invoices against purchase orders and ask before recording anything.",
		AppID:     "invoice-review",
		Owner:     "acme-workspace",
		Model:     "openrouter/test-model",
		BuildID:   "gen-test-1",
		Workspace: "ws-test",
		WorkDir:   "/tmp/gen-test",
		Timeout:   time.Minute,
	}
}

func digestOf(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func scriptSuccess(t *testing.T, f *gateway.FakeAdapter, data []byte) {
	t.Helper()
	f.RunEvents = [][]gateway.AgentEvent{{{Kind: gateway.EventProgress}, {Kind: gateway.EventDone}}}
	f.CollectFunc = func(_ string, m gateway.Manifest) ([]gateway.Artifact, error) {
		if len(m.Entries) != 1 || m.Entries[0].Path != SpecArtifactPath || m.Entries[0].Kind != SpecArtifactKind {
			t.Fatalf("manifest = %+v, want single %s/%s", m.Entries, SpecArtifactPath, SpecArtifactKind)
		}
		return []gateway.Artifact{{Path: SpecArtifactPath, Kind: SpecArtifactKind, Digest: digestOf(data), Size: int64(len(data)), Data: data}}, nil
	}
}

func TestGenerateSuccess(t *testing.T) {
	f := gateway.NewFakeAdapter()
	data := loadValidSpec(t)
	scriptSuccess(t, f, data)
	res, err := Generate(context.Background(), f, testRequest())
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if res.Spec.App.ID != "invoice-review" || res.Events != 2 {
		t.Fatalf("result = %+v", res)
	}
	// Provenance is Studio-stamped, never agent-supplied.
	p := res.Spec.Metadata.Provenance
	if p.Generator != GeneratorVersion || p.Model != "openrouter/test-model" || p.CreatedAt == "" {
		t.Fatalf("provenance = %+v", p)
	}
	want, err := spec.ContentHash(res.Spec)
	if err != nil || want != res.Digest {
		t.Fatalf("digest = %q, recomputed %q, %v", res.Digest, want, err)
	}
	// Assignment carries the pinned model and generator identity.
	if len(f.Starts) != 1 {
		t.Fatalf("starts = %d", len(f.Starts))
	}
	st := f.Starts[0]
	if st.Model != "openrouter/test-model" || st.AgentName != GeneratorVersion || st.TenantID != "acme-workspace" {
		t.Fatalf("assignment = %+v", st)
	}
	if !strings.Contains(st.Prompt, "miniappspec/v1") || !strings.Contains(st.Prompt, "Review invoices") {
		t.Fatalf("prompt missing schema/intent: %q", st.Prompt)
	}
	if len(res.PromptHash) != 64 {
		t.Fatalf("prompt hash = %q", res.PromptHash)
	}
}

func TestGenerateRedactsIntentSecrets(t *testing.T) {
	f := gateway.NewFakeAdapter()
	scriptSuccess(t, f, loadValidSpec(t))
	req := testRequest()
	req.Intent = "Check invoices with key sk-live-ABCDEFGHIJKLMNOPQRSTUVWX please."
	if _, err := Generate(context.Background(), f, req); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	prompt := f.Starts[0].Prompt
	if strings.Contains(prompt, "sk-live-") {
		t.Fatalf("prompt leaks credential span: %q", prompt)
	}
	if !strings.Contains(prompt, "[REDACTED]") {
		t.Fatalf("prompt missing redaction marker: %q", prompt)
	}
}

func TestGenerateRejectsInvalidSpec(t *testing.T) {
	f := gateway.NewFakeAdapter()
	bad := []byte(`{"app": {"id": "x"}}`)
	f.RunEvents = [][]gateway.AgentEvent{{{Kind: gateway.EventDone}}}
	f.CollectFunc = func(_ string, _ gateway.Manifest) ([]gateway.Artifact, error) {
		return []gateway.Artifact{{Path: SpecArtifactPath, Kind: SpecArtifactKind, Digest: digestOf(bad), Size: int64(len(bad)), Data: bad}}, nil
	}
	_, err := Generate(context.Background(), f, testRequest())
	var ge *GenerateError
	if !errors.As(err, &ge) || ge.Code != ErrInvalidSpec || len(ge.SpecErrs) == 0 {
		t.Fatalf("err = %v", err)
	}
}

func TestGenerateRejectsIdentityMismatch(t *testing.T) {
	for _, tc := range []struct{ name, app, owner string }{
		{"app", "other-app", "acme-workspace"},
		{"owner", "invoice-review", "other-tenant"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := gateway.NewFakeAdapter()
			scriptSuccess(t, f, loadValidSpec(t))
			req := testRequest()
			req.AppID, req.Owner = tc.app, tc.owner
			_, err := Generate(context.Background(), f, req)
			var ge *GenerateError
			if !errors.As(err, &ge) || ge.Code != ErrInvalidSpec {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestGenerateAgentFailed(t *testing.T) {
	f := gateway.NewFakeAdapter()
	f.RunEvents = [][]gateway.AgentEvent{{{Kind: gateway.EventFailed, Text: "boom"}}}
	_, err := Generate(context.Background(), f, testRequest())
	var ge *GenerateError
	if !errors.As(err, &ge) || ge.Code != ErrAgentFailed || !strings.Contains(ge.Message, "boom") {
		t.Fatalf("err = %v", err)
	}
}

func TestGenerateAmbiguousCancels(t *testing.T) {
	f := gateway.NewFakeAdapter()
	f.RunEvents = [][]gateway.AgentEvent{{{Kind: gateway.EventQuestion, Text: "which folder?",
		Question: &gateway.QuestionDrop{Body: "which folder?"}}}}
	_, err := Generate(context.Background(), f, testRequest())
	var ge *GenerateError
	if !errors.As(err, &ge) || ge.Code != ErrAmbiguous || ge.Question != "which folder?" {
		t.Fatalf("err = %v", err)
	}
	if len(f.Cancels) != 1 {
		t.Fatalf("cancels = %v, want session cancelled", f.Cancels)
	}
}

func TestGenerateEndedWithoutDone(t *testing.T) {
	f := gateway.NewFakeAdapter() // exhausted script: channel closes, no events
	_, err := Generate(context.Background(), f, testRequest())
	var ge *GenerateError
	if !errors.As(err, &ge) || ge.Code != ErrAgentFailed {
		t.Fatalf("err = %v", err)
	}
}

func TestGenerateCollectRefusals(t *testing.T) {
	data := loadValidSpec(t)
	cases := []struct {
		name string
		arts []gateway.Artifact
	}{
		{"zero", nil},
		{"two", []gateway.Artifact{
			{Path: SpecArtifactPath, Kind: SpecArtifactKind, Digest: digestOf(data), Size: int64(len(data)), Data: data},
			{Path: "extra.go", Kind: "code", Digest: "sha256:x", Size: 1, Data: []byte("x")},
		}},
		{"wrong path", []gateway.Artifact{
			{Path: "other.json", Kind: SpecArtifactKind, Digest: digestOf(data), Size: int64(len(data)), Data: data},
		}},
		{"digest mismatch", []gateway.Artifact{
			{Path: SpecArtifactPath, Kind: SpecArtifactKind, Digest: "sha256:" + strings.Repeat("0", 64), Size: int64(len(data)), Data: data},
		}},
		{"oversize", []gateway.Artifact{
			{Path: SpecArtifactPath, Kind: SpecArtifactKind, Digest: digestOf(data), Size: spec.MaxSpecBytes + 1, Data: data},
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := gateway.NewFakeAdapter()
			f.RunEvents = [][]gateway.AgentEvent{{{Kind: gateway.EventDone}}}
			f.CollectFunc = func(_ string, _ gateway.Manifest) ([]gateway.Artifact, error) { return c.arts, nil }
			_, err := Generate(context.Background(), f, testRequest())
			var ge *GenerateError
			if !errors.As(err, &ge) || ge.Code != ErrCollect {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

// blockingAgent never emits; the timeout must fire and cancel.
type blockingAgent struct{ cancelled chan string }

func (b *blockingAgent) Start(_ context.Context, _ gateway.BuildAssignment) (string, <-chan gateway.AgentEvent, error) {
	return "sess-block", make(chan gateway.AgentEvent), nil
}
func (b *blockingAgent) Collect(_ context.Context, _ string, _ gateway.Manifest) ([]gateway.Artifact, error) {
	return nil, errors.New("unreachable")
}
func (b *blockingAgent) Cancel(_ context.Context, ref string) error { b.cancelled <- ref; return nil }

func TestGenerateTimeoutCancels(t *testing.T) {
	ag := &blockingAgent{cancelled: make(chan string, 1)}
	req := testRequest()
	req.Timeout = 20 * time.Millisecond
	_, err := Generate(context.Background(), ag, req)
	var ge *GenerateError
	if !errors.As(err, &ge) || ge.Code != ErrTimeout {
		t.Fatalf("err = %v", err)
	}
	select {
	case ref := <-ag.cancelled:
		if ref != "sess-block" {
			t.Fatalf("cancelled %q", ref)
		}
	default:
		t.Fatal("session not cancelled on timeout")
	}
}

func TestGenerateCanceledDistinct(t *testing.T) {
	ag := &blockingAgent{cancelled: make(chan string, 1)}
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, err := Generate(ctx, ag, testRequest()); done <- err }()
	stop()
	err := <-done
	var ge *GenerateError
	if !errors.As(err, &ge) || ge.Code != ErrCanceled {
		t.Fatalf("err = %v, want canceled", err)
	}
}

func TestGenerateRequestValidation(t *testing.T) {
	base := testRequest()
	cases := []struct {
		name string
		mut  func(*Request)
	}{
		{"empty intent", func(r *Request) { r.Intent = "  " }},
		{"oversize intent", func(r *Request) { r.Intent = strings.Repeat("x", MaxIntentBytes+1) }},
		{"no app", func(r *Request) { r.AppID = "" }},
		{"no owner", func(r *Request) { r.Owner = "" }},
		{"no model", func(r *Request) { r.Model = "" }},
		{"no build", func(r *Request) { r.BuildID = "" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := base
			c.mut(&req)
			_, err := Generate(context.Background(), gateway.NewFakeAdapter(), req)
			var ge *GenerateError
			if !errors.As(err, &ge) || ge.Code != ErrInvalidRequest {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

// TestSkeletonValidates proves the embedded prompt example passes the
// real validator — the few-shot shape can never drift from it.
func TestSkeletonValidates(t *testing.T) {
	if _, errs := spec.Validate([]byte(PromptSkeleton)); len(errs) != 0 {
		t.Fatalf("skeleton invalid: %v", errs)
	}
	if !strings.Contains(BuildPrompt(testRequest()), PromptSkeleton) {
		t.Fatal("prompt does not embed the skeleton")
	}
	// The spec package's minimal fixture is the same document: one
	// canonical minimal shape, pinned on both sides.
	raw, err := os.ReadFile(filepath.Join("..", "spec", "testdata", "valid_minimal.json"))
	if err != nil {
		t.Fatal(err)
	}
	var a, b any
	if err := json.Unmarshal([]byte(PromptSkeleton), &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &b); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatal("PromptSkeleton drifted from spec/testdata/valid_minimal.json")
	}
}

// TestBuildCorrectionPrompt pins the correction contract: every
// diagnostic verbatim (code+path+message), the full prior artifact,
// the complete-replacement order, and bounded growth past the cap.
func TestBuildCorrectionPrompt(t *testing.T) {
	req := testRequest()
	prior := []byte(`{"top":"wrong"}`)
	errs := []spec.Error{
		{Code: spec.ESchema, Path: "$.top", Message: "unknown field"},
		{Code: spec.ESchemaVersion, Path: "metadata.schemaVersion", Message: "missing"},
	}
	p := BuildCorrectionPrompt(req, prior, errs, 1, []byte(`{"$defs":"schema-stub"}`))
	for _, want := range []string{
		"COMPLETE corrected miniappspec.json",
		"Do not explain, diff, or patch",
		"Correction turn 1",
		req.AppID, req.Owner,
		"E_SCHEMA: $.top: unknown field",
		`{"top":"wrong"}`,
		"Machine-readable contract",
		`"schema-stub"`,
	} {
		if !strings.Contains(p, want) {
			t.Fatalf("correction prompt missing %q:\n%s", want, p)
		}
	}
	// Cap: 20 diagnostics collapse to 12 + overflow line.
	var many []spec.Error
	for i := 0; i < 20; i++ {
		many = append(many, spec.Error{Code: spec.EWorkflow, Path: "w", Message: "m"})
	}
	p2 := BuildCorrectionPrompt(req, prior, many, 2, nil)
	if strings.Count(p2, "E_WORKFLOW") != MaxCorrectionDiagnostics {
		t.Fatal("diagnostic cap not enforced")
	}
	if !strings.Contains(p2, "...and 8 more") {
		t.Fatal("overflow line missing")
	}
	if strings.Contains(p2, "Machine-readable contract") {
		t.Fatal("nil schema still emitted a contract section")
	}
}

func TestPromptDeterministic(t *testing.T) {
	a, b := BuildPrompt(testRequest()), BuildPrompt(testRequest())
	if a != b {
		t.Fatal("prompt not deterministic")
	}
	sum := sha256.Sum256([]byte(a))
	if hex.EncodeToString(sum[:]) == "" {
		t.Fatal("empty prompt hash input")
	}
}

// TestPromptSchemaVersionExact is the Step 1 Defect-C regression: the
// prompt must name the exact metadata.schemaVersion field and value
// (spec.SchemaVersion constant, no drift). The old "Schema:
// miniappspec/v1." wording made the model emit a top-level "schema"
// field that strict decoding rejects.
func TestPromptSchemaVersionExact(t *testing.T) {
	p := BuildPrompt(testRequest())
	want := `Set metadata.schemaVersion to exactly "` + spec.SchemaVersion + `". There is no top-level "schema" field.`
	if !strings.Contains(p, want) {
		t.Fatalf("prompt missing exact schema instruction:\n%s", p)
	}
	for _, key := range []string{
		"Write exactly one file, miniappspec.json, into the current working directory using your file-writing tools",
		"the file is the deliverable",
		"Top-level keys, exactly: app, ui, policies, fixtures, metadata",
		"data, capabilities, workflows, business, presentation (optional",
		"no \"id\", no \"name\", no \"version\", no \"inputs\", no \"transform\", no \"schema\"",
		"capabilities.operations[] with exactly: id, connection, method",
		"Method/effect live ONLY there",
		"connector-read: operation, path",
		"Steps never carry method, effect, or connection",
		"operation names a capabilities.operations[] id",
		"must name a prior step's output",
		"input is ALWAYS a JSON object mapping names to references (never a bare string)",
		"output is ALWAYS a plain identifier string (never an object)",
		"Copy the skeleton's keys exactly and add nothing",
		"There is no top-level \"inputs\" key",
		"workflows[].inputs as [{name, kind}]",
		"segment, scoped-name, integer-id",
		"Unknown fields are rejected EVERYWHERE",
	} {
		if !strings.Contains(p, key) {
			t.Fatalf("prompt missing top-level shape pin %q:\n%s", key, p)
		}
	}
}
