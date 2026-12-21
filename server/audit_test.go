package server

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp/audit"

	"github.com/PithomLabs/miniapp-studio/store"
)

func TestAuditEventsProjectScoped(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-audit", "p-audit"
	seedBudgetAndProject(t, s, tenant, project)
	if err := store.UpsertOperator(ctx, s.pool, tenant, "op-1", true); err != nil {
		t.Fatal(err)
	}
	in := testSubmit(project)
	in.IdemKey = testUUID(t)
	ires, err := s.SubmitIntent(ctx, tenant, in)
	if err != nil {
		t.Fatal(err)
	}
	if ires.ID == "" {
		t.Fatal("empty intent id")
	}
	out, err := s.AuditEvents(ctx, tenant, project, 50, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Events) == 0 {
		t.Fatal("no events for project with a submitted intent")
	}
	found := false
	for _, e := range out.Events {
		if e.Tool != "intent.submit" || e.Outcome != "submitted" {
			t.Fatalf("unexpected event: %+v", e)
		}
		if e.Seq <= 0 || e.At == "" {
			t.Fatalf("event missing seq/at: %+v", e)
		}
	}
	for _, e := range out.Events {
		if e.Tool == "intent.submit" {
			found = true
		}
	}
	if !found {
		t.Fatal("intent.submit event missing")
	}
	if out.NextCursor != "" {
		t.Fatalf("next cursor = %q, want empty (fewer than limit)", out.NextCursor)
	}
}

func TestAuditEventsIsolation(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	seedBudgetAndProject(t, s, "t-audit-b", "p-audit-b")
	in := testSubmit("p-audit-b")
	in.IdemKey = testUUID(t)
	if _, err := s.SubmitIntent(ctx, "t-audit-b", in); err != nil {
		t.Fatal(err)
	}
	// Foreign tenant sees nothing (refusal or empty, never rows).
	out, err := s.AuditEvents(ctx, "t-audit-a", "p-audit-b", 50, "")
	if err == nil && len(out.Events) != 0 {
		t.Fatalf("cross-tenant events exposed: %+v", out.Events)
	}
	// Unknown project refuses (fail closed, never tenant-wide leak).
	if _, err := s.AuditEvents(ctx, "t-audit-b", "p-nope", 50, ""); err == nil {
		t.Fatal("unknown project accepted")
	}
	// Bad cursor refuses.
	if _, err := s.AuditEvents(ctx, "t-audit-b", "p-audit-b", 50, "bogus"); err == nil {
		t.Fatal("bad cursor accepted")
	}
}

// TestAuditEventsRedactsCredentialCanary: stored details are agent-facing
// text; a credential-shaped value must be redacted on read, never returned raw.
func TestAuditEventsRedactsCredentialCanary(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-audit-leak", "p-audit-leak"
	seedBudgetAndProject(t, s, tenant, project)
	in := testSubmit(project)
	in.IdemKey = testUUID(t)
	ires, err := s.SubmitIntent(ctx, tenant, in)
	if err != nil {
		t.Fatal(err)
	}
	canary := "sk-live-abcdefghijklmnopqrstuvwx"
	details, err := json.Marshal(map[string]string{
		"intent_id": ires.ID, "provider_note": "upstream said " + canary})
	if err != nil {
		t.Fatal(err)
	}
	if err := audit.New(s.pool, nil).Record(ctx, audit.Event{
		TenantID: tenant, AgentID: "agent", AuthorityKind: "user", AuthorityID: "u1",
		MiniappID: "studio", Tool: "intent.submit", Action: "note", Outcome: "ok",
		Details: details,
	}); err != nil {
		t.Fatal(err)
	}
	out, err := s.AuditEvents(ctx, tenant, project, 50, "")
	if err != nil {
		t.Fatal(err)
	}
	var joined strings.Builder
	for _, e := range out.Events {
		joined.WriteString(e.Detail)
		joined.WriteString("\n")
	}
	if strings.Contains(joined.String(), canary) {
		t.Fatalf("audit readback leaked the canary:\n%s", joined.String())
	}
	if !strings.Contains(joined.String(), "[REDACTED]") {
		t.Fatalf("no redaction marker in readback:\n%s", joined.String())
	}
}

func TestAuditEventsPagination(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-audit-p", "p-audit-p"
	seedBudgetAndProject(t, s, tenant, project)
	for i := 0; i < 3; i++ {
		in := testSubmit(project)
		in.IdemKey = testUUID(t)
		if _, err := s.SubmitIntent(ctx, tenant, in); err != nil {
			t.Fatal(err)
		}
	}
	p1, err := s.AuditEvents(ctx, tenant, project, 2, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(p1.Events) != 2 || p1.NextCursor == "" {
		t.Fatalf("page1 = %+v (want 2 + cursor)", p1)
	}
	p2, err := s.AuditEvents(ctx, tenant, project, 2, p1.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	if len(p2.Events) != 1 || p2.NextCursor != "" {
		t.Fatalf("page2 = %+v (want 1, no cursor)", p2)
	}
	if p1.Events[0].Seq <= p2.Events[0].Seq {
		t.Fatal("pages not newest-first")
	}
}
