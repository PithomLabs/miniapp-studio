package fx

// G2-02 credentialed-dispatch tests: hermetic binding/intent/
// injection units plus PG18 legs (real broker + grants chains
// in the drvWorld disposable database, fake exchanger, real
// fx.Conn against httptest). PG18 legs skip honestly without
// TEST_MINIAPP_DATABASE_URL (runtime:test:db lane).

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/broker"
	"github.com/PithomLabs/miniapp-studio/connector"
	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/grants"
	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/t1/observe"
)

const credSentinelToken = "sentinel-access-token-9f27"

// --- hermetic units ---

func TestMintIntentHash(t *testing.T) {
	base := mintIntentHash("eff1", 1, "ten1", "u1", "prov", "fx.test", "tgt", 0)
	if base != mintIntentHash("eff1", 1, "ten1", "u1", "prov", "fx.test", "tgt", 0) {
		t.Fatal("intent hash not deterministic")
	}
	for name, got := range map[string]string{
		"seq":        mintIntentHash("eff1", 2, "ten1", "u1", "prov", "fx.test", "tgt", 0),
		"tenant":     mintIntentHash("eff1", 1, "ten2", "u1", "prov", "fx.test", "tgt", 0),
		"provider":   mintIntentHash("eff1", 1, "ten1", "u1", "other", "fx.test", "tgt", 0),
		"capability": mintIntentHash("eff1", 1, "ten1", "u1", "prov", "fx.other", "tgt", 0),
		"target":     mintIntentHash("eff1", 1, "ten1", "u1", "prov", "fx.test", "othertgt", 0),
		"effect":     mintIntentHash("eff2", 1, "ten1", "u1", "prov", "fx.test", "tgt", 0),
	} {
		if got == base {
			t.Errorf("%s change did not change intent hash", name)
		}
		if len(got) != 64 {
			t.Errorf("%s: intent hash len = %d, want 64 hex (broker rxHex64)", name, len(got))
		}
	}
}

func TestCredentialBindingValidate(t *testing.T) {
	cases := map[string]struct {
		b    CredentialBinding
		want bool // valid?
	}{
		"credentialed-ok":           {CredentialBinding{Kind: BindingCredentialed, Provider: "p"}, true},
		"credentialed-metered-ok":   {CredentialBinding{Kind: BindingCredentialed, Provider: "p", Metered: true, SpendMinor: 7}, true},
		"credentialed-metered-zero": {CredentialBinding{Kind: BindingCredentialed, Provider: "p", Metered: true}, false},
		"credentialed-no-provider":  {CredentialBinding{Kind: BindingCredentialed}, false},
		"credentialed-ttl-too-long": {CredentialBinding{Kind: BindingCredentialed, Provider: "p", TTL: 2 * time.Hour}, false},
		"uncredentialed-ok":         {CredentialBinding{Kind: BindingUncredentialed}, true},
		"uncredentialed-provider":   {CredentialBinding{Kind: BindingUncredentialed, Provider: "p"}, false},
		"unknown-kind":              {CredentialBinding{Kind: "sometimes"}, false},
		"bad-header-name-space":     {CredentialBinding{Kind: BindingCredentialed, Provider: "p", HeaderName: "Bad Name"}, false},
		"bad-header-name-colon":     {CredentialBinding{Kind: BindingCredentialed, Provider: "p", HeaderName: "X-Inject:evil"}, false},
		"bad-scheme-crlf":           {CredentialBinding{Kind: BindingCredentialed, Provider: "p", Scheme: "Bearer\r\nX-Evil: 1"}, false},
		"good-header-custom":        {CredentialBinding{Kind: BindingCredentialed, Provider: "p", HeaderName: "X-Api-Key", Scheme: "Token"}, true},
		"empty-kind":                {CredentialBinding{}, false},
	}
	for name, tc := range cases {
		if err := tc.b.validate("fx.test"); (err == nil) != tc.want {
			t.Errorf("%s: validate err = %v, want valid=%v", name, err, tc.want)
		}
	}
}

