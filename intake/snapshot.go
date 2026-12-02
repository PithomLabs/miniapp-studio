package intake

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

// ManifestFile is one frozen file: identity + version + bytes digest.
// Name is display-only (never identity); it enters the manifest
// because the frozen bundle spec requires it, but never journal
// payloads or logs (names may be secret-bearing).
type ManifestFile struct {
	BoxID       string `json:"box_id"`
	Version     string `json:"version"`
	Name        string `json:"name"`
	Digest      string `json:"digest"`
	Size        int64  `json:"size"`
	MediaType   string `json:"media_type"`
	RetrievedAt string `json:"retrieved_at"`
}

// PolicyRef pins one policy/skill input by ID + version + digest.
type PolicyRef struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

// Grouping records HOW files became one bundle (audit trail, never a
// guess: ambiguous inputs route to the human and produce no bundle).
type Grouping struct {
	Rule   string   `json:"rule"`
	Inputs []string `json:"inputs"`
}

// ManifestVersion pins the canonical encoding. Bump only with a
// migration-grade decision (all digests change).
const ManifestVersion = "w2-v1"

// Manifest is the full canonical bundle record. Field order is part
// of the digest: do not reorder, and any new field changes digests
// (a migration-grade decision, never quiet).
type Manifest struct {
	Version     string            `json:"manifest_version"`
	Tenant      string            `json:"tenant"`
	Connection  string            `json:"connection"`
	Folder      string            `json:"folder"`
	Files       []ManifestFile    `json:"files"`
	Grouping    Grouping          `json:"grouping"`
	Policies    []PolicyRef       `json:"policies"`
	Context     map[string]string `json:"context"`
	EntriesHash string            `json:"entries_hash"`
}

// AssembleManifest builds the canonical manifest bytes + full digest.
// Files are sorted by Box ID; digest = SHA-256 over the canonical
// JSON (v2 correction 4). entries_hash is the frozen sorted
// path:digest:size component, retained inside the manifest.
func AssembleManifest(tenant, conn, folder string, files []ManifestFile, grouping Grouping, policies []PolicyRef, context map[string]string) (manifest []byte, digest string, err error) {
	if tenant == "" || conn == "" || folder == "" {
		return nil, "", fmt.Errorf("intake: manifest requires tenant/connection/folder")
	}
	if len(files) == 0 {
		return nil, "", fmt.Errorf("intake: manifest requires at least one file")
	}
	sorted := append([]ManifestFile(nil), files...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].BoxID < sorted[j].BoxID })
	for _, f := range sorted {
		if f.BoxID == "" || f.Version == "" || f.Digest == "" {
			return nil, "", fmt.Errorf("intake: file lacks id/version/digest")
		}
	}
	var lines []string
	for _, f := range sorted {
		lines = append(lines, fmt.Sprintf("%s:%s:%d", f.BoxID, f.Digest, f.Size))
	}
	sort.Strings(lines)
	entrySum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	if policies == nil {
		policies = []PolicyRef{}
	}
	if context == nil {
		context = map[string]string{}
	}
	m := Manifest{
		Version: ManifestVersion, Tenant: tenant, Connection: conn, Folder: folder,
		Files: sorted, Grouping: grouping, Policies: policies,
		Context: context, EntriesHash: hex.EncodeToString(entrySum[:]),
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:]), nil
}

// VerifyManifest recomputes the digest over the given bytes and
// compares in constant time. Every consumer re-verifies before use.
func VerifyManifest(manifest []byte, digest string) error {
	sum := sha256.Sum256(manifest)
	want, err := hex.DecodeString(digest)
	if err != nil || len(want) != sha256.Size {
		return fmt.Errorf("intake: malformed manifest digest")
	}
	if subtle.ConstantTimeCompare(sum[:], want) != 1 {
		return fmt.Errorf("intake: manifest digest mismatch")
	}
	return nil
}

// Convention is one owner-configured grouping rule: files under
// Subpath belong to one task named Task. Anything matching no rule
// alongside anything else is ambiguous (fail-closed to human).
type Convention struct {
	Task    string `json:"task"`
	Subpath string `json:"subpath"`
}

// GroupDecision is the deterministic grouping outcome. Ambiguous
// decisions carry no groups: nothing is auto-tasked on a guess.
type GroupDecision struct {
	Groups    [][]ManifestFile
	Ambiguous bool
	Reason    string
}

// DecideGrouping applies the frozen grouping order conservatively:
// W2 implements explicit folder relationships + configured
// conventions only. Natural-language interpretation belongs to the
// generator (W3+); here, anything not deterministically grouped is
// ambiguous and routes to the human via Slack + Box record.
// ValidateConventions rejects malformed grouping rules (P3-7): an
// empty Subpath would silently match every file (catch-all by
// typo), and an empty Task names nothing. There is no catch-all
// syntax — files matching no rule are ambiguous by design.
func ValidateConventions(conventions []Convention) error {
	for i, c := range conventions {
		if c.Task == "" || c.Subpath == "" {
			return fmt.Errorf("intake: convention %d needs task + subpath", i)
		}
	}
	return nil
}

