package scripts

// A-29 regression tests: pinned Miniapps checkout (sync.sh), resolver
// (resolve.sh), and Taskfile wiring. Hermetic by construction:
// fixture git repos live in t.TempDir(), the canonical URL is remapped to
// fixtures via GIT_CONFIG url.insteadOf, and XDG/HOME are sandboxed per test.
// Nothing here may touch the network, Docker, or the real ~/.cache.

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
)

func miniappsDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "scripts", "miniapps")
}

func miniappsScripts(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(miniappsDir(t))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sh") {
			out = append(out, filepath.Join(miniappsDir(t), e.Name()))
		}
	}
	return out
}

func TestMiniappsBashSyntax(t *testing.T) {
	for _, s := range miniappsScripts(t) {
		if out, err := exec.Command("bash", "-n", s).CombinedOutput(); err != nil {
			t.Errorf("bash -n %s: %v\n%s", s, err, out)
		}
	}
}

func TestMiniappsNoSetX(t *testing.T) {
	for _, s := range miniappsScripts(t) {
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

func TestMiniappsExecutable(t *testing.T) {
	// sync.sh and resolve.sh run as ./scripts/miniapps/*.sh from Taskfile
	// targets: they must carry the executable bit (write_file does not set it).
	// lib.sh is sourced, not executed.
	for _, name := range []string{"sync.sh", "resolve.sh"} {
		fi, err := os.Stat(filepath.Join(miniappsDir(t), name))
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm()&0o111 == 0 {
			t.Errorf("%s is not executable (run: chmod +x scripts/miniapps/%s)", name, name)
		}
	}
}

func TestMiniappsLibSourceClean(t *testing.T) {
	// lib.sh is sourced, not executed: source it and assert silence.
	cmd := exec.Command("/bin/bash", "-c", "source \"$1\" && echo SOURCED", "sh", filepath.Join(miniappsDir(t), "lib.sh"))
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

// stageTree copies scripts/miniapps into a sandbox root so tests can pair the
// real scripts with fixture pin files (no production surface added for tests).
func stageTree(t *testing.T) (root, scriptDir string) {
	t.Helper()
	root = t.TempDir()
	scriptDir = filepath.Join(root, "scripts", "miniapps")
	if err := os.MkdirAll(scriptDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, s := range miniappsScripts(t) {
		raw, err := os.ReadFile(s)
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(scriptDir, filepath.Base(s))
		if err := os.WriteFile(dst, raw, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root, scriptDir
}

func writePin(t *testing.T, root, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, ".miniapps-pin"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func validPin(sha string) string {
	return "repo=https://github.com/PithomLabs/miniapps.git\nsha=" + sha + "\ndate=2026-12-08\nsource=test\n"
}

// initFixtureRepo creates a committed git repo; returns dir and HEAD SHA.
func initFixtureRepo(t *testing.T, files map[string]string) (dir, sha string) {
	t.Helper()
	dir = t.TempDir()
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		var out bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &out
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
		)
		if err := cmd.Run(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out.String())
		}
		return strings.TrimSpace(out.String())
	}
	run("init", "-q")
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		run("add", ".")
	}
	run("commit", "-qm", "fixture")
	return dir, run("rev-parse", "HEAD")
}

// localGitEnv remaps the canonical URL to a fixture repo for hermetic fetch tests.
func localGitEnv(t *testing.T, fixtureDir string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "url."+fixtureDir+".insteadOf")
	t.Setenv("GIT_CONFIG_VALUE_0", "https://github.com/PithomLabs/miniapps.git")
}

func sandboxCache(t *testing.T) string {
	t.Helper()
	xdg := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", xdg)
	t.Setenv("HOME", t.TempDir())
	return xdg
}

func runMiniappsScript(t *testing.T, script string, env ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("/bin/bash", script)
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run %s: %v", script, err)
		}
	}
	return out.String(), code
}

