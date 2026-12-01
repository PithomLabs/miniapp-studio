package scripts

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// W0 probe script tests. Conventions mirror bootstrap_test.go:
// syntax + no-trace static checks, redaction fixtures, preflight
// exit codes, and stub-CLI end-to-end runs (no network, no creds).

func w0Dir(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "scripts", "w0")
}

func w0Scripts(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(w0Dir(t))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sh") {
			out = append(out, filepath.Join(w0Dir(t), e.Name()))
		}
	}
	if len(out) == 0 {
		t.Fatal("no w0 scripts found")
	}
	return out
}

func w0Run(t *testing.T, script string, env []string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("/bin/bash", append([]string{script}, args...)...)
	cmd.Env = append(os.Environ(), env...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	code := 0
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else {
			t.Fatalf("run %s: %v", script, err)
		}
	}
	return out.String(), code
}

func TestW0BashSyntax(t *testing.T) {
	for _, s := range w0Scripts(t) {
		if out, err := exec.Command("bash", "-n", s).CombinedOutput(); err != nil {
			t.Errorf("bash -n %s: %v\n%s", s, err, out)
		}
	}
}

func TestW0NoSetX(t *testing.T) {
	for _, s := range w0Scripts(t) {
		raw, err := os.ReadFile(s)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(raw), "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			if strings.Contains(line, "set -x") || strings.Contains(line, "set -o xtrace") {
				t.Errorf("%s line %d enables tracing: %q", s, i+1, line)
			}
		}
	}
}

func TestW0Executable(t *testing.T) {
	// Probes run as ./scripts/w0/probe-*.sh from Taskfile targets:
	// they must carry the executable bit (write_file does not set it).
	for _, name := range []string{"probe-box.sh", "probe-slack.sh", "probe-github.sh",
		"probe-fly.sh", "box-probe-remote.sh"} {
		fi, err := os.Stat(filepath.Join(w0Dir(t), name))
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm()&0o111 == 0 {
			t.Errorf("%s is not executable (run: chmod +x scripts/w0/%s)", name, name)
		}
	}
}

func TestW0LibSourceClean(t *testing.T) {
	// lib.sh is sourced, not executed: source it and assert silence.
	cmd := exec.Command("/bin/bash", "-c", "source \"$1\" && echo SOURCED", "sh", filepath.Join(w0Dir(t), "lib.sh"))
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		t.Fatalf("source lib.sh: %v\n%s", err, buf.String())
	}
	if strings.TrimSpace(buf.String()) != "SOURCED" {
		t.Fatalf("lib.sh has side effects on source: %q", buf.String())
	}
}

func TestW0Handle(t *testing.T) {
	script := fmt.Sprintf(`source %s/lib.sh
w0_handle abc
w0_handle abc
w0_handle abd`, w0Dir(t))
	cmd := exec.Command("/bin/bash", "-c", script)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	if err := cmd.Run(); err != nil {
		t.Fatalf("w0_handle: %v\n%s", err, buf.String())
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("want 3 handles, got %q", buf.String())
	}
	sum := sha256.Sum256([]byte("abc"))
	if want := hex.EncodeToString(sum[:])[:12]; lines[0] != want {
		t.Errorf("handle(abc) = %q, want %q", lines[0], want)
	}
	if lines[0] != lines[1] {
		t.Errorf("handle not deterministic: %q vs %q", lines[0], lines[1])
	}
	if lines[0] == lines[2] {
		t.Errorf("handle collision across inputs: %q", lines[0])
	}
	for _, h := range lines {
		if len(h) != 12 {
			t.Errorf("handle %q is not 12 hex chars", h)
		}
	}
}

func TestW0RedactCheck(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.json")
	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(good, []byte(`{"ok":true,"team_handle":"a1b2c3d4e5f6","count":3,`+
		`"token":"<REDACTED>","prefix":"https://api.sprites.dev/v1/gateway/box/"}`), 0o644)
	os.WriteFile(bad, []byte(strings.Join([]string{
		`{"x": "Bearer SECRETTOKEN123"}`,
		`xoxb-12345-abcdefg`,
		`ghp_abcdefghijklmnop123456`,
		`https://api.sprites.dev/v1/gateway/box/SECRETBOXCONN99`,
		`-----BEGIN PRIVATE KEY-----`,
		`{"access_token": "sekret-value-1"}`,
	}, "\n")), 0o644)
	run := func(f string) int {
		cmd := exec.Command("/bin/bash", "-c", fmt.Sprintf(
			`source %s/lib.sh; w0_redact_check %q`, w0Dir(t), f))
		if err := cmd.Run(); err != nil {
			if exit, ok := err.(*exec.ExitError); ok {
				return exit.ExitCode()
			}
			t.Fatalf("redact check: %v", err)
		}
		return 0
	}
	if code := run(good); code != 0 {
		t.Errorf("clean evidence refused with code %d", code)
	}
	if code := run(bad); code != 4 {
		t.Errorf("secret-bearing evidence exited %d, want 4", code)
	}
}

