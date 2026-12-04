package tools

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp/registry"
	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/orch"
)

// Canonical local-agent pull/dispatch tools (WU-MCP2, §4.2–4.3).
//
// These are canonical Studio service methods over EXISTING state: builds,
// orch leases (epoch fencing), and the append-only event/stream evidence
// trail. No new tables, no parallel queue, no approval logic. The MCP
// adapter delegates here through the invoke choke point; agent identity
// arrives server-injected (never caller-supplied at the MCP boundary)
// and every first-execution re-verifies the live lease.
//
// Framework idempotency carries the §4.2 redelivery contract: an exact
// retry (same key, same input) replays the recorded receipt without
// re-execution — including after lease expiry — while same-key
// different-input fails closed as a framework key conflict before any
// handler runs. The lease/generation/digest checks below therefore
// apply to FIRST executions only.

// Local-agent assignment over the build/lease state.
const (
	// AgentLeaseKind is the orch lease kind binding one build to its
	// claiming agent. The lease epoch IS the fencing generation.
	AgentLeaseKind = "agent-assignment"
	// AgentKindLocal marks builds claimed through the local-agent pull
	// path. Gateway-owned builds (provisioned sprite/gateway URL) never
	// carry it and are unclaimable through agent.claim_next.
	AgentKindLocal = "local-mcp"
	// AgentLeaseTTLSeconds bounds one claim/heartbeat window. Renewal
	// after expiry re-acquires at epoch+1; the worker adopts the
	// returned generation and stale-generation writes stay fenced.
	AgentLeaseTTLSeconds = 300
	// AgentRetryAfterMS is the bounded no-work backoff hint.
	AgentRetryAfterMS = 5000
	// AgentMaxProgressBytes bounds one progress body.
	AgentMaxProgressBytes = 8192
	// AgentMaxSummaryBytes bounds one result summary.
	AgentMaxSummaryBytes = 4096
	// AgentMaxArtifacts bounds one result manifest's top-level entries.
	// Per-entry/per-bundle bytes stay governed by the ingest path.
	AgentMaxArtifacts = 64
	// AgentMaxAssignments bounds one assignment listing.
	AgentMaxAssignments = 20
)

// evtAgentClaimed records a local claim in the build's event history.
// It is local-lifecycle evidence only: the ingest transition table
// treats unknown types as history, never as transitions.
const evtAgentClaimed = "agent.claimed"

// rxAgentID pins the server-registered agent identity charset. The MCP
// keys file enforces the same shape; the handler re-checks so a direct
// framework caller cannot smuggle control characters into evidence.
var rxAgentID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func checkAgentID(agent string) error {
	if !ValidAgentID(agent) {
		return fmt.Errorf("studio: invalid agent")
	}
	return nil
}

// ValidAgentID reports whether s is a well-formed registered agent
// identity. The MCP keys file enforces the same shape server-side.
func ValidAgentID(s string) bool { return rxAgentID.MatchString(s) }

// AgentAssignmentDigest binds (tenant, build, agent, generation) into
// the immutable assignment digest returned at claim. Pure: unit-tested
// without a database.
func AgentAssignmentDigest(tenant, buildID, agentID string, generation int64) string {
	sum := sha256.Sum256([]byte("mcp-assignment-v1|" + tenant + "|" + buildID + "|" +
		agentID + "|" + strconv.FormatInt(generation, 10)))
	return "sha256:" + hex.EncodeToString(sum[:])
}

type agentIdentity struct {
	AgentID string `json:"agent_id"`
}

func (in agentIdentity) check() error { return checkAgentID(in.AgentID) }

type agentBuildRef struct {
	AgentID string `json:"agent_id"`
	BuildID string `json:"build_id"`
}

func (in agentBuildRef) check() error {
	if err := checkAgentID(in.AgentID); err != nil {
		return err
	}
	if in.BuildID == "" || len(in.BuildID) > 128 {
		return errInvalidArguments()
	}
	return nil
}

