package testdb

import (
	"context"
	"strings"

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
}

// TruncateConversationTables empties the conversation subgraph in
// one FK-closed statement. Every suite's test setup must call
// this instead of maintaining its own TRUNCATE string.
func TruncateConversationTables(ctx context.Context, db Execer) error {
	_, err := db.Exec(ctx, `TRUNCATE `+strings.Join(ConversationTables, ", "))
	return err
}
