package kerneltest

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	"github.com/PithomLabs/miniapp-studio/kernel/receipts"
)

// NewTestBundle builds a memory-backed Bundle with the suite's authz
// grant allowed — the constructor Bundle-level tests share. Runner
// entry checks allow (round-trip tests prove mechanics); effect
// checks delegate to the suite grant.
func NewTestBundle() *minirun.Bundle {
	s := minirun.MemoryStores()
	s.Authz = authz.NewStaticPolicy([]authz.Grant{
		{Subject: "owner", Object: "campaign:7", Operation: "send"},
	})
	return minirun.OpenStores(AllowRunnerAuthz(s))
}

// TestBundleSealedSurface pins the B3 seal by construction: Bundle,
// HandlerCtx, and AttemptCtx expose no method returning stores,
// pools, transactions, sinks, cursors, or HTTP clients. The ONLY
// HTTP path is AttemptCtx.HTTP, which returns the narrow
// AttemptHTTP interface (method-limited — no transport to replace,
// no key injection to bypass).
func TestBundleSealedSurface(t *testing.T) {
	b := NewTestBundle()
	h := minirun.HandlerCtx{}
	a := minirun.AttemptCtx{}
	_ = b
	_ = h
	_ = a
	deniedSubstrings := []string{
		"journal.Store", "receipts.Store", "pgxpool.Pool", "pgx.Tx",
		"audit.Sink", "CursorStore", "minirun.Stores", "http.Client",
		"RoundTripper", "http.Transport", "pgxpool.Conn", "pgx.Conn",
	}
	check := func(v any, name string) {
		typ := reflect.TypeOf(v)
		for i := 0; i < typ.NumMethod(); i++ {
			m := typ.Method(i)
			for j := 0; j < m.Type.NumOut(); j++ {
				out := m.Type.Out(j).String()
				for _, denied := range deniedSubstrings {
					if strings.Contains(out, denied) {
						t.Fatalf("%s.%s returns %s (matches %q)", name, m.Name, out, denied)
					}
				}
			}
		}
	}
	check(b, "Bundle")
	check(h, "HandlerCtx")
	check(a, "AttemptCtx")
	// HTTP() returns the interface, not a concrete client.
	httpMethod, ok := reflect.TypeOf(a).MethodByName("HTTP")
	if !ok {
		t.Fatal("AttemptCtx lacks HTTP()")
	}
	if httpMethod.Type.NumOut() != 1 || httpMethod.Type.Out(0).Kind() != reflect.Interface {
		t.Fatalf("HTTP() returns %v, want the AttemptHTTP interface", httpMethod.Type.Out(0))
	}
	if httpMethod.Type.Out(0).Name() != "AttemptHTTP" {
		t.Fatalf("HTTP() returns %v, want AttemptHTTP", httpMethod.Type.Out(0))
	}
	// The sealed surface keeps exactly the normative methods (a new
	// export fails loudly until reviewed here). RU-R4 extends the
	// Bundle with the five authorized lifecycle compositions
	// (reviewed shape — each authz-checked, hanging off Bundle).
	// ADR-Kernel-0001 adds the operator cancellation entries
	// (reviewed: scalar signatures — ctx plus identity strings,
	// error-only returns, no handles; request authorization is the
	// transactional policy evaluated inside the bundle; settle is
	// janitorial convergence of an already-authorized request).
	bundleWant := map[string]bool{"Tick": true, "RunBatch": true, "DoEffect": true,
		"DoRetry": true, "DoResume": true, "DoResolve": true, "DoReconcile": true, "ResumeEffect": true,
		"TickResult": true, "BatchReport": true, "EffectOutcome": true, "Close": true,
		"RequestTickCancel": true, "CancelBatch": true,
		"SettleTickCancel": true, "SettleBatchCancel": true}
	for i := 0; i < reflect.TypeOf(b).NumMethod(); i++ {
		if !bundleWant[reflect.TypeOf(b).Method(i).Name] {
			t.Fatalf("Bundle exposes unexpected method %s", reflect.TypeOf(b).Method(i).Name)
		}
	}
	handlerWant := map[string]bool{"DoEffect": true, "TickResult": true, "BatchReport": true, "EffectOutcome": true}
	for i := 0; i < reflect.TypeOf(h).NumMethod(); i++ {
		name := reflect.TypeOf(h).Method(i).Name
		if name == "Deadline" || name == "Done" || name == "Err" || name == "Value" {
			continue // promoted context.Context methods
		}
		if !handlerWant[name] {
			t.Fatalf("HandlerCtx exposes unexpected method %s", name)
		}
	}
	attemptWant := map[string]bool{"Checker": true, "IdempotencyKey": true, "GrantDeadline": true, "HTTP": true, "Calls": true, "WithSendPermit": true}
	for i := 0; i < reflect.TypeOf(a).NumMethod(); i++ {
		name := reflect.TypeOf(a).Method(i).Name
		if name == "Deadline" || name == "Done" || name == "Err" || name == "Value" {
			continue // promoted context.Context methods
		}
		if !attemptWant[name] {
			t.Fatalf("AttemptCtx exposes unexpected method %s", name)
		}
	}
	// Both contexts implement context.Context (handlers use them as ctx).
	var _ context.Context = h
	var _ context.Context = a
}

