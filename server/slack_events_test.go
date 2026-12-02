package server

// W2-attributed tests for the Slack Events receiver.

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

func signSlackEvent(secret []byte, ts string, body []byte) string {
	mac := hmac.New(sha256.New, secret)
	fmt.Fprintf(mac, "v0:%s:", ts)
	mac.Write(body)
	return "v0=" + hex.EncodeToString(mac.Sum(nil))
}

func bootSlackServer(t *testing.T) (*Server, []byte) {
	t.Helper()
	secret := []byte("slack-test-signing-secret")
	srv, _ := bootServerOn(t, testdb.RunDSN(t), nil, nil, false, func(cfg *Config) {
		cfg.SlackSigningSecret = string(secret)
	})
	if len(srv.slackSecret) == 0 {
		t.Fatal("slack secret not wired from config")
	}
	return srv, secret
}

func seedSlackBinding(t *testing.T, srv *Server, tn string) {
	t.Helper()
	// Owner pool: bindings are owner-seeded by design (runtime role is
	// SELECT-only, mirrored). Same run DB.
	if err := store.InTenantTx(t.Context(), ownerPool(t), tn, func(tx pgx.Tx) error {
		_, err := tx.Exec(t.Context(), `
INSERT INTO studio.slack_actor_bindings (tenant_id, slack_team_id, slack_user_id, task_scope, credential, created_by)
VALUES ($1, 'T9', 'U9', '*', 'cred-9', 'owner')`, tn)
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func postSlack(t *testing.T, srv *Server, secret []byte, body string, mutate func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	ts := fmt.Sprint(time.Now().UTC().Unix())
	req := httptest.NewRequest(http.MethodPost, "/v1/slack/events", strings.NewReader(body))
	req.Header.Set("X-Slack-Request-Timestamp", ts)
	req.Header.Set("X-Slack-Signature", signSlackEvent(secret, ts, []byte(body)))
	if mutate != nil {
		mutate(req)
	}
	rec := httptest.NewRecorder()
	srv.mux.ServeHTTP(rec, req)
	return rec
}

func TestSlackEventsChallenge(t *testing.T) {
	srv, secret := bootSlackServer(t)
	rec := postSlack(t, srv, secret, `{"type":"url_verification","challenge":"ch123"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("challenge status = %d (%s)", rec.Code, rec.Body.String())
	}
	var decoded map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["challenge"] != "ch123" {
		t.Fatalf("body = %v", decoded)
	}
}

func TestSlackEventsIngestAndAnswer(t *testing.T) {
	srv, _ := bootSlackServer(t)
	secret := []byte("slack-test-signing-secret")
	const tn = "srv-slack-1"
	seedSlackBinding(t, srv, tn)
	body := `{"type":"event_callback","event_id":"Ev100","team_id":"T9","event":{"type":"message","user":"U9","text":"go left","channel":"C9","thread_ts":"10.0","ts":"10.1"}}`
	rec := postSlack(t, srv, secret, body, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("ingest status = %d (%s)", rec.Code, rec.Body.String())
	}
	// Redelivery collapses to a duplicate ack.
	rec = postSlack(t, srv, secret, body, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "duplicate") {
		t.Fatalf("redelivery = %d %s", rec.Code, rec.Body.String())
	}
	// Answer journaled exactly once despite the redelivery.
	var answers int
	if err := store.InTenantTx(t.Context(), srv.pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(t.Context(), `SELECT count(*) FROM studio.orch_journal WHERE tenant_id = $1 AND entity_kind = 'slack-thread'`, tn).Scan(&answers)
	}); err != nil {
		t.Fatal(err)
	}
	if answers != 1 {
		t.Fatalf("answer rows = %d, want 1", answers)
	}
}

func TestSlackEventsRefusals(t *testing.T) {
	srv, secret := bootSlackServer(t)
	body := `{"type":"event_callback","event_id":"EvX","team_id":"T9","event":{"type":"message","user":"U9","text":"x","channel":"C","thread_ts":"","ts":"1"}}`
	if rec := postSlack(t, srv, secret, body, func(r *http.Request) {
		r.Header.Set("X-Slack-Signature", "v0=deadbeef")
	}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad sig status = %d, want 401", rec.Code)
	}
	// Unknown actor (no binding rows for T8/U8).
	body2 := `{"type":"event_callback","event_id":"EvY","team_id":"T8","event":{"type":"message","user":"U8","text":"x","channel":"C","thread_ts":"","ts":"2"}}`
	if rec := postSlack(t, srv, secret, body2, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unknown actor status = %d, want 401", rec.Code)
	}
}

func TestSlackEventsAmbiguousActor(t *testing.T) {
	srv, _ := bootSlackServer(t)
	secret := []byte("slack-test-signing-secret")
	seedSlackBinding(t, srv, "srv-slack-ambig-a")
	seedSlackBinding(t, srv, "srv-slack-ambig-b")
	body := `{"type":"event_callback","event_id":"EvZ","team_id":"T9","event":{"type":"message","user":"U9","text":"x","channel":"C","thread_ts":"","ts":"3"}}`
	if rec := postSlack(t, srv, secret, body, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("multi-tenant actor status = %d, want 401", rec.Code)
	} else if !strings.Contains(rec.Body.String(), "ambiguous") {
		t.Fatalf("body = %s, want ambiguity refusal", rec.Body.String())
	}
}
