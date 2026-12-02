package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/store"
)

var (
	v4t1 = "11111111111111111111111111111111"
	v4t2 = "22222222222222222222222222222222"
	v4c1 = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	v4c2 = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	v4ts = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
)

func v4fixture() []V4SourceMessage {
	return []V4SourceMessage{
		{ID: v4t1, ConversationID: v4c1, Role: "user", Body: "Build it.\nSecond line.", CreatedAt: v4ts, Seq: 1, ActorID: "user_7"},
		{ID: v4t2, ConversationID: v4c1, Role: "assistant", Body: "On it.", CreatedAt: v4ts, Seq: 2, ActorID: "agent_9"},
	}
}

func TestBuildV4VerbatimAndOrder(t *testing.T) {
	msgs := []V4SourceMessage{
		{ID: v4t2, ConversationID: v4c1, Role: "assistant", Body: "  spaced\tout  ", CreatedAt: v4ts, Seq: 2, ActorID: "agent_9"},
		{ID: v4t1, ConversationID: v4c1, Role: "user", Body: "First.\nSecond.", CreatedAt: v4ts, Seq: 1, ActorID: "user_7"},
	}
	doc, rep, err := BuildV4Snapshot(msgs)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Messages) != 2 || doc.Messages[0].MessageID != v4t1 {
		t.Fatalf("order wrong: %+v", doc.Messages)
	}
	if doc.Messages[0].Content != "First.\nSecond." || doc.Messages[1].Content != "  spaced\tout  " {
		t.Errorf("content altered: %q / %q", doc.Messages[0].Content, doc.Messages[1].Content)
	}
	if doc.Messages[0].Speaker != "human" || doc.Messages[1].Speaker != "agent" {
		t.Error("speakers not preserved distinctly")
	}
	if rep.Included != 2 || rep.Total != 2 || len(rep.RedactedIDs) != 0 {
		t.Errorf("report wrong: %+v", rep)
	}
}

func TestBuildV4CorrectionAndContradiction(t *testing.T) {
	msgs := []V4SourceMessage{
		{ID: v4t1, ConversationID: v4c1, Role: "user", Body: "Use Postgres.", CreatedAt: v4ts, Seq: 1, ActorID: "user_7"},
		{ID: v4t2, ConversationID: v4c1, Role: "user", Body: "No — use SQLite.", CreatedAt: v4ts, Seq: 2, ActorID: "user_7"},
	}
	doc, _, err := BuildV4Snapshot(msgs)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Messages) != 2 || doc.Messages[0].Content != "Use Postgres." {
		t.Errorf("earlier message lost or reconciled: %+v", doc.Messages)
	}
}

