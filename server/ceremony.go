package server

// Human approval ceremony surface (plan2 V2P1-04, O1/ADR-0016).
// Localhost-only routes (loopback enforced per request, not
// just at listen time): the owner reviews Studio-derived
// facts and completes with a WebAuthn assertion, or via the
// documented companion fallback. Agents reach neither path:
// every completion requires either a verified assertion or a
// proof minted under the process-ephemeral HMAC secret.
//
// Enrollment has NO HTTP endpoint here (an unauthenticated
// enrollment hole would defeat the ceremony); owner
// enrollment is the deferred owner action, and tests use
// fixture credentials. Human-presence proof from a live
// ceremony is NOT claimed by automated tests.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/jackc/pgx/v5"
)

// requireLoopback refuses non-loopback callers (the ceremony
// is localhost-only even if the outer listener is not).
func requireLoopback(w http.ResponseWriter, r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if ip == nil || !ip.IsLoopback() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":"loopback only"}`))
		return false
	}
	return true
}

type ceremonyRequest struct {
	tenant       string
	id           string
	projectID    string
	subjectType  string
	subjectID    string
	digest       string
	scopes       []string
	state        string
	expiresAt    time.Time
	credentialID string
}

func (s *Server) loadCeremonyRequest(ctx context.Context, tenant, id string) (*ceremonyRequest, error) {
	var out ceremonyRequest
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT project_id, subject_type, subject_id, subject_digest, scopes, state, expires_at
			FROM studio.approval_requests WHERE tenant_id = $1 AND id = $2`,
			tenant, id).Scan(&out.projectID, &out.subjectType, &out.subjectID, &out.digest, &out.scopes, &out.state, &out.expiresAt)
	})
	if err != nil {
		return nil, fmt.Errorf("server: unknown approval request")
	}
	out.tenant, out.id = tenant, id
	return &out, nil
}

// handleApprovalPage renders the Studio-derived facts and a
// fresh WebAuthn challenge. Facts come from SOS rows; no
// agent prose is rendered anywhere on this page.
func (s *Server) handleApprovalPage(w http.ResponseWriter, r *http.Request) {
	if !requireLoopback(w, r) {
		return
	}
	if s.challenges == nil {
		writeCeremonyError(w, http.StatusServiceUnavailable, "ceremony unconfigured")
		return
	}
	tenant := r.PathValue("tenant")
	id := r.PathValue("id")
	req, err := s.loadCeremonyRequest(r.Context(), tenant, id)
	if err != nil {
		writeCeremonyError(w, http.StatusNotFound, "unknown approval")
		return
	}
	if req.state != "pending" {
		writeCeremonyError(w, http.StatusGone, "request already decided: "+req.state)
		return
	}
	now := time.Now().UTC()
	if !now.Before(req.expiresAt) {
		writeCeremonyError(w, http.StatusGone, "request expired")
		return
	}
	raw, key, err := s.challenges.Mint(id, now)
	if err != nil {
		writeCeremonyError(w, http.StatusInternalServerError, "challenge failure")
		return
	}
	var credIDs []string
	_ = store.InTenantTx(r.Context(), s.pool, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT credential_id FROM studio.webauthn_credentials WHERE tenant_id = $1`, tenant)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var cid string
			if err := rows.Scan(&cid); err != nil {
				return err
			}
			credIDs = append(credIDs, cid)
		}
		return rows.Err()
	})
	b := approve.V2Binding{
		ProjectID: req.projectID, SubjectType: req.subjectType,
		SubjectID: req.subjectID, SubjectDigest: req.digest,
		Scopes: req.scopes, ExpiresAt: req.expiresAt.UTC().Format(time.RFC3339),
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, ceremonyPage,
		html.EscapeString(req.projectID), html.EscapeString(req.subjectType),
		html.EscapeString(req.subjectID), html.EscapeString(req.digest),
		html.EscapeString(strings.Join(req.scopes, ", ")),
		html.EscapeString(b.Fingerprint()),
		html.EscapeString(req.expiresAt.UTC().Format(time.RFC3339)),
		html.EscapeString(key),
		base64.RawURLEncoding.EncodeToString(raw),
		html.EscapeString(strings.Join(credIDs, ",")),
		html.EscapeString(tenant), html.EscapeString(id),
	)
}

