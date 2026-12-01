package control

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// genDeps builds dispatch-capable test deps: the orchestrator refuses
// without provenance dir, byte sampler, and ceiling (mandatory audit,
// never silently unenforced).
func genDeps(t *testing.T, l Launcher) Deps {
	t.Helper()
	return Deps{
		Launcher:      l,
		ProvenanceDir: t.TempDir(),
		ByteSampler:   func() (int64, int64) { return 0, 0 },
		MaxGenBytes:   DefaultMaxGenBytes,
	}
}

// captureLauncher records the job it receives and succeeds with the
// canonical minimal valid spec (matching digest — the orchestrator
// re-verifies digests and validates strictly).
type captureLauncher struct {
	got LaunchJob
	t   *testing.T
}

func (c *captureLauncher) Run(_ context.Context, job LaunchJob) (DispatchResult, error) {
	c.got = job
	raw, err := os.ReadFile(filepath.Join("..", "spec", "testdata", "valid_minimal.json"))
	if err != nil {
		c.t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	return DispatchResult{Spec: raw, Digest: "sha256:" + hex.EncodeToString(sum[:])}, nil
}

func dispatchPayload(t *testing.T, appID, intent, model, owner string) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(GenerateDispatchPayload{
		AppID: appID, Intent: intent, Model: model, Owner: owner,
	})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// TestOpDispatchWrapsPrompt is the Step 1 Defect-A regression: the
// launcher must receive the FULL builder prompt (artifact
// instruction, pinned vocabularies, redacted intent with AppID and
// Owner bound) — never raw user text, which makes the agent
// converse instead of emitting miniappspec.json.
func TestOpDispatchWrapsPrompt(t *testing.T) {
	cap := &captureLauncher{t: t}
	srv := &Server{deps: genDeps(t, cap)}
	resp := srv.opDispatch(context.Background(), dispatchPayload(t,
		"demo", "List overdue invoices sk-test-SENTINEL1234567890abcd", "m", "acme"))
	if !resp.OK {
		t.Fatalf("dispatch refused: %s", resp.Error)
	}
	got := cap.got.Intent
	for _, want := range []string{
		"miniappspec.json",
		"demo",
		"acme",
		"overdue invoices",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("prompt missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "sk-test-SENTINEL1234567890abcd") {
		t.Fatalf("raw secret survived redaction:\n%s", got)
	}
	if !strings.Contains(got, "[REDACTED]") {
		t.Fatalf("no redaction marker:\n%s", got)
	}
	if cap.got.AppID != "demo" || cap.got.Owner != "acme" {
		t.Fatalf("job identity = %+v", cap.got)
	}
}

// TestOpDispatchRequiresOwner pins the anchor: an empty owner would
// produce a prompt binding the spec to nobody.
func TestOpDispatchRequiresOwner(t *testing.T) {
	cap := &captureLauncher{t: t}
	srv := &Server{deps: genDeps(t, cap)}
	resp := srv.opDispatch(context.Background(), dispatchPayload(t,
		"demo", "do it", "m", ""))
	if resp.OK {
		t.Fatal("ownerless dispatch accepted")
	}
	if !strings.Contains(resp.Error, "owner") {
		t.Fatalf("error %q does not name the owner", resp.Error)
	}
}

// TestDispatchStageCodes pins the Prompt49 failure taxonomy end to
// end (server → wire → client): each launcher stage surfaces as the
// same code the CLI maps, and legacy codeless failures stay internal.
func TestDispatchStageCodes(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"launch", &StageError{Stage: StageLaunch, Err: fmt.Errorf("no start")}, StageLaunch},
		{"runtime", &StageError{Stage: StageRuntime, Err: fmt.Errorf("no stage")}, StageRuntime},
		{"execute", &StageError{Stage: StageExecute, Err: fmt.Errorf("no run")}, StageExecute},
		{"collect", &StageError{Stage: StageCollect, Err: fmt.Errorf("no result")}, StageCollect},
		{"legacy", fmt.Errorf("plain failure"), StageInternal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fl := &fakeLauncher{err: tc.err}
			sock, stop := testServer(t, testPolicy(uint32(os.Getuid())), genDeps(t, fl))
			defer stop()
			var res DispatchResult
			err := (Client{SocketPath: sock}).Call(OpGenerateDispatch, testToken,
				GenerateDispatchPayload{AppID: "demo", Intent: "do it", Owner: "acme"}, &res)
			if err == nil {
				t.Fatal("expected failure")
			}
			if got := CallCode(err); got != tc.want {
				t.Fatalf("code = %q, want %q (err: %v)", got, tc.want, err)
			}
			// The historical message shape is preserved verbatim.
			if !strings.Contains(err.Error(), "control: dispatch failed") {
				t.Fatalf("message changed: %v", err)
			}
		})
	}
}

