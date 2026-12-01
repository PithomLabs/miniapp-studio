package control

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/generate"
	"github.com/PithomLabs/miniapp-studio/spec"
)

// MaxCorrectionTurns bounds validator-feedback repair: one initial
// generation plus this many correction turns. No more, ever.
const MaxCorrectionTurns = 2

// DefaultMaxGenBytes is the default cumulative proxied-bytes ceiling
// per generation (request+response, sampled around each turn). Sized
// ~30x above observed 3-turn usage: a backstop against runaway
// models, not a tight quota.
const DefaultMaxGenBytes = 8 << 20

// GenerationAttempt is one turn's durable record: digests and
// diagnostics, never prompts, secrets, or artifact bytes.
type GenerationAttempt struct {
	JobID       string   `json:"job_id"`
	Digest      string   `json:"digest"`
	Diagnostics []string `json:"diagnostics,omitempty"`
	ReqBytes    int64    `json:"req_bytes"`
	RespBytes   int64    `json:"resp_bytes"`
}

// GenerationRecord is the complete provenance of one generation:
// every attempt, the outcome, and the spend. Persisted as one
// <id>.json file (NOT JSONL — one record per file), outside
// MiniappSpec, which stays free of generation history.
type GenerationRecord struct {
	ID        string              `json:"id"`
	AppID     string              `json:"app_id"`
	Owner     string              `json:"owner"`
	Model     string              `json:"model"`
	Contract  string              `json:"contract"`
	Attempts  []GenerationAttempt `json:"attempts"`
	Outcome   string              `json:"outcome"` // first_pass | recovered | failed
	Error     string              `json:"error,omitempty"`
	StartedAt string              `json:"started_at"`
	DoneAt    string              `json:"finished_at"`
}

// ByteSampler reports cumulative proxied bytes (see Proxy.ByteTotals).
// The orchestrator snapshots it around each turn; deltas bound spend.
type ByteSampler func() (req, resp int64)

// newGenerationID mints a record-safe generation id.
func newGenerationID() string {
	return "gen-" + newJobID()[4:]
}