// leaseOf loads the claiming lease for one build. Absent rows and
// foreign holders fail closed as denied: no existence oracle, no
// cross-assignment visibility.
func leaseOf(ctx context.Context, tx pgx.Tx, tenant, buildID, agent string) (orch.Lease, error) {
	var l orch.Lease
	err := tx.QueryRow(ctx,
		`SELECT owner, epoch, expires_at FROM studio.orch_leases
		 WHERE tenant_id = $1 AND entity_kind = $2 AND entity_id = $3`,
		tenant, AgentLeaseKind, buildID).Scan(&l.Owner, &l.Epoch, &l.ExpiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return orch.Lease{}, errLeaseDenied
		}
		return orch.Lease{}, dbErr(err, "")
	}
	if l.Owner != agent {
		return orch.Lease{}, errLeaseDenied
	}
	l.Tenant, l.Kind, l.ID = tenant, AgentLeaseKind, buildID
	return l, nil
}

// appendAgentEvent records one local-agent lifecycle event plus its
// stream row. Payloads are scrubbed before anything persists, mirroring
// the gateway intake's write-path sanitization. A repeated event_id
// acknowledges the duplicate without a second stream row.
func appendAgentEvent(ctx context.Context, tx pgx.Tx, tenant, buildID, convID, eventID, typ string, payload map[string]any) (seq int64, duplicate bool, err error) {
	scrubbed, ok := scrubValue(payload).(map[string]any)
	if !ok {
		return 0, false, fmt.Errorf("studio: encode event")
	}
	raw, err := json.Marshal(scrubbed)
	if err != nil {
		return 0, false, fmt.Errorf("studio: encode event: %w", err)
	}
	var inserted bool
	err = tx.QueryRow(ctx,
		`INSERT INTO studio.events (tenant_id, build_id, event_id, seq, type, payload)
		 VALUES ($1, $2, $3, 0, $4, $5)
		 ON CONFLICT (tenant_id, build_id, event_id) DO NOTHING
		 RETURNING true`,
		tenant, buildID, eventID, typ, json.RawMessage(raw)).Scan(&inserted)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, true, nil
		}
		return 0, false, dbErr(err, "")
	}
	seq, err = appendStream(ctx, tx, tenant, convID, "event", eventID, buildID)
	if err != nil {
		return 0, false, err
	}
	return seq, false, nil
}

// mintEventID mints one event identity for agent evidence rows.
func mintEventID(prefix string) (string, error) {
	id, err := randomID()
	if err != nil {
		return "", err
	}
	return prefix + id, nil
}

func checkEventID(eventID string) error {
	if eventID == "" {
		return nil
	}
	if len(eventID) > 128 || strings.ContainsRune(eventID, 0) {
		return errInvalidArguments()
	}
	return nil
}

