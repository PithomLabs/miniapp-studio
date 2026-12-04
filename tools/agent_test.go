package tools

import (
	"context"
	"strings"
	"sync"
	"testing"
)

// WU-MCP2 canonical agent-tool tests.
//
// T1 (no database): assignment-digest purity, agent identity shape,
// bound sanity. T2 (disposable run database via setupFakes, honest
// skip without TEST_DATABASE_URL): claim/lease/result lifecycle,
// fencing, redelivery, and adversarial denials.

// --- T1: pure, no database ---

func TestAgentAssignmentDigest(t *testing.T) {
	a := AgentAssignmentDigest("t1", "b1", "w-1", 1)
	b := AgentAssignmentDigest("t1", "b1", "w-1", 1)
	if a != b || !strings.HasPrefix(a, "sha256:") || len(a) != 7+64 {
		t.Fatalf("digest = %q", a)
	}
	// Every binding field distinguishes: tenant, build, agent, generation.
	for _, other := range []string{
		AgentAssignmentDigest("t2", "b1", "w-1", 1),
		AgentAssignmentDigest("t1", "b2", "w-1", 1),
		AgentAssignmentDigest("t1", "b1", "w-2", 1),
		AgentAssignmentDigest("t1", "b1", "w-1", 2),
	} {
		if other == a {
			t.Fatalf("digest collision: %q", other)
		}
	}
}

func TestValidAgentID(t *testing.T) {
	for _, ok := range []string{"w-1", "a", "AGENT_9.x-y", strings.Repeat("a", 128)} {
		if !ValidAgentID(ok) {
			t.Errorf("ValidAgentID(%q) = false", ok)
		}
	}
	for _, bad := range []string{"", "has space", "-lead", ".lead", "_lead", "semi;colon", "nul\x00", strings.Repeat("a", 129)} {
		if ValidAgentID(bad) {
			t.Errorf("ValidAgentID(%q) = true", bad)
		}
	}
}

func TestAgentBoundsSane(t *testing.T) {
	if AgentLeaseTTLSeconds <= 0 || AgentRetryAfterMS <= 0 || AgentRetryAfterMS > 60000 {
		t.Fatalf("lease/retry bounds = %d/%d", AgentLeaseTTLSeconds, AgentRetryAfterMS)
	}
	if AgentMaxProgressBytes <= 0 || AgentMaxSummaryBytes <= 0 || AgentMaxArtifacts <= 0 || AgentMaxAssignments <= 0 {
		t.Fatal("non-positive evidence bounds")
	}
}

// --- T2: disposable database ---

func agentClaim(t *testing.T, h harness, agent, key, cred string) map[string]any {
	t.Helper()
	return invoke(t, h, ToolAgentClaimNext, map[string]any{"agent_id": agent}, key, cred)
}

func TestAgentClaimRound(t *testing.T) {
	h := setupFakes(t)
	conv := createConversation(t, h, "ac-c", toolCredA)
	buildID, _ := createBuild(t, h, conv, "ac-b", toolCredA)
	got := agentClaim(t, h, "w-1", "ac-k", toolCredA)
	if got["assigned"] != true || got["build_id"] != buildID || got["conversation_id"] != conv {
		t.Fatalf("claim = %v", got)
	}
	gen, _ := got["generation"].(float64)
	if gen != 1 {
		t.Fatalf("generation = %v, want 1", got["generation"])
	}
	if got["assignment_digest"] != AgentAssignmentDigest(toolTenantA, buildID, "w-1", 1) {
		t.Fatalf("digest = %v", got["assignment_digest"])
	}
	if got["lease_expires_at"] == nil || got["application_id"] == nil {
		t.Fatalf("claim lacks lease/app: %v", got)
	}
	// Claimed builds run: provision requires assigned, so the gateway
	// path can no longer take this build.
	st := invoke(t, h, ToolBuildStatus, map[string]any{"build_id": buildID}, "ac-st", toolCredA)
	if st["status"] != buildRunning {
		t.Fatalf("status = %v, want running", st["status"])
	}
	var kind, sess string
	if err := h.owner.QueryRow(context.Background(),
		`SELECT agent_kind, agent_session_ref FROM studio.builds WHERE id = $1`, buildID).Scan(&kind, &sess); err != nil {
		t.Fatal(err)
	}
	if kind != AgentKindLocal || sess != "w-1" {
		t.Fatalf("marker = %q/%q", kind, sess)
	}
	// Second claim finds no work (the only build is held).
	again := agentClaim(t, h, "w-2", "ac-k2", toolCredA)
	if again["assigned"] != false || again["retry_after_ms"] != float64(AgentRetryAfterMS) {
		t.Fatalf("reclaim = %v", again)
	}
}

