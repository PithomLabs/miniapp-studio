package admit

import (
	"os"
	"path/filepath"
	"testing"
)

func writeDigestTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestDigestTreeGolden(t *testing.T) {
	// Pins the digest algorithm against silent drift: this
	// exact tree must ALWAYS produce this exact digest (any
	// change alters every future snapshot id).
	dir := writeDigestTree(t, map[string]string{
		"miniapp.json": "{\"id\":\"g\"}\n",
		"main.go":      "package main\n\nfunc main() {}\n",
	})
	got, err := DigestTree(dir)
	if err != nil {
		t.Fatal(err)
	}
	const want = "sha256:3f15031889caa742b44ff6bc4ec507af03c600f979e144f212f449f3894fb9dd"
	if got.Digest != want {
		t.Fatalf("digest = %s, want %s", got.Digest, want)
	}
}

func TestDigestTreeSkipsDotfiles(t *testing.T) {
	// .git/ and dotfiles never enter the digest (worktree ≡
	// archive, which the PR correspondence check relies on).
	plain := writeDigestTree(t, map[string]string{"a.go": "package a\n"})
	dotted := writeDigestTree(t, map[string]string{
		"a.go":          "package a\n",
		".git/HEAD":     "ref: refs/heads/main\n",
		".hidden":       "x",
		"vendor/v/v.go": "package v\n",
	})
	a, err := DigestTree(plain)
	if err != nil {
		t.Fatal(err)
	}
	b, err := DigestTree(dotted)
	if err != nil {
		t.Fatal(err)
	}
	if a.Digest != b.Digest {
		t.Fatalf("dotfiles/vendor changed the digest: %s vs %s", a.Digest, b.Digest)
	}
}
