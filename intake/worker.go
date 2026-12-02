package intake

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/artifact"
	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

// MaxPollAttempts bounds poison-job retries: past this many claims
// the job goes terminal + UNKNOWN instead of burning forever.
const MaxPollAttempts = 10

// BackoffFloor is the minimum park on a transient with no guidance.
const BackoffFloor = time.Minute

// FatalBackoff parks a cursor after a fatal bridge/page/assembly
// failure (P2-1): poison retries at most once an hour, and the
// stable UNKNOWN key keeps exactly one row per (cursor, class).
const FatalBackoff = time.Hour

// commitPageFn commits one chunk (indirect for fault injection;
// production value is CommitPage).
var commitPageFn = CommitPage

// Bridge delivers one bridge call. Production implementations sign
// over HTTPS (wired outside intake — intake never imports the
// gateway); tests inject fakes. Bridge calls run OUTSIDE database
// transactions: network never holds a tx open.
type Bridge interface {
	ListPage(ctx context.Context, req PollRequest) (PollResponse, error)
	Download(ctx context.Context, req DownloadRequest) (DownloadResponse, error)
}

// PollJobPayload is the outbox job body: folder identity plus the
// delegated cursor lease (owner, epoch). The job row is the
// delegation: the tick claimed the cursor and authorizes whoever
// claims the job to commit under that lease while it verifies.
type PollJobPayload struct {
	ConnectionID string `json:"connection_id"`
	FolderID     string `json:"folder_id"`
	Owner        string `json:"owner"`
	Epoch        int64  `json:"epoch"`
}

// PollOnce claims one PollKind job and runs its scan to completion:
// page loop (bridge list → selective download → chunked atomic page
// commits), assembly, then Done. Claimed=false means no job awaited.
// claimTTL must cover a full scan; overruns are safe (dedup collapse)
// but wasteful.
//
// Failure policy (P2-1/P3-4 — every branch bounded, none wedges):
// rate-limit/transient → backoff + requeue; commit errors → requeue
// (attempt cap bounds poison, then terminal); lease-fenced commit →
// requeue (another scan owns the cursor); bridge fatal/shape/auth →
// 1h backoff + terminal + ONE stable UNKNOWN per (cursor, class);
// assembly/watermark errors → 1h backoff + requeue + stable UNKNOWN.
// Operator recourse for persistent fatals: fix the cause (auth,
// shape, folder breadth), or narrow/split the intake folder —
// cursors never advance past uncommitted work, so nothing is lost.
func PollOnce(ctx context.Context, pool *pgxpool.Pool, tenant, claimer string, claimTTLSeconds int64, bridge Bridge, conventions []Convention) (claimed bool, err error) {
	if pool == nil || bridge == nil {
		return false, fmt.Errorf("intake: poll requires pool and bridge")
	}
	if !orch.ValidTenantID(tenant) {
		return false, fmt.Errorf("intake: invalid tenant")
	}
	var job orch.OutboxItem
	err = store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		got, err := orch.ClaimKind(ctx, tx, tenant, claimer, PollKind, 1, claimTTLSeconds)
		if err != nil {
			return err
		}
		if len(got) == 0 {
			return nil
		}
		job = got[0]
		return nil
	})
	if err != nil {
		return false, err
	}
	if job.ID == 0 {
		return false, nil
	}
	var payload PollJobPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return true, settleTerminal(ctx, pool, tenant, job.ID, payload, fmt.Sprintf("bad payload: %v", err))
	}
	if payload.ConnectionID == "" || payload.FolderID == "" || payload.Owner == "" || payload.Epoch < 1 {
		return true, settleTerminal(ctx, pool, tenant, job.ID, payload, "payload lacks folder or delegation")
	}
	claimed_attempts, err := attempts(ctx, pool, tenant, job.ID)
	if err != nil {
		return true, fmt.Errorf("intake: attempts unreadable: %w", err)
	}
	if claimed_attempts >= MaxPollAttempts {
		return true, settleTerminal(ctx, pool, tenant, job.ID, payload, "attempt cap exceeded")
	}
	marker := ""
	for {
		page, err := bridge.ListPage(ctx, PollRequest{ConnectionID: payload.ConnectionID, FolderID: payload.FolderID, Marker: marker})
		if err != nil {
			return true, settleBridgeErr(ctx, pool, tenant, job.ID, payload, err)
		}
		for _, chunk := range chunkEntries(page.Entries) {
			var files []CommittedFile
			for _, e := range chunk {
				cf := CommittedFile{Entry: e}
				// Over-cap files are parked, never downloaded;
				// folders carry metadata only.
				if e.Type == "file" && e.Size <= artifact.MaxFileBytes {
					dl, err := bridge.Download(ctx, DownloadRequest{ConnectionID: payload.ConnectionID, FolderID: payload.FolderID, FileID: e.ID})
					if err != nil {
						return true, settleBridgeErr(ctx, pool, tenant, job.ID, payload, err)
					}
					cf.Data = dl.Data
				}
				files = append(files, cf)
			}
			if _, err := commitPageFn(ctx, pool, tenant, payload.Owner, payload.Epoch, payload.ConnectionID, payload.FolderID, marker, files); err != nil {
				if errors.Is(err, orch.ErrFenced) {
					return true, requeue(ctx, pool, tenant, job.ID)
				}
				return true, requeue(ctx, pool, tenant, job.ID)
			}
		}
		if page.NextMarker == "" {
			break
		}
		marker = page.NextMarker
	}
	since := readAssembledSeq(ctx, pool, tenant, payload.ConnectionID, payload.FolderID)
	_, _, last, err := AssembleScan(ctx, pool, tenant, payload.Owner, payload.Epoch, payload.ConnectionID, payload.FolderID, since, conventions)
	if err != nil {
		return true, settleAssemblyErr(ctx, pool, tenant, job.ID, payload, err)
	}
	if last != since {
		if err := writeAssembledSeq(ctx, pool, tenant, payload.ConnectionID, payload.FolderID, last); err != nil {
			return true, settleAssemblyErr(ctx, pool, tenant, job.ID, payload, err)
		}
	}
	if err := store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		return orch.Done(ctx, tx, job.ID)
	}); err != nil {
		return true, err
	}
	return true, nil
}

