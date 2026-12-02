package intake

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

// AssemblePageSize bounds one journal read; AssembleFileCap bounds one
// assembly batch (fail-closed past it — narrow the folder instead).
// 5000 files is already an absurd bundle; the cap keeps the freeze
// transaction (one row + pins per file) bounded.
const (
	AssemblePageSize = 500
	AssembleFileCap  = 5000
)

// W2 intake is flat-folder: subfolder entries are observed but never
// descended. Nested coverage comes from multiple cursors (one per
// folder), each an independent scan → bundle pipeline.

// AssembleScan bundles one scan's newly observed files: read observed
// rows since the watermark, group deterministically, freeze one
// bundle per group — or raise exactly one stable clarification when
// ambiguous. Idempotent: refreezing is a no-op and the clarification
// ID is stable per file set, so repeated scans neither duplicate
// bundles nor spam questions.
func AssembleScan(ctx context.Context, pool *pgxpool.Pool, tenant, owner string, epoch int64, conn, folder string, sinceSeq int64, conventions []Convention) (bundles int, ambiguous bool, lastSeq int64, err error) {
	if pool == nil {
		return 0, false, sinceSeq, fmt.Errorf("intake: assemble requires a pool")
	}
	if !orch.ValidTenantID(tenant) {
		return 0, false, sinceSeq, fmt.Errorf("intake: invalid tenant")
	}
	lastSeq = sinceSeq
	type observed struct {
		fileID, version, digest, name string
		size                          int64
		fileType                      string
		retrieved                     string
		seq                           int64
	}
	var found []observed
	seq := sinceSeq
	for {
		entries, err := orch.ListSince(ctx, pool, tenant, CursorLeaseKind, scopeID(conn, folder), seq, AssemblePageSize)
		if err != nil {
			return 0, false, sinceSeq, err
		}
		if len(entries) == 0 {
			break
		}
		for _, e := range entries {
			seq = e.Seq
			if e.Record != orch.JournalObserved {
				continue
			}
			var p struct {
				FileID     string `json:"file_id"`
				Version    string `json:"version"`
				Digest     string `json:"digest"`
				Name       string `json:"name"`
				Size       int64  `json:"size"`
				Type       string `json:"type"`
				Connection string `json:"connection"`
				Parked     bool   `json:"parked"`
			}
			if err := json.Unmarshal(e.Payload, &p); err != nil {
				return 0, false, sinceSeq, fmt.Errorf("intake: bad observed payload at seq %d", e.Seq)
			}
			if p.Type == "folder" {
				continue // observed, never descended (flat-folder scope).
			}
			if p.Parked {
				continue // over-cap files stay out of bundles (P2-1).
			}
			if p.FileID == "" || p.Version == "" || p.Digest == "" {
				return 0, false, sinceSeq, fmt.Errorf("intake: observed row lacks id/version/digest at seq %d", e.Seq)
			}
			found = append(found, observed{fileID: p.FileID, version: p.Version, digest: p.Digest, name: p.Name, size: p.Size, fileType: p.Type, retrieved: e.At.UTC().Format("2006-01-02T15:04:05Z"), seq: e.Seq})
			if len(found) > AssembleFileCap {
				return 0, false, sinceSeq, fmt.Errorf("intake: scan exceeds file cap (narrow the folder or split across cursors)")
			}
		}
		if len(entries) < AssemblePageSize {
			break
		}
	}
	lastSeq = seq
	if len(found) == 0 {
		return 0, false, lastSeq, nil
	}
	var mfiles []ManifestFile
	for _, f := range found {
		mfiles = append(mfiles, ManifestFile{BoxID: f.fileID, Version: f.version, Name: f.name, Digest: f.digest, Size: f.size, MediaType: MediaType(f.name), RetrievedAt: f.retrieved})
	}
	decision, err := DecideGrouping(mfiles, conventions)
	if err != nil {
		return 0, false, sinceSeq, err
	}
	if decision.Ambiguous {
		qid := stableQuestionID(mfiles)
		q := fmt.Sprintf("Ambiguous grouping in %s/%s: %s (%d files). Reply with the intended task split.",
			conn, folder, decision.Reason, len(mfiles))
		if err := RequestClarification(ctx, pool, tenant, owner, epoch, conn, folder, qid, q); err != nil {
			return 0, false, sinceSeq, err
		}
		return 0, true, lastSeq, nil
	}
	rule := "single-scan"
	if len(decision.Groups) > 1 {
		rule = "convention-split"
	}
	for _, group := range decision.Groups {
		raw, digest, err := AssembleManifest(tenant, conn, folder, group, Grouping{Rule: rule, Inputs: []string{"scan"}}, nil, nil)
		if err != nil {
			return 0, false, sinceSeq, err
		}
		var digests []string
		for _, f := range group {
			digests = append(digests, f.Digest)
		}
		if _, _, err := FreezeBundle(ctx, pool, tenant, owner, epoch, conn, folder, raw, digest, digests); err != nil {
			return 0, false, sinceSeq, err
		}
		bundles++
	}
	return bundles, false, lastSeq, nil
}

