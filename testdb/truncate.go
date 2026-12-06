package testdb

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ConversationTables is the canonical TRUNCATE set for the
// conversation subgraph. PostgreSQL refuses to TRUNCATE a table
// referenced by a foreign key from outside the statement, so this
// list must be FK-closed: every table with a REFERENCES edge into
// the set must itself be in the set (lesson of migration 000046,
// which added prompt_bundle_blobs → artifact_blobs and broke the
// server suite's hand-maintained copy). All suites share this
// list; TestTruncateSetClosed guards it against migrations.
var ConversationTables = []string{
	"studio.conversations",
	"studio.messages",
	"studio.builds",
	"studio.turns",
	"studio.questions",
	"studio.commands",
	"studio.events",
	"studio.conversation_stream",
	"studio.artifacts",
	"studio.approvals",
	"studio.artifact_blobs",
	"studio.artifact_verifications",
	"studio.artifact_test_runs",
	"studio.checkpoints",
	"studio.prompt_bundles",
	"studio.prompt_bundle_blobs",
}

// Execer is the query surface of *pgxpool.Pool (and pgx.Tx).
type Execer interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// TruncateConversationTables empties the conversation subgraph in
// one FK-closed statement. Every suite's test setup must call
// this instead of maintaining its own TRUNCATE string.
//
// Closure is verified against the LIVE catalogs before truncating
// (review §D hierarchy): any table holding an FK into the set from
// outside it fails loudly by name. The static migration-scan guard
// (TestTruncateSetClosed) remains as DB-free defense in depth; the
// static list itself records intent (which subgraphs to clean),
// which catalogs alone cannot derive.
func TruncateConversationTables(ctx context.Context, db Execer) error {
	if err := verifyClosure(ctx, db, ConversationTables); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `TRUNCATE `+strings.Join(ConversationTables, ", "))
	return err
}

// verifyClosure fails if any table outside tables holds a foreign
// key into a table inside it. Pure catalog read (pg_constraint);
// catches FKs added by dynamic SQL or ALTER forms that a text
// scanner could miss.
func verifyClosure(ctx context.Context, db Execer, tables []string) error {
	rows, err := db.Query(ctx, `
SELECT DISTINCT c.relname
FROM pg_constraint k
JOIN pg_class c ON c.oid = k.conrelid
JOIN pg_namespace n ON n.oid = c.relnamespace
JOIN pg_class t ON t.oid = k.confrelid
JOIN pg_namespace tn ON tn.oid = t.relnamespace
WHERE k.contype = 'f'
  AND tn.nspname = 'studio'
  AND ('studio.' || t.relname) = ANY($1)
  AND NOT (('studio.' || c.relname) = ANY($1))`, tables)
	if err != nil {
		return fmt.Errorf("testdb: closure probe: %w", err)
	}
	defer rows.Close()
	var escapees []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return fmt.Errorf("testdb: closure probe: %w", err)
		}
		escapees = append(escapees, "studio."+name)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("testdb: closure probe: %w", err)
	}
	if len(escapees) > 0 {
		return fmt.Errorf("testdb: truncate set not FK-closed: %s reference it from outside (add to ConversationTables)",
			strings.Join(escapees, ", "))
	}
	return nil
}
