package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/orch"
)

func testUUID(t *testing.T) string {
	t.Helper()
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		t.Fatal(err)
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	h := hex.EncodeToString(raw[:])
	return fmt.Sprintf("%s-%s-%s-%s-%s", h[0:8], h[8:12], h[12:16], h[16:20], h[20:32])
}

func seedBudgetAndProject(t *testing.T, s *Server, tenant, project string) {
	t.Helper()
	ctx := context.Background()
	if err := orch.SetCeiling(ctx, s.pool, tenant, "intent", orch.UnitCounts, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO studio.projects (tenant_id, id, name, workspace)
		VALUES ($1, $2, $3, $4)`, tenant, project, "P", "/tmp/ws"); err != nil {
		t.Fatal(err)
	}
}

func testSubmit(project string) mcp.IntentSubmission {
	return mcp.IntentSubmission{
		ProjectID: project,
		Agent:     "test-agent", AuthorityKind: "owner-control", AuthorityID: "owner-test",
		IdemKey: "", Title: "Summarize the proposal",
		Narrative: "One-page brief.", BusinessCtx: map[string]any{"source": "box"},
	}
}

func TestSubmitIntent(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-intent", "p-intent"
	seedBudgetAndProject(t, s, tenant, project)

	// Round trip: persisted intent + IR + version + audit.
	in := testSubmit(project)
	in.IdemKey = testUUID(t)
	res, err := s.SubmitIntent(ctx, tenant, in)
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if res.Version != 1 || res.State != "submitted" || res.Duplicate {
		t.Fatalf("result = %+v", res)
	}
	if len(res.Digest) != 64 || len(res.ID) != 32 {
		t.Fatalf("id/digest shapes: %+v", res)
	}
	var ir, digest, title string
	err = s.pool.QueryRow(ctx, `SELECT ir::text, digest, title FROM studio.intents
		WHERE tenant_id = $1 AND id = $2`, tenant, res.ID).Scan(&ir, &digest, &title)
	if err != nil {
		t.Fatalf("readback: %v", err)
	}
	if digest != res.Digest || title != in.Title {
		t.Fatalf("readback digest/title mismatch: %+v", res)
	}
	if ir == "" || ir == "{}" {
		t.Fatal("IR column empty: freeze not persisted")
	}
	var audits int
	err = s.pool.QueryRow(ctx, `SELECT count(*) FROM app.audit_events
		WHERE tenant_id = $1 AND tool = 'intent.submit'`, tenant).Scan(&audits)
	if err != nil || audits != 1 {
		t.Fatalf("audit rows = %d (err=%v), want 1", audits, err)
	}
	// project.state reflects the new intent.
	st, err := s.ProjectState(ctx, tenant, project)
	if err != nil {
		t.Fatal(err)
	}
	if st.Intent["id"] != res.ID {
		t.Fatalf("state intent = %v, want %s", st.Intent, res.ID)
	}

	// Redelivery with the same key AND the same payload converges
	// (no duplicate row).
	in2 := testSubmit(project)
	in2.IdemKey = in.IdemKey
	res2, err := s.SubmitIntent(ctx, tenant, in2)
	if err != nil {
		t.Fatalf("redeliver: %v", err)
	}
	if !res2.Duplicate || res2.ID != res.ID || res2.Digest != res.Digest {
		t.Fatalf("redeliver = %+v, want duplicate of %+v", res2, res)
	}
	// A reused key with a different payload is a conflict, never a replay.
	in3 := testSubmit(project)
	in3.IdemKey = in.IdemKey
	in3.Title = "DIFFERENT TITLE"
	if _, err := s.SubmitIntent(ctx, tenant, in3); err == nil {
		t.Fatal("same key with a different payload was accepted")
	}
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM studio.intents
		WHERE tenant_id = $1 AND project_id = $2`, tenant, project).Scan(&n); err != nil || n != 1 {
		t.Fatalf("intent rows = %d, want 1", n)
	}

	// Refusals: unknown project, missing budget, empty key/title.
	bad := testSubmit("nope")
	bad.IdemKey = testUUID(t)
	if _, err := s.SubmitIntent(ctx, tenant, bad); err == nil {
		t.Fatal("unknown project accepted")
	}
	nobudget := testSubmit(project)
	nobudget.IdemKey = testUUID(t)
	if _, err := s.SubmitIntent(ctx, "t-nobudget", nobudget); err == nil {
		t.Fatal("missing budget envelope accepted")
	}
	empty := testSubmit(project)
	if _, err := s.SubmitIntent(ctx, tenant, empty); err == nil {
		t.Fatal("empty idempotency key accepted")
	}
	notitle := testSubmit(project)
	notitle.IdemKey = testUUID(t)
	notitle.Title = ""
	if _, err := s.SubmitIntent(ctx, tenant, notitle); err == nil {
		t.Fatal("empty title accepted")
	}
}

func TestSubmitIntentConcurrentSameKey(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-intent-race", "p-intent-race"
	seedBudgetAndProject(t, s, tenant, project)
	key := testUUID(t)
	const racers = 8
	var wg sync.WaitGroup
	errs := make([]error, racers)
	ids := make([]string, racers)
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			in := testSubmit(project)
			in.IdemKey = key
			res, err := s.SubmitIntent(ctx, tenant, in)
			errs[i], ids[i] = err, res.ID
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("racer %d: %v", i, err)
		}
		if ids[i] != ids[0] {
			t.Fatalf("racer %d converged on %s, want %s", i, ids[i], ids[0])
		}
	}
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM studio.intents
		WHERE tenant_id = $1 AND project_id = $2`, tenant, project).Scan(&n); err != nil || n != 1 {
		t.Fatalf("intent rows = %d, want exactly 1", n)
	}
}

// TestSubmitIntentCrossProjectSameKey is the R7-F01 proof: a tenant-unique
// idempotency key must never resolve to another project's intent.
func TestSubmitIntentCrossProjectSameKey(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant := "t-intent-xproj"
	p1, p2 := "p-one", "p-two"
	seedBudgetAndProject(t, s, tenant, p1)
	if _, err := s.pool.Exec(ctx, `INSERT INTO studio.projects (tenant_id, id, name, workspace)
		VALUES ($1, $2, $3, $4)`, tenant, p2, "P2", "/tmp/ws2"); err != nil {
		t.Fatal(err)
	}
	in := testSubmit(p1)
	in.IdemKey = testUUID(t)
	first, err := s.SubmitIntent(ctx, tenant, in)
	if err != nil {
		t.Fatal(err)
	}
	foreign := testSubmit(p2)
	foreign.IdemKey = in.IdemKey
	res, err := s.SubmitIntent(ctx, tenant, foreign)
	if err == nil || !strings.Contains(err.Error(), "different project") {
		t.Fatalf("cross-project reuse: res=%+v err=%v (must reject explicitly)", res, err)
	}
	if res.ID == first.ID {
		t.Fatal("foreign project's intent was returned")
	}
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM studio.intents WHERE tenant_id = $1`, tenant).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("intent rows = %d, want 1 (no extra intent)", n)
	}
}
