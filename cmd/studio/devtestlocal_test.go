package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

var errFakeReady = errors.New("fake not ready")

func TestDetectDuplicateEndpoints(t *testing.T) {
	if err := DetectDuplicateEndpoints("ep-a.aws.neon.tech", "ep-b.aws.neon.tech"); err != nil {
		t.Errorf("distinct hosts refused: %v", err)
	}
	if err := DetectDuplicateEndpoints("ep-a.aws.neon.tech", "EP-A.AWS.NEON.TECH"); err == nil {
		t.Error("duplicate hosts (case-insensitive) accepted, want refusal (k16 lesson)")
	}
	if err := DetectDuplicateEndpoints("ep-a.aws.neon.tech", ""); err != nil {
		t.Errorf("empty leg refused: %v", err)
	}
}

func TestUnexpectedSkips(t *testing.T) {
	skips := []LocalSkip{
		{Package: "p", Test: "A", Reason: "TEST_DATABASE_URL unset"},
		{Package: "p", Test: "B", Reason: "live Neon proof pending: dbenv: Neon branch metadata unset"},
		{Package: "p", Test: "C", Reason: "needs fusion reactor (explicit)"},
		{Package: "p", Test: "D", Reason: "T2: requires Neon non-superuser role model"},
		{Package: "p", Test: "E", Reason: "no database binding (need local Docker gate or Neon binding)"},
	}
	bad := unexpectedSkips(skips)
	if len(bad) != 3 {
		t.Fatalf("flagged %d, want 3: %v", len(bad), bad)
	}
	if len(unexpectedSkips(nil)) != 0 {
		t.Fatal("empty skips flagged")
	}
}

func TestIngestEventSummary(t *testing.T) {
	s := &jsonSummary{}
	ingestEvent(s, &testEvent{Action: "pass", Package: "p", Test: "A", Elapsed: 1})
	ingestEvent(s, &testEvent{Action: "fail", Package: "p", Test: "B", Elapsed: 6})
	ingestEvent(s, &testEvent{Action: "output", Package: "p", Test: "C", Output: "    x_test.go:12: no kernel image\n"})
	ingestEvent(s, &testEvent{Action: "skip", Package: "p", Test: "C"})
	ingestEvent(s, &testEvent{Action: "output", Package: "p", Test: "D", Output: "    y_test.go:44: T2: needs Neon branch\n"})
	ingestEvent(s, &testEvent{Action: "skip", Package: "p", Test: "D"})
	ingestEvent(s, &testEvent{Action: "pass", Package: "p", Elapsed: 7})
	ingestEvent(s, &testEvent{Action: "output", Package: "p", Test: "B", Output: "--- FAIL: B"})
	finalizeSummary(s)
	if s.counts.Pass != 1 || s.counts.Fail != 1 || s.counts.Skip != 2 {
		t.Fatalf("counts = %+v, want 1/1/2", s.counts)
	}
	if len(s.pkgs) != 1 || s.pkgs[0].Name != "p" {
		t.Fatalf("pkgs = %+v", s.pkgs)
	}
	if len(s.slowest) != 1 || s.slowest[0].Test != "B" {
		t.Fatalf("slowest = %+v, want [B] (package-level durations stay in pkgs)", s.slowest)
	}
	if s.firstError == "" || !strings.Contains(s.firstError, "p B") {
		t.Fatalf("firstError = %q, want the failing test", s.firstError)
	}
	if len(s.skips) != 2 || s.skips[0].Reason != "no kernel image" {
		t.Fatalf("skips = %+v, want reason recovered from buffered output", s.skips)
	}
	if s.skips[1].Reason != "T2: needs Neon branch" {
		t.Fatalf("T2 marker stripped: %q", s.skips[1].Reason)
	}
}

func TestSelectPackages(t *testing.T) {
	if got := selectPackages(true, ""); len(got) != len(dbTestPackages) {
		t.Fatalf("db-only selected %d, want %d (dbTestPackages)", len(got), len(dbTestPackages))
	}
	if got := selectPackages(false, ""); len(got) != 1 || got[0] != "./..." {
		t.Fatalf("full gate = %v, want [./...]", got)
	}
	if got := selectPackages(true, "./store/..., ./grants/..."); len(got) != 2 || got[1] != "./grants/..." {
		t.Fatalf("focused = %v", got)
	}
}

func TestSourceFingerprintDeterminism(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	_, _, a, err := sourceFingerprint(root)
	if err != nil {
		t.Fatal(err)
	}
	_, _, b, err := sourceFingerprint(root)
	if err != nil {
		t.Fatal(err)
	}
	if a != b || len(a) != 64 {
		t.Fatalf("fingerprint unstable or malformed: %q vs %q", a, b)
	}
}

func TestFingerprintedPath(t *testing.T) {
	for _, p := range []string{"store/migrate.go", "store/migrations/000001_x.up.sql",
		"scripts/mompop/probe.sh", "Taskfile.dev.yml", "Taskfile.yml", "go.mod", "kernel/go.sum",
		"a/testdata/fixture.json", "testdata/x.json"} {
		if !fingerprintedPath(p) {
			t.Errorf("%q excluded, want included", p)
		}
	}
	for _, p := range []string{"plans/prompt77/todo.md", "plans/evidence/test-overhaul/p70.log",
		"README.md", "docs/v0.1/gates.md", "devtest.log", ".gitignore", "api/notes.txt"} {
		if fingerprintedPath(p) {
			t.Errorf("%q included, want excluded (workflow churn must never void proofs)", p)
		}
	}
}

// TestDockerWaitReadyProbesTCP pins the Bug5 F1 contract: readiness
// is probed over TCP (-h 127.0.0.1 -p 5432), the same domain the
// endpoint guard dials — never the Unix socket alone (the temp
// init server answers socket probes ~115ms before TCP listens,
// and the guard then gets connection-reset via the proxy).
func TestDockerWaitReadyProbesTCP(t *testing.T) {
	old := pgReadyExec
	defer func() { pgReadyExec = old }()
	var calls [][]string
	attempts := 0
	pgReadyExec = func(ctx context.Context, args ...string) ([]byte, error) {
		calls = append(calls, append([]string(nil), args...))
		attempts++
		if attempts < 3 {
			return []byte("rejecting connections"), errFakeReady
		}
		return []byte("accepting connections"), nil
	}
	if err := dockerWaitReady(context.Background(), "c1"); err != nil {
		t.Fatalf("dockerWaitReady: %v", err)
	}
	if len(calls) != 3 {
		t.Fatalf("probe calls = %d, want 3 (fail, fail, succeed)", len(calls))
	}
	for i, c := range calls {
		joined := strings.Join(c, " ")
		if !strings.Contains(joined, "-h 127.0.0.1") || !strings.Contains(joined, "-p 5432") {
			t.Fatalf("call %d missing TCP probe flags: %v", i, c)
		}
		if c[0] != "exec" || c[1] != "c1" || c[2] != "pg_isready" {
			t.Fatalf("call %d argv shape: %v", i, c)
		}
	}
}