func TestW0EvidenceWriter(t *testing.T) {
	dir := t.TempDir()
	ev := filepath.Join(dir, "evidence")
	src := filepath.Join(dir, "src.json")
	os.WriteFile(src, []byte(`{"probe":"x"}`), 0o644)
	cmd := exec.Command("/bin/bash", "-c", fmt.Sprintf(
		`source %s/lib.sh; w0_write_evidence demo %q`, w0Dir(t), src))
	cmd.Env = append(os.Environ(), "W0_EVIDENCE_DIR="+ev)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		t.Fatalf("write evidence: %v\n%s", err, buf.String())
	}
	written := strings.TrimSpace(buf.String())
	raw, err := os.ReadFile(written)
	if err != nil {
		t.Fatalf("written path unreadable %q: %v", written, err)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("written evidence is not JSON: %v", err)
	}
	latest, err := os.ReadFile(filepath.Join(ev, "latest-demo.json"))
	if err != nil || string(latest) != string(raw) {
		t.Fatalf("latest-demo.json missing or mismatched: %v", err)
	}
	leftovers, _ := filepath.Glob(filepath.Join(ev, "*.tmp"))
	if len(leftovers) != 0 {
		t.Fatalf("temp leftovers: %v", leftovers)
	}
}

func TestW0PreflightUsage(t *testing.T) {
	for _, dep := range []string{"sprite", "gh", "jq", "python3", "timeout"} {
		if _, err := exec.LookPath(dep); err != nil {
			t.Skipf("missing %s, preflight tests need the owner toolchain", dep)
		}
	}
	cases := []struct {
		script string
		env    []string
		want   string
	}{
		{"probe-box.sh", []string{"W0_SPRITE="}, "W0_SPRITE"},
		{"probe-slack.sh", []string{"W0_SLACK_TOKEN_FILE="}, "slack token file"},
		{"probe-github.sh", []string{"W0_GITHUB_REPO="}, "W0_GITHUB_REPO"},
	}
	for _, c := range cases {
		ev := filepath.Join(t.TempDir(), "evidence")
		env := append(c.env, "W0_EVIDENCE_DIR="+ev)
		out, code := w0Run(t, filepath.Join(w0Dir(t), c.script), env)
		if code != 2 {
			t.Errorf("%s without input exited %d, want 2 (out: %.300s)", c.script, code, out)
		}
		if !strings.Contains(out, c.want) {
			t.Errorf("%s error names nothing useful (want %q in %.300s)", c.script, c.want, out)
		}
		// A refused probe must stop before observing or writing:
		// no evidence dir may exist (subshell-exit regression).
		if _, err := os.Stat(ev); !os.IsNotExist(err) {
			t.Errorf("%s wrote evidence despite refusing", c.script)
		}
	}
}

func writeStub(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func readEvidence(t *testing.T, evDir, probe string) (string, map[string]any) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(evDir, "latest-"+probe+".json"))
	if err != nil {
		t.Fatalf("latest-%s.json missing: %v", probe, err)
	}
	var v map[string]any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("latest-%s.json is not JSON: %v", probe, err)
	}
	return string(raw), v
}