// TestDispatchInvalidBytesYieldValidation pins the execution/
// validation split at the orchestrator: garbage bytes execute fine
// (3 launcher turns: initial + 2 corrections) but the OP reports
// validation — never agent_execution, never internal. A failed
// stage never marks the others.
func TestDispatchInvalidBytesYieldValidation(t *testing.T) {
	garbage := []byte(`{"nope":true}`)
	sum := sha256.Sum256(garbage)
	fl := &fakeLauncher{result: DispatchResult{
		Spec: garbage, Digest: "sha256:" + hex.EncodeToString(sum[:])}}
	sock, stop := testServer(t, testPolicy(uint32(os.Getuid())), genDeps(t, fl))
	defer stop()
	var res DispatchResult
	err := (Client{SocketPath: sock}).Call(OpGenerateDispatch, testToken,
		GenerateDispatchPayload{AppID: "demo", Intent: "do it", Owner: "acme"}, &res)
	if err == nil {
		t.Fatal("garbage spec accepted")
	}
	if got := CallCode(err); got != CodeValidation {
		t.Fatalf("code = %q, want validation (err: %v)", got, err)
	}
	if fl.calls != 3 {
		t.Fatalf("launcher calls = %d, want 3 (initial + 2 corrections)", fl.calls)
	}
	if !strings.Contains(err.Error(), "after 3 attempts") {
		t.Fatalf("exhaustion trace missing: %v", err)
	}
}

// hangLauncher blocks until its context dies, then reports
// cancellation — the stand-in for a mid-run agent dispatch.
type hangLauncher struct {
	cancelled chan struct{}
}

func (h *hangLauncher) Run(ctx context.Context, _ LaunchJob) (DispatchResult, error) {
	select {
	case <-ctx.Done():
		close(h.cancelled)
		return DispatchResult{}, &StageError{Stage: StageExecute, Err: fmt.Errorf("control: launch cancelled")}
	case <-time.After(30 * time.Second):
		return DispatchResult{}, fmt.Errorf("control: hang launcher timed out waiting for cancel")
	}
}

// TestDispatchClientDeathCancels is the Step 3a regression: when the
// client connection dies mid-dispatch (SIGINTed CLI), the server-side
// launch context must cancel — orphaned runs are a failure, not a
// feature. The hanging launcher proves the signal arrives.
func TestDispatchClientDeathCancels(t *testing.T) {
	hl := &hangLauncher{cancelled: make(chan struct{})}
	sock, stop := testServer(t, testPolicy(uint32(os.Getuid())), genDeps(t, hl))
	defer stop()
	payload, err := json.Marshal(GenerateDispatchPayload{AppID: "demo", Intent: "do it", Owner: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	// Raw client: frame the request by hand so the test controls the
	// connection lifetime exactly (send, then die).
	conn, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(Request{Op: OpGenerateDispatch, Token: testToken, Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	var hdr [4]byte
	n := len(encoded)
	hdr[0], hdr[1], hdr[2], hdr[3] = byte(n>>24), byte(n>>16), byte(n>>8), byte(n)
	if _, err := conn.Write(append(hdr[:], encoded...)); err != nil {
		t.Fatal(err)
	}
	// Give the server a beat to dispatch, then die like a SIGINTed CLI.
	time.Sleep(300 * time.Millisecond)
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-hl.cancelled:
	case <-time.After(10 * time.Second):
		t.Fatal("server-side launch survived client death (orphaned run)")
	}
}

// TestFramingRefusesGarbage pins the wire guards: oversized length,
// truncated payload all fail closed.
func TestFramingRefusesGarbage(t *testing.T) {
	sock, stop := testServer(t, testPolicy(uint32(os.Getuid())), Deps{})
	defer stop()
	dial := func(t *testing.T) net.Conn {
		t.Helper()
		conn, err := net.Dial("unix", sock)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		return conn
	}
	// Oversized length prefix.
	c1 := dial(t)
	var big [4]byte
	big[0] = 0x7F
	_, _ = c1.Write(big[:])
	var resp Response
	if err := json.NewDecoder(c1).Decode(&resp); err != nil || resp.OK {
		t.Fatalf("oversized frame accepted: %+v %v", resp, err)
	}
	// Truncated payload (header promises more than arrives, then EOF).
	c2 := dial(t)
	var hdr [4]byte
	hdr[3] = 100
	_, _ = c2.Write(hdr[:])
	_, _ = c2.Write([]byte(`{"o`))
	if uc, ok := c2.(*net.UnixConn); ok {
		_ = uc.CloseWrite()
	}
	var resp2 Response
	if err := json.NewDecoder(c2).Decode(&resp2); err != nil || resp2.OK {
		t.Fatalf("truncated frame accepted: %+v %v", resp2, err)
	}
}

// TestDeadlineFor pins Defect B: dispatches get the long shared
// bound on both socket ends; every other op keeps ioTimeout.
func TestDeadlineFor(t *testing.T) {
	if got := deadlineFor(OpGenerateDispatch); got != DispatchTimeout {
		t.Fatalf("dispatch deadline = %v, want %v", got, DispatchTimeout)
	}
	for _, op := range []string{OpVersion, OpReadiness, OpConnectorCheck, OpConfigAudit, "bogus"} {
		if got := deadlineFor(op); got != ioTimeout {
			t.Fatalf("op %q deadline = %v, want ioTimeout %v", op, got, ioTimeout)
		}
	}
	if DispatchTimeout <= DefaultLaunchTimeout {
		t.Fatalf("DispatchTimeout %v must cover DefaultLaunchTimeout %v + margin",
			DispatchTimeout, DefaultLaunchTimeout)
	}
	if DispatchTimeout <= time.Minute {
		t.Fatalf("DispatchTimeout %v implausibly short for agent runs", DispatchTimeout)
	}
}