func TestConnCredentialInjection(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Header.Get("Authorization"))
		mu.Unlock()
		_, _ = io.WriteString(w, "ok")
	}))
	defer srv.Close()
	conn, err := NewConn(&http.Client{Timeout: 5 * time.Second}, srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// No carrier: no auth header.
	if _, err := conn.Do(ctx, sdk.ProviderRequest{Method: "GET", Path: "/x"}); err != nil {
		t.Fatalf("plain do: %v", err)
	}
	// Carrier: trusted header set.
	cctx := withCredentialHeader(ctx, "Authorization", "Bearer tok123")
	if _, err := conn.Do(cctx, sdk.ProviderRequest{Method: "GET", Path: "/x"}); err != nil {
		t.Fatalf("carrier do: %v", err)
	}
	// Caller-supplied Authorization stays blocked even with carrier.
	if _, err := conn.Do(cctx, sdk.ProviderRequest{Method: "GET", Path: "/x",
		Header: map[string]string{"Authorization": "Bearer caller-smuggled"}}); err == nil {
		t.Fatal("caller Authorization header accepted")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 2 || seen[0] != "" || seen[1] != "Bearer tok123" {
		t.Fatalf("server saw Authorization %v, want [\"\" \"Bearer tok123\"]", seen)
	}
}

// --- PG18 credential world ---

type credExchanger struct{ access string }

func (e *credExchanger) Exchange(_ context.Context, _, refresh string) (string, time.Duration, string, error) {
	if refresh != "refresh-1" {
		return "", 0, "", fmt.Errorf("unexpected refresh")
	}
	return e.access, time.Hour, "", nil
}

type credWorld struct {
	w   *drvWorld
	brk *broker.Broker
	gs  *grants.Store
	ex  *credExchanger
}

func newCredWorld(t *testing.T) *credWorld {
	t.Helper()
	w := newDrvWorld(t)
	w.grant(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	dsn := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	pol, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	modDir, err := dbenv.FrameworkModuleDir(ctx, ".")
	if err != nil {
		t.Fatal(err)
	}
	if err := dbenv.ApplyFrameworkBaseline(ctx, dsn, modDir, pol); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	if err := dbenv.EnsureLiveRole(ctx, w.pool); err != nil {
		t.Fatalf("live role: %v", err)
	}
	if err := broker.Migrate(ctx, dsn, pol); err != nil {
		t.Fatalf("broker migrate: %v", err)
	}
	if err := grants.Migrate(ctx, dsn, pol); err != nil {
		t.Fatalf("grants migrate: %v", err)
	}
	t.Cleanup(func() {
		c := context.Background()
		for _, q := range []string{
			`DELETE FROM studio.broker_leases WHERE tenant_id='ten1'`,
			`DELETE FROM studio.broker_credentials WHERE tenant_id='ten1'`,
			`DELETE FROM studio.broker_budgets WHERE tenant_id='ten1'`,
			`DELETE FROM studio.capability_grants WHERE tenant_id='ten1'`,
			`DELETE FROM studio.workload_bindings WHERE tenant_id='ten1'`,
			`DELETE FROM studio.operators WHERE tenant_id='ten1'`,
		} {
			_, _ = w.pool.Exec(c, q)
		}
	})
	kek := make([]byte, 32)
	if _, err := rand.Read(kek); err != nil {
		t.Fatal(err)
	}
	ex := &credExchanger{access: credSentinelToken}
	brk, err := broker.New(kek, w.pool, ex)
	if err != nil {
		t.Fatal(err)
	}
	return &credWorld{w: w, brk: brk, gs: grants.New(w.pool), ex: ex}
}

func (cw *credWorld) enroll(t *testing.T, provider string) {
	t.Helper()
	if err := cw.brk.Enroll(context.Background(), "ten1", provider, []byte("refresh-1")); err != nil {
		t.Fatalf("enroll: %v", err)
	}
}

func (cw *credWorld) plantWorkload(t *testing.T, tenant, subjectID string) {
	t.Helper()
	if _, err := cw.w.pool.Exec(context.Background(),
		`INSERT INTO studio.workload_bindings(tenant_id, binding_id) VALUES($1,$2)
		 ON CONFLICT DO NOTHING`, tenant, subjectID); err != nil {
		t.Fatal(err)
	}
}

func (cw *credWorld) plantGrant(t *testing.T, id, subjectType, subjectID, object, operation string) {
	t.Helper()
	if _, err := cw.w.pool.Exec(context.Background(),
		`INSERT INTO studio.capability_grants(tenant_id, id, subject_type, subject_id, object, operations, state)
		 VALUES('ten1',$1,$2,$3,$4,ARRAY[$5],'active')`, id, subjectType, subjectID, object, operation); err != nil {
		t.Fatalf("plant grant: %v", err)
	}
}

// httpCredCap issuees a real provider call through the Conn.
type httpCredCap struct {
	id   string
	hits atomic.Int32
}

func (c *httpCredCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: c.id} }
func (c *httpCredCap) Call(ctx any, conn sdk.Connection, req fxReq, _ sdk.EffectID) (fxResp, error) {
	cctx, ok := ctx.(context.Context)
	if !ok {
		return fxResp{}, fmt.Errorf("fx: cap needs context")
	}
	resp, err := conn.Do(cctx, sdk.ProviderRequest{Method: "POST", Path: "/charge", Body: []byte(req.Msg)})
	if err != nil {
		return fxResp{}, err
	}
	c.hits.Add(1)
	return fxResp{Msg: string(resp.Body)}, nil
}
func (c *httpCredCap) Reconcile(_ any, _ sdk.Connection, _ fxReq, _ sdk.EffectID) (fxResp, sdk.Outcome, error) {
	return fxResp{}, sdk.OutcomeUnknown, nil
}
func (c *httpCredCap) Classify(err error) sdk.Outcome {
	if err == nil {
		return sdk.OutcomeApplied
	}
	return sdk.OutcomeUnknown
}

type credServer struct {
	srv  *httptest.Server
	mu   sync.Mutex
	auth []string
}

func newCredServer(t *testing.T) *credServer {
	t.Helper()
	cs := &credServer{}
	cs.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cs.mu.Lock()
		cs.auth = append(cs.auth, r.Header.Get("Authorization"))
		cs.mu.Unlock()
		_, _ = io.WriteString(w, "ok-authenticated")
	}))
	t.Cleanup(cs.srv.Close)
	return cs
}