// TestW0StubE2E runs every probe end to end against stub CLIs.
// Fixtures carry SECRET-marked values; evidence must never contain
// them, and must contain the expected redacted shapes.
func TestW0StubE2E(t *testing.T) {
	for _, dep := range []string{"jq", "python3", "timeout"} {
		if _, err := exec.LookPath(dep); err != nil {
			t.Skipf("missing %s", dep)
		}
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	os.MkdirAll(bin, 0o755)
	ev := filepath.Join(dir, "evidence")

	remote := `{"sprite":"boxsprite","discovery":{"status":200,"ms":11,"box_found":true,` +
		`"box_base_prefix":"https://api.sprites.dev/v1/gateway/box/","box_base_handle":"abc123def456"},` +
		`"root":{"status":200,"total_count":2,"type_counts":{"folder":2}},` +
		`"folder":{"timing":[{"try":1,"status":200,"ms":9}],"total_count":1,` +
		`"entries":[{"type":"file","name":"01-prompt.md"}]},"pagination_keys":["limit","offset"],` +
		`"file":{"skipped":"no W0_BOX_FILE_ID"},"webhook":"manual-dashboard-check"}`
	writeStub(t, bin, "sprite", "#!/usr/bin/env bash\n"+
		"if [ \"${1:-}\" = \"list\" ]; then echo '[{\"name\":\"boxsprite\"}]'; exit 0; fi\n"+
		"if [ \"${1:-}\" = \"exec\" ]; then printf '%s' \"$STUB_REMOTE_JSON\"; exit 0; fi\n"+
		"echo \"stub sprite: unexpected $*\" >&2; exit 9\n")
	writeStub(t, bin, "gh", "#!/usr/bin/env bash\n"+
		"if [ \"$1 $2\" = \"auth status\" ]; then echo 'Logged in to github.com account octocat-stub (oauth)'; echo 'Token scopes: repo, read:org'; exit 0; fi\n"+
		"if [ \"$2\" = \"--help\" ]; then echo 'gh api [--include] ...'; exit 0; fi\n"+
		"emit() { printf 'HTTP/1.1 %s\\n\\n%s' \"$1\" \"$2\"; }\n"+
		"case \"$*\" in\n"+
		"  *protection*)\n"+
		"    if [ \"${STUB_GH_PROTECTION_FAIL:-}\" = \"404\" ]; then emit '404 Not Found' '{\"message\":\"Not Found\"}'; exit 1; fi\n"+
		"    emit '200 OK' \"$STUB_GH_PROTECTION\";;\n"+
		"  *hooks*)\n"+
		"    if [ \"${STUB_GH_HOOKS_FAIL:-}\" = \"transport\" ]; then exit 1; fi\n"+
		"    emit '200 OK' \"$STUB_GH_HOOKS\";;\n"+
		"  *pulls*) emit '200 OK' \"$STUB_GH_PR\";;\n"+
		"  *) emit '200 OK' \"$STUB_GH_REPO\";;\n"+
		"esac\n")
	writeStub(t, bin, "fly", "#!/usr/bin/env bash\necho \"stub-fly $*\"\necho \"NAME  STATUS\"\necho \"orchestrator running\"\n")
	writeStub(t, bin, "curl", "#!/usr/bin/env bash\n"+
		"out=\"\"; url=\"\"\n"+
		"prev=\"\"\n"+
		"for a in \"$@\"; do if [ \"$prev\" = \"-o\" ]; then out=\"$a\"; fi; prev=\"$a\"; done\n"+
		"for a in \"$@\"; do case \"$a\" in https://*) url=\"$a\";; esac; done\n"+
		"case \"$url\" in\n"+
		"  *auth.test*) printf '%s' \"$STUB_SLACK_AUTH\" >\"$out\";;\n"+
		"  *conversations.list*) printf '%s' \"$STUB_SLACK_LIST\" >\"$out\";;\n"+
		"  *) echo '{}' >\"$out\";;\nesac\nprintf '200'\n")

	tok := filepath.Join(dir, "slack.token")
	os.WriteFile(tok, []byte("xoxb-SECRET-STUB-TOKEN-999"), 0o600)
	baseEnv := []string{
		"PATH=" + bin + ":" + os.Getenv("PATH"),
		"W0_EVIDENCE_DIR=" + ev,
		"STUB_REMOTE_JSON=" + remote,
		`STUB_SLACK_AUTH={"ok":true,"team_id":"TSECRET01","user_id":"USECRET02","bot_id":"BSECRET03"}`,
		`STUB_SLACK_LIST={"ok":true,"channels":[{"id":"CSECRET04","name":"secret-plans","is_private":true}]}`,
		`STUB_GH_REPO={"private":true,"default_branch":"main"}`,
		`STUB_GH_PROTECTION={"required_status_checks":{"strict":true},"enforce_admins":true,"required_pull_request_reviews":{"dismiss_stale_reviews":true,"required_approving_review_count":1}}`,
		`STUB_GH_HOOKS=[{"name":"web","active":true,"events":["pull_request"]}]`,
		`STUB_GH_PR={"merged":true,"merge_commit_sha":"SECRET-stub-sha-001","base":{"ref":"main"},"head":{"sha":"x"}}`,
	}

	mustNotContain := func(probe string, secrets ...string) {
		t.Helper()
		raw, _ := readEvidence(t, ev, probe)
		for _, s := range secrets {
			if strings.Contains(raw, s) {
				t.Errorf("%s evidence leaks %q", probe, s)
			}
		}
	}

	// Box via stubbed sprite CLI.
	if out, code := w0Run(t, filepath.Join(w0Dir(t), "probe-box.sh"),
		append(baseEnv, "W0_SPRITE=boxsprite")); code != 0 {
		t.Fatalf("probe-box stub run exited %d: %.500s", code, out)
	} else {
		raw, v := readEvidence(t, ev, "box")
		if v["probe"] != "box" || v["mode"] != "live" {
			t.Errorf("box envelope wrong: %.200s", raw)
		}
		if res, _ := v["result"].(map[string]any); res["sprite"] != "boxsprite" {
			t.Errorf("box result lacks sprite: %.200s", raw)
		}
	}

	// Slack read-only via stubbed curl; the fake token must not leak.
	if out, code := w0Run(t, filepath.Join(w0Dir(t), "probe-slack.sh"),
		append(baseEnv, "W0_SLACK_TOKEN_FILE="+tok)); code != 0 {
		t.Fatalf("probe-slack stub run exited %d: %.500s", code, out)
	} else {
		mustNotContain("slack", "xoxb-SECRET-STUB-TOKEN-999", "TSECRET01", "USECRET02",
			"CSECRET04", "secret-plans")
		_, v := readEvidence(t, ev, "slack")
		res, _ := v["result"].(map[string]any)
		auth, _ := res["auth_test"].(map[string]any)
		if auth["ok"] != true || auth["team_handle"] == nil {
			t.Errorf("slack auth shape wrong: %v", res)
		}
	}

	// GitHub via stubbed gh; private repo => presence-only merge fields.
	if out, code := w0Run(t, filepath.Join(w0Dir(t), "probe-github.sh"),
		append(baseEnv, "W0_GITHUB_REPO=o/r", "W0_GITHUB_PR=7")); code != 0 {
		t.Fatalf("probe-github stub run exited %d: %.500s", code, out)
	} else {
		mustNotContain("github", "octocat-stub", "SECRET-stub-sha-001")
		_, v := readEvidence(t, ev, "github")
		res, _ := v["result"].(map[string]any)
		mp, _ := res["merge_payload"].(map[string]any)
		if mp["merge_commit_sha_present"] != true {
			t.Errorf("github merge presence wrong: %v", res)
		}
	}

	// Fly via stubbed flyctl.
	if out, code := w0Run(t, filepath.Join(w0Dir(t), "probe-fly.sh"),
		append(baseEnv, "W0_FLY_APP=orchestrator")); code != 0 {
		t.Fatalf("probe-fly stub run exited %d: %.500s", code, out)
	} else {
		_, v := readEvidence(t, ev, "fly")
		res, _ := v["result"].(map[string]any)
		if res["app"] != "orchestrator" {
			t.Errorf("fly result lacks app: %v", res)
		}
	}
}

// TestW0RemotePayloadFileURLs runs the in-sprite payload against
// file:// fixtures: curl reads local files, so the whole payload
// (discovery walk, lists, timing, meta, download, pagination) is
// proven without a network. file:// yields status "000" by curl
// convention; the payload records whatever curl reports.
func TestW0RemotePayloadFileURLs(t *testing.T) {
	for _, dep := range []string{"curl", "python3"} {
		if _, err := exec.LookPath(dep); err != nil {
			t.Skipf("missing %s", dep)
		}
	}
	dir := t.TempDir()
	secret := "SECRETBOXCONN42"
	box := filepath.Join(dir, "box", secret, "2.0")
	os.MkdirAll(filepath.Join(box, "folders", "0"), 0o755)
	os.MkdirAll(filepath.Join(box, "folders", "7"), 0o755)
	os.MkdirAll(filepath.Join(box, "files"), 0o755)
	// Note: the payload fetches "$GW/list" (no extension).
	os.WriteFile(filepath.Join(dir, "list"), []byte(
		`{"connections":[{"provider":"box","name":"Box","gateway_base_url":"file://`+dir+`/box/`+secret+`"}]}`), 0o644)
	os.WriteFile(filepath.Join(box, "folders", "0", "items"), []byte(
		`{"total_count":2,"entries":[{"type":"folder","name":"a"},{"type":"file","name":"b"}]}`), 0o644)
	folderDoc := `{"total_count":1,"entries":[{"type":"file","name":"01-prompt.md"}]}`
	os.WriteFile(filepath.Join(box, "folders", "7", "items"), []byte(folderDoc), 0o644)
	// A filesystem cannot hold .../files/9 (meta) and .../files/9/content
	// (download) at once, so meta and download are proven in two runs.
	os.WriteFile(filepath.Join(box, "files", "9"), []byte(
		`{"id":"9","etag":"3","sha1":"abc","version_number":"2"}`), 0o644)

	runPayload := func(fileID string) map[string]any {
		t.Helper()
		cmd := exec.Command("/bin/bash", filepath.Join(w0Dir(t), "box-probe-remote.sh"))
		cmd.Env = append(os.Environ(),
			"SPRITES_GATEWAY_URL=file://"+dir,
			"W0_BOX_FOLDER_ID=7",
			"W0_BOX_FILE_ID="+fileID,
			"SPRITE_NAME=filesprite")
		var buf bytes.Buffer
		cmd.Stdout = &buf
		stderr := &bytes.Buffer{}
		cmd.Stderr = stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("remote payload: %v\n%s", err, stderr.String())
		}
		var v map[string]any
		if err := json.Unmarshal(buf.Bytes(), &v); err != nil {
			t.Fatalf("payload output is not JSON: %v\n%.500s", err, buf.String())
		}
		return v
	}

	v := runPayload("9")
	raw1, _ := json.Marshal(v)
	if strings.Contains(string(raw1), secret) {
		t.Errorf("payload output leaks the connection URL segment")
	}
	disc, _ := v["discovery"].(map[string]any)
	if disc["box_found"] != true {
		t.Errorf("box_found != true: %v", disc)
	}
	if p, _ := disc["box_base_prefix"].(string); !strings.HasSuffix(p, "/box/") {
		t.Errorf("prefix wrong: %q", p)
	}
	root, _ := v["root"].(map[string]any)
	if root["total_count"] != float64(2) {
		t.Errorf("root total wrong: %v", root)
	}
	folder, _ := v["folder"].(map[string]any)
	if folder["total_count"] != float64(1) {
		t.Errorf("folder total wrong (query-string file read?): %v", folder)
	}
	file, _ := v["file"].(map[string]any)
	keys, _ := file["meta_keys"].([]any)
	found := false
	for _, k := range keys {
		if k == "etag" {
			found = true
		}
	}
	if !found {
		t.Errorf("meta keys wrong: %v", file)
	}
	if dl, _ := file["download"].(map[string]any); dl["bytes"] != float64(0) {
		t.Errorf("missing content should record bytes 0, got: %v", file)
	}

	// Run 2: download path (files/9 becomes a dir holding content).
	os.Remove(filepath.Join(box, "files", "9"))
	os.MkdirAll(filepath.Join(box, "files", "9"), 0o755)
	os.WriteFile(filepath.Join(box, "files", "9", "content"), []byte("hello-prompt"), 0o644)
	vB := runPayload("9")
	fileB, _ := vB["file"].(map[string]any)
	dlB, _ := fileB["download"].(map[string]any)
	sum := sha256.Sum256([]byte("hello-prompt"))
	if dlB["sha_prefix"] != hex.EncodeToString(sum[:])[:16] {
		t.Errorf("download sha wrong: %v", fileB)
	}
	if dlB["bytes"] != float64(12) {
		t.Errorf("download bytes wrong: %v", fileB)
	}

	// No-box-entry list => honest negative, still exit 0.
	os.WriteFile(filepath.Join(dir, "list"), []byte(`{"connections":[]}`), 0o644)
	v2 := runPayload("")
	if d2, _ := v2["discovery"].(map[string]any); d2["box_found"] != false {
		t.Errorf("box_found should be false: %v", d2)
	}
}