func TestAgentClaimNoWork(t *testing.T) {
	h := setupFakes(t)
	got := agentClaim(t, h, "w-1", "anw-k", toolCredA)
	if got["assigned"] != false || got["retry_after_ms"] != float64(AgentRetryAfterMS) {
		t.Fatalf("empty claim = %v", got)
	}
	if _, ok := got["build_id"]; ok {
		t.Fatalf("no-work claim names a build: %v", got)
	}
}

func TestAgentClaimSkipsGatewayOwned(t *testing.T) {
	h := setupFakes(t)
	conv := createConversation(t, h, "gw-c", toolCredA)
	gwBuild, _ := createBuild(t, h, conv, "gw-b1", toolCredA)
	localBuild, _ := createBuild(t, h, conv, "gw-b2", toolCredA)
	// Simulate a provisioned gateway build (provision writes exactly
	// these columns; the sender test-suite owns the provision path).
	if _, err := h.owner.Exec(context.Background(),
		`UPDATE studio.builds SET sprite_name = 'studio-bld-x', gateway_url = 'https://gw.invalid' WHERE id = $1`, gwBuild); err != nil {
		t.Fatal(err)
	}
	got := agentClaim(t, h, "w-1", "gw-k", toolCredA)
	if got["assigned"] != true || got["build_id"] != localBuild {
		t.Fatalf("claim skipped wrong build: %v", got)
	}
	// Only the gateway build remains: no local work.
	again := agentClaim(t, h, "w-2", "gw-k2", toolCredA)
	if again["assigned"] != false {
		t.Fatalf("gateway build claimed: %v", again)
	}
}

func TestAgentClaimSameKey(t *testing.T) {
	h := setupFakes(t)
	conv := createConversation(t, h, "sk-c", toolCredA)
	buildID, _ := createBuild(t, h, conv, "sk-b", toolCredA)
	first := agentClaim(t, h, "w-1", "sk-k", toolCredA)
	if first["assigned"] != true {
		t.Fatalf("claim = %v", first)
	}
	// Same key, same input: the recorded receipt replays verbatim
	// (no second claim, same build).
	replay, err := tryInvoke(t, h, ToolAgentClaimNext,
		map[string]any{"agent_id": "w-1"}, "sk-k", toolCredA)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if replay["build_id"] != buildID || replay["generation"] != first["generation"] {
		t.Fatalf("replay = %v, first = %v", replay, first)
	}
	// Same key, different agent: framework key conflict, never a
	// cross-agent receipt.
	_, err = tryInvoke(t, h, ToolAgentClaimNext,
		map[string]any{"agent_id": "w-2"}, "sk-k", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "idempotency-key-reuse") {
		t.Fatalf("cross-agent same-key err = %v", err)
	}
}

func TestAgentClaimSingleWinnerDistinctKeys(t *testing.T) {
	h := setupFakes(t)
	conv := createConversation(t, h, "swd-c", toolCredA)
	buildID, _ := createBuild(t, h, conv, "swd-b", toolCredA)
	const racers = 16
	var wg sync.WaitGroup
	type outcome struct {
		agent    string
		assigned bool
		build    string
		failed   bool
	}
	out := make(chan outcome, racers)
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			agent := "w-dist-" + string(rune('a'+i)) + string(rune('a'+i/26))
			got, err := tryInvoke(t, h, ToolAgentClaimNext,
				map[string]any{"agent_id": agent}, "swd-k-"+agent, toolCredA)
			if err != nil {
				out <- outcome{agent: agent, failed: true}
				return
			}
			build, _ := got["build_id"].(string)
			out <- outcome{agent: agent, assigned: got["assigned"] == true, build: build}
		}(i)
	}
	wg.Wait()
	close(out)
	winners := 0
	for o := range out {
		if o.failed {
			t.Fatalf("racer %s failed (single-winner must be error-free)", o.agent)
		}
		if o.assigned {
			winners++
			if o.build != buildID {
				t.Fatalf("winner %s claimed %q, want %q", o.agent, o.build, buildID)
			}
		}
	}
	if winners != 1 {
		t.Fatalf("winners = %d, want exactly 1", winners)
	}
}