func (cs *credServer) conn(t *testing.T) *Conn {
	t.Helper()
	c, err := NewConn(&http.Client{Timeout: 5 * time.Second}, cs.srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func (cs *credServer) authHeaders() []string {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	return append([]string(nil), cs.auth...)
}

// countingMinter wraps a CredentialMinter recording intents.
type countingMinter struct {
	inner      CredentialMinter
	mu         sync.Mutex
	intents    []string
	mints      int
	consumeErr error
	mintErr    error
}

func (m *countingMinter) MintForEffect(ctx context.Context, req MintRequest) (MintedLease, error) {
	m.mu.Lock()
	m.mints++
	m.intents = append(m.intents, req.IntentHash)
	m.mu.Unlock()
	if m.mintErr != nil {
		return MintedLease{}, m.mintErr
	}
	return m.inner.MintForEffect(ctx, req)
}

func (m *countingMinter) ConsumeLease(ctx context.Context, req MintRequest, lease MintedLease) error {
	if m.consumeErr != nil {
		return m.consumeErr
	}
	return m.inner.ConsumeLease(ctx, req, lease)
}

func (m *countingMinter) snapshot() (int, []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.mints, append([]string(nil), m.intents...)
}

func validCredDescriptor() connector.Descriptor {
	return connector.Descriptor{
		ID: "fx.test", APIVersion: 1, Purpose: "credentialed dispatch test capability",
		Roles: []connector.CapRole{connector.CapRole2b}, Grants: "scope fx.test charge.execute, revocation honored",
		Effect: connector.EffectDurableUncertain, Targets: []string{"testprov"},
		Outcomes: "ok; unknown holds", Policy: []string{"EX-01"},
		Verification: "credential_test.go", Owner: "fx-test",
	}
}

func (cw *credWorld) bind(t *testing.T, minter CredentialMinter, bindings map[string]CredentialBinding) {
	t.Helper()
	cw.w.driver.Budgets = BrokerBudgets(cw.w.pool)
	// The reservation contract fails closed without a cap row; enroll a
	// generous scope for the dispatch tests (the money test re-caps it).
	if err := broker.SetBudget(context.Background(), cw.w.pool, "ten1", "fx.test", 1_000_000); err != nil {
		t.Fatalf("budget: %v", err)
	}
	if err := cw.w.driver.BindCredentials(minter, bindings); err != nil {
		t.Fatalf("BindCredentials: %v", err)
	}
	if err := cw.w.driver.BindDescriptors(map[string]connector.Descriptor{"fx.test": validCredDescriptor()}); err != nil {
		t.Fatalf("BindDescriptors: %v", err)
	}
}

func credBinding() CredentialBinding {
	return CredentialBinding{Kind: BindingCredentialed, Provider: "testprov", Metered: true, SpendMinor: 7}
}

func TestCredentialedHappyPath(t *testing.T) {
	cw := newCredWorld(t)
	cw.plantWorkload(t, "ten1", "u1")
	// Distinct grant object/operation (G2-03 mapping): grant row
	// operation "charge.execute" != Decl.Name "fx.test".
	cw.plantGrant(t, "g-happy", "workload", "u1", "fx.test", "charge.execute")
	cw.enroll(t, "testprov")
	cs := newCredServer(t)
	conn := cs.conn(t)
	happyBinding := credBinding()
	happyBinding.GrantOperation = "charge.execute"
	cw.bind(t, NewBrokerMinter(cw.brk, cw.gs), map[string]CredentialBinding{"fx.test": happyBinding})
	// Adopt the budget row (rowless scopes are unbounded and
	// RecordSpend tracks nothing for them — broker semantics).
	if err := broker.SetBudget(context.Background(), cw.w.pool, "ten1", "fx.test", 1000); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	cap := &httpCredCap{id: "fx.test"}
	key := testEffectID(t, "cred-happy")
	out, err := Execute(ctx, cw.w.driver, conn, cw.w.call(cap, key))
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if out.Msg != "ok-authenticated" {
		t.Fatalf("out = %+v", out)
	}
	if auth := cs.authHeaders(); len(auth) != 1 || auth[0] != "Bearer "+credSentinelToken {
		t.Fatalf("provider auth headers = %v", auth)
	}
	// Spend recorded exactly once.
	bud, exists, err := broker.GetBudget(ctx, cw.w.pool, "ten1", "fx.test")
	if err != nil || !exists || bud.SpentMinor != 7 {
		t.Fatalf("budget = %+v exists=%v err=%v, want spent 7", bud, exists, err)
	}
	// Token never in dispatch evidence.
	rec, err := LoadDispatch(ctx, cw.w.pool, "ten1", "fx.job", key)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rec.Evidence, credSentinelToken) {
		t.Fatalf("token leaked into dispatch evidence: %q", rec.Evidence)
	}
	// Redelivery replays CONFIRMED: no new send, no double spend.
	if _, err := Execute(ctx, cw.w.driver, conn, cw.w.call(cap, key)); err != nil {
		t.Fatalf("redelivery: %v", err)
	}
	if cap.hits.Load() != 1 {
		t.Fatalf("hits = %d after replay, want 1", cap.hits.Load())
	}
	bud, _, _ = broker.GetBudget(ctx, cw.w.pool, "ten1", "fx.test")
	if bud.SpentMinor != 7 {
		t.Fatalf("spent after replay = %d, want 7 (idempotent)", bud.SpentMinor)
	}
}

func TestCredentialedDenials(t *testing.T) {
	cw := newCredWorld(t)
	cs := newCredServer(t)
	conn := cs.conn(t)
	ctx := context.Background()

	// (a) minter configured, no binding for capability -> fail closed.
	cw.plantWorkload(t, "ten1", "u1")
	cw.plantGrant(t, "g-deny-a", "workload", "u1", "fx.test", "fx.test")
	cw.enroll(t, "testprov")
	cw.bind(t, NewBrokerMinter(cw.brk, cw.gs), map[string]CredentialBinding{
		"other.cap": {Kind: BindingUncredentialed},
	})
	capA := &httpCredCap{id: "fx.test"}
	if _, err := Execute(ctx, cw.w.driver, conn, cw.w.call(capA, testEffectID(t, "cred-deny-nobinding"))); err == nil {
		t.Fatal("no-binding execute accepted (must fail closed)")
	}
	if capA.hits.Load() != 0 {
		t.Fatalf("no-binding hits = %d, want 0", capA.hits.Load())
	}

	// (b) grant revoked -> deny, no send.
	cw.bind(t, NewBrokerMinter(cw.brk, cw.gs), map[string]CredentialBinding{"fx.test": credBinding()})
	if _, err := cw.w.pool.Exec(ctx, `UPDATE studio.capability_grants SET state='revoked' WHERE tenant_id='ten1' AND id='g-deny-a'`); err != nil {
		t.Fatal(err)
	}
	capB := &httpCredCap{id: "fx.test"}
	if _, err := Execute(ctx, cw.w.driver, conn, cw.w.call(capB, testEffectID(t, "cred-deny-revoked"))); err == nil {
		t.Fatal("revoked-grant execute accepted")
	}
	if capB.hits.Load() != 0 {
		t.Fatalf("revoked-grant hits = %d, want 0", capB.hits.Load())
	}

	// (c) unknown subject (no registry row) -> fail closed.
	cw.plantGrant(t, "g-deny-b", "workload", "u1", "fx.test", "fx.test")
	callC := cw.w.call(&httpCredCap{id: "fx.test"}, testEffectID(t, "cred-deny-ghost"))
	callC.Perm.Subject = "ghost"
	capC := callC.Cap.(*httpCredCap)
	if _, err := Execute(ctx, cw.w.driver, conn, callC); err == nil {
		t.Fatal("ghost-subject execute accepted")
	}
	if capC.hits.Load() != 0 {
		t.Fatalf("ghost hits = %d, want 0", capC.hits.Load())
	}

	// (d) provider not enrolled -> definitive mint failure, no send.
	cw.bind(t, NewBrokerMinter(cw.brk, cw.gs), map[string]CredentialBinding{
		"fx.test": {Kind: BindingCredentialed, Provider: "nopeprov"},
	})
	capD := &httpCredCap{id: "fx.test"}
	if _, err := Execute(ctx, cw.w.driver, conn, cw.w.call(capD, testEffectID(t, "cred-deny-provider"))); err == nil {
		t.Fatal("unenrolled-provider execute accepted")
	}
	if capD.hits.Load() != 0 {
		t.Fatalf("unenrolled hits = %d, want 0", capD.hits.Load())
	}
	if auth := cs.authHeaders(); len(auth) != 0 {
		t.Fatalf("provider saw %d calls across denials, want 0: %v", len(auth), auth)
	}
}

func TestUncredentialedBindingLegacySend(t *testing.T) {
	cw := newCredWorld(t)
	cs := newCredServer(t)
	conn := cs.conn(t)
	cm := &countingMinter{inner: NewBrokerMinter(cw.brk, cw.gs)}
	cw.bind(t, cm, map[string]CredentialBinding{"fx.test": {Kind: BindingUncredentialed}})
	cap := &httpCredCap{id: "fx.test"}
	if _, err := Execute(context.Background(), cw.w.driver, conn, cw.w.call(cap, testEffectID(t, "cred-uncred"))); err != nil {
		t.Fatalf("uncredentialed execute: %v", err)
	}
	if mints, _ := cm.snapshot(); mints != 0 {
		t.Fatalf("uncredentialed binding minted %d times, want 0", mints)
	}
	if auth := cs.authHeaders(); len(auth) != 1 || auth[0] != "" {
		t.Fatalf("auth headers = %v, want one unauthenticated call", auth)
	}
}

func TestCredentialedConcurrentRedelivery(t *testing.T) {
	// P12-M1: concurrent redeliveries of one Effect serialize
	// through dispatchGate (one claim) + journal attempt lock;
	// exactly one provider send, per-send intents unique.
	cw := newCredWorld(t)
	cw.plantWorkload(t, "ten1", "u1")
	cw.plantGrant(t, "g-conc", "workload", "u1", "fx.test", "fx.test")
	cw.enroll(t, "testprov")
	cs := newCredServer(t)
	conn := cs.conn(t)
	cm := &countingMinter{inner: NewBrokerMinter(cw.brk, cw.gs)}
	cw.bind(t, cm, map[string]CredentialBinding{"fx.test": credBinding()})

	cap := &httpCredCap{id: "fx.test"}
	key := testEffectID(t, "cred-concurrent")
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, errs[i] = Execute(context.Background(), cw.w.driver, conn, cw.w.call(cap, key))
		}(i)
	}
	close(start)
	wg.Wait()
	if cap.hits.Load() != 1 {
		t.Fatalf("provider hits = %d, want exactly 1 (errs=%v)", cap.hits.Load(), errs)
	}
	mints, intents := cm.snapshot()
	seen := map[string]bool{}
	for _, in := range intents {
		if seen[in] {
			t.Fatalf("duplicate intentHash across sends: %v", intents)
		}
		seen[in] = true
	}
	if mints == 0 {
		t.Fatal("expected at least one mint for the winning send")
	}
}

