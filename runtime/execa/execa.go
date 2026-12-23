// Package execa is the Miniapp-side Class A runtime (plan AP1-A-01,
// v3 §2.1/§5.1/§17): engine-owned transactions for Query/Command.
// It runs IN the Miniapp process (the data plane), composed over
// frozen K1/K2/K3 + pgx. No second authority: identity, authz,
// and the database do what they have always done; this package
// owns ONLY the v3 wiring (tx shape, permission mapping, KeyedBy
// placement, dedup record, bound enforcement, taxonomy).
//
// Lock ordering (global, deadlock-free by construction — each
// invocation holds at most one lock of each kind, always in this
// order): BEGIN → tenant GUC + timeouts (engine setup) →
// identity advisory lock (Command same-key serialization,
// engine-internal) → aggregate advisory lock (KeyedBy; the first
// APPLICATION-VISIBLE op per v3 §4.6) → business reads/writes.
// Single-lock-per-kind means no wait cycle can form.
package execa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/identity"
	"github.com/PithomLabs/miniapp-studio/pgutil"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/agglock"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/ids"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/pgxadapt"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/tenantctx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

// Outcome taxonomy (v3 §19: definite errors only, never UNKNOWN/
// fencing/cursor internals to business code). Handler errors pass
// through as the definite business result, EXCEPT bound-triggered
// failures, which normalize to ErrTimeout (mapHandlerErr).
var (
	ErrDenied      = errors.New("execa: denied")
	ErrConflict    = errors.New("execa: same key with conflicting input")
	ErrTimeout     = errors.New("execa: transaction bound exceeded")
	ErrUnavailable = errors.New("execa: store unavailable")
	ErrInternal    = errors.New("execa: internal wiring error")
)

// QueryHandler is Miniapp Query logic: read-only, no effects.
type QueryHandler[I, O any] func(ctx sdk.Reader, in I) (O, error)

// CommandHandler is Miniapp Command logic: one atomic transaction.
type CommandHandler[I, O any] func(ctx sdk.Writer, in I) (O, error)

// QueryOp binds a registered Query to its spec + handler.
type QueryOp[I, O any] struct {
	Ref     sdk.SyncOperationRef[I]
	Spec    sdk.Spec[I]
	Handler QueryHandler[I, O]
}

// CommandOp binds a registered Command to its spec + handler.
// The Spec SHOULD be the same literal passed to sdk.Command;
// the executor re-verifies it against the registry (fail-closed
// on mismatch — a hand-built spec never widens authority).
type CommandOp[I, O any] struct {
	Ref     sdk.SyncOperationRef[I]
	Spec    sdk.Spec[I]
	Handler CommandHandler[I, O]
	// ApprovalBinding names the durable approval record and the exact
	// business revision it must authorize. Required when the Executor has
	// an ApprovalPolicy: the executor fails closed rather than executing an
	// unapproved consequential write.
	ApprovalBinding func(I) ApprovalBinding
}

// ApprovalBinding is the caller-declared approval identity for one command.
type ApprovalBinding struct {
	ID       string
	Revision uint64
}

// Tenant identity rides t1/identity (K1-anchored ambient identity),
// installed at every trusted ingress/worker boundary. There is
// exactly ONE tenant channel: policies (notably the reference
// GrantStore) read identity.FromContext and deny on absence.
// Miniapp code can read its tenant via TenantFromContext but can
// never install one (no setter is exposed to handlers — the
// writer/reader contexts are executor-built).

// TenantFromContext returns the executor-installed tenant (""
// before ingress resolution — policies must deny on empty).
func TenantFromContext(ctx context.Context) string {
	tenant, _ := tenantctx.Resolve(ctx)
	return tenant
}

// installIdentity attaches the trusted ingress identity. Callers
// pass values they verified (ingress tenant/principal args,
// intake-verified worker args, static trigger bindings) — never
// handler input, never raw job strings.
func installIdentity(ctx context.Context, tenant, principal string) context.Context {
	return tenantctx.Install(ctx, tenant, principal)
}