func attempts(ctx context.Context, pool *pgxpool.Pool, tenant string, jobID int64) (int, error) {
	var n int
	err := store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT attempts FROM studio.orch_outbox WHERE id = $1`, jobID).Scan(&n)
	})
	if err != nil {
		return 0, err
	}
	return n, nil
}

// chunkEntries splits a page into commit chunks bounded by entry
// count and declared bytes (P2-1). Folders cost no bytes. Negative
// sizes never arrive (bridge refuses them); a zero total still yields
// one chunk so empty pages commit their checkpoint.
func chunkEntries(entries []BoxEntry) [][]BoxEntry {
	var chunks [][]BoxEntry
	var cur []BoxEntry
	var total int64
	flush := func() {
		if len(cur) > 0 {
			chunks = append(chunks, cur)
			cur = nil
			total = 0
		}
	}
	for _, e := range entries {
		if len(cur) >= MaxChunkEntries || (total+e.Size > MaxChunkBytes && len(cur) > 0) {
			flush()
		}
		cur = append(cur, e)
		if e.Type == "file" {
			total += e.Size
		}
	}
	flush()
	if len(chunks) == 0 {
		return [][]BoxEntry{{}}
	}
	return chunks
}

func requeue(ctx context.Context, pool *pgxpool.Pool, tenant string, jobID int64) error {
	return store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		return orch.Fail(ctx, tx, jobID, false)
	})
}

func settleTerminal(ctx context.Context, pool *pgxpool.Pool, tenant string, jobID int64, payload PollJobPayload, reason string) error {
	detail, _ := json.Marshal(map[string]string{"job": fmt.Sprint(jobID), "reason": reason})
	return store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		if err := orch.Fail(ctx, tx, jobID, true); err != nil {
			return err
		}
		_, _, err := orch.Record(ctx, tx, tenant, "poll", payload.ConnectionID+"/"+payload.FolderID, fmt.Sprintf("poll:%d", jobID), detail)
		return err
	})
}

func settleBridgeErr(ctx context.Context, pool *pgxpool.Pool, tenant string, jobID int64, payload PollJobPayload, err error) error {
	var rl *RateLimitedError
	var te *TransientError
	var se *ScopeError
	var ce *ConfigError
	var fe *FatalError
	switch {
	case errors.As(err, &rl):
		until := time.Now().UTC().Add(rl.RetryAfter)
		if err := RecordBackoff(ctx, pool, tenant, payload.Owner, payload.Epoch, payload.ConnectionID, payload.FolderID, until, "rate_limited"); err != nil {
			return err
		}
		return requeue(ctx, pool, tenant, jobID)
	case errors.As(err, &te):
		until := time.Now().UTC().Add(BackoffFloor)
		if err := RecordBackoff(ctx, pool, tenant, payload.Owner, payload.Epoch, payload.ConnectionID, payload.FolderID, until, "transient"); err != nil {
			return err
		}
		return requeue(ctx, pool, tenant, jobID)
	case errors.As(err, &se):
		return settleFatal(ctx, pool, tenant, jobID, payload, "scope", se.Msg)
	case errors.As(err, &ce):
		return settleFatal(ctx, pool, tenant, jobID, payload, "config", ce.Msg)
	case errors.As(err, &fe):
		return settleFatal(ctx, pool, tenant, jobID, payload, "shape", fe.Msg)
	default:
		return settleFatal(ctx, pool, tenant, jobID, payload, "bridge", err.Error())
	}
}

// settleFatal parks the cursor for an hour, terminals the job, and
// records ONE stable UNKNOWN per (cursor, class) — poison retries at
// most hourly and never spams UNKNOWN rows (P2-1).
func settleFatal(ctx context.Context, pool *pgxpool.Pool, tenant string, jobID int64, payload PollJobPayload, class, msg string) error {
	until := time.Now().UTC().Add(FatalBackoff)
	if err := RecordBackoff(ctx, pool, tenant, payload.Owner, payload.Epoch, payload.ConnectionID, payload.FolderID, until, "fatal-"+class); err != nil {
		return err
	}
	detail, _ := json.Marshal(map[string]string{"job": fmt.Sprint(jobID), "class": class, "reason": msg})
	return store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		if err := orch.Fail(ctx, tx, jobID, true); err != nil {
			return err
		}
		_, _, err := orch.Record(ctx, tx, tenant, "poll", payload.ConnectionID+"/"+payload.FolderID,
			orch.DedupKey("poll-fatal", payload.ConnectionID, payload.FolderID, class), detail)
		return err
	})
}

// settleAssemblyErr parks the cursor for an hour and requeues: the
// scan's pages committed fine, so dropping the job would strand the
// watermark — retry assembles idempotently. Stable UNKNOWN, one row.
func settleAssemblyErr(ctx context.Context, pool *pgxpool.Pool, tenant string, jobID int64, payload PollJobPayload, cause error) error {
	until := time.Now().UTC().Add(FatalBackoff)
	if err := RecordBackoff(ctx, pool, tenant, payload.Owner, payload.Epoch, payload.ConnectionID, payload.FolderID, until, "assembly"); err != nil {
		return err
	}
	detail, _ := json.Marshal(map[string]string{"job": fmt.Sprint(jobID), "reason": cause.Error()})
	if err := store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		_, _, err := orch.Record(ctx, tx, tenant, "poll", payload.ConnectionID+"/"+payload.FolderID,
			orch.DedupKey("poll-assembly", payload.ConnectionID, payload.FolderID), detail)
		return err
	}); err != nil {
		return err
	}
	return requeue(ctx, pool, tenant, jobID)
}