func TestMiniappsSyncValid(t *testing.T) {
	// Valid pin + exact SHA: installs, validates, resolves; idempotent re-run.
	fixDir, sha := initFixtureRepo(t, map[string]string{"golden-summarizer/ok": "x\n"})
	localGitEnv(t, fixDir)
	xdg := sandboxCache(t)
	root, scriptDir := stageTree(t)
	writePin(t, root, validPin(sha))

	sync := filepath.Join(scriptDir, "sync.sh")
	out, code := runMiniappsScript(t, sync)
	if code != 0 {
		t.Fatalf("sync: exit %d\n%s", code, out)
	}
	want := filepath.Join(xdg, "miniapp-studio", "miniapps@"+sha)
	if !strings.Contains(out, want) {
		t.Fatalf("sync output missing cache path %s:\n%s", want, out)
	}
	// Idempotent re-run preserves the cache.
	out2, code2 := runMiniappsScript(t, sync)
	if code2 != 0 || !strings.Contains(out2, "cache valid") {
		t.Fatalf("re-sync: exit %d\n%s", code2, out2)
	}
	if head := git(t, want, "rev-parse", "HEAD"); head != sha {
		t.Fatalf("cache HEAD %s != pin %s", head, sha)
	}
	// Resolver returns the verified path.
	resolve := filepath.Join(scriptDir, "resolve.sh")
	rout, rcode := runMiniappsScript(t, resolve)
	if rcode != 0 || strings.TrimSpace(rout) != want {
		t.Fatalf("resolve: exit %d out %q want %q", rcode, rout, want)
	}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out.String())
	}
	return strings.TrimSpace(out.String())
}

func TestMiniappsPinMalformed(t *testing.T) {
	_, sha := initFixtureRepo(t, map[string]string{"f": "x\n"})
	cases := map[string]string{
		"bad-sha-short":  "repo=https://github.com/PithomLabs/miniapps.git\nsha=abc123\ndate=2026-12-08\nsource=test\n",
		"bad-sha-nonhex": "repo=https://github.com/PithomLabs/miniapps.git\nsha=zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz\ndate=2026-12-08\nsource=test\n",
		"unknown-key":    validPin(sha) + "evil=yes\n",
		"duplicate-key":  validPin(sha) + "sha=" + sha + "\n",
		"missing-key":    "repo=https://github.com/PithomLabs/miniapps.git\nsha=" + sha + "\ndate=2026-12-08\n",
		"noncanonical":   "repo=https://evil.example/x.git\nsha=" + sha + "\ndate=2026-12-08\nsource=test\n",
		"bad-date":       "repo=https://github.com/PithomLabs/miniapps.git\nsha=" + sha + "\ndate=tomorrow\nsource=test\n",
		"no-equals":      "repo=https://github.com/PithomLabs/miniapps.git\nsha=" + sha + "\ndate=2026-12-08\nsource\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			xdg := sandboxCache(t)
			root, scriptDir := stageTree(t)
			writePin(t, root, body)
			if out, code := runMiniappsScript(t, filepath.Join(scriptDir, "sync.sh")); code == 0 {
				t.Fatalf("sync accepted malformed pin:\n%s", out)
			}
			if out, code := runMiniappsScript(t, filepath.Join(scriptDir, "resolve.sh")); code == 0 {
				t.Fatalf("resolve accepted malformed pin:\n%s", out)
			}
			entries, _ := os.ReadDir(filepath.Join(xdg, "miniapp-studio"))
			if len(entries) != 0 {
				t.Fatalf("malformed pin created cache entries: %v", entries)
			}
		})
	}
}

func TestMiniappsPinMissing(t *testing.T) {
	sandboxCache(t)
	_, scriptDir := stageTree(t) // no pin file written
	if out, code := runMiniappsScript(t, filepath.Join(scriptDir, "sync.sh")); code == 0 {
		t.Fatalf("sync accepted missing pin:\n%s", out)
	}
	if out, code := runMiniappsScript(t, filepath.Join(scriptDir, "resolve.sh")); code == 0 {
		t.Fatalf("resolve accepted missing pin:\n%s", out)
	}
}

