package orch

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestIntervalParamEncoding(t *testing.T) {
	// Regression: interval SQL must use pgx-encodable param shapes.
	// ($N || ' seconds') infers TEXT, which int64 cannot fill; the
	// repo-wide make_interval(secs => $N) shape takes float64.
	m := pgtype.NewMap()
	if _, err := m.Encode(pgtype.Float8OID, pgtype.TextFormatCode, float64(60), nil); err != nil {
		t.Fatalf("float64->float8 encode: %v", err)
	}
	if _, err := m.Encode(pgtype.TextOID, pgtype.TextFormatCode, int64(60), nil); err == nil {
		t.Fatal("int64->text encoded; want no plan (the old failure mode)")
	}
}

func TestValidUnit(t *testing.T) {
	for _, u := range []string{UnitBytes, UnitTokens, UnitMilliseconds, UnitCounts, UnitMinor} {
		if !ValidUnit(u) {
			t.Errorf("unit %q rejected", u)
		}
	}
	for _, u := range []string{"", "dollars", "BYTES", "seconds"} {
		if ValidUnit(u) {
			t.Errorf("unit %q accepted", u)
		}
	}
}

func TestDedupKeyStable(t *testing.T) {
	a, b := DedupKey("t", "ev-1"), DedupKey("t", "ev-1")
	if a != b || len(a) != 64 {
		t.Fatalf("unstable or misshapen: %q", a)
	}
	if DedupKey("t", "ev-2") == a {
		t.Fatal("collision on distinct parts")
	}
	if DedupKey("te", "v-1") == DedupKey("t", "ev-1") {
		t.Fatal("ambiguous join: separator collision")
	}
}

func TestMutexRegistrySerializesPerKey(t *testing.T) {
	var r MutexRegistry
	const n = 50
	var mu sync.Mutex
	active := map[string]int{}
	peak := map[string]int{}
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		for _, key := range []string{"a", "b"} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				unlock := r.Lock(key)
				defer unlock()
				mu.Lock()
				active[key]++
				if active[key] > peak[key] {
					peak[key] = active[key]
				}
				mu.Unlock()
				time.Sleep(time.Millisecond)
				mu.Lock()
				active[key]--
				mu.Unlock()
			}()
		}
	}
	wg.Wait()
	if peak["a"] != 1 || peak["b"] != 1 {
		t.Fatalf("peaks = %v, want serialized per key", peak)
	}
}

type fakeRevSrc struct {
	enrolled, revoked bool
	err               error
}

func (f fakeRevSrc) CredentialState(context.Context, string, string) (bool, bool, error) {
	return f.enrolled, f.revoked, f.err
}

func TestCheckCredential(t *testing.T) {
	ctx := context.Background()
	if err := CheckCredential(ctx, fakeRevSrc{enrolled: true}, "t", "p"); err != nil {
		t.Fatalf("valid grant refused: %v", err)
	}
	if err := CheckCredential(ctx, fakeRevSrc{enrolled: true, revoked: true}, "t", "p"); !errors.Is(err, ErrRevoked) {
		t.Fatalf("revoked err = %v, want ErrRevoked", err)
	}
	if err := CheckCredential(ctx, fakeRevSrc{}, "t", "p"); !errors.Is(err, ErrNoGrant) {
		t.Fatalf("unenrolled err = %v, want ErrNoGrant", err)
	}
	boom := errors.New("boom")
	if err := CheckCredential(ctx, fakeRevSrc{err: boom}, "t", "p"); !errors.Is(err, boom) {
		t.Fatalf("source err = %v, want propagation", err)
	}
	// Reservation runs before the source consult: even an erroring source
	// yields ErrReservedTenant for the control-plane marker.
	if err := CheckCredential(ctx, fakeRevSrc{err: boom}, "global", "p"); !errors.Is(err, ErrReservedTenant) {
		t.Fatalf("reserved tenant err = %v, want ErrReservedTenant", err)
	}
}

func TestValidateAllowList(t *testing.T) {
	if err := ValidateAllowList([]string{"folder-1", "folder-2"}); err != nil {
		t.Fatalf("valid list refused: %v", err)
	}
	for _, list := range [][]string{nil, {}, {""}, {"  "}, {"*"}, {"ok", "*"}} {
		if err := ValidateAllowList(list); err == nil {
			t.Fatalf("list %q accepted", list)
		}
	}
}