// agentClaimNext atomically claims the next eligible local-agent build:
// a fresh assigned build (never provisioned — no sprite/gateway URL —
// and never locally claimed), or a running local build whose lease
// expired (or is missing) so a successor may adopt a higher generation
// (§4.3.6). Gateway-owned builds are unclaimable here by filter, as
// are gateway out-of-band runs (running without the local marker).
// Single-winner: the row lock serializes racers and losers skip to the
// next candidate; the mark, lease acquire, and lifecycle edge commit in
// one transaction. The lock targets ONLY the builds row (FOR UPDATE OF
// b): PostgreSQL forbids locking the nullable side of an outer join
// (0A000), so a bare FOR UPDATE over the leases LEFT JOIN is a hard
// error. No lease-row lock is needed: orch.Acquire's conditional
// upsert plus epoch fencing already serializes lease races, and the
// builds-row lock excludes concurrent claimants of the same build.
// Claimed builds run at running (not assigned): the
// gateway provision path requires assigned, so a claimed build cannot
// be provisioned out from under its agent, and the sender holds the
// queued assign on the missing URL without burning.
func (d Deps) agentClaimNext(ctx context.Context, call registry.ToolCall) (json.RawMessage, error) {
	tenant, err := tenantOf(call.TenantID)
	if err != nil {
		return nil, err
	}
	var in agentIdentity
	if err := decode(call.Input, &in); err != nil {
		return nil, err
	}
	if err := in.check(); err != nil {
		return nil, err
	}
	var buildID, convID, appID, status string
	err = call.Tx.QueryRow(ctx,
		`SELECT b.id, b.conversation_id, b.application_id, b.status
		 FROM studio.builds b LEFT JOIN studio.orch_leases l
		   ON l.tenant_id = b.tenant_id AND l.entity_kind = $2 AND l.entity_id = b.id
		 WHERE b.tenant_id = $1 AND b.sprite_name = '' AND b.gateway_url = ''
		   AND ((b.status = 'assigned' AND b.agent_kind = '')
		     OR (b.status = 'running' AND b.agent_kind = $3
		       AND (l.entity_id IS NULL OR l.expires_at <= now())))
		 ORDER BY b.created_at, b.id LIMIT 1 FOR UPDATE OF b SKIP LOCKED`,
		tenant, AgentLeaseKind, AgentKindLocal).Scan(&buildID, &convID, &appID, &status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return marshalMap(map[string]any{
				"assigned": false, "retry_after_ms": AgentRetryAfterMS,
			})
		}
		return nil, dbErr(err, "")
	}
	if _, err := call.Tx.Exec(ctx,
		`UPDATE studio.builds SET agent_kind = $1, agent_session_ref = $2, updated_at = now()
		 WHERE id = $3 AND tenant_id = $4`,
		AgentKindLocal, in.AgentID, buildID, tenant); err != nil {
		return nil, dbErr(err, "")
	}
	lease, err := orch.Acquire(ctx, call.Tx, tenant, AgentLeaseKind, buildID, in.AgentID, AgentLeaseTTLSeconds)
	if err != nil {
		if errors.Is(err, orch.ErrHeld) {
			return nil, fmt.Errorf("studio: unavailable")
		}
		return nil, dbErr(err, "")
	}
	if status == buildAssigned {
		if err := transitionBuild(ctx, call.Tx, tenant, buildID, buildRunning); err != nil {
			return nil, err
		}
	}
	eventID, err := mintEventID("mcp-claim-")
	if err != nil {
		return nil, err
	}
	if _, _, err := appendAgentEvent(ctx, call.Tx, tenant, buildID, convID, eventID, evtAgentClaimed,
		map[string]any{"agent": in.AgentID, "generation": lease.Epoch}); err != nil {
		return nil, err
	}
	return marshalMap(map[string]any{
		"assigned": true, "build_id": buildID, "conversation_id": convID,
		"application_id": appID, "generation": lease.Epoch,
		"assignment_digest": AgentAssignmentDigest(tenant, buildID, in.AgentID, lease.Epoch),
		"lease_expires_at":  lease.ExpiresAt.UTC().Format(time.RFC3339),
	})
}

type agentHeartbeatIn struct {
	AgentID    string `json:"agent_id"`
	BuildID    string `json:"build_id"`
	Generation int64  `json:"generation"`
}

// errLeaseDenied is the lease layer's fixed denial. Its text matches
// errDenied exactly; the sentinel identity lets heartbeat map a
// denial to fenced while operational faults (including a 42501,
// which dbErr also renders as "denied") propagate undisguised.
var errLeaseDenied = errors.New("studio: denied")

// agentHeartbeat renews the caller's assignment lease and reports the
// live cancel/terminal signal. Only the recorded holder may renew — a
// stranger's heartbeat can never acquire (adoption is claim_next's
// job) — so ownership is verified before the renew attempt.
// Same-owner renew is idempotent (expiry extends, epoch kept); a
// post-expiry renew re-acquires at epoch+1 and the worker adopts the
// returned generation. A fenced worker (lease held elsewhere) is told
// to stop: cancel true, no assignment detail. The input generation is
// advisory: the live generation is always returned and the worker
// adopts it; writes (progress/submit) enforce the exact epoch.
func (d Deps) agentHeartbeat(ctx context.Context, call registry.ToolCall) (json.RawMessage, error) {
	tenant, err := tenantOf(call.TenantID)
	if err != nil {
		return nil, err
	}
	var in agentHeartbeatIn
	if err := decode(call.Input, &in); err != nil {
		return nil, err
	}
	if err := checkAgentID(in.AgentID); err != nil {
		return nil, err
	}
	if in.BuildID == "" || len(in.BuildID) > 128 || in.Generation < 1 {
		return nil, errInvalidArguments()
	}
	b, err := requireBuild(ctx, call.Tx, tenant, in.BuildID, true)
	if err != nil {
		return nil, err
	}
	if _, err := leaseOf(ctx, call.Tx, tenant, in.BuildID, in.AgentID); err != nil {
		if !errors.Is(err, errLeaseDenied) {
			return nil, err
		}
		return marshalMap(map[string]any{"fenced": true, "cancel": true})
	}
	lease, err := orch.Acquire(ctx, call.Tx, tenant, AgentLeaseKind, in.BuildID, in.AgentID, AgentLeaseTTLSeconds)
	if err != nil {
		if errors.Is(err, orch.ErrHeld) {
			return marshalMap(map[string]any{"fenced": true, "cancel": true})
		}
		return nil, dbErr(err, "")
	}
	return marshalMap(map[string]any{
		"fenced": false, "build_id": in.BuildID, "generation": lease.Epoch,
		"assignment_digest": AgentAssignmentDigest(tenant, in.BuildID, in.AgentID, lease.Epoch),
		"lease_expires_at":  lease.ExpiresAt.UTC().Format(time.RFC3339),
		"build_status":      b.Status, "cancel": b.Status == buildCancelled,
		"terminal": TerminalBuild(b.Status),
	})
}

