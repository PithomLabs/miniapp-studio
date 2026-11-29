package wizard

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/gateway"
)

func loadValidSpec(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("../spec/testdata/valid_invoice_review.json")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func scriptDone(t *testing.T, f *gateway.FakeAdapter, n int) {
	t.Helper()
	data := loadValidSpec(t)
	sum := sha256.Sum256(data)
	for i := 0; i < n; i++ {
		f.RunEvents = append(f.RunEvents, []gateway.AgentEvent{{Kind: gateway.EventDone}})
	}
	f.CollectFunc = func(_ string, _ gateway.Manifest) ([]gateway.Artifact, error) {
		return []gateway.Artifact{{
			Path: "miniappspec.json", Kind: "miniappspec",
			Digest: "sha256:" + hex.EncodeToString(sum[:]),
			Size:   int64(len(data)), Data: data,
		}}, nil
	}
}

func testConfig(f *gateway.FakeAdapter, root string) Config {
	return Config{
		Agent: f, Interactive: true,
		AppID: "invoice-review", Owner: "acme-workspace",
		Model: "openrouter/test-model", WorkRoot: root, BuildID: "wiz-test",
	}
}

func TestWizardHappyPath(t *testing.T) {
	f := gateway.NewFakeAdapter()
	scriptDone(t, f, 1)
	root := t.TempDir()
	var out bytes.Buffer
	got, err := Run(context.Background(), strings.NewReader("Review my invoices\n\nYes\n"), &out, testConfig(f, root))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got.Rounds != 1 || got.Digest == "" || got.PromptHash == "" {
		t.Fatalf("outcome = %+v", got)
	}
	for _, name := range []string{"intent.md", "miniappspec.json"} {
		p := filepath.Join(got.Dir, name)
		raw, err := os.ReadFile(p)
		if err != nil || len(raw) == 0 {
			t.Fatalf("%s: %v", name, err)
		}
		fi, _ := os.Stat(p)
		if fi.Mode().Perm() != 0o600 {
			t.Fatalf("%s perm = %o, want 600", name, fi.Mode().Perm())
		}
	}
	if !strings.Contains(out.String(), "Review invoices against purchase orders") {
		t.Fatalf("transcript missing capability title:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "Next: studio app validate invoice-review") {
		t.Fatalf("transcript missing handoff:\n%s", out.String())
	}
}

func TestWizardClarifyThenSuccess(t *testing.T) {
	f := gateway.NewFakeAdapter()
	scriptDone(t, f, 1)
	f.RunEvents = append([][]gateway.AgentEvent{{{Kind: gateway.EventQuestion, Text: "which folder?"}}}, f.RunEvents...)
	root := t.TempDir()
	var out bytes.Buffer
	in := "Review my invoices\n\ninvoices-2026\nYES\n"
	got, err := Run(context.Background(), strings.NewReader(in), &out, testConfig(f, root))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got.Rounds != 2 {
		t.Fatalf("rounds = %d, want 2", got.Rounds)
	}
	raw, _ := os.ReadFile(filepath.Join(got.Dir, "intent.md"))
	if !strings.Contains(string(raw), "Clarification: which folder? / invoices-2026") {
		t.Fatalf("intent.md = %q", raw)
	}
	if !strings.Contains(out.String(), "which folder?") {
		t.Fatalf("transcript missing question:\n%s", out.String())
	}
}

func TestWizardClarifyExhausted(t *testing.T) {
	f := gateway.NewFakeAdapter()
	scriptDone(t, f, 0)
	for i := 0; i < 5; i++ {
		f.RunEvents = append(f.RunEvents, []gateway.AgentEvent{{Kind: gateway.EventQuestion, Text: "q?"}})
	}
	var out bytes.Buffer
	in := "Do things\n\na1\na2\na3\na4\n"
	_, err := Run(context.Background(), strings.NewReader(in), &out, testConfig(f, t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("err = %v, want ambiguous exhaustion", err)
	}
}

func TestWizardConfirmNoRegenerates(t *testing.T) {
	f := gateway.NewFakeAdapter()
	scriptDone(t, f, 2)
	root := t.TempDir()
	var out bytes.Buffer
	in := "Review my invoices\n\nno\nAlso match purchase orders\nyes\n"
	got, err := Run(context.Background(), strings.NewReader(in), &out, testConfig(f, root))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got.Rounds != 2 {
		t.Fatalf("rounds = %d, want 2", got.Rounds)
	}
	raw, _ := os.ReadFile(filepath.Join(got.Dir, "intent.md"))
	if !strings.Contains(string(raw), "Revision: Also match purchase orders") {
		t.Fatalf("intent.md = %q", raw)
	}
}

func TestWizardHeadlessAmbiguous(t *testing.T) {
	f := gateway.NewFakeAdapter()
	scriptDone(t, f, 0)
	f.RunEvents = [][]gateway.AgentEvent{{{Kind: gateway.EventQuestion, Text: "which folder?"}}}
	cfg := testConfig(f, t.TempDir())
	cfg.Interactive = false
	cfg.Intent = "Review my invoices"
	var out bytes.Buffer
	_, err := Run(context.Background(), strings.NewReader(""), &out, cfg)
	var ni *NeedsInputError
	if !errors.As(err, &ni) || ni.Question != "which folder?" {
		t.Fatalf("err = %v", err)
	}
}

// TestWizardTranscriptLeakFree is the D9 OPS proof at the conversation
// level: the full interactive transcript names zero primitives.
func TestWizardTranscriptLeakFree(t *testing.T) {
	f := gateway.NewFakeAdapter()
	scriptDone(t, f, 1)
	var out bytes.Buffer
	_, err := Run(context.Background(),
		strings.NewReader("Review my invoices\n\nYes\n"), &out, testConfig(f, t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, leak := range []string{
		"documents.invoice.read", "purchasing.order.match",
		"conn_box_001", "conn_custom_po", "/files", "/orders",
		"compare", "check", "manual", "connector-operation",
		"transform", "condition", "trigger", "executionClass",
		"effectRisk", "trustMode", "placement", "sha256",
		"provenance", "miniappspec",
	} {
		if strings.Contains(got, leak) {
			t.Fatalf("transcript leaks %q:\n%s", leak, got)
		}
	}
}

func TestWizardRefusesOverwrite(t *testing.T) {
	f := gateway.NewFakeAdapter()
	scriptDone(t, f, 1)
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "invoice-review"), 0o700); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	_, err := Run(context.Background(), strings.NewReader("x\n\nyes\n"), &out, testConfig(f, root))
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("err = %v", err)
	}
}

func TestWizardRejectsBadAppID(t *testing.T) {
	for _, id := range []string{"../evil", "/abs", "HasCaps", "has space", ""} {
		f := gateway.NewFakeAdapter()
		scriptDone(t, f, 1)
		cfg := testConfig(f, t.TempDir())
		cfg.AppID = id
		var out bytes.Buffer
		_, err := Run(context.Background(), strings.NewReader("x\n\nyes\n"), &out, cfg)
		if err == nil {
			t.Fatalf("appID %q accepted", id)
		}
	}
}

func TestWizardEOFailsClosed(t *testing.T) {
	f := gateway.NewFakeAdapter()
	var out bytes.Buffer
	_, err := Run(context.Background(), strings.NewReader(""), &out, testConfig(f, t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "input ended") {
		t.Fatalf("err = %v, want fail-closed EOF", err)
	}
}

func TestWizardRejectsEmptyAnswer(t *testing.T) {
	f := gateway.NewFakeAdapter()
	var out bytes.Buffer
	// Blank line immediately: no intent to work with.
	_, err := Run(context.Background(), strings.NewReader("\n"), &out, testConfig(f, t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "empty answer") {
		t.Fatalf("err = %v, want empty-answer refusal", err)
	}
}

func TestWizardRequiresConfig(t *testing.T) {
	var out bytes.Buffer
	if _, err := Run(context.Background(), strings.NewReader(""), &out, Config{}); err == nil {
		t.Fatal("nil agent accepted")
	}
	f := gateway.NewFakeAdapter()
	cfg := testConfig(f, t.TempDir())
	cfg.Model = ""
	if _, err := Run(context.Background(), strings.NewReader(""), &out, cfg); err == nil {
		t.Fatal("empty model accepted")
	}
}