func TestCredentialedCrashWindows(t *testing.T) {
	cw := newCredWorld(t)
	cw.plantWorkload(t, "ten1", "u1")
	cw.plantGrant(t, "g-crash", "workload", "u1", "fx.test", "fx.test")
	cw.enroll(t, "testprov")
	cs := newCredServer(t)
	conn := cs.conn(t)
	ctx := context.Background()

	// Window (b): Consume fails -> hold Unknown, NO send. The
	// authorized reconcile path (P13-01 resolved) also mints+
	// fails Consume, so the first Execute mints twice (send +
	// reconcile). Redelivery re-attempts ONLY the authorized
	// reconcile (one more Mint, still failing Consume) — the
	// SEND is never re-issued: provider charge hits stay 0.
	cm := &countingMinter{inner: NewBrokerMinter(cw.brk, cw.gs), consumeErr: errors.New("boom consume")}
	cw.bind(t, cm, map[string]CredentialBinding{"fx.test": credBinding()})
	capB := &httpCredCap{id: "fx.test"}
	keyB := testEffectID(t, "cred-crash-consume")
	if _, err := Execute(ctx, cw.w.driver, conn, cw.w.call(capB, keyB)); err == nil {
		t.Fatal("consume-failure execute accepted")
	}
	if capB.hits.Load() != 0 {
		t.Fatalf("consume-failure hits = %d, want 0 (no send without consume)", capB.hits.Load())
	}
	mintsBefore, _ := cm.snapshot()
	if _, err := Execute(ctx, cw.w.driver, conn, cw.w.call(capB, keyB)); err == nil {
		t.Fatal("held redelivery accepted")
	}
	mintsAfter, _ := cm.snapshot()
	if capB.hits.Load() != 0 {
		t.Fatalf("held redelivery SENT (hits=%d) — send must never re-fire without consume", capB.hits.Load())
	}
	if mintsAfter != mintsBefore+1 {
		t.Fatalf("held redelivery mints = %d -> %d, want +1 (authorized reconcile attempt only)", mintsBefore, mintsAfter)
	}

	// Window (a): ambiguous Mint (transport lost) -> hold, no send.
	cm2 := &countingMinter{inner: NewBrokerMinter(cw.brk, cw.gs), mintErr: context.DeadlineExceeded}
	cw.bind(t, cm2, map[string]CredentialBinding{"fx.test": credBinding()})
	capA := &httpCredCap{id: "fx.test"}
	if _, err := Execute(ctx, cw.w.driver, conn, cw.w.call(capA, testEffectID(t, "cred-crash-mint"))); err == nil {
		t.Fatal("ambiguous-mint execute accepted")
	}
	if capA.hits.Load() != 0 {
		t.Fatalf("ambiguous-mint hits = %d, want 0", capA.hits.Load())
	}
	if auth := cs.authHeaders(); len(auth) != 0 {
		t.Fatalf("provider saw %d calls across crash windows, want 0", len(auth))
	}
}

func TestBindDescriptorsValidation(t *testing.T) {
	d := &Driver{}
	good := validCredDescriptor()
	if err := d.BindDescriptors(map[string]connector.Descriptor{"fx.test": good}); err != nil {
		t.Fatalf("valid descriptor refused: %v", err)
	}
	bad := good
	bad.ID = "other.cap"
	if err := d.BindDescriptors(map[string]connector.Descriptor{"fx.test": bad}); err == nil {
		t.Fatal("key/ID mismatch accepted")
	}
	bad2 := good
	bad2.Purpose = ""
	if err := d.BindDescriptors(map[string]connector.Descriptor{"fx.test": bad2}); err == nil {
		t.Fatal("invalid descriptor (empty Purpose) accepted")
	}
	if err := d.BindDescriptors(map[string]connector.Descriptor{"": good}); err == nil {
		t.Fatal("empty key accepted")
	}
}

