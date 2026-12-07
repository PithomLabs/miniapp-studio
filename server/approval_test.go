package server

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/mcp"
)

func approvalFixtures(t *testing.T, s *Server, tenant, project string) (intentID, digest string) {
	t.Helper()
	seedBudgetAndProject(t, s, tenant, project)
	in := testSubmit(project)
	in.IdemKey = testUUID(t)
	res, err := s.SubmitIntent(context.Background(), tenant, in)
	if err != nil {
		t.Fatal(err)
	}
	return res.ID, res.Digest
}

func testApprovalSub(project, digest string) mcp.ApprovalSubmission {
	return mcp.ApprovalSubmission{
		ProjectID: project,
		Agent:     "test-agent", AuthorityKind: "agent-worker", AuthorityID: "w-1",
		IdemKey: "", SubjectType: "intent", SubjectDigest: digest,
		Scopes: []string{"implement"},
	}
}

func TestApprovalRequestStatus(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-appr", "p-appr"
	intentID, digest := approvalFixtures(t, s, tenant, project)

	sub := testApprovalSub(project, digest)
	sub.IdemKey = testUUID(t)
	rec, err := s.RequestApproval(ctx, tenant, sub)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if rec.State != "pending" || rec.Duplicate || rec.URL == "" || rec.ExpiresAt == "" {
		t.Fatalf("receipt = %+v", rec)
	}
	// Status reflects pending + digest.
	st, err := s.ApprovalStatus(ctx, tenant, rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if st.State != "pending" || st.Digest != digest {
		t.Fatalf("status = %+v", st)
	}
	// Redelivery converges; re-request returns existing.
	sub2 := testApprovalSub(project, digest)
	sub2.IdemKey = sub.IdemKey
	rec2, err := s.RequestApproval(ctx, tenant, sub2)
	if err != nil {
		t.Fatalf("redeliver: %v", err)
	}
	if !rec2.Duplicate || rec2.ID != rec.ID {
		t.Fatalf("redeliver = %+v", rec2)
	}
	sub3 := testApprovalSub(project, digest)
	sub3.IdemKey = testUUID(t)
	rec3, err := s.RequestApproval(ctx, tenant, sub3)
	if err != nil {
		t.Fatalf("re-request: %v", err)
	}
	if !rec3.Duplicate || rec3.ID != rec.ID {
		t.Fatalf("re-request = %+v", rec3)
	}
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM studio.approval_requests
		WHERE tenant_id = $1`, tenant).Scan(&n); err != nil || n != 1 {
		t.Fatalf("request rows = %d, want 1", n)
	}
	_ = intentID
	// Refusals: unknown digest, unknown subject type handled at
	// contract; unresolvable capability subject; empty key.
	unknown := testApprovalSub(project, strings.Repeat("0", 64))
	unknown.IdemKey = testUUID(t)
	if _, err := s.RequestApproval(ctx, tenant, unknown); err == nil {
		t.Fatal("unknown digest accepted")
	}
	cap := testApprovalSub(project, digest)
	cap.IdemKey = testUUID(t)
	cap.SubjectType = "capability"
	if _, err := s.RequestApproval(ctx, tenant, cap); err == nil {
		t.Fatal("capability subject accepted (unresolvable in V2P1-04)")
	}
	empty := testApprovalSub(project, digest)
	if _, err := s.RequestApproval(ctx, tenant, empty); err == nil {
		t.Fatal("empty key accepted")
	}
	// Nil scopes persist as an empty array (not SQL NULL).
	nilScopes := testApprovalSub(project, digest)
	nilScopes.IdemKey = testUUID(t)
	nilScopes.Scopes = nil
	nilScopes.SubjectType = "plan"
	if _, err := s.pool.Exec(ctx, `INSERT INTO studio.plans
		(tenant_id, id, intent_id, version, plan_digest, state)
		VALUES ($1, 'pl-nilsc', $2, 1, $3, 'proposed')`,
		tenant, intentID, strings.Repeat("7", 64)); err != nil {
		t.Fatal(err)
	}
	nilScopes.SubjectDigest = strings.Repeat("7", 64)
	if _, err := s.RequestApproval(ctx, tenant, nilScopes); err != nil {
		t.Fatalf("nil scopes refused: %v", err)
	}
}

func TestApprovalInvalidationOnChange(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-appr-inv", "p-appr-inv"
	intentID, digest := approvalFixtures(t, s, tenant, project)
	sub := testApprovalSub(project, digest)
	sub.IdemKey = testUUID(t)
	rec, err := s.RequestApproval(ctx, tenant, sub)
	if err != nil {
		t.Fatal(err)
	}
	// Material change: intent digest moves (simulates a new
	// frozen version superseding the approved facts).
	if _, err := s.pool.Exec(ctx, `UPDATE studio.intents SET digest = $3
		WHERE tenant_id = $1 AND id = $2`, tenant, intentID, strings.Repeat("f", 64)); err != nil {
		t.Fatal(err)
	}
	st, err := s.ApprovalStatus(ctx, tenant, rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if st.State != "expired" || st.Approver != "system:digest-changed" {
		t.Fatalf("stale status = %+v, want expired/system:digest-changed", st)
	}
	// Completion against the stale row refuses even with a
	// well-formed proof for the ORIGINAL facts.
	b := approve.V2Binding{ProjectID: project, SubjectType: "intent",
		SubjectID: intentID, SubjectDigest: digest, Scopes: []string{"implement"},
		ExpiresAt: time.Now().UTC().Add(time.Hour).Format(time.RFC3339)}
	exp, _ := time.Parse(time.RFC3339, b.ExpiresAt)
	proof := approve.MintProof(rec.ID, b.Fingerprint(), exp)
	if err := s.CompleteApproval(ctx, tenant, rec.ID, "approved", b, proof, "owner"); err == nil {
		t.Fatal("stale completion accepted")
	}
}

func TestApprovalComplete(t *testing.T) {
	s := workspaceTestServer(t)
	ctx := context.Background()
	tenant, project := "t-appr-done", "p-appr-done"
	intentID, digest := approvalFixtures(t, s, tenant, project)
	sub := testApprovalSub(project, digest)
	sub.IdemKey = testUUID(t)
	rec, err := s.RequestApproval(ctx, tenant, sub)
	if err != nil {
		t.Fatal(err)
	}
	var expTime time.Time
	if err := s.pool.QueryRow(ctx, `SELECT expires_at FROM studio.approval_requests
		WHERE tenant_id = $1 AND id = $2`, tenant, rec.ID).Scan(&expTime); err != nil {
		t.Fatal(err)
	}
	expStr := expTime.UTC().Format(time.RFC3339)
	// NOTE: proof minted by the test stands in for the ceremony
	// minter (plumbing proof, NOT presence proof).
	mkBinding := func() approve.V2Binding {
		return approve.V2Binding{ProjectID: project, SubjectType: "intent",
			SubjectID: intentID, SubjectDigest: digest, Scopes: []string{"implement"},
			ExpiresAt: expStr}
	}
	// Forged proof refuses (§9-i: no direct recording path).
	if err := s.CompleteApproval(ctx, tenant, rec.ID, "approved", mkBinding(), strings.Repeat("0", 64), "owner"); err == nil {
		t.Fatal("forged proof accepted")
	}
	// Wrong-facts proof refuses.
	bad := mkBinding()
	bad.SubjectDigest = strings.Repeat("1", 64)
	exp, _ := time.Parse(time.RFC3339, expStr)
	proofBad := approve.MintProof(rec.ID, bad.Fingerprint(), exp)
	if err := s.CompleteApproval(ctx, tenant, rec.ID, "approved", bad, proofBad, "owner"); err == nil {
		t.Fatal("wrong-facts completion accepted")
	}
	// Valid proof completes.
	b := mkBinding()
	proof := approve.MintProof(rec.ID, b.Fingerprint(), exp)
	if err := s.CompleteApproval(ctx, tenant, rec.ID, "approved", b, proof, "owner-1"); err != nil {
		t.Fatalf("complete: %v", err)
	}
	st, err := s.ApprovalStatus(ctx, tenant, rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if st.State != "approved" || st.Approver != "owner-1" {
		t.Fatalf("status = %+v", st)
	}
	// Double completion refuses.
	if err := s.CompleteApproval(ctx, tenant, rec.ID, "denied", b, proof, "owner-1"); err == nil {
		t.Fatal("double completion accepted")
	}
}

// --- ceremony HTTP ---

func ceremonyTestServer(t *testing.T, tenant string) (*Server, *httptest.Server) {
	t.Helper()
	s := workspaceTestServer(t)
	s.routes()
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	// RP identity follows the test listener (loopback).
	s.ceremonyBase = ts.URL
	s.challenges = approve.NewChallenges(approve.RPConfig{ID: "127.0.0.1", Origins: []string{ts.URL}})
	return s, ts
}

func enrollFixtureCredential(t *testing.T, s *Server, tenant string) (*ecdsa.PrivateKey, string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cid := base64.RawURLEncoding.EncodeToString([]byte("fixture-credential-1"))
	x := fmt.Sprintf("%064x", priv.PublicKey.X)
	y := fmt.Sprintf("%064x", priv.PublicKey.Y)
	if _, err := s.pool.Exec(context.Background(), `INSERT INTO studio.webauthn_credentials
		(tenant_id, credential_id, owner_binding, public_x, public_y, sign_count)
		VALUES ($1, $2, 'op-1', $3, $4, 0)`, tenant, cid, x, y); err != nil {
		t.Fatal(err)
	}
	return priv, cid
}

func TestCeremonyPageAndLoopback(t *testing.T) {
	tenant, project := "t-cer", "p-cer"
	s, ts := ceremonyTestServer(t, tenant)
	_, digest := approvalFixtures(t, s, tenant, project)
	sub := testApprovalSub(project, digest)
	sub.IdemKey = testUUID(t)
	rec, err := s.RequestApproval(context.Background(), tenant, sub)
	if err != nil {
		t.Fatal(err)
	}
	// Page renders Studio facts + challenge (no agent prose).
	resp, err := http.Get(ts.URL + "/v1/approvals/" + tenant + "/" + rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("page status = %d: %s", resp.StatusCode, body)
	}
	for _, want := range []string{project, "intent", digest[:16], "challenge"} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("page missing %q", want)
		}
	}
	// Non-loopback refuses (spoofed RemoteAddr).
	req := httptest.NewRequest("GET", "/v1/approvals/"+tenant+"/"+rec.ID, nil)
	req.RemoteAddr = "203.0.113.7:1234"
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("non-loopback status = %d, want 403", w.Code)
	}
	// Unknown request 404s.
	resp2, err := http.Get(ts.URL + "/v1/approvals/" + tenant + "/nope")
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != 404 {
		t.Fatalf("unknown status = %d, want 404", resp2.StatusCode)
	}
}

func TestCeremonyCompleteRoundTrip(t *testing.T) {
	// Full HTTP ceremony with a synthetic enrolled credential.
	// Proves the plumbing + binding end to end; the human
	// gesture itself remains UNPROVEN (deferred enrollment).
	tenant, project := "t-cer-full", "p-cer-full"
	s, ts := ceremonyTestServer(t, tenant)
	_, digest := approvalFixtures(t, s, tenant, project)
	priv, cid := enrollFixtureCredential(t, s, tenant)
	sub := testApprovalSub(project, digest)
	sub.IdemKey = testUUID(t)
	rec, err := s.RequestApproval(context.Background(), tenant, sub)
	if err != nil {
		t.Fatal(err)
	}
	// Render page, extract challenge key + raw.
	resp, err := http.Get(ts.URL + "/v1/approvals/" + tenant + "/" + rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	key := extractHidden(t, string(page), "ck")
	rawB64 := extractHidden(t, string(page), "cr")
	raw, err := base64.RawURLEncoding.DecodeString(rawB64)
	if err != nil {
		t.Fatal(err)
	}
	// Craft a valid assertion over the real challenge.
	rpHash := sha256.Sum256([]byte("127.0.0.1"))
	auth := append(append([]byte{}, rpHash[:]...), 0x01, 0, 0, 0, 1)
	cd, _ := json.Marshal(map[string]any{
		"type":      "webauthn.get",
		"challenge": base64.RawURLEncoding.EncodeToString(raw),
		"origin":    ts.URL,
	})
	cdHash := sha256.Sum256(cd)
	msg := append(append([]byte{}, auth...), cdHash[:]...)
	sig, err := ecdsa.SignASN1(rand.Reader, priv, msg)
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(map[string]any{
		"challenge_key": key, "credential_id": cid,
		"authenticator_data": base64.RawURLEncoding.EncodeToString(auth),
		"client_data":        base64.RawURLEncoding.EncodeToString(cd),
		"signature":          base64.RawURLEncoding.EncodeToString(sig),
		"decision":           "approved", "approver": "owner-1",
	})
	post, err := http.Post(ts.URL+"/v1/approvals/"+tenant+"/"+rec.ID+"/complete",
		"application/json", strings.NewReader(string(payload)))
	if err != nil {
		t.Fatal(err)
	}
	out, _ := io.ReadAll(post.Body)
	post.Body.Close()
	if post.StatusCode != 200 {
		t.Fatalf("complete status = %d: %s", post.StatusCode, out)
	}
	st, err := s.ApprovalStatus(context.Background(), tenant, rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if st.State != "approved" || st.Approver != "owner-1" {
		t.Fatalf("status = %+v", st)
	}
	// Replay of the same assertion refuses (challenge consumed).
	post2, err := http.Post(ts.URL+"/v1/approvals/"+tenant+"/"+rec.ID+"/complete",
		"application/json", strings.NewReader(string(payload)))
	if err != nil {
		t.Fatal(err)
	}
	post2.Body.Close()
	if post2.StatusCode == 200 {
		t.Fatal("assertion replay accepted")
	}
}

func extractHidden(t *testing.T, page, id string) string {
	t.Helper()
	marker := `id="` + id + `" value="`
	i := strings.Index(page, marker)
	if i < 0 {
		t.Fatalf("page missing hidden %q", id)
	}
	rest := page[i+len(marker):]
	j := strings.IndexByte(rest, '"')
	if j < 0 {
		t.Fatalf("page hidden %q unterminated", id)
	}
	return rest[:j]
}

func TestCeremonyFallbackVerify(t *testing.T) {
	// Fallback endpoint verifies proofs; minting belongs to the
	// deferred companion service. The test mints to prove the
	// VERIFY path only (plumbing, not presence).
	tenant, project := "t-cer-fb", "p-cer-fb"
	s, ts := ceremonyTestServer(t, tenant)
	intentID, digest := approvalFixtures(t, s, tenant, project)
	sub := testApprovalSub(project, digest)
	sub.IdemKey = testUUID(t)
	rec, err := s.RequestApproval(context.Background(), tenant, sub)
	if err != nil {
		t.Fatal(err)
	}
	// Garbage proof refuses (§9-ii over the fallback path).
	bad, _ := json.Marshal(map[string]any{"proof": strings.Repeat("0", 64), "decision": "approved", "approver": "o"})
	resp, err := http.Post(ts.URL+"/v1/approvals/"+tenant+"/"+rec.ID+"/fallback/complete",
		"application/json", strings.NewReader(string(bad)))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode == 200 {
		t.Fatal("garbage fallback proof accepted")
	}
	// Correctly-minted proof completes (verify path proven).
	var expTime time.Time
	if err := s.pool.QueryRow(context.Background(), `SELECT expires_at FROM studio.approval_requests
		WHERE tenant_id = $1 AND id = $2`, tenant, rec.ID).Scan(&expTime); err != nil {
		t.Fatal(err)
	}
	expStr := expTime.UTC().Format(time.RFC3339)
	b := approve.V2Binding{ProjectID: project, SubjectType: "intent",
		SubjectID: intentID, SubjectDigest: digest, Scopes: []string{"implement"},
		ExpiresAt: expStr}
	exp, _ := time.Parse(time.RFC3339, expStr)
	proof := approve.MintProof(rec.ID, b.Fingerprint(), exp)
	good, _ := json.Marshal(map[string]any{"proof": proof, "decision": "denied", "approver": "owner-9"})
	resp2, err := http.Post(ts.URL+"/v1/approvals/"+tenant+"/"+rec.ID+"/fallback/complete",
		"application/json", strings.NewReader(string(good)))
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != 200 {
		t.Fatal("valid fallback proof refused")
	}
	st, _ := s.ApprovalStatus(context.Background(), tenant, rec.ID)
	if st.State != "denied" {
		t.Fatalf("status = %+v", st)
	}
}
