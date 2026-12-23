package operator

// Budget reservation reconciliation (R-2): a crash or an UNKNOWN outcome
// can retain a pre-send hold with no settle/release path. These verbs are
// evidence-driven: they read the retained reservation plus its correlated
// kernel journal effect (the SAME K5 store the operator already holds) and
// mutate ONLY on proof.
//
//   - settle  needs effect CONFIRMED (the send applied)
//   - release needs effect FAILED (definitively not applied) or no attempt
//     row at all (nothing could have been sent)
//   - UNKNOWN always holds: quarantine is resolved first (Resolve with
//     evidence), never released blind
//
// Reservation ids are fx's `tenant/namespace/key/attempt-N/try-M`. The id's
// tenant MUST equal the trusted tenant (never a cross-tenant lookup). An
// unparseable id refuses every mutating verb and is reported as unknown by
// reconcile.

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/broker"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/pgutil"
)

// Budget reconciliation recommendations.
const (
	BudgetRecommendSettle  = "settle"
	BudgetRecommendRelease = "release"
	BudgetRecommendHold    = "hold"
	BudgetRecommendUnknown = "unknown"
)

// BudgetReconciliation is one retained reservation correlated with its
// kernel journal effect. It is a report only: reconcile never mutates.
type BudgetReconciliation struct {
	ReservationID  string    `json:"reservation_id"`
	Scope          string    `json:"scope"`
	AmountMinor    int64     `json:"amount_minor"`
	State          string    `json:"state"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	EffectState    string    `json:"effect_state,omitempty"`
	Attempts       int       `json:"attempts"`
	Attempt        int       `json:"attempt,omitempty"`
	Try            int       `json:"try,omitempty"`
	Recommendation string    `json:"recommendation"`
	Reason         string    `json:"reason,omitempty"`
}

// reservationRef is the parsed identity embedded in a reservation id.
// The namespace/key split is NOT self-delimiting (both may contain
// slashes), so every possible split is a candidate; correlation resolves
// against the journal and refuses on ambiguity.
type reservationRef struct {
	Candidates []reservationSite
	Attempt    int
	Try        int
}

// reservationSite is one namespace/key interpretation of a reservation id.
type reservationSite struct {
	Namespace string
	Key       string
}

// parseReservationID parses fx's tenant/namespace/key/attempt-N/try-M.
// The tenant segment MUST equal the trusted tenant. The middle segments
// are ambiguous by construction and are kept as every non-empty split.
func parseReservationID(tenant, reservationID string) (reservationRef, error) {
	var zero reservationRef
	if strings.TrimSpace(tenant) == "" {
		return zero, fmt.Errorf("operator: tenant required")
	}
	parts := strings.Split(reservationID, "/")
	if len(parts) < 5 {
		return zero, fmt.Errorf("operator: unparseable reservation id %q (want tenant/namespace/key/attempt-N/try-M)", reservationID)
	}
	if parts[0] != tenant {
		return zero, fmt.Errorf("operator: denied (reservation belongs to another tenant)")
	}
	try, err := parseReservationCounter(parts[len(parts)-1], "try-")
	if err != nil {
		return zero, fmt.Errorf("operator: unparseable reservation id %q: %w", reservationID, err)
	}
	attempt, err := parseReservationCounter(parts[len(parts)-2], "attempt-")
	if err != nil {
		return zero, fmt.Errorf("operator: unparseable reservation id %q: %w", reservationID, err)
	}
	middle := parts[1 : len(parts)-2]
	if len(middle) < 2 {
		return zero, fmt.Errorf("operator: unparseable reservation id %q (want namespace/key)", reservationID)
	}
	ref := reservationRef{Attempt: attempt, Try: try}
	for i := 1; i < len(middle); i++ {
		ns := strings.Join(middle[:i], "/")
		key := strings.Join(middle[i:], "/")
		if ns != "" && key != "" {
			ref.Candidates = append(ref.Candidates, reservationSite{Namespace: ns, Key: key})
		}
	}
	if len(ref.Candidates) == 0 {
		return zero, fmt.Errorf("operator: unparseable reservation id %q (want namespace/key)", reservationID)
	}
	return ref, nil
}

// parseReservationCounter parses the `<prefix>N` tail (N >= 1).
func parseReservationCounter(seg, prefix string) (int, error) {
	if !strings.HasPrefix(seg, prefix) {
		return 0, fmt.Errorf("segment %q lacks prefix %q", seg, prefix)
	}
	n, err := strconv.Atoi(strings.TrimPrefix(seg, prefix))
	if err != nil || n < 1 {
		return 0, fmt.Errorf("segment %q is not a positive number", seg)
	}
	return n, nil
}

// effectOf reads the reservation's correlated kernel journal effect through
// the operator's existing K5 store (never a second store). The id's split is
// ambiguous, so every candidate is looked up: zero matches means no effect,
// more than one is refused as ambiguous.
func (o *Operator) effectOf(ctx context.Context, tenant string, ref reservationRef) (journal.Effect, reservationSite, bool, error) {
	var found []journal.Effect
	var foundSite reservationSite
	for _, site := range ref.Candidates {
		eff, err := o.ks.Journal().Lookup(ctx, journal.Key{Tenant: tenant,
			Namespace: site.Namespace, Key: site.Key})
		if errors.Is(err, journal.ErrNoEffect) {
			continue
		}
		if err != nil {
			return journal.Effect{}, reservationSite{}, false, err
		}
		found = append(found, eff)
		foundSite = site
	}
	switch len(found) {
	case 0:
		return journal.Effect{}, reservationSite{}, false, nil
	case 1:
		return found[0], foundSite, true, nil
	default:
		return journal.Effect{}, reservationSite{}, false, fmt.Errorf("operator: reservation id resolves to %d journal effects; refusing (ambiguous)", len(found))
	}
}

// holdsForSite counts the retained and settled holds that resolve to one
// effect identity. It is the evidence that at most one hold per effect is
// ever settled (AR-01: two holds for one confirmed effect must not both
// charge).
func (o *Operator) holdsForSite(ctx context.Context, tenant string, site reservationSite) (reserved, settled int, err error) {
	rows, err := broker.ListReservations(ctx, o.pool, tenant, "")
	if err != nil {
		return 0, 0, err
	}
	for _, r := range rows {
		ref, perr := parseReservationID(tenant, r.ReservationID)
		if perr != nil {
			continue
		}
		_, s, found, lerr := o.effectOf(ctx, tenant, ref)
		if lerr != nil {
			return 0, 0, lerr
		}
		if !found || s != site {
			continue
		}
		switch r.State {
		case broker.ReservationReserved:
			reserved++
		case broker.ReservationSettled:
			settled++
		}
	}
	return reserved, settled, nil
}

// noSendProof reports whether no attempt was ever AUTHORIZED for the
// reservation identity. Attempt-authorization rows are written before a
// provider call; with none under any candidate split, no send could have
// happened. This is the only evidence that makes releasing an effect-less
// reservation safe.
func (o *Operator) noSendProof(ctx context.Context, tenant string, ref reservationRef) (bool, error) {
	// The authz table has FORCED RLS: a bare-pool read sees zero rows under
	// the NOBYPASSRLS application role and would conclude "no send" when a
	// send row exists. Arm the tenant exactly like every other read.
	noRows := true
	err := pgutil.InTenantTx(ctx, o.pool, tenant, func(tx pgx.Tx) error {
		for _, site := range ref.Candidates {
			var n int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM miniapp_effect_attempt_authz
WHERE tenant = $1 AND namespace = $2 AND op_key = $3`,
				tenant, site.Namespace, site.Key).Scan(&n); err != nil {
				return fmt.Errorf("operator: attempt-authorization lookup: %w", err)
			}
			if n > 0 {
				noRows = false
				return nil
			}
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	return noRows, nil
}

