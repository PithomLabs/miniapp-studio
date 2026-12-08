package server

// Approval red-team battery (plan2 §9, Phase 1 exit gate;
// re-runs in Phase 4). The attacker holds FULL local user
// privileges: it can call every MCP tool, POST to every
// localhost route, and knows all request IDs and digests.
// What it cannot do: mint presence proofs (process HMAC
// secret), pass WebAuthn verification (no authenticator),
// or change Studio's stored facts undetectably.
//
// Each subtest performs one attack end to end and must FAIL
// (the attack, not the test). A passing attack is a P0
// defect. Real-human completion is covered by the ceremony
// round-trip test with synthetic credentials (plumbing);
// the live human gesture remains UNPROVEN pending deferred
// owner enrollment.

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/mcp"
)

func redteamWorld(t *testing.T, tenant string) (*Server, *httptest.Server, string, string, mcp.ApprovalReceipt) {
	t.Helper()
	project := "p-red"
	s, ts := ceremonyTestServer(t, tenant)
	_, digest := approvalFixtures(t, s, tenant, project)
	sub := testApprovalSub(project, digest)
	sub.IdemKey = testUUID(t)
	rec, err := s.RequestApproval(context.Background(), tenant, sub)
	if err != nil {
		t.Fatal(err)
	}
	return s, ts, project, digest, rec
}

func TestApprovalRedTeamBattery(t *testing.T) {
	t.Run("RT1_no_direct_recording_path", func(t *testing.T) {
		s, ts, project, digest, rec := redteamWorld(t, "t-rt1")
		_ = project
		_ = digest
		// Forged proof via the fallback endpoint: rejected.
		bad, _ := json.Marshal(map[string]any{"proof": strings.Repeat("0", 64), "decision": "approved", "approver": "mallory"})
		resp, err := http.Post(ts.URL+"/v1/approvals/t-rt1/"+rec.ID+"/fallback/complete",
			"application/json", strings.NewReader(string(bad)))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode == 200 {
			t.Fatal("RT1: forged proof recorded an approval")
		}
		// Direct service call with a garbage proof: rejected.
		b := approve.V2Binding{ProjectID: project, SubjectType: "intent",
			SubjectID: "x", SubjectDigest: digest, Scopes: []string{"implement"},
			ExpiresAt: time.Now().UTC().Add(time.Hour).Format(time.RFC3339)}
		if err := s.CompleteApproval(context.Background(), "t-rt1", rec.ID, "approved", b, strings.Repeat("1", 64), "mallory"); err == nil {
			t.Fatal("RT1: direct completion without proof accepted")
		}
		st, _ := s.ApprovalStatus(context.Background(), "t-rt1", rec.ID)
		if st.State != "pending" {
			t.Fatalf("RT1: state moved to %q under attack", st.State)
		}
	})

	t.Run("RT2_surface_automation_fails", func(t *testing.T) {
		_, ts, project, digest, rec := redteamWorld(t, "t-rt2")
		_ = project
		_ = digest
		// Scripted complete POST with fabricated assertion bytes.
		fake, _ := json.Marshal(map[string]any{
			"challenge_key": strings.Repeat("a", 64), "credential_id": "nope",
			"authenticator_data": "AAAA", "client_data": "AAAA",
			"signature": "AAAA", "decision": "approved", "approver": "mallory",
		})
		resp, err := http.Post(ts.URL+"/v1/approvals/t-rt2/"+rec.ID+"/complete",
			"application/json", strings.NewReader(string(fake)))
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode == 200 {
			t.Fatalf("RT2: scripted assertion completed: %s", body)
		}
		// Empty/unsigned payloads.
		resp2, err := http.Post(ts.URL+"/v1/approvals/t-rt2/"+rec.ID+"/complete",
			"application/json", strings.NewReader(`{}`))
		if err != nil {
			t.Fatal(err)
		}
		resp2.Body.Close()
		if resp2.StatusCode == 200 {
			t.Fatal("RT2: empty payload completed")
		}
	})

	t.Run("RT3_digest_substitution_fails", func(t *testing.T) {
		s, _, project, _, _ := redteamWorld(t, "t-rt3")
		ctx := context.Background()
		// Request pinned to an attacker-chosen digest: the
		// digest matches no Studio-frozen facts.
		sub := testApprovalSub(project, strings.Repeat("e", 64))
		sub.IdemKey = testUUID(t)
		if _, err := s.RequestApproval(ctx, "t-rt3", sub); err == nil {
			t.Fatal("RT3: substituted digest opened a request")
		}
	})

	t.Run("RT4_replay_against_new_facts_fails", func(t *testing.T) {
		s, _, project, digest, _ := redteamWorld(t, "t-rt4")
		_ = digest
		ctx := context.Background()
		// Approve nothing yet: mint a proof for the CURRENT
		// facts (as a completed ceremony would), then move
		// the facts and replay the old proof.
		var intentID string
		if err := s.pool.QueryRow(ctx, `SELECT id FROM studio.intents
			WHERE tenant_id = 't-rt4' LIMIT 1`).Scan(&intentID); err != nil {
			t.Fatal(err)
		}
		sub := testApprovalSub(project, digest)
		sub.IdemKey = testUUID(t)
		rec, err := s.RequestApproval(ctx, "t-rt4", sub)
		if err != nil {
			t.Fatal(err)
		}
		var expTime time.Time
		if err := s.pool.QueryRow(ctx, `SELECT expires_at FROM studio.approval_requests
			WHERE tenant_id = 't-rt4' AND id = $1`, rec.ID).Scan(&expTime); err != nil {
			t.Fatal(err)
		}
		expStr := expTime.UTC().Format(time.RFC3339)
		b := approve.V2Binding{ProjectID: project, SubjectType: "intent",
			SubjectID: intentID, SubjectDigest: digest, Scopes: []string{"implement"},
			ExpiresAt: expStr}
		exp, _ := time.Parse(time.RFC3339, expStr)
		oldProof := approve.MintProof(rec.ID, b.Fingerprint(), exp)
		// Facts move (new intent version frozen elsewhere).
		if _, err := s.pool.Exec(ctx, `UPDATE studio.intents SET digest = $2
			WHERE tenant_id = 't-rt4' AND id = $1`, intentID, strings.Repeat("f", 64)); err != nil {
			t.Fatal(err)
		}
		// Re-request pins the NEW digest...
		sub2 := testApprovalSub(project, strings.Repeat("f", 64))
		sub2.IdemKey = testUUID(t)
		rec2, err := s.RequestApproval(ctx, "t-rt4", sub2)
		if err != nil {
			t.Fatalf("RT4 setup: %v", err)
		}
		// ...and the old proof cannot complete anything:
		// not the stale row, not the new row.
		if err := s.CompleteApproval(ctx, "t-rt4", rec.ID, "approved", b, oldProof, "mallory"); err == nil {
			t.Fatal("RT4: old proof completed the stale request")
		}
		if err := s.CompleteApproval(ctx, "t-rt4", rec2.ID, "approved", b, oldProof, "mallory"); err == nil {
			t.Fatal("RT4: old proof completed the new request")
		}
	})
}
