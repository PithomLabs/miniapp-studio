package approvals

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGStore is the durable Store over an application-database pool.
// All time reads use DATABASE time (now()): every process shares
// one clock domain, so expiry settles identically everywhere. The
// pool must already be migrated (MigrateUp, explicit host run).
type PGStore struct {
	pool *pgxpool.Pool
}

var _ Store = (*PGStore)(nil)

// NewPGStore opens the durable store over pool.
func NewPGStore(pool *pgxpool.Pool) (*PGStore, error) {
	if pool == nil {
		return nil, fmt.Errorf("approvals: pgstore pool required")
	}
	return &PGStore{pool: pool}, nil
}

// beginTenantTx begins a tx armed with the transaction-local
// tenant GUC (G2-06 forced RLS). Local equivalent of
// pgutil.InTenantTx (t1 cannot import the pinned root
// snapshot's pgutil — see durable/pgstore.go note).
func beginTenantTx(ctx context.Context, pool *pgxpool.Pool, tenant string) (pgx.Tx, error) {
	if tenant == "" {
		return nil, fmt.Errorf("approvals: tenant required for RLS tx (fail-closed)")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', $1, true)", tenant); err != nil {
		_ = tx.Rollback(ctx)
		return nil, fmt.Errorf("approvals: arm tenant tx: %w", err)
	}
	return tx, nil
}

// querier is the minimal surface shared by *pgxpool.Pool and pgx.Tx,
// so pool operations and tx-scoped compositions run identical SQL.
type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

const requestColumns = `id, tenant, subject_kind, subject_id, asked_by,
	reason, state, decided_by, note, created_at, expires_at, decided_at`

func scanRequest(row pgx.Row) (Request, error) {
	var r Request
	var state string
	var expiresAt, decidedAt *time.Time
	err := row.Scan(&r.ID, &r.Tenant, &r.SubjectKind, &r.SubjectID,
		&r.AskedBy, &r.Reason, &state, &r.DecidedBy, &r.Note,
		&r.CreatedAt, &expiresAt, &decidedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Request{}, ErrNotFound
		}
		return Request{}, err
	}
	r.State = State(state)
	if expiresAt != nil {
		r.ExpiresAt = *expiresAt
	}
	if decidedAt != nil {
		r.DecidedAt = *decidedAt
	}
	return r, nil
}

func validateNew(in NewRequest) error {
	if in.Tenant == "" || in.SubjectKind == "" || in.SubjectID == "" || in.AskedBy == "" {
		return errors.New("approvals: tenant, subject, and asker required")
	}
	if in.TTL < 0 {
		return errors.New("approvals: negative TTL")
	}
	return nil
}