const ceremonyPage = `<!doctype html><html><head><meta charset="utf-8"><title>Studio approval</title></head><body>
<h1>Miniapp Studio approval</h1>
<p>Review these Studio-derived facts. Nothing below is agent prose.</p>
<dl><dt>project</dt><dd>%s</dd><dt>subject</dt><dd>%s %s</dd>
<dt>digest</dt><dd><code>%s</code></dd><dt>scopes</dt><dd>%s</dd>
<dt>fingerprint</dt><dd><code>%s</code></dd><dt>expires</dt><dd>%s</dd></dl>
<form id="f"><input type="hidden" id="ck" value="%s">
<input type="hidden" id="cr" value="%s"><input type="hidden" id="allow" value="%s">
<button type="button" onclick="approve('approved')">Approve with security key</button>
<button type="button" onclick="approve('denied')">Deny</button></form>
<pre id="out"></pre>
<script>
function b64u(b){return btoa(String.fromCharCode(...new Uint8Array(b))).replace(/\+/g,'-').replace(/\//g,'_').replace(/=+$/,'')}
function ub64(s){s=s.replace(/-/g,'+').replace(/_/g,'/');while(s.length%%4)s+='=';return Uint8Array.from(atob(s),c=>c.charCodeAt(0))}
async function approve(decision){
 const out=document.getElementById('out');
 try{
  const allow=document.getElementById('allow').value.split(',').filter(Boolean).map(id=>({type:'public-key',id:ub64(id)}));
  const cred=await navigator.credentials.get({publicKey:{challenge:ub64(document.getElementById('cr').value),allowCredentials:allow,userVerification:'preferred'}});
  const body={challenge_key:document.getElementById('ck').value,credential_id:b64u(cred.rawId),
   authenticator_data:b64u(cred.response.authenticatorData),client_data:b64u(cred.response.clientDataJSON),
   signature:b64u(cred.response.signature),decision:decision};
  const r=await fetch('/v1/approvals/%s/%s/complete',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
  out.textContent=await r.text();
 }catch(e){out.textContent='failed: '+e}
}
</script></body></html>`

// completeInput is the ceremony completion payload (all
// binary fields base64url, no padding).
type completeInput struct {
	ChallengeKey      string `json:"challenge_key"`
	CredentialID      string `json:"credential_id"`
	AuthenticatorData string `json:"authenticator_data"`
	ClientData        string `json:"client_data"`
	Signature         string `json:"signature"`
	Decision          string `json:"decision"`
	Approver          string `json:"approver"`
}

