package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

func testRegistry(t *testing.T) *secrets.Registry {
	t.Helper()
	reg, err := secrets.NewRegistry([]secrets.Variable{
		{Name: "APP_SECRET_A", Scope: secrets.ScopeDeployment, Sensitivity: secrets.SensitivitySecret, Rotation: "static", Consumers: []string{"server"}, Environments: []string{"dev", "production"}},
		{Name: "APP_SECRET_B", Scope: secrets.ScopeDeployment, Sensitivity: secrets.SensitivitySecret, Rotation: "rotating", Consumers: []string{"server"}, Environments: []string{"production"}},
		{Name: "APP_TENANT", Scope: secrets.ScopeTenant, Sensitivity: secrets.SensitivitySecret, Rotation: "session", Consumers: []string{"server"}, Environments: []string{"dev"}},
		{Name: "APP_CONFIG", Scope: secrets.ScopeDeployment, Sensitivity: secrets.SensitivityConfig, Rotation: "static", Consumers: []string{"server"}, Environments: []string{"dev"}},
		{Name: "APP_PATH_FILE", Scope: secrets.ScopeDeployment, Sensitivity: secrets.SensitivityConfig, Rotation: "static", Consumers: []string{"server"}, Environments: []string{"dev"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func TestSelectManagedClauses(t *testing.T) {
	reg := testRegistry(t)
	parsed := map[string]string{
		"APP_SECRET_A": "v-a", "APP_TENANT": "v-t",
		"APP_CONFIG": "v-c", "APP_PATH_FILE": "/x",
	}
	sel, err := selectManaged(reg, "dev", parsed)
	if err != nil {
		t.Fatal(err)
	}
	if len(sel.managed) != 1 || sel.managed[0] != "APP_SECRET_A" {
		t.Fatalf("managed = %v", sel.managed)
	}
	if len(sel.envSet) != 2 {
		t.Fatalf("envSet = %v", sel.envSet)
	}
	if len(sel.skipped) != 1 || sel.skipped[0].Name != "APP_TENANT" {
		t.Fatalf("skipped = %+v", sel.skipped)
	}
	// Environment scoping: B is production-only.
	if _, err := selectManaged(reg, "production", map[string]string{"APP_SECRET_A": "a"}); err == nil {
		t.Fatal("missing production secret accepted")
	} else if !strings.Contains(err.Error(), "APP_SECRET_B") {
		t.Fatalf("wrong error: %v", err)
	}
	// Missing managed value is a hard error, never a silent subset.
	if _, err := selectManaged(reg, "dev", map[string]string{}); err == nil {
		t.Fatal("missing managed secret accepted")
	}
}

func TestCheckFileVars(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "m.json")
	if err := os.WriteFile(good, []byte(`{"version":1,"mounts":[{"var":"APP_PATH_FILE","guest_path":"/run/secrets/f","secret":"APP_PATH_BLOB"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := checkFileVars(map[string]string{"APP_PATH_FILE": "/run/secrets/f"}, good); err != nil {
		t.Fatalf("matching manifest refused: %v", err)
	}
	if err := checkFileVars(map[string]string{"APP_PATH_FILE": "/local/f"}, good); err == nil {
		t.Fatal("mismatched path accepted")
	}
	if err := checkFileVars(map[string]string{"APP_PATH_FILE": "/run/secrets/f"}, ""); err == nil {
		t.Fatal("missing manifest accepted")
	}
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte(`{"version":2,"mounts":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := checkFileVars(map[string]string{"APP_PATH_FILE": "/x"}, bad); err == nil {
		t.Fatal("bad version accepted")
	}
	if err := checkFileVars(map[string]string{"PLAIN": "v"}, ""); err != nil {
		t.Fatalf("no file vars refused: %v", err)
	}
}

func TestDriftNames(t *testing.T) {
	missing, unmanaged := driftNames(
		[]string{"A", "B"},
		map[string]bool{"B": true, "C": true})
	if len(missing) != 1 || missing[0] != "A" {
		t.Fatalf("missing = %v", missing)
	}
	if len(unmanaged) != 1 || unmanaged[0] != "C" {
		t.Fatalf("unmanaged = %v", unmanaged)
	}
}

func TestBuildImportPayload(t *testing.T) {
	raw, values, err := buildImportPayload(
		map[string]string{"A": "v#1", "B": "plain"},
		[]string{"A", "B"})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "A=\"v#1\"\nB=\"plain\"\n" {
		t.Fatalf("payload = %q", raw)
	}
	if len(values) != 2 || values[0] != "v#1" {
		t.Fatalf("values = %q", values)
	}
	for _, tc := range []struct {
		name  string
		value string
	}{
		{"empty", ""},
		{"newline", "a\nb"},
		{"quote", `a"b`},
		{"backslash", `a\b`},
	} {
		if _, _, err := buildImportPayload(map[string]string{"A": tc.value}, []string{"A"}); err == nil {
			t.Fatalf("%s value accepted", tc.name)
		} else if strings.Contains(err.Error(), tc.value) && tc.value != "" {
			t.Fatalf("%s value echoed: %v", tc.name, err)
		}
	}
}

// stubFly installs a fake flyctl recording argv + stdin. Modes are
// driven by files in its dir: list.json (served to secrets list),
// machines.json (served to machine list), list2.json/machines2.json
// (served to the respective list AFTER a mutation call, for
// post-mutation verification tests), sleep-import (makes import
// sleep, for timeout tests), fail-<sub> (forces that subcommand to
// fail, e.g. fail-secrets-import, fail-machine-list; sleep-deploy
// (deploy sleeps, for timeout/cancel tests); STUB_SLEEP_SECS tunes
// sleep length (default 5)).
func stubFly(t *testing.T) (dir string) {
	t.Helper()
	dir = t.TempDir()
	script := `#!/usr/bin/env bash
echo "$@" >>"$STUB_DIR/calls.log"
sub="$1 $2"
if [ -f "$STUB_DIR/fail-$(echo "$sub" | tr ' ' '-')" ]; then
  echo "stub: forced $sub failure" >&2
  exit 1
fi
case "$sub" in
  "secrets list")
    if grep -q "secrets import" "$STUB_DIR/calls.log" 2>/dev/null && [ -f "$STUB_DIR/list2.json" ]; then
      cat "$STUB_DIR/list2.json"
    else
      cat "$STUB_DIR/list.json"
    fi;;
  "machine list")
    if grep -q "secrets deploy" "$STUB_DIR/calls.log" 2>/dev/null && [ -f "$STUB_DIR/machines2.json" ]; then
      cat "$STUB_DIR/machines2.json"
    else
      cat "$STUB_DIR/machines.json"
    fi;;
  "secrets import")
    if [ -f "$STUB_DIR/sleep-import" ]; then sleep "${STUB_SLEEP_SECS:-5}"; fi
    cat >"$STUB_DIR/stdin.bin"
    if [ -f "$STUB_DIR/big-import" ]; then head -c 2097152 /dev/zero | tr '\0' 'x'; echo; fi
    echo "staged 1 secret"; touch "$STUB_DIR/import-finished";;
  "secrets deploy")
    if [ -f "$STUB_DIR/sleep-deploy" ]; then sleep "${STUB_SLEEP_SECS:-5}"; fi
    if [ -f "$STUB_DIR/big-deploy" ]; then head -c 2097152 /dev/zero | tr '\0' 'x'; echo; fi
    echo "deployed"; touch "$STUB_DIR/deploy-finished";;
  "version --json") echo '{"Version":"stub-flyctl"}';;
  *) echo "stub: unexpected $sub" >&2; exit 2;;
esac
`
	p := filepath.Join(dir, "fly")
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STUB_DIR", dir)
	old := flyctlBin
	flyctlBin = p
	t.Cleanup(func() { flyctlBin = old })
	return dir
}

func stubCalls(t *testing.T, dir string) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "calls.log"))
	if err != nil {
		return nil
	}
	var out []string
	for _, ln := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if ln != "" {
			out = append(out, ln)
		}
	}
	return out
}

const syncDotEnv = "STUDIO_DATABASE_URL=postgres://db/x\nSTUDIO_OWNER_DATABASE_URL=postgres://db/y\nSTUDIO_GATEWAY_ORG_SECRET=gw-shhh\nOPENROUTER_API_KEY=ork-shhh\n"

func TestSecretsSyncDryRun(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[{"Name":"STUDIO_DATABASE_URL","Digest":"d"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	var buf bytes.Buffer
	err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev", "--app", "demo-app"}, &buf)
	if err != nil {
		t.Fatalf("dry run failed: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"STUDIO_DATABASE_URL", "drift:", "no writes performed"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
	for _, leak := range []string{"postgres://", "gw-shhh", "ork-shhh"} {
		if strings.Contains(out, leak) {
			t.Fatalf("output leaks value %q", leak)
		}
	}
	calls := stubCalls(t, stub)
	if len(calls) != 1 || !strings.Contains(calls[0], "secrets list") {
		t.Fatalf("dry run made mutating calls: %v", calls)
	}
}

func TestSecretsSyncApply(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	// Pre-import list lacks one secret; post-import list is stubbed
	// complete by rewriting the fixture mid-test is impossible, so the
	// fixture lists all four from the start (verify step passes).
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(
		`[{"Name":"STUDIO_DATABASE_URL"},{"Name":"STUDIO_OWNER_DATABASE_URL"},{"Name":"STUDIO_GATEWAY_ORG_SECRET"},{"Name":"OPENROUTER_API_KEY"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev", "--app", "demo-app",
		"--receipt-file", receipt, "--apply"}, &buf)
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	calls := stubCalls(t, stub)
	joined := strings.Join(calls, "\n")
	if !strings.Contains(joined, "secrets import --stage -a demo-app") {
		t.Fatalf("no staged import in %v", calls)
	}
	if strings.Contains(joined, "secrets deploy") {
		t.Fatalf("apply path deployed: %v", calls)
	}
	stdin, err := os.ReadFile(filepath.Join(stub, "stdin.bin"))
	if err != nil {
		t.Fatal(err)
	}
	want := "OPENROUTER_API_KEY=\"ork-shhh\"\n" +
		"STUDIO_DATABASE_URL=\"postgres://db/x\"\n" +
		"STUDIO_GATEWAY_ORG_SECRET=\"gw-shhh\"\n" +
		"STUDIO_OWNER_DATABASE_URL=\"postgres://db/y\"\n"
	if string(stdin) != want {
		t.Fatalf("stdin = %q", stdin)
	}
	// argv carries no values.
	for _, c := range calls {
		for _, v := range []string{"postgres://", "gw-shhh", "ork-shhh"} {
			if strings.Contains(c, v) {
				t.Fatalf("argv leaks value: %q", c)
			}
		}
	}
	// Receipt carries names only.
	rraw, err := os.ReadFile(receipt)
	if err != nil {
		t.Fatal(err)
	}
	var rec map[string]any
	if err := json.Unmarshal(rraw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["mode"] != "staged" || rec["deployed"] != false || rec["status"] != "succeeded" {
		t.Fatalf("receipt = %v", rec)
	}
	// Intent precedes the final receipt.
	iraw, err := os.ReadFile(receipt + ".pending")
	if err != nil {
		t.Fatalf("intent missing: %v", err)
	}
	var intent map[string]any
	if err := json.Unmarshal(iraw, &intent); err != nil {
		t.Fatal(err)
	}
	if intent["status"] != "pending" || intent["op"] != "import" || intent["app"] != "demo-app" {
		t.Fatalf("intent = %v", intent)
	}
	for _, v := range []string{"postgres://", "gw-shhh", "ork-shhh"} {
		if strings.Contains(string(rraw), v) {
			t.Fatalf("receipt leaks value %q", v)
		}
	}
	if buf.String() != "" {
		for _, v := range []string{"postgres://", "gw-shhh", "ork-shhh"} {
			if strings.Contains(buf.String(), v) {
				t.Fatalf("stdout leaks value %q", v)
			}
		}
	}
}

func TestSecretsSyncRejectsApplyNow(t *testing.T) {
	// Activation left secrets-sync: the flag must not exist, so a
	// stale --apply-now invocation fails instead of deploying.
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	var buf bytes.Buffer
	err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev", "--app", "demo-app",
		"--receipt-file", filepath.Join(dir, "r.json"), "--apply-now"}, &buf)
	if err == nil {
		t.Fatal("--apply-now accepted by secrets-sync")
	}
	for _, c := range stubCalls(t, stub) {
		if strings.Contains(c, "secrets deploy") || strings.Contains(c, "secrets import") {
			t.Fatalf("rejected invocation still mutated: %q", c)
		}
	}
}

// stubActivateSeams fakes the interactive terminal for activate tests.
func stubActivateSeams(t *testing.T, input string, tty bool) {
	t.Helper()
	oldIn, oldTerm := activateStdin, activateTerminal
	activateStdin = func() io.Reader { return strings.NewReader(input) }
	activateTerminal = func() bool { return tty }
	t.Cleanup(func() { activateStdin, activateTerminal = oldIn, oldTerm })
}

func TestSecretsActivate(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(
		`[{"Name":"A"},{"Name":"B"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "machines.json"), []byte(
		`[{"id":"m1","state":"started"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	stubActivateSeams(t, "ACTIVATE demo-app\n", true)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	err := runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt}, &buf)
	if err != nil {
		t.Fatalf("activate failed: %v", err)
	}
	calls := stubCalls(t, stub)
	var listIdx, deployIdx, invIdx = -1, -1, -1
	for i, c := range calls {
		if strings.Contains(c, "secrets list") && listIdx < 0 {
			listIdx = i
		}
		if strings.Contains(c, "secrets deploy") {
			deployIdx = i
		}
		if strings.Contains(c, "machine list") && invIdx < 0 {
			invIdx = i
		}
		if strings.Contains(c, "secrets import") {
			t.Fatalf("activation wrote vault values: %q", c)
		}
	}
	if invIdx < 0 || listIdx < 0 || deployIdx < 0 || deployIdx < listIdx {
		t.Fatalf("wrong sequence: %v", calls)
	}
	rraw, err := os.ReadFile(receipt)
	if err != nil {
		t.Fatal(err)
	}
	var rec map[string]any
	if err := json.Unmarshal(rraw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["mode"] != "activated" || rec["deployed"] != true || rec["app"] != "demo-app" {
		t.Fatalf("receipt = %v", rec)
	}
	if rec["status"] != "succeeded" || rec["rollout"] != "rollout_complete" {
		t.Fatalf("receipt = %v", rec)
	}
	if _, ok := rec["managed"]; ok {
		t.Fatalf("activation receipt carries sync state: %v", rec)
	}
	if !strings.Contains(buf.String(), "ACTIVATE demo-app") {
		t.Fatalf("challenge missing from output:\n%s", buf.String())
	}
	// Intent binds the confirmation: app, staged digest, timestamp.
	iraw, err := os.ReadFile(receipt + ".pending")
	if err != nil {
		t.Fatalf("intent missing: %v", err)
	}
	var intent map[string]any
	if err := json.Unmarshal(iraw, &intent); err != nil {
		t.Fatal(err)
	}
	if intent["op"] != "activate" || intent["staged_digest"] == "" || intent["confirm_utc"] == "" {
		t.Fatalf("intent = %v", intent)
	}
}

func TestSecretsActivateRefusals(t *testing.T) {
	dir := t.TempDir()
	stubFly(t)
	var buf bytes.Buffer
	if err := runDevSecretsActivate([]string{"--app", "BAD APP!", "--receipt-file", filepath.Join(dir, "r.json")}, &buf); err == nil {
		t.Fatal("bad app name accepted")
	}
	if err := runDevSecretsActivate([]string{"--app", "demo-app"}, &buf); err == nil {
		t.Fatal("missing receipt accepted")
	}
}

func TestSecretsSyncRefusals(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	var buf bytes.Buffer
	// Both apply flags.
	if err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev", "--app", "a",
		"--apply", "--apply-now", "--receipt-file", filepath.Join(dir, "r.json")}, &buf); err == nil {
		t.Fatal("apply+apply-now accepted")
	}
	// Apply without receipt.
	if err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev", "--app", "a",
		"--apply"}, &buf); err == nil {
		t.Fatal("apply without receipt accepted")
	}
	// Bad app name.
	if err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev", "--app", "BAD APP!"}, &buf); err == nil {
		t.Fatal("bad app name accepted")
	}
	// Unknown dotenv key refused by the loader.
	badEnv := writeEnvFile(t, dir, "bad.env", "BOGUS_KEY=x\n", 0o600)
	if err := runDevSecretsSync([]string{"--env-file", badEnv, "--env", "dev", "--app", "a"}, &buf); err == nil {
		t.Fatal("unknown dotenv key accepted")
	}
	// *_FILE var without manifest refused.
	fileEnv := writeEnvFile(t, dir, "f.env", syncDotEnv+"MINIAPP_KEYS_FILE=/local/k.json\n", 0o600)
	if err := runDevSecretsSync([]string{"--env-file", fileEnv, "--env", "dev", "--app", "a"}, &buf); err == nil {
		t.Fatal("unmapped _FILE var accepted")
	} else if !strings.Contains(err.Error(), "manifest") {
		t.Fatalf("wrong error: %v", err)
	}
}

// --- F1: confirmation ---

func TestConfirmActivateExact(t *testing.T) {
	var buf bytes.Buffer
	rec, err := confirmActivate(&buf, strings.NewReader("ACTIVATE demo-app\n"), true,
		"demo-app", []string{"B", "A"}, "none")
	if err != nil {
		t.Fatalf("exact challenge refused: %v", err)
	}
	if rec.App != "demo-app" || rec.StagedDigest == "" || rec.UTC == "" {
		t.Fatalf("confirm = %+v", rec)
	}
	out := buf.String()
	for _, want := range []string{"ACTIVATE demo-app", "restarts Machines", rec.StagedDigest[:12]} {
		if !strings.Contains(out, want) {
			t.Fatalf("prompt missing %q:\n%s", want, out)
		}
	}
	// Digest is order-independent.
	var buf2 bytes.Buffer
	rec2, err := confirmActivate(&buf2, strings.NewReader("ACTIVATE demo-app\n"), true,
		"demo-app", []string{"A", "B"}, "none")
	if err != nil {
		t.Fatal(err)
	}
	if rec2.StagedDigest != rec.StagedDigest {
		t.Fatal("staged digest depends on name order")
	}
}

func TestConfirmActivateRefusals(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		tty   bool
	}{
		{"wrong-app", "ACTIVATE other-app\n", true},
		{"lowercase", "activate demo-app\n", true},
		{"trailing-space", "ACTIVATE demo-app \n", true},
		{"leading-space", " ACTIVATE demo-app\n", true},
		{"empty-line", "\n", true},
		{"eof", "", true},
		{"no-tty", "ACTIVATE demo-app\n", false},
	} {
		var buf bytes.Buffer
		if _, err := confirmActivate(&buf, strings.NewReader(tc.input), tc.tty,
			"demo-app", []string{"A"}, "none"); err == nil {
			t.Fatalf("%s accepted", tc.name)
		}
	}
}

func TestActivateRefusalMakesNoMutation(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[{"Name":"A"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "machines.json"), []byte(`[{"id":"m1","state":"started"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		input string
		tty   bool
	}{
		{"mismatch", "ACTIVATE wrong\n", true},
		{"no-tty", "ACTIVATE demo-app\n", false},
	} {
		stubActivateSeams(t, tc.input, tc.tty)
		receipt := filepath.Join(dir, tc.name+".json")
		var buf bytes.Buffer
		if err := runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt}, &buf); err == nil {
			t.Fatalf("%s: refusal bypassed", tc.name)
		}
		for _, c := range stubCalls(t, stub) {
			if strings.Contains(c, "secrets deploy") {
				t.Fatalf("%s: refused activation deployed", tc.name)
			}
		}
		if _, err := os.Stat(receipt); !os.IsNotExist(err) {
			t.Fatalf("%s: refused activation wrote a receipt", tc.name)
		}
		if _, err := os.Stat(receipt + ".pending"); !os.IsNotExist(err) {
			t.Fatalf("%s: refused activation wrote an intent", tc.name)
		}
	}
}

// --- F2: validator/encoder agreement ---

func TestFlyValueAgreement(t *testing.T) {
	values := []string{"plain", "v#1", "a b", "ünïcödé-✓", "0",
		"k=v", "x",
		"", "a\nb", "a\rb", "a\tb", `a"b`, `a\b`, "a\x7fb", "a\x00b",
		"a\x01b", "a\x1fb", "a\u0080b", "a\u009fb", "a\xffb", "\xff\xfe"}
	values = append(values, strings.Repeat("v", 65536))
	for _, v := range values {
		want := flyValueOK(v)
		raw, _, err := buildImportPayload(map[string]string{"A": v}, []string{"A"})
		if (err == nil) != want {
			t.Fatalf("value %q: predicate=%v payload-accept=%v", v, want, err == nil)
		}
		if err != nil {
			if v != "" && strings.Contains(err.Error(), v) {
				t.Fatalf("value echoed in error: %v", err)
			}
			continue
		}
		// Accepted values render byte-exact: one line, no added
		// escapes or transforms beyond the quote layer.
		if want, got := "A=\""+v+"\"\n", string(raw); got != want {
			t.Fatalf("value %q rendered %q", v, got)
		}
	}
}

// --- F3: receipt lifecycle ---

func TestPublishNoReplace(t *testing.T) {
	dir := t.TempDir()
	// R5B: the parent must exist (publication never creates it).
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "sub", "r.json")
	if err := publishFileNoReplace(p, []byte("one\n")); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o", fi.Mode().Perm())
	}
	if err := publishFileNoReplace(p, []byte("two\n")); err == nil {
		t.Fatal("overwrite accepted")
	}
	raw, _ := os.ReadFile(p)
	if string(raw) != "one\n" {
		t.Fatalf("original clobbered: %q", raw)
	}
}

func TestPublishRefusesSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("precious\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := publishFileNoReplace(link, []byte("evil\n")); err == nil {
		t.Fatal("symlink accepted")
	} else if !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("wrong error: %v", err)
	}
	raw, _ := os.ReadFile(target)
	if string(raw) != "precious\n" {
		t.Fatal("symlink target clobbered")
	}
}

func TestPublishConcurrentWriters(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "r.json")
	const n = 8
	var wins atomic.Int32
	contents := make([]string, n)
	for i := range contents {
		contents[i] = strings.Repeat(string(rune('a'+i)), 100) + "\n"
	}
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if publishFileNoReplace(p, []byte(contents[i])) == nil {
				wins.Add(1)
			}
		}(i)
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("winners = %d, want exactly 1", wins.Load())
	}
	raw, _ := os.ReadFile(p)
	match := false
	for _, c := range contents {
		if string(raw) == c {
			match = true
		}
	}
	if !match {
		t.Fatal("final content matches no writer (torn write)")
	}
}

func TestPublishIntentRefusesWhenFinalExists(t *testing.T) {
	dir := t.TempDir()
	receipt := filepath.Join(dir, "r.json")
	if err := os.WriteFile(receipt, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := publishIntent(receipt, activationIntent{App: "a", Op: "import"}); err == nil {
		t.Fatal("intent published over existing final receipt")
	}
	if _, err := os.Stat(receipt + ".pending"); !os.IsNotExist(err) {
		t.Fatal("intent file created beside existing final")
	}
}

func TestSyncDryRunPublishesNoIntent(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	if err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
		"--app", "demo-app", "--receipt-file", receipt}, &buf); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(receipt)
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["status"] != "planned" {
		t.Fatalf("receipt = %v", rec)
	}
	if _, err := os.Stat(receipt + ".pending"); !os.IsNotExist(err) {
		t.Fatal("dry run published an intent")
	}
}

// --- F4: rollout classification ---

func TestClassifyRollout(t *testing.T) {
	for _, tc := range []struct {
		name string
		pre  []machineState
		post []machineState
		want string
	}{
		{"all-started", []machineState{{"m1", "started"}}, []machineState{{"m1", "started"}}, "rollout_complete"},
		{"stopped-stable", []machineState{{"m1", "stopped"}}, []machineState{{"m1", "stopped"}}, "rollout_complete"},
		{"empty", nil, nil, "rollout_complete"},
		{"missing", []machineState{{"m1", "started"}}, nil, "rollout_incomplete"},
		{"unexpected-stop", []machineState{{"m1", "started"}}, []machineState{{"m1", "stopped"}}, "rollout_incomplete"},
		{"unknown-state", []machineState{{"m1", "started"}}, []machineState{{"m1", "suspended"}}, "rollout_unknown"},
		{"blank-state", []machineState{{"m1", "started"}}, []machineState{{"m1", ""}}, "rollout_unknown"},
		{"post-only", nil, []machineState{{"m9", "started"}}, "rollout_unknown"},
		{"mixed-incomplete-wins",
			[]machineState{{"m1", "started"}, {"m2", "started"}},
			[]machineState{{"m1", "suspended"}},
			"rollout_incomplete"},
	} {
		got, details := classifyRollout(tc.pre, tc.post)
		if got != tc.want {
			t.Fatalf("%s: got %s want %s (%v)", tc.name, got, tc.want, details)
		}
	}
}

func TestFlyMachineInventoryParsing(t *testing.T) {
	stub := stubFly(t)
	mk := func(body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(stub, "machines.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mk(`[{"id":"m1","state":"started"},{"ID":"m2","State":"stopped"}]`)
	inv, err := flyMachineInventory("demo-app")
	if err != nil {
		t.Fatal(err)
	}
	if len(inv) != 2 || inv[0].ID != "m1" || inv[1].State != "stopped" {
		t.Fatalf("inv = %+v", inv)
	}
	mk(`[{"id":"m1"}]`)
	inv, err = flyMachineInventory("demo-app")
	if err != nil {
		t.Fatal(err)
	}
	if len(inv) != 1 || inv[0].State != "" {
		t.Fatalf("missing state should land in unknown bucket: %+v", inv)
	}
	mk(`not json`)
	if _, err := flyMachineInventory("demo-app"); err == nil {
		t.Fatal("garbage inventory accepted")
	}
	mk(`[{"state":"started"}]`)
	if _, err := flyMachineInventory("demo-app"); err == nil {
		t.Fatal("id-less row accepted")
	}
	mk(`{"id":"m1"}`)
	if _, err := flyMachineInventory("demo-app"); err == nil {
		t.Fatal("non-array inventory accepted")
	}
}

func TestActivateRolloutIncomplete(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[{"Name":"A"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "machines.json"),
		[]byte(`[{"id":"m1","state":"started"},{"id":"m2","state":"started"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	// Post-deploy: one machine vanishes.
	if err := os.WriteFile(filepath.Join(stub, "machines2.json"),
		[]byte(`[{"id":"m1","state":"started"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	stubActivateSeams(t, "ACTIVATE demo-app\n", true)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	err := runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt}, &buf)
	if err == nil || !strings.Contains(err.Error(), "rollout_incomplete") {
		t.Fatalf("err = %v", err)
	}
	raw, _ := os.ReadFile(receipt)
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["status"] != "succeeded" || rec["rollout"] != "rollout_incomplete" {
		t.Fatalf("receipt = %v", rec)
	}
	if !strings.Contains(string(raw), `"missing"`) {
		t.Fatalf("per-machine detail missing: %s", raw)
	}
}

// --- F5: failure-path matrix (sync) ---

func TestSyncPreMutationFailureLeavesCleanState(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`not json`), 0o644); err != nil {
		t.Fatal(err)
	}
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	if err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
		"--app", "demo-app", "--receipt-file", receipt, "--apply"}, &buf); err == nil {
		t.Fatal("unreadable pre-list accepted")
	}
	if _, err := os.Stat(receipt); !os.IsNotExist(err) {
		t.Fatal("pre-mutation failure wrote a receipt")
	}
	if _, err := os.Stat(receipt + ".pending"); !os.IsNotExist(err) {
		t.Fatal("pre-mutation failure wrote an intent")
	}
}

func TestSyncImportFailure(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "fail-secrets-import"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
		"--app", "demo-app", "--receipt-file", receipt, "--apply"}, &buf)
	if err == nil || !strings.Contains(err.Error(), "import:") {
		t.Fatalf("err = %v", err)
	}
	raw, rerr := os.ReadFile(receipt)
	if rerr != nil {
		t.Fatalf("failed run left no receipt: %v", rerr)
	}
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["status"] != "failed" {
		t.Fatalf("receipt = %v", rec)
	}
	for _, v := range []string{"postgres://", "gw-shhh", "ork-shhh"} {
		if strings.Contains(string(raw), v) {
			t.Fatalf("failure receipt leaks value %q", v)
		}
		if strings.Contains(buf.String(), v) {
			t.Fatalf("failure output leaks value %q", v)
		}
	}
}