// stableQuestionID names one ambiguous file set: same set → same ID →
// the clarify job dedups instead of spamming every poll. Hashed with
// %q-quoted fields (P3-1): no separator exists to collide on, not
// even NUL-bearing inputs.
func stableQuestionID(files []ManifestFile) string {
	type pair struct{ id, version string }
	pairs := make([]pair, 0, len(files))
	for _, f := range files {
		pairs = append(pairs, pair{f.BoxID, f.Version})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].id != pairs[j].id {
			return pairs[i].id < pairs[j].id
		}
		return pairs[i].version < pairs[j].version
	})
	h := sha256.New()
	fmt.Fprintf(h, "grouping\x00%d\x00", len(pairs))
	for _, p := range pairs {
		fmt.Fprintf(h, "%q\x00%q\x00", p.id, p.version)
	}
	return "grouping-" + hex.EncodeToString(h.Sum(nil))[:16]
}

// readAssembledSeq returns the assembly watermark (0 when unset).
func readAssembledSeq(ctx context.Context, pool *pgxpool.Pool, tenant, conn, folder string) int64 {
	var seq int64
	_ = store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		var raw []byte
		if err := tx.QueryRow(ctx, `SELECT COALESCE(page_checkpoint, '{}') FROM studio.poll_cursors WHERE tenant_id = $1 AND connection_id = $2 AND folder_id = $3`,
			tenant, conn, folder).Scan(&raw); err != nil {
			return err
		}
		var cp struct {
			Assembled int64 `json:"assembled_seq"`
		}
		if err := json.Unmarshal(raw, &cp); err != nil {
			return err
		}
		seq = cp.Assembled
		return nil
	})
	return seq
}

// writeAssembledSeq advances the assembly watermark, preserving the
// rest of the checkpoint document.
func writeAssembledSeq(ctx context.Context, pool *pgxpool.Pool, tenant, conn, folder string, seq int64) error {
	return store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		var raw []byte
		if err := tx.QueryRow(ctx, `SELECT COALESCE(page_checkpoint, '{}') FROM studio.poll_cursors WHERE tenant_id = $1 AND connection_id = $2 AND folder_id = $3`,
			tenant, conn, folder).Scan(&raw); err != nil {
			return err
		}
		var cp map[string]any
		if err := json.Unmarshal(raw, &cp); err != nil {
			cp = map[string]any{}
		}
		cp["assembled_seq"] = seq
		merged, err := json.Marshal(cp)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE studio.poll_cursors SET page_checkpoint = $1, updated_at = now()
WHERE tenant_id = $2 AND connection_id = $3 AND folder_id = $4`,
			merged, tenant, conn, folder)
		return err
	})
}
