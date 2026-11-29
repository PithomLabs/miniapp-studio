package deploy

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/spec"
)

func writeWorkspace(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestBuildDeterministic(t *testing.T) {
	files := map[string]string{"miniappspec.json": `{"app":{}}`, "intent.md": "do things\n"}
	a, err := Build(writeWorkspace(t, files))
	if err != nil {
		t.Fatal(err)
	}
	b, err := Build(writeWorkspace(t, files))
	if err != nil {
		t.Fatal(err)
	}
	if a.Digest != b.Digest || string(a.ManifestBytes()) != string(b.ManifestBytes()) {
		t.Fatal("identical workspaces produced different bundles")
	}
	if !strings.HasPrefix(a.RelID, "nogit-") {
		t.Fatalf("temp workspace relid = %q, want nogit prefix", a.RelID)
	}
}

func TestBuildRequiresSpec(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{"intent.md": "x\n"})
	if _, err := Build(dir); err == nil {
		t.Fatal("spec-less workspace packaged")
	}
}

func TestBuildContentChangeAltersDigest(t *testing.T) {
	a, _ := Build(writeWorkspace(t, map[string]string{"miniappspec.json": `{"a":1}`}))
	b, _ := Build(writeWorkspace(t, map[string]string{"miniappspec.json": `{"a":2}`}))
	if a.Digest == b.Digest {
		t.Fatal("content change did not alter bundle digest")
	}
}

func TestBuildRefusesOversize(t *testing.T) {
	big := make([]byte, spec.MaxSpecBytes+1)
	for i := range big {
		big[i] = 'x'
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), big, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Build(dir); err == nil {
		t.Fatal("oversize spec packaged")
	} else {
		var tl *spec.TooLargeError
		if !errors.As(err, &tl) {
			t.Fatalf("err = %T %v, want typed TooLargeError", err, err)
		}
	}
}

func TestBuildRefusesSecrets(t *testing.T) {
	// Fixture secrets assemble at runtime from inert fragments so the
	// repository never holds a credential-shaped literal.
	skLive := "sk-" + "live-" + "ABCDEFGHIJKLMNOPQRSTUVWX"
	ghTok := "ghp_" + "abcdefghijklmnopqrstuvwxyz0123456789"
	dsn := "postgres://u:" + "s3kret-pw" + "@h/db"
	dir := writeWorkspace(t, map[string]string{
		"miniappspec.json": `{"app":{}}`,
		"intent.md":        "use key " + skLive + "\n",
	})
	if _, err := Build(dir); err == nil || !strings.Contains(err.Error(), "intent.md") {
		t.Fatalf("secret intent shipped: %v", err)
	}
	dir2 := writeWorkspace(t, map[string]string{
		"miniappspec.json": `{"app":{},"note":"db ` + dsn + `"}`,
	})
	if _, err := Build(dir2); err == nil || !strings.Contains(err.Error(), "miniappspec.json") {
		t.Fatalf("secret spec shipped: %v", err)
	}
	// Refusal names the file, never the value.
	dir3 := writeWorkspace(t, map[string]string{
		"miniappspec.json": `{"app":{}}`,
		"intent.md":        "token " + ghTok + "\n",
	})
	_, err := Build(dir3)
	if err == nil || strings.Contains(err.Error(), ghTok) {
		t.Fatalf("refusal leaks value: %v", err)
	}
}

func TestBuildExcludesAuthorityFiles(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"miniappspec.json":                  `{"app":{}}`,
		".studio/approvals/deploy-abc.json": `{"binding":{}}`,
		".studio/owner.json":                `{"uid":1}`,
		"notes.txt":                         "scratch",
	})
	b, err := Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range b.SortedNames() {
		if name != "miniappspec.json" {
			t.Fatalf("shipped %q", name)
		}
	}
	if len(b.Manifest.Files) != 1 {
		t.Fatalf("manifest = %+v", b.Manifest.Files)
	}
}
