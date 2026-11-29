package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/gateway"
	"github.com/PithomLabs/miniapp-studio/generate"
)

func swapWizardAgent(t *testing.T, f *gateway.FakeAdapter) {
	t.Helper()
	old := newWizardAgent
	newWizardAgent = func(_ string) (generate.Agent, error) { return f, nil }
	t.Cleanup(func() { newWizardAgent = old })
}

func loadGoldenSpec(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("../../spec/testdata/valid_invoice_review.json")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func scriptWizardDone(t *testing.T, f *gateway.FakeAdapter) {
	t.Helper()
	data := loadGoldenSpec(t)
	sum := sha256.Sum256(data)
	f.RunEvents = [][]gateway.AgentEvent{{{Kind: gateway.EventDone}}}
	f.CollectFunc = func(_ string, _ gateway.Manifest) ([]gateway.Artifact, error) {
		return []gateway.Artifact{{
			Path: "miniappspec.json", Kind: "miniappspec",
			Digest: "sha256:" + hex.EncodeToString(sum[:]),
			Size:   int64(len(data)), Data: data,
		}}, nil
	}
}

func TestAppInitScaffolds(t *testing.T) {
	root := t.TempDir()
	var buf bytes.Buffer
	err := runAppTo([]string{"init", "--app-id", "demo-1", "--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v", err)
	}
	var env AppEnvelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("stdout not an envelope: %v\n%s", err, buf.String())
	}
	if env.State != "initialized" || env.Miniapp != "demo-1" || env.NextAction != NextDescribeIntent {
		t.Fatalf("envelope = %+v", env)
	}
	raw, err := os.ReadFile(filepath.Join(root, "demo-1", "intent.md"))
	if err != nil || !strings.Contains(string(raw), "plain English") {
		t.Fatalf("intent template: %v", err)
	}
	// Second init refuses to overwrite.
	var buf2 bytes.Buffer
	err = runAppTo([]string{"init", "--app-id", "demo-1", "--dir", root}, &buf2)
	if exitCodeOf(err) != AppExitError || !strings.Contains(buf2.String(), "already exists") {
		t.Fatalf("re-init err = %v, out = %q", err, buf2.String())
	}
}

func TestAppInitRequiresID(t *testing.T) {
	var buf bytes.Buffer
	err := runAppTo([]string{"init", "--dir", t.TempDir()}, &buf)
	if exitCodeOf(err) != AppExitUsage {
		t.Fatalf("exit = %v, want usage", err)
	}
}