func TestStudioID(t *testing.T) {
	a, err := StudioID("acme", "sprite", "bridge-1")
	if err != nil || len(a) != 32 {
		t.Fatalf("id = %q, err = %v", a, err)
	}
	b, _ := StudioID("acme", "sprite", "bridge-1")
	if a != b {
		t.Fatal("nondeterministic identity")
	}
	c, _ := StudioID("acme", "sprite", "bridge-2")
	if a == c {
		t.Fatal("collision across names")
	}
	g, err := StudioID(EmptyScopeNamespace, "run", "x")
	if err != nil || len(g) != 32 || g == a {
		t.Fatalf("global id = %q, err = %v", g, err)
	}
	for _, parts := range [][3]string{{"", "k", "n"}, {"ns", "", "n"}, {"ns", "k", ""}} {
		if _, err := StudioID(parts[0], parts[1], parts[2]); err == nil {
			t.Fatalf("empty parts %q accepted", parts)
		}
	}
}

func TestRetryErrorUnwraps(t *testing.T) {
	boom := errors.New("boom")
	err := &RetryError{After: time.Second, Err: boom}
	if !errors.Is(err, boom) {
		t.Fatal("RetryError does not unwrap")
	}
	var re *RetryError
	if !errors.As(err, &re) || re.After != time.Second {
		t.Fatalf("RetryError as = %+v", err)
	}
}

func TestRequestIDRoundTrip(t *testing.T) {
	ctx := context.Background()
	if RequestIDFrom(ctx) != "" {
		t.Fatal("empty ctx has id")
	}
	ctx = WithRequestID(ctx, "r-1")
	if RequestIDFrom(ctx) != "r-1" {
		t.Fatal("id not carried")
	}
	if RequestIDFrom(EnsureRequestID(ctx)) != "r-1" {
		t.Fatal("ensure overwrote existing id")
	}
	minted := RequestIDFrom(EnsureRequestID(context.Background()))
	if len(minted) != 32 {
		t.Fatalf("minted id = %q", minted)
	}
}

