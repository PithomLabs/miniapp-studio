package admit

// SDK vendor-drift gate (M-18, relocated from server/ for the
// AP1 commit: server/ needs the MCP2 service surface to
// compile, so the gate lives with the admission authority
// until server/ lands — assertions identical).

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// NOTE (P1 migration): golden-summarizer moved to PithomLabs/miniapps
// (sdk pinned at v0.1.3; byte-identity proven at migration). Its drift
// coverage now lives in the miniapps repo gates; only in-repo trees
// keep drift tests here.
func TestMomNPopVendorDrift(t *testing.T) {
	assertVendorDrift(t, "mom-n-pop")
}

// assertVendorDrift requires the tree's vendored SDK copy to
// stay byte-identical to sdk/ for every consumed file: all
// non-test .go files (recursive — subpackages ship too), go.mod,
// and the policy profile document. Test files and design notes
// are excluded (consumers never build them). Extended from the
// 3-file list in AP1-0-02 (refs.go would otherwise drift silently
// and break Miniapp builds); profile.json added in AP1-0-03.
// BIDIRECTIONAL (M-18): the reverse walk fails on vendor files
// with no SDK source (hand-added extras and stale leftovers
// used to pass silently — the vendored copy "ahead of source").
// Intentional generated/permitted files belong in
// vendorExtraAllow with a reason — arbitrary extras fail.
func assertVendorDrift(t *testing.T, tree string) {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	repo := filepath.Dir(filepath.Dir(thisFile))
	sdkDir := filepath.Join(repo, "sdk")
	vendDir := filepath.Join(repo, "miniapps", tree, "third_party", "sdk")
	consumed := map[string]bool{}
	var names []string
	err := filepath.WalkDir(sdkDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(sdkDir, path)
		if err != nil {
			return err
		}
		if rel == "go.mod" || rel == filepath.Join("policy", "profile.json") ||
			(strings.HasSuffix(rel, ".go") && !strings.HasSuffix(rel, "_test.go")) {
			names = append(names, rel)
			consumed[rel] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(names) == 0 {
		t.Fatal("drift gate found no sdk files (vacuous)")
	}
	for _, name := range names {
		want, err := os.ReadFile(filepath.Join(sdkDir, name))
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(vendDir, name))
		if err != nil {
			t.Fatalf("vendored %s missing: %v", name, err)
		}
		if string(want) != string(got) {
			t.Fatalf("vendored %s drifted from sdk/%s", name, name)
		}
	}
	// Reverse leg: no vendor file without SDK source.
	if err := filepath.WalkDir(vendDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(vendDir, path)
		if err != nil {
			return err
		}
		if !consumed[rel] && !vendorExtraAllow[rel] {
			t.Fatalf("vendored %s has no sdk/ source (remove it or allowlist with a reason)", rel)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// vendorExtraAllow names vendor files with no sdk/ source that
// are INTENTIONAL (generated outputs, platform shims). Empty
// today — both trees are exact consumed subsets. Additions need
// a reason comment; the reverse leg fails everything else.
var vendorExtraAllow = map[string]bool{}