// runGeneration executes the bounded validator-feedback loop: initial
// generation plus up to MaxCorrectionTurns, each turn dispatched as a
// fresh launcher job and strictly validated. Complete replacement
// artifacts only — no code path here transforms prior output into
// new output; the model reads diagnostics and rewrites from scratch.
//
// Retry rule: ONLY validation failure retries. Launcher, execution,
// collect, budget, and infrastructure failures return immediately
// with their stage — a failed stage never marks the others.
func runGeneration(ctx context.Context, d Deps, appID, owner, model, intent string) (DispatchResult, error) {
	if d.Launcher == nil {
		return DispatchResult{}, &StageError{Stage: StageRuntime, Err: fmt.Errorf("control: generation not configured on this service")}
	}
	if d.ProvenanceDir == "" {
		return DispatchResult{}, &StageError{Stage: StageRuntime, Err: fmt.Errorf("control: provenance dir not configured")}
	}
	if d.MaxGenBytes <= 0 || d.ByteSampler == nil {
		return DispatchResult{}, &StageError{Stage: StageRuntime, Err: fmt.Errorf("control: generation byte budget not configured")}
	}
	genID := newGenerationID()
	started := time.Now().UTC()
	rec := &GenerationRecord{
		ID: genID, AppID: appID, Owner: owner, Model: model,
		Contract: spec.SchemaVersion, StartedAt: started.Format(time.RFC3339),
	}
	finish := func(outcome, errStr string) {
		rec.Outcome = outcome
		rec.Error = errStr
		rec.DoneAt = time.Now().UTC().Format(time.RFC3339)
		// Provenance loss fails loudly: the caller surfaces it.
		if werr := writeGenerationRecord(d.ProvenanceDir, rec); werr != nil {
			rec.Error = "provenance write failed: " + werr.Error()
		}
	}
	prompt := generate.BuildPrompt(generate.Request{Intent: intent, AppID: appID, Owner: owner})
	var prior []byte
	var cumReq, cumResp int64
	for turn := 0; turn <= MaxCorrectionTurns; turn++ {
		if turn > 0 {
			// Byte budget gates every CORRECTION (the initial turn
			// always runs): enforce before launching.
			if cumReq+cumResp > d.MaxGenBytes {
				msg := fmt.Sprintf("control: generation byte budget exhausted (%d > %d)", cumReq+cumResp, d.MaxGenBytes)
				finish("failed", msg)
				return DispatchResult{}, &BudgetError{Msg: msg}
			}
		}
		q0, s0 := d.ByteSampler()
		jobID := newJobID()
		res, err := d.Launcher.Run(ctx, LaunchJob{JobID: jobID, AppID: appID, Intent: prompt, Model: model, Owner: owner})
		q1, s1 := d.ByteSampler()
		dReq, dResp := q1-q0, s1-s0
		if dReq < 0 {
			dReq = 0
		}
		if dResp < 0 {
			dResp = 0
		}
		cumReq += dReq
		cumResp += dResp
		if err != nil {
			// Non-retryable by rule: infrastructure/execution/
			// collect failures return with their stage now.
			finish("failed", err.Error())
			return DispatchResult{}, err
		}
		// Trust nothing: re-verify digest over the collected bytes.
		sum := sha256.Sum256(res.Spec)
		if res.Digest != "sha256:"+hex.EncodeToString(sum[:]) {
			finish("failed", "control: artifact digest mismatch")
			return DispatchResult{}, &StageError{Stage: StageCollect, Err: fmt.Errorf("control: artifact digest mismatch")}
		}
		attempt := GenerationAttempt{JobID: jobID, Digest: res.Digest, ReqBytes: dReq, RespBytes: dResp}
		_, errs := spec.Validate(res.Spec)
		if len(errs) == 0 {
			outcome := "first_pass"
			if turn > 0 {
				outcome = "recovered"
			}
			rec.Attempts = append(rec.Attempts, attempt)
			finish(outcome, "")
			return DispatchResult{Spec: res.Spec, Digest: res.Digest, Attempts: turn + 1, Repaired: turn > 0}, nil
		}
		for _, e := range errs {
			attempt.Diagnostics = append(attempt.Diagnostics, e.Error())
		}
		rec.Attempts = append(rec.Attempts, attempt)
		prior = res.Spec
		if turn == MaxCorrectionTurns {
			msg := "control: spec invalid after " + itoa(turn+1) + " attempts: " + joinTrace(rec.Attempts)
			finish("failed", msg)
			return DispatchResult{}, &ValidationError{Msg: msg}
		}
		schemaJSON, serr := spec.GenerateJSONSchema()
		if serr != nil {
			msg := fmt.Sprintf("control: schema generation failed: %v", serr)
			finish("failed", msg)
			return DispatchResult{}, &StageError{Stage: StageRuntime, Err: fmt.Errorf("%s", msg)}
		}
		prompt = generate.BuildCorrectionPrompt(
			generate.Request{Intent: intent, AppID: appID, Owner: owner},
			prior, errs, turn+1, schemaJSON)
	}
	// Unreachable (loop always returns), but fail closed anyway.
	finish("failed", "control: generation loop exhausted")
	return DispatchResult{}, &StageError{Stage: StageInternal, Err: fmt.Errorf("control: generation loop exhausted")}
}

// joinTrace renders the complete diagnostic trace for exhaustion
// failures: every attempt's digest plus a bounded diagnostic sample.
// The full per-attempt lists live in the provenance record.
func joinTrace(attempts []GenerationAttempt) string {
	var b strings.Builder
	shown := 0
	for i, a := range attempts {
		fmt.Fprintf(&b, "[attempt %d %s] ", i+1, a.Digest)
		for _, d := range a.Diagnostics {
			if shown >= 8 {
				fmt.Fprintf(&b, "...(+%d more in provenance)", len(a.Diagnostics))
				break
			}
			b.WriteString(d + "; ")
			shown++
		}
	}
	return b.String()
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [8]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = byte('0' + i%10)
		i /= 10
	}
	return string(b[p:])
}

// writeGenerationRecord persists one record atomically (0600). Any
// failure is returned — provenance loss must fail the operation,
// never pass silently.
func writeGenerationRecord(dir string, rec *GenerationRecord) error {
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".gen-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, filepath.Join(dir, rec.ID+".json"))
}

// ValidationError marks spec-validation failure (retryable inside the
// loop only; never retried once it escapes).
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

// BudgetError marks byte-budget exhaustion.
type BudgetError struct{ Msg string }

func (e *BudgetError) Error() string { return e.Msg }