func agentHeartbeat(t *testing.T, h harness, agent, build string, gen int64, key, cred string) map[string]any {
	t.Helper()
	return invoke(t, h, ToolAgentHeartbeat,
		map[string]any{"agent_id": agent, "build_id": build, "generation": gen}, key, cred)
}

func TestAgentHeartbeatCancelAck(t *testing.T) {
	h := setupFakes(t)
	conv := createConversation(t, h, "hc-c", toolCredA)
	buildID, _ := createBuild(t, h, conv, "hc-b", toolCredA)
	claim := agentClaim(t, h, "w-1", "hc-k", toolCredA)
	gen := int64(claim["generation"].(float64))
	// Healthy heartbeat: unfenced, no cancel, same generation.
	hb := agentHeartbeat(t, h, "w-1", buildID, gen, "hc-h1", toolCredA)
	if hb["fenced"] != false || hb["cancel"] != false || hb["terminal"] != false {
		t.Fatalf("heartbeat = %v", hb)
	}
	if hb["generation"] != float64(gen) || hb["build_status"] != buildRunning {
		t.Fatalf("heartbeat = %v", hb)
	}
	// Stranger heartbeats fence (and can never acquire).
	stranger, err := tryInvoke(t, h, ToolAgentHeartbeat,
		map[string]any{"agent_id": "w-2", "build_id": buildID, "generation": gen}, "hc-hs", toolCredA)
	if err != nil {
		t.Fatalf("stranger heartbeat errored: %v", err)
	}
	if stranger["fenced"] != true || stranger["cancel"] != true {
		t.Fatalf("stranger heartbeat = %v", stranger)
	}
	// Owner-issued cancel surfaces on the next heartbeat...
	invoke(t, h, ToolBuildCancel, map[string]any{"build_id": buildID}, "hc-x", toolCredA)
	hb2 := agentHeartbeat(t, h, "w-1", buildID, gen, "hc-h2", toolCredA)
	if hb2["fenced"] != false || hb2["cancel"] != true || hb2["terminal"] != true {
		t.Fatalf("post-cancel heartbeat = %v", hb2)
	}
	// ...and the holder acknowledges its own stop.
	ack := invoke(t, h, ToolAgentAckCancel,
		map[string]any{"agent_id": "w-1", "build_id": buildID}, "hc-a", toolCredA)
	if ack["acknowledged"] != true || ack["build_status"] != buildCancelled {
		t.Fatalf("ack = %v", ack)
	}
	// Ack evidence is in the event trail.
	var n int
	if err := h.owner.QueryRow(context.Background(),
		`SELECT count(*) FROM studio.events WHERE tenant_id = $1 AND build_id = $2 AND type = 'agent.cancelled_ack'`,
		toolTenantA, buildID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("ack events = %d, %v", n, err)
	}
}

func TestAgentAckDenials(t *testing.T) {
	h := setupFakes(t)
	conv := createConversation(t, h, "ad-c", toolCredA)
	buildID, _ := createBuild(t, h, conv, "ad-b", toolCredA)
	agentClaim(t, h, "w-1", "ad-k", toolCredA)
	// Ack before cancel: the build is not cancelled.
	err := invokeErr(t, h, ToolAgentAckCancel,
		mustJSON(t, map[string]any{"agent_id": "w-1", "build_id": buildID}), "ad-a1", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "not cancelled") {
		t.Fatalf("early ack err = %v", err)
	}
	invoke(t, h, ToolBuildCancel, map[string]any{"build_id": buildID}, "ad-x", toolCredA)
	// Cross-assignment ack: another agent's assignment is denied.
	err = invokeErr(t, h, ToolAgentAckCancel,
		mustJSON(t, map[string]any{"agent_id": "w-2", "build_id": buildID}), "ad-a2", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("cross-assignment ack err = %v", err)
	}
	// Cross-tenant ack: the foreign build is not found (no oracle).
	err = invokeErr(t, h, ToolAgentAckCancel,
		mustJSON(t, map[string]any{"agent_id": "w-1", "build_id": buildID}), "ad-a3", toolCredB)
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("cross-tenant ack err = %v", err)
	}
}

