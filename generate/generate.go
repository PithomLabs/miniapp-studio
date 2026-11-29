// Package generate turns plain-English business intent into a validated
// MiniappSpec through the existing gateway builder lane (D2). The LLM
// produces declarations only: the agent must write exactly one file,
// miniappspec.json, which Studio strict-validates before use. Anything
// else the agent does — code, shell, extra files — is never collected
// and never admitted.
//
// Provenance is stamped by Studio, never trusted from the agent:
// generator version (pinned), model, and timestamp. The exact prompt
// hash is returned for evidence.
package generate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/gateway"
	"github.com/PithomLabs/miniapp-studio/spec"
	"github.com/PithomLabs/miniapp-studio/tools"
)

// GeneratorVersion pins the intent-to-spec pipeline. Bump it when the
// prompt, constraints, or stamping rules change; provenance records it.
const GeneratorVersion = "studio-generate/v1"

// SpecArtifactPath and SpecArtifactKind are the only collected output.
const (
	SpecArtifactPath = "miniappspec.json"
	SpecArtifactKind = "miniappspec"
)

// Bounds. Generation is finite: bounded input, bounded output,
// bounded wall clock.
const (
	MaxIntentBytes = 32768
	DefaultTimeout = 10 * time.Minute
)

// Agent is the builder-lane subset generation needs. Both the real
// OpenCode adapter and scripted fakes satisfy it.
type Agent interface {
	Start(ctx context.Context, build gateway.BuildAssignment) (string, <-chan gateway.AgentEvent, error)
	Collect(ctx context.Context, sessionRef string, manifest gateway.Manifest) ([]gateway.Artifact, error)
	Cancel(ctx context.Context, sessionRef string) error
}

var (
	_ Agent = (*gateway.OpenCodeAdapter)(nil)
	_ Agent = (*gateway.FakeAdapter)(nil)
)

// Error codes for generation failures.
const (
	ErrInvalidRequest = "invalid_request"
	ErrAgentFailed    = "agent_failed"
	ErrAmbiguous      = "ambiguous"
	ErrTimeout        = "timeout"
	ErrCanceled       = "canceled"
	ErrCollect        = "collect"
	ErrInvalidSpec    = "invalid_spec"
)

// GenerateError is a typed generation failure. Question carries the
// agent's blocking question for ambiguous intents (S4 surfaces it);
// SpecErrs carries validator diagnostics for invalid output.
type GenerateError struct {
	Code     string
	Message  string
	Question string
	SpecErrs []spec.Error
}

func (e *GenerateError) Error() string { return e.Code + ": " + e.Message }

// Request is one intent-to-spec generation.
type Request struct {
	Intent    string // plain-English business intent, required
	AppID     string // declared app id the output must carry
	Owner     string // tenant anchor the output must carry
	Model     string // pinned model id (D2), required, never defaulted
	BuildID   string // builder-lane build id, required
	Workspace string
	WorkDir   string
	Timeout   time.Duration // <=0 selects DefaultTimeout
}

// Result is a validated, provenance-stamped spec plus evidence.
type Result struct {
	Spec       *spec.MiniappSpec
	Digest     string // content hash of the stamped spec
	Events     int    // agent events observed
	PromptHash string // sha256 hex of the exact generation prompt
}