// Config wires an Executor. Pool is the Miniapp database pool;
// Pol is the R12-validated runtime profile; Auth is the Miniapp's
// K3 policy (static table or store-backed — userland-owned);
// App is the validated sdk registry (dup-checked at build);
// River is the delivery client (optional: nil executors run
// Commands fine but refuse Start with ErrInternal); Deliver
// builds the per-tx signal-delivery hook (optional: nil leaves
// Writers delivery-unbound — Deliver panics loudly).
type Config struct {
	Pool    *pgxpool.Pool
	Pol     policy.Profile
	Auth    authz.Policy
	App     *sdk.App
	River   *river.Client[pgx.Tx]
	Deliver func(tx pgx.Tx, tenant, principal string) sdk.DeliverHook
	// Business is an optional domain-authorization extension. It runs after
	// the canonical K3 check (and strength requirement) and before the
	// approval consume and handler, on the executor's own transaction. It can
	// only deny; canonical grants remain the authority.
	Domain sdk.DomainAuthorizer
	// Refusals persists canonical refusal receipts for a denied domain
	// decision, in its own transaction after the business tx rolled back.
	// Required when Domain is bound.
	Refusals sdk.RefusalRecorder
	// Approval is an optional Class A approval policy. When set, every new
	// Command must present an approval reference and the policy must
	// validate + consume it inside the command transaction. Nil keeps the
	// previous behavior (no Class A approval); consequential operations
	// must then be modeled as Class D Flows.
	Approval ApprovalPolicy
}

// Executor runs Class A operations. Fail-closed construction:
// any missing piece refuses to boot (no half executor).
type Executor struct {
	pool     *pgxpool.Pool
	pol      policy.Profile
	auth     authz.Policy
	ops      map[string]sdk.Registration
	river    *river.Client[pgx.Tx]
	deliver  func(tx pgx.Tx, tenant, principal string) sdk.DeliverHook
	callees  map[string]calleeSpec
	approval ApprovalPolicy
	domain   sdk.DomainAuthorizer
	refusals sdk.RefusalRecorder
}

// New validates config + policy and fails closed. R12: no valid
// finite policy ⇒ no executor (this IS the startup refusal).
func New(cfg Config) (*Executor, error) {
	if cfg.Pool == nil {
		return nil, fmt.Errorf("%w: pool required", ErrInternal)
	}
	if err := cfg.Pol.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInternal, err)
	}
	if cfg.Auth == nil {
		return nil, fmt.Errorf("%w: authz policy required (explicit DenyAll if unconfigured)", ErrInternal)
	}
	if cfg.App == nil {
		return nil, fmt.Errorf("%w: app registry required", ErrInternal)
	}
	ops := map[string]sdk.Registration{}
	for _, r := range cfg.App.Operations() {
		ops[r.Name] = r
	}
	// A typed-nil authorizer is no authorizer; a domain authorizer without a
	// refusal recorder could not persist canonical evidence, so it refuses.
	if isNilDomain(cfg.Domain) {
		cfg.Domain = nil
	}
	if cfg.Domain != nil && isNilRefusals(cfg.Refusals) {
		return nil, fmt.Errorf("%w: a domain authorizer requires a refusal recorder (canonical receipts)", ErrInternal)
	}
	return &Executor{pool: cfg.Pool, pol: cfg.Pol, auth: cfg.Auth, ops: ops, river: cfg.River, deliver: cfg.Deliver, approval: cfg.Approval, domain: cfg.Domain, refusals: cfg.Refusals}, nil
}

// NewGoverned is the production Class A composition (R-4/ARD-7): it
// requires a durable ApprovalPolicy, so a consequential Command cannot
// execute unapproved by omission. Executors without consequential
// Commands keep New; a Miniapp that cannot satisfy the approval
// invariants in its command transaction must model the operation as a
// Class D Flow (Execb approvals remain the Class D authority).
func NewGoverned(cfg Config) (*Executor, error) {
	if isNilApproval(cfg.Approval) {
		return nil, fmt.Errorf("%w: governed Class A executor requires an approval policy (or model the operation as a Class D Flow)", ErrInternal)
	}
	return New(cfg)
}