// TestDescriptorGateDenials pins the G2-03 runtime gate:
// absent descriptor, wrong role (2a-only), and target outside
// Descriptor.Targets each deny before Mint — zero provider hits.
func TestDescriptorGateDenials(t *testing.T) {
	cw := newCredWorld(t)
	cw.plantWorkload(t, "ten1", "u1")
	cw.plantGrant(t, "g-desc", "workload", "u1", "fx.test", "fx.test")
	cw.enroll(t, "testprov")
	cs := newCredServer(t)
	conn := cs.conn(t)
	ctx := context.Background()
	cw.bind(t, NewBrokerMinter(cw.brk, cw.gs), map[string]CredentialBinding{"fx.test": credBinding()})

	// (g) descriptor absent in credentialed mode -> fail closed.
	if err := cw.w.driver.BindDescriptors(nil); err != nil {
		t.Fatal(err)
	}
	capG := &httpCredCap{id: "fx.test"}
	if _, err := Execute(ctx, cw.w.driver, conn, cw.w.call(capG, testEffectID(t, "cred-desc-absent"))); err == nil {
		t.Fatal("absent-descriptor execute accepted")
	}
	if capG.hits.Load() != 0 {
		t.Fatalf("absent-descriptor hits = %d, want 0", capG.hits.Load())
	}

	// (e) descriptor admits only role-2a -> deny at 2b boundary.
	descE := validCredDescriptor()
	descE.Roles = []connector.CapRole{connector.CapRole2a}
	if err := cw.w.driver.BindDescriptors(map[string]connector.Descriptor{"fx.test": descE}); err != nil {
		t.Fatal(err)
	}
	capE := &httpCredCap{id: "fx.test"}
	if _, err := Execute(ctx, cw.w.driver, conn, cw.w.call(capE, testEffectID(t, "cred-desc-role"))); err == nil {
		t.Fatal("2a-only descriptor execute accepted at 2b boundary")
	}
	if capE.hits.Load() != 0 {
		t.Fatalf("wrong-role hits = %d, want 0", capE.hits.Load())
	}

	// (f) effective target (origin-bound := provider "testprov")
	// not in Descriptor.Targets -> deny.
	descF := validCredDescriptor()
	descF.Targets = []string{"eu-region"}
	if err := cw.w.driver.BindDescriptors(map[string]connector.Descriptor{"fx.test": descF}); err != nil {
		t.Fatal(err)
	}
	capF := &httpCredCap{id: "fx.test"}
	if _, err := Execute(ctx, cw.w.driver, conn, cw.w.call(capF, testEffectID(t, "cred-desc-target"))); err == nil {
		t.Fatal("wrong-target execute accepted")
	}
	if capF.hits.Load() != 0 {
		t.Fatalf("wrong-target hits = %d, want 0", capF.hits.Load())
	}
	if auth := cs.authHeaders(); len(auth) != 0 {
		t.Fatalf("provider saw %d calls across descriptor denials, want 0", len(auth))
	}

	// Recovery: valid descriptor re-bound -> sends.
	if err := cw.w.driver.BindDescriptors(map[string]connector.Descriptor{"fx.test": validCredDescriptor()}); err != nil {
		t.Fatal(err)
	}
	capOK := &httpCredCap{id: "fx.test"}
	if _, err := Execute(ctx, cw.w.driver, conn, cw.w.call(capOK, testEffectID(t, "cred-desc-ok"))); err != nil {
		t.Fatalf("recovered execute: %v", err)
	}
	if capOK.hits.Load() != 1 {
		t.Fatalf("recovered hits = %d, want 1", capOK.hits.Load())
	}
}

// credReconCap fails its send (500 -> Unknown) and answers
// reconcile with a real provider status query through Conn.
type credReconCap struct {
	id         string
	chargeHits atomic.Int32
	statHits   atomic.Int32
}

func (c *credReconCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: c.id} }
func (c *credReconCap) Call(ctx any, conn sdk.Connection, req fxReq, _ sdk.EffectID) (fxResp, error) {
	cctx := ctx.(context.Context)
	resp, err := conn.Do(cctx, sdk.ProviderRequest{Method: "POST", Path: "/charge", Body: []byte(req.Msg)})
	if err != nil {
		return fxResp{}, err
	}
	c.chargeHits.Add(1)
	if resp.StatusCode >= 400 {
		return fxResp{}, fmt.Errorf("provider %d", resp.StatusCode)
	}
	return fxResp{Msg: string(resp.Body)}, nil
}
func (c *credReconCap) Reconcile(ctx any, conn sdk.Connection, req fxReq, _ sdk.EffectID) (fxResp, sdk.Outcome, error) {
	cctx := ctx.(context.Context)
	resp, err := conn.Do(cctx, sdk.ProviderRequest{Method: "GET", Path: "/status"})
	if err != nil {
		return fxResp{}, sdk.OutcomeUnknown, err
	}
	c.statHits.Add(1)
	if resp.StatusCode >= 400 {
		return fxResp{}, sdk.OutcomeUnknown, nil
	}
	return fxResp{Msg: string(resp.Body)}, sdk.OutcomeApplied, nil
}
func (c *credReconCap) Classify(err error) sdk.Outcome {
	if err == nil {
		return sdk.OutcomeApplied
	}
	return sdk.OutcomeUnknown
}

