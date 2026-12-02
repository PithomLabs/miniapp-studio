package orch

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// fakeTasks models one sprite's Tasks surface in memory. Absence covers
// never-created and expired holds: expiry proof is clock-based, matching
// the conservative read of an unproven read-back API.
type fakeTasks struct {
	mu    sync.Mutex
	holds map[string]time.Time
	fail  map[string]error
	now   time.Time
}

func newFakeTasks(now time.Time) *fakeTasks {
	return &fakeTasks{holds: map[string]time.Time{}, fail: map[string]error{}, now: now}
}

func (f *fakeTasks) CreateHold(ctx context.Context, _, name, expiry string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err, ok := f.fail["create"]; ok {
		return err
	}
	d, err := time.ParseDuration(expiry)
	if err != nil {
		return err
	}
	f.holds[name] = f.now.Add(d)
	return nil
}

func (f *fakeTasks) ReadHold(ctx context.Context, _, name string) (HoldState, error) {
	if err := ctx.Err(); err != nil {
		return HoldState{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err, ok := f.fail["read"]; ok {
		return HoldState{}, err
	}
	exp, ok := f.holds[name]
	if !ok || !f.now.Before(exp) {
		return HoldState{}, nil
	}
	return HoldState{Present: true, ExpiresAt: exp}, nil
}

func (f *fakeTasks) DeleteHold(ctx context.Context, _, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err, ok := f.fail["delete"]; ok {
		// Landed-but-reported-failed: the hold is gone despite the error.
		delete(f.holds, name)
		return err
	}
	if _, ok := f.holds[name]; !ok {
		return errors.New("hold absent")
	}
	delete(f.holds, name)
	return nil
}

func TestRenewCycle(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	// Happy path: expiry advances across the cycle.
	f := newFakeTasks(start)
	if err := f.CreateHold(ctx, "sp-1", HoldName, DefaultHoldExpiry); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.now = start.Add(25 * time.Minute)
	f.mu.Unlock()
	before, after, renewed, err := RenewCycle(ctx, f, "sp-1", HoldName, DefaultHoldExpiry)
	if err != nil || !renewed || !after.ExpiresAt.After(before.ExpiresAt) {
		t.Fatalf("cycle = %+v %+v %v %v", before, after, renewed, err)
	}
	// Fresh path: absent hold renews by creating.
	f2 := newFakeTasks(start)
	_, after2, renewed2, err := RenewCycle(ctx, f2, "sp-1", HoldName, DefaultHoldExpiry)
	if err != nil || !renewed2 || !after2.Present {
		t.Fatalf("fresh = %+v %v %v", after2, renewed2, err)
	}
	// Failed delete that landed anyway is tolerated.
	f3 := newFakeTasks(start)
	if err := f3.CreateHold(ctx, "sp-1", HoldName, DefaultHoldExpiry); err != nil {
		t.Fatal(err)
	}
	f3.fail["delete"] = errors.New("transport reset")
	if _, _, renewed3, err := RenewCycle(ctx, f3, "sp-1", HoldName, DefaultHoldExpiry); err != nil || !renewed3 {
		t.Fatalf("tolerant = %v %v", renewed3, err)
	}
	// Non-advancing expiry refuses (recreated with a shorter window).
	f4 := newFakeTasks(start)
	if err := f4.CreateHold(ctx, "sp-1", HoldName, "1h"); err != nil {
		t.Fatal(err)
	}
	if _, _, renewed4, err := RenewCycle(ctx, f4, "sp-1", HoldName, "30m"); err == nil || renewed4 {
		t.Fatalf("stale = %v %v", renewed4, err)
	}
	// Failed create refuses.
	f5 := newFakeTasks(start)
	f5.fail["create"] = errors.New("api down")
	if _, _, _, err := RenewCycle(ctx, f5, "sp-1", HoldName, DefaultHoldExpiry); err == nil {
		t.Fatal("failed create accepted")
	}
}

func TestNeedsRenewal(t *testing.T) {
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		st   HoldState
		want bool
	}{
		{"absent", HoldState{}, true},
		{"far-future", HoldState{Present: true, ExpiresAt: now.Add(time.Hour)}, false},
		{"within-margin", HoldState{Present: true, ExpiresAt: now.Add(5 * time.Minute)}, true},
		{"expired", HoldState{Present: true, ExpiresAt: now.Add(-time.Minute)}, true},
	}
	for _, tc := range cases {
		if got := NeedsRenewal(now, 10*time.Minute, tc.st); got != tc.want {
			t.Errorf("%s = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestParseHoldState(t *testing.T) {
	exp := "2026-12-02T10:30:00Z"
	// Proven live shapes: flat single object and {"tasks": [...]} wrapper,
	// both carrying expires_at.
	for name, body := range map[string]string{
		"single":  `{"expires_at":"` + exp + `","name":"studio-mgmt","started_at":"2026-12-02T10:00:00Z"}`,
		"wrapped": `{"tasks":[{"name":"studio-mgmt","started_at":"2026-12-02T10:00:00Z","expires_at":"` + exp + `"}]}`,
		"legacy":  `[{"name":"studio-mgmt","expire":"` + exp + `"}]`,
	} {
		st, err := ParseHoldState(body)
		if err != nil || !st.Present || st.ExpiresAt.Format(time.RFC3339) != exp {
			t.Fatalf("%s = %+v %v", name, st, err)
		}
	}
	for _, empty := range []string{"", "[]", "null", "  ", `{"tasks":[]}`} {
		st, err := ParseHoldState(empty)
		if err != nil || st.Present {
			t.Fatalf("%q = %+v %v", empty, st, err)
		}
	}
	for _, bad := range []string{
		`[{"name":"a"},{"name":"b"}]`,
		`[{"name":"studio-mgmt","expires_at":"soon"}]`,
		`not json`,
		`{}`,
		`{"name":"other","expires_at":"` + exp + `"}`,
	} {
		if _, err := ParseHoldState(bad); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
}

func TestReassert(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	f := newFakeTasks(now)
	st, err := Reassert(ctx, f, "sp-1", HoldName, DefaultHoldExpiry)
	if err != nil || !st.Present || !st.ExpiresAt.Equal(now.Add(30*time.Minute)) {
		t.Fatalf("reassert = %+v %v", st, err)
	}
	f.fail["create"] = errors.New("api down")
	if _, err := Reassert(ctx, f, "sp-1", HoldName, DefaultHoldExpiry); err == nil {
		t.Fatal("failed create accepted")
	}
}

func TestHoldRenewFailure(t *testing.T) {
	f := newFakeTasks(time.Now().UTC())
	f.fail["create"] = errors.New("tasks API 500")
	if _, err := Reassert(context.Background(), f, "sp-1", HoldName, DefaultHoldExpiry); err == nil {
		t.Fatal("renewal failure not surfaced")
	}
}

func TestHoldDetach(t *testing.T) {
	ctx := context.Background()
	f := newFakeTasks(time.Now().UTC())
	if err := f.DeleteHold(ctx, "sp-1", HoldName); err == nil {
		t.Fatal("double detach accepted (already-released must surface)")
	}
	if err := f.CreateHold(ctx, "sp-1", HoldName, DefaultHoldExpiry); err != nil {
		t.Fatal(err)
	}
	if err := f.DeleteHold(ctx, "sp-1", HoldName); err != nil {
		t.Fatalf("detach: %v", err)
	}
	if st, _ := f.ReadHold(ctx, "sp-1", HoldName); st.Present {
		t.Fatal("detached hold still visible")
	}
}

func TestHoldCancel(t *testing.T) {
	f := newFakeTasks(time.Now().UTC())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := f.CreateHold(ctx, "sp-1", HoldName, DefaultHoldExpiry); !errors.Is(err, context.Canceled) {
		t.Fatalf("create err = %v", err)
	}
	if _, err := f.ReadHold(ctx, "sp-1", HoldName); !errors.Is(err, context.Canceled) {
		t.Fatalf("read err = %v", err)
	}
}

func TestHoldRestart(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	f := newFakeTasks(now)
	if err := f.CreateHold(ctx, "sp-1", HoldName, DefaultHoldExpiry); err != nil {
		t.Fatal(err)
	}
	// Restart = total observer amnesia: recovery re-reads, never trusts
	// memory, so this test holds no local state across the "restart".
	st, err := f.ReadHold(ctx, "sp-1", HoldName)
	if err != nil || !st.Present {
		t.Fatalf("post-restart observe = %+v %v", st, err)
	}
	if NeedsRenewal(now, 10*time.Minute, st) {
		t.Fatal("fresh hold needs renewal")
	}
}

func TestHoldLongSession(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	f := newFakeTasks(start)
	first, err := Reassert(ctx, f, "sp-1", HoldName, DefaultHoldExpiry)
	if err != nil {
		t.Fatal(err)
	}
	// 25 simulated minutes pass; 10-minute margin demands renewal.
	f.mu.Lock()
	f.now = start.Add(25 * time.Minute)
	f.mu.Unlock()
	if !NeedsRenewal(f.now, 10*time.Minute, first) {
		t.Fatal("aging hold not flagged")
	}
	second, err := Reassert(ctx, f, "sp-1", HoldName, DefaultHoldExpiry)
	if err != nil {
		t.Fatal(err)
	}
	if !second.ExpiresAt.After(first.ExpiresAt) {
		t.Fatalf("expiry did not advance: %v -> %v", first.ExpiresAt, second.ExpiresAt)
	}
}