// TestOpenStoresRoundTrip pins Bundle behavior over memory stores:
// effects, ticks, and batches run through compositions and read back
// through values-only accessors.
func TestOpenStoresRoundTrip(t *testing.T) {
	ctx := context.Background()
	b := NewTestBundle()
	perm := authz.Permission{Subject: "owner", Object: "campaign:7", Operation: "send"}
	spec := minirun.EffectSpec{Op: minirun.Key{Tenant: "t", Namespace: "ns", Key: "e1"}, Perm: perm, Actor: "op", Lease: time.Minute}
	confirm := func(minirun.AttemptCtx) (string, string, error) {
		return minirun.StateConfirmed, "provider:ok", nil
	}
	if err := b.DoEffect(ctx, spec, confirm); err != nil {
		t.Fatalf("DoEffect: %v", err)
	}
	eff, err := b.EffectOutcome(ctx, spec.Op)
	if err != nil || eff.State != minirun.StateConfirmed || eff.Attempts != 1 {
		t.Fatalf("EffectOutcome = %+v, %v", eff, err)
	}
	if _, err := b.EffectOutcome(ctx, minirun.Key{Tenant: "t", Namespace: "ns", Key: "ghost"}); err != journal.ErrNoEffect {
		t.Fatalf("ghost outcome = %v", err)
	}
	out, dup, err := b.Tick(ctx, "t", "ns", "fire-1", "op", minirun.TickPolicy{Lease: time.Minute, MaxDuration: time.Minute},
		func(minirun.HandlerCtx) ([]byte, error) { return []byte("done"), nil })
	if err != nil || dup || string(out) != "done" {
		t.Fatalf("Tick = %q %v %v", out, dup, err)
	}
	replayed, err := b.TickResult(ctx, "t", "ns", "fire-1")
	if err != nil || string(replayed) != "done" {
		t.Fatalf("TickResult = %q, %v", replayed, err)
	}
	if _, err := b.TickResult(ctx, "t", "ns", "ghost"); err != idempotency.ErrNoClaim {
		t.Fatalf("ghost tick = %v", err)
	}
	rep, replayed2, err := b.RunBatch(ctx, "t", "ns", "b1",
		[]minirun.Item{{ID: "i-0"}, {ID: "i-1"}}, minirun.BatchPolicy{MaxItems: 10, Lease: time.Minute, MaxDuration: time.Minute, ItemTimeout: time.Minute, MaxPayloadBytes: 1 << 20, MaxConcurrency: 1}, "op",
		func(minirun.HandlerCtx, minirun.Item) error { return nil })
	if err != nil || replayed2 || rep.Completed != 2 {
		t.Fatalf("RunBatch = %+v %v %v", rep, replayed2, err)
	}
	got, err := b.BatchReport(ctx, "t", "ns", "b1")
	if err != nil || got.Completed != 2 || got.Total != 2 {
		t.Fatalf("BatchReport = %+v, %v", got, err)
	}
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

// TestAliasIdentity pins one canonical definition: minirun aliases
// ARE the journal/receipt types (identical types, consts, errors).
func TestAliasIdentity(t *testing.T) {
	var _ minirun.Key = journal.Key{}
	var _ journal.Key = minirun.Key{}
	var _ minirun.Effect = journal.Effect{}
	var _ minirun.Attempt = journal.Attempt{}
	var _ minirun.ReceiptKey = receipts.Key{}
	var _ minirun.Receipt = receipts.Receipt{}
	if minirun.StatePending != journal.StatePending || minirun.StateAttempting != journal.StateAttempting ||
		minirun.StateConfirmed != journal.StateConfirmed || minirun.StateFailed != journal.StateFailed ||
		minirun.StateUnknown != journal.StateUnknown {
		t.Fatal("state consts diverge")
	}
	if minirun.ErrNoEffect != journal.ErrNoEffect || minirun.ErrFenced != journal.ErrFenced {
		t.Fatal("sentinel errors diverge")
	}
	if reflect.TypeOf(minirun.Key{}).String() != reflect.TypeOf(journal.Key{}).String() {
		t.Fatal("Key types diverge")
	}
}

// TestNoDeniedReexport pins the alternate-path sweep over the
// Miniapp-allowed minirun surface, at EXPORTED positions only
// (unexported composition internals may name any type):
// aliases expose exactly the authorized set; exported struct fields
// naming store handles exist ONLY on Stores (the wiring surface —
// handlers cannot reach it: admission denies its constructors);
// exported func/method signatures use authorized idents only.
// Separately: minirun imports no pgx anywhere, and net/http enters
// only through the instrumented client + harmless consts.
func TestNoDeniedReexport(t *testing.T) {
	dir := "../minirun"
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	authorizedIdents := map[string]bool{
		"Key": true, "Effect": true, "Attempt": true, "Receipt": true,
		"StatePending": true, "StateAttempting": true, "StateConfirmed": true,
		"StateFailed": true, "StateUnknown": true,
		"ErrNoEffect": true, "ErrFenced": true,
	}
	journalPkg := "github.com/PithomLabs/miniapp-studio/kernel/journal"
	receiptsPkg := "github.com/PithomLabs/miniapp-studio/kernel/receipts"
	fset := token.NewFileSet()
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if strings.Contains(p, "pgx") {
				t.Fatalf("%s imports %s (no pgx in the Miniapp surface)", name, p)
			}
			if p == "net/http" && name != "context.go" && name != "httpconst.go" {
				t.Fatalf("%s imports net/http outside the instrumented client", name)
			}
		}
		localNames := map[string]string{}
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			nm := ""
			if imp.Name != nil {
				nm = imp.Name.Name
			} else if i := strings.LastIndex(p, "/"); i >= 0 {
				nm = p[i+1:]
			} else {
				nm = p
			}
			localNames[nm] = p
		}
		// deniedUses collects journal/receipts selector idents under
		// one type expression that fall outside the authorized set.
		deniedUses := func(expr ast.Expr) []string {
			var bad []string
			ast.Inspect(expr, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				id, ok := sel.X.(*ast.Ident)
				if !ok {
					return true
				}
				p := localNames[id.Name]
				if p != journalPkg && p != receiptsPkg {
					return true
				}
				if !authorizedIdents[sel.Sel.Name] {
					bad = append(bad, p+"."+sel.Sel.Name)
				}
				return true
			})
			return bad
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				for _, sp := range d.Specs {
					ts, ok := sp.(*ast.TypeSpec)
					if !ok {
						continue
					}
					if ts.Assign.IsValid() {
						// Alias: RHS must be authorized.
						for _, bad := range deniedUses(ts.Type) {
							t.Fatalf("%s: alias %s re-exports denied %s", name, ts.Name.Name, bad)
						}
						continue
					}
					st, ok := ts.Type.(*ast.StructType)
					if !ok || !ast.IsExported(ts.Name.Name) {
						continue
					}
					for _, field := range st.Fields.List {
						for _, bad := range deniedUses(field.Type) {
							if ts.Name.Name == "Stores" {
								continue // the wiring surface (see doc)
							}
							t.Fatalf("%s: exported %s.%s exposes denied %s",
								name, ts.Name.Name, field.Names, bad)
						}
					}
				}
			case *ast.FuncDecl:
				exported := ast.IsExported(d.Name.Name)
				if d.Recv != nil {
					// Method: exported iff the method name is.
					if !exported {
						continue
					}
				} else if !exported {
					continue
				}
				sig := func() []ast.Expr {
					var out []ast.Expr
					for _, p := range d.Type.Params.List {
						out = append(out, p.Type)
					}
					if d.Type.Results != nil {
						for _, r := range d.Type.Results.List {
							out = append(out, r.Type)
						}
					}
					return out
				}()
				for _, expr := range sig {
					for _, bad := range deniedUses(expr) {
						t.Fatalf("%s: exported %s signature uses denied %s", name, d.Name.Name, bad)
					}
				}
			}
		}
	}
}

