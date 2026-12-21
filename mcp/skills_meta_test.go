package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeMetaSkill(t *testing.T, root, name, meta string) {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "skill.json"), []byte(meta), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# s\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSkillV3MetadataValidation(t *testing.T) {
	valid := `{"name":"s","version":"1.0.0","description":"d","api_v3":"v3","classes":["A","D"],"capabilities":["cap.a"],"validators":["v3-admission"],"budget_minor":5,"time_limit_s":10}`
	cases := []struct {
		name    string
		meta    string
		wantErr bool
	}{
		{"valid", valid, false},
		{"bad api", strings.Replace(valid, `"v3"`, `"v2"`, 1), true},
		{"bad class", strings.Replace(valid, `["A","D"]`, `["E"]`, 1), true},
		{"duplicate capability", strings.Replace(valid, `["cap.a"]`, `["cap.a","cap.a"]`, 1), true},
		{"negative budget", strings.Replace(valid, `"budget_minor":5`, `"budget_minor":-1`, 1), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeMetaSkill(t, root, "s", tc.meta)
			_, err := NewCatalog(root).Get("s")
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestSkillsDirectoryNameIdentity(t *testing.T) {
	root := t.TempDir()
	writeMetaSkill(t, root, "dir-a", `{"name":"other","version":"1.0.0","description":"d"}`)
	if _, err := NewCatalog(root).List(); err == nil {
		t.Fatal("manifest name/directory mismatch accepted by List")
	}
}
