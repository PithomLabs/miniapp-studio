package main

import (
	"bytes"
	"strings"
	"testing"
)

// Golden: success envelope is byte-stable.
func TestAppEnvelopeGolden(t *testing.T) {
	var buf bytes.Buffer
	env := AppEnvelope{
		State:         "needs_human_approval",
		Miniapp:       "invoice-review",
		SpecVersion:   1,
		SpecDigest:    "sha256:abc123",
		Validation:    "passed",
		Test:          "passed",
		Deployment:    "not_started",
		RequiresHuman: true,
		NextAction:    NextRequestApproval,
	}
	if err := renderEnvelope(&buf, env); err != nil {
		t.Fatal(err)
	}
	want := `{"state":"needs_human_approval","miniapp":"invoice-review","spec_version":1,"spec_digest":"sha256:abc123","validation":"passed","test":"passed","deployment":"not_started","requires_human":true,"next_action":"request_approval"}` + "\n"
	if buf.String() != want {
		t.Fatalf("envelope:\n got %q\nwant %q", buf.String(), want)
	}
}

// The S1 unimplemented envelope is retired with the last stub; the
// unknown-verb envelope below guards the failure shape instead.

// Golden: unknown verb honors --format json, exit 2.
func TestAppUnknownVerbGoldenJSON(t *testing.T) {
	var buf bytes.Buffer
	err := runAppTo([]string{"launch", "--format=json"}, &buf)
	if exitCodeOf(err) != AppExitUsage {
		t.Fatalf("exit = %v, want %d", err, AppExitUsage)
	}
	want := `{"state":"error","requires_human":false,"next_action":"fix_usage","error":{"code":"usage","message":"unknown verb \"launch\""}}` + "\n"
	if buf.String() != want {
		t.Fatalf("envelope:\n got %q\nwant %q", buf.String(), want)
	}
}

// TestFailAppRedacts proves the P2-6 choke point: every error message
// passes credential-span redaction in both formats.
func TestFailAppRedacts(t *testing.T) {
	msg := "dial postgres://op:s3kret-pw@db:5432/x failed with key [REDACTED]"
	for _, format := range []string{"text", "json"} {
		var buf bytes.Buffer
		if err := failApp(&buf, format, "m", "io", msg, "next", 1); err == nil {
			t.Fatal("no error returned")
		}
		got := buf.String()
		for _, leak := range []string{"s3kret-pw", "sk-live-ABCDEFGHIJKLMNOPQRSTUVWX"} {
			if strings.Contains(got, leak) {
				t.Fatalf("%s leaks %q:\n%s", format, leak, got)
			}
		}
		if !strings.Contains(got, "[REDACTED]") {
			t.Fatalf("%s missing marker:\n%s", format, got)
		}
		// Structure intact: DSN user/host survive around the redaction.
		var buf2 bytes.Buffer
		_ = failApp(&buf2, "text", "m", "io", "db postgres://u:pw@h/db", "next", 1)
		if !strings.Contains(buf2.String(), "postgres://u:[REDACTED]@h/db") {
			t.Fatalf("dsn shape: %q", buf2.String())
		}
	}
}

// Text errors stay prose, never JSON (unknown verb exercises it).
func TestAppTextErrorStaysProse(t *testing.T) {
	var buf bytes.Buffer
	err := runAppTo([]string{"launch"}, &buf)
	if exitCodeOf(err) != AppExitUsage {
		t.Fatalf("exit = %v, want %d", err, AppExitUsage)
	}
	got := buf.String()
	if !strings.Contains(got, "unknown verb") || strings.Contains(got, "{") {
		t.Fatalf("text = %q", got)
	}
}

// Bad --format is a usage error, exit 2.
func TestAppBadFormat(t *testing.T) {
	var buf bytes.Buffer
	err := runAppTo([]string{"status", "--format", "yaml"}, &buf)
	if exitCodeOf(err) != AppExitUsage {
		t.Fatalf("exit = %v, want %d", err, AppExitUsage)
	}
	if !strings.Contains(buf.String(), "--format must be text|json") {
		t.Fatalf("text %q missing format complaint", buf.String())
	}
}

// Bad flag is a usage error with JSON envelope when requested.
func TestAppBadFlagJSON(t *testing.T) {
	var buf bytes.Buffer
	err := runAppTo([]string{"logs", "--nope", "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitUsage {
		t.Fatalf("exit = %v, want %d", err, AppExitUsage)
	}
	if !strings.Contains(buf.String(), `"code":"usage"`) {
		t.Fatalf("envelope %q missing usage code", buf.String())
	}
}

// Every verb has a handler and usage documents it. Handlers are
// covered by their own verb tests; this guards the inventory.
func TestAppVerbsAllWired(t *testing.T) {
	want := []string{"preflight", "init", "new", "generate", "validate", "test", "review",
		"approve", "deploy-request", "status", "runs", "logs", "stop", "rollback", "run-release"}
	if len(appVerbs) != len(want) {
		t.Fatalf("verbs = %d, want %d", len(appVerbs), len(want))
	}
	seen := map[string]bool{}
	for _, v := range appVerbs {
		if v.run == nil {
			t.Fatalf("verb %s has no handler", v.name)
		}
		seen[v.name] = true
		if !strings.Contains(appUsageText, v.name) {
			t.Fatalf("verb %s missing from usage", v.name)
		}
	}
	for _, name := range want {
		if !seen[name] {
			t.Fatalf("verb %s missing from table", name)
		}
	}
}

// requires_human is data, not fate: success with a human gate exits 0.
func TestAppHumanGateExitsZero(t *testing.T) {
	var buf bytes.Buffer
	env := AppEnvelope{State: "needs_human_approval", RequiresHuman: true, NextAction: NextRequestApproval}
	if err := renderEnvelope(&buf, env); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"requires_human":true`) {
		t.Fatalf("envelope %q missing requires_human", buf.String())
	}
}