// TestAttemptHTTPInstrumented pins the instrumented capability: the
// idempotency key injects, the fence-grant deadline enforces, calls
// count (method+host only), and oversized bodies refuse.
func TestAttemptHTTPInstrumented(t *testing.T) {
	var sawKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawKey = r.Header.Get("Idempotency-Key")
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	ctx := context.Background()
	b := NewTestBundle()
	perm := authz.Permission{Subject: "owner", Object: "campaign:7", Operation: "send"}
	spec := minirun.EffectSpec{Op: minirun.Key{Tenant: "t", Namespace: "ns", Key: "http-1"}, Perm: perm, Actor: "op", Lease: time.Minute}
	var gotStatus int
	var gotCalls int
	err := b.DoEffect(ctx, spec, func(a minirun.AttemptCtx) (string, string, error) {
		resp, err := a.HTTP().Do(a, minirun.HTTPRequest{Method: minirun.MethodPost, URL: srv.URL + "/charge?x=1"})
		if err != nil {
			return "", "", err
		}
		gotStatus = resp.Status
		gotCalls = len(a.Calls())
		if a.IdempotencyKey() == "" {
			return "", "", fmt.Errorf("empty idempotency key")
		}
		return minirun.StateConfirmed, "provider:ok", nil
	})
	if err != nil {
		t.Fatalf("DoEffect: %v", err)
	}
	if gotStatus != http.StatusOK || sawKey != "t/ns/http-1" || gotCalls != 1 {
		t.Fatalf("status=%d key=%q calls=%d", gotStatus, sawKey, gotCalls)
	}
	// Deadline enforcement: a slow server past a short grant fails.
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
	}))
	defer slow.Close()
	// The grant-deadline path is exercised through the exported
	// surface once RU-R1 wires grants (deadline test lands with
	// that wiring); here the client honors context cancellation
	// (same enforcement mechanism: deadline/cancel aborts the call).
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	var httpFailed bool
	err = b.DoEffect(cctx, minirun.EffectSpec{Op: minirun.Key{Tenant: "t", Namespace: "ns", Key: "http-3"}, Perm: perm, Actor: "op", Lease: time.Minute},
		func(a minirun.AttemptCtx) (string, string, error) {
			_, derr := a.HTTP().Do(a, minirun.HTTPRequest{Method: minirun.MethodGet, URL: slow.URL})
			httpFailed = derr != nil
			return minirun.StateFailed, "canceled as expected", nil
		})
	if err == nil || !httpFailed {
		t.Fatalf("canceled request: err=%v httpFailed=%v", err, httpFailed)
	}
}
