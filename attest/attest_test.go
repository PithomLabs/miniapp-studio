package attest

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestRecordRefusesSecretEvidence pins the owning-boundary hygiene
// rule without a database: validation precedes any pool use, so a
// zero pool proves refusal happens before the first query.
func TestRecordRefusesSecretEvidence(t *testing.T) {
	svc, err := New(&pgxpool.Pool{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for name, evidence := range map[string]string{
		"stripe": "key sk-live-abcdefghij1234567890 done",
		"github": "token ghp_abcdefghij1234567890 done",
		"dsn":    "db postgres://u:pw@h/db here",
	} {
		if _, err := svc.Record(ctx, "t", "", "p", "c", "op", evidence, time.Hour); err == nil || !strings.Contains(err.Error(), "secret material") {
			t.Errorf("%s evidence err = %v", name, err)
		}
	}
}
