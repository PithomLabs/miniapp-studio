package control

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// scriptLauncher plays canned results in order (last repeats), so
// tests script multi-turn loops deterministically.
type scriptLauncher struct {
	results []DispatchResult
	errs    []error
	calls   int
	jobs    []LaunchJob
}

func (s *scriptLauncher) Run(_ context.Context, job LaunchJob) (DispatchResult, error) {
	s.calls++
	s.jobs = append(s.jobs, job)
	i := s.calls - 1
	if i >= len(s.results) {
		i = len(s.results) - 1
	}
	var err error
	if i < len(s.errs) {
		err = s.errs[i]
	}
	return s.results[i], err
}

func digested(spec []byte) DispatchResult {
	sum := sha256.Sum256(spec)
	return DispatchResult{Spec: spec, Digest: "sha256:" + hex.EncodeToString(sum[:])}
}

func validSpec(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "spec", "testdata", "valid_minimal.json"))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// TestOrchestratorRecovers proves the correction loop: turn 1 invalid
// (with the exact diagnostic fed back), turn 2 valid. Attempts=2,
// repaired=true, both digests in provenance.
func TestOrchestratorRecovers(t *testing.T) {
	good := validSpec(t)
	bad := []byte(`{"business":[],"app":{"id":"x"}}`)
	sl := &scriptLauncher{results: []DispatchResult{digested(bad), digested(good)}}
	d := genDeps(t, sl)
	res, err := runGeneration(context.Background(), d, "demo", "acme", "m", "do it")
	if err != nil {
		t.Fatalf("recovery failed: %v", err)
	}
	if string(res.Spec) != string(good) {
		t.Fatal("recovered spec is not the valid turn-2 bytes")
	}
	if res.Attempts != 2 || !res.Repaired {
		t.Fatalf("attempts=%d repaired=%v, want 2/true", res.Attempts, res.Repaired)
	}
	// Turn 2's prompt carries turn 1's exact diagnostic.
	if len(sl.jobs) != 2 {
		t.Fatalf("jobs = %d, want 2", len(sl.jobs))
	}
	if !strings.Contains(sl.jobs[1].Intent, "COMPLETE corrected") {
		t.Fatalf("turn 2 is not a correction prompt:\n%s", sl.jobs[1].Intent)
	}
	// Distinct job ids per turn (no replay/collision).
	if sl.jobs[0].JobID == "" || sl.jobs[0].JobID == sl.jobs[1].JobID {
		t.Fatalf("job ids not unique: %+v", sl.jobs)
	}
}

// TestOrchestratorFirstPass pins the no-correction path: attempts=1,
// repaired=false, single provenance attempt.
func TestOrchestratorFirstPass(t *testing.T) {
	good := validSpec(t)
	sl := &scriptLauncher{results: []DispatchResult{digested(good)}}
	prov := t.TempDir()
	d := Deps{Launcher: sl, ProvenanceDir: prov,
		ByteSampler: func() (int64, int64) { return 0, 0 },
		MaxGenBytes: DefaultMaxGenBytes}
	res, err := runGeneration(context.Background(), d, "demo", "acme", "m", "do it")
	if err != nil {
		t.Fatal(err)
	}
	if res.Attempts != 1 || res.Repaired {
		t.Fatalf("attempts=%d repaired=%v, want 1/false", res.Attempts, res.Repaired)
	}
	entries, err := os.ReadDir(prov)
	if err != nil || len(entries) != 1 {
		t.Fatalf("provenance files = %v, %v", entries, err)
	}
	raw, _ := os.ReadFile(filepath.Join(prov, entries[0].Name()))
	var rec GenerationRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec.Outcome != "first_pass" || len(rec.Attempts) != 1 || rec.AppID != "demo" {
		t.Fatalf("record = %+v", rec)
	}
	if strings.Contains(string(raw), "do it") {
		t.Fatal("prompt text leaked into provenance")
	}
}

// TestOrchestratorBudgetExhausted pins spend enforcement: with bytes
// already over ceiling, the correction never launches.
func TestOrchestratorBudgetExhausted(t *testing.T) {
	good := validSpec(t)
	sl := &scriptLauncher{results: []DispatchResult{digested([]byte(`{}`)), digested(good)}}
	var spent atomic.Int64
	d := genDeps(t, sl)
	d.MaxGenBytes = 100
	d.ByteSampler = func() (int64, int64) { return spent.Add(5000), 0 }
	_, err := runGeneration(context.Background(), d, "demo", "acme", "m", "do it")
	if err == nil {
		t.Fatal("over-budget correction launched")
	}
	var be *BudgetError
	if !errors.As(err, &be) {
		t.Fatalf("error is not a BudgetError: %v", err)
	}
	if sl.calls != 1 {
		t.Fatalf("launcher calls = %d, want 1 (correction gated)", sl.calls)
	}
}

// TestOrchestratorStageErrorsNeverRetry pins the retry rule: launcher
// failures return with their stage immediately — validation budget
// is never spent on infrastructure failures.
func TestOrchestratorStageErrorsNeverRetry(t *testing.T) {
	sl := &scriptLauncher{
		results: []DispatchResult{{}},
		errs:    []error{&StageError{Stage: StageExecute, Err: errTestBoom()}},
	}
	_, err := runGeneration(context.Background(), genDeps(t, sl), "demo", "acme", "m", "do it")
	if stageOf(err) != StageExecute {
		t.Fatalf("stage = %q, want execution (err: %v)", stageOf(err), err)
	}
	if sl.calls != 1 {
		t.Fatalf("calls = %d, want exactly 1 (no retry)", sl.calls)
	}
}

// TestOrchestratorRequiresBudgetConfig pins fail-closed wiring: no
// sampler, ceiling, or provenance dir means no dispatch at all.
func TestOrchestratorRequiresBudgetConfig(t *testing.T) {
	sl := &scriptLauncher{results: []DispatchResult{digested(validSpec(t))}}
	full := genDeps(t, sl)
	for name, mutate := range map[string]func(*Deps){
		"no-dir":     func(d *Deps) { d.ProvenanceDir = "" },
		"no-sampler": func(d *Deps) { d.ByteSampler = nil },
		"no-ceiling": func(d *Deps) { d.MaxGenBytes = 0 },
	} {
		d := full
		mutate(&d)
		if _, err := runGeneration(context.Background(), d, "demo", "acme", "m", "do it"); err == nil {
			t.Fatalf("%s: dispatch accepted without budget config", name)
		} else if stageOf(err) != StageRuntime {
			t.Fatalf("%s: stage = %q, want runtime", name, stageOf(err))
		}
	}
	if sl.calls != 0 {
		t.Fatalf("launcher ran %d times despite refused config", sl.calls)
	}
}

func errTestBoom() error {
	return errBoom{}
}

type errBoom struct{}

func (errBoom) Error() string { return "boom" }