type agentProgressIn struct {
	AgentID    string `json:"agent_id"`
	BuildID    string `json:"build_id"`
	Generation int64  `json:"generation"`
	Body       string `json:"body"`
	EventID    string `json:"event_id"`
}

// agentReportProgress appends bounded, scrubbed, attributed progress
// evidence under the live lease. Generation-fenced: a stale or foreign
// generation is denied, never recorded. Progress never advances
// approvals or the build lifecycle.
func (d Deps) agentReportProgress(ctx context.Context, call registry.ToolCall) (json.RawMessage, error) {
	tenant, err := tenantOf(call.TenantID)
	if err != nil {
		return nil, err
	}
	var in agentProgressIn
	if err := decode(call.Input, &in); err != nil {
		return nil, err
	}
	if err := checkAgentID(in.AgentID); err != nil {
		return nil, err
	}
	if in.BuildID == "" || len(in.BuildID) > 128 || in.Generation < 1 {
		return nil, errInvalidArguments()
	}
	if len(in.Body) == 0 || len(in.Body) > AgentMaxProgressBytes {
		return nil, errInvalidArguments()
	}
	if err := checkEventID(in.EventID); err != nil {
		return nil, err
	}
	b, err := requireBuild(ctx, call.Tx, tenant, in.BuildID, true)
	if err != nil {
		return nil, err
	}
	lease, err := leaseOf(ctx, call.Tx, tenant, in.BuildID, in.AgentID)
	if err != nil {
		return nil, err
	}
	if lease.Epoch != in.Generation {
		return nil, errDenied()
	}
	if b.Status == buildCancelled {
		return nil, fmt.Errorf("studio: build cancelled")
	}
	if TerminalBuild(b.Status) {
		return nil, fmt.Errorf("studio: build is terminal")
	}
	eventID := in.EventID
	if eventID == "" {
		if eventID, err = mintEventID("mcp-progress-"); err != nil {
			return nil, err
		}
	}
	seq, duplicate, err := appendAgentEvent(ctx, call.Tx, tenant, in.BuildID, b.ConversationID,
		eventID, evtProgress, map[string]any{
			"agent": in.AgentID, "generation": in.Generation, "body": in.Body,
		})
	if err != nil {
		return nil, err
	}
	out := map[string]any{"recorded": true, "duplicate": duplicate, "build_status": b.Status}
	if !duplicate {
		out["seq"] = seq
	}
	return marshalMap(out)
}

type agentSubmitIn struct {
	AgentID    string `json:"agent_id"`
	BuildID    string `json:"build_id"`
	Generation int64  `json:"generation"`
	Digest     string `json:"digest"`
	Outcome    string `json:"outcome"`
	Summary    string `json:"summary"`
	Artifacts  []any  `json:"artifacts"`
	EventID    string `json:"event_id"`
}

