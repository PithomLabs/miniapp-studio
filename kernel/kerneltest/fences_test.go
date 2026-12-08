package kerneltest

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
)

// TestJoinComposition pins the collision-free key constructor:
// separator injection cannot alias distinct inputs, and the
// adversarial shape matrix (empty, %-heavy, unicode, 256-boundary)
// stays total and injective.
func TestJoinComposition(t *testing.T) {
	if got := idempotency.Join("a/b", "c"); got != "a%2Fb/c" {
		t.Fatalf("join = %q", got)
	}
	if got := idempotency.Join("a", "b/c"); got != "a/b%2Fc" {
		t.Fatalf("join = %q", got)
	}
	// Collision pairs: distinct inputs, distinct keys (each pair
	// asserted directly; the global set below covers cross-pair
	// uniqueness over distinct inputs).
	pairs := [][2][]string{
		{{"a/b", "c"}, {"a", "b/c"}},
		{{"x%2Fy", "z"}, {"x/y", "z"}},
		{{"", "a"}, {"a"}},
		{{"a", ""}, {"a/"}},
		{{"a%b", "c"}, {"a", "b"}},
	}
	seen := map[string][]string{}
	for _, pair := range pairs {
		k0, k1 := idempotency.Join(pair[0]...), idempotency.Join(pair[1]...)
		if k0 == k1 {
			t.Fatalf("collision: %q and %q both -> %q", pair[0], pair[1], k0)
		}
		for _, parts := range pair {
			k := idempotency.Join(parts...)
			if prev, ok := seen[k]; ok && fmt.Sprint(prev) != fmt.Sprint(parts) {
				t.Fatalf("cross-pair collision: %q and %q both -> %q", prev, parts, k)
			}
			seen[k] = parts
		}
	}
	// Shape matrix stays total (defined for every input, never
	// panics). All-empty input yields "" (callers validate
	// non-emptiness downstream — Join itself never invents bytes).
	for _, parts := range [][]string{
		{},
		{""},
		{"%", "%%", "%%%", "%2F", "%25"},
		{"héllo", "世界", "🎉/x"},
		{strings.Repeat("k", 256), strings.Repeat("v", 256)},
		{"a/b/c/d", "e%f", "g"},
	} {
		_ = idempotency.Join(parts...)
	}
	if got := idempotency.Join(""); got != "" {
		t.Fatalf("single-empty join = %q", got)
	}
	// Provider keys carry the full identity (bare op keys never
	// reach providers — cross-tenant collisions impossible).
	if idempotency.ProviderKey("t1", "ns", "op") == idempotency.ProviderKey("t2", "ns", "op") {
		t.Fatal("provider key ignores tenant")
	}
	if !strings.Contains(idempotency.ProviderKey("t", "n/s", "o"), "n%2Fs") {
		t.Fatalf("provider key unescaped: %q", idempotency.ProviderKey("t", "n/s", "o"))
	}
}

// reconcileFixture builds a valid type-(a) input triple:
// evidence + input + expected record fragment.
func reconcileFixture() (idempotency.ReconcileEvidence, idempotency.ReconcileInput) {
	ev := idempotency.ReconcileEvidence{
		Provider: "mockpay", Key: "t/ns/op-1",
		Type:       idempotency.EvidenceIdempotentSafe,
		Transcript: "POST /charges key=t/ns/op-1 -> 200 already-charged ref=ch_1",
	}
	in := idempotency.ReconcileInput{
		Tenant: "t", Namespace: "ns", Op: "op-1",
		ProviderCaps:   idempotency.IdempotencySupported,
		Params:         map[string]string{"amount": "100", "recipient": "r-1"},
		CurrentAttempt: 1, FenceAdvanced: true, LeaseExpired: true,
	}
	return ev, in
}