// Generate runs one intent-to-spec generation to completion.
func Generate(ctx context.Context, ag Agent, req Request) (*Result, error) {
	if err := checkRequest(req); err != nil {
		return nil, err
	}
	prompt := buildPrompt(req)
	sum := sha256.Sum256([]byte(prompt))
	promptHash := hex.EncodeToString(sum[:])

	timeout := req.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ref, events, err := ag.Start(ctx, gateway.BuildAssignment{
		BuildID:   req.BuildID,
		TenantID:  req.Owner,
		Workspace: req.Workspace,
		WorkDir:   req.WorkDir,
		Prompt:    prompt,
		Model:     req.Model,
		AgentName: GeneratorVersion,
		Turn:      1,
	})
	if err != nil {
		return nil, &GenerateError{Code: ErrAgentFailed, Message: fmt.Sprintf("start: %v", err)}
	}
	count, err := drain(ctx, ag, ref, events)
	if err != nil {
		return nil, err
	}
	raw, err := collectOne(ctx, ag, ref)
	if err != nil {
		return nil, err
	}
	parsed, errs := spec.Validate(raw)
	if len(errs) != 0 {
		return nil, &GenerateError{Code: ErrInvalidSpec,
			Message:  fmt.Sprintf("output failed validation (%d errors, first: %v)", len(errs), errs[0]),
			SpecErrs: errs}
	}
	if parsed.App.ID != req.AppID {
		return nil, &GenerateError{Code: ErrInvalidSpec,
			Message: fmt.Sprintf("output app id %q, want %q", parsed.App.ID, req.AppID)}
	}
	if parsed.App.Owner != req.Owner {
		return nil, &GenerateError{Code: ErrInvalidSpec,
			Message: fmt.Sprintf("output owner %q, want %q", parsed.App.Owner, req.Owner)}
	}
	// Studio stamps provenance; agent-supplied values are overwritten.
	parsed.Metadata.Provenance = spec.Provenance{
		Generator: GeneratorVersion,
		Model:     req.Model,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if errs := spec.ValidateSpec(parsed); len(errs) != 0 {
		return nil, &GenerateError{Code: ErrInvalidSpec,
			Message: fmt.Sprintf("stamped spec invalid: %v", errs[0]), SpecErrs: errs}
	}
	digest, err := spec.ContentHash(parsed)
	if err != nil {
		return nil, &GenerateError{Code: ErrInvalidSpec, Message: fmt.Sprintf("hash: %v", err)}
	}
	return &Result{Spec: parsed, Digest: digest, Events: count, PromptHash: promptHash}, nil
}

func checkRequest(req Request) error {
	if strings.TrimSpace(req.Intent) == "" {
		return &GenerateError{Code: ErrInvalidRequest, Message: "intent is required"}
	}
	if len(req.Intent) > MaxIntentBytes {
		return &GenerateError{Code: ErrInvalidRequest, Message: fmt.Sprintf("intent exceeds %d bytes", MaxIntentBytes)}
	}
	if req.AppID == "" || req.Owner == "" || req.Model == "" || req.BuildID == "" {
		return &GenerateError{Code: ErrInvalidRequest, Message: "appID, owner, model, and buildID are required"}
	}
	return nil
}

// drain consumes the agent event stream to a terminal state.
// Questions fail fast with the question text (non-interactive lane);
// close without done, failure events, and ctx expiry all fail.
func drain(ctx context.Context, ag Agent, ref string, events <-chan gateway.AgentEvent) (int, error) {
	count := 0
	for {
		select {
		case <-ctx.Done():
			_ = ag.Cancel(context.Background(), ref)
			if ctx.Err() == context.Canceled {
				return count, &GenerateError{Code: ErrCanceled, Message: "generation canceled"}
			}
			return count, &GenerateError{Code: ErrTimeout, Message: "generation timed out"}
		case ev, ok := <-events:
			if !ok {
				return count, &GenerateError{Code: ErrAgentFailed, Message: "agent ended without completion"}
			}
			count++
			switch ev.Kind {
			case gateway.EventDone:
				return count, nil
			case gateway.EventFailed:
				return count, &GenerateError{Code: ErrAgentFailed, Message: "agent failed: " + ev.Text}
			case gateway.EventQuestion:
				_ = ag.Cancel(context.Background(), ref)
				q := ev.Text
				if ev.Question != nil && ev.Question.Body != "" {
					q = ev.Question.Body
				}
				return count, &GenerateError{Code: ErrAmbiguous, Message: "intent needs clarification", Question: q}
			}
		}
	}
}

// collectOne fetches the single declaration artifact and verifies its
// integrity proof. Zero, multiple, oversize, or digest-mismatched
// results are refused: declaration-only means exactly one verified file.
func collectOne(ctx context.Context, ag Agent, ref string) ([]byte, error) {
	arts, err := ag.Collect(ctx, ref, gateway.Manifest{Entries: []gateway.ManifestEntry{
		{Path: SpecArtifactPath, Kind: SpecArtifactKind},
	}})
	if err != nil {
		return nil, &GenerateError{Code: ErrCollect, Message: fmt.Sprintf("collect: %v", err)}
	}
	if len(arts) != 1 {
		return nil, &GenerateError{Code: ErrCollect, Message: fmt.Sprintf("want 1 artifact, got %d", len(arts))}
	}
	a := arts[0]
	if a.Path != SpecArtifactPath || a.Kind != SpecArtifactKind {
		return nil, &GenerateError{Code: ErrCollect, Message: fmt.Sprintf("unexpected artifact %q kind %q", a.Path, a.Kind)}
	}
	if a.Size > spec.MaxSpecBytes || int64(len(a.Data)) > spec.MaxSpecBytes {
		return nil, &GenerateError{Code: ErrCollect, Message: "spec artifact exceeds size bound"}
	}
	sum := sha256.Sum256(a.Data)
	if a.Digest != "sha256:"+hex.EncodeToString(sum[:]) {
		return nil, &GenerateError{Code: ErrCollect, Message: "artifact digest mismatch"}
	}
	return bytes.Clone(a.Data), nil
}

// buildPrompt assembles the deterministic generation prompt. The intent
// is credential-redacted before embedding (secret hygiene: prompts and
// transcripts must never carry live secrets), and the agent is confined
// to one declaration file with closed vocabularies.
func buildPrompt(req Request) string {
	var b strings.Builder
	b.WriteString("You are a MiniappSpec generator. Output exactly one file: " + SpecArtifactPath + ".\n")
	b.WriteString("Do not write code, run shell commands, or use the network.\n")
	b.WriteString("Schema: miniappspec/v1. App id must be " + req.AppID + ", owner must be " + req.Owner + ".\n")
	b.WriteString("Start from business capabilities (plain-English outcomes), then map each to registered primitives.\n")
	b.WriteString("Closed vocabularies — anything outside them is rejected:\n")
	b.WriteString("  triggers: manual\n")
	b.WriteString("  steps: connector-read, transform, branch, bounded-loop, notify, finish, confirm\n")
	b.WriteString("  methods: GET; effects: read (external writes are disabled)\n")
	b.WriteString("  execution class: A, B, C, D (execution semantics, not risk)\n")
	b.WriteString("  effect risk: none, read (higher risks are not admitted)\n")
	b.WriteString("  trust mode: dry-run, confirm, autonomous (autonomous allows read-only only)\n")
	b.WriteString("  placement: local, sprite, machine, hybrid\n")
	b.WriteString("  primitive refs: trigger:<id>, connector-operation:<id>, transform:<step>, condition:<step>\n")
	b.WriteString("Omit metadata.provenance; Studio stamps it. Never emit secrets, URLs with credentials, or connection strings.\n")
	b.WriteString("Business intent:\n" + tools.RedactSecretSpans(req.Intent) + "\n")
	return b.String()
}