// recommendReservation maps the journal effect to the operator's next move.
// Absent or in-flight effects hold (never settle/release blind). A CONFIRMED
// effect settles only the hold of the attempt that confirmed it: an older
// retained hold for the same effect must never be settled too (AR-01).
func recommendReservation(eff journal.Effect, found bool, settledSibling bool, primary bool) (recommendation, reason string) {
	if !found {
		return BudgetRecommendHold, "no kernel journal effect (outcome unprovable)"
	}
	switch eff.State {
	case journal.StateConfirmed:
		switch {
		case settledSibling:
			return BudgetRecommendHold, "another hold for this effect is already settled (one settlement per effect)"
		case !primary:
			return BudgetRecommendHold, "duplicate retained hold for this effect; only one may settle"
		}
		return BudgetRecommendSettle, "effect CONFIRMED and no other hold for it is settled"
	case journal.StateFailed:
		return BudgetRecommendRelease, "effect FAILED (definitively not applied)"
	case journal.StateUnknown:
		return BudgetRecommendHold, "effect UNKNOWN (resolve with evidence first)"
	case journal.StateAttempting:
		return BudgetRecommendHold, "attempt in flight"
	case journal.StatePending:
		return BudgetRecommendHold, "effect not yet attempted"
	default:
		return BudgetRecommendUnknown, "unrecognized effect state " + eff.State
	}
}