// agentSubmitResult ingests one result through the EXISTING authenticated
// intake: after lease, generation, and digest verification it delegates
// to buildIngestEvent in the same transaction (same scrub, event,
// transition, and artifact path the gateway uses). The MCP adapter and
// the agent never write build lifecycle state directly; the canonical
// transition table inside the intake advances it.
//
// First-execution checks: wrong build, stale/wrong generation,
// mismatched digest, and cancelled/terminal builds are rejected.
// Redelivery rides the framework: the handler never re-runs for an
// exact key+input retry, so the original receipt replays verbatim even
// post-expiry; same key with different input is a framework conflict.
func (d Deps) agentSubmitResult(ctx context.Context, call registry.ToolCall) (json.RawMessage, error) {
	tenant, err := tenantOf(call.TenantID)
	if err != nil {
		return nil, err
	}
	var in agentSubmitIn
	if err := decode(call.Input, &in); err != nil {
		return nil, err
	}
	if err := checkAgentID(in.AgentID); err != nil {
		return nil, err
	}
	if in.BuildID == "" || len(in.BuildID) > 128 || in.Generation < 1 {
		return nil, errInvalidArguments()
	}
	if in.Outcome != "completed" && in.Outcome != "failed" {
		return nil, errInvalidArguments()
	}
	if len(in.Summary) > AgentMaxSummaryBytes || len(in.Artifacts) > AgentMaxArtifacts {
		return nil, errInvalidArguments()
	}
	if err := checkEventID(in.EventID); err != nil {
		return nil, err
	}
	// Existence before authorization detail (no-existence-oracle):
	// the tenant-scoped lookup runs first so foreign-or-missing
	// builds report not-found regardless of digest validity. A bad
	// digest on the caller's OWN visible build still denies below.
	// Lock order unchanged (build row, then lease row).
	b, err := requireBuild(ctx, call.Tx, tenant, in.BuildID, true)
	if err != nil {
		return nil, err
	}
	if in.Digest == "" || in.Digest != AgentAssignmentDigest(tenant, in.BuildID, in.AgentID, in.Generation) {
		return nil, errDenied()
	}
	lease, err := leaseOf(ctx, call.Tx, tenant, in.BuildID, in.AgentID)
	if err != nil {
		return nil, err
	}
	if lease.Epoch != in.Generation {
		return nil, errDenied()
	}
	if b.Status == buildCancelled {
		return nil, fmt.Errorf("studio: build cancelled")
	}
	if TerminalBuild(b.Status) {
		return nil, fmt.Errorf("studio: build is terminal")
	}
	eventID := in.EventID
	if eventID == "" {
		if eventID, err = mintEventID("mcp-submit-"); err != nil {
			return nil, err
		}
	}
	typ := evtCompleted
	if in.Outcome == "failed" {
		typ = evtFailed
	}
	payload := map[string]any{
		"agent": in.AgentID, "generation": in.Generation,
		"summary": in.Summary, "artifacts": in.Artifacts,
	}
	ingestRaw, err := json.Marshal(ingestIn{
		BuildID: in.BuildID, EventID: eventID, Type: typ, Payload: payload,
	})
	if err != nil {
		return nil, fmt.Errorf("studio: encode event: %w", err)
	}
	// Authenticated intake, same transaction: the lease/generation/
	// digest checks above are this path's authentication (the gateway
	// path's HMAC check lives in its HTTP handler instead). The intake
	// scrubs, records, transitions, and persists artifacts canonically.
	out, err := d.buildIngestEvent(ctx, registry.ToolCall{
		Context: call.Context, TenantID: tenant, Principal: call.Principal,
		Input: ingestRaw, Tx: call.Tx, InvocationID: call.InvocationID,
		EntityKey: call.EntityKey, EffectToken: call.EffectToken,
	})
	if err != nil {
		return nil, err
	}
	var receipt map[string]any
	if err := json.Unmarshal(out, &receipt); err != nil {
		return nil, fmt.Errorf("studio: encode: %w", err)
	}
	receipt["digest"] = in.Digest
	return marshalMap(receipt)
}