func agentProgress(t *testing.T, h harness, agent, build string, gen int64, body, key, cred string) map[string]any {
	t.Helper()
	return invoke(t, h, ToolAgentReportProgress,
		map[string]any{"agent_id": agent, "build_id": build, "generation": gen, "body": body}, key, cred)
}

func TestAgentProgressRound(t *testing.T) {
	h := setupFakes(t)
	conv := createConversation(t, h, "pr-c", toolCredA)
	buildID, _ := createBuild(t, h, conv, "pr-b", toolCredA)
	claim := agentClaim(t, h, "w-1", "pr-k", toolCredA)
	gen := int64(claim["generation"].(float64))
	got := agentProgress(t, h, "w-1", buildID, gen, "halfway there", "pr-p1", toolCredA)
	if got["recorded"] != true || got["duplicate"] != false || got["seq"] == nil {
		t.Fatalf("progress = %v", got)
	}
	// Client event ids dedup: same id, same body replays as duplicate.
	first := invoke(t, h, ToolAgentReportProgress, map[string]any{
		"agent_id": "w-1", "build_id": buildID, "generation": gen,
		"body": "step 1", "event_id": "pr-e1"}, "pr-p2", toolCredA)
	if first["duplicate"] != false {
		t.Fatalf("first = %v", first)
	}
	dup, err := tryInvoke(t, h, ToolAgentReportProgress, map[string]any{
		"agent_id": "w-1", "build_id": buildID, "generation": gen,
		"body": "step 1", "event_id": "pr-e1"}, "pr-p3", toolCredA)
	if err != nil || dup["duplicate"] != true {
		t.Fatalf("dup = %v, %v", dup, err)
	}
	// Wrong generation: denied, nothing recorded.
	err = invokeErr(t, h, ToolAgentReportProgress, mustJSON(t, map[string]any{
		"agent_id": "w-1", "build_id": buildID, "generation": gen + 1, "body": "stale"}), "pr-p4", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("wrong-gen progress err = %v", err)
	}
	// Oversize body refused before any write. The boundary schema
	// enforces the same 8192 bound as the code check, so the schema
	// error surfaces (the code check remains as defense in depth
	// for non-schema callers).
	var progressBefore int
	if err := h.owner.QueryRow(context.Background(),
		`SELECT count(*) FROM studio.events WHERE tenant_id = $1 AND build_id = $2 AND type = 'agent.progress'`,
		toolTenantA, buildID).Scan(&progressBefore); err != nil {
		t.Fatal(err)
	}
	err = invokeErr(t, h, ToolAgentReportProgress, mustJSON(t, map[string]any{
		"agent_id": "w-1", "build_id": buildID, "generation": gen,
		"body": strings.Repeat("x", AgentMaxProgressBytes+1)}), "pr-p5", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "invalid-input") {
		t.Fatalf("oversize progress err = %v", err)
	}
	var progressAfter int
	if err := h.owner.QueryRow(context.Background(),
		`SELECT count(*) FROM studio.events WHERE tenant_id = $1 AND build_id = $2 AND type = 'agent.progress'`,
		toolTenantA, buildID).Scan(&progressAfter); err != nil {
		t.Fatal(err)
	}
	if progressAfter != progressBefore {
		t.Fatalf("oversize progress wrote %d events, want 0 new", progressAfter-progressBefore)
	}
	// Secret spans are scrubbed at the write path, never persisted raw.
	span := "AKIAIOSFODNN7EXAMPLE"
	agentProgress(t, h, "w-1", buildID, gen, "key "+span+" leaked?", "pr-p6", toolCredA)
	var payload string
	if err := h.owner.QueryRow(context.Background(),
		`SELECT payload::text FROM studio.events WHERE tenant_id = $1 AND build_id = $2 AND type = 'agent.progress' ORDER BY received_at DESC LIMIT 1`,
		toolTenantA, buildID).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(payload, span) || !strings.Contains(payload, "[REDACTED]") {
		t.Fatalf("progress payload = %s", payload)
	}
}