func TestSyncImportTimeoutIsUnknown(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	// Hang margin: 1s stub vs 50ms timeout (20x) proves the same
	// timeout-before-completion as the 5s default, per the file's
	// own STUB_SLEEP_SECS=1 convention for cancel tests.
	t.Setenv("STUB_SLEEP_SECS", "1")
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "sleep-import"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := flyTimeout
	flyTimeout = 50 * time.Millisecond
	t.Cleanup(func() { flyTimeout = old })
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	if err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
		"--app", "demo-app", "--receipt-file", receipt, "--apply"}, &buf); err == nil {
		t.Fatal("timed-out import accepted")
	}
	raw, _ := os.ReadFile(receipt)
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["status"] != "outcome_unknown" {
		t.Fatalf("receipt = %v", rec)
	}
}

func TestSyncVerifyFailuresAreUnknown(t *testing.T) {
	for _, tc := range []struct {
		name  string
		list2 string
		want  string
	}{
		{"unreadable", "not json", "verify unreadable"},
		{"missing-name", `[{"Name":"STUDIO_DATABASE_URL"}]`, "missing after import"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			stub := stubFly(t)
			if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[]`), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(stub, "list2.json"), []byte(tc.list2), 0o644); err != nil {
				t.Fatal(err)
			}
			env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
			receipt := filepath.Join(dir, "r.json")
			var buf bytes.Buffer
			err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
				"--app", "demo-app", "--receipt-file", receipt, "--apply"}, &buf)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v", err)
			}
			raw, _ := os.ReadFile(receipt)
			var rec map[string]any
			if err := json.Unmarshal(raw, &rec); err != nil {
				t.Fatal(err)
			}
			if rec["status"] != "outcome_unknown" {
				t.Fatalf("receipt = %v", rec)
			}
		})
	}
}

// --- F5: failure-path matrix (activate) ---

func TestActivatePreMutationFailureLeavesCleanState(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "fail-machine-list"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	stubActivateSeams(t, "ACTIVATE demo-app\n", true)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	if err := runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt}, &buf); err == nil {
		t.Fatal("failed pre-inventory accepted")
	}
	if _, err := os.Stat(receipt); !os.IsNotExist(err) {
		t.Fatal("pre-mutation failure wrote a receipt")
	}
	if _, err := os.Stat(receipt + ".pending"); !os.IsNotExist(err) {
		t.Fatal("pre-mutation failure wrote an intent")
	}
}

func TestActivateDeployFailure(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[{"Name":"A"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "machines.json"), []byte(`[{"id":"m1","state":"started"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "fail-secrets-deploy"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	stubActivateSeams(t, "ACTIVATE demo-app\n", true)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	err := runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt}, &buf)
	if err == nil || !strings.Contains(err.Error(), "deploy:") {
		t.Fatalf("err = %v", err)
	}
	raw, rerr := os.ReadFile(receipt)
	if rerr != nil {
		t.Fatalf("failed run left no receipt: %v", rerr)
	}
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["status"] != "failed" {
		t.Fatalf("receipt = %v", rec)
	}
	if _, err := os.Stat(receipt + ".pending"); err != nil {
		t.Fatal("failed run left no intent")
	}
}

func TestActivatePostInventoryUnknown(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[{"Name":"A"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "machines.json"), []byte(`[{"id":"m1","state":"started"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "machines2.json"), []byte(`not json`), 0o644); err != nil {
		t.Fatal(err)
	}
	stubActivateSeams(t, "ACTIVATE demo-app\n", true)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	err := runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt}, &buf)
	if err == nil || !strings.Contains(err.Error(), "outcome unknown") {
		t.Fatalf("err = %v", err)
	}
	raw, _ := os.ReadFile(receipt)
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["status"] != "outcome_unknown" {
		t.Fatalf("receipt = %v", rec)
	}
}

// --- F6: bounded runner ---

func TestRunFlyOutputCap(t *testing.T) {
	stub := stubFly(t)
	big := bytes.Repeat([]byte("x"), flyOutputCap+1024)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := runFlyCtx(context.Background(), nil, "secrets", "list", "--json", "-a", "demo-app")
	if err == nil || !strings.Contains(err.Error(), "exceeded bound") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunFlyCancel(t *testing.T) {
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "sleep-import"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := runFlyCtx(ctx, []byte("x"), "secrets", "import", "--stage", "-a", "demo-app")
	var canceled *flyCanceledError
	if !errors.As(err, &canceled) {
		t.Fatalf("err = %v", err)
	}
}

func TestRunFlyTimeoutTyped(t *testing.T) {
	stub := stubFly(t)
	t.Setenv("STUB_SLEEP_SECS", "1") // 20x margin over the 50ms timeout; same proof as 5s
	if err := os.WriteFile(filepath.Join(stub, "sleep-import"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := flyTimeout
	flyTimeout = 50 * time.Millisecond
	t.Cleanup(func() { flyTimeout = old })
	_, err := runFlyCtx(context.Background(), []byte("x"), "secrets", "import", "--stage", "-a", "demo-app")
	var timeout *flyTimeoutError
	if !errors.As(err, &timeout) {
		t.Fatalf("err = %v", err)
	}
	if !isAmbiguous(err) {
		t.Fatal("timeout not classified ambiguous")
	}
	if isAmbiguous(errors.New("boom")) {
		t.Fatal("plain error classified ambiguous")
	}
}

// --- F7: manifest digest ---

func TestManifestDigestStable(t *testing.T) {
	dir := t.TempDir()
	ordered := writeEnvFile(t, dir, "m1.json", `{"version":1,"mounts":[
{"var":"A","guest_path":"/run/a","secret":"S1"},
{"var":"B","guest_path":"/run/b","secret":"S2"}]}`, 0o600)
	shuffled := writeEnvFile(t, dir, "m2.json", `{"mounts": [ {"secret":"S2","guest_path":"/run/b","var":"B"} , {"var":"A","guest_path":"/run/a","secret":"S1"} ], "version": 1}`, 0o600)
	d1, err := loadManifestDigest(ordered)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := loadManifestDigest(shuffled)
	if err != nil {
		t.Fatal(err)
	}
	if d1 != d2 || len(d1) != 64 {
		t.Fatalf("d1=%s d2=%s", d1, d2)
	}
	changed := writeEnvFile(t, dir, "m3.json", `{"version":1,"mounts":[{"var":"A","guest_path":"/run/other","secret":"S1"}]}`, 0o600)
	d3, err := loadManifestDigest(changed)
	if err != nil {
		t.Fatal(err)
	}
	if d3 == d1 {
		t.Fatal("content change left digest unchanged")
	}
	bad := writeEnvFile(t, dir, "m4.json", `{"version":9,"mounts":[]}`, 0o600)
	if _, err := loadManifestDigest(bad); err == nil {
		t.Fatal("invalid manifest digested")
	}
}

func TestManifestDigestRecorded(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(
		`[{"Name":"STUDIO_DATABASE_URL"},{"Name":"STUDIO_OWNER_DATABASE_URL"},{"Name":"STUDIO_GATEWAY_ORG_SECRET"},{"Name":"OPENROUTER_API_KEY"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	man := writeEnvFile(t, dir, "m.json", `{"version":1,"mounts":[{"var":"MINIAPP_KEYS_FILE","guest_path":"/run/secrets/k","secret":"BLOB"}]}`, 0o600)
	env := writeEnvFile(t, dir, "d.env", syncDotEnv+"MINIAPP_KEYS_FILE=/run/secrets/k\n", 0o600)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	if err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
		"--app", "demo-app", "--manifest-file", man, "--receipt-file", receipt, "--apply"}, &buf); err != nil {
		t.Fatalf("apply with manifest failed: %v", err)
	}
	want, _ := loadManifestDigest(man)
	raw, _ := os.ReadFile(receipt)
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["manifest_digest"] != want || rec["manifest"] != man {
		t.Fatalf("receipt = %v", rec)
	}
}

// --- R1: output-cap ambiguity ---

func TestSyncImportOutputCapUnknown(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "big-import"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
		"--app", "demo-app", "--receipt-file", receipt, "--apply"}, &buf)
	if err == nil {
		t.Fatal("cap-tripped import reported success")
	}
	// Mutation was invoked, and the cap killed the child before it
	// could finish (no finish marker).
	joined := strings.Join(stubCalls(t, stub), "\n")
	if !strings.Contains(joined, "secrets import --stage -a demo-app") {
		t.Fatalf("import never invoked: %v", stubCalls(t, stub))
	}
	if _, serr := os.Stat(filepath.Join(stub, "import-finished")); !os.IsNotExist(serr) {
		t.Fatal("child ran to completion despite 2 MiB output (cap did not kill)")
	}
	raw, rerr := os.ReadFile(receipt)
	if rerr != nil {
		t.Fatalf("ambiguous run left no receipt: %v", rerr)
	}
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["status"] != "outcome_unknown" {
		t.Fatalf("receipt = %v", rec)
	}
	note, _ := rec["note"].(string)
	bound := strconv.Itoa(flyOutputCap)
	if note == "" || !strings.Contains(note, "import:") || !strings.Contains(note, bound) {
		t.Fatalf("note = %q (must name the %s-byte bound)", note, bound)
	}
	for _, v := range []string{"postgres://", "gw-shhh", "ork-shhh"} {
		if strings.Contains(note, v) || strings.Contains(string(raw), v) || strings.Contains(buf.String(), v) {
			t.Fatalf("cap-trip evidence leaks value %q", v)
		}
	}
	if _, err := os.Stat(receipt + ".pending"); err != nil {
		t.Fatal("ambiguous run left no intent")
	}
}

func TestActivateDeployOutputCapUnknown(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[{"Name":"A"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "machines.json"), []byte(`[{"id":"m1","state":"started"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "big-deploy"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	stubActivateSeams(t, "ACTIVATE demo-app\n", true)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	err := runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt}, &buf)
	if err == nil {
		t.Fatal("cap-tripped deploy reported success")
	}
	calls := stubCalls(t, stub)
	joined := strings.Join(calls, "\n")
	if !strings.Contains(joined, "secrets deploy") {
		t.Fatalf("deploy never invoked: %v", calls)
	}
	if _, serr := os.Stat(filepath.Join(stub, "deploy-finished")); !os.IsNotExist(serr) {
		t.Fatal("child ran to completion despite 2 MiB output (cap did not kill)")
	}
	// No post-deploy verification is attempted after an ambiguous
	// deploy: exactly one inventory call (the pre-deploy one).
	if n := strings.Count(joined, "machine list"); n != 1 {
		t.Fatalf("machine list calls = %d, want 1 (no post-ambiguous-deploy verify)", n)
	}
	raw, rerr := os.ReadFile(receipt)
	if rerr != nil {
		t.Fatalf("ambiguous run left no receipt: %v", rerr)
	}
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["status"] != "outcome_unknown" {
		t.Fatalf("receipt = %v", rec)
	}
	note, _ := rec["note"].(string)
	bound := strconv.Itoa(flyOutputCap)
	if note == "" || !strings.Contains(note, "deploy:") || !strings.Contains(note, bound) {
		t.Fatalf("note = %q (must name the %s-byte bound)", note, bound)
	}
	if _, err := os.Stat(receipt + ".pending"); err != nil {
		t.Fatal("ambiguous run left no intent")
	}
}

func TestSyncPreflightOutputCapClean(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	big := bytes.Repeat([]byte("x"), flyOutputCap+1024)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	if err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
		"--app", "demo-app", "--receipt-file", receipt, "--apply"}, &buf); err == nil {
		t.Fatal("cap-tripped preflight accepted")
	}
	// Read-only failure implies no mutation: zero files.
	if _, err := os.Stat(receipt); !os.IsNotExist(err) {
		t.Fatal("preflight cap-trip wrote a receipt")
	}
	if _, err := os.Stat(receipt + ".pending"); !os.IsNotExist(err) {
		t.Fatal("preflight cap-trip wrote an intent")
	}
	for _, c := range stubCalls(t, stub) {
		if strings.Contains(c, "secrets import") {
			t.Fatalf("mutation attempted after preflight cap-trip: %q", c)
		}
	}
}

// --- R2: strict bounded manifest loading ---

func TestLoadManifestStrict(t *testing.T) {
	dir := t.TempDir()
	valid := `{"version":1,"mounts":[{"var":"A","guest_path":"/run/a","secret":"S1"}]}`
	mk := func(name, body string) string {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	if _, err := loadManifest(mk("ok.json", valid)); err != nil {
		t.Fatalf("valid manifest refused: %v", err)
	}
	if _, err := loadManifest(mk("ws.json", valid+"  \n\t\n")); err != nil {
		t.Fatalf("trailing whitespace refused: %v", err)
	}
	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{"second-object", valid + `{"version":1}`, "trailing data"},
		{"second-scalar", valid + ` 7`, "trailing data"},
		{"garbage", valid + ` xxx`, "invalid"},
		{"truncated", `{"version":1,"mounts":[`, "invalid"},
		{"empty", ``, "invalid"},
		{"bad-version", `{"version":9,"mounts":[]}`, "unsupported version"},
		{"unknown-field", `{"version":1,"mounts":[],"zzz":1}`, "invalid"},
	} {
		_, err := loadManifest(mk(tc.name+".json", tc.body))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: err = %v, want %q", tc.name, err, tc.want)
		}
		if strings.Contains(err.Error(), "S1") {
			t.Fatalf("%s: error echoes manifest content: %v", tc.name, err)
		}
	}
	// Size boundary: exactly cap (whitespace-padded valid doc)
	// accepted; cap+1 refused before unbounded allocation.
	padded := valid + strings.Repeat(" ", maxManifestBytes-len(valid))
	if _, err := loadManifest(mk("cap.json", padded)); err != nil {
		t.Fatalf("cap-sized manifest refused: %v", err)
	}
	over := mk("over.json", strings.Repeat("x", maxManifestBytes+1))
	if _, err := loadManifest(over); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("oversize: err = %v", err)
	}
}

func TestManifestSecretMappingSensitivity(t *testing.T) {
	dir := t.TempDir()
	mk := func(secret string) string {
		t.Helper()
		p := filepath.Join(dir, secret+".json")
		body := `{"version":1,"mounts":[{"var":"A","guest_path":"/run/a","secret":"` + secret + `"}]}`
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	d1, err := loadManifestDigest(mk("S1"))
	if err != nil {
		t.Fatal(err)
	}
	d2, err := loadManifestDigest(mk("S2"))
	if err != nil {
		t.Fatal(err)
	}
	if d1 == d2 {
		t.Fatal("secret-mapping change left digest unchanged")
	}
}

func TestActivateManifestDigestRecorded(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[{"Name":"A"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "machines.json"), []byte(`[{"id":"m1","state":"started"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	man := writeEnvFile(t, dir, "m.json", `{"version":1,"mounts":[{"var":"A","guest_path":"/run/a","secret":"S1"}]}`, 0o600)
	stubActivateSeams(t, "ACTIVATE demo-app\n", true)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	if err := runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt,
		"--manifest-file", man}, &buf); err != nil {
		t.Fatalf("activate with manifest failed: %v", err)
	}
	want, _ := loadManifestDigest(man)
	raw, _ := os.ReadFile(receipt)
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["manifest_digest"] != want || rec["manifest"] != man {
		t.Fatalf("receipt = %v", rec)
	}
	// The intent carries the independently validated digest too.
	iraw, _ := os.ReadFile(receipt + ".pending")
	var intent map[string]any
	if err := json.Unmarshal(iraw, &intent); err != nil {
		t.Fatal(err)
	}
	if intent["manifest_digest"] != want {
		t.Fatalf("intent = %v", intent)
	}
}

// --- R3: rollout receipt consistency ---

func TestRolloutReceiptConsistent(t *testing.T) {
	run := func(t *testing.T, pre, post string) map[string]any {
		t.Helper()
		dir := t.TempDir()
		stub := stubFly(t)
		if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[{"Name":"A"}]`), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(stub, "machines.json"), []byte(pre), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(stub, "machines2.json"), []byte(post), 0o644); err != nil {
			t.Fatal(err)
		}
		stubActivateSeams(t, "ACTIVATE demo-app\n", true)
		receipt := filepath.Join(dir, "r.json")
		var buf bytes.Buffer
		_ = runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt}, &buf)
		raw, err := os.ReadFile(receipt)
		if err != nil {
			t.Fatal(err)
		}
		var rec map[string]any
		if err := json.Unmarshal(raw, &rec); err != nil {
			t.Fatal(err)
		}
		return rec
	}
	check := func(t *testing.T, rec map[string]any, wantRollout string) {
		t.Helper()
		if rec["status"] != "succeeded" || rec["rollout"] != wantRollout {
			t.Fatalf("receipt = %v", rec)
		}
		machines, _ := rec["machines"].([]any)
		note, _ := rec["note"].(string)
		if !strings.Contains(note, "rollout coverage:") || !strings.Contains(note, wantRollout) {
			t.Fatalf("note = %q", note)
		}
		if !strings.Contains(note, strconv.Itoa(len(machines))+" machines") {
			t.Fatalf("note count disagrees with detail: %q vs %d", note, len(machines))
		}
		allVerified := true
		for _, m := range machines {
			if mm, _ := m.(map[string]any); mm["result"] != "verified" {
				allVerified = false
			}
		}
		if (wantRollout == "rollout_complete") != allVerified {
			t.Fatalf("complete=%v but allVerified=%v (%v)", wantRollout == "rollout_complete", allVerified, rec["machines"])
		}
	}
	t.Run("complete", func(t *testing.T) {
		check(t, run(t, `[{"id":"m1","state":"started"}]`, `[{"id":"m1","state":"started"}]`), "rollout_complete")
	})
	t.Run("incomplete", func(t *testing.T) {
		check(t, run(t, `[{"id":"m1","state":"started"},{"id":"m2","state":"started"}]`, `[{"id":"m1","state":"started"}]`), "rollout_incomplete")
	})
	t.Run("empty", func(t *testing.T) {
		rec := run(t, `[]`, `[]`)
		check(t, rec, "rollout_complete")
		if machines, _ := rec["machines"].([]any); len(machines) != 0 {
			t.Fatalf("empty inventory produced detail: %v", machines)
		}
	})
}

// --- R5: intent identity + anchored publication ---

func TestIntentOpIdentity(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(
		`[{"Name":"STUDIO_DATABASE_URL"},{"Name":"STUDIO_OWNER_DATABASE_URL"},{"Name":"STUDIO_GATEWAY_ORG_SECRET"},{"Name":"OPENROUTER_API_KEY"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	if err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
		"--app", "demo-app", "--receipt-file", receipt, "--apply"}, &buf); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(receipt)
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	iraw, _ := os.ReadFile(receipt + ".pending")
	var intent map[string]any
	if err := json.Unmarshal(iraw, &intent); err != nil {
		t.Fatal(err)
	}
	opID, _ := intent["op_id"].(string)
	if len(opID) != 32 {
		t.Fatalf("op_id = %q, want 32 hex chars", opID)
	}
	for _, c := range opID {
		if !strings.ContainsRune("0123456789abcdef", c) {
			t.Fatalf("op_id = %q, want lowercase hex", opID)
		}
	}
	if rec["op_id"] != opID {
		t.Fatal("op_id not stable across finalization")
	}
	if intent["env"] != "dev" {
		t.Fatalf("intent env = %v", intent["env"])
	}
	managed, _ := json.Marshal(intent["managed_names"])
	recManaged, _ := json.Marshal(rec["managed"])
	if string(managed) != string(recManaged) || string(managed) == "null" {
		t.Fatalf("managed_names = %s, receipt managed = %s", managed, recManaged)
	}
	// Second invocation mints a distinct ID.
	receipt2 := filepath.Join(dir, "r2.json")
	if err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
		"--app", "demo-app", "--receipt-file", receipt2, "--apply"}, &buf); err != nil {
		t.Fatal(err)
	}
	iraw2, _ := os.ReadFile(receipt2 + ".pending")
	var intent2 map[string]any
	if err := json.Unmarshal(iraw2, &intent2); err != nil {
		t.Fatal(err)
	}
	if intent2["op_id"] == opID {
		t.Fatal("op_id reused across invocations")
	}
}

func TestPublishParentSemantics(t *testing.T) {
	dir := t.TempDir()
	// Missing parent refuses (never created).
	missing := filepath.Join(dir, "no-such-dir", "r.json")
	if err := publishFileNoReplace(missing, []byte("x\n")); err == nil {
		t.Fatal("missing parent accepted")
	} else if !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("wrong error: %v", err)
	}
	if _, serr := os.Stat(filepath.Join(dir, "no-such-dir")); !os.IsNotExist(serr) {
		t.Fatal("publication created the parent")
	}
	// File-as-parent refuses.
	fileParent := filepath.Join(dir, "file")
	if err := os.WriteFile(fileParent, []byte("f"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := publishFileNoReplace(filepath.Join(fileParent, "r.json"), []byte("x\n")); err == nil {
		t.Fatal("file-as-parent accepted")
	}
	// Symlinked FINAL parent refuses.
	real := filepath.Join(dir, "real")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	if err := publishFileNoReplace(filepath.Join(dir, "link", "r.json"), []byte("x\n")); err == nil {
		t.Fatal("symlinked final parent accepted")
	} else if !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("wrong error: %v", err)
	}
	if _, serr := os.Stat(filepath.Join(real, "r.json")); !os.IsNotExist(serr) {
		t.Fatal("publication followed the symlinked parent")
	}
	// Symlinked INTERMEDIATE component refuses.
	if err := os.MkdirAll(filepath.Join(dir, "a", "c"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "elsewhere"), 0o755); err != nil {
		t.Fatal(err)
	}
	// a/link -> ../elsewhere ; receipt a/link/r.json must refuse.
	if err := os.Symlink(filepath.Join(dir, "elsewhere"), filepath.Join(dir, "a", "link")); err != nil {
		t.Fatal(err)
	}
	if err := publishFileNoReplace(filepath.Join(dir, "a", "link", "r.json"), []byte("x\n")); err == nil {
		t.Fatal("symlinked intermediate component accepted")
	} else if !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("wrong error: %v", err)
	}
	if _, serr := os.Stat(filepath.Join(dir, "elsewhere", "r.json")); !os.IsNotExist(serr) {
		t.Fatal("publication followed the intermediate symlink")
	}
	// Negative control: identical layouts without symlinks succeed.
	if err := publishFileNoReplace(filepath.Join(real, "ok.json"), []byte("ok\n")); err != nil {
		t.Fatalf("real dir refused: %v", err)
	}
	if err := publishFileNoReplace(filepath.Join(dir, "a", "c", "ok.json"), []byte("ok\n")); err != nil {
		t.Fatalf("real nested dir refused: %v", err)
	}
	// Directory destination refuses without modification.
	d := filepath.Join(dir, "adir")
	if err := os.Mkdir(d, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := publishFileNoReplace(d, []byte("x\n")); err == nil {
		t.Fatal("directory destination accepted")
	}
	// Relative path with symlinked intermediate refuses.
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(cwd) })
	if err := publishFileNoReplace(filepath.Join("a", "link", "rel.json"), []byte("x\n")); err == nil {
		t.Fatal("relative symlinked intermediate accepted")
	}
	if err := publishFileNoReplace(filepath.Join("a", "c", "rel-ok.json"), []byte("ok\n")); err != nil {
		t.Fatalf("relative real dir refused: %v", err)
	}
}

// --- R4: second-order coverage pins ---

// cancelOnCall overrides the flyctl parent context with one the test
// cancels when substr appears in the stub call log.
func cancelOnCall(t *testing.T, stub, substr string) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	old := flyParentCtx
	flyParentCtx = func() context.Context { return ctx }
	t.Cleanup(func() { flyParentCtx = old; cancel() })
	go func() {
		defer cancel() // never hang the test if the call never starts
		for range 2000 {
			raw, _ := os.ReadFile(filepath.Join(stub, "calls.log"))
			if strings.Contains(string(raw), substr) {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
}

// plantOnCall creates path (0600) once substr appears in the call log.
func plantOnCall(t *testing.T, stub, substr, path string) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 2000 {
			raw, _ := os.ReadFile(filepath.Join(stub, "calls.log"))
			if strings.Contains(string(raw), substr) {
				os.WriteFile(path, []byte("{}\n"), 0o600)
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	t.Cleanup(func() { <-done })
}

func TestSyncImportCancelUnknown(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	t.Setenv("STUB_SLEEP_SECS", "1")
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "sleep-import"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cancelOnCall(t, stub, "secrets import")
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
		"--app", "demo-app", "--receipt-file", receipt, "--apply"}, &buf)
	if err == nil {
		t.Fatal("canceled import reported success")
	}
	if !strings.Contains(strings.Join(stubCalls(t, stub), "\n"), "secrets import") {
		t.Fatal("import never started (cancel fired too early to test)")
	}
	raw, _ := os.ReadFile(receipt)
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["status"] != "outcome_unknown" {
		t.Fatalf("receipt = %v", rec)
	}
	note, _ := rec["note"].(string)
	if !strings.Contains(note, "canceled") {
		t.Fatalf("note = %q", note)
	}
	if _, err := os.Stat(receipt + ".pending"); err != nil {
		t.Fatal("canceled run left no intent")
	}
}

func TestActivateDeployCancelUnknown(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	t.Setenv("STUB_SLEEP_SECS", "1")
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[{"Name":"A"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "machines.json"), []byte(`[{"id":"m1","state":"started"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "sleep-deploy"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cancelOnCall(t, stub, "secrets deploy")
	stubActivateSeams(t, "ACTIVATE demo-app\n", true)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	if err := runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt}, &buf); err == nil {
		t.Fatal("canceled deploy reported success")
	}
	raw, _ := os.ReadFile(receipt)
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["status"] != "outcome_unknown" {
		t.Fatalf("receipt = %v", rec)
	}
	note, _ := rec["note"].(string)
	if !strings.Contains(note, "canceled") {
		t.Fatalf("note = %q", note)
	}
}

func TestActivateDeployTimeoutUnknown(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	t.Setenv("STUB_SLEEP_SECS", "1")
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[{"Name":"A"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "machines.json"), []byte(`[{"id":"m1","state":"started"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "sleep-deploy"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := flyTimeout
	flyTimeout = 50 * time.Millisecond
	t.Cleanup(func() { flyTimeout = old })
	stubActivateSeams(t, "ACTIVATE demo-app\n", true)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	if err := runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt}, &buf); err == nil {
		t.Fatal("timed-out deploy reported success")
	}
	raw, _ := os.ReadFile(receipt)
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["status"] != "outcome_unknown" {
		t.Fatalf("receipt = %v", rec)
	}
	note, _ := rec["note"].(string)
	if !strings.Contains(note, "timed out") {
		t.Fatalf("note = %q", note)
	}
}

func TestActivateSecretsListPreflightClean(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "machines.json"), []byte(`[{"id":"m1","state":"started"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "fail-secrets-list"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	stubActivateSeams(t, "ACTIVATE demo-app\n", true)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	if err := runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt}, &buf); err == nil {
		t.Fatal("failed secrets-list preflight accepted")
	}
	for _, c := range stubCalls(t, stub) {
		if strings.Contains(c, "secrets deploy") {
			t.Fatalf("mutation attempted after preflight failure: %q", c)
		}
	}
	if _, err := os.Stat(receipt); !os.IsNotExist(err) {
		t.Fatal("preflight failure wrote a receipt")
	}
	if _, err := os.Stat(receipt + ".pending"); !os.IsNotExist(err) {
		t.Fatal("preflight failure wrote an intent")
	}
}

func TestSyncIntentPublishFailureClean(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	receipt := filepath.Join(dir, "r.json")
	if err := os.WriteFile(receipt+".pending", []byte("stale\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
		"--app", "demo-app", "--receipt-file", receipt, "--apply"}, &buf); err == nil {
		t.Fatal("blocked intent publish accepted")
	}
	for _, c := range stubCalls(t, stub) {
		if strings.Contains(c, "secrets import") {
			t.Fatalf("mutation attempted without intent: %q", c)
		}
	}
	if _, err := os.Stat(receipt); !os.IsNotExist(err) {
		t.Fatal("final receipt written without intent")
	}
	raw, _ := os.ReadFile(receipt + ".pending")
	if string(raw) != "stale\n" {
		t.Fatal("pre-existing intent modified")
	}
}

func TestSyncFinalizeFailureAfterMutation(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	t.Setenv("STUB_SLEEP_SECS", "1")
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(
		`[{"Name":"STUDIO_DATABASE_URL"},{"Name":"STUDIO_OWNER_DATABASE_URL"},{"Name":"STUDIO_GATEWAY_ORG_SECRET"},{"Name":"OPENROUTER_API_KEY"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "sleep-import"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	receipt := filepath.Join(dir, "r.json")
	plantOnCall(t, stub, "secrets import", receipt)
	var buf bytes.Buffer
	err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
		"--app", "demo-app", "--receipt-file", receipt, "--apply"}, &buf)
	if err == nil || !strings.Contains(err.Error(), "succeeded but receipt finalize failed") {
		t.Fatalf("err = %v", err)
	}
	joined := strings.Join(stubCalls(t, stub), "\n")
	if !strings.Contains(joined, "secrets import") {
		t.Fatal("mutation never attempted")
	}
	// Planted bytes byte-identical: finalize refused, never overwrote.
	raw, _ := os.ReadFile(receipt)
	if string(raw) != "{}\n" {
		t.Fatalf("planted receipt modified: %q", raw)
	}
	if _, err := os.Stat(receipt + ".pending"); err != nil {
		t.Fatal("intent lost when finalize failed")
	}
}

func TestActivateIntentPublishFailureClean(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[{"Name":"A"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "machines.json"), []byte(`[{"id":"m1","state":"started"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	stubActivateSeams(t, "ACTIVATE demo-app\n", true)
	receipt := filepath.Join(dir, "r.json")
	if err := os.WriteFile(receipt+".pending", []byte("stale\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt}, &buf); err == nil {
		t.Fatal("blocked intent publish accepted")
	}
	for _, c := range stubCalls(t, stub) {
		if strings.Contains(c, "secrets deploy") {
			t.Fatalf("mutation attempted without intent: %q", c)
		}
	}
}

func TestActivateFinalizeFailureAfterMutation(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	t.Setenv("STUB_SLEEP_SECS", "1")
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[{"Name":"A"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "machines.json"), []byte(`[{"id":"m1","state":"started"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "sleep-deploy"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	stubActivateSeams(t, "ACTIVATE demo-app\n", true)
	receipt := filepath.Join(dir, "r.json")
	plantOnCall(t, stub, "secrets deploy", receipt)
	var buf bytes.Buffer
	err := runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt}, &buf)
	if err == nil || !strings.Contains(err.Error(), "finalize failed") {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(strings.Join(stubCalls(t, stub), "\n"), "secrets deploy") {
		t.Fatal("mutation never attempted")
	}
	raw, _ := os.ReadFile(receipt)
	if string(raw) != "{}\n" {
		t.Fatalf("planted receipt modified: %q", raw)
	}
	if _, err := os.Stat(receipt + ".pending"); err != nil {
		t.Fatal("intent lost when finalize failed")
	}
}

func TestFlyListNamesLowercaseFallback(t *testing.T) {
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"),
		[]byte(`[{"Name":"A"},{"name":"b"},{"Name":"","name":""},{"other":1}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	names, err := flyListNames("demo-app")
	if err != nil {
		t.Fatal(err)
	}
	if !names["A"] || !names["b"] || len(names) != 2 {
		t.Fatalf("names = %v", names)
	}
}

func TestSyncReceiptDestinationRefusals(t *testing.T) {
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	setup := func(t *testing.T, kind string) (dir, receipt string) {
		t.Helper()
		dir = t.TempDir()
		writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
		switch kind {
		case "pre-intent":
			receipt = filepath.Join(dir, "r.json")
			os.WriteFile(receipt+".pending", []byte("stale\n"), 0o600)
		case "pre-final":
			receipt = filepath.Join(dir, "r.json")
			os.WriteFile(receipt, []byte("stale\n"), 0o600)
		case "symlink":
			target := filepath.Join(dir, "target")
			os.WriteFile(target, []byte("precious\n"), 0o600)
			receipt = filepath.Join(dir, "link.json")
			os.Symlink(target, receipt)
		case "dir":
			receipt = filepath.Join(dir, "adir")
			os.Mkdir(receipt, 0o755)
		case "missing-parent":
			receipt = filepath.Join(dir, "no-such-dir", "r.json")
		}
		return dir, receipt
	}
	for _, kind := range []string{"pre-intent", "pre-final", "symlink", "dir", "missing-parent"} {
		t.Run(kind, func(t *testing.T) {
			dir, receipt := setup(t, kind)
			env := filepath.Join(dir, "d.env")
			var buf bytes.Buffer
			if err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
				"--app", "demo-app", "--receipt-file", receipt, "--apply"}, &buf); err == nil {
				t.Fatalf("%s: refusal bypassed", kind)
			}
			for _, c := range stubCalls(t, stub) {
				if strings.Contains(c, "secrets import") {
					t.Fatalf("%s: mutation attempted: %q", kind, c)
				}
			}
		})
	}
}

func TestActivateReceiptDestinationRefusals(t *testing.T) {
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[{"Name":"A"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "machines.json"), []byte(`[{"id":"m1","state":"started"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	stubActivateSeams(t, "ACTIVATE demo-app\n", true)
	mk := func(t *testing.T, kind string) string {
		t.Helper()
		dir := t.TempDir()
		switch kind {
		case "pre-final":
			p := filepath.Join(dir, "r.json")
			os.WriteFile(p, []byte("stale\n"), 0o600)
			return p
		case "symlink-parent":
			real := filepath.Join(dir, "real")
			os.Mkdir(real, 0o755)
			os.Symlink(real, filepath.Join(dir, "link"))
			return filepath.Join(dir, "link", "r.json")
		case "missing-parent":
			return filepath.Join(dir, "no-such-dir", "r.json")
		}
		t.Fatalf("bad kind %s", kind)
		return ""
	}
	for _, kind := range []string{"pre-final", "symlink-parent", "missing-parent"} {
		t.Run(kind, func(t *testing.T) {
			receipt := mk(t, kind)
			var buf bytes.Buffer
			err := runDevSecretsActivate([]string{"--app", "demo-app", "--receipt-file", receipt}, &buf)
			if err == nil {
				t.Fatalf("%s: refusal bypassed", kind)
			}
			if kind == "missing-parent" && !strings.Contains(err.Error(), "does not exist") {
				t.Fatalf("wrong error: %v", err)
			}
			if kind == "symlink-parent" && !strings.Contains(err.Error(), "symlink") {
				t.Fatalf("wrong error: %v", err)
			}
			for _, c := range stubCalls(t, stub) {
				if strings.Contains(c, "secrets deploy") {
					t.Fatalf("%s: mutation attempted: %q", kind, c)
				}
			}
		})
	}
}

func TestPublishParentSwapStress(t *testing.T) {
	dir := t.TempDir()
	// Phase 1: symlink target swapped atomically under churn — every
	// publish through it must refuse (no TOCTOU follow-through).
	a := filepath.Join(dir, "a")
	b := filepath.Join(dir, "b")
	swap := filepath.Join(dir, "swap")
	if err := os.Mkdir(a, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(b, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(a, swap); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		i := 0
		for {
			select {
			case <-stop:
				return
			default:
			}
			target := a
			if i%2 == 1 {
				target = b
			}
			i++
			tmp, err := os.CreateTemp(dir, ".swaptmp")
			if err != nil {
				continue
			}
			tmp.Close()
			os.Remove(tmp.Name())
			if os.Symlink(target, tmp.Name()) == nil {
				os.Rename(tmp.Name(), swap)
			}
		}
	}()
	const n = 50
	refused := 0
	for i := 0; i < n; i++ {
		if err := publishFileNoReplace(filepath.Join(swap, "r.json"), []byte("x\n")); err != nil {
			refused++
		} else {
			t.Fatalf("round %d: publish followed a churning symlink", i)
		}
	}
	close(stop)
	wg.Wait()
	if refused != n {
		t.Fatalf("refused = %d, want %d", refused, n)
	}
	if _, err := os.Stat(filepath.Join(a, "r.json")); !os.IsNotExist(err) {
		t.Fatal("content landed in a despite refusal")
	}
	if _, err := os.Stat(filepath.Join(b, "r.json")); !os.IsNotExist(err) {
		t.Fatal("content landed in b despite refusal")
	}
	// Phase 2: parent dir itself renamed under churn — every success
	// lands wholly in exactly one name with exact bytes.
	p := filepath.Join(dir, "p")
	alt := filepath.Join(dir, "p-alt")
	if err := os.Mkdir(p, 0o755); err != nil {
		t.Fatal(err)
	}
	stop2 := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop2:
				return
			default:
			}
			os.Rename(p, alt)
			os.Rename(alt, p)
		}
	}()
	succeeded := 0
	for i := 0; i < n; i++ {
		name := "r" + strconv.Itoa(i) + ".json"
		content := []byte(strings.Repeat(string(rune('a'+i%26)), 64) + "\n")
		if err := publishFileNoReplace(filepath.Join(p, name), content); err != nil {
			continue // ENOENT during the rename gap: loud refusal
		}
		succeeded++
		// The dir object may sit under either name now, but the
		// content must exist exactly once with exact bytes. Retry
		// the read pair: a double-rename can slip between the two
		// reads and transiently hide both.
		found := 0
		for tries := 0; tries < 25 && found != 1; tries++ {
			found = 0
			if rawP, errP := os.ReadFile(filepath.Join(p, name)); errP == nil && string(rawP) == string(content) {
				found++
			}
			if rawA, errA := os.ReadFile(filepath.Join(alt, name)); errA == nil && string(rawA) == string(content) {
				found++
			}
		}
		if found != 1 {
			t.Fatalf("round %d: content in %d locations (torn/duplicated)", i, found)
		}
	}
	close(stop2)
	wg.Wait()
	t.Logf("stress: phase2 succeeded=%d refused=%d", succeeded, n-succeeded)
}

func TestSyncInvalidManifestPreMutation(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	man := writeEnvFile(t, dir, "m.json", `{"version":1,"mounts":[]} garbage`, 0o600)
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	if err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
		"--app", "demo-app", "--manifest-file", man, "--receipt-file", receipt, "--apply"}, &buf); err == nil {
		t.Fatal("trailing-data manifest accepted")
	}
	if _, err := os.Stat(receipt); !os.IsNotExist(err) {
		t.Fatal("invalid manifest wrote a receipt")
	}
	if _, err := os.Stat(receipt + ".pending"); !os.IsNotExist(err) {
		t.Fatal("invalid manifest wrote an intent")
	}
	for _, c := range stubCalls(t, stub) {
		if strings.Contains(c, "secrets import") {
			t.Fatalf("mutation attempted with invalid manifest: %q", c)
		}
	}
}

func TestSyncPostListOutputCapUnknown(t *testing.T) {
	dir := t.TempDir()
	stub := stubFly(t)
	if err := os.WriteFile(filepath.Join(stub, "list.json"), []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	big := bytes.Repeat([]byte("x"), flyOutputCap+1024)
	if err := os.WriteFile(filepath.Join(stub, "list2.json"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	env := writeEnvFile(t, dir, "d.env", syncDotEnv, 0o600)
	receipt := filepath.Join(dir, "r.json")
	var buf bytes.Buffer
	err := runDevSecretsSync([]string{"--env-file", env, "--env", "dev",
		"--app", "demo-app", "--receipt-file", receipt, "--apply"}, &buf)
	if err == nil || !strings.Contains(err.Error(), "verify unreadable") {
		t.Fatalf("err = %v", err)
	}
	raw, _ := os.ReadFile(receipt)
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if rec["status"] != "outcome_unknown" {
		t.Fatalf("receipt = %v", rec)
	}
}