func TestRequireDeadline(t *testing.T) {
	if err := RequireDeadline(context.Background()); err == nil {
		t.Fatal("undeadlined ctx accepted")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := RequireDeadline(ctx); err != nil {
		t.Fatalf("deadlined ctx refused: %v", err)
	}
}

// Validation-first paths refuse before touching the database (nil DBTX).
func TestValidationBeforeSQL(t *testing.T) {
	ctx := context.Background()
	if err := SetState(ctx, nil, "t", "w", "c", "melting"); err == nil {
		t.Error("bad bridge state accepted")
	}
	if err := SetTenantFreeze(ctx, nil, "t", "", "op"); err == nil {
		t.Error("reasonless freeze accepted")
	}
	if err := SetCeiling(ctx, nil, "t", "s", "dollars", 1); err == nil {
		t.Error("bad unit accepted")
	}
	if err := SetCeiling(ctx, nil, "t", "s", UnitTokens, -1); err == nil {
		t.Error("negative ceiling accepted")
	}
	if err := Reconcile(ctx, nil, "t", "k", "maybe"); err == nil {
		t.Error("bad outcome accepted")
	}
	if _, err := Append(ctx, nil, "t", "k", "i", "bogus", "o", 1, nil); err == nil {
		t.Error("bad journal kind accepted")
	}
	if _, err := Append(ctx, nil, "t", "k", "i", JournalEffect, "", 0, nil); err == nil {
		t.Error("leaseless append accepted")
	}
}

func TestValidTenantID(t *testing.T) {
	for id, want := range map[string]bool{
		"t-1": true, "GLOBAL": true, "global2": true, "": false, "global": false,
	} {
		if got := ValidTenantID(id); got != want {
			t.Errorf("ValidTenantID(%q) = %v, want %v", id, got, want)
		}
	}
}

func TestTenantReservation(t *testing.T) {
	ctx := context.Background()
	// Every tenant-taking entry refuses the reserved marker before any
	// SQL runs (nil DBTX would panic on use). AppendSystem is the
	// deliberate exception: the sanctioned control-plane writer.
	calls := map[string]func() error{
		"acquire":      func() error { _, err := Acquire(ctx, nil, "global", "k", "i", "o", 60); return err },
		"verify":       func() error { return Verify(ctx, nil, "global", "k", "i", "o", 1) },
		"release":      func() error { return Release(ctx, nil, "global", "k", "i", "o") },
		"append":       func() error { _, err := Append(ctx, nil, "global", "k", "i", JournalEffect, "o", 1, nil); return err },
		"listSince":    func() error { _, err := ListSince(ctx, nil, "global", "k", "i", 0, 1); return err },
		"enqueue":      func() error { _, _, err := Enqueue(ctx, nil, "global", "k", "t", nil); return err },
		"claim":        func() error { _, err := Claim(ctx, nil, "global", "w", 1, 60); return err },
		"tryInsert":    func() error { _, _, err := TryInsert(ctx, nil, "global", "k", nil); return err },
		"get":          func() error { _, err := Get(ctx, nil, "global", "k"); return err },
		"isFrozen":     func() error { _, err := IsFrozen(ctx, nil, "global"); return err },
		"setFreeze":    func() error { return SetTenantFreeze(ctx, nil, "global", "r", "o") },
		"clearFreeze":  func() error { return ClearTenantFreeze(ctx, nil, "global") },
		"setCeiling":   func() error { return SetCeiling(ctx, nil, "global", "s", UnitTokens, 1) },
		"tryConsume":   func() error { _, err := TryConsume(ctx, nil, "global", "s", UnitTokens, 1); return err },
		"record":       func() error { _, _, err := Record(ctx, nil, "global", "k", "i", "d", nil); return err },
		"reconcile":    func() error { return Reconcile(ctx, nil, "global", "k", UnknownReconciled) },
		"listOpen":     func() error { _, err := ListOpen(ctx, nil, "global", 1); return err },
		"dryRunOutbox": func() error { _, err := DryRunOutbox(ctx, nil, "global", 3600); return err },
		"purgeOutbox":  func() error { _, err := PurgeOutbox(ctx, nil, "global", 3600, 1); return err },
		"dryRunDedup":  func() error { _, err := DryRunDedup(ctx, nil, "global", 3600); return err },
		"purgeDedup":   func() error { _, err := PurgeDedup(ctx, nil, "global", 3600, 1); return err },
		"latestSeq":    func() error { _, err := LatestSeq(ctx, nil, "global", "k", "i"); return err },
		"register":     func() error { return Register(ctx, nil, "global", "w", "c", "b", []string{"f"}) },
		"setState":     func() error { return SetState(ctx, nil, "global", "w", "c", "ready") },
		"checkConn":    func() error { _, err := CheckConnection(ctx, nil, "global", "w", "c", "f"); return err },
	}
	for name, call := range calls {
		if err := call(); !errors.Is(err, ErrReservedTenant) {
			t.Errorf("%s with reserved tenant: err = %v", name, err)
		}
	}
	if err := func() (err error) {
		defer func() {
			if recover() != nil {
				err = errors.New("panicked")
			}
		}()
		_, err = Acquire(ctx, nil, "", "k", "i", "o", 60)
		return err
	}(); !errors.Is(err, ErrReservedTenant) {
		t.Errorf("empty tenant: err = %v", err)
	}
}

func TestReaperWindowValidation(t *testing.T) {
	ctx := context.Background()
	if _, err := DryRunOutbox(ctx, nil, "t", 0); err == nil {
		t.Error("zero window accepted")
	}
	if _, err := PurgeOutbox(ctx, nil, "t", -3600, 1); err == nil {
		t.Error("negative window accepted")
	}
	if _, err := DryRunDedup(ctx, nil, "t", 0); err == nil {
		t.Error("zero dedup window accepted")
	}
	if _, err := PurgeDedup(ctx, nil, "t", -3600, 1); err == nil {
		t.Error("negative dedup window accepted")
	}
	if _, err := Claim(ctx, nil, "t", "w", 1, 0); err == nil {
		t.Error("zero claim TTL accepted")
	}
	if _, err := Claim(ctx, nil, "t", "w", 1, -30); err == nil {
		t.Error("negative claim TTL accepted")
	}
}

func TestBridgeEdgesTerminal(t *testing.T) {
	if len(bridgeEdges["retired"]) != 0 {
		t.Fatalf("retired has outgoing edges: %v", bridgeEdges["retired"])
	}
	seen := map[string]bool{}
	for from, tos := range bridgeEdges {
		if !bridgeStates[from] {
			t.Errorf("edge from unknown state %q", from)
		}
		for _, to := range tos {
			if !bridgeStates[to] {
				t.Errorf("edge to unknown state %q", to)
			}
			seen[from+"->"+to] = true
		}
	}
	for _, want := range []string{"provisioning->ready", "ready->suspended", "suspended->ready", "ready->retired", "provisioning->retired", "suspended->retired"} {
		if !seen[want] {
			t.Errorf("missing edge %s", want)
		}
	}
}
