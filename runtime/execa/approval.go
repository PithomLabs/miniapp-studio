package execa

// Class A approval (PH2-06).
//
// Execb Flow approvals remain the authority for Class D. This file adds an
// OPTIONAL policy for Class A Commands that reuses the same invariants
// (principal/subject/revision/digest binding, one-time consumption, apply-time
// grant recheck) against a durable record -- it is not a second approval
// engine. A Miniapp that cannot satisfy these invariants in its command
// transaction must model the operation as a Class D Flow instead.

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// ApprovalRequest is the exact consequential operation an approval must
// authorize. The executor builds it; handler input never sets these fields.
type ApprovalRequest struct {
	Tenant           string
	Principal        string
	Operation        string
	LogicalKey       string
	InputFingerprint string
	Permission       string
	ApprovalRef      string
	Revision         uint64
}

// Subject is the operation identity an approval record must name.
func (r ApprovalRequest) Subject() string { return r.Operation + ":" + r.LogicalKey }

// ApprovalPolicy validates AND consumes a durable approval inside the
// command transaction. A non-nil error aborts the transaction: no approval
// consumption, no business write. Implementations MUST bind principal,
// subject, revision, payload digest and permission; if that cannot be done
// safely, the operation belongs in a Class D Flow.
type ApprovalPolicy interface {
	Authorize(ctx context.Context, tx pgx.Tx, req ApprovalRequest) error
}

// ReferenceApprovalPolicy validates the reference
// miniapp_approval_records table (migration 000007). It is a userland
// pattern, not a framework authority: a Miniapp may substitute any table
// with the same invariants.
type ReferenceApprovalPolicy struct{}

var _ ApprovalPolicy = ReferenceApprovalPolicy{}

// Authorize locks the approval row FOR SHARE, verifies every binding against
// executor-built values, then consumes it exactly once -- all inside the
// caller's command transaction.
func (ReferenceApprovalPolicy) Authorize(ctx context.Context, tx pgx.Tx, req ApprovalRequest) error {
	if tx == nil {
		return fmt.Errorf("approval needs the command transaction")
	}
	if req.ApprovalRef == "" {
		return fmt.Errorf("approval reference required")
	}
	var principal, subject, digest, permission string
	var revision uint64
	var consumedAt *time.Time
	var expiresAt time.Time
	err := tx.QueryRow(ctx, `SELECT principal, subject_id, revision, digest, permission, consumed_at, expires_at
FROM miniapp_approval_records
WHERE tenant_id = $1 AND approval_id = $2
FOR SHARE`, req.Tenant, req.ApprovalRef).
		Scan(&principal, &subject, &revision, &digest, &permission, &consumedAt, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("approval %q not found", req.ApprovalRef)
	}
	if err != nil {
		return err
	}
	now, err := txTime(ctx, tx)
	if err != nil {
		return err
	}
	switch {
	case consumedAt != nil:
		return fmt.Errorf("approval already consumed")
	case !expiresAt.After(now):
		return fmt.Errorf("approval expired")
	case principal != req.Principal:
		return fmt.Errorf("approval is bound to another principal")
	case subject != req.Subject():
		return fmt.Errorf("approval is bound to another subject")
	case digest != req.InputFingerprint:
		return fmt.Errorf("approval is bound to another payload")
	case permission != req.Permission:
		return fmt.Errorf("approval is bound to another permission")
	case revision != req.Revision:
		return fmt.Errorf("approval is bound to revision %d, want %d", revision, req.Revision)
	}
	tag, err := tx.Exec(ctx, `UPDATE miniapp_approval_records SET consumed_at = now()
WHERE tenant_id = $1 AND approval_id = $2 AND consumed_at IS NULL`, req.Tenant, req.ApprovalRef)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("approval already consumed")
	}
	return nil
}
