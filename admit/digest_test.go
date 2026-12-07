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
		"a.go":      "package a\n",
		".git/HEAD": "ref: refs/heads/main\n",
		".hidden":   "x",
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
		t.Fatalf("dotfiles changed the digest: %s vs %s", a.Digest, b.Digest)
	}
}

func TestDigestTreeCoversVendor(t *testing.T) {
	// vendor/ ENTERS identity (offline-vendor model): a
	// 1-byte vendor change is a different snapshot. (Go
	// itself does not hash vendor file contents — Studio's
	// digest is the tamper binding; the sandbox pair-test
	// proves both halves.)
	base := writeDigestTree(t, map[string]string{
		"a.go":          "package a\n",
		"vendor/v/v.go": "package v\n",
	})
	a, err := DigestTree(base)
	if err != nil {
		t.Fatal(err)
	}
	tampered := writeDigestTree(t, map[string]string{
		"a.go":          "package a\n",
		"vendor/v/v.go": "package v // x\n",
	})
	b, err := DigestTree(tampered)
	if err != nil {
		t.Fatal(err)
	}
	if a.Digest == b.Digest {
		t.Fatal("1-byte vendor change invisible to the digest (identity hole)")
	}
	unvendored := writeDigestTree(t, map[string]string{"a.go": "package a\n"})
	c, err := DigestTree(unvendored)
	if err != nil {
		t.Fatal(err)
	}
	if a.Digest == c.Digest {
		t.Fatal("adding vendor/ invisible to the digest (identity hole)")
	}
}
