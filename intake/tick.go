package intake

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

// PollKind is the outbox job kind for claimed Box poll cycles.
const PollKind = "box-poll"

// CursorLeaseKind is the orch_leases entity kind owning cursors.
const CursorLeaseKind = "cursor"

// scopeID joins lease/journal entity parts unambiguously (P3-1): each
// part is segment-escaped, so ("a/b","c") and ("a","b/c") never
// alias. NUL-joins are illegal here (Postgres TEXT rejects NUL);
// escaping keeps IDs readable for simple inputs and reversible.
func scopeID(parts ...string) string {
	escaped := make([]string, len(parts))
	for i, p := range parts {
		escaped[i] = url.PathEscape(p)
	}
	return strings.Join(escaped, "/")
}

// DueCursor is one claimed poll cycle: the cursor, its lease epoch,
// and the enqueued outbox job. Bridge dispatch happens separately by
// claiming PollKind jobs from the outbox — the tick only enqueues.
type DueCursor struct {
	ConnectionID string
	FolderID     string
	DueAt        time.Time
	JobID        int64
	Epoch        int64
}

// Ticker is the Studio-owned recurring scheduler (v2 §5, R12). Each
// pass atomically claims due cursors and enqueues one poll job per
// cursor. The Bridge Sprite never schedules.
type Ticker struct {
	Pool            *pgxpool.Pool
	Tenant          string
	Owner           string
	Batch           int
	LeaseTTLSeconds int64
	Interval        time.Duration
}

// pollJobKey uniquely identifies one poll cycle: connection + folder
// + the pre-advance due second, hashed (P3-1: raw joins collide on
// separator-bearing IDs, and NUL is illegal in TEXT — the DedupKey
// precedent). next_poll_at advances on every claim, so a key can
// never legitimately repeat — a repeat is an invariant violation,
// failed closed. Human-readable IDs stay in the job payload.
func pollJobKey(conn, folder string, dueUnix int64) string {
	return "poll-" + orch.DedupKey(conn, folder, strconv.FormatInt(dueUnix, 10))
}

// pollPayload is the outbox job body: folder identity plus the
// delegated cursor lease (owner, epoch) authorizing the worker's
// commits. File lists, bytes, and tokens never ride in job rows.
func pollPayload(conn, folder, owner string, epoch int64) []byte {
	raw, _ := json.Marshal(PollJobPayload{
		ConnectionID: conn, FolderID: folder, Owner: owner, Epoch: epoch,
	})
	return raw
}

func (t *Ticker) validate() error {
	if t == nil || t.Pool == nil {
		return fmt.Errorf("intake: tick requires a pool")
	}
	if !orch.ValidTenantID(t.Tenant) {
		return fmt.Errorf("intake: invalid tenant")
	}
	if t.Owner == "" {
		return fmt.Errorf("intake: tick requires an owner")
	}
	if t.Batch <= 0 {
		return fmt.Errorf("intake: batch must be positive")
	}
	if t.LeaseTTLSeconds <= 0 {
		return fmt.Errorf("intake: lease TTL must be positive")
	}
	return nil
}

// Once runs one scheduling pass: claim every due cursor (SKIP LOCKED
// across instances), take each cursor lease (busy-guard: live leases
// held elsewhere are skipped, not stolen), enqueue exactly one poll
// job, and advance next_poll_at — all in ONE transaction per pass, so
// a crash loses at most one tick and can neither orphan a job nor
// strand a cursor.
func (t *Ticker) Once(ctx context.Context) ([]DueCursor, error) {
	if err := t.validate(); err != nil {
		return nil, err
	}
	var out []DueCursor
	err := store.InTenantTx(ctx, t.Pool, t.Tenant, func(tx pgx.Tx) error {
		if err := applyStmtTimeout(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
SELECT connection_id, folder_id, next_poll_at, interval_seconds
FROM studio.poll_cursors
WHERE tenant_id = $1
  AND next_poll_at <= now()
  AND (backoff_until IS NULL OR backoff_until <= now())
ORDER BY next_poll_at ASC
LIMIT $2
FOR UPDATE SKIP LOCKED`,
			t.Tenant, t.Batch)
		if err != nil {
			return err
		}
		defer rows.Close()
		type due struct {
			conn, folder string
			at           time.Time
			interval     int64
		}
		var dues []due
		for rows.Next() {
			var d due
			if err := rows.Scan(&d.conn, &d.folder, &d.at, &d.interval); err != nil {
				return err
			}
			dues = append(dues, d)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for _, d := range dues {
			lease, err := orch.Acquire(ctx, tx, t.Tenant, CursorLeaseKind, scopeID(d.conn, d.folder), t.Owner, t.LeaseTTLSeconds)
			if errors.Is(err, orch.ErrHeld) {
				continue // busy-guard: a live poll owns this cursor.
			}
			if err != nil {
				return err
			}
			key := pollJobKey(d.conn, d.folder, d.at.Unix())
			jobID, inserted, err := orch.Enqueue(ctx, tx, t.Tenant, key, PollKind, pollPayload(d.conn, d.folder, lease.Owner, lease.Epoch))
			if err != nil {
				return err
			}
			if !inserted {
				return fmt.Errorf("intake: poll job %q already queued (invariant violated)", key)
			}
			if _, err := tx.Exec(ctx, `
UPDATE studio.poll_cursors
SET next_poll_at = now() + make_interval(secs => $1),
    attempts = attempts + 1, updated_at = now()
WHERE tenant_id = $2 AND connection_id = $3 AND folder_id = $4`,
				float64(d.interval), t.Tenant, d.conn, d.folder); err != nil {
				return err
			}
			out = append(out, DueCursor{
				ConnectionID: d.conn, FolderID: d.folder,
				DueAt: d.at, JobID: jobID, Epoch: lease.Epoch,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Loop runs Once on every Interval until ctx ends, reporting each
// failed pass to report (which must be non-nil). Tests drive Once
// directly for determinism.
func (t *Ticker) Loop(ctx context.Context, report func(error)) {
	if report == nil {
		return
	}
	if err := t.validate(); err != nil {
		report(err)
		return
	}
	if t.Interval <= 0 {
		report(fmt.Errorf("intake: loop requires a positive interval"))
		return
	}
	ticker := time.NewTicker(t.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := t.Once(ctx); err != nil {
				report(err)
			}
		}
	}
}