func TestMiniappsCachePathSelection(t *testing.T) {
	_, scriptDir := stageTree(t)
	sha := "69ea3160d2cad6bcce5541691279d42fabb535d8"
	lib := filepath.Join(scriptDir, "lib.sh")
	call := func(t *testing.T, xdg, home string) string {
		cmd := exec.Command("/bin/bash", "-c", "source \"$1\" && cache_path \"$2\"", "sh", lib, sha)
		cmd.Env = append(os.Environ(), "XDG_CACHE_HOME="+xdg, "HOME="+home)
		var out bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &out
		if err := cmd.Run(); err != nil {
			t.Fatalf("cache_path: %v\n%s", err, out.String())
		}
		return strings.TrimSpace(out.String())
	}
	if got := call(t, "/tmp/xdg-a", "/tmp/home-a"); got != "/tmp/xdg-a/miniapp-studio/miniapps@"+sha {
		t.Fatalf("xdg set: got %q", got)
	}
	if got := call(t, "", "/tmp/home-b"); got != "/tmp/home-b/.cache/miniapp-studio/miniapps@"+sha {
		t.Fatalf("xdg empty: got %q", got)
	}
	if got := call(t, "relative/path", "/tmp/home-c"); got != "/tmp/home-c/.cache/miniapp-studio/miniapps@"+sha {
		t.Fatalf("xdg relative: got %q", got)
	}
}

func TestMiniappsMissingCacheNoNetwork(t *testing.T) {
	// No fixture remote is configured here at all: if resolve attempted any
	// fetch it would fail. Absent cache must yield empty output + exit 0 and
	// create nothing (read-only proof).
	xdg := sandboxCache(t)
	root, scriptDir := stageTree(t)
	writePin(t, root, validPin("69ea3160d2cad6bcce5541691279d42fabb535d8"))
	out, code := runMiniappsScript(t, filepath.Join(scriptDir, "resolve.sh"))
	if code != 0 || strings.TrimSpace(out) != "" {
		t.Fatalf("absent cache: exit %d out %q, want 0/empty", code, out)
	}
	var found []string
	filepath.Walk(xdg, func(p string, info os.FileInfo, err error) error {
		if err == nil && strings.Contains(p, "miniapps@") {
			found = append(found, p)
		}
		return nil
	})
	if len(found) != 0 {
		t.Fatalf("resolve created cache entries: %v", found)
	}
}

func TestMiniappsWrongSHACacheRefusal(t *testing.T) {
	xdg := sandboxCache(t)
	root, scriptDir := stageTree(t)
	fixDir, sha := initFixtureRepo(t, map[string]string{"f": "x\n"})
	localGitEnv(t, fixDir)
	writePin(t, root, validPin(sha))
	if out, code := runMiniappsScript(t, filepath.Join(scriptDir, "sync.sh")); code != 0 {
		t.Fatalf("seed: exit %d\n%s", code, out)
	}
	cache := filepath.Join(xdg, "miniapp-studio", "miniapps@"+sha)
	git(t, cache, "update-ref", "HEAD", "0000000000000000000000000000000000000000")
	for _, s := range []string{"resolve.sh", "sync.sh"} {
		if out, code := runMiniappsScript(t, filepath.Join(scriptDir, s)); code == 0 {
			t.Fatalf("%s accepted wrong-SHA cache:\n%s", s, out)
		}
	}
	if _, err := os.Stat(cache); err != nil {
		t.Fatalf("refused cache was deleted: %v", err)
	}
}

func TestMiniappsForeignOriginRefusal(t *testing.T) {
	xdg := sandboxCache(t)
	root, scriptDir := stageTree(t)
	fixDir, sha := initFixtureRepo(t, map[string]string{"f": "x\n"})
	localGitEnv(t, fixDir)
	writePin(t, root, validPin(sha))
	if out, code := runMiniappsScript(t, filepath.Join(scriptDir, "sync.sh")); code != 0 {
		t.Fatalf("seed: exit %d\n%s", code, out)
	}
	cache := filepath.Join(xdg, "miniapp-studio", "miniapps@"+sha)
	git(t, cache, "remote", "set-url", "origin", "https://evil.example/y.git")
	for _, s := range []string{"resolve.sh", "sync.sh"} {
		if out, code := runMiniappsScript(t, filepath.Join(scriptDir, s)); code == 0 {
			t.Fatalf("%s accepted foreign origin:\n%s", s, out)
		}
	}
	if _, err := os.Stat(cache); err != nil {
		t.Fatalf("refused cache was deleted: %v", err)
	}
}

