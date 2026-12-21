package server

// Project-scoped audit reads for the v2.2 framework surface
// (W1/NSP-01 backing audit_events). Framework tools write
// subject IDs into details (intent_id, plan_id, request_id,
// snapshot digest, run_id); this reader attributes rows to a
// project by joining those keys to the SOS subject tables.
// Rows unattributable to the project are EXCLUDED (never
// tenant-wide leakage), as are non-Studio miniapp rows
// (miniapp_id scope). Newest first, id-cursor pages.

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/secretspan"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/jackc/pgx/v5"
)

// AuditEvents returns one page of the project's authoritative
// events, newest first. Unknown projects refuse; bad cursors
// refuse; limits clamp to 1..100 (contract default 50).
func (s *Server) AuditEvents(ctx context.Context, tenant, projectID string, limit int, cursor string) (mcp.AuditEvents, error) {
	var out mcp.AuditEvents
	if tenant == "" || projectID == "" {
		return out, fmt.Errorf("server: audit events requires tenant and project")
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	var beforeID int64
	if cursor != "" {
		id, err := strconv.ParseInt(cursor, 10, 64)
		if err != nil || id <= 0 {
			return out, &mcp.ServiceError{Code: mcp.ErrInvalid, Msg: "bad cursor"}
		}
		beforeID = id
	}
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM studio.projects WHERE id = $1 AND tenant_id = $2)`,
			projectID, tenant).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return &mcp.ServiceError{Code: mcp.ErrInvalid, Msg: "unknown project"}
		}
		rows, err := tx.Query(ctx, `SELECT e.id, e.at, e.tool, e.action, e.outcome,
			COALESCE(e.details::text, '{}')
			FROM app.audit_events e
			WHERE e.tenant_id = $1 AND e.miniapp_id = 'studio'
			AND ($2 = 0 OR e.id < $2)
			AND (
			  e.details->>'intent_id' IN (SELECT id FROM studio.intents WHERE tenant_id = $1 AND project_id = $3)
			  OR e.details->>'plan_id' IN (SELECT p.id FROM studio.plans p
			    JOIN studio.intents i ON i.tenant_id = p.tenant_id AND i.id = p.intent_id
			    WHERE p.tenant_id = $1 AND i.project_id = $3)
			  OR e.details->>'request_id' IN (SELECT id FROM studio.approval_requests WHERE tenant_id = $1 AND project_id = $3)
			  OR e.details->>'snapshot' IN (SELECT digest FROM studio.source_snapshots WHERE tenant_id = $1 AND project_id = $3)
			  OR e.details->>'run_id' IN (SELECT id FROM studio.validation_runs WHERE tenant_id = $1 AND project_id = $3)
			)
			ORDER BY e.id DESC LIMIT $4`,
			tenant, beforeID, projectID, limit+1)
		if err != nil {
			return err
		}
		defer rows.Close()
		type row struct {
			id              int64
			at              time.Time
			tool, action    string
			outcome, detail string
		}
		var got []row
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.id, &r.at, &r.tool, &r.action, &r.outcome, &r.detail); err != nil {
				return err
			}
			got = append(got, r)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		out.Events = []mcp.AuditEvent{}
		for i, r := range got {
			if i == limit {
				break
			}
			out.Events = append(out.Events, mcp.AuditEvent{
				Seq: r.id, At: r.at.UTC().Format(time.RFC3339),
				Tool: r.tool, Action: r.action, Outcome: r.outcome,
				// Details are agent-facing text: credential-shaped spans are
				// redacted at this boundary (defense in depth; never a raw
				// stored value).
				Detail: secretspan.RedactSpans(r.detail),
			})
		}
		if len(got) > limit {
			out.NextCursor = strconv.FormatInt(got[limit-1].id, 10)
		}
		return nil
	})
	if err != nil {
		return mcp.AuditEvents{}, err
	}
	return out, nil
}
