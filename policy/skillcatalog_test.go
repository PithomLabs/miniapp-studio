package policy

// PH5-03 skill-catalog loader: the shipped catalog loads deterministically,
// absent catalogs fail open to empty, and malformed/duplicate/traversal/
// oversize metadata fails closed.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validSkillJSON = `{"name":"%s","version":"1.2.0","description":"demo skill",
"api_v3":"v3","framework_min":"mcp-framework/1","classes":["A"],
"capabilities":["cap.a"],"validators":["v3-admission"],"placement":"machine",
"trust":"standard","risk":"standard","task_type":"implement","budget_minor":0,
"time_limit_s":0}`

func writeSkill(t *testing.T, root, dir, manifest, body string) {
	t.Helper()
	p := filepath.Join(root, dir)
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	if manifest != "" {
		if err := os.WriteFile(filepath.Join(p, "skill.json"), []byte(manifest), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if body != "" {
		if err := os.WriteFile(filepath.Join(p, "SKILL.md"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSkillCatalogShipped(t *testing.T) {
	cat := NewSkillCatalog("../skills/catalog")
	list, err := cat.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) < 10 {
		t.Fatalf("shipped catalog listed %d skills", len(list))
	}
	again, err := cat.List()
	if err != nil {
		t.Fatal(err)
	}
	for i := range list {
		if list[i].Meta.Name != again[i].Meta.Name || list[i].Digest != again[i].Digest {
			t.Fatalf("entry %d not deterministic", i)
		}
		if !strings.HasPrefix(list[i].Digest, "sha256:") || list[i].Meta.Version == "" {
			t.Fatalf("entry %d incomplete: %+v", i, list[i])
		}
		if i > 0 && list[i-1].Meta.Name >= list[i].Meta.Name {
			t.Fatalf("catalog not sorted by name at %d", i)
		}
	}
	if _, err := cat.Get("miniapp.implement.command"); err != nil {
		t.Fatalf("get shipped skill: %v", err)
	}
}

func TestSkillCatalogAbsentIsEmpty(t *testing.T) {
	for _, root := range []string{"", filepath.Join(t.TempDir(), "missing")} {
		list, err := NewSkillCatalog(root).List()
		if err != nil || len(list) != 0 {
			t.Fatalf("root %q: %v, %v (want empty, nil)", root, list, err)
		}
	}
}

func TestSkillCatalogRefusals(t *testing.T) {
	cases := []struct {
		name     string
		dir      string
		manifest string
		body     string
		want     string
	}{
		{"malformed json", "bad.json", `{`, "body", "invalid manifest"},
		{"unknown field", "bad.field", `{"name":"bad.field","version":"1.0.0","description":"d","bogus":1}`, "body", "invalid manifest"},
		{"name mismatch", "good.name", `{"name":"other.name","version":"1.0.0","description":"d"}`, "body", "does not match directory"},
		{"bad version", "bad.version", `{"name":"bad.version","version":"1","description":"d"}`, "body", "not semver"},
		{"duplicate capability", "dup.cap", `{"name":"dup.cap","version":"1.0.0","description":"d","capabilities":["a","a"]}`, "body", "empty or duplicated"},
		{"bad class", "bad.class", `{"name":"bad.class","version":"1.0.0","description":"d","classes":["Z"]}`, "body", "unknown class"},
		{"missing body", "no.body", strings.Replace(validSkillJSON, "%s", "no.body", 1), "", "unreadable"},
		{"oversize body", "big.body", strings.Replace(validSkillJSON, "%s", "big.body", 1), strings.Repeat("x", maxSkillFileBytes+1), "oversize"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeSkill(t, root, tc.dir, tc.manifest, tc.body)
			_, err := NewSkillCatalog(root).List()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestSkillCatalogTraversalIgnored(t *testing.T) {
	root := t.TempDir()
	writeSkill(t, root, "ok.skill", strings.Replace(validSkillJSON, "%s", "ok.skill", 1), "body")
	// A traversal-shaped directory is not a catalog member.
	writeSkill(t, root, "..evil", strings.Replace(validSkillJSON, "%s", "..evil", 1), "body")
	list, err := NewSkillCatalog(root).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Meta.Name != "ok.skill" {
		t.Fatalf("catalog = %+v, want only ok.skill", list)
	}
	if _, err := NewSkillCatalog(root).Get("../ok.skill"); err == nil {
		t.Fatal("traversal Get accepted")
	}
}
