package server

// Source registration for the v2.2 framework surface (plan2
// V2P2-04). Snapshots a workspace subtree into immutable,
// content-addressed rows: canonical manifest + per-file
// bytes + tree digest, pinned to the approved plan version
// that authorized the code. Same bytes → same snapshot id
// (dedupe); redelivered keys converge; review and validation
// always consume snapshot bytes, never live workspace bytes
// (list-then-read races change the digest, never the
// binding — a swapped file yields a different snapshot,
// still truthful about what was read).
//
// Registration records bytes faithfully; it does not judge
// them. Malformed or rule-breaking trees register fine and
// fail later at Verify/validate — evidence first, verdicts
// at the gates that own them.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp/audit"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Snapshot size bounds (fail closed; Miniapp sources are small).
const (
	maxSnapshotFileBytes  = 1 << 20
	maxSnapshotTotalBytes = 32 << 20
	maxSnapshotFiles      = 4096
)

// RegisterCode snapshots a workspace subtree against an
// approved plan version. All persistence is atomic in one
// tenant-scoped transaction with the audit row.
func (s *Server) RegisterCode(ctx context.Context, tenant string, sub mcp.CodeSubmission) (mcp.CodeReceipt, error) {
	var out mcp.CodeReceipt
	if tenant == "" || sub.ProjectID == "" || sub.PlanID == "" {
		return out, fmt.Errorf("server: register requires tenant, project, and plan")
	}
	if sub.Path == "" {
		return out, fmt.Errorf("server: register requires a path")
	}
	if sub.IdemKey == "" {
		return out, fmt.Errorf("server: register requires an idempotency key")
	}
	if sub.Agent == "" || sub.AuthorityKind == "" || sub.AuthorityID == "" {
		return out, fmt.Errorf("server: register requires audit attribution")
	}
	if sub.PlanVersion < 1 {
		return out, fmt.Errorf("server: plan version must be >= 1")
	}
	var workspace string
	if err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT workspace FROM studio.projects WHERE id = $1 AND tenant_id = $2`,
			sub.ProjectID, tenant).Scan(&workspace); err != nil {
			return fmt.Errorf("server: unknown project")
		}
		var planState string
		var planVersion int64
		if err := tx.QueryRow(ctx, `SELECT state, version FROM studio.plans
			WHERE tenant_id = $1 AND id = $2`, tenant, sub.PlanID).Scan(&planState, &planVersion); err != nil {
			return fmt.Errorf("server: unknown plan")
		}
		if planState != "approved" || planVersion != sub.PlanVersion {
			return fmt.Errorf("server: plan version is not approved-current")
		}
		return nil
	}); err != nil {
		return out, err
	}
	if workspace == "" {
		return out, fmt.Errorf("server: project workspace not bound (register it first)")
	}
	canon, err := admit.ResolveWorkspaceRoot(workspace)
	if err != nil {
		return out, err
	}
	target, err := admit.ContainPath(canon, sub.Path)
	if err != nil {
		return out, err
	}
	st, err := os.Stat(target)
	if err != nil || !st.IsDir() {
		return out, fmt.Errorf("server: snapshot path is not a directory")
	}
	// Read + hash the tree (shared traversal with admission).
	rels, err := admit.ListAllFiles(target)
	if err != nil {
		return out, err
	}
	if len(rels) > maxSnapshotFiles {
		return out, fmt.Errorf("server: snapshot holds %d files (max %d)", len(rels), maxSnapshotFiles)
	}
	sort.Strings(rels)
	type blob struct {
		path string
		sum  string
		size int64
		raw  []byte
	}
	blobs := make([]blob, 0, len(rels))
	var total int64
	for _, rel := range rels {
		raw, err := os.ReadFile(filepath.Join(target, rel))
		if err != nil {
			return out, fmt.Errorf("server: snapshot read %s: %w", rel, err)
		}
		if len(raw) > maxSnapshotFileBytes {
			return out, fmt.Errorf("server: snapshot file %s over %d bytes", rel, maxSnapshotFileBytes)
		}
		total += int64(len(raw))
		if total > maxSnapshotTotalBytes {
			return out, fmt.Errorf("server: snapshot over %d bytes total", maxSnapshotTotalBytes)
		}
		sum := sha256.Sum256(raw)
		blobs = append(blobs, blob{rel, "sha256:" + hex.EncodeToString(sum[:]), int64(len(raw)), raw})
	}
	manifest := make([]map[string]any, len(blobs))
	for i, b := range blobs {
		manifest[i] = map[string]any{"path": b.path, "sha256": b.sum, "size": b.size}
	}
	manifestRaw, err := json.Marshal(map[string]any{"files": manifest})
	if err != nil {
		return out, err
	}
	treeSum := sha256.Sum256(manifestRaw)
	digest := "sha256:" + hex.EncodeToString(treeSum[:])
	// Derived contract + fingerprint for the cross-version
	// check (best effort: unparseable trees record empty and
	// fail later at Verify, which owns rule judgment).
	derivedFP := ""
	derivedRaw := []byte(`{"operations":[],"signals":[]}`)
	if dc, findings, err := admit.DeriveContract(target, admitGoRels(rels)); err == nil && len(findings) == 0 {
		derivedFP = dc.Fingerprint()
		if raw, err := json.Marshal(dc); err == nil {
			derivedRaw = raw
		}
	}
	svc := audit.New(s.pool, s.logger)
	var ev audit.Event
	err = store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))`,
			"code-register", sub.ProjectID); err != nil {
			return err
		}
		// Redelivery converges on the original row.
		var dup mcp.CodeReceipt
		err := tx.QueryRow(ctx, `SELECT digest, manifest, file_count FROM studio.source_snapshots
			WHERE tenant_id = $1 AND idempotency_key = $2`, tenant, sub.IdemKey).Scan(
			&dup.Digest, &dup.Manifest, &dup.FileCount)
		if err == nil {
			dup.SnapshotID = dup.Digest
			dup.Duplicate = true
			out = dup
			ev = registerAuditEvent(tenant, sub, out, "registered-duplicate")
			return svc.InsertTx(ctx, tx, ev)
		}
		// Content dedupe: same bytes → same snapshot id.
		var haveManifest string
		var haveFiles int
		err = tx.QueryRow(ctx, `SELECT manifest, file_count FROM studio.source_snapshots
			WHERE tenant_id = $1 AND digest = $2`, tenant, digest).Scan(&haveManifest, &haveFiles)
		if err == nil {
			out = mcp.CodeReceipt{SnapshotID: digest, Digest: digest, Manifest: haveManifest, FileCount: haveFiles, Duplicate: true}
			ev = registerAuditEvent(tenant, sub, out, "registered-dedupe")
			return svc.InsertTx(ctx, tx, ev)
		}
		_, err = tx.Exec(ctx, `INSERT INTO studio.source_snapshots
			(tenant_id, digest, project_id, plan_id, plan_version, manifest, derived_fingerprint, derived_contract, file_count, idempotency_key)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			tenant, digest, sub.ProjectID, sub.PlanID, sub.PlanVersion, string(manifestRaw), derivedFP, string(derivedRaw), len(blobs), sub.IdemKey)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				// Lost a same-bytes race: converge on the winner.
				var wMan string
				var wFiles int
				if err := tx.QueryRow(ctx, `SELECT manifest, file_count FROM studio.source_snapshots
					WHERE tenant_id = $1 AND digest = $2`, tenant, digest).Scan(&wMan, &wFiles); err != nil {
					return err
				}
				out = mcp.CodeReceipt{SnapshotID: digest, Digest: digest, Manifest: wMan, FileCount: wFiles, Duplicate: true}
				ev = registerAuditEvent(tenant, sub, out, "registered-dedupe")
				return svc.InsertTx(ctx, tx, ev)
			}
			return err
		}
		for _, b := range blobs {
			if _, err := tx.Exec(ctx, `INSERT INTO studio.snapshot_files
				(tenant_id, snapshot_digest, path, blob_digest, bytes) VALUES ($1, $2, $3, $4, $5)`,
				tenant, digest, b.path, b.sum, b.raw); err != nil {
				return err
			}
		}
		out = mcp.CodeReceipt{SnapshotID: digest, Digest: digest, Manifest: string(manifestRaw), FileCount: len(blobs)}
		ev = registerAuditEvent(tenant, sub, out, "registered")
		return svc.InsertTx(ctx, tx, ev)
	})
	if err != nil {
		return mcp.CodeReceipt{}, err
	}
	svc.Log(ev)
	return out, nil
}

// admitGoRels filters snapshot rels to Go sources for derivation.
func admitGoRels(rels []string) []string {
	var out []string
	for _, r := range rels {
		if len(r) >= 3 && r[len(r)-3:] == ".go" {
			out = append(out, r)
		}
	}
	return out
}

func registerAuditEvent(tenant string, sub mcp.CodeSubmission, out mcp.CodeReceipt, outcome string) audit.Event {
	return audit.Event{
		TenantID: tenant, AgentID: sub.Agent,
		AuthorityKind: sub.AuthorityKind, AuthorityID: sub.AuthorityID,
		MiniappID: "studio", Version: "v2.2",
		Tool: "code.register", InvocationID: sub.IdemKey,
		Action: "invoke", Outcome: outcome,
		Details: []byte(`{"snapshot":"` + out.Digest + `","files":` + fmt.Sprintf("%d", out.FileCount) + `}`),
	}
}