func DecideGrouping(files []ManifestFile, conventions []Convention) (GroupDecision, error) {
	if err := ValidateConventions(conventions); err != nil {
		return GroupDecision{}, err
	}
	if len(files) == 0 {
		return GroupDecision{Ambiguous: true, Reason: "no files"}, nil
	}
	byTask := map[string][]ManifestFile{}
	var unmatched []ManifestFile
	for _, f := range files {
		matched := ""
		for _, c := range conventions {
			if strings.HasPrefix(f.Name, c.Subpath) {
				matched = c.Task
				break
			}
		}
		if matched == "" {
			unmatched = append(unmatched, f)
			continue
		}
		byTask[matched] = append(byTask[matched], f)
	}
	if len(unmatched) > 0 && len(conventions) > 0 {
		return GroupDecision{Ambiguous: true, Reason: fmt.Sprintf("%d files match no convention", len(unmatched))}, nil
	}
	if len(byTask) > 1 {
		tasks := make([]string, 0, len(byTask))
		for t := range byTask {
			tasks = append(tasks, t)
		}
		sort.Strings(tasks)
		// Multiple conventional tasks in one scan: deterministic
		// split, one bundle per task — no ambiguity when every file
		// is convention-covered.
		var groups [][]ManifestFile
		for _, t := range tasks {
			groups = append(groups, byTask[t])
		}
		return GroupDecision{Groups: groups}, nil
	}
	if len(byTask) == 1 {
		for _, g := range byTask {
			return GroupDecision{Groups: [][]ManifestFile{g}}, nil
		}
	}
	// No conventions: one scan = one bundle (settling window groups
	// arrival only). Subfolder splits without conventions are NOT
	// auto-split — but neither are they ambiguous: a single scan of
	// related files is the normal case. True ambiguity (conflicting
	// task signals) needs content signals W2 does not read, so any
	// multi-root scan is conservatively flagged when roots differ.
	roots := map[string]bool{}
	for _, f := range unmatched {
		root := f.Name
		if i := strings.Index(root, "/"); i >= 0 {
			root = root[:i]
		} else {
			root = ""
		}
		roots[root] = true
	}
	if len(roots) > 1 {
		return GroupDecision{Ambiguous: true, Reason: fmt.Sprintf("files span %d top-level roots with no conventions", len(roots))}, nil
	}
	return GroupDecision{Groups: [][]ManifestFile{unmatched}}, nil
}

// MediaType maps a file name to a media type for manifest context.
// Unknown extensions are octet-stream, never guessed content.
func MediaType(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".md"), strings.HasSuffix(lower, ".markdown"):
		return "text/markdown"
	case strings.HasSuffix(lower, ".txt"):
		return "text/plain"
	case strings.HasSuffix(lower, ".json"):
		return "application/json"
	case strings.HasSuffix(lower, ".yaml"), strings.HasSuffix(lower, ".yml"):
		return "application/yaml"
	case strings.HasSuffix(lower, ".pdf"):
		return "application/pdf"
	case strings.HasSuffix(lower, ".png"):
		return "image/png"
	case strings.HasSuffix(lower, ".jpg"), strings.HasSuffix(lower, ".jpeg"):
		return "image/jpeg"
	default:
		return "application/octet-stream"
	}
}

// FreezeBundle writes one bundle row + junction pins + an observed
// journal effect in ONE tx, idempotently: the same digest refreezes
// to the existing row (manifest_id IS the digest — content
// addressed). blobDigests must be the files' content digests.
func FreezeBundle(ctx context.Context, pool *pgxpool.Pool, tenant, owner string, epoch int64, conn, folder string, manifest []byte, digest string, blobDigests []string) (manifestID string, inserted bool, err error) {
	if pool == nil {
		return "", false, fmt.Errorf("intake: freeze requires a pool")
	}
	if !orch.ValidTenantID(tenant) {
		return "", false, fmt.Errorf("intake: invalid tenant")
	}
	if err := VerifyManifest(manifest, digest); err != nil {
		return "", false, err
	}
	err = store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		if err := applyStmtTimeout(ctx, tx); err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(ctx, `
SELECT EXISTS (SELECT 1 FROM studio.prompt_bundles WHERE tenant_id = $1 AND manifest_id = $2)`,
			tenant, digest).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return nil
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO studio.prompt_bundles (tenant_id, manifest_id, manifest, digest, status)
VALUES ($1, $2, $3, $4, 'frozen')`,
			tenant, digest, manifest, digest); err != nil {
			return err
		}
		for _, d := range blobDigests {
			if _, err := tx.Exec(ctx, `
INSERT INTO studio.prompt_bundle_blobs (tenant_id, manifest_id, digest)
VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
				tenant, digest, d); err != nil {
				return err
			}
		}
		obs, _ := json.Marshal(map[string]string{"connection": conn, "manifest": digest})
		if _, err := orch.Append(ctx, tx, tenant, CursorLeaseKind, scopeID(conn, folder), orch.JournalEffect, owner, epoch, obs); err != nil {
			return err
		}
		inserted = true
		return nil
	})
	if err != nil {
		return "", false, err
	}
	return digest, inserted, nil
}

// FilterPinned splits digests into pinned (referenced by a bundle —
// never collectible) and unpinned. The blob sweeper does not exist
// yet (W6 retention); when written, it MUST consult this predicate.
func FilterPinned(ctx context.Context, pool *pgxpool.Pool, tenant string, digests []string) (pinned, unpinned []string, err error) {
	if pool == nil {
		return nil, nil, fmt.Errorf("intake: filter requires a pool")
	}
	if !orch.ValidTenantID(tenant) {
		return nil, nil, fmt.Errorf("intake: invalid tenant")
	}
	err = store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		for _, d := range digests {
			var exists bool
			if err := tx.QueryRow(ctx, `
SELECT EXISTS (SELECT 1 FROM studio.prompt_bundle_blobs WHERE tenant_id = $1 AND digest = $2)`,
				tenant, d).Scan(&exists); err != nil {
				return err
			}
			if exists {
				pinned = append(pinned, d)
			} else {
				unpinned = append(unpinned, d)
			}
		}
		return nil
	})
	return pinned, unpinned, err
}
