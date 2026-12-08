package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const skillJSON = `{"name":"%s","version":"1.2.0","description":"Does one bounded thing.",
"inputs":["repo path"],"outputs":["report"],"permissions":["read-only"],
"acceptance":["report lists files"],"risk":"read","trust":"confirm","placement":"local"}`

func writeSkill(t *testing.T, root, name, body string) {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "skill.json"), []byte(sprintfName(skillJSON, name)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func sprintfName(format, name string) string {
	return strings.Replace(format, "%s", name, 1)
}

func TestSkillsListGet(t *testing.T) {
	root := t.TempDir()
	writeSkill(t, root, "inspect-repo", "# Inspect\n")
	writeSkill(t, root, "write-tests", "# Tests\n")
	cat := NewCatalog(root)
	listed, err := cat.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 2 || listed[0].Meta.Name != "inspect-repo" || listed[1].Meta.Name != "write-tests" {
		t.Fatalf("list = %+v", listed)
	}
	for _, s := range listed {
		if s.Digest == "" || s.Meta.Version != "1.2.0" {
			t.Fatalf("entry = %+v", s)
		}
	}
	got, err := cat.Get("inspect-repo")
	if err != nil {
		t.Fatal(err)
	}
	if got.Content != "# Inspect\n" || got.Digest != listed[0].Digest {
		t.Fatalf("get = %+v", got)
	}
	// Digest is stable across loads.
	again, err := NewCatalog(root).Get("inspect-repo")
	if err != nil || again.Digest != got.Digest {
		t.Fatalf("unstable digest: %v %v", again, err)
	}
}

func TestSkillsDenials(t *testing.T) {
	root := t.TempDir()
	writeSkill(t, root, "inspect-repo", "# Inspect\n")
	cat := NewCatalog(root)
	for _, name := range []string{"nope", "../inspect-repo", "a/b", "", "INSPECT-REPO", "x y", "a..b", ".a", "a.", "a_b"} {
		if _, err := cat.Get(name); err == nil {
			t.Fatalf("name %q accepted", name)
		} else if !strings.Contains(err.Error(), "not found") {
			t.Fatalf("name %q: %v", name, err)
		}
	}
	// Non-skill entries (files, bad names, incomplete dirs) are skipped, never served.
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "BAD_NAME"), 0o755); err != nil {
		t.Fatal(err)
	}
	listed, err := cat.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 {
		t.Fatalf("list = %+v", listed)
	}
}

func TestSkillsMalformedManifest(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "broken")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "skill.json"), []byte(`{"name":"broken","bogus":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewCatalog(root).Get("broken"); err == nil {
		t.Fatal("malformed manifest accepted")
	}
}

func TestSkillsDottedNames(t *testing.T) {
	root := t.TempDir()
	writeSkill(t, root, "intent.extract", "# Extract\n")
	cat := NewCatalog(root)
	got, err := cat.Get("intent.extract")
	if err != nil {
		t.Fatalf("dotted name refused: %v", err)
	}
	if got.Content != "# Extract\n" {
		t.Fatalf("content = %q", got.Content)
	}
	listed, err := cat.List()
	if err != nil || len(listed) != 1 {
		t.Fatalf("list = %v %v", listed, err)
	}
}

func TestSkillsEmptyCatalog(t *testing.T) {
	cat := NewCatalog("")
	listed, err := cat.List()
	if err != nil || len(listed) != 0 {
		t.Fatalf("empty root: %v %v", listed, err)
	}
	if _, err := cat.Get("anything"); err == nil {
		t.Fatal("empty catalog served content")
	}
	missing := NewCatalog(filepath.Join(t.TempDir(), "absent"))
	listed, err = missing.List()
	if err != nil || len(listed) != 0 {
		t.Fatalf("absent root: %v %v", listed, err)
	}
}

func TestSkillsToolsEndToEnd(t *testing.T) {
	root := t.TempDir()
	writeSkill(t, root, "inspect-repo", "# Inspect\n")
	a, err := NewAdapter(&fakeInvoker{}, testPrincipal(), NewCatalog(root))
	if err != nil {
		t.Fatal(err)
	}
	res := callTool(t, a, "skills_list", map[string]any{})
	if res.IsError {
		t.Fatalf("list: %s", resultText(t, res))
	}
	if text := resultText(t, res); !strings.Contains(text, "inspect-repo") {
		t.Fatalf("list missing skill: %s", text)
	}
	res = callTool(t, a, "skills_get", map[string]any{"name": "inspect-repo"})
	if res.IsError {
		t.Fatalf("get: %s", resultText(t, res))
	}
	if text := resultText(t, res); !strings.Contains(text, "# Inspect") {
		t.Fatalf("get missing content: %s", text)
	}
	res = callTool(t, a, "skills_get", map[string]any{"name": "missing"})
	if !res.IsError {
		t.Fatal("unknown skill served")
	}
	res = callTool(t, a, "skills_get", map[string]any{"name": "x", "extra": 1})
	if !res.IsError {
		t.Fatal("unknown field accepted")
	}
}

func TestSkillsMalformedVariants(t *testing.T) {
	root := t.TempDir()
	mk := func(name, manifest, body string) {
		t.Helper()
		dir := filepath.Join(root, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if manifest != "" {
			if err := os.WriteFile(filepath.Join(dir, "skill.json"), []byte(manifest), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if body != "" {
			if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	mk("badjson", "{not json", "# x\n")
	mk("badname", `{"name":"other","version":"1.0.0","description":"x"}`, "# x\n")
	mk("badver", `{"name":"badver","version":"v1","description":"x"}`, "# x\n")
	mk("newfw", `{"name":"newfw","version":"1.0.0","description":"x","framework_min":"mcp-framework/2"}`, "# x\n")
	mk("noboby", `{"name":"noboby","version":"1.0.0","description":"x"}`, "")
	cat := NewCatalog(root)
	for _, n := range []string{"badjson", "badname", "badver", "noboby", "newfw"} {
		if _, err := cat.Get(n); err == nil {
			t.Fatalf("get(%s): want error, got nil", n)
		}
	}
	// List fails closed when any well-named dir is unloadable.
	if _, err := cat.List(); err == nil {
		t.Fatal("list over malformed catalog: want error, got nil")
	}
	good := t.TempDir()
	mk2 := func(name, manifest, body string) {
		dir := filepath.Join(good, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "skill.json"), []byte(manifest), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mk2("good", `{"name":"good","version":"1.0.0","description":"x"}`, "# x\n")
	listed, err := NewCatalog(good).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].Meta.Name != "good" {
		t.Fatalf("list = %+v, want [good]", listed)
	}
}