func TestMiniappsDirtyCheckoutRefusal(t *testing.T) {
	xdg := sandboxCache(t)
	root, scriptDir := stageTree(t)
	fixDir, sha := initFixtureRepo(t, map[string]string{"f": "x\n"})
	localGitEnv(t, fixDir)
	writePin(t, root, validPin(sha))
	if out, code := runMiniappsScript(t, filepath.Join(scriptDir, "sync.sh")); code != 0 {
		t.Fatalf("seed: exit %d\n%s", code, out)
	}
	cache := filepath.Join(xdg, "miniapp-studio", "miniapps@"+sha)
	if err := os.WriteFile(filepath.Join(cache, "DIRTY"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"resolve.sh", "sync.sh"} {
		if out, code := runMiniappsScript(t, filepath.Join(scriptDir, s)); code == 0 {
			t.Fatalf("%s accepted dirty cache:\n%s", s, out)
		}
	}
	if _, err := os.Stat(filepath.Join(cache, "DIRTY")); err != nil {
		t.Fatalf("refused cache was altered: %v", err)
	}
}

func TestMiniappsExistingCachePreserved(t *testing.T) {
	xdg := sandboxCache(t)
	root, scriptDir := stageTree(t)
	fixDir, sha := initFixtureRepo(t, map[string]string{"f": "x\n"})
	localGitEnv(t, fixDir)
	writePin(t, root, validPin(sha))
	sync := filepath.Join(scriptDir, "sync.sh")
	if out, code := runMiniappsScript(t, sync); code != 0 {
		t.Fatalf("seed: exit %d\n%s", code, out)
	}
	cache := filepath.Join(xdg, "miniapp-studio", "miniapps@"+sha)
	before := git(t, cache, "rev-parse", "HEAD") + "\n" + git(t, cache, "ls-tree", "-r", "--name-only", "HEAD")
	out, code := runMiniappsScript(t, sync)
	if code != 0 || !strings.Contains(out, "cache valid") {
		t.Fatalf("re-sync: exit %d\n%s", code, out)
	}
	after := git(t, cache, "rev-parse", "HEAD") + "\n" + git(t, cache, "ls-tree", "-r", "--name-only", "HEAD")
	if before != after {
		t.Fatalf("re-sync altered cache:\n%s\nvs\n%s", before, after)
	}
}

func TestMiniappsConcurrentSync(t *testing.T) {
	sandboxCache(t)
	root, scriptDir := stageTree(t)
	fixDir, sha := initFixtureRepo(t, map[string]string{"f": "x\n"})
	localGitEnv(t, fixDir)
	writePin(t, root, validPin(sha))
	syncSh := filepath.Join(scriptDir, "sync.sh")
	run := func() (string, int) {
		// No testing.T use here: this runs off the test goroutine.
		cmd := exec.Command("/bin/bash", syncSh)
		var out bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &out
		code := 0
		if err := cmd.Run(); err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else {
				return "exec setup: " + err.Error(), 99
			}
		}
		return out.String(), code
	}
	var wg sync.WaitGroup
	codes := make([]int, 2)
	outs := make([]string, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			outs[i], codes[i] = run()
		}(i)
	}
	wg.Wait()
	for i := 0; i < 2; i++ {
		if codes[i] != 0 {
			t.Fatalf("sync %d: exit %d\n%s", i, codes[i], outs[i])
		}
	}
	// Exactly one winner installs; the loser validates. Either message split is
	// fine as long as both succeed and the cache verifies.
	joined := outs[0] + outs[1]
	if !strings.Contains(joined, "installed:") {
		t.Fatalf("no install reported:\n%s", joined)
	}
	resolve := filepath.Join(scriptDir, "resolve.sh")
	rout, rcode := runMiniappsScript(t, resolve)
	if rcode != 0 || !strings.Contains(rout, "miniapps@"+sha) {
		t.Fatalf("post-concurrency resolve: exit %d out %q", rcode, rout)
	}
}