// TestW0GithubErrors proves inaccessible and absent are distinct:
// HTTP 404 protection => present:false; transport failure on hooks
// => available:false with transport_ok:false. Observation still
// completes (exit 0): the failures are findings, not crashes.
func TestW0GithubErrors(t *testing.T) {
	for _, dep := range []string{"jq", "python3", "timeout"} {
		if _, err := exec.LookPath(dep); err != nil {
			t.Skipf("missing %s", dep)
		}
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	os.MkdirAll(bin, 0o755)
	ev := filepath.Join(dir, "evidence")
	writeStub(t, bin, "gh", "#!/usr/bin/env bash\n"+
		"if [ \"$1 $2\" = \"auth status\" ]; then echo 'Logged in (oauth)'; echo 'Token scopes: repo'; exit 0; fi\n"+
		"if [ \"$2\" = \"--help\" ]; then echo 'gh api [--include] ...'; exit 0; fi\n"+
		"emit() { printf 'HTTP/1.1 %s\\n\\n%s' \"$1\" \"$2\"; }\n"+
		"case \"$*\" in\n"+
		"  *protection*) emit '404 Not Found' '{\"message\":\"Not Found\"}'; exit 1;;\n"+
		"  *hooks*) exit 1;;\n"+
		"  *) emit '200 OK' \"$STUB_GH_REPO\";;\n"+
		"esac\n")
	env := []string{
		"PATH=" + bin + ":" + os.Getenv("PATH"),
		"W0_EVIDENCE_DIR=" + ev,
		"W0_GITHUB_REPO=o/r",
		`STUB_GH_REPO={"private":true,"default_branch":"main"}`,
	}
	out, code := w0Run(t, filepath.Join(w0Dir(t), "probe-github.sh"), env)
	if code != 0 {
		t.Fatalf("probe-github error run exited %d, want 0: %.500s", code, out)
	}
	_, v := readEvidence(t, ev, "github")
	res, _ := v["result"].(map[string]any)
	prot, _ := res["protection"].(map[string]any)
	if prot["present"] != false {
		t.Errorf("404 protection should be present:false: %v", prot)
	}
	hooks, _ := res["hooks"].(map[string]any)
	if hooks["available"] != false {
		t.Fatalf("failed hooks should be available:false: %v", hooks)
	}
	unr, _ := hooks["unreachable"].(map[string]any)
	if unr["transport_ok"] != false {
		t.Errorf("failed hooks should record transport_ok:false: %v", hooks)
	}
}

func TestW0SecretFile(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("missing python3")
	}
	dir := t.TempDir()
	good := filepath.Join(dir, "good")
	badmode := filepath.Join(dir, "badmode")
	empty := filepath.Join(dir, "empty")
	os.WriteFile(good, []byte("s3krit"), 0o600)
	os.WriteFile(badmode, []byte("s3krit"), 0o644)
	os.WriteFile(empty, []byte(""), 0o600)
	run := func(path string) (string, int) {
		cmd := exec.Command("/bin/bash", "-c",
			fmt.Sprintf(`source %s/lib.sh; w0_secret_file %q what`, w0Dir(t), path))
		var buf bytes.Buffer
		cmd.Stdout = &buf
		cmd.Stderr = &buf
		err := cmd.Run()
		code := 0
		if err != nil {
			if exit, ok := err.(*exec.ExitError); ok {
				code = exit.ExitCode()
			} else {
				t.Fatalf("secret file check: %v", err)
			}
		}
		return buf.String(), code
	}
	if _, code := run(good); code != 0 {
		t.Errorf("0600 file refused with %d", code)
	}
	for name, path := range map[string]string{"0644": badmode, "missing": filepath.Join(dir, "nope"), "empty": empty} {
		if out, code := run(path); code != 2 {
			t.Errorf("%s file exited %d, want 2 (out: %.200s)", name, code, out)
		}
	}
}

