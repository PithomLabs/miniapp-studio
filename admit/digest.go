package admit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Snapshot size limits (single rule shared by registration
// and PR preparation — define once, reference everywhere).
const (
	MaxSnapshotFileBytes  = 1 << 20
	MaxSnapshotTotalBytes = 32 << 20
	MaxSnapshotFiles      = 4096
)

// TreeFile is one digested tree entry.
type TreeFile struct {
	Path string
	Sum  string
	Size int64
	Raw  []byte
}

// TreeDigest is the canonical snapshot digest over a tree:
// sha256 over {"files":[{path,sha256,size}]} with files in
// ListTreeFiles order (sorted). Byte-identical for
// byte-identical trees regardless of location (dotfiles
// and .git excluded by the shared traversal — so a
// git-archived tree digests exactly like the worktree it
// came from, which the PR adapter relies on; vendor/
// INCLUDED — shipped bytes enter identity).
type TreeDigest struct {
	Digest string
	Files  []TreeFile
	// ManifestRaw is the exact canonical manifest bytes the
	// digest covers (persisted by registration).
	ManifestRaw []byte
}

// DigestTree hashes a tree exactly as registration does.
// The manifest JSON shape is FROZEN (map keys sort
// deterministically: path, sha256, size) — any change
// alters every future snapshot digest, so the golden test
// pins it.
func DigestTree(dir string) (TreeDigest, error) {
	var zero TreeDigest
	rels, err := ListTreeFiles(dir)
	if err != nil {
		return zero, err
	}
	if len(rels) > MaxSnapshotFiles {
		return zero, fmt.Errorf("admit: snapshot holds %d files (max %d)", len(rels), MaxSnapshotFiles)
	}
	sort.Strings(rels)
	files := make([]TreeFile, 0, len(rels))
	var total int64
	for _, rel := range rels {
		raw, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			return zero, fmt.Errorf("admit: snapshot read %s: %w", rel, err)
		}
		if len(raw) > MaxSnapshotFileBytes {
			return zero, fmt.Errorf("admit: snapshot file %s over %d bytes", rel, MaxSnapshotFileBytes)
		}
		total += int64(len(raw))
		if total > MaxSnapshotTotalBytes {
			return zero, fmt.Errorf("admit: snapshot over %d bytes total", MaxSnapshotTotalBytes)
		}
		sum := sha256.Sum256(raw)
		files = append(files, TreeFile{rel, "sha256:" + hex.EncodeToString(sum[:]), int64(len(raw)), raw})
	}
	manifest := make([]map[string]any, len(files))
	for i, b := range files {
		manifest[i] = map[string]any{"path": b.Path, "sha256": b.Sum, "size": b.Size}
	}
	manifestRaw, err := json.Marshal(map[string]any{"files": manifest})
	if err != nil {
		return zero, err
	}
	treeSum := sha256.Sum256(manifestRaw)
	return TreeDigest{
		Digest:      "sha256:" + hex.EncodeToString(treeSum[:]),
		Files:       files,
		ManifestRaw: manifestRaw,
	}, nil
}
