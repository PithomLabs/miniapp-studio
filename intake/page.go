package intake

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/artifact"
	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

// CommittedFile is one downloaded file awaiting the page commit:
// listing metadata plus bytes. Folders commit metadata-only (Data
// nil) so the S4 assembler still sees folder relationships.
type CommittedFile struct {
	Entry BoxEntry
	Data  []byte
}

// CommitPage persists one listing page atomically: per-file dedup
// reservation (Box file ID + version — gate 1), blob rows for new
// files, observed journal rows under the delegated cursor lease, and
// the page checkpoint. Reruns collapse: already-frozen files commit
// zero rows. Journal payloads carry names/sizes/media alongside IDs:
// names live in tenant-RLS rows only (journal, manifest — the frozen
// bundle spec requires them) and are forbidden in logs, receipts,
// errors, and Slack payloads except human-directed clarification
// text, which the S7 audit polices.
func CommitPage(ctx context.Context, pool *pgxpool.Pool, tenant, owner string, epoch int64, conn, folder, marker string, files []CommittedFile) (int, error) {
	if pool == nil {
		return 0, fmt.Errorf("intake: commit requires a pool")
	}
	if !orch.ValidTenantID(tenant) {
		return 0, fmt.Errorf("intake: invalid tenant")
	}
	committed := 0
	err := store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		if err := applyStmtTimeout(ctx, tx); err != nil {
			return err
		}
		for _, f := range files {
			// Parked files (over the per-file cap, never downloaded):
			// one journal row ever per (file, version); re-polls go
			// quiet via the park key instead of terminal-spamming.
			if f.Entry.Type == "file" && f.Data == nil {
				if f.Entry.Size <= artifact.MaxFileBytes {
					return fmt.Errorf("intake: missing bytes for %s/%s (worker must download everything under cap)", conn, f.Entry.ID)
				}
				parked, _, err := orch.TryInsert(ctx, tx, tenant, orch.DedupKey("park", conn, f.Entry.ID, f.Entry.Version), []byte(`{"parked":true}`))
				if err != nil {
					return err
				}
				if !parked {
					continue
				}
				obs, _ := json.Marshal(map[string]any{
					"connection": conn, "file_id": f.Entry.ID,
					"version": f.Entry.Version, "digest": "",
					"name": f.Entry.Name, "size": f.Entry.Size,
					"type": "file", "parked": true,
				})
				if _, err := orch.Append(ctx, tx, tenant, CursorLeaseKind, scopeID(conn, folder), orch.JournalObserved, owner, epoch, obs); err != nil {
					return err
				}
				committed++
				continue
			}
			key := orch.DedupKey("box", conn, f.Entry.ID, f.Entry.Version)
			receipt, _ := json.Marshal(map[string]string{"file_id": f.Entry.ID, "version": f.Entry.Version})
			inserted, _, err := orch.TryInsert(ctx, tx, tenant, key, receipt)
			if err != nil {
				return err
			}
			if !inserted {
				continue
			}
			digest := ""
			if f.Entry.Type == "file" {
				sum := sha256.Sum256(f.Data)
				digest = hex.EncodeToString(sum[:])
				if _, err := tx.Exec(ctx, `
INSERT INTO studio.artifact_blobs (tenant_id, digest, bytes, size_bytes)
VALUES ($1, $2, $3, $4)
ON CONFLICT (tenant_id, digest) DO NOTHING`,
					tenant, digest, f.Data, len(f.Data)); err != nil {
					return err
				}
			}
			obs, _ := json.Marshal(map[string]any{
				"connection": conn, "file_id": f.Entry.ID,
				"version": f.Entry.Version, "digest": digest,
				"name": f.Entry.Name, "size": f.Entry.Size,
				"type": f.Entry.Type,
			})
			if _, err := orch.Append(ctx, tx, tenant, CursorLeaseKind, scopeID(conn, folder), orch.JournalObserved, owner, epoch, obs); err != nil {
				return err
			}
			committed++
		}
		checkpoint, _ := json.Marshal(map[string]any{"marker": marker, "files": len(files), "committed": committed})
		_, err := tx.Exec(ctx, `
UPDATE studio.poll_cursors
SET page_checkpoint = $1, last_scan_files = last_scan_files + $2, updated_at = now()
WHERE tenant_id = $3 AND connection_id = $4 AND folder_id = $5`,
			checkpoint, committed, tenant, conn, folder)
		return err
	})
	if err != nil {
		return 0, err
	}
	return committed, nil
}

// RecordBackoff parks a cursor until `until` and journals the reason
// as an effect on the cursor (rate limit / transient outcome).
func RecordBackoff(ctx context.Context, pool *pgxpool.Pool, tenant, owner string, epoch int64, conn, folder string, until time.Time, reason string) error {
	if pool == nil {
		return fmt.Errorf("intake: backoff requires a pool")
	}
	if !orch.ValidTenantID(tenant) {
		return fmt.Errorf("intake: invalid tenant")
	}
	return store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
UPDATE studio.poll_cursors SET backoff_until = $1, updated_at = now()
WHERE tenant_id = $2 AND connection_id = $3 AND folder_id = $4`,
			until, tenant, conn, folder); err != nil {
			return err
		}
		obs, _ := json.Marshal(map[string]string{"connection": conn, "reason": reason})
		_, err := orch.Append(ctx, tx, tenant, CursorLeaseKind, scopeID(conn, folder), orch.JournalEffect, owner, epoch, obs)
		return err
	})
}