func TestAppNewHeadless(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	f := gateway.NewFakeAdapter()
	scriptWizardDone(t, f)
	swapWizardAgent(t, f)
	root := t.TempDir()
	var buf bytes.Buffer
	err := runAppTo([]string{"new", "--intent", "Review invoices", "--app-id", "invoice-review",
		"--owner", "acme-workspace", "--model", "openrouter/test-model", "--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
	var env AppEnvelope
	dec := json.NewDecoder(&buf)
	if err := dec.Decode(&env); err != nil {
		t.Fatalf("stdout not a pure envelope: %v", err)
	}
	if env.State != "draft_ready" || env.Miniapp != "invoice-review" ||
		env.SpecVersion != 1 || env.SpecDigest == "" || env.NextAction != NextRunValidate {
		t.Fatalf("envelope = %+v", env)
	}
	if _, err := os.Stat(filepath.Join(root, "invoice-review", "miniappspec.json")); err != nil {
		t.Fatalf("spec not persisted: %v", err)
	}
}

func TestAppNewIntentFile(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	f := gateway.NewFakeAdapter()
	scriptWizardDone(t, f)
	swapWizardAgent(t, f)
	root := t.TempDir()
	intentPath := filepath.Join(root, "intent.txt")
	if err := os.WriteFile(intentPath, []byte("Review invoices"), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	err := runAppTo([]string{"new", "--intent-file", intentPath, "--app-id", "invoice-review",
		"--owner", "acme-workspace", "--model", "openrouter/test-model", "--dir", root}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
	if !strings.Contains(buf.String(), "state: draft_ready") {
		t.Fatalf("text missing state:\n%s", buf.String())
	}
}

func TestAppNewAmbiguousHeadless(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	f := gateway.NewFakeAdapter()
	f.RunEvents = [][]gateway.AgentEvent{{{Kind: gateway.EventQuestion, Text: "which folder?"}}}
	swapWizardAgent(t, f)
	var buf bytes.Buffer
	err := runAppTo([]string{"new", "--intent", "Do things", "--app-id", "x",
		"--owner", "y", "--model", "openrouter/test-model", "--dir", t.TempDir(), "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitError {
		t.Fatalf("exit = %v", err)
	}
	var env AppEnvelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.State != "error" || env.Error.Code != AppErrNeedsInput || env.NextAction != NextClarifyIntent {
		t.Fatalf("envelope = %+v", env)
	}
	if !strings.Contains(env.Error.Message, "which folder?") {
		t.Fatalf("question missing: %+v", env.Error)
	}
}

func TestAppNewFlagGuards(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	cases := [][]string{
		{"new", "--app-id", "x", "--owner", "y", "--model", "openrouter/test-model"},                                         // no source
		{"new", "--interactive", "--intent", "x", "--app-id", "a", "--owner", "o", "--model", "openrouter/test-model"},       // two sources
		{"new", "--intent", "x", "--owner", "o", "--model", "openrouter/test-model"},                                         // no app id
		{"new", "--intent", "x", "--app-id", "a", "--model", "openrouter/test-model"},                                        // no owner
		{"new", "--intent", "x", "--app-id", "a", "--owner", "o"},                                                            // no model
		{"new", "--intent-file", "/nonexistent-intent", "--app-id", "a", "--owner", "o", "--model", "openrouter/test-model"}, // bad file
	}
	for _, args := range cases {
		var buf bytes.Buffer
		err := runAppTo(append(append([]string{}, args...), "--dir", t.TempDir()), &buf)
		if exitCodeOf(err) == AppExitOK {
			t.Fatalf("args %v accepted", args)
		}
	}
}

func TestAppNewDefaultModel(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	f := gateway.NewFakeAdapter()
	scriptWizardDone(t, f)
	swapWizardAgent(t, f)
	t.Setenv("STUDIO_DEFAULT_MODEL", "")
	root := t.TempDir()
	var buf bytes.Buffer
	err := runAppTo([]string{"new", "--intent", "Review invoices", "--app-id", "invoice-review",
		"--owner", "acme-workspace", "--dir", root}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
	if len(f.Starts) != 1 || f.Starts[0].Model != "openrouter/free" {
		t.Fatalf("starts = %+v", f.Starts)
	}
}

func TestAppNewNeedsKey(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	var buf bytes.Buffer
	err := runAppTo([]string{"new", "--intent", "x", "--app-id", "a",
		"--owner", "o", "--dir", t.TempDir()}, &buf)
	if exitCodeOf(err) != AppExitError || !strings.Contains(buf.String(), "OPENROUTER_API_KEY") {
		t.Fatalf("exit = %v, out = %q", err, buf.String())
	}
}

func TestAppNewDotenvKey(t *testing.T) {
	f := gateway.NewFakeAdapter()
	scriptWizardDone(t, f)
	swapWizardAgent(t, f)
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("OPENROUTER_API_KEY_FILE", "")
	dot := filepath.Join(t.TempDir(), "e")
	if err := os.WriteFile(dot, []byte("OPENROUTER_API_KEY=dk\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	err := runAppTo([]string{"new", "--intent", "Review invoices", "--app-id", "invoice-review",
		"--owner", "acme-workspace", "--dir", t.TempDir(), "--dotenv", dot}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("dotenv-keyed run: %v\n%s", err, buf.String())
	}
}

func TestSpecMajor(t *testing.T) {
	for in, want := range map[string]int{"1.2.3": 1, "10.0.0": 10, "x": 0, "": 0, "1": 1} {
		if got := specMajor(in); got != want {
			t.Errorf("specMajor(%q) = %d, want %d", in, got, want)
		}
	}
}