// isNilApproval reports nil AND typed-nil policies: `cfg.Approval == nil`
// cannot see a non-nil interface holding a nil pointer, which would later
// panic or silently no-op at the approval call. Go cannot detect typed-nil
// without reflect; this single-purpose helper is that documented exception.
func isNilRefusals(v sdk.RefusalRecorder) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}

func isNilDomain(v sdk.DomainAuthorizer) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}

func isNilApproval(p ApprovalPolicy) bool {
	if p == nil {
		return true
	}
	v := reflect.ValueOf(p)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

// authorizeDomain runs the host's domain-authorization extension, if any,
// on the executor's own transaction. A refusal maps to ErrDenied; any other
// failure maps to ErrUnavailable (fail closed, never an approval).
func (e *Executor) authorizeDomain(ctx context.Context, tenant, principal, op string, in any, db sdk.Queryer, logicalKey string) (*sdk.DomainRefusal, error) {
	if e.domain == nil {
		return nil, nil
	}
	id := invocationIdentity(ctx, tenant, principal)
	err := e.domain.AuthorizeDomain(ctx, sdk.DomainRequest{
		Tenant: tenant, Principal: principal, Kind: id.Kind, Strength: id.Strength,
		Operation: op, Input: in, DB: db,
	})
	if err == nil {
		return nil, nil
	}
	if errors.Is(err, sdk.ErrDomainDenied) {
		return &sdk.DomainRefusal{Tenant: tenant, Principal: principal, Kind: id.Kind,
			Strength: id.Strength, Operation: op, LogicalKey: logicalKey, Reason: err.Error()}, nil
	}
	return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
}

// denyAfterRollback resolves a domain refusal: the business transaction is
// rolled back (locks released) BEFORE the durable refusal receipt, and the
// denial is returned only once the receipt commits. A receipt failure is a
// hold, never a silent 403 and never an authorization bypass.
func (e *Executor) denyAfterRollback(ctx context.Context, tx pgx.Tx, r sdk.DomainRefusal) error {
	if rerr := tx.Rollback(ctx); rerr != nil && !errors.Is(rerr, pgx.ErrTxClosed) {
		return fmt.Errorf("%w: rollback before refusal receipt: %v", ErrUnavailable, rerr)
	}
	// The receipt must survive client cancellation: use a short detached
	// context, like the reconcile path.
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := e.refusals.RecordRefusal(rctx, r); err != nil {
		return fmt.Errorf("%w: refusal receipt: %v", ErrUnavailable, err)
	}
	return fmt.Errorf("%w: %s", ErrDenied, r.Reason)
}

// invocationIdentity projects the trusted tenant/principal plus the
// ingress-established assurance into the SDK invocation context. Assurance is
// optional (empty = unknown) and is never read from Miniapp code.
func invocationIdentity(ctx context.Context, tenant, principal string) sdk.InvocationIdentity {
	id := sdk.InvocationIdentity{Tenant: tenant, Principal: principal}
	if a, ok := tenantctx.AssuranceFrom(ctx); ok {
		id.Kind, id.Strength = a.Kind, a.Strength
	}
	return id
}

// Query invokes a registered Query: RO transaction, no dedup
// record (read-only cannot write one), no KeyedBy (refused).
// Pure ingress-resolved inputs: tenant + principal come from the
// trusted binding, never the payload.
func InvokeQuery[I, O any](ctx context.Context, e *Executor, op QueryOp[I, O], tenant, principal string, in I) (O, error) {
	var zero O
	reg, err := e.checkOp(op.Ref, op.Spec.Permission, op.Spec.RequiredStrength, sdk.OpQuery)
	if err != nil {
		return zero, err
	}
	_ = reg
	if op.Spec.KeyedBy != nil {
		return zero, fmt.Errorf("%w: KeyedBy on Query (v3 §4.6)", ErrInternal)
	}
	if op.Handler == nil {
		return zero, fmt.Errorf("%w: nil Query handler", ErrInternal)
	}
	if err := checkIngress(tenant, principal); err != nil {
		return zero, err
	}
	ctx, verr := tenantctx.VerifyInstallIdentity(ctx, tenant, principal)
	if verr != nil {
		return zero, fmt.Errorf("%w: %v", ErrDenied, verr)
	}
	if err := authz.Check(ctx, e.auth, permission(principal, op.Ref.Name(), op.Spec.Permission)); err != nil {
		return zero, mapAuthz(err)
	}
	if err := requireStrength(ctx, reg.RequiredStrength); err != nil {
		return zero, err
	}
	ctx, cancel := context.WithTimeout(ctx, e.pol.ClassATxDefault)
	defer cancel()
	tx, err := e.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return zero, timeoutOr(ctx, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := setupTx(ctx, tx, e.pol, tenant); err != nil {
		return zero, timeoutOr(ctx, err)
	}
	now, err := txTime(ctx, tx)
	if err != nil {
		return zero, timeoutOr(ctx, err)
	}
	if refusal, derr := e.authorizeDomain(ctx, tenant, principal, op.Ref.Name(), in, pgxadapt.New(tx), ""); derr != nil {
		return zero, derr
	} else if refusal != nil {
		return zero, e.denyAfterRollback(ctx, tx, *refusal)
	}
	out, err := op.Handler(sdk.NewReaderWithIdentity(ctx, pgxadapt.New(tx), now,
		invocationIdentity(ctx, tenant, principal)), in)
	if err != nil {
		return zero, mapHandlerErr(ctx, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return zero, timeoutOr(ctx, err)
	}
	return out, nil
}

// Command invokes a registered Command: RW transaction, KeyedBy
// serialization, atomic business write + logical-result record,
// same-key convergence + conflict rejection (v3 §2.1/§4.4).
func InvokeCommand[I, O any](ctx context.Context, e *Executor, op CommandOp[I, O], tenant, principal string, in I) (O, error) {
	var zero O
	reg, err := e.checkOp(op.Ref, op.Spec.Permission, op.Spec.RequiredStrength, sdk.OpCommand)
	if err != nil {
		return zero, err
	}
	_ = reg
	if op.Spec.LogicalKey == nil {
		return zero, fmt.Errorf("%w: Command without LogicalKey", ErrInternal)
	}
	if op.Handler == nil {
		return zero, fmt.Errorf("%w: nil Command handler", ErrInternal)
	}
	if err := checkIngress(tenant, principal); err != nil {
		return zero, err
	}
	key := op.Spec.LogicalKey(in)
	if key == "" {
		return zero, fmt.Errorf("%w: empty LogicalKey", ErrInternal)
	}
	fp, err := fingerprint(op.Ref.Name(), in)
	if err != nil {
		return zero, fmt.Errorf("%w: input not fingerprintable: %v", ErrInternal, err)
	}
	ctx, verr := tenantctx.VerifyInstallIdentity(ctx, tenant, principal)
	if verr != nil {
		return zero, fmt.Errorf("%w: %v", ErrDenied, verr)
	}
	if err := authz.Check(ctx, e.auth, permission(principal, op.Ref.Name(), op.Spec.Permission)); err != nil {
		return zero, mapAuthz(err)
	}
	if err := requireStrength(ctx, reg.RequiredStrength); err != nil {
		return zero, err
	}
	ctx, cancel := context.WithTimeout(ctx, e.pol.ClassATxDefault)
	defer cancel()
	tx, err := e.pool.Begin(ctx)
	if err != nil {
		return zero, timeoutOr(ctx, err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	if err := setupTx(ctx, tx, e.pol, tenant); err != nil {
		return zero, timeoutOr(ctx, err)
	}
	// Identity lock (engine-internal): serializes same-key Commands
	// so check-then-insert converges instead of racing. Xact-scoped
	// (released at commit/rollback). Components join with \x1f
	// (NUL is unrepresentable in PG text): residual join ambiguity
	// can only ever OVER-serialize (safe direction per v3 §20.10 —
	// never breaks isolation).
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))`,
		"miniapp.command:\x1f"+tenant+"\x1f"+op.Ref.Name(), key); err != nil {
		return zero, timeoutOr(ctx, err)
	}
	// Aggregate lock (first APPLICATION-VISIBLE op, v3 §4.6;
	// shared agglock package — identical strings or cross-class
	// serialization silently splits).
	if op.Spec.KeyedBy != nil {
		agg := op.Spec.KeyedBy(in)
		if agg.Type == "" || agg.ID == "" {
			return zero, fmt.Errorf("%w: empty aggregate", ErrInternal)
		}
		if err := agglock.Lock(ctx, tx, tenant, agg.Type, agg.ID); err != nil {
			return zero, timeoutOr(ctx, err)
		}
	}
	// Domain authorization runs under the identity/aggregate locks: it may
	// read (and even lock) grant rows without inverting the documented lock
	// order against a concurrent same-key Command.
	if refusal, derr := e.authorizeDomain(ctx, tenant, principal, op.Ref.Name(), in, pgxadapt.New(tx), key); derr != nil {
		return zero, derr
	} else if refusal != nil {
		return zero, e.denyAfterRollback(ctx, tx, *refusal)
	}
	now, err := txTime(ctx, tx)
	if err != nil {
		return zero, timeoutOr(ctx, err)
	}
	// Dedup read (under the identity lock — no race): same key +
	// same fingerprint returns the recorded result WITHOUT running
	// the handler; same key + conflicting fingerprint rejects.
	var recorded []byte
	var storedFp string
	err = tx.QueryRow(ctx, `SELECT input_fingerprint, result FROM miniapp_command_results
WHERE tenant_id = $1 AND operation = $2 AND logical_key = $3`,
		tenant, op.Ref.Name(), key).Scan(&storedFp, &recorded)
	switch {
	case err == nil:
		if storedFp != fp {
			return zero, fmt.Errorf("%w: %s/%s", ErrConflict, op.Ref.Name(), key)
		}
		var out O
		if err := json.Unmarshal(recorded, &out); err != nil {
			return zero, fmt.Errorf("%w: recorded result undecodable: %v", ErrInternal, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return zero, timeoutOr(ctx, err)
		}
		committed = true
		return out, nil
	case errors.Is(err, pgx.ErrNoRows):
		// New key: execute.
	default:
		return zero, timeoutOr(ctx, err)
	}
	// Class A approval (optional policy): validate AND consume the durable
	// approval inside this transaction, after the identity lock and dedup
	// read, before the handler. A denial aborts with no consumption and no
	// business write (the deferred rollback covers both).
	if e.approval != nil {
		if op.ApprovalBinding == nil {
			return zero, fmt.Errorf("%w: approval binding required for %s", ErrDenied, op.Ref.Name())
		}
		binding := op.ApprovalBinding(in)
		if binding.ID == "" {
			return zero, fmt.Errorf("%w: approval reference required for %s", ErrDenied, op.Ref.Name())
		}
		// Revalidate the grant immediately before the business write: the
		// earlier check is outside this transaction.
		if err := authz.Check(ctx, e.auth, permission(principal, op.Ref.Name(), op.Spec.Permission)); err != nil {
			return zero, mapAuthz(err)
		}
		if err := e.approval.Authorize(ctx, tx, ApprovalRequest{
			Tenant: tenant, Principal: principal, Operation: op.Ref.Name(),
			LogicalKey: key, InputFingerprint: fp, ApprovalRef: binding.ID,
			Permission: op.Spec.Permission, Revision: binding.Revision,
		}); err != nil {
			return zero, fmt.Errorf("%w: approval: %v", ErrDenied, err)
		}
	}
	w := sdk.NewWriterWithIdentity(ctx, pgxadapt.New(tx), now,
		invocationIdentity(ctx, tenant, principal))
	sdk.BindExecution(w, e.StartHook(tenant, principal, op.Ref.Name(), key))
	if e.deliver != nil {
		sdk.BindDelivery(w, e.deliver(tx, tenant, principal))
	}
	out, err := op.Handler(w, in)
	if err != nil {
		return zero, mapHandlerErr(ctx, err)
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return zero, fmt.Errorf("%w: result not serializable: %v", ErrInternal, err)
	}
	if int64(len(raw)) > e.pol.MaxResultBytes {
		return zero, fmt.Errorf("%w: result %d bytes exceeds %d", ErrInternal, len(raw), e.pol.MaxResultBytes)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO miniapp_command_results
(tenant_id, operation, logical_key, input_fingerprint, result) VALUES ($1, $2, $3, $4, $5)`,
		tenant, op.Ref.Name(), key, fp, raw); err != nil {
		return zero, timeoutOr(ctx, err)
	}
	if err := tx.Commit(ctx); err != nil {
		// Ambiguous commit (v3 §2.1): NEVER assume rollback.
		// Reconcile by the stable identity on a fresh connection;
		// commit-won returns the recorded result as SUCCESS.
		recorded, rerr := e.reconcile(ctx, tenant, op.Ref.Name(), key, fp, err)
		if rerr != nil {
			return zero, rerr
		}
		var out O
		if uerr := json.Unmarshal(recorded, &out); uerr != nil {
			return zero, fmt.Errorf("%w: recorded result undecodable: %v", ErrInternal, uerr)
		}
		return out, nil
	}
	committed = true
	return out, nil
}

// reconcile resolves a failed/ambiguous commit (v3 §2.1): the row
// is either durably present (commit won → recorded bytes) or
// absent (report the original failure). Timeout is not proof of
// rollback — only the fresh read decides.
func (e *Executor) reconcile(ctx context.Context, tenant, op, key, fp string, commitErr error) ([]byte, error) {
	rctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var recorded []byte
	var storedFp string
	// G2-06: RLS-armed read (tenant tx) — a bare pool read
	// would see zero rows under forced RLS.
	err := pgutil.InTenantTx(rctx, e.pool, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(rctx, `SELECT input_fingerprint, result FROM miniapp_command_results
WHERE tenant_id = $1 AND operation = $2 AND logical_key = $3`, tenant, op, key).Scan(&storedFp, &recorded)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, timeoutOr(ctx, commitErr)
		}
		return nil, fmt.Errorf("%w: reconcile read failed: %v", ErrUnavailable, err)
	}
	if storedFp != fp {
		return nil, fmt.Errorf("%w: %s/%s", ErrConflict, op, key)
	}
	return recorded, nil
}

// checkOp verifies the ref is registered with the expected kind
// and that the caller-passed Permission matches the registry
// (a hand-built spec never widens authority).
func (e *Executor) checkOp(ref interface {
	Name() string
}, perm, requiredStrength string, kind sdk.OpKind,
) (sdk.Registration, error) {
	if ref == nil {
		return sdk.Registration{}, fmt.Errorf("%w: nil operation ref", ErrInternal)
	}
	reg, ok := e.ops[ref.Name()]
	if !ok {
		return sdk.Registration{}, fmt.Errorf("%w: unregistered operation %q", ErrInternal, ref.Name())
	}
	if reg.Kind != kind {
		return sdk.Registration{}, fmt.Errorf("%w: %q is %s, not %s", ErrInternal, ref.Name(), reg.Kind, kind)
	}
	if reg.Permission != perm {
		return sdk.Registration{}, fmt.Errorf("%w: permission mismatch for %q", ErrInternal, ref.Name())
	}
	// A hand-built Spec can never widen or drop the registered strength
	// requirement: the registry is the authority.
	if reg.RequiredStrength != requiredStrength {
		return sdk.Registration{}, fmt.Errorf("%w: strength requirement mismatch for %q (registry %q, op %q)",
			ErrInternal, ref.Name(), reg.RequiredStrength, requiredStrength)
	}
	return reg, nil
}

// requireStrength enforces the declared exact authentication strength on the
// trusted invocation context. Empty means no additional requirement. Missing
// or unequal strength denies through the authorization-refusal path; it never
// invents an ordering between Miniapp-defined strength tokens.
func requireStrength(ctx context.Context, want string) error {
	if want == "" {
		return nil
	}
	got := ""
	if a, ok := tenantctx.AssuranceFrom(ctx); ok {
		got = a.Strength
	}
	if got != want {
		return fmt.Errorf("%w: authentication strength %q required (got %q)", ErrDenied, want, got)
	}
	return nil
}

// permission maps (principal, op, spec.Permission) onto K3.
// Tenant scoping lives in the POLICY (via t1/identity ambient
// tenant) — K3 Permission has no tenant field by kernel design.
func permission(principal, op, perm string) authz.Permission {
	return authz.Permission{Subject: principal, Object: "op:" + op, Operation: perm}
}

// mapAuthz preserves the K3 denied-vs-sick distinction (a store
// outage mislabeled "denied" would hide the outage).
func mapAuthz(err error) error {
	if errors.Is(err, authz.ErrDenied) {
		return fmt.Errorf("%w: %v", ErrDenied, err)
	}
	return fmt.Errorf("%w: authz failure: %v", ErrUnavailable, err)
}

// mapHandlerErr normalizes bound-triggered handler failures to
// ErrTimeout (the bound is engine-enforced — callers must not
// parse PG error strings). Everything else passes through as the
// definite business error. Positive evidence only: SQLSTATE 57014
// (statement timeout), 55P03 (lock timeout), context deadline,
// or the ctx already expired. 55P03 maps here (not a separate
// Busy) because the lock bound IS a policy bound; callers treat
// ErrTimeout as safely retryable-with-same-key.
func mapHandlerErr(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if ctx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("%w: %v", ErrTimeout, err)
	}
	s := err.Error()
	if strings.Contains(s, "57014") || strings.Contains(s, "55P03") ||
		strings.Contains(s, "statement timeout") || strings.Contains(s, "lock timeout") ||
		strings.Contains(s, "context deadline exceeded") {
		return fmt.Errorf("%w: %v", ErrTimeout, err)
	}
	return err
}