func TestMiniappsExplicitPrecedence(t *testing.T) {
	xdg := sandboxCache(t)
	root, scriptDir := stageTree(t)
	fixDir, sha := initFixtureRepo(t, map[string]string{"f": "x\n"})
	localGitEnv(t, fixDir)
	writePin(t, root, validPin(sha))
	if out, code := runMiniappsScript(t, filepath.Join(scriptDir, "sync.sh")); code != 0 {
		t.Fatalf("seed: exit %d\n%s", code, out)
	}
	resolve := filepath.Join(scriptDir, "resolve.sh")
	explicit := t.TempDir() // no golden tree inside: passthrough, helper decides
	out, code := runMiniappsScript(t, resolve, "MINIAPPS_DIR="+explicit)
	if code != 0 || strings.TrimSpace(out) != explicit {
		t.Fatalf("explicit: exit %d out %q want %q", code, out, explicit)
	}
	// Explicit wins over a valid cache.
	cached := filepath.Join(xdg, "miniapp-studio", "miniapps@"+sha)
	if fi, err := os.Stat(cached); err != nil || !fi.IsDir() {
		t.Fatalf("seed cache missing: %v", err)
	}
	if out, code := runMiniappsScript(t, resolve, "MINIAPPS_DIR="+explicit); strings.TrimSpace(out) != explicit || code != 0 {
		t.Fatalf("explicit-over-cache: exit %d out %q", code, out)
	}
	if out, code := runMiniappsScript(t, resolve, "MINIAPPS_DIR=/nonexistent-miniapps-dir"); code == 0 {
		t.Fatalf("bad explicit dir accepted:\n%s", out)
	}
}

func TestMiniappsAbsentTreeHonesty(t *testing.T) {
	// Split of responsibilities (deliberate): the resolver passes a set dir
	// through WITHOUT requiring the golden tree; the helper's honest skip for
	// a missing tree is proven procedurally (Leg-C evidence + A-29 §7 re-proof),
	// since no hermetic unit test can reach the helper's skip (it sits behind
	// the Docker binding). This test pins the resolver half of that contract.
	sandboxCache(t)
	_, scriptDir := stageTree(t)
	empty := t.TempDir()
	out, code := runMiniappsScript(t, filepath.Join(scriptDir, "resolve.sh"), "MINIAPPS_DIR="+empty)
	if code != 0 || strings.TrimSpace(out) != empty {
		t.Fatalf("absent-tree passthrough: exit %d out %q", code, out)
	}
}

var taskKeyRe = regexp.MustCompile(`^  [^ \t]`)

func taskBlock(t *testing.T, body, name string) string {
	t.Helper()
	var b strings.Builder
	in := false
	for _, line := range strings.Split(body, "\n") {
		if line == "  "+name+":" {
			in = true
			continue
		}
		if in && taskKeyRe.MatchString(line) {
			break // next task-level key; vars/env/cmds/desc live deeper
		}
		if in {
			b.WriteString(line + "\n")
		}
	}
	if !in {
		t.Fatalf("task %q not found in Taskfile.dev.yml", name)
	}
	return b.String()
}

func TestMiniappsTaskfileWiring(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "Taskfile.dev.yml"))
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	for _, name := range []string{"test", "test:focused"} {
		block := taskBlock(t, body, name)
		for _, want := range []string{"MINIAPPS_RESOLVED", "scripts/miniapps/resolve.sh", "MINIAPPS_DIR: '{{.MINIAPPS_RESOLVED}}'"} {
			if !strings.Contains(block, want) {
				t.Fatalf("task %s missing %q", name, want)
			}
		}
	}
	syncBlock := taskBlock(t, body, "miniapps:sync")
	if !strings.Contains(syncBlock, "./scripts/miniapps/sync.sh") {
		t.Fatalf("miniapps:sync missing sync.sh invocation")
	}
}