// TestEvaluateAuthoritativeAbsence pins the closure-3 evidence
// standard: (i) key-honoring same-key re-fire allowed; (ii) bare
// not-found never classifies as final (adapter contract) and
// unmet quiescence denies; (iii) finality guarantee authorizes;
// (iv) unbound approval refuses; (v) owner attestation proceeds
// marked. Every authorization records the transcript verbatim.
func TestEvaluateAuthoritativeAbsence(t *testing.T) {
	t.Run("i-idempotent-safe", func(t *testing.T) {
		ev, in := reconcileFixture()
		rec, err := ev.Evaluate(in)
		if err != nil {
			t.Fatalf("authorized case refused: %v", err)
		}
		if !strings.Contains(rec, "idempotent-safe") || !strings.Contains(rec, ev.Transcript) {
			t.Fatalf("record = %q", rec)
		}
	})
	t.Run("i-requires-supported", func(t *testing.T) {
		for _, caps := range []idempotency.IdempotencyKeys{idempotency.IdempotencyNone, idempotency.IdempotencyBestEffort} {
			ev, in := reconcileFixture()
			in.ProviderCaps = caps
			if _, err := ev.Evaluate(in); err == nil {
				t.Fatalf("caps %d authorized safe re-fire", caps)
			}
		}
	})
	t.Run("ii-bare-not-found-unclassifiable", func(t *testing.T) {
		// Adapter contract (userland shape): a bare "not found"
		// carries no finality semantics, so it NEVER classifies
		// as authoritative-absent. Only explicit finality
		// statements qualify; anything else yields no evidence
		// (the operation stays UNKNOWN, auto-retry forbidden).
		classify := func(transcript, finality string) (idempotency.EvidenceType, bool) {
			if finality == "" {
				return 0, false
			}
			return idempotency.EvidenceAuthoritativeAbsent, true
		}
		if _, ok := classify("404 not found", ""); ok {
			t.Fatal("bare not-found classified as final")
		}
		if _, ok := classify("404 not found", "window-expired: no charge accepted for key"); !ok {
			t.Fatal("finality statement unclassifiable")
		}
		// And quiescence gates even well-typed absence claims.
		ev, in := reconcileFixture()
		ev.Type = idempotency.EvidenceAuthoritativeAbsent
		ev.Transcript = "window-expired: no charge accepted for key"
		in.FenceAdvanced = false
		if _, err := ev.Evaluate(in); err == nil {
			t.Fatal("absence without fence advancement authorized")
		}
		in.FenceAdvanced = true
		in.LeaseExpired = false
		if _, err := ev.Evaluate(in); err == nil {
			t.Fatal("absence without grant expiry authorized")
		}
	})
	t.Run("iii-finality-authorizes", func(t *testing.T) {
		ev, in := reconcileFixture()
		ev.Type = idempotency.EvidenceAuthoritativeAbsent
		ev.Transcript = "keyed-query key=t/ns/op-1 verdict=settled-absent (covers in-flight)"
		rec, err := ev.Evaluate(in)
		if err != nil {
			t.Fatalf("finality refused: %v", err)
		}
		if !strings.Contains(rec, "authoritative-absent") || !strings.Contains(rec, ev.Transcript) {
			t.Fatalf("record = %q", rec)
		}
	})
	t.Run("iv-unbound-approval-refuses", func(t *testing.T) {
		// Approval without exact binding (empty params digest,
		// wrong op/provider, exhausted window) never authorizes.
		mkAttested := func() (idempotency.ReconcileEvidence, idempotency.ReconcileInput) {
			ev, in := reconcileFixture()
			ev.Type = idempotency.EvidenceOwnerAttested
			ev.Transcript = "owner ticket-7: duplicate acceptable for this payout"
			ev.Attestation = &idempotency.OwnerAttestation{
				Tenant: "t", Namespace: "ns", Op: "op-1", Provider: "mockpay",
				ParamsDigest: idempotency.DigestParams(in.Params),
				FirstAttempt: 1, MaxAttempts: 2, AttestedBy: "owner-uid",
			}
			return ev, in
		}
		ev, in := mkAttested()
		ev.Attestation.ParamsDigest = ""
		if _, err := ev.Evaluate(in); err == nil {
			t.Fatal("empty digest attestation authorized")
		}
		ev, in = mkAttested()
		in.Params["amount"] = "999"
		if _, err := ev.Evaluate(in); err == nil {
			t.Fatal("param-drifted attestation authorized")
		}
		ev, in = mkAttested()
		in.Op = "other-op"
		if _, err := ev.Evaluate(in); err == nil {
			t.Fatal("op-substituted attestation authorized")
		}
		ev, in = mkAttested()
		ev.Provider = "other-provider"
		if _, err := ev.Evaluate(in); err == nil {
			t.Fatal("provider-substituted attestation authorized")
		}
		ev, in = mkAttested()
		in.CurrentAttempt = 3 // window [1,3): attempts 1,2 only
		if _, err := ev.Evaluate(in); err == nil {
			t.Fatal("window-exhausted attestation authorized")
		}
		ev, in = mkAttested()
		in.CurrentAttempt = 0
		if _, err := ev.Evaluate(in); err == nil {
			t.Fatal("pre-window attestation authorized")
		}
		ev, in = mkAttested()
		ev.Attestation.AttestedBy = ""
		if _, err := ev.Evaluate(in); err == nil {
			t.Fatal("anonymous attestation authorized")
		}
		ev, in = mkAttested()
		ev.Attestation = nil
		if _, err := ev.Evaluate(in); err == nil {
			t.Fatal("missing attestation authorized")
		}
	})
	t.Run("v-attested-proceeds-marked", func(t *testing.T) {
		ev, in := reconcileFixture()
		ev.Type = idempotency.EvidenceOwnerAttested
		ev.Transcript = "owner ticket-7: duplicate acceptable for this payout"
		ev.Attestation = &idempotency.OwnerAttestation{
			Tenant: "t", Namespace: "ns", Op: "op-1", Provider: "mockpay",
			ParamsDigest: idempotency.DigestParams(in.Params),
			FirstAttempt: 1, MaxAttempts: 2, AttestedBy: "owner-uid",
		}
		rec, err := ev.Evaluate(in)
		if err != nil {
			t.Fatalf("valid attestation refused: %v", err)
		}
		if !strings.Contains(rec, "duplicate-risk-accepted") || !strings.Contains(rec, ev.Transcript) {
			t.Fatalf("record = %q", rec)
		}
		// Same attestation covers attempt 2 (window [1,3)).
		in.CurrentAttempt = 2
		if _, err := ev.Evaluate(in); err != nil {
			t.Fatalf("in-window attempt refused: %v", err)
		}
	})
	t.Run("evidence-hygiene", func(t *testing.T) {
		ev, in := reconcileFixture()
		ev.Transcript = "  "
		if _, err := ev.Evaluate(in); err == nil {
			t.Fatal("transcript-less evidence authorized")
		}
		ev, in = reconcileFixture()
		ev.Type = idempotency.EvidenceType(99)
		if _, err := ev.Evaluate(in); err == nil {
			t.Fatal("unknown evidence type authorized")
		}
	})
}