func (s *PGStore) Submit(ctx context.Context, in NewRequest) (Request, error) {
	if err := ctx.Err(); err != nil {
		return Request{}, err
	}
	if err := validateNew(in); err != nil {
		return Request{}, err
	}
	id, err := newID()
	if err != nil {
		return Request{}, err
	}
	var expiresExpr string
	var args []any
	if in.TTL > 0 {
		expiresExpr = `now() + make_interval(secs => $7)`
		args = []any{id, in.Tenant, in.SubjectKind, in.SubjectID, in.AskedBy, in.Reason, in.TTL.Seconds()}
	} else {
		expiresExpr = `NULL`
		args = []any{id, in.Tenant, in.SubjectKind, in.SubjectID, in.AskedBy, in.Reason}
	}
	tx, err := beginTenantTx(ctx, s.pool, in.Tenant)
	if err != nil {
		return Request{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	row := tx.QueryRow(ctx, `
INSERT INTO approvals_requests (id, tenant, subject_kind, subject_id, asked_by, reason, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, `+expiresExpr+`)
RETURNING `+requestColumns, args...)
	r, err := scanRequest(row)
	if err != nil {
		return Request{}, fmt.Errorf("approvals: pg submit: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Request{}, err
	}
	return r, nil
}

// settle transitions a lapsed pending row to expired. Idempotent and
// monotonic: concurrent settlers converge on the same terminal state.
func settle(ctx context.Context, q querier, tenant, id string) error {
	_, err := q.Exec(ctx, `
UPDATE approvals_requests SET state = 'expired'
WHERE tenant = $1 AND id = $2 AND state = 'pending'
  AND expires_at IS NOT NULL AND expires_at <= now()`, tenant, id)
	return err
}

func getSettled(ctx context.Context, q querier, tenant, id string) (Request, error) {
	if err := settle(ctx, q, tenant, id); err != nil {
		return Request{}, fmt.Errorf("approvals: pg settle: %w", err)
	}
	r, err := scanRequest(q.QueryRow(ctx,
		`SELECT `+requestColumns+` FROM approvals_requests WHERE tenant = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Request{}, ErrNotFound
		}
		return Request{}, fmt.Errorf("approvals: pg get: %w", err)
	}
	return r, nil
}

func (s *PGStore) Get(ctx context.Context, tenant, id string) (Request, error) {
	if err := ctx.Err(); err != nil {
		return Request{}, err
	}
	tx, err := beginTenantTx(ctx, s.pool, tenant)
	if err != nil {
		return Request{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	return getSettled(ctx, tx, tenant, id)
}

// decideLocked transitions one pending row. Single statement: exactly
// one concurrent decider wins; losers observe the terminal state.
func decideLocked(ctx context.Context, q querier, tenant, id, by string, approved bool, note string) (Request, error) {
	if by == "" {
		return Request{}, errors.New("approvals: decider required")
	}
	state := StateDenied
	if approved {
		state = StateApproved
	}
	r, err := scanRequest(q.QueryRow(ctx, `
UPDATE approvals_requests
SET state = $3, decided_by = $4, note = $5, decided_at = now()
WHERE tenant = $1 AND id = $2 AND state = 'pending'
  AND (expires_at IS NULL OR expires_at > now())
RETURNING `+requestColumns, tenant, id, string(state), by, note))
	if err == nil {
		return r, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return Request{}, fmt.Errorf("approvals: pg decide: %w", err)
	}
	// Lost race or terminal: report the authoritative reason.
	cur, gerr := getSettled(ctx, q, tenant, id)
	if gerr != nil {
		return Request{}, gerr // ErrNotFound propagates
	}
	if cur.State == StateExpired {
		return Request{}, ErrExpired
	}
	return Request{}, ErrTerminal
}

func (s *PGStore) Decide(ctx context.Context, tenant, id, by string, approved bool, note string) (Request, error) {
	if err := ctx.Err(); err != nil {
		return Request{}, err
	}
	tx, err := beginTenantTx(ctx, s.pool, tenant)
	if err != nil {
		return Request{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	r, err := decideLocked(ctx, tx, tenant, id, by, approved, note)
	if err != nil {
		return Request{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Request{}, err
	}
	return r, nil
}

// DecideTx runs Decide inside an existing transaction (atomic
// composition, e.g. decision + durable signal in one commit).
// The caller owns begin/commit/rollback.
func DecideTx(ctx context.Context, tx pgx.Tx, tenant, id, by string, approved bool, note string) (Request, error) {
	if tx == nil {
		return Request{}, errors.New("approvals: tx required")
	}
	if err := ctx.Err(); err != nil {
		return Request{}, err
	}
	// G2-06: caller tx must already be tenant-armed for THIS
	// tenant (fail-closed on mismatch/unarmed).
	var armed string
	if err := tx.QueryRow(ctx, `SELECT current_setting('app.tenant_id', true)`).Scan(&armed); err != nil {
		return Request{}, fmt.Errorf("approvals: pg decide: tenant arm check: %w", err)
	}
	if armed != tenant {
		return Request{}, fmt.Errorf("approvals: pg decide: tx armed for %q, want %q (fail-closed)", armed, tenant)
	}
	return decideLocked(ctx, tx, tenant, id, by, approved, note)
}

func (s *PGStore) Cancel(ctx context.Context, tenant, id, by string) (Request, error) {
	if err := ctx.Err(); err != nil {
		return Request{}, err
	}
	if by == "" {
		return Request{}, errors.New("approvals: canceller required")
	}
	tx, err := beginTenantTx(ctx, s.pool, tenant)
	if err != nil {
		return Request{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	r, err := scanRequest(tx.QueryRow(ctx, `
UPDATE approvals_requests
SET state = 'canceled', decided_by = $3, decided_at = now()
WHERE tenant = $1 AND id = $2 AND state = 'pending'
  AND (expires_at IS NULL OR expires_at > now())
RETURNING `+requestColumns, tenant, id, by))
	if err == nil {
		if err := tx.Commit(ctx); err != nil {
			return Request{}, err
		}
		return r, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return Request{}, fmt.Errorf("approvals: pg cancel: %w", err)
	}
	cur, gerr := getSettled(ctx, tx, tenant, id)
	if gerr != nil {
		return Request{}, gerr
	}
	if cur.State == StateExpired {
		return Request{}, ErrExpired
	}
	return Request{}, ErrTerminal
}

// waitPollInterval paces PG Wait polling. No LISTEN/NOTIFY in
// v0.1.0: polling is restart-safe and correct; push is an
// optimization with delivery-loss failure modes of its own.
const waitPollInterval = 100 * time.Millisecond

// Wait polls until the request leaves pending or ctx ends. Terminal
// states return immediately (no polling past a decision).
func (s *PGStore) Wait(ctx context.Context, tenant, id string) (Request, error) {
	for {
		// G2-06: each poll is its own tenant-armed tx (reads
		// under RLS; settle writes commit per poll).
		tx, err := beginTenantTx(ctx, s.pool, tenant)
		if err != nil {
			return Request{}, err
		}
		r, err := getSettled(ctx, tx, tenant, id)
		_ = tx.Rollback(ctx)
		if err != nil {
			return Request{}, err
		}
		if r.State != StatePending {
			return r, nil
		}
		select {
		case <-ctx.Done():
			return Request{}, ctx.Err()
		case <-time.After(waitPollInterval):
		}
	}
}