// TestCredentialedReconcileAuthorizedPath pins P13-01 RESOLVED
// (G2-09): credentialed reconcile now routes through the
// authorized Mint/Consume/injection path — the provider
// status query carries the Bearer credential and resolves
// the Unknown. Legacy (no-minter) reconcile is unchanged.
func TestCredentialedReconcileAuthorizedPath(t *testing.T) {
	cw := newCredWorld(t)
	cw.plantWorkload(t, "ten1", "u1")
	cw.plantGrant(t, "g-recon", "workload", "u1", "fx.test", "fx.test")
	cw.enroll(t, "testprov")
	var mu sync.Mutex
	var auths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		auths = append(auths, r.URL.Path+":"+r.Header.Get("Authorization"))
		mu.Unlock()
		if r.URL.Path == "/charge" {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = io.WriteString(w, "boom")
			return
		}
		_, _ = io.WriteString(w, "reconciled-ok")
	}))
	defer srv.Close()
	conn, err := NewConn(&http.Client{Timeout: 5 * time.Second}, srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	cm := &countingMinter{inner: NewBrokerMinter(cw.brk, cw.gs)}
	cw.bind(t, cm, map[string]CredentialBinding{"fx.test": credBinding()})

	cap := &credReconCap{id: "fx.test"}
	out, err := Execute(ctx, cw.w.driver, conn, cw.w.call(cap, testEffectID(t, "cred-recon-auth")))
	if err != nil {
		t.Fatalf("credentialed reconcile execute: %v", err)
	}
	if out.Msg != "reconciled-ok" {
		t.Fatalf("reconciled out = %+v, want reconciled-ok", out)
	}
	if cap.chargeHits.Load() != 1 || cap.statHits.Load() != 1 {
		t.Fatalf("charge=%d status=%d, want 1/1", cap.chargeHits.Load(), cap.statHits.Load())
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{"/charge:Bearer " + credSentinelToken, "/status:Bearer " + credSentinelToken}
	if len(auths) != 2 || auths[0] != want[0] || auths[1] != want[1] {
		t.Fatalf("provider auth = %v, want %v (reconcile must be authorized+injected)", auths, want)
	}
	if mints, _ := cm.snapshot(); mints != 2 {
		t.Fatalf("mints = %d, want 2 (send + reconcile)", mints)
	}

	// Legacy mode (no minter): a credentialed binding can never lose its
	// minter, so it is explicitly rebound as uncredentialed first (R25-02).
	if err := cw.w.driver.BindCredentials(cm, map[string]CredentialBinding{
		"fx.test": {Kind: BindingUncredentialed}}); err != nil {
		t.Fatal(err)
	}
	if err := cw.w.driver.BindCredentials(nil, map[string]CredentialBinding{}); err != nil {
		t.Fatal(err)
	}
	legacyCap := &scriptCap{id: "fx.test",
		callFn: func(req fxReq) (fxResp, error) { return fxResp{}, fmt.Errorf("provider timeout (simulated)") },
		reconFn: func(req fxReq) (fxResp, sdk.Outcome, error) {
			return fxResp{Msg: "reconciled"}, sdk.OutcomeApplied, nil
		},
	}
	outL, err := Execute(ctx, cw.w.driver, conn, cw.w.call(legacyCap, testEffectID(t, "cred-recon-legacy")))
	if err != nil {
		t.Fatalf("legacy reconcile execute: %v", err)
	}
	if legacyCap.recon != 1 {
		t.Fatalf("legacy recon calls = %d, want 1", legacyCap.recon)
	}
	if outL.Msg != "reconciled" {
		t.Fatalf("legacy reconciled out = %+v", outL)
	}
}

func TestExecuteForgedIdentityRefused(t *testing.T) {
	conn, err := NewConn(&http.Client{Timeout: 5 * time.Second}, "http://127.0.0.1:1", 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	cap := &scriptCap{id: "fx.test"}
	call := Call[fxReq, fxResp]{
		Tenant: "ten1", Op: "fx.job", Key: "k-forged", Site: "s1",
		Actor: "u1",
		Perm:  authz.Permission{Subject: "mallory", Object: "op:fx.job", Operation: "fx.execute"},
		Uses:  []sdk.CapabilityRef{{ID: "fx.test"}},
		Cap:   cap, Req: fxReq{Msg: "x"}, Decl: fxDecl,
	}
	_, err = Execute(context.Background(), &Driver{}, conn, call)
	if err == nil || !strings.Contains(err.Error(), "identity mismatch") {
		t.Fatalf("forged identity err = %v, want identity mismatch refusal", err)
	}
	if cap.calls != 0 {
		t.Fatalf("provider calls = %d, want 0", cap.calls)
	}
}

type fakeBusiness struct {
	err  error
	mu   sync.Mutex
	seen []BusinessRequest
}

func (f *fakeBusiness) AuthorizeBusiness(_ context.Context, req BusinessRequest) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen = append(f.seen, req)
	return f.err
}

// TestBusinessAuthorizationGate pins G2-08: business denial is
// terminal before Mint (zero mints, zero sends); allow passes
// through the full credentialed path.
func TestBusinessAuthorizationGate(t *testing.T) {
	cw := newCredWorld(t)
	cw.plantWorkload(t, "ten1", "u1")
	cw.plantGrant(t, "g-biz", "workload", "u1", "fx.test", "fx.test")
	cw.enroll(t, "testprov")
	cs := newCredServer(t)
	conn := cs.conn(t)
	ctx := context.Background()
	cm := &countingMinter{inner: NewBrokerMinter(cw.brk, cw.gs)}
	cw.bind(t, cm, map[string]CredentialBinding{"fx.test": credBinding()})

	deny := &fakeBusiness{err: fmt.Errorf("account suspended")}
	cw.w.driver.Business = deny
	capD := &httpCredCap{id: "fx.test"}
	if _, err := Execute(ctx, cw.w.driver, conn, cw.w.call(capD, testEffectID(t, "biz-deny"))); err == nil {
		t.Fatal("business-denied execute accepted")
	}
	if capD.hits.Load() != 0 {
		t.Fatalf("business-deny hits = %d, want 0", capD.hits.Load())
	}
	if mints, _ := cm.snapshot(); mints != 0 {
		t.Fatalf("business deny minted %d times, want 0 (deny precedes Mint)", mints)
	}
	if len(deny.seen) != 1 || deny.seen[0].CapabilityID != "fx.test" || deny.seen[0].SubjectID != "u1" {
		t.Fatalf("business request = %+v, want one fx.test/u1", deny.seen)
	}

	allow := &fakeBusiness{}
	cw.w.driver.Business = allow
	capA := &httpCredCap{id: "fx.test"}
	if _, err := Execute(ctx, cw.w.driver, conn, cw.w.call(capA, testEffectID(t, "biz-allow"))); err != nil {
		t.Fatalf("business-allow execute: %v", err)
	}
	if capA.hits.Load() != 1 {
		t.Fatalf("allow hits = %d, want 1", capA.hits.Load())
	}
}

// slowCap blocks in Call until the request ctx ends (slow
// provider). Reconcile answers Unknown without provider
// contact (the hold path under test).
type slowCap struct {
	id   string
	hits atomic.Int32
}

func (c *slowCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: c.id} }
func (c *slowCap) Call(ctx any, conn sdk.Connection, req fxReq, _ sdk.EffectID) (fxResp, error) {
	cctx := ctx.(context.Context)
	c.hits.Add(1)
	resp, err := conn.Do(cctx, sdk.ProviderRequest{Method: "POST", Path: "/slow", Body: []byte(req.Msg)})
	if err != nil {
		return fxResp{}, err
	}
	return fxResp{Msg: string(resp.Body)}, nil
}
func (c *slowCap) Reconcile(_ any, _ sdk.Connection, _ fxReq, _ sdk.EffectID) (fxResp, sdk.Outcome, error) {
	return fxResp{}, sdk.OutcomeUnknown, nil
}
func (c *slowCap) Classify(err error) sdk.Outcome {
	if err == nil {
		return sdk.OutcomeApplied
	}
	return sdk.OutcomeUnknown
}