func expireAgentLease(t *testing.T, h harness, tenant, build string) {
	t.Helper()
	if _, err := h.owner.Exec(context.Background(),
		`UPDATE studio.orch_leases SET expires_at = now() - interval '1 second'
		 WHERE tenant_id = $1 AND entity_kind = 'agent-assignment' AND entity_id = $2`,
		tenant, build); err != nil {
		t.Fatal(err)
	}
}

func TestAgentFencingReclaim(t *testing.T) {
	h := setupFakes(t)
	conv := createConversation(t, h, "fr-c", toolCredA)
	buildID, _ := createBuild(t, h, conv, "fr-b", toolCredA)
	claim := agentClaim(t, h, "w-old", "fr-k", toolCredA)
	gen1 := int64(claim["generation"].(float64))
	digest1, _ := claim["assignment_digest"].(string)
	expireAgentLease(t, h, toolTenantA, buildID)
	// Successor claims a higher generation over the expired lease.
	claim2 := agentClaim(t, h, "w-new", "fr-k2", toolCredA)
	if claim2["assigned"] != true || claim2["build_id"] != buildID {
		t.Fatalf("reclaim = %v", claim2)
	}
	gen2 := int64(claim2["generation"].(float64))
	if gen2 != gen1+1 {
		t.Fatalf("generations = %d then %d", gen1, gen2)
	}
	// The stale worker is fenced everywhere: heartbeat says stop...
	hb := agentHeartbeat(t, h, "w-old", buildID, gen1, "fr-h", toolCredA)
	if hb["fenced"] != true || hb["cancel"] != true {
		t.Fatalf("stale heartbeat = %v", hb)
	}
	// ...stale progress is denied...
	err := invokeErr(t, h, ToolAgentReportProgress, mustJSON(t, map[string]any{
		"agent_id": "w-old", "build_id": buildID, "generation": gen1, "body": "late"}), "fr-p", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("stale progress err = %v", err)
	}
	// ...and a stale first-time submit is rejected (wrong generation).
	digestOld := AgentAssignmentDigest(toolTenantA, buildID, "w-old", gen1)
	if digestOld != digest1 {
		t.Fatalf("digest drift: %q vs %q", digestOld, digest1)
	}
	err = invokeErr(t, h, ToolAgentSubmitResult, mustJSON(t, map[string]any{
		"agent_id": "w-old", "build_id": buildID, "generation": gen1,
		"digest": digestOld, "outcome": "completed"}), "fr-s", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("stale submit err = %v", err)
	}
	// The successor's writes work at the new generation.
	got := agentProgress(t, h, "w-new", buildID, gen2, "taken over", "fr-p2", toolCredA)
	if got["recorded"] != true {
		t.Fatalf("successor progress = %v", got)
	}
}

func TestAgentPostExpirySelfRenew(t *testing.T) {
	h := setupFakes(t)
	conv := createConversation(t, h, "sr-c", toolCredA)
	buildID, _ := createBuild(t, h, conv, "sr-b", toolCredA)
	claim := agentClaim(t, h, "w-1", "sr-k", toolCredA)
	gen1 := int64(claim["generation"].(float64))
	expireAgentLease(t, h, toolTenantA, buildID)
	// No successor claimed: the holder's heartbeat re-acquires at
	// epoch+1 and adopts the returned generation.
	hb := agentHeartbeat(t, h, "w-1", buildID, gen1, "sr-h", toolCredA)
	if hb["fenced"] != false {
		t.Fatalf("self-renew = %v", hb)
	}
	gen2 := int64(hb["generation"].(float64))
	if gen2 != gen1+1 {
		t.Fatalf("generations = %d then %d", gen1, gen2)
	}
	got := agentProgress(t, h, "w-1", buildID, gen2, "renewed", "sr-p", toolCredA)
	if got["recorded"] != true {
		t.Fatalf("post-renew progress = %v", got)
	}
}