func TestW0MillisAndTimeout(t *testing.T) {
	for _, dep := range []string{"python3", "timeout"} {
		if _, err := exec.LookPath(dep); err != nil {
			t.Skipf("missing %s", dep)
		}
	}
	run := func(snippet string) (string, int) {
		cmd := exec.Command("/bin/bash", "-c",
			fmt.Sprintf(`source %s/lib.sh; %s`, w0Dir(t), snippet))
		var buf bytes.Buffer
		cmd.Stdout = &buf
		cmd.Stderr = &buf
		err := cmd.Run()
		code := 0
		if err != nil {
			if exit, ok := err.(*exec.ExitError); ok {
				code = exit.ExitCode()
			} else {
				t.Fatalf("snippet: %v", err)
			}
		}
		return strings.TrimSpace(buf.String()), code
	}
	out, code := run(`w0_millis`)
	if code != 0 || len(out) < 12 {
		t.Errorf("w0_millis = %q, code %d; want epoch millis", out, code)
	}
	if _, code := run(`w0_with_timeout 10 true`); code != 0 {
		t.Errorf("with_timeout true exited %d, want 0", code)
	}
	if _, code := run(`w0_with_timeout 10 false`); code != 1 {
		t.Errorf("with_timeout false exited %d, want child code 1", code)
	}
	if _, code := run(`w0_with_timeout 1 sleep 5`); code != 124 {
		t.Errorf("with_timeout sleep exited %d, want 124", code)
	}
}