func slowServer(t *testing.T) *httptest.Server {
	t.Helper()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
		_, _ = io.WriteString(w, "late")
	}))
	// Cleanup order (LIFO): release closes FIRST (registered
	// last) so handlers exit before srv.Close() waits on them.
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })
	return srv
}

// TestFxDeadlineCancelHolds pins G2-09b: a slow provider under
// (a) transport timeout and (b) caller cancellation both end
// in UNKNOWN hold — never CONFIRMED, never blind retry — and
// return promptly (bounded), on real PG18 journal state.
func TestFxDeadlineCancelHolds(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	srv := slowServer(t)
	ctx := context.Background()

	assertState := func(t *testing.T, key, want string) {
		t.Helper()
		eff, err := w.stores.Journal.Lookup(ctx, journal.Key{Tenant: "ten1", Namespace: "fx.job", Key: key})
		if err != nil {
			t.Fatalf("journal lookup: %v", err)
		}
		if eff.State != want {
			t.Fatalf("journal state = %q, want %q", eff.State, want)
		}
	}

	// (a) Transport timeout bounds the send.
	connT, err := NewConn(&http.Client{Timeout: 300 * time.Millisecond}, srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	capT := &slowCap{id: "fx.test"}
	keyT := testEffectID(t, "deadline-timeout")
	start := time.Now()
	if _, err := Execute(ctx, w.driver, connT, w.call(capT, keyT)); err == nil {
		t.Fatal("timeout execute accepted")
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("timeout leg took %v (transport deadline not honored)", time.Since(start))
	}
	// Transport timeout decides UNKNOWN (hold, never confirmed).
	assertState(t, keyT, journal.StateUnknown)

	// (b) Caller cancellation bounds the send.
	connC, err := NewConn(&http.Client{Timeout: 10 * time.Second}, srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	go func() {
		time.Sleep(150 * time.Millisecond)
		cancel()
	}()
	capC := &slowCap{id: "fx.test"}
	keyC := testEffectID(t, "deadline-cancel")
	start = time.Now()
	if _, err := Execute(cancelCtx, w.driver, connC, w.call(capC, keyC)); err == nil {
		t.Fatal("cancelled execute accepted")
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("cancel leg took %v (ctx cancellation not threaded)", time.Since(start))
	}
	// Caller cancellation stands the attempt down WITHOUT
	// deciding (minirun Canceled semantics): journal stays
	// ATTEMPTING for adoption on redelivery — never CONFIRMED,
	// never a blind completion.
	assertState(t, keyC, journal.StateAttempting)
}

// TestFxExecuteObservability pins G2-09c: Execute emits a
// span + outcome event with correlation propagation and
// sanitized attrs; credential material never appears.
func TestFxExecuteObservability(t *testing.T) {
	cw := newCredWorld(t)
	cw.plantWorkload(t, "ten1", "u1")
	cw.plantGrant(t, "g-obs", "workload", "u1", "fx.test", "fx.test")
	cw.enroll(t, "testprov")
	cs := newCredServer(t)
	conn := cs.conn(t)
	cw.bind(t, NewBrokerMinter(cw.brk, cw.gs), map[string]CredentialBinding{"fx.test": credBinding()})

	var buf bytes.Buffer
	shutdown, err := observe.Setup(context.Background(), observe.Config{Service: "fx-obs-test", Stdout: &buf})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = shutdown(context.Background()) }()

	ctx := observe.WithCorrelationID(context.Background(), "corr-obs-1")
	cap := &httpCredCap{id: "fx.test"}
	if _, err := Execute(ctx, cw.w.driver, conn, cw.w.call(cap, testEffectID(t, "cred-obs"))); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if err := shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"fx.execute", "corr-obs-1", "fx.execute.outcome"} {
		if !strings.Contains(out, want) {
			t.Fatalf("telemetry missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, credSentinelToken) {
		t.Fatalf("credential leaked into telemetry:\n%s", out)
	}
}

// TestRegistryCrossCheckDenials pins G2-03: with a Registry
// bound, unknown connection IDs, provider mismatches, and
// missing ConnectionIDs all deny before Mint (zero mints,
// zero send hits); the matching connection passes.
func TestRegistryCrossCheckDenials(t *testing.T) {
	cw := newCredWorld(t)
	cw.plantWorkload(t, "ten1", "u1")
	cw.plantGrant(t, "g-reg", "workload", "u1", "fx.test", "fx.test")
	cw.enroll(t, "testprov")
	cs := newCredServer(t)
	conn := cs.conn(t)
	ctx := context.Background()
	reg, err := connector.NewMapRegistry(map[string]connector.Connection{
		"conn1": {ID: "conn1", Provider: "testprov"},
	})
	if err != nil {
		t.Fatal(err)
	}
	cm := &countingMinter{inner: NewBrokerMinter(cw.brk, cw.gs)}

	run := func(name, connID, provider string) (error, int32) {
		b := credBinding()
		b.Provider = provider
		b.ConnectionID = connID
		cw.bind(t, cm, map[string]CredentialBinding{"fx.test": b})
		cw.w.driver.Connections = reg
		cap := &httpCredCap{id: "fx.test"}
		_, err := Execute(ctx, cw.w.driver, conn, cw.w.call(cap, testEffectID(t, "reg-"+name)))
		return err, cap.hits.Load()
	}

	// Canonical: resolves, providers match -> sends.
	if err, hits := run("ok", "conn1", "testprov"); err != nil || hits != 1 {
		t.Fatalf("canonical registry binding: err=%v hits=%d, want nil/1", err, hits)
	}
	if mints, _ := cm.snapshot(); mints != 1 {
		t.Fatalf("canonical mints = %d, want 1", mints)
	}
	// Unknown connection.
	if err, hits := run("unknown", "ghost", "testprov"); err == nil || hits != 0 {
		t.Fatalf("unknown connection: err=%v hits=%d, want deny/0", err, hits)
	}
	// Provider mismatch (registry says testprov, binding says other).
	if err, hits := run("mismatch", "conn1", "otherprov"); err == nil || hits != 0 {
		t.Fatalf("provider mismatch: err=%v hits=%d, want deny/0", err, hits)
	}
	// Missing ConnectionID under bound registry.
	if err, hits := run("noid", "", "testprov"); err == nil || hits != 0 {
		t.Fatalf("missing ConnectionID: err=%v hits=%d, want deny/0", err, hits)
	}
	if mints, _ := cm.snapshot(); mints != 1 {
		t.Fatalf("denials minted: total mints = %d, want 1 (canonical only)", mints)
	}
}

// flipEvaluator allows the first Evaluate (Mint) and denies
// the second (Consume re-evaluation, G2-05 tightening).
type flipEvaluator struct {
	inner GrantEvaluator
	calls atomic.Int32
}

func (f *flipEvaluator) Evaluate(ctx context.Context, tenant, subjectType, subjectID, object, operation string) error {
	if f.calls.Add(1) == 1 {
		return f.inner.Evaluate(ctx, tenant, subjectType, subjectID, object, operation)
	}
	return &grants.DeniedError{Reason: grants.DeniedState}
}

// TestConsumeReevaluateDenies pins G2-05: a grant revoked
// between Mint and Consume binds at Consume — no send.
func TestConsumeReevaluateDenies(t *testing.T) {
	cw := newCredWorld(t)
	cw.plantWorkload(t, "ten1", "u1")
	cw.plantGrant(t, "g-flip", "workload", "u1", "fx.test", "fx.test")
	cw.enroll(t, "testprov")
	cs := newCredServer(t)
	conn := cs.conn(t)
	flip := &flipEvaluator{inner: cw.gs}
	cw.bind(t, NewBrokerMinter(cw.brk, flip), map[string]CredentialBinding{"fx.test": credBinding()})
	cap := &httpCredCap{id: "fx.test"}
	if _, err := Execute(context.Background(), cw.w.driver, conn, cw.w.call(cap, testEffectID(t, "cred-consume-reeval"))); err == nil {
		t.Fatal("execute accepted despite Consume-time grant denial")
	}
	if cap.hits.Load() != 0 {
		t.Fatalf("hits = %d, want 0 (consume denied before send)", cap.hits.Load())
	}
	if auth := cs.authHeaders(); len(auth) != 0 {
		t.Fatalf("provider saw calls: %v", auth)
	}
}

// TestBindBrokerCredentialsRefusesMissingAuthority pins R-5's fail-closed
// composition: no broker or no grant evaluator means no credentialed
// dispatch, never a silently unauthenticated send.
func TestBindBrokerCredentialsRefusesMissingAuthority(t *testing.T) {
	d := &Driver{}
	if err := d.BindBrokerCredentials(nil, nil, nil); err == nil {
		t.Fatal("BindBrokerCredentials accepted a nil broker and evaluator")
	}
	b := &broker.Broker{}
	if err := d.BindBrokerCredentials(b, nil, nil); err == nil {
		t.Fatal("BindBrokerCredentials accepted a nil grant evaluator")
	}
	// A typed-nil evaluator is not an evaluator.
	var typedNil *nilEvaluator
	if err := d.BindBrokerCredentials(b, typedNil, nil); err == nil {
		t.Fatal("BindBrokerCredentials accepted a typed-nil grant evaluator")
	}
	if m := NewBrokerMinter(b, typedNil); m != nil {
		t.Fatal("NewBrokerMinter accepted a typed-nil evaluator")
	}
	var nilMinter *countingMinter
	if err := d.BindCredentials(nilMinter, nil); err != nil {
		t.Fatalf("BindCredentials with a typed-nil minter and no bindings: %v", err)
	}
}

// nilEvaluator is a nil-safe evaluator used to prove typed-nil detection.
type nilEvaluator struct{}

func (*nilEvaluator) Evaluate(context.Context, string, string, string, string, string) error {
	return nil
}

// TestBindCredentialsMerges pins AR-08: incremental binding must not drop
// earlier capability entries.
func TestBindCredentialsMerges(t *testing.T) {
	d := &Driver{}
	a := CredentialBinding{Kind: BindingUncredentialed}
	b := CredentialBinding{Kind: BindingUncredentialed}
	if err := d.BindCredentials(nil, map[string]CredentialBinding{"cap-a": a}); err != nil {
		t.Fatal(err)
	}
	if err := d.BindCredentials(nil, map[string]CredentialBinding{"cap-b": b}); err != nil {
		t.Fatal(err)
	}
	if _, ok := d.credBindings["cap-a"]; !ok {
		t.Fatal("second BindCredentials dropped the earlier cap-a binding")
	}
	if _, ok := d.credBindings["cap-b"]; !ok {
		t.Fatal("cap-b binding missing")
	}
	// Re-binding one ID replaces only that entry.
	if err := d.BindCredentials(nil, map[string]CredentialBinding{"cap-a": b}); err != nil {
		t.Fatal(err)
	}
	if len(d.credBindings) != 2 {
		t.Fatalf("bindings = %d, want 2", len(d.credBindings))
	}
	// R25-02: a credentialed binding can never be left without a minter.
	if err := d.BindCredentials(noopMinter{}, map[string]CredentialBinding{
		"cap-c": {Kind: BindingCredentialed, Provider: "prov"}}); err != nil {
		t.Fatal(err)
	}
	if err := d.BindCredentials(nil, nil); err == nil {
		t.Fatal("clearing the minter while cap-c is credentialed was accepted")
	}
	if d.Minter == nil {
		t.Fatal("minter was cleared despite the refusal")
	}
	if _, ok := d.credBindings["cap-c"]; !ok {
		t.Fatal("credentialed binding lost")
	}
	// Once nothing is credentialed, clearing is allowed.
	if err := d.BindCredentials(nil, map[string]CredentialBinding{
		"cap-c": {Kind: BindingUncredentialed}}); err != nil {
		t.Fatal(err)
	}
	if d.Minter != nil {
		t.Fatal("minter not cleared after the last credentialed binding")
	}
}

// noopMinter satisfies CredentialMinter for binding-shape tests.
type noopMinter struct{}

func (noopMinter) MintForEffect(context.Context, MintRequest) (MintedLease, error) {
	return MintedLease{}, nil
}
func (noopMinter) ConsumeLease(context.Context, MintRequest, MintedLease) error { return nil }