func TestBuildV4SilenceCarriesNoStatus(t *testing.T) {
	doc, _, err := BuildV4Snapshot(v4fixture())
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var top map[string]any
	if err := json.Unmarshal(raw, &top); err != nil {
		t.Fatal(err)
	}
	if len(top) != 2 {
		t.Fatalf("top-level keys = %v, want exactly schemaVersion+messages", top)
	}
	var probe struct {
		Messages []map[string]any `json:"messages"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		t.Fatal(err)
	}
	for _, m := range probe.Messages {
		if len(m) != 6 {
			t.Fatalf("message has %d fields, want exactly 6: %v", len(m), m)
		}
		for _, banned := range []string{"approved", "accepted", "status", "decision"} {
			if _, ok := m[banned]; ok {
				t.Errorf("message carries status field %q", banned)
			}
		}
	}
}

func TestBuildV4SkipsSystemAndFailsUnknown(t *testing.T) {
	msgs := append(v4fixture(), V4SourceMessage{
		ID: "33333333333333333333333333333333", ConversationID: v4c1,
		Role: "system", Body: "lifecycle", CreatedAt: v4ts, Seq: 3,
	})
	doc, rep, err := BuildV4Snapshot(msgs)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Messages) != 2 || rep.SkippedSystem != 1 {
		t.Errorf("system handling wrong: %+v %+v", doc.Messages, rep)
	}
	msgs[2].Role = "oracle"
	if _, _, err := BuildV4Snapshot(msgs); err == nil {
		t.Error("unknown role accepted, want refusal naming the record")
	}
}

func TestBuildV4ActorRequired(t *testing.T) {
	msgs := v4fixture()
	msgs[0].ActorID = ""
	if _, _, err := BuildV4Snapshot(msgs); err == nil ||
		!strings.Contains(err.Error(), v4t1) {
		t.Errorf("missing actor err = %v, want refusal naming the record", err)
	}
}

func TestBuildV4MultiConversationOrder(t *testing.T) {
	msgs := []V4SourceMessage{
		{ID: v4t2, ConversationID: v4c2, Role: "user", Body: "b", CreatedAt: v4ts, Seq: 1, ActorID: "u"},
		{ID: v4t1, ConversationID: v4c1, Role: "user", Body: "a", CreatedAt: v4ts, Seq: 9, ActorID: "u"},
	}
	doc, rep, err := BuildV4Snapshot(msgs)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Messages[0].ConversationID != v4c1 || doc.Messages[1].ConversationID != v4c2 {
		t.Errorf("conversation order wrong: %+v", doc.Messages)
	}
	if len(rep.Conversations) != 2 {
		t.Errorf("report conversations = %v", rep.Conversations)
	}
}

func TestBuildV4Redaction(t *testing.T) {
	pem := "-----BEGIN PRIVATE KEY-----\nSECRETKEYBODY99\n-----END PRIVATE KEY-----"
	msgs := v4fixture()
	msgs[0].Body = "here is my key:\n" + pem + "\nplease use it"
	doc, rep, err := BuildV4Snapshot(msgs)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(doc.Messages[0].Content, "SECRETKEYBODY99") {
		t.Errorf("secret not redacted: %q", doc.Messages[0].Content)
	}
	if !strings.Contains(doc.Messages[0].Content, "[REDACTED") {
		t.Errorf("no redaction marker: %q", doc.Messages[0].Content)
	}
	if !strings.Contains(doc.Messages[0].Content, "please use it") {
		t.Errorf("surrounding intent lost: %q", doc.Messages[0].Content)
	}
	if len(rep.RedactedIDs) != 1 || rep.RedactedIDs[0] != v4t1 {
		t.Errorf("redacted ids = %v", rep.RedactedIDs)
	}
	if len(rep.ReviewIDs) != 1 {
		t.Errorf("review flag missing: %+v", rep)
	}
	if doc.Messages[1].Content != "On it." {
		t.Errorf("clean content altered: %q", doc.Messages[1].Content)
	}
}

func TestBuildV4RejectsLegacyIDs(t *testing.T) {
	msgs := v4fixture()
	msgs[0].ID = "legacy-1"
	if _, _, err := BuildV4Snapshot(msgs); err == nil {
		t.Error("non-platform ID accepted, want round-trip refusal")
	}
}

func TestWriteV4MigrationReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rep.json")
	rep := V4GenReport{GeneratedAt: "2026-12-01T09:00:00Z", Total: 1}
	if err := WriteV4MigrationReport(path, rep); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var back V4GenReport
	if err := json.Unmarshal(raw, &back); err != nil || back.Total != 1 {
		t.Errorf("report unreadable: %v %.100s", err, raw)
	}
	if err := WriteV4MigrationReport(path, rep); err == nil {
		t.Error("overwrite accepted, want refusal")
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", fi.Mode())
	}
}

func TestLoadV4SourceMessages(t *testing.T) {
	h := setupFakes(t)
	conv := createConversation(t, h, "v4-c", toolCredA)
	var userID, asstID string
	err := store.InTenantTx(context.Background(), h.owner, toolTenantA, func(tx pgx.Tx) error {
		var err error
		userID, _, err = appendMessage(context.Background(), tx, toolTenantA, conv, "user", "hello")
		if err != nil {
			return err
		}
		asstID, _, err = appendMessage(context.Background(), tx, toolTenantA, conv, "assistant", "hi")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	var got []V4SourceMessage
	err = store.InTenantTx(context.Background(), h.owner, toolTenantA, func(tx pgx.Tx) error {
		var err error
		got, err = LoadV4SourceMessages(context.Background(), tx, toolTenantA, []string{conv})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != userID || got[1].ID != asstID {
		t.Fatalf("rows wrong: %+v", got)
	}
	if got[0].ConversationID != conv || got[0].Seq < 0 {
		t.Errorf("row metadata wrong: %+v", got[0])
	}
}

// TestLoadV4SourceMessagesCrossTenant is the contract §15.3 negative:
// loading another tenant's conversation IDs returns zero rows.
// DB-backed; runs at the owner-terminal Neon gate. SKIP is not PASS.
func TestLoadV4SourceMessagesCrossTenant(t *testing.T) {
	h := setupFakes(t)
	convA := createConversation(t, h, "v4-xa", toolCredA)
	convB := createConversation(t, h, "v4-xb", toolCredB)
	err := store.InTenantTx(context.Background(), h.owner, toolTenantB, func(tx pgx.Tx) error {
		_, _, err := appendMessage(context.Background(), tx, toolTenantB, convB, "user", "secret-b")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	err = store.InTenantTx(context.Background(), h.owner, toolTenantA, func(tx pgx.Tx) error {
		_, _, err := appendMessage(context.Background(), tx, toolTenantA, convA, "user", "hello-a")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	// Cross-tenant load: A reads B's conversation → zero rows.
	var xgot []V4SourceMessage
	err = store.InTenantTx(context.Background(), h.owner, toolTenantA, func(tx pgx.Tx) error {
		var err error
		xgot, err = LoadV4SourceMessages(context.Background(), tx, toolTenantA, []string{convB})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(xgot) != 0 {
		t.Fatalf("cross-tenant load returned %d rows, want 0", len(xgot))
	}
	// Positive control: A reads A's conversation → own rows.
	var got []V4SourceMessage
	err = store.InTenantTx(context.Background(), h.owner, toolTenantA, func(tx pgx.Tx) error {
		var err error
		got, err = LoadV4SourceMessages(context.Background(), tx, toolTenantA, []string{convA})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ConversationID != convA {
		t.Fatalf("own-tenant load wrong: %+v", got)
	}
}
