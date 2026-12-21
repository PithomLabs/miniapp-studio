package server

// Intent submission for the v2.2 framework surface (plan2
// V2P1-02). The agent submits title + narrative + business
// context; Studio sanitizes (spec mapping), freezes the
// Intent Contract (envelope), hashes it, and persists
// intent + IR + version + audit atomically. Submit requires
// a caller UUID idempotency key (redelivery converges on
// the existing row, never duplicates); concurrent submits
// serialize per project via an advisory transaction lock.
// A missing budget envelope refuses fail-closed (per-intent
// enforcement arrives in V2P1-07).

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/PithomLabs/miniapp-studio/envelope"
	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/spec"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp/audit"
	"github.com/jackc/pgx/v5"
)

func mintIntentID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("server: random: %w", err)
	}
	return hex.EncodeToString(raw[:]), nil
}

// SubmitIntent persists one intent version 1 row and its audit
// event in a single tenant-scoped transaction. Unknown projects
// and missing budget envelopes refuse; duplicate idempotency
// keys return the original row.
func (s *Server) SubmitIntent(ctx context.Context, tenant string, sub mcp.IntentSubmission) (mcp.IntentReceipt, error) {
	var out mcp.IntentReceipt
	if tenant == "" || sub.ProjectID == "" {
		return out, fmt.Errorf("server: intent submit requires tenant and project")
	}
	if sub.IdemKey == "" {
		return out, fmt.Errorf("server: intent submit requires an idempotency key")
	}
	if sub.Agent == "" || sub.AuthorityKind == "" || sub.AuthorityID == "" {
		return out, fmt.Errorf("server: intent submit requires audit attribution")
	}
	title := spec.SanitizeLine(sub.Title)
	narrative := spec.SanitizeText(sub.Narrative)
	id, err := mintIntentID()
	if err != nil {
		return out, err
	}
	canon, err := envelope.FreezeIntent(envelope.IntentContract{
		SchemaVersion:   envelope.PlanSchemaVersion,
		TenantID:        tenant,
		ProjectID:       sub.ProjectID,
		IntentID:        id,
		Version:         1,
		Title:           title,
		Narrative:       narrative,
		BusinessContext: sub.BusinessCtx,
	})
	if err != nil {
		return out, err
	}
	digest := envelope.HashIntent(canon)
	var biz []byte
	if sub.BusinessCtx != nil {
		biz, err = json.Marshal(sub.BusinessCtx)
		if err != nil {
			return out, fmt.Errorf("server: business context: %w", err)
		}
	} else {
		biz = []byte(`{}`)
	}
	svc := audit.New(s.pool, s.logger)
	var ev audit.Event
	err = store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM studio.orch_budgets WHERE tenant_id = $1)`, tenant).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("server: no budget envelope for tenant")
		}
		var projExists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM studio.projects WHERE id = $1 AND tenant_id = $2)`, sub.ProjectID, tenant).Scan(&projExists); err != nil {
			return err
		}
		if !projExists {
			return fmt.Errorf("server: unknown project")
		}
		// Defense-in-depth serialization per project (R7-F02). Convergence
		// correctness comes from the tenant-unique key constraint plus the
		// ownership/payload re-read below, not from this lock.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))`, "intent-submit", sub.ProjectID); err != nil {
			return err
		}
		var insertedID string
		err = tx.QueryRow(ctx, `INSERT INTO studio.intents
			(tenant_id, id, project_id, title, narrative, business_ctx, contract_rev, ir, digest, idempotency_key, state)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'submitted')
			ON CONFLICT (tenant_id, idempotency_key) DO NOTHING
			RETURNING id`,
			tenant, id, sub.ProjectID, title, narrative, string(biz),
			envelope.PlanSchemaVersion, string(canon), digest, sub.IdemKey).Scan(&insertedID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if errors.Is(err, pgx.ErrNoRows) {
			// Key redelivered: the key is tenant-unique, so it may belong
			// to ANOTHER project. Resolve ownership first and reject
			// explicitly: never return a foreign project's intent.
			// Then converge only on the same user payload (the minted
			// intent ID differs per submission, so the stored intent
			// digest is not the request identity).
			var r mcp.IntentReceipt
			var storedProject string
			var same bool
			if err := tx.QueryRow(ctx, `SELECT id, version, digest, state, project_id,
				(title = $3 AND narrative = $4 AND business_ctx = $5::jsonb AND contract_rev = $6)
				FROM studio.intents WHERE tenant_id = $1 AND idempotency_key = $2`,
				tenant, sub.IdemKey, title, narrative, string(biz), envelope.PlanSchemaVersion).
				Scan(&r.ID, &r.Version, &r.Digest, &r.State, &storedProject, &same); err != nil {
				return err
			}
			if storedProject != sub.ProjectID {
				return fmt.Errorf("server: idempotency key %q is already bound to a different project (conflict)", sub.IdemKey)
			}
			if !same {
				return fmt.Errorf("server: idempotency key %q reused with a different payload (conflict)", sub.IdemKey)
			}
			r.Duplicate = true
			out = r
		} else {
			out = mcp.IntentReceipt{ID: id, Version: 1, Digest: digest, State: "submitted"}
		}
		ev = audit.Event{
			TenantID: tenant, AgentID: sub.Agent,
			AuthorityKind: sub.AuthorityKind, AuthorityID: sub.AuthorityID,
			MiniappID: "studio", Version: "v2.2",
			Tool: "intent.submit", InvocationID: sub.IdemKey,
			Action: "invoke", Outcome: "submitted",
			Details: json.RawMessage(`{"intent_id":"` + out.ID + `","digest":"` + out.Digest + `"}`),
		}
		return svc.InsertTx(ctx, tx, ev)
	})
	if err != nil {
		return mcp.IntentReceipt{}, err
	}
	svc.Log(ev)
	return out, nil
}