func agentSubmit(t *testing.T, h harness, agent, build string, gen int64, digest, outcome, key, cred string) map[string]any {
	t.Helper()
	return invoke(t, h, ToolAgentSubmitResult, map[string]any{
		"agent_id": agent, "build_id": build, "generation": gen,
		"digest": digest, "outcome": outcome}, key, cred)
}

func TestAgentSubmitLifecycle(t *testing.T) {
	h := setupFakes(t)
	conv := createConversation(t, h, "sl-c", toolCredA)
	buildID, _ := createBuild(t, h, conv, "sl-b", toolCredA)
	claim := agentClaim(t, h, "w-1", "sl-k", toolCredA)
	gen := int64(claim["generation"].(float64))
	digest := AgentAssignmentDigest(toolTenantA, buildID, "w-1", gen)
	got := agentSubmit(t, h, "w-1", buildID, gen, digest, "completed", "sl-s", toolCredA)
	if got["recorded"] != true || got["transitioned"] != true || got["build_status"] != buildSucceeded {
		t.Fatalf("submit = %v", got)
	}
	if got["digest"] != digest || got["seq"] == nil {
		t.Fatalf("receipt = %v", got)
	}
	// The canonical intake persisted the terminal event + evidence.
	var typ string
	if err := h.owner.QueryRow(context.Background(),
		`SELECT type FROM studio.events WHERE tenant_id = $1 AND build_id = $2 AND type = 'agent.completed'`,
		toolTenantA, buildID).Scan(&typ); err != nil {
		t.Fatalf("terminal event: %v", err)
	}
	// Failed outcomes land failed through the same intake.
	conv2 := createConversation(t, h, "sl-c2", toolCredA)
	build2, _ := createBuild(t, h, conv2, "sl-b2", toolCredA)
	claim2 := agentClaim(t, h, "w-1", "sl-k2", toolCredA)
	gen2 := int64(claim2["generation"].(float64))
	got2 := agentSubmit(t, h, "w-1", build2, gen2,
		AgentAssignmentDigest(toolTenantA, build2, "w-1", gen2), "failed", "sl-s2", toolCredA)
	if got2["build_status"] != buildFailed {
		t.Fatalf("failed submit = %v", got2)
	}
}

func TestAgentSubmitRedelivery(t *testing.T) {
	h := setupFakes(t)
	conv := createConversation(t, h, "rd-c", toolCredA)
	buildID, _ := createBuild(t, h, conv, "rd-b", toolCredA)
	claim := agentClaim(t, h, "w-1", "rd-k", toolCredA)
	gen := int64(claim["generation"].(float64))
	digest := AgentAssignmentDigest(toolTenantA, buildID, "w-1", gen)
	input := map[string]any{
		"agent_id": "w-1", "build_id": buildID, "generation": gen,
		"digest": digest, "outcome": "completed", "summary": "done v1"}
	first := invoke(t, h, ToolAgentSubmitResult, input, "rd-s", toolCredA)
	if first["build_status"] != buildSucceeded {
		t.Fatalf("submit = %v", first)
	}
	// Exact duplicate AFTER lease expiry replays the original receipt
	// (framework replay: the handler never re-runs, so no second
	// transition and no stale-generation check applies).
	expireAgentLease(t, h, toolTenantA, buildID)
	replay, err := tryInvoke(t, h, ToolAgentSubmitResult, input, "rd-s", toolCredA)
	if err != nil {
		t.Fatalf("post-expiry replay: %v", err)
	}
	for _, k := range []string{"recorded", "transitioned", "build_status", "seq", "digest"} {
		if replay[k] != first[k] {
			t.Fatalf("replay[%s] = %v, first = %v", k, replay[k], first[k])
		}
	}
	// Same key, different digest: conflicting duplicate rejected...
	conflict := map[string]any{}
	for k, v := range input {
		conflict[k] = v
	}
	conflict["digest"] = "sha256:other"
	_, err = tryInvoke(t, h, ToolAgentSubmitResult, conflict, "rd-s", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "idempotency-key-reuse") {
		t.Fatalf("digest-conflict err = %v", err)
	}
	// ...and the conflict is audited server-side (framework
	// auditBestEffort records action invoke / outcome key-reuse).
	var n int
	if err := h.owner.QueryRow(context.Background(),
		`SELECT count(*) FROM app.audit_events
		 WHERE tenant_id = $1 AND tool = 'agent.submit_result' AND outcome = 'key-reuse'`,
		toolTenantA).Scan(&n); err != nil || n < 1 {
		t.Fatalf("key-reuse audits = %d, %v", n, err)
	}
	// Same key, different outcome: also a conflict, never a rewrite.
	conflict2 := map[string]any{}
	for k, v := range input {
		conflict2[k] = v
	}
	conflict2["outcome"] = "failed"
	_, err = tryInvoke(t, h, ToolAgentSubmitResult, conflict2, "rd-s", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "idempotency-key-reuse") {
		t.Fatalf("outcome-conflict err = %v", err)
	}
}

