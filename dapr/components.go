// Package dapr records the Dapr applicability matrix as versioned
// component contracts (G1-09/B4, plan §7). Dapr here means CONCEPTS
// only — no runtime, sidecar, or mesh exists or is planned. Each
// adopted row names its Studio mapping, typed metadata, scope,
// lifecycle, failure semantics, and conformance binding. REJECT and
// DEFER rows record their rationale + revisit bar so the decision
// stays deliberate. This registry is a SECONDARY cross-reference:
// the §25 eight-area Capability catalog (G3-08) is primary —
// nothing here duplicates it (descriptors live with their owners,
// referenced by name, never redefined).
package dapr

// ContractVersion pins this registry. Any row addition, removal,
// verdict change, or mapping change amends the version with
// compatibility analysis (frozen by G1-05 alongside exports).
const ContractVersion = 1

// Verdict is one applicability outcome.
type Verdict string

const (
	// Adopt: the Studio mapping IS the component (full contract).
	Adopt Verdict = "adopt"
	// Adapt: Dapr-shaped need, Studio-native mechanism (contract
	// records the mapping + scoping rules, never a Dapr API).
	Adapt Verdict = "adapt"
	// Reject: explicitly out (rationale + revisit bar recorded;
	// absence enforced by the package freeze — no code exists).
	Reject Verdict = "reject"
	// Defer: no demonstrated cross-Miniapp need (rationale +
	// revisit bar; internal coverage noted where it exists).
	Defer Verdict = "defer"
)

// Field is one typed metadata-schema entry.
type Field struct {
	Name     string
	Type     string
	Required bool
	Meaning  string
}

// Component is one adopted/adapted/rejected/deferred contract row.
type Component struct {

	// Name is the Dapr component name (stable key).
	Name string
	// Verdict is adopt/adapt/reject/defer.
	Verdict Verdict
	// MapsTo names the canonical Studio implementation packages.
	MapsTo []string
	// Metadata is the typed metadata schema (empty for reject).
	Metadata []Field
	// Scope states role/app applicability.
	Scope string
	// Requires names required capabilities/grants (empty where none).
	Requires []string
	// Secrets states the opaque-ref rule for this row.
	Secrets string
	// Lifecycle states startup/drain/shutdown behavior.
	Lifecycle string
	// Health states readiness/liveness exposure.
	Health string
	// TimeoutRetry states deadline/retry/budget rules.
	TimeoutRetry string
	// Observability names telemetry/audit fields (never a ledger).
	Observability string
	// Failure states failure semantics + negatives.
	Failure string
	// Conformance names the proving suites (each must exist and
	// pass; G1-09 evidence cites observed verdicts).
	Conformance []string
	// Rationale records why (adopt/adapt mapping reason, reject/
	// defer bar + revisit condition).
	Rationale string
}