// handleApprovalComplete verifies one WebAuthn assertion and
// records the human decision. Scripted callers without a
// valid assertion fail at verification; nothing here trusts
// the network.
func (s *Server) handleApprovalComplete(w http.ResponseWriter, r *http.Request) {
	if !requireLoopback(w, r) {
		return
	}
	if s.challenges == nil {
		writeCeremonyError(w, http.StatusServiceUnavailable, "ceremony unconfigured")
		return
	}
	tenant := r.PathValue("tenant")
	id := r.PathValue("id")
	var in completeInput
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeCeremonyError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if in.Decision != "approved" && in.Decision != "denied" {
		writeCeremonyError(w, http.StatusBadRequest, "decision must be approved or denied")
		return
	}
	if in.Approver == "" {
		writeCeremonyError(w, http.StatusBadRequest, "approver required")
		return
	}
	authData, err1 := base64.RawURLEncoding.DecodeString(in.AuthenticatorData)
	clientData, err2 := base64.RawURLEncoding.DecodeString(in.ClientData)
	sig, err3 := base64.RawURLEncoding.DecodeString(in.Signature)
	if err1 != nil || err2 != nil || err3 != nil {
		writeCeremonyError(w, http.StatusBadRequest, "malformed assertion encoding")
		return
	}
	var cred approve.Credential
	var signCount int64
	err := store.InTenantTx(r.Context(), s.pool, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT credential_id, owner_binding, public_x, public_y, sign_count
			FROM studio.webauthn_credentials WHERE tenant_id = $1 AND credential_id = $2`,
			tenant, in.CredentialID).Scan(&cred.ID, &cred.Owner, &cred.X, &cred.Y, &signCount)
	})
	if err != nil {
		writeCeremonyError(w, http.StatusUnauthorized, "unknown credential")
		return
	}
	cred.SignCount = uint32(signCount)
	now := time.Now().UTC()
	advanced, err := s.challenges.Verify(now, in.ChallengeKey, cred, approve.Assertion{
		CredentialID: in.CredentialID, AuthData: authData, ClientData: clientData, Signature: sig,
	})
	if err != nil {
		writeCeremonyError(w, http.StatusUnauthorized, "assertion rejected")
		return
	}
	req, err := s.loadCeremonyRequest(r.Context(), tenant, id)
	if err != nil {
		writeCeremonyError(w, http.StatusNotFound, "unknown approval")
		return
	}
	b := approve.V2Binding{
		ProjectID: req.projectID, SubjectType: req.subjectType,
		SubjectID: req.subjectID, SubjectDigest: req.digest,
		Scopes: req.scopes, ExpiresAt: req.expiresAt.UTC().Format(time.RFC3339),
	}
	proof := approve.MintProof(id, b.Fingerprint(), req.expiresAt)
	if err := s.CompleteApproval(r.Context(), tenant, id, in.Decision, b, proof, in.Approver); err != nil {
		writeCeremonyError(w, http.StatusConflict, "completion refused")
		return
	}
	if err := store.InTenantTx(r.Context(), s.pool, tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE studio.webauthn_credentials SET sign_count = $3
			WHERE tenant_id = $1 AND credential_id = $2`, tenant, in.CredentialID, advanced)
		return err
	}); err != nil {
		// Decision already recorded; counter advance is
		// defense-in-depth (logged, not fatal).
		if s.logger != nil {
			s.logger.Warn("ceremony: sign_count advance failed", "detail", err.Error())
		}
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status":%q}`, in.Decision)
}

// handleApprovalFallbackComplete records a decision from the
// documented companion-device fallback. The companion service
// (deferred: pairing + delivery) mints the same HMAC proof
// after out-of-band confirmation; this endpoint only
// verifies. No minter exists server-side for fallback proofs,
// so nothing here manufactures presence.
func (s *Server) handleApprovalFallbackComplete(w http.ResponseWriter, r *http.Request) {
	if !requireLoopback(w, r) {
		return
	}
	tenant := r.PathValue("tenant")
	id := r.PathValue("id")
	var in struct {
		Proof    string `json:"proof"`
		Decision string `json:"decision"`
		Approver string `json:"approver"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4*1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeCeremonyError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if in.Decision != "approved" && in.Decision != "denied" {
		writeCeremonyError(w, http.StatusBadRequest, "decision must be approved or denied")
		return
	}
	if in.Approver == "" {
		writeCeremonyError(w, http.StatusBadRequest, "approver required")
		return
	}
	req, err := s.loadCeremonyRequest(r.Context(), tenant, id)
	if err != nil {
		writeCeremonyError(w, http.StatusNotFound, "unknown approval")
		return
	}
	b := approve.V2Binding{
		ProjectID: req.projectID, SubjectType: req.subjectType,
		SubjectID: req.subjectID, SubjectDigest: req.digest,
		Scopes: req.scopes, ExpiresAt: req.expiresAt.UTC().Format(time.RFC3339),
	}
	if err := s.CompleteApproval(r.Context(), tenant, id, in.Decision, b, in.Proof, in.Approver); err != nil {
		writeCeremonyError(w, http.StatusUnauthorized, "proof rejected")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status":%q}`, in.Decision)
}

func writeCeremonyError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = fmt.Fprintf(w, `{"error":%q}`, msg)
}
