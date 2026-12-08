package server

// DB-backed tests for the browser-intake endpoint. Convention mirrors
// the fetch endpoint tests: owner pool seeds, server pool serves.
// Requires TEST_DATABASE_URL (same gate as the rest of server/).

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

func doBearerRequest(t *testing.T, srv *Server, target, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func seedSubmitProject(t *testing.T, tenant, project string) {
	t.Helper()
	ctx := context.Background()
	if _, err := ownerPool(t).Exec(ctx,
		`INSERT INTO studio.projects (tenant_id, id, name) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
		tenant, project, "Submit probe"); err != nil {
		t.Fatalf("seed project: %v", err)
	}
}

func seedSubmitBudget(t *testing.T, tenant string) {
	t.Helper()
	if err := orch.SetCeiling(context.Background(), ownerPool(t), tenant, "plan", orch.UnitMinor, 1000000); err != nil {
		t.Fatalf("seed budget: %v", err)
	}
}

func mintSubmitToken(t *testing.T, tenant, binding string) string {
	t.Helper()
	ctx := context.Background()
	if err := store.UpsertOperator(ctx, ownerPool(t), tenant, binding, true); err != nil {
		t.Fatalf("upsert operator: %v", err)
	}
	token, _, err := store.New(ownerPool(t)).Create(ctx, tenant, binding, time.Now())
	if err != nil {
		t.Fatalf("mint session: %v", err)
	}
	return token
}

type submitReceipt struct {
	IntentID  string `json:"intent_id"`
	Version   int64  `json:"version"`
	Digest    string `json:"digest"`
	State     string `json:"state"`
	Duplicate bool   `json:"duplicate"`
}

func TestIntakeSubmitAcceptsAndConverges(t *testing.T) {
	srv, _ := testServer(t)
	seedSubmitProject(t, testTenant, "p-submit-1")
	seedSubmitBudget(t, testTenant)
	token := mintSubmitToken(t, testTenant, testBinding)
	body := `{"project_id":"p-submit-1","idempotency_key":"123e4567-e89b-42d3-a456-426614174000",` +
		`"title":"Handle invoices","narrative_markdown":"Read the inbox nightly."}`
	rec := doBearerRequest(t, srv, "/v1/intake/submit", token, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("submit = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var first submitReceipt
	if err := json.Unmarshal(rec.Body.Bytes(), &first); err != nil {
		t.Fatalf("receipt: %v", err)
	}
	if first.IntentID == "" || first.Digest == "" || first.State != "submitted" || first.Duplicate {
		t.Fatalf("receipt = %+v, want fresh submitted receipt", first)
	}
	again := doBearerRequest(t, srv, "/v1/intake/submit", token, body)
	if again.Code != http.StatusOK {
		t.Fatalf("resubmit = %d, want 200", again.Code)
	}
	var second submitReceipt
	if err := json.Unmarshal(again.Body.Bytes(), &second); err != nil {
		t.Fatalf("receipt: %v", err)
	}
	if !second.Duplicate || second.IntentID != first.IntentID {
		t.Fatalf("resubmit = %+v, want duplicate convergence on %s", second, first.IntentID)
	}
	var n int
	if err := ownerPool(t).QueryRow(context.Background(),
		`SELECT count(*) FROM studio.intents WHERE tenant_id = $1 AND idempotency_key = $2`,
		testTenant, "123e4567-e89b-42d3-a456-426614174000").Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 1 {
		t.Fatalf("intent rows = %d, want exactly 1 (no duplicate work)", n)
	}
}

func TestIntakeSubmitRejectsBadToken(t *testing.T) {
	srv, _ := testServer(t)
	body := `{"project_id":"p-submit-1","idempotency_key":"123e4567-e89b-42d3-a456-426614174010",` +
		`"title":"x","narrative_markdown":"y"}`
	if rec := doBearerRequest(t, srv, "/v1/intake/submit", "bogus-token", body); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bogus token = %d, want 401", rec.Code)
	}
	if rec := doBearerRequest(t, srv, "/v1/intake/submit", "", body); rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing token = %d, want 401", rec.Code)
	}
}

func TestIntakeSubmitValidatesBody(t *testing.T) {
	srv, _ := testServer(t)
	seedSubmitProject(t, testTenant, "p-submit-2")
	seedSubmitBudget(t, testTenant)
	token := mintSubmitToken(t, testTenant, testBinding)
	bodies := map[string]string{
		"bad uuid":    `{"project_id":"p-submit-2","idempotency_key":"nope","title":"t","narrative_markdown":"n"}`,
		"empty title": `{"project_id":"p-submit-2","idempotency_key":"123e4567-e89b-42d3-a456-426614174021","title":"","narrative_markdown":"n"}`,
		"long title":  `{"project_id":"p-submit-2","idempotency_key":"123e4567-e89b-42d3-a456-426614174022","title":"` + strings.Repeat("t", 201) + `","narrative_markdown":"n"}`,
		"long narrative": `{"project_id":"p-submit-2","idempotency_key":"123e4567-e89b-42d3-a456-426614174023","title":"t","narrative_markdown":"` +
			strings.Repeat("n", 33*1024) + `"}`,
		"unknown field": `{"project_id":"p-submit-2","idempotency_key":"123e4567-e89b-42d3-a456-426614174024","title":"t","evil":1}`,
	}
	for name, body := range bodies {
		if rec := doBearerRequest(t, srv, "/v1/intake/submit", token, body); rec.Code != http.StatusBadRequest {
			t.Fatalf("%s = %d, want 400: %s", name, rec.Code, rec.Body.String())
		}
	}
	unknown := `{"project_id":"p-submit-nope","idempotency_key":"123e4567-e89b-42d3-a456-426614174025","title":"t","narrative_markdown":"n"}`
	if rec := doBearerRequest(t, srv, "/v1/intake/submit", token, unknown); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown project = %d, want 404", rec.Code)
	}
}

func TestIntakeSubmitRefusesWithoutBudget(t *testing.T) {
	srv, _ := testServer(t)
	// Fresh tenant: operator + project + session exist, but no
	// orch_budgets row — the fail-closed precondition fires.
	seedSubmitProject(t, "t-nobudget", "p-nobudget-1")
	token := mintSubmitToken(t, "t-nobudget", "op-nobudget")
	body := `{"project_id":"p-nobudget-1","idempotency_key":"123e4567-e89b-42d3-a456-426614174030",` +
		`"title":"t","narrative_markdown":"n"}`
	if rec := doBearerRequest(t, srv, "/v1/intake/submit", token, body); rec.Code != http.StatusForbidden {
		t.Fatalf("no budget = %d, want 403", rec.Code)
	}
}

// TestIntakeSubmitConvergesConcurrently proves duplicate submissions
// converge under concurrency: N simultaneous POSTs with one key all
// answer 200 for the same intent, and exactly one row exists.
func TestIntakeSubmitConvergesConcurrently(t *testing.T) {
	srv, _ := testServer(t)
	seedSubmitProject(t, testTenant, "p-submit-race")
	seedSubmitBudget(t, testTenant)
	token := mintSubmitToken(t, testTenant, testBinding)
	body := `{"project_id":"p-submit-race","idempotency_key":"123e4567-e89b-42d3-a456-426614174040",` +
		`"title":"Race probe","narrative_markdown":"n"}`
	const racers = 8
	type outcome struct {
		code int
		rec  submitReceipt
	}
	out := make([]outcome, racers)
	done := make(chan int, racers)
	for i := 0; i < racers; i++ {
		go func(slot int) {
			// Inline (no t.Helper off the test goroutine).
			req := httptest.NewRequest(http.MethodPost, "/v1/intake/submit", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)
			var r submitReceipt
			_ = json.Unmarshal(rec.Body.Bytes(), &r)
			out[slot] = outcome{rec.Code, r}
			done <- slot
		}(i)
	}
	for i := 0; i < racers; i++ {
		<-done
	}
	want := out[0].rec.IntentID
	if want == "" {
		t.Fatalf("first receipt has no intent id: %+v", out[0])
	}
	dups := 0
	for i, o := range out {
		if o.code != http.StatusOK {
			t.Fatalf("racer %d = %d, want 200", i, o.code)
		}
		if o.rec.IntentID != want {
			t.Fatalf("racer %d intent = %s, want %s", i, o.rec.IntentID, want)
		}
		if o.rec.Duplicate {
			dups++
		}
	}
	if dups != racers-1 {
		t.Fatalf("duplicates = %d, want %d (exactly one winner)", dups, racers-1)
	}
	var n int
	if err := ownerPool(t).QueryRow(context.Background(),
		`SELECT count(*) FROM studio.intents WHERE tenant_id = $1 AND idempotency_key = $2`,
		testTenant, "123e4567-e89b-42d3-a456-426614174040").Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 1 {
		t.Fatalf("intent rows = %d, want exactly 1", n)
	}
}

func TestIntakeSubmitIsTenantScoped(t *testing.T) {
	srv, _ := testServer(t)
	seedSubmitProject(t, testTenant, "p-submit-3")
	seedSubmitBudget(t, "t-nobudget")
	// Tenant t-nobudget's session submits against testTenant's
	// project: the tenant-scoped project check refuses.
	token := mintSubmitToken(t, "t-nobudget", "op-nobudget")
	body := `{"project_id":"p-submit-3","idempotency_key":"123e4567-e89b-42d3-a456-426614174031",` +
		`"title":"t","narrative_markdown":"n"}`
	if rec := doBearerRequest(t, srv, "/v1/intake/submit", token, body); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant submit = %d, want 404", rec.Code)
	}
}