func TestAgentSubmitDenials(t *testing.T) {
	h := setupFakes(t)
	conv := createConversation(t, h, "sd-c", toolCredA)
	buildID, _ := createBuild(t, h, conv, "sd-b", toolCredA)
	claim := agentClaim(t, h, "w-1", "sd-k", toolCredA)
	gen := int64(claim["generation"].(float64))
	digest := AgentAssignmentDigest(toolTenantA, buildID, "w-1", gen)
	good := func() map[string]any {
		return map[string]any{
			"agent_id": "w-1", "build_id": buildID, "generation": gen,
			"digest": digest, "outcome": "completed"}
	}
	// Mismatched digest: denied.
	bad := good()
	bad["digest"] = "sha256:ffff"
	err := invokeErr(t, h, ToolAgentSubmitResult, mustJSON(t, bad), "sd-d", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("digest-mismatch err = %v", err)
	}
	// Wrong generation: denied.
	bad = good()
	bad["generation"] = gen + 1
	bad["digest"] = AgentAssignmentDigest(toolTenantA, buildID, "w-1", gen+1)
	err = invokeErr(t, h, ToolAgentSubmitResult, mustJSON(t, bad), "sd-g", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("wrong-gen err = %v", err)
	}
	// Wrong build (digest rebound so the digest gate passes): the
	// foreign id is not found — no existence oracle.
	bad = good()
	bad["build_id"] = "b-foreign"
	bad["digest"] = AgentAssignmentDigest(toolTenantA, "b-foreign", "w-1", gen)
	err = invokeErr(t, h, ToolAgentSubmitResult, mustJSON(t, bad), "sd-b", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("wrong-build err = %v", err)
	}
	// Another agent's assignment: denied (owner mismatch).
	bad = good()
	bad["agent_id"] = "w-2"
	bad["digest"] = AgentAssignmentDigest(toolTenantA, buildID, "w-2", gen)
	err = invokeErr(t, h, ToolAgentSubmitResult, mustJSON(t, bad), "sd-a", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("cross-assignment err = %v", err)
	}
	// Cross-tenant: not found.
	err = invokeErr(t, h, ToolAgentSubmitResult, mustJSON(t, good()), "sd-t", toolCredB)
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("cross-tenant err = %v", err)
	}
	// Cancelled build: rejected, never transitioned.
	invoke(t, h, ToolBuildCancel, map[string]any{"build_id": buildID}, "sd-x", toolCredA)
	err = invokeErr(t, h, ToolAgentSubmitResult, mustJSON(t, good()), "sd-c", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "cancelled") {
		t.Fatalf("cancelled-build err = %v", err)
	}
	// Oversize summary refused.
	conv2 := createConversation(t, h, "sd-c2", toolCredA)
	build2, _ := createBuild(t, h, conv2, "sd-b2", toolCredA)
	claim2 := agentClaim(t, h, "w-1", "sd-k2", toolCredA)
	gen2 := int64(claim2["generation"].(float64))
	bad = map[string]any{
		"agent_id": "w-1", "build_id": build2, "generation": gen2,
		"digest":  AgentAssignmentDigest(toolTenantA, build2, "w-1", gen2),
		"outcome": "completed", "summary": strings.Repeat("s", AgentMaxSummaryBytes+1)}
	err = invokeErr(t, h, ToolAgentSubmitResult, mustJSON(t, bad), "sd-o", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "invalid-input") {
		t.Fatalf("oversize-summary err = %v", err)
	}
	// Artifact manifest overflow refused.
	var arts []any
	for i := 0; i < AgentMaxArtifacts+1; i++ {
		arts = append(arts, map[string]any{"kind": "diff", "digest": "sha256:a"})
	}
	bad["summary"] = "ok"
	bad["artifacts"] = arts
	err = invokeErr(t, h, ToolAgentSubmitResult, mustJSON(t, bad), "sd-m", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "invalid-input") {
		t.Fatalf("artifact-overflow err = %v", err)
	}
	// Unknown outcome refused (no schema enum — the code check owns it).
	// Omit artifacts entirely: explicit null would fail schema type
	// validation before the outcome check (boundary order).
	delete(bad, "artifacts")
	bad["outcome"] = "merged"
	err = invokeErr(t, h, ToolAgentSubmitResult, mustJSON(t, bad), "sd-u", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "invalid arguments") {
		t.Fatalf("bad-outcome err = %v", err)
	}
	// All prior refusals left no partial state: a valid submit still succeeds.
	ok := map[string]any{
		"agent_id": "w-1", "build_id": build2, "generation": gen2,
		"digest":  AgentAssignmentDigest(toolTenantA, build2, "w-1", gen2),
		"outcome": "completed", "summary": "ok"}
	if _, err := tryInvoke(t, h, ToolAgentSubmitResult, ok, "sd-ok", toolCredA); err != nil {
		t.Fatalf("valid submit after refusals err = %v", err)
	}
}