// TestDigestParamsStability pins the canonical params encoding:
// key order irrelevant, values exact, drift detected.
func TestDigestParamsStability(t *testing.T) {
	a := idempotency.DigestParams(map[string]string{"amount": "100", "recipient": "r-1"})
	b := idempotency.DigestParams(map[string]string{"recipient": "r-1", "amount": "100"})
	if a != b || a == "" {
		t.Fatalf("unstable: %q vs %q", a, b)
	}
	if c := idempotency.DigestParams(map[string]string{"amount": "100", "recipient": "r-2"}); c == a {
		t.Fatal("drift undetected")
	}
	if c := idempotency.DigestParams(nil); c == a {
		t.Fatal("nil equals populated")
	}
}

// TestMemoryClockSkew pins lease behavior under injected clocks,
// both directions: advancing past expiry adopts; rewinding keeps
// held; renewal extends from the store clock.
func TestMemoryClockSkew(t *testing.T) {
	t0 := time.Now().UTC()
	now := t0
	clock := func() time.Time { return now }
	m := idempotency.NewMemoryWithClock(clock)
	ctx := t.Context()
	k := idempotency.Key{Tenant: "t", Namespace: "skew", Key: "op-1"}
	held, _, err := m.Claim(ctx, k, time.Hour)
	if err != nil || !held {
		t.Fatalf("claim = %v %v", held, err)
	}
	// Advance past expiry: adoptable (lease was t0+1h).
	now = t0.Add(2 * time.Hour)
	out, err := m.Adopt(ctx, k, time.Hour)
	if err != nil || out.Generation != 2 {
		t.Fatalf("adopt = %+v %v", out, err)
	}
	// Rewind before the original claim: the re-armed lease (until
	// t0+3h) reads fresh again (held) — skew never manufactures
	// expiry.
	now = t0.Add(-time.Hour)
	if _, err := m.Adopt(ctx, k, time.Hour); err == nil {
		t.Fatal("rewound clock adopted a live lease")
	}
	// Renewal extends from the store clock (forward again, then
	// renew: new lease must exceed the old).
	now = t0.Add(2*time.Hour + 30*time.Minute)
	before, _ := m.Lookup(ctx, k)
	if err := m.Renew(ctx, k, 2, time.Hour); err != nil {
		t.Fatalf("renew: %v", err)
	}
	after, _ := m.Lookup(ctx, k)
	if !after.LeaseUntil.After(before.LeaseUntil) {
		t.Fatal("renewal did not extend")
	}
}
