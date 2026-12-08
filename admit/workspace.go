package admit

// Shared workspace path validation for the v2.2 framework
// (plan2 V2P1-01; consumed by the V2P2-04 snapshotter).
// Pure filesystem checks, no DB: resolve the declared root
// to canonical form, then contain every later path inside
// it. Symlink escapes refuse (plan2 A07); loops and missing
// paths fail closed and loud.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ResolveWorkspaceRoot canonicalizes a declared workspace
// root: absolute, existing directory, symlinks evaluated.
// The returned path is the binding identity recorded on the
// project row — later checks compare against this exact
// string, never the user-supplied spelling.
func ResolveWorkspaceRoot(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("admit: workspace path empty")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("admit: workspace path: %w", err)
	}
	st, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("admit: workspace %s: %w", abs, err)
	}
	if !st.IsDir() {
		return "", fmt.Errorf("admit: workspace %s is not a directory", abs)
	}
	canon, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("admit: workspace %s: %w", abs, err)
	}
	return canon, nil
}

// ContainPath resolves p (absolute or root-relative) and
// requires the result to sit inside the canonical root.
// Outside paths refuse — content outside the workspace must
// never be registered under an inside name (A07).
func ContainPath(root, p string) (string, error) {
	if p == "" {
		return "", fmt.Errorf("admit: path empty")
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, p)
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("admit: path: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		// Nonexistent leaf under an existing contained dir is
		// expressible (registration may precede file creation);
		// resolve the parent and reattach the leaf. But a
		// DANGLING SYMLINK leaf is not a missing file: it
		// already names its escape target, so it refuses.
		if lst, lerr := os.Lstat(abs); lerr == nil {
			if lst.Mode()&os.ModeSymlink != 0 {
				return "", fmt.Errorf("admit: dangling symlink %s", abs)
			}
			return "", fmt.Errorf("admit: path %s: %w", abs, err)
		} else if !os.IsNotExist(lerr) {
			return "", fmt.Errorf("admit: path %s: %w", abs, err)
		}
		parent, perr := filepath.EvalSymlinks(filepath.Dir(abs))
		if perr != nil {
			return "", fmt.Errorf("admit: path %s: %w", abs, err)
		}
		resolved = filepath.Join(parent, filepath.Base(abs))
	}
	if !isUnder(root, resolved) {
		return "", fmt.Errorf("admit: path escapes the workspace")
	}
	return resolved, nil
}

// ListFiles returns workspace-relative .go paths under root
// using the same traversal (symlink/loop/vendor/dot-dir
// rules) as admission. Exported for the V2P2-04 snapshotter
// so intake and admission never disagree on membership.
func ListFiles(root string) ([]string, error) {
	return goFiles(root)
}

// ListAllFiles lists every non-skipped file (any extension)
// under root with the identical traversal rules
// (vendor/dotfiles skipped — judgment traversal).
func ListAllFiles(root string) ([]string, error) {
	return walkFiltered(root, func(string) bool { return true }, false)
}

// ListTreeFiles lists the IDENTITY set: ListAllFiles PLUS
// vendor/ (dotfiles/.git still skipped so worktree ≡
// archive). The snapshot digest hashes exactly this set:
// vendored deps are shipped bytes (W6-followup offline
// model) and must enter the digest, or a 1-byte vendor
// change would be identity-invisible.
func ListTreeFiles(root string) ([]string, error) {
	return walkFiltered(root, func(string) bool { return true }, true)
}

// SafeRelPath reports whether rel is a safe link-relative path
// for materialization: non-empty, relative, no parent escapes.
func SafeRelPath(rel string) bool {
	if rel == "" || filepath.IsAbs(rel) {
		return false
	}
	for _, seg := range strings.Split(rel, "/") {
		if seg == ".." || seg == "" {
			return false
		}
	}
	return !strings.Contains(rel, "\\")
}
