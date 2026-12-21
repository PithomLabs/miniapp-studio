package operator

// PH4-11 evidence integrity: verify persisted K8 receipts against their own
// canonical digest, their K4 audit cross-link, their journal outcome and the
// attempt sequence, and scan exposed evidence for credential spans.
//
// Read-only and root-side of the kernel: kernel/ stays frozen. It detects
// UNILATERAL tampering (one row rewritten or deleted). A coordinated rewrite
// of receipt + audit + journal is NOT detectable with the current schema
// (kernel audit has no hash chain) and is documented as a residual, never
// claimed as tamper-proof.

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"

	"github.com/PithomLabs/miniapp-studio/secretspan"
)

// Finding kinds.
const (
	FindingTamper    = "tamper"
	FindingMalformed = "malformed"
	FindingLeak      = "leak"
)

// Finding is one integrity defect over exposed evidence.
type Finding struct {
	Effect  string `json:"effect"`
	Attempt int    `json:"attempt"`
	Kind    string `json:"kind"`
	Detail  string `json:"detail"`
}

func (f Finding) String() string {
	return fmt.Sprintf("%s %s attempt %d: %s", f.Kind, f.Effect, f.Attempt, f.Detail)
}

// Queryer is the read handle (pool or transaction).
type Queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// VerifyReceipts checks one tenant's receipts and returns defects in
// deterministic order (empty = verified). It never mutates.
func VerifyReceipts(ctx context.Context, db Queryer, tenant string) ([]Finding, error) {
	if tenant == "" {
		return nil, fmt.Errorf("operator: verify receipts requires a tenant")
	}
	var out []Finding
	add := func(effect string, attempt int, kind, detail string) {
		out = append(out, Finding{Effect: effect, Attempt: attempt, Kind: kind, Detail: detail})
	}

	// Journal truth per effect: state plus whether the UNKNOWN outcome was
	// resolved. A resolved effect legitimately has a terminal journal state
	// that differs from its last receipt (DoResolve writes no receipt).
	type effectState struct {
		state    string
		resolved string
	}
	effects := map[string]effectState{}
	erows, err := db.Query(ctx, `SELECT namespace, op, state, COALESCE(resolved_evidence,'')
FROM kernel_effects WHERE tenant = $1 ORDER BY namespace, op`, tenant)
	if err != nil {
		return nil, err
	}
	for erows.Next() {
		var ns, op, state, resolved string
		if err := erows.Scan(&ns, &op, &state, &resolved); err != nil {
			erows.Close()
			return nil, err
		}
		effects[ns+"/"+op] = effectState{state: state, resolved: resolved}
	}
	erows.Close()
	if err := erows.Err(); err != nil {
		return nil, err
	}

	// Audit digests and their correlations, so a receipt can be cross-linked.
	auditDigests := map[string]bool{}
	auditCorrelations := map[string]map[string]bool{}
	arows, err := db.Query(ctx, `SELECT COALESCE(digest,''), COALESCE(correlation_id,'')
FROM kernel_audit_events WHERE tenant = $1 AND action = 'effect.decided' ORDER BY id`, tenant)
	if err != nil {
		return nil, err
	}
	for arows.Next() {
		var digest, corr string
		if err := arows.Scan(&digest, &corr); err != nil {
			arows.Close()
			return nil, err
		}
		if digest == "" {
			continue
		}
		auditDigests[digest] = true
		if auditCorrelations[digest] == nil {
			auditCorrelations[digest] = map[string]bool{}
		}
		auditCorrelations[digest][corr] = true
	}
	arows.Close()
	if err := arows.Err(); err != nil {
		return nil, err
	}

	type effectSeen struct {
		lastAttempt int
		receipts    map[string]bool
	}
	seen := map[string]*effectSeen{}
	rrows, err := db.Query(ctx, `SELECT namespace, op, attempt, outcome, evidence::text,
 COALESCE(actor,''), COALESCE(digest,'') FROM kernel_receipts WHERE tenant = $1
ORDER BY namespace, op, attempt`, tenant)
	if err != nil {
		return nil, err
	}
	defer rrows.Close()
	for rrows.Next() {
		var ns, op, outcome, evidence, actor, digest string
		var attempt int
		if err := rrows.Scan(&ns, &op, &attempt, &outcome, &evidence, &actor, &digest); err != nil {
			return nil, err
		}
		effect := ns + "/" + op
		st := seen[effect]
		if st == nil {
			st = &effectSeen{receipts: map[string]bool{}}
			seen[effect] = st
		}
		if attempt != st.lastAttempt+1 {
			add(effect, attempt, FindingTamper,
				fmt.Sprintf("attempt sequence gap: previous %d", st.lastAttempt))
		}
		st.lastAttempt = attempt
		st.receipts[digest] = true

		// 1. Digest binds (tenant, namespace, op, attempt, outcome, evidence).
		var details map[string]string
		if err := json.Unmarshal([]byte(evidence), &details); err != nil {
			add(effect, attempt, FindingMalformed, "receipt evidence is not a string map")
			continue
		}
		plain, ok := details["evidence"]
		if !ok || len(details) != 1 {
			keys := make([]string, 0, len(details))
			for k := range details {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			add(effect, attempt, FindingMalformed,
				fmt.Sprintf("receipt evidence keys %v; cannot recompute the canonical digest", keys))
			continue
		}
		want := minirun.EffectDigest(journal.Key{Tenant: tenant, Namespace: ns, Key: op},
			attempt, outcome, plain)
		if digest == "" {
			add(effect, attempt, FindingTamper, "receipt digest missing")
		} else if digest != want {
			add(effect, attempt, FindingTamper, "receipt content does not match its digest")
		}
		// 2. Audit cross-link (same digest, same correlation).
		corr := idempotency.Join(tenant, ns, op, fmt.Sprintf("attempt-%d", attempt))
		if !auditDigests[digest] {
			add(effect, attempt, FindingTamper, "no K4 audit event cross-links this receipt digest")
		} else if !auditCorrelations[digest][corr] {
			add(effect, attempt, FindingTamper, "audit cross-link correlation does not match the receipt")
		}
		// 3. Secret spans in exposed evidence (never the value).
		if secretspan.MatchSecretSpan(plain) {
			add(effect, attempt, FindingLeak, "receipt evidence carries a credential-shaped span")
		}
		if secretspan.MatchSecretSpan(actor) {
			add(effect, attempt, FindingLeak, "receipt actor carries a credential-shaped span")
		}
	}
	if err := rrows.Err(); err != nil {
		return nil, err
	}

	// 4. Journal consistency: a terminal journal state must equal the last
	// recorded receipt outcome.
	effectNames := make([]string, 0, len(seen))
	for effect := range seen {
		effectNames = append(effectNames, effect)
	}
	sort.Strings(effectNames)
	for _, effect := range effectNames {
		st := seen[effect]
		es, ok := effects[effect]
		if !ok {
			add(effect, st.lastAttempt, FindingTamper, "receipt exists without a journal effect")
			continue
		}
		// A resolved UNKNOWN is legitimate: DoResolve transitions the journal
		// without appending a receipt. Its evidence is the resolved_evidence
		// column, not the last receipt outcome.
		if es.resolved != "" {
			continue
		}
		if es.state != string(journal.StateConfirmed) && es.state != string(journal.StateFailed) &&
			es.state != string(journal.StateUnknown) {
			continue
		}
		ns, op := splitEffect(effect)
		rows, err := db.Query(ctx, `SELECT outcome FROM kernel_receipts
WHERE tenant = $1 AND namespace = $2 AND op = $3 ORDER BY attempt DESC LIMIT 1`, tenant, ns, op)
		if err != nil {
			return nil, err
		}
		var lastOutcome string
		if rows.Next() {
			if err := rows.Scan(&lastOutcome); err != nil {
				rows.Close()
				return nil, err
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
		if lastOutcome != es.state {
			add(effect, st.lastAttempt, FindingTamper,
				fmt.Sprintf("journal state %s != last receipt outcome %s", es.state, lastOutcome))
		}
	}

	// 5. Orphan audit digests: a receipt deleted alone leaves its audit row.
	var orphans []string
	for digest := range auditDigests {
		found := false
		for _, st := range seen {
			if st.receipts[digest] {
				found = true
				break
			}
		}
		if !found {
			orphans = append(orphans, digest)
		}
	}
	sort.Strings(orphans)
	for _, digest := range orphans {
		add("", 0, FindingTamper, "audit digest "+digest+" has no receipt (receipt deleted?)")
	}
	return out, nil
}

// VerifyReceipts checks persisted K8 receipts for one tenant (read-only) and
// returns the findings. The operator role policy authorizes the action; the
// read itself never mutates.
func (o *Operator) VerifyReceipts(ctx context.Context, tenant, actor string) ([]Finding, error) {
	if err := o.authorize(ctx, actor, "verifyreceipts"); err != nil {
		return nil, err
	}
	findings, err := VerifyReceipts(ctx, o.pool, tenant)
	if err != nil {
		return nil, err
	}
	o.audit(ctx, tenant, actor, "verifyreceipts", "ok", tenant,
		map[string]string{"findings": fmt.Sprint(len(findings))})
	return findings, nil
}

// splitEffect splits "namespace/op".
func splitEffect(effect string) (string, string) {
	for i := 0; i < len(effect); i++ {
		if effect[i] == '/' {
			return effect[:i], effect[i+1:]
		}
	}
	return effect, ""
}