func TestAgentAssignmentStatus(t *testing.T) {
	h := setupFakes(t)
	conv := createConversation(t, h, "as-c", toolCredA)
	buildID, _ := createBuild(t, h, conv, "as-b", toolCredA)
	claim := agentClaim(t, h, "w-1", "as-k", toolCredA)
	gen := int64(claim["generation"].(float64))
	// Single-build read echoes the assignment.
	one := invoke(t, h, ToolAgentAssignmentStatus,
		map[string]any{"agent_id": "w-1", "build_id": buildID}, "as-1", toolCredA)
	if one["build_id"] != buildID || one["conversation_id"] != conv ||
		one["generation"] != float64(gen) || one["build_status"] != buildRunning {
		t.Fatalf("status = %v", one)
	}
	// List read carries the same assignment.
	list := invoke(t, h, ToolAgentAssignmentStatus,
		map[string]any{"agent_id": "w-1"}, "as-l", toolCredA)
	items, _ := list["assignments"].([]any)
	if len(items) != 1 {
		t.Fatalf("assignments = %v", list)
	}
	entry, _ := items[0].(map[string]any)
	if entry["build_id"] != buildID || entry["cancel"] != false || entry["terminal"] != false {
		t.Fatalf("entry = %v", entry)
	}
	// Another agent sees nothing: empty list, denied single read.
	empty := invoke(t, h, ToolAgentAssignmentStatus,
		map[string]any{"agent_id": "w-2"}, "as-e", toolCredA)
	if items, _ := empty["assignments"].([]any); len(items) != 0 {
		t.Fatalf("foreign list = %v", empty)
	}
	err := invokeErr(t, h, ToolAgentAssignmentStatus, mustJSON(t, map[string]any{
		"agent_id": "w-2", "build_id": buildID}), "as-f", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("foreign single err = %v", err)
	}
	// Malformed identity refused.
	err = invokeErr(t, h, ToolAgentAssignmentStatus, mustJSON(t, map[string]any{
		"agent_id": "nope!"}), "as-m", toolCredA)
	if err == nil || !strings.Contains(err.Error(), "invalid agent") {
		t.Fatalf("bad-agent err = %v", err)
	}
}
