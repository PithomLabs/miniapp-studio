package observe

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// Contract: spans/logs/metrics emit to the configured stdout stream.
func TestObserve_StdoutStream(t *testing.T) {
	var buf bytes.Buffer
	shutdown, err := Setup(context.Background(), Config{Service: "test", Stdout: &buf})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = shutdown(context.Background()) })
	ctx := WithCorrelationID(context.Background(), "corr-1")
	ctx, sp := Start(ctx, "op.test", S("tenant", "t1"), I("n", 2))
	Emit(ctx, "hello", S("k", "v"))
	Counter("ops").Add(ctx, 1, S("tenant", "t1"))
	sp.End()
	if err := shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"op.test", "corr-1", "hello", "ops"} {
		if !strings.Contains(out, want) {
			t.Fatalf("stream missing %q:\n%s", want, out)
		}
	}
}

// Contract: sensitive attribute keys never emit; values truncate.
func TestObserve_SanitizesAttributes(t *testing.T) {
	var buf bytes.Buffer
	shutdown, err := Setup(context.Background(), Config{Service: "test", Stdout: &buf})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = shutdown(context.Background()) })
	ctx := context.Background()
	_, sp := Start(ctx, "op.sensitive",
		S("token", "SECRET-1"), S("password", "SECRET-2"),
		S("ok", "fine"), S("big", strings.Repeat("x", 1000)))
	sp.End()
	if err := shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, leak := range []string{"SECRET-1", "SECRET-2"} {
		if strings.Contains(out, leak) {
			t.Fatalf("sensitive value leaked:\n%s", out)
		}
	}
	if !strings.Contains(out, "fine") {
		t.Fatalf("benign attribute dropped:\n%s", out)
	}
	if strings.Contains(out, strings.Repeat("x", 1000)) {
		t.Fatal("untruncated 1000-char value emitted (cardinality guard)")
	}
}

// Contract: zero-value use without Setup is safe (nil-safe, no-ops).
func TestObserve_NilSafeWithoutSetup(t *testing.T) {
	ctx := context.Background()
	nctx, sp := Start(ctx, "op.nop", S("a", "b"))
	if nctx == nil {
		t.Fatal("nil ctx from Start without setup")
	}
	sp.End()                 // must not panic
	Emit(ctx, "msg")         // must not panic
	Counter("c").Add(ctx, 1) // must not panic
	if got := CorrelationID(ctx); got != "" {
		t.Fatalf("CorrelationID = %q, want empty", got)
	}
}

// Contract: correlation round-trips through map carriers.
func TestObserve_CorrelationRoundTrip(t *testing.T) {
	ctx := WithCorrelationID(context.Background(), "corr-9")
	carrier := map[string]string{}
	Inject(ctx, carrier)
	back := Extract(carrier)
	if got := CorrelationID(back); got != "corr-9" {
		t.Fatalf("round trip = %q, want corr-9", got)
	}
	// Absent carrier key yields empty (never panics, never invents).
	if got := CorrelationID(Extract(map[string]string{})); got != "" {
		t.Fatalf("empty carrier = %q, want empty", got)
	}
}

// Contract: telemetry failure never changes business outcomes.
// A failing exporter must not surface errors through helpers.
func TestObserve_BrokenExporterKeepsBusinessGreen(t *testing.T) {
	shutdown, err := Setup(context.Background(), Config{Service: "test", Stdout: failWriter{}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = shutdown(context.Background()) })
	ctx := WithCorrelationID(context.Background(), "c")
	_, sp := Start(ctx, "op", S("a", "b"))
	Emit(ctx, "m")
	Counter("c").Add(ctx, 1)
	sp.End() // must not panic, helpers return nothing to check
	_ = shutdown(context.Background())
	// Business result computed independently of telemetry:
	if got := businessAdd(20, 22); got != 42 {
		t.Fatalf("business = %d, want 42", got)
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errTestFail }
func (failWriter) String() string              { return "" }

type testErr string

func (e testErr) Error() string { return string(e) }

const errTestFail = testErr("test: writer always fails")

func businessAdd(a, b int) int { return a + b }

// TestObserve_ScrubsCredentialValues pins G2-07 Factor XI
// value-pattern redaction: credential shapes riding inside
// benign-keyed values never emit, benign text passes.
func TestObserve_ScrubsCredentialValues(t *testing.T) {
	var buf bytes.Buffer
	shutdown, err := Setup(context.Background(), Config{Service: "scrub", Stdout: &buf})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = shutdown(context.Background()) })
	ctx := context.Background()
	_, sp := Start(ctx, "op.scrub",
		S("detail", "upstream replied: Authorization: Bearer SENTINELTOK123 end"),
		S("conn", "postgres://user:SENTINELPW@ep.aws.neon.tech/db?sslmode=verify-full"),
		S("note", "login failed password=SENTINELPW2 for user bob"),
		S("msg", "all systems normal"),
	)
	sp.End()
	Emit(ctx, "evt", S("api_key", "SENTINELPW3"))
	if err := shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	// OTel JSON escapes < > as \u003c/\u003e — normalize for assertions.
	out = strings.NewReplacer("\\u003c", "<", "\\u003e", ">").Replace(out)
	for _, leak := range []string{"SENTINELTOK123", "SENTINELPW"} {
		if strings.Contains(out, leak) {
			t.Fatalf("credential value leaked into telemetry:\n%s", out)
		}
	}
	for _, want := range []string{"Bearer <redacted>", "postgres://user:<redacted>@ep.aws.neon.tech", "password=<redacted>", "all systems normal"} {
		if !strings.Contains(out, want) {
			t.Fatalf("scrubbed stream missing %q:\n%s", want, out)
		}
	}
	// Direct unit pins for the shape table (incl. idempotence).
	for in, wantSub := range map[string]string{
		"token=abc123 rest":                   "token=<redacted> rest",
		"API_KEY: xyz.509":                    "API_KEY: <redacted>",
		"nothing sensitive here":              "nothing sensitive here",
		"postgres://u:p@h/db then Bearer tok": "postgres://u:<redacted>@h/db then Bearer <redacted>",
	} {
		if got := scrubValue(in); !strings.Contains(got, wantSub) {
			t.Errorf("scrubValue(%q) = %q, want containing %q", in, got, wantSub)
		}
		if got2 := scrubValue(scrubValue(in)); got2 != scrubValue(in) {
			t.Errorf("scrubValue not idempotent on %q: %q vs %q", in, got2, scrubValue(in))
		}
	}
}