// All returns the 13 Dapr rows in matrix order (B4).
func All() []Component {
	return []Component{
		{
			Name: "service-invocation", Verdict: Adapt,
			MapsTo: []string{"sdk (run/sites/task)", "t1/httpbound", "t1/identity"},
			Metadata: []Field{
				{"target", "TargetRef{name, class, version}", true, "callee identity (never a URL string)"},
				{"tenant", "string", true, "calling tenant scope"},
				{"deadline_ms", "int64", true, "bounded cost per call"},
			},
			Scope:     "2b→2b typed calls; 2a proposes, never invokes directly",
			Requires:  []string{"grant on callee operation", "identity context (t1/identity)"},
			Secrets:   "no credentials in metadata; auth rides identity context",
			Lifecycle: "per-call, no retained state; server drains via t1/lifecycle",
			Health:    "callee readiness gates routing (t1/lifecycle Ready)",
			TimeoutRetry: "caller deadline mandatory; retries only idempotent-safe " +
				"(kernel/retry); budgets checked per try (G1-04)",
			Observability: "correlation ID + attempt/outcome evidence (t1/observe)",
			Failure:       "callee-down/timeout/denied map to typed errors; Unknown reconciles via Effect",
			Conformance:   []string{"sdk run/sites/task suites", "httpbound suite", "identity suite"},
			Rationale:     "explicit identity/tenant/scope/authz per call; G1 closes deadline/budget gaps (done: G1-04 gate)",
		},
		{
			Name: "pubsub", Verdict: Adapt,
			MapsTo: []string{"t1/river"},
			Metadata: []Field{
				{"queue", "QueueName", true, "River queue (no topic-mesh abstraction)"},
				{"unique", "UniqueOpts", false, "dedup key where exactly-once-enqueue matters"},
			},
			Scope:         "durable delivery inside one Miniapp (tenant-scoped queues)",
			Requires:      []string{"t1/river enqueue (tenant-verified) or a justified direct-insert site (G1-02 allowlist)"},
			Secrets:       "payloads carry refs, never raw secrets",
			Lifecycle:     "River-owned delivery/retries; workers drain via lifecycle",
			Health:        "queue depth via River APIs (diagnostic)",
			TimeoutRetry:  "River attempt policy + K7 budgets; poison messages dead-end, never loop silently",
			Observability: "job ID + attempts + tenant (t1/observe)",
			Failure:       "redelivery is at-least-once; consumers must be idempotent (K6)",
			Conformance:   []string{"t1/river suite", "G1-02 seam tests"},
			Rationale:     "reuse River; charter forbids a second queue. No outbox primitive exists post-G1-07 (removed, Effect owns dispatch).",
		},
		{
			Name: "workflow", Verdict: Adapt,
			MapsTo: []string{"runtime/execa", "runtime/execb", "t1/durable"},
			Metadata: []Field{
				{"flow", "FlowName", true, "durable flow identity"},
				{"record_id", "string?", false, "fan-out occurrence identity (absent = singleton)"},
			},
			Scope:         "Class B/C/D durable execution (one durable authority: Stage D split)",
			Requires:      []string{"fx/journal persistence", "River delivery (t1/river)"},
			Secrets:       "records reference credentials; values never persisted in flow state",
			Lifecycle:     "suspend/resume/redrive via durable runtime; version adoption explicit",
			Health:        "workflow staleness via sweeps (execb), not liveness probes",
			TimeoutRetry:  "per-step deadlines; K7 retry budgets; cancellation propagates",
			Observability: "turn/attempt/receipt evidence (fx + receipts)",
			Failure: "Unknown states hold for reconcile (never blind redispatch); " +
				"crash replays from journal",
			Conformance: []string{"fx suite", "execb suite", "execa suite", "t1/durable suite", "G1-01 dispatch battery"},
			Rationale:   "one durable authority, no new engine. DBOS-per-class legs stay matrix-future (G1-08 DEFER — no adapter, no code).",
		},
		{
			Name: "state", Verdict: Adapt,
			MapsTo: []string{"kernel/pgstore", "Miniapp-owned pgx stores"},
			Metadata: []Field{
				{"table", "qualified-name", true, "explicit table (no key/value abstraction)"},
				{"tenant_col", "column", true, "RLS tenant column"},
			},
			Scope:         "Role 2b only (durable authority); 2a/UI hold no state",
			Requires:      []string{"tenant RLS (ENABLED + FORCED)", "explicit transactions"},
			Secrets:       "credential columns forbidden; refs only (admit + review)",
			Lifecycle:     "migrations explicit + versioned; no auto-schema",
			Health:        "N/A (library; host health covers it)",
			TimeoutRetry:  "statement timeouts + bounded pools; no retry across transactions",
			Observability: "audit via K4/K8 layers (observe vs receipts)",
			Failure:       "constraint/serialization errors typed; callers handle explicitly",
			Conformance:   []string{"pgstore suite", "grants/broker suites (RLS)", "golden-schema proof"},
			Rationale:     "PG is the only state substrate (TB policy). No Dapr-style state API — it would hide transactions, RLS, and advisory locks the app must reason about.",
		},
		{
			Name: "bindings", Verdict: Adapt,
			MapsTo: []string{"connector/", "fly/connectors.go", "grants", "broker", "t1/providerkit"},
			Metadata: []Field{
				{"provider", "ProviderKey", true, "narrow provider contract identity"},
				{"scope", "ScopeKey", true, "credential/permission scope"},
				{"deadline_ms", "int64", true, "bounded outbound cost"},
			},
			Scope:         "outbound provider calls from 2b (model vs business split by type, G2 conformance)",
			Requires:      []string{"broker credential enrollment", "grant on capability scope", "providerkit boundary"},
			Secrets:       "opaque refs end-to-end; raw values only at the runtime boundary call",
			Lifecycle:     "per-call connections; no retained provider sessions in framework code",
			Health:        "provider health is diagnostic, never readiness",
			TimeoutRetry:  "per-call deadlines; idempotent-safe retries only; budgets gate sends",
			Observability: "provider + scope + outcome (never payloads with secrets)",
			Failure:       "provider errors typed by adapter; Unknown reconciles; budget exhaustion holds",
			Conformance:   []string{"connector suite", "fly suite", "grants/broker suites", "providerkit suite", "G1-04 budget legs"},
			Rationale:     "narrow provider contracts with scope/deadline/idempotency; typed service invocation + bindings are Layer 2 Capabilities (G1-11).",
		},
		{
			Name: "secrets", Verdict: Adapt,
			MapsTo: []string{"secrets/", "broker"},
			Metadata: []Field{
				{"ref", "SecretRef{name}", true, "opaque reference (never a value)"},
				{"dotenv", "path?", false, "local-only dotenv source"},
			},
			Scope:         "all roles consume refs; only approved runtime boundaries materialize values",
			Requires:      []string{"registry declaration (ValidName)", "0600 file modes where filed"},
			Secrets:       "this row IS the secrets rule: refs everywhere, values at one boundary",
			Lifecycle:     "rotation explicit per credential; no framework rotation daemon",
			Health:        "N/A",
			TimeoutRetry:  "N/A (no network calls in this path)",
			Observability: "access events reference names only (values never logged)",
			Failure:       "missing/unapproved ref fails closed; no fallback to ambient env",
			Conformance:   []string{"secrets suite", "broker suite", "redaction tests"},
			Rationale:     "opaque refs everywhere; raw values only at the approved runtime boundary. Never a Dapr secret-store component (no remote secret API for apps).",
		},
		{
			Name: "configuration", Verdict: Adopt,
			MapsTo: []string{"t1/config"},
			Metadata: []Field{
				{"field", "Field{name,type,default}", true, "typed config declaration"},
				{"snapshot", "Snapshot", true, "immutable validated load"},
			},
			Scope:         "all Miniapp code (THE Factor III implementation)",
			Requires:      []string{},
			Secrets:       "secret-typed fields resolve via refs, never inline values",
			Lifecycle:     "immutable load at boot; reload/rotation explicit (G2 closure)",
			Health:        "invalid config fails boot fast (fail-closed, never degraded-default silently)",
			TimeoutRetry:  "N/A (local load)",
			Observability: "effective config hash (values redacted)",
			Failure:       "validation errors name field + constraint",
			Conformance:   []string{"t1/config suite"},
			Rationale:     "typed, validated, immutable-load already exists. No remote-config component (Factor III: process env only).",
		},
		{
			Name: "resiliency", Verdict: Adapt,
			MapsTo: []string{"t1/resilience", "kernel/retry"},
			Metadata: []Field{
				{"breaker", "BreakerConfig", false, "circuit breaking where fallback exists"},
				{"bulkhead", "concurrency-bound", false, "isolation bound"},
				{"policy", "retry.Policy", false, "bounded retries (idempotent-safe only)"},
			},
			Scope:         "all call sites electively (policies explicit per call, never ambient)",
			Requires:      []string{},
			Secrets:       "N/A",
			Lifecycle:     "per-operation state; no retained cross-call policy daemon",
			Health:        "breaker state diagnostic (t1/observe)",
			TimeoutRetry:  "deadlines mandatory alongside retries; budgets bound total cost",
			Observability: "attempt counts + breaker transitions",
			Failure:       "open breaker fails fast with typed error; retry exhaustion surfaces last error + evidence",
			Conformance:   []string{"resilience suite", "retry suite", "fx K7 legs"},
			Rationale:     "matches Dapr resiliency structurally; G1 rule: no YAML-driven behavior without a schema (policies are typed code).",
		},
		{
			Name: "health", Verdict: Adopt,
			MapsTo: []string{"t1/lifecycle", "t1/httpbound"},
			Metadata: []Field{
				{"hook", "Hook{name}", false, "start/drain hook registration"},
			},
			Scope:         "every served Miniapp process (readiness/liveness are framework contracts LC-4/LC-5)",
			Requires:      []string{},
			Secrets:       "N/A",
			Lifecycle:     "Start→Ready→Drain via Manager; first-boot self-verify lands in G4 (explicit gap, not silent)",
			Health:        "this row IS health: Ready() gates claims; httpbound serves probes",
			TimeoutRetry:  "drain bound explicit per call",
			Observability: "lifecycle transitions logged",
			Failure:       "unready claims refuse; failed hooks fail boot fast",
			Conformance:   []string{"lifecycle suite", "httpbound suite"},
			Rationale:     "readiness/liveness + startup verification are framework contracts.",
		},
		{
			Name: "observability", Verdict: Adapt,
			MapsTo: []string{"t1/observe", "t1/evidence"},
			Metadata: []Field{
				{"span", "Span{name,correlation}", false, "diagnostic tracing unit"},
				{"event", "Event{kind,fields}", false, "structured diagnostic event"},
			},
			Scope:         "diagnostic only, all roles (never authorization, never a ledger)",
			Requires:      []string{},
			Secrets:       "telemetry must never carry secret values (refs/names only)",
			Lifecycle:     "process-scoped; exporters explicit",
			Health:        "N/A",
			TimeoutRetry:  "telemetry never blocks the operation path (drop or async)",
			Observability: "self-describing (this row)",
			Failure:       "telemetry failure degrades silently-but-counted (never fails operations)",
			Conformance:   []string{"observe suite", "evidence suite"},
			Rationale:     "K4 vs K8 layering: telemetry ≠ audit. OTel-compat stays a path (no premature OTel dependency).",
		},
		{
			Name: "identity", Verdict: Adapt,
			MapsTo: []string{"kernel(K1–K3)", "t1/identity", "t1/webauth"},
			Metadata: []Field{
				{"principal", "Principal{id,kind}", true, "explicit principal on every call"},
				{"tenant", "TenantID", true, "explicit tenancy"},
			},
			Scope:         "every call, every role (no ambient identity anywhere)",
			Requires:      []string{"K1 identity + K2 tenancy + K3 authz primitives"},
			Secrets:       "identity tokens are credentials (opaque, scoped, expirable)",
			Lifecycle:     "context propagation per call (t1/identity); webauth app-local human sessions",
			Health:        "N/A",
			TimeoutRetry:  "auth checks are local and fast; no retries on deny",
			Observability: "auth decisions audited (who/did/what/outcome)",
			Failure:       "missing/forged/expired identity denies closed; cross-tenant use denied",
			Conformance:   []string{"K1–K3 suites", "identity suite", "webauth suite", "fencing suite"},
			Rationale:     "explicit principals everywhere. webauth decoupled from server/ in G0 (verified G0-05).",
		},
		{
			Name: "jobs", Verdict: Adapt,
			MapsTo: []string{"t1/river"},
			Metadata: []Field{
				{"schedule", "PeriodicJob{spec}", true, "River-native periodic declaration"},
				{"queue", "QueueName", true, "target queue"},
			},
			Scope:         "NARROW: River-native periodic/scheduled jobs only, via t1/river",
			Requires:      []string{"t1/river client (fenced worker path for execution)"},
			Secrets:       "job args carry refs, never values",
			Lifecycle:     "River-owned scheduling; cancellation via job APIs",
			Health:        "schedule lag diagnostic",
			TimeoutRetry:  "River attempt policy; idempotent handlers required",
			Observability: "job ID + schedule + outcome",
			Failure:       "missed runs surface (no silent skip); handler Unknown reconciles",
			Conformance:   []string{"t1/river suite", "G1-02 seam tests"},
			Rationale:     "no scheduler by analogy; River's own scheduling is the ceiling. Calendars/fan-out orchestration = application concern on durable flows.",
		},
		{
			Name: "locks", Verdict: Adapt,
			MapsTo: []string{"kernel(K5–K8: minirun claims/fencing)"},
			Metadata: []Field{
				{"key", "idempotency.Key{tenant,ns,key}", true, "fenced identity"},
				{"ttl", "duration", true, "bounded lease (no eternal holds)"},
			},
			Scope:         "distributed coordination inside Miniapps (no lock service to operate)",
			Requires:      []string{"PG-backed or Memory idempotency store"},
			Secrets:       "N/A",
			Lifecycle:     "claim→renew→complete/fail/adopt per K6; stale holders fenced",
			Health:        "N/A",
			TimeoutRetry:  "TTL-bounded; renewal races fenced (errors.Is ErrFenced stands down)",
			Observability: "generation fencing events",
			Failure:       "stale generation stands down without recording; terminal writes refused (ErrAlreadyRecorded)",
			Conformance:   []string{"CheckFencedLeases (Memory + PG)", "G1-04 fencing battery"},
			Rationale:     "distributed coordination without a lock service. No Redlock, no separate lock API.",
		},
		{
			Name:        "actors",
			Verdict:     Reject,
			Rationale:   "no actor runtime; durable flows + idempotent effects cover virtual-actor use cases without a new programming model. Revisit only with cross-Miniapp evidence + ADR. Enforced by absence (freeze fails new packages).",
			Conformance: []string{"package-set freeze (G1-05)"},
			Requires:    []string{},
		},
		{
			Name:        "sidecar",
			Verdict:     Reject,
			Rationale:   "library framework; no extra process, no mTLS mesh to operate. Transport security = TLS + HMAC envelopes at the app boundary (existing pattern). Revisit only with cross-Miniapp evidence + ADR.",
			Conformance: []string{"package-set freeze (G1-05)"},
			Requires:    []string{},
		},
		{
			Name:        "conversation",
			Verdict:     Reject,
			Rationale:   "model invocation belongs to Role 2a via its Connector; a framework conversation API would centralize prompts and invite Role 2b absorption (charter §3.2). Framework provides Connector plumbing + t1/providerkit outbound boundary only. Revisit only with cross-Miniapp evidence + ADR.",
			Conformance: []string{"package-set freeze (G1-05)"},
			Requires:    []string{},
		},
		{
			Name:        "crypto",
			Verdict:     Defer,
			Rationale:   "broker/crypto.go covers KEK/envelope internally; a public crypto building block has no demonstrated cross-Miniapp need. Revisit post-v0.2.0 with evidence. Internal coverage stays internal (no public API).",
			Conformance: []string{"broker suite (internal coverage)"},
			Requires:    []string{},
		},
	}
}