func checkIngress(tenant, principal string) error {
	if tenant == "" || principal == "" {
		return fmt.Errorf("%w: tenant and principal required (ingress contract)", ErrInternal)
	}
	id := identity.Identity{ID: principal, Name: principal}
	if err := id.Validate(); err != nil {
		return fmt.Errorf("%w: bad principal: %v", ErrInternal, err)
	}
	return nil
}

// setupTx applies engine setup INSIDE the tx, before any lock or
// handler work: timeouts, then tenant context (O3 order: tenant
// context precedes the advisory locks so the lock namespace is
// never wrong).
func setupTx(ctx context.Context, tx pgx.Tx, pol policy.Profile, tenant string) error {
	if _, err := tx.Exec(ctx, `SELECT set_config('statement_timeout', $1, true)`,
		fmt.Sprintf("%dms", pol.ClassAStatementMax.Milliseconds())); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('lock_timeout', $1, true)`,
		fmt.Sprintf("%dms", pol.ClassALockMax.Milliseconds())); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenant); err != nil {
		return err
	}
	return nil
}

// txTime captures authoritative transaction time once per tx.
func txTime(ctx context.Context, tx pgx.Tx) (t time.Time, err error) {
	err = tx.QueryRow(ctx, `SELECT now()`).Scan(&t)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

// fingerprint renders the canonical input fingerprint: operation
// name (schema scope) + deterministic JSON bytes. encoding/json is
// deterministic for a fixed Go type (sorted map keys, shortest
// floats); a type change across deploys alters bytes → same-key
// conflict-reject (fail-closed on schema drift, never silent
// attach). NOT cross-language canonical — same-deployment
// stability is the proven property (documented, not overclaimed).
func fingerprint(op string, in any) (string, error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return "", err
	}
	return ids.InputFingerprint("op:"+op, raw), nil
}

func timeoutOr(ctx context.Context, err error) error {
	if ctx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("%w: %v", ErrTimeout, err)
	}
	if err != nil && isConnErr(err) {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return nil
}

func isConnErr(err error) bool {
	s := err.Error()
	for _, sub := range []string{"connection refused", "connection reset", "broken pipe",
		"no connection", "dial ", "timeout", "too many clients", "terminating connection",
		"connection closed", "EOF"} {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