// agentAckCancel acknowledges cooperative stop for the caller's OWN
// cancelled assignment. Cross-assignment ack (lease held by another
// agent, or no lease at all) is denied without detail. Ack requires a
// cancelled build: it confirms quiescence after an Owner-issued cancel,
// it never issues one.
func (d Deps) agentAckCancel(ctx context.Context, call registry.ToolCall) (json.RawMessage, error) {
	tenant, err := tenantOf(call.TenantID)
	if err != nil {
		return nil, err
	}
	var in agentBuildRef
	if err := decode(call.Input, &in); err != nil {
		return nil, err
	}
	if err := in.check(); err != nil {
		return nil, err
	}
	b, err := requireBuild(ctx, call.Tx, tenant, in.BuildID, true)
	if err != nil {
		return nil, err
	}
	lease, err := leaseOf(ctx, call.Tx, tenant, in.BuildID, in.AgentID)
	if err != nil {
		return nil, err
	}
	if b.Status != buildCancelled {
		return nil, fmt.Errorf("studio: build is not cancelled")
	}
	eventID, err := mintEventID("mcp-ack-")
	if err != nil {
		return nil, err
	}
	seq, _, err := appendAgentEvent(ctx, call.Tx, tenant, in.BuildID, b.ConversationID,
		eventID, evtCancelledAck, map[string]any{
			"agent": in.AgentID, "generation": lease.Epoch,
		})
	if err != nil {
		return nil, err
	}
	return marshalMap(map[string]any{
		"acknowledged": true, "build_id": in.BuildID,
		"build_status": b.Status, "seq": seq,
	})
}

type agentStatusIn struct {
	AgentID string `json:"agent_id"`
	BuildID string `json:"build_id"`
}

// agentAssignmentStatus reads the caller's OWN assignment: one build
// when build_id names a lease the caller holds, else the bounded list
// of leases the caller holds (active and recently completed — terminal
// builds keep their rows; only a successor claim transfers one away).
// Foreign builds and foreign leases are denied identically.
func (d Deps) agentAssignmentStatus(ctx context.Context, call registry.ToolCall) (json.RawMessage, error) {
	tenant, err := tenantOf(call.TenantID)
	if err != nil {
		return nil, err
	}
	var in agentStatusIn
	if err := decode(call.Input, &in); err != nil {
		return nil, err
	}
	if err := checkAgentID(in.AgentID); err != nil {
		return nil, err
	}
	if len(in.BuildID) > 128 {
		return nil, errInvalidArguments()
	}
	if in.BuildID != "" {
		b, err := requireBuild(ctx, call.Tx, tenant, in.BuildID, false)
		if err != nil {
			return nil, err
		}
		lease, err := leaseOf(ctx, call.Tx, tenant, in.BuildID, in.AgentID)
		if err != nil {
			return nil, err
		}
		return marshalMap(map[string]any{
			"build_id": in.BuildID, "conversation_id": b.ConversationID,
			"application_id": b.ApplicationID, "generation": lease.Epoch,
			"assignment_digest": AgentAssignmentDigest(tenant, in.BuildID, in.AgentID, lease.Epoch),
			"lease_expires_at":  lease.ExpiresAt.UTC().Format(time.RFC3339),
			"build_status":      b.Status, "cancel": b.Status == buildCancelled,
			"terminal": TerminalBuild(b.Status),
		})
	}
	rows, err := call.Tx.Query(ctx,
		`SELECT l.entity_id, l.epoch, l.expires_at, b.conversation_id, b.application_id, b.status
		 FROM studio.orch_leases l JOIN studio.builds b
		   ON b.tenant_id = l.tenant_id AND b.id = l.entity_id
		 WHERE l.tenant_id = $1 AND l.entity_kind = $2 AND l.owner = $3
		 ORDER BY l.updated_at DESC LIMIT $4`,
		tenant, AgentLeaseKind, in.AgentID, AgentMaxAssignments)
	if err != nil {
		return nil, dbErr(err, "")
	}
	type assignment struct {
		BuildID   string
		Epoch     int64
		ExpiresAt time.Time
		ConvID    string
		AppID     string
		Status    string
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (assignment, error) {
		var a assignment
		err := row.Scan(&a.BuildID, &a.Epoch, &a.ExpiresAt, &a.ConvID, &a.AppID, &a.Status)
		return a, err
	})
	if err != nil {
		return nil, dbErr(err, "")
	}
	out := make([]map[string]any, 0, len(list))
	for _, a := range list {
		out = append(out, map[string]any{
			"build_id": a.BuildID, "conversation_id": a.ConvID,
			"application_id": a.AppID, "generation": a.Epoch,
			"assignment_digest": AgentAssignmentDigest(tenant, a.BuildID, in.AgentID, a.Epoch),
			"lease_expires_at":  a.ExpiresAt.UTC().Format(time.RFC3339),
			"build_status":      a.Status, "cancel": a.Status == buildCancelled,
			"terminal": TerminalBuild(a.Status),
		})
	}
	return marshalMap(map[string]any{"assignments": out})
}