// BudgetReconcile reports every retained ("reserved") reservation for the
// tenant with its journal effect state and recommendation. Read-only: no
// hold, budget row or journal entry is touched.
func (o *Operator) BudgetReconcile(ctx context.Context, tenant, actor string) ([]BudgetReconciliation, error) {
	if err := o.authorize(ctx, actor, "budgetreconcile"); err != nil {
		return nil, err
	}
	rows, err := broker.ListReservations(ctx, o.pool, tenant, broker.ReservationReserved)
	if err != nil {
		return nil, err
	}
	out := make([]BudgetReconciliation, 0, len(rows))
	// Resolve every hold, then apply the one-settlement-per-effect invariant:
	// the highest (attempt, try) hold is the primary candidate, and any
	// already-settled sibling blocks settlement entirely.
	type resolved struct {
		ref    reservationRef
		eff    journal.Effect
		site   reservationSite
		found  bool
		parsed bool
	}
	rs := make([]resolved, len(rows))
	sites := map[reservationSite]int{}
	maxRef := map[reservationSite]string{}
	for i, r := range rows {
		rs[i].ref, rs[i].parsed = reservationRef{}, false
		ref, perr := parseReservationID(tenant, r.ReservationID)
		if perr != nil {
			continue
		}
		rs[i].ref, rs[i].parsed = ref, true
		eff, site, found, lerr := o.effectOf(ctx, tenant, ref)
		if lerr != nil {
			return nil, fmt.Errorf("operator: budget reconcile %q: %w", r.ReservationID, lerr)
		}
		rs[i].eff, rs[i].site, rs[i].found = eff, site, found
		if found {
			sites[site]++
			id := fmt.Sprintf("%09d/%09d", ref.Attempt, ref.Try)
			if id > maxRef[site] {
				maxRef[site] = id
			}
		}
	}
	for i, r := range rows {
		rec := BudgetReconciliation{ReservationID: r.ReservationID, Scope: r.Scope,
			AmountMinor: r.AmountMinor, State: r.State,
			CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
		if !rs[i].parsed {
			rec.Recommendation, rec.Reason = BudgetRecommendUnknown, "unparseable reservation id"
			out = append(out, rec)
			continue
		}
		rec.Attempt, rec.Try = rs[i].ref.Attempt, rs[i].ref.Try
		if rs[i].found {
			rec.EffectState, rec.Attempts = rs[i].eff.State, rs[i].eff.Attempts
		}
		settledSibling := false
		if rs[i].found {
			_, settled, herr := o.holdsForSite(ctx, tenant, rs[i].site)
			if herr != nil {
				return nil, fmt.Errorf("operator: budget reconcile %q: %w", r.ReservationID, herr)
			}
			settledSibling = settled > 0
		}
		primary := rs[i].found && fmt.Sprintf("%09d/%09d", rs[i].ref.Attempt, rs[i].ref.Try) == maxRef[rs[i].site]
		rec.Recommendation, rec.Reason = recommendReservation(rs[i].eff, rs[i].found, settledSibling, primary)
		out = append(out, rec)
	}
	o.audit(ctx, tenant, actor, "budgetreconcile", "ok", tenant,
		map[string]string{"retained": strconv.Itoa(len(out))})
	return out, nil
}

// BudgetSettle converts one retained hold into spend with evidence. It
// requires the correlated effect to be CONFIRMED; the broker enforces
// actualMinor <= the held amount and exactly-once settlement.
func (o *Operator) BudgetSettle(ctx context.Context, tenant, actor, reservationID string, actualMinor int64, evidence string) error {
	if err := o.authorize(ctx, actor, "budgetsettle"); err != nil {
		o.audit(ctx, tenant, actor, "budgetsettle", "denied", reservationID, nil)
		return err
	}
	ref, err := parseReservationID(tenant, reservationID)
	if err != nil {
		o.audit(ctx, tenant, actor, "budgetsettle", "refused", reservationID, map[string]string{"error": err.Error()})
		return err
	}
	if strings.TrimSpace(evidence) == "" {
		o.audit(ctx, tenant, actor, "budgetsettle", "refused", reservationID, map[string]string{"error": "evidence required"})
		return fmt.Errorf("operator: budget settle requires evidence")
	}
	if actualMinor < 0 {
		o.audit(ctx, tenant, actor, "budgetsettle", "refused", reservationID, map[string]string{"error": "negative amount"})
		return fmt.Errorf("operator: budget settlement %d negative", actualMinor)
	}
	eff, site, found, err := o.effectOf(ctx, tenant, ref)
	if err != nil {
		o.audit(ctx, tenant, actor, "budgetsettle", "refused", reservationID, map[string]string{"error": err.Error()})
		return fmt.Errorf("operator: budget settle correlation: %w", err)
	}
	state := eff.State
	if !found {
		state = "absent"
	}
	if !found || eff.State != journal.StateConfirmed {
		o.audit(ctx, tenant, actor, "budgetsettle", "refused", reservationID,
			map[string]string{"effect": state, "evidence": evidence})
		return fmt.Errorf("operator: budget settle refused (effect state %s, want CONFIRMED)", state)
	}
	// A repeat settlement of THIS hold is an idempotent no-op, not a
	// sibling conflict: report it distinctly and change nothing.
	if row, exists, rerr := broker.GetReservation(ctx, o.pool, tenant, reservationID); rerr != nil {
		o.audit(ctx, tenant, actor, "budgetsettle", "refused", reservationID, map[string]string{"error": rerr.Error()})
		return fmt.Errorf("operator: budget settle: %w", rerr)
	} else if exists && row.State == broker.ReservationSettled {
		ek, eok := broker.EffectKey(reservationID)
		if !eok {
			o.audit(ctx, tenant, actor, "budgetsettle", "refused", reservationID, map[string]string{"error": "unparseable reservation identity"})
			return fmt.Errorf("operator: reservation identity %q has no effect key", reservationID)
		}
		res, serr := broker.SettleResultForEffect(ctx, o.pool, tenant, reservationID, ek, actualMinor)
		if serr != nil {
			o.audit(ctx, tenant, actor, "budgetsettle", "refused", reservationID, map[string]string{"error": serr.Error()})
			return fmt.Errorf("operator: budget settle: %w", serr)
		}
		o.audit(ctx, tenant, actor, "budgetsettle", "already-settled", reservationID,
			map[string]string{"effect": state, "actual": strconv.FormatInt(res.ActualMinor, 10), "evidence": evidence})
		return nil
	}
	// At most one hold per effect is ever settled: a second settlement would
	// charge the same provider send twice (AR-01).
	if _, settled, herr := o.holdsForSite(ctx, tenant, site); herr != nil {
		o.audit(ctx, tenant, actor, "budgetsettle", "refused", reservationID, map[string]string{"error": herr.Error()})
		return fmt.Errorf("operator: budget settle correlation: %w", herr)
	} else if settled > 0 {
		o.audit(ctx, tenant, actor, "budgetsettle", "refused", reservationID,
			map[string]string{"effect": state, "error": "another hold for this effect is already settled"})
		return fmt.Errorf("operator: budget settle refused (another hold for this effect is already settled; one settlement per effect)")
	}
	ek, eok := broker.EffectKey(reservationID)
	if !eok {
		return fmt.Errorf("operator: reservation identity %q has no effect key", reservationID)
	}
	res, err := broker.SettleResultForEffect(ctx, o.pool, tenant, reservationID, ek, actualMinor)
	if err != nil {
		o.audit(ctx, tenant, actor, "budgetsettle", "refused", reservationID,
			map[string]string{"effect": state, "error": err.Error()})
		return fmt.Errorf("operator: budget settle: %w", err)
	}
	if res.Already {
		// Idempotent no-op: never claim a settlement that did not happen.
		o.audit(ctx, tenant, actor, "budgetsettle", "already-settled", reservationID,
			map[string]string{"effect": state, "actual": strconv.FormatInt(res.ActualMinor, 10), "evidence": evidence})
		return nil
	}
	o.audit(ctx, tenant, actor, "budgetsettle", "ok", reservationID,
		map[string]string{"effect": state, "actual": strconv.FormatInt(actualMinor, 10), "evidence": evidence})
	return nil
}

// BudgetPreflight reports the legacy-data disposition for R25-01 (read-only):
// grandfathered settled rows, live holds, unparseable reservation ids and any
// duplicate effect identities. It never rewrites data.
func (o *Operator) BudgetPreflight(ctx context.Context, tenant, actor string) (broker.EffectIdentityPreflight, error) {
	var zero broker.EffectIdentityPreflight
	if err := o.authorize(ctx, actor, "budgetpreflight"); err != nil {
		return zero, err
	}
	rep, err := broker.PreflightEffectIdentity(ctx, o.pool, tenant)
	if err != nil {
		o.audit(ctx, tenant, actor, "budgetpreflight", "refused", tenant, map[string]string{"error": err.Error()})
		return zero, err
	}
	o.audit(ctx, tenant, actor, "budgetpreflight", "ok", tenant, map[string]string{
		"settled_legacy": strconv.FormatInt(rep.SettledLegacy, 10),
		"reserved":       strconv.FormatInt(rep.Reserved, 10),
		"unparseable":    strconv.FormatInt(rep.Unparseable, 10),
		"duplicates":     strconv.FormatInt(rep.DuplicateEffects, 10),
	})
	return rep, nil
}

// BudgetVoid releases a DUPLICATE hold for an effect that is already settled
// exactly once. It records no spend and refuses unless the correlated effect is
// CONFIRMED and exactly one other hold for it is settled. Evidence is required
// and audited. This is the recovery path for holds stranded by a crash/retry
// (R25-01), never a way to bypass a settlement.
func (o *Operator) BudgetVoid(ctx context.Context, tenant, actor, reservationID, evidence string) error {
	if err := o.authorize(ctx, actor, "budgetvoid"); err != nil {
		o.audit(ctx, tenant, actor, "budgetvoid", "denied", reservationID, nil)
		return err
	}
	ref, err := parseReservationID(tenant, reservationID)
	if err != nil {
		o.audit(ctx, tenant, actor, "budgetvoid", "refused", reservationID, map[string]string{"error": err.Error()})
		return err
	}
	if strings.TrimSpace(evidence) == "" {
		o.audit(ctx, tenant, actor, "budgetvoid", "refused", reservationID, map[string]string{"error": "evidence required"})
		return fmt.Errorf("operator: budget void requires evidence")
	}
	eff, site, found, err := o.effectOf(ctx, tenant, ref)
	if err != nil {
		o.audit(ctx, tenant, actor, "budgetvoid", "refused", reservationID, map[string]string{"error": err.Error()})
		return fmt.Errorf("operator: budget void correlation: %w", err)
	}
	state := eff.State
	if !found {
		state = "absent"
	}
	if !found || eff.State != journal.StateConfirmed {
		o.audit(ctx, tenant, actor, "budgetvoid", "refused", reservationID,
			map[string]string{"effect": state, "evidence": evidence})
		return fmt.Errorf("operator: budget void refused (effect state %s, want CONFIRMED)", state)
	}
	row, exists, rerr := broker.GetReservation(ctx, o.pool, tenant, reservationID)
	if rerr != nil || !exists {
		o.audit(ctx, tenant, actor, "budgetvoid", "refused", reservationID, map[string]string{"error": "unknown reservation"})
		return fmt.Errorf("operator: budget void: unknown reservation %q", reservationID)
	}
	if row.State != broker.ReservationReserved {
		o.audit(ctx, tenant, actor, "budgetvoid", "refused", reservationID,
			map[string]string{"effect": state, "error": "only a reserved duplicate can be voided (state " + row.State + ")"})
		return fmt.Errorf("operator: budget void refused (reservation is %s, want reserved)", row.State)
	}
	_, settled, herr := o.holdsForSite(ctx, tenant, site)
	if herr != nil {
		o.audit(ctx, tenant, actor, "budgetvoid", "refused", reservationID, map[string]string{"error": herr.Error()})
		return fmt.Errorf("operator: budget void correlation: %w", herr)
	}
	if settled != 1 {
		o.audit(ctx, tenant, actor, "budgetvoid", "refused", reservationID,
			map[string]string{"effect": state, "error": fmt.Sprintf("settled holds = %d, want exactly 1", settled)})
		return fmt.Errorf("operator: budget void refused (exactly one settled hold required, have %d)", settled)
	}
	rel, rerr := broker.ReleaseResult(ctx, o.pool, tenant, reservationID)
	if rerr != nil {
		o.audit(ctx, tenant, actor, "budgetvoid", "refused", reservationID, map[string]string{"error": rerr.Error()})
		return fmt.Errorf("operator: budget void: %w", rerr)
	}
	outcome := "ok"
	if rel.Already {
		outcome = "already-released" // a concurrent void won; never claim ours
	}
	o.audit(ctx, tenant, actor, "budgetvoid", outcome, reservationID,
		map[string]string{"effect": state, "evidence": evidence})
	return nil
}

// BudgetRelease returns one retained hold without spend. It requires the
// correlated effect to be FAILED (definitively not applied), or - when no
// effect row exists - proof that no attempt was ever authorized. An UNKNOWN
// effect is NEVER released: resolve it with evidence first.
func (o *Operator) BudgetRelease(ctx context.Context, tenant, actor, reservationID, evidence string) error {
	if err := o.authorize(ctx, actor, "budgetrelease"); err != nil {
		o.audit(ctx, tenant, actor, "budgetrelease", "denied", reservationID, nil)
		return err
	}
	ref, err := parseReservationID(tenant, reservationID)
	if err != nil {
		o.audit(ctx, tenant, actor, "budgetrelease", "refused", reservationID, map[string]string{"error": err.Error()})
		return err
	}
	if strings.TrimSpace(evidence) == "" {
		o.audit(ctx, tenant, actor, "budgetrelease", "refused", reservationID, map[string]string{"error": "evidence required"})
		return fmt.Errorf("operator: budget release requires evidence")
	}
	eff, _, found, err := o.effectOf(ctx, tenant, ref)
	if err != nil {
		o.audit(ctx, tenant, actor, "budgetrelease", "refused", reservationID, map[string]string{"error": err.Error()})
		return fmt.Errorf("operator: budget release correlation: %w", err)
	}
	state := eff.State
	if !found {
		state = "absent"
	}
	if found && eff.State == journal.StateUnknown {
		o.audit(ctx, tenant, actor, "budgetrelease", "refused", reservationID,
			map[string]string{"effect": state, "evidence": evidence})
		return fmt.Errorf("operator: budget release refused (effect UNKNOWN: resolve with evidence first)")
	}
	provableNoSend := found && eff.State == journal.StateFailed
	neverAttempted := !found || (eff.State == journal.StatePending && eff.Attempts == 0)
	if !provableNoSend {
		if !neverAttempted {
			o.audit(ctx, tenant, actor, "budgetrelease", "refused", reservationID,
				map[string]string{"effect": state, "evidence": evidence})
			return fmt.Errorf("operator: budget release refused (effect state %s; want FAILED or never attempted)", state)
		}
		// Absence of an effect row (or an unstarted one) is NOT proof that
		// nothing was sent: the reservation id is ambiguous and a send may
		// have been authorized. Attempt-authorization rows are the proof.
		noSend, perr := o.noSendProof(ctx, tenant, ref)
		if perr != nil {
			o.audit(ctx, tenant, actor, "budgetrelease", "refused", reservationID, map[string]string{"error": perr.Error()})
			return perr
		}
		if !noSend {
			o.audit(ctx, tenant, actor, "budgetrelease", "refused", reservationID,
				map[string]string{"effect": state, "evidence": evidence, "reason": "attempt authorized but effect absent"})
			return fmt.Errorf("operator: budget release refused (no effect row but an attempt was authorized; resolve the outcome first)")
		}
	}
	res, err := broker.ReleaseResult(ctx, o.pool, tenant, reservationID)
	if err != nil {
		o.audit(ctx, tenant, actor, "budgetrelease", "refused", reservationID,
			map[string]string{"effect": state, "error": err.Error()})
		return fmt.Errorf("operator: budget release: %w", err)
	}
	if res.Already {
		o.audit(ctx, tenant, actor, "budgetrelease", "already-released", reservationID,
			map[string]string{"effect": state, "evidence": evidence})
		return nil
	}
	o.audit(ctx, tenant, actor, "budgetrelease", "ok", reservationID,
		map[string]string{"effect": state, "evidence": evidence})
	return nil
}
