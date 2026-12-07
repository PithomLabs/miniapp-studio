package server

// Approval request/status/completion for the v2.2 framework
// surface (plan2 V2P1-04, §9). Agents may REQUEST approval
// and QUERY status; only a completed human ceremony (O1:
// WebAuthn assertion verified, or the documented companion
// fallback) can record a decision — via an unforgeable
// presence proof, never via MCP or agent assertion.
//
// Digest binding: the request pins the Studio-derived
// subject digest; every status read and every completion
// re-validates currency against live facts (lazy
// invalidation — no background worker, no stale decision
// can be consumed because no read trusts the stored row
// alone). Material change → the request expires and the
// agent must re-request.
// Subject scope in V2P1-04: intent + plan digests resolve
// from SOS rows. capability/deploy subjects refuse as
// unresolvable (fail closed; they arrive with the flows
// that define their digests).

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp/audit"
	"github.com/jackc/pgx/v5"
)

// ApprovalTTL bounds request lifetime (DB time at insert).
const ApprovalTTL = 15 * time.Minute

// RequestApproval opens (or returns the existing open)
// approval request for one subject digest. The caller
// nominates a digest; Studio resolves it against stored
// facts and refuses unknown digests — callers cannot pin
// requests to facts Studio never froze.
func (s *Server) RequestApproval(ctx context.Context, tenant string, sub mcp.ApprovalSubmission) (mcp.ApprovalReceipt, error) {
	var out mcp.ApprovalReceipt
	if tenant == "" || sub.ProjectID == "" {
		return out, fmt.Errorf("server: approval request requires tenant and project")
	}
	if sub.IdemKey == "" {
		return out, fmt.Errorf("server: approval request requires an idempotency key")
	}
	if sub.Agent == "" || sub.AuthorityKind == "" || sub.AuthorityID == "" {
		return out, fmt.Errorf("server: approval request requires audit attribution")
	}
	switch sub.SubjectType {
	case "intent", "plan", "capability", "deploy":
	default:
		return out, fmt.Errorf("server: unknown subject type %q", sub.SubjectType)
	}
	svc := audit.New(s.pool, s.logger)
	var ev audit.Event
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		subjectID, err := resolveSubjectID(ctx, tx, tenant, sub.SubjectType, sub.SubjectDigest)
		if err != nil {
			return err
		}
		live := sub.SubjectDigest
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))`,
			"approval-subject:"+sub.SubjectType, subjectID); err != nil {
			return err
		}
		// Redelivery converges on the original row first —
		// but only for the same subject (keys are
		// single-subject; cross-subject reuse refuses).
		var dup mcp.ApprovalReceipt
		var dupSub, dupType string
		var dupExp time.Time
		err = tx.QueryRow(ctx, `SELECT id, state, expires_at, subject_id, subject_type
			FROM studio.approval_requests
			WHERE tenant_id = $1 AND idempotency_key = $2`, tenant, sub.IdemKey).Scan(
			&dup.ID, &dup.State, &dupExp, &dupSub, &dupType)
		if err == nil {
			dup.ExpiresAt = dupExp.UTC().Format(time.RFC3339)
			if dupSub != subjectID || dupType != sub.SubjectType {
				return fmt.Errorf("server: idempotency key already used for another subject")
			}
			dup.Duplicate = true
			dup.URL = s.ceremonyURL(tenant, dup.ID)
			out = dup
			ev = approvalAuditEvent(tenant, sub, out, "requested-duplicate")
			return svc.InsertTx(ctx, tx, ev)
		}
		// One open request per (subject, type): re-request
		// returns the existing pending row — unless it pins
		// a stale digest, in which case it expires here and
		// a fresh request opens below.
		var open mcp.ApprovalReceipt
		var openDigest string
		var openExp time.Time
		err = tx.QueryRow(ctx, `SELECT id, state, expires_at, subject_digest FROM studio.approval_requests
			WHERE tenant_id = $1 AND subject_type = $2 AND subject_id = $3 AND state = 'pending'`,
			tenant, sub.SubjectType, subjectID).Scan(&open.ID, &open.State, &openExp, &openDigest)
		if err == nil {
			open.ExpiresAt = openExp.UTC().Format(time.RFC3339)
		}
		if err == nil && openDigest == live {
			open.Duplicate = true
			open.URL = s.ceremonyURL(tenant, open.ID)
			out = open
			ev = approvalAuditEvent(tenant, sub, out, "requested-existing")
			return svc.InsertTx(ctx, tx, ev)
		}
		if err == nil {
			if _, err := tx.Exec(ctx, `UPDATE studio.approval_requests
				SET state = 'expired', approver = 'system:digest-changed', decided_at = now(), updated_at = now()
				WHERE tenant_id = $1 AND id = $2`, tenant, open.ID); err != nil {
				return err
			}
		}
		scopes := sub.Scopes
		if scopes == nil {
			scopes = []string{}
		}
		var rawID [16]byte
		if _, err := rand.Read(rawID[:]); err != nil {
			return fmt.Errorf("server: random: %w", err)
		}
		// Dashed UUID v4: the id doubles as the audit
		// invocation_id, which casts to uuid.
		rawID[6] = (rawID[6] & 0x0f) | 0x40
		rawID[8] = (rawID[8] & 0x3f) | 0x80
		h := hex.EncodeToString(rawID[:])
		id := h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
		var expires time.Time
		err = tx.QueryRow(ctx, `INSERT INTO studio.approval_requests
			(tenant_id, id, project_id, subject_type, subject_id, subject_digest, scopes, state, expires_at, idempotency_key)
			VALUES ($1, $2, $3, $4, $5, $6, $7, 'pending', now() + $8::interval, $9)
			ON CONFLICT (tenant_id, idempotency_key) DO NOTHING
			RETURNING expires_at`,
			tenant, id, sub.ProjectID, sub.SubjectType, subjectID, live, scopes,
			fmt.Sprintf("%d seconds", int64(ApprovalTTL/time.Second)), sub.IdemKey).Scan(&expires)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if errors.Is(err, pgx.ErrNoRows) {
			// Lost a key race: converge only if the winning
			// row is this same subject; cross-subject key
			// reuse refuses (keys are single-subject).
			var rowID, rowSub, rowType, rowState string
			if err := tx.QueryRow(ctx, `SELECT id, subject_id, subject_type, state
				FROM studio.approval_requests WHERE tenant_id = $1 AND idempotency_key = $2`,
				tenant, sub.IdemKey).Scan(&rowID, &rowSub, &rowType, &rowState); err != nil {
				return err
			}
			if rowSub != subjectID || rowType != sub.SubjectType {
				return fmt.Errorf("server: idempotency key already used for another subject")
			}
			out = mcp.ApprovalReceipt{ID: rowID, State: rowState, URL: s.ceremonyURL(tenant, rowID), Duplicate: true}
			ev = approvalAuditEvent(tenant, sub, out, "requested-duplicate")
			return svc.InsertTx(ctx, tx, ev)
		}
		out = mcp.ApprovalReceipt{ID: id, State: "pending", ExpiresAt: expires.UTC().Format(time.RFC3339), URL: s.ceremonyURL(tenant, id), Scopes: scopes}
		ev = approvalAuditEvent(tenant, sub, out, "requested")
		return svc.InsertTx(ctx, tx, ev)
	})
	if err != nil {
		return mcp.ApprovalReceipt{}, err
	}
	svc.Log(ev)
	return out, nil
}

// resolveSubjectDigest returns the live Studio-derived digest
// for a subject id. Capability/deploy subjects have no digest
// source yet and refuse (fail closed, documented).
func resolveSubjectDigest(ctx context.Context, tx pgx.Tx, tenant, subjectType, subjectID string) (string, error) {
	var digest string
	var err error
	switch subjectType {
	case "intent":
		err = tx.QueryRow(ctx, `SELECT digest FROM studio.intents WHERE tenant_id = $1 AND id = $2`,
			tenant, subjectID).Scan(&digest)
	case "plan":
		err = tx.QueryRow(ctx, `SELECT plan_digest FROM studio.plans WHERE tenant_id = $1 AND id = $2`,
			tenant, subjectID).Scan(&digest)
	default:
		return "", fmt.Errorf("server: subject type %q not resolvable yet", subjectType)
	}
	if err != nil {
		return "", fmt.Errorf("server: unknown approval subject")
	}
	if digest == "" {
		return "", fmt.Errorf("server: subject has no digest")
	}
	return digest, nil
}

// resolveSubjectID maps a nominated digest back to the row
// Studio froze. Unknown digests refuse: requests pin to
// Studio-known facts only (substitution defense).
func resolveSubjectID(ctx context.Context, tx pgx.Tx, tenant, subjectType, digest string) (string, error) {
	var id string
	var err error
	switch subjectType {
	case "intent":
		err = tx.QueryRow(ctx, `SELECT id FROM studio.intents WHERE tenant_id = $1 AND digest = $2`,
			tenant, digest).Scan(&id)
	case "plan":
		err = tx.QueryRow(ctx, `SELECT id FROM studio.plans WHERE tenant_id = $1 AND plan_digest = $2`,
			tenant, digest).Scan(&id)
	default:
		return "", fmt.Errorf("server: subject type %q not resolvable yet", subjectType)
	}
	if err != nil {
		return "", fmt.Errorf("server: subject digest matches no stored facts")
	}
	return id, nil
}

// ApprovalStatus reports one request, re-validating digest
// currency and expiry on every read (lazy invalidation).
// Agents can read status; nothing here lets them set it.
func (s *Server) ApprovalStatus(ctx context.Context, tenant, requestID string) (mcp.ApprovalStatus, error) {
	var out mcp.ApprovalStatus
	if tenant == "" || requestID == "" {
		return out, fmt.Errorf("server: approval status requires tenant and request")
	}
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		var subjectType, subjectID, stored, state, approver string
		var expires time.Time
		if err := tx.QueryRow(ctx, `SELECT subject_type, subject_id, subject_digest, state, approver, expires_at
			FROM studio.approval_requests WHERE tenant_id = $1 AND id = $2`,
			tenant, requestID).Scan(&subjectType, &subjectID, &stored, &state, &approver, &expires); err != nil {
			return fmt.Errorf("server: unknown approval request")
		}
		if state == "pending" {
			var expiredNow bool
			if err := tx.QueryRow(ctx, `SELECT now() > $1`, expires).Scan(&expiredNow); err != nil {
				return err
			}
			live, rerr := resolveSubjectDigest(ctx, tx, tenant, subjectType, subjectID)
			if expiredNow || rerr != nil || live != stored {
				state = "expired"
				why := "system:expired"
				if !expiredNow {
					why = "system:digest-changed"
				}
				if _, err := tx.Exec(ctx, `UPDATE studio.approval_requests
					SET state = 'expired', approver = $3, decided_at = now(), updated_at = now()
					WHERE tenant_id = $1 AND id = $2`, tenant, requestID, why); err != nil {
					return err
				}
				approver = why
			}
		}
		out = mcp.ApprovalStatus{ID: requestID, State: state, Approver: approver, Digest: stored}
		return nil
	})
	if err != nil {
		return mcp.ApprovalStatus{}, err
	}
	return out, nil
}

// CompleteApproval records a human decision. The proof must
// verify against the live binding AND the stored row must
// still be pending with a current digest — checked
// atomically, so no stale or forged completion can land.
// Only ceremony handlers call this; no MCP path reaches it.
func (s *Server) CompleteApproval(ctx context.Context, tenant, requestID, decision string, b approve.V2Binding, proof, approver string) error {
	if tenant == "" || requestID == "" {
		return fmt.Errorf("server: complete requires tenant and request")
	}
	if decision != "approved" && decision != "denied" {
		return fmt.Errorf("server: decision must be approved or denied")
	}
	if approver == "" {
		return fmt.Errorf("server: approver required")
	}
	if err := approve.VerifyProof(proof, requestID, b, time.Now().UTC()); err != nil {
		return err
	}
	svc := audit.New(s.pool, s.logger)
	var ev audit.Event
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		var subjectType, subjectID, stored, state string
		if err := tx.QueryRow(ctx, `SELECT subject_type, subject_id, subject_digest, state
			FROM studio.approval_requests WHERE tenant_id = $1 AND id = $2 FOR UPDATE`,
			tenant, requestID).Scan(&subjectType, &subjectID, &stored, &state); err != nil {
			return fmt.Errorf("server: unknown approval request")
		}
		if state != "pending" {
			return fmt.Errorf("server: request already decided")
		}
		live, err := resolveSubjectDigest(ctx, tx, tenant, subjectType, subjectID)
		if err != nil || live != stored || live != b.SubjectDigest {
			return fmt.Errorf("server: subject changed; re-approval required")
		}
		if b.SubjectType != subjectType || b.SubjectID != subjectID {
			return fmt.Errorf("server: binding subject mismatch")
		}
		if _, err := tx.Exec(ctx, `UPDATE studio.approval_requests
			SET state = $3, approver = $4, decided_at = now(), updated_at = now()
			WHERE tenant_id = $1 AND id = $2`, tenant, requestID, decision, approver); err != nil {
			return err
		}
		// An approval decision advances the subject row in the
		// same transaction (no approved request with a stale
		// subject, ever). Denials leave the subject for
		// rework + re-request.
		if decision == "approved" {
			var err error
			switch subjectType {
			case "intent":
				_, err = tx.Exec(ctx, `UPDATE studio.intents SET state = 'approved', updated_at = now()
					WHERE tenant_id = $1 AND id = $2`, tenant, subjectID)
			case "plan":
				_, err = tx.Exec(ctx, `UPDATE studio.plans SET state = 'approved', updated_at = now()
					WHERE tenant_id = $1 AND id = $2`, tenant, subjectID)
			}
			if err != nil {
				return err
			}
		}
		ev = audit.Event{
			TenantID: tenant, AgentID: "studio-ceremony",
			AuthorityKind: "owner-control", AuthorityID: approver,
			MiniappID: "studio", Version: "v2.2",
			Tool: "approval.complete", InvocationID: requestID,
			Action: "invoke", Outcome: decision,
			Details: []byte(`{"request_id":"` + requestID + `","digest":"` + live + `"}`),
		}
		return svc.InsertTx(ctx, tx, ev)
	})
	if err != nil {
		return err
	}
	svc.Log(ev)
	return nil
}

func (s *Server) ceremonyURL(tenant, requestID string) string {
	path := "/v1/approvals/" + tenant + "/" + requestID
	if s == nil || s.ceremonyBase == "" {
		return path
	}
	return s.ceremonyBase + path
}

func approvalAuditEvent(tenant string, sub mcp.ApprovalSubmission, out mcp.ApprovalReceipt, outcome string) audit.Event {
	return audit.Event{
		TenantID: tenant, AgentID: sub.Agent,
		AuthorityKind: sub.AuthorityKind, AuthorityID: sub.AuthorityID,
		MiniappID: "studio", Version: "v2.2",
		Tool: "approval.request", InvocationID: sub.IdemKey,
		Action: "invoke", Outcome: outcome,
		Details: []byte(`{"request_id":"` + out.ID + `"}`),
	}
}
