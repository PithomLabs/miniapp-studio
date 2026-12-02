package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/spec"
)

// V4 snapshot generation: MiniappSpec v4 snapshots generated
// exclusively from authoritative conversation records. Nothing is
// invented: IDs, timestamps, and bodies are copied verbatim, order
// comes from the conversation stream sequence, and anything that
// cannot be sourced honestly fails closed naming the record.
//
// Actor identity gap (owner decision D6): agent actor IDs resolve
// via stream→builds agent_kind; human actor IDs have no source
// record anywhere in the tree, so generation refuses human messages
// until the owner rules on sourcing. This is deliberate: inventing
// actor identity would violate the v4 provenance contract.

// V4SourceMessage is one conversation row as the generator consumes
// it. Seq is the conversation_stream sequence, or -1 when the row
// predates stream coverage. ActorID must already be resolved;
// empty fails generation for that record (never defaulted).
type V4SourceMessage struct {
	ID             string
	ConversationID string
	Role           string
	Body           string
	CreatedAt      time.Time
	Seq            int64
	ActorID        string
}

// V4GenReport records what generation did, without message content.
type V4GenReport struct {
	GeneratedAt   string   `json:"generatedAt"`
	Conversations []string `json:"conversations"`
	Total         int      `json:"total"`
	Included      int      `json:"included"`
	SkippedSystem int      `json:"skippedSystem"`
	RedactedIDs   []string `json:"redacted"`
	ReviewIDs     []string `json:"review"`
}

// BuildV4Snapshot builds a v4 document from source rows: stable
// (conversation, sequence) order, role mapping (user→human,
// assistant→agent; system rows skipped and counted), verbatim
// copies, secret-span redaction with review flags, and a
// marshal+parse round-trip self-check. Unknown roles, empty actor
// IDs, and self-check failures are errors naming the record.
func BuildV4Snapshot(msgs []V4SourceMessage) (spec.V4Doc, V4GenReport, error) {
	ordered := append([]V4SourceMessage(nil), msgs...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].ConversationID != ordered[j].ConversationID {
			return ordered[i].ConversationID < ordered[j].ConversationID
		}
		return seqKey(ordered[i].Seq) < seqKey(ordered[j].Seq)
	})
	rep := V4GenReport{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Total:       len(msgs),
	}
	seenConv := map[string]bool{}
	var out []spec.V4Message
	for _, m := range ordered {
		if m.Role == "system" {
			rep.SkippedSystem++
			continue
		}
		var speaker string
		switch m.Role {
		case "user":
			speaker = spec.SpeakerHuman
		case "assistant":
			speaker = spec.SpeakerAgent
		default:
			return spec.V4Doc{}, rep, fmt.Errorf("v4: message %s: unknown role %q", m.ID, m.Role)
		}
		if m.ActorID == "" {
			return spec.V4Doc{}, rep, fmt.Errorf("v4: message %s: no recorded actor identity", m.ID)
		}
		body := RedactSecretSpans(m.Body)
		if body != m.Body {
			rep.RedactedIDs = append(rep.RedactedIDs, m.ID)
			rep.ReviewIDs = append(rep.ReviewIDs, m.ID)
		}
		out = append(out, spec.V4Message{
			MessageID: m.ID, ConversationID: m.ConversationID,
			Speaker: speaker, ActorID: m.ActorID,
			CreatedAt: m.CreatedAt.UTC().Format(time.RFC3339), Content: body,
		})
		if !seenConv[m.ConversationID] {
			seenConv[m.ConversationID] = true
			rep.Conversations = append(rep.Conversations, m.ConversationID)
		}
	}
	rep.Included = len(out)
	doc := spec.V4Doc{SchemaVersion: spec.SchemaV4, Messages: out}
	raw, err := spec.MarshalV4(doc)
	if err != nil {
		return spec.V4Doc{}, rep, fmt.Errorf("v4: marshal: %w", err)
	}
	if _, errs := spec.ParseV4(raw); len(errs) > 0 {
		return spec.V4Doc{}, rep, fmt.Errorf("v4: self-check: %v", errs)
	}
	return doc, rep, nil
}

// seqKey orders unsequenced legacy rows last, deterministically.
func seqKey(seq int64) int64 {
	if seq < 0 {
		return math.MaxInt64
	}
	return seq
}

// LoadV4SourceMessages loads conversation rows for snapshot
// generation: one query, tenant predicate, stream sequence for
// ordering, agent actor via stream→builds. Human actor IDs are
// unresolvable (no source record exists) and come back empty so
// the builder fails closed on them (see D6).
func LoadV4SourceMessages(ctx context.Context, tx pgx.Tx, tenant string, convIDs []string) ([]V4SourceMessage, error) {
	rows, err := tx.Query(ctx,
		`SELECT m.id, m.conversation_id, m.role, m.body, m.created_at,
		        COALESCE(s.seq, -1),
		        CASE WHEN m.role = 'assistant' THEN COALESCE(b.agent_kind, '') ELSE '' END
		   FROM studio.messages m
		   LEFT JOIN studio.conversation_stream s
		     ON s.tenant_id = m.tenant_id AND s.conversation_id = m.conversation_id
		    AND s.ref_id = m.id AND s.kind = 'message'
		   LEFT JOIN studio.builds b
		     ON b.tenant_id = m.tenant_id AND b.id = s.build_id
		  WHERE m.tenant_id = $1 AND m.conversation_id = ANY($2)
		  ORDER BY m.conversation_id ASC, s.seq ASC NULLS LAST, m.created_at ASC, m.id ASC`,
		tenant, convIDs)
	if err != nil {
		return nil, dbErr(err, "")
	}
	defer rows.Close()
	var out []V4SourceMessage
	for rows.Next() {
		var m V4SourceMessage
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Body, &m.CreatedAt, &m.Seq, &m.ActorID); err != nil {
			rows.Close()
			return nil, dbErr(err, "")
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, dbErr(err, "")
	}
	return out, nil
}

// WriteV4MigrationReport persists one generation report as 0600
// JSON, refusing to overwrite (snapshots append, never replace).
func WriteV4MigrationReport(path string, rep V4GenReport) error {
	raw, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("v4 report: %w", err)
	}
	defer f.Close()
	if _, err := f.Write(append(raw, '\n')); err != nil {
		return fmt.Errorf("v4 report: %w", err)
	}
	return nil
}
