package approvals

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/t1/evalkit"
)

func newTestStore() (*Memory, *evalkit.ManualClock) {
	clk := evalkit.NewManualClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	return NewMemory(clk), clk
}

func submit(t *testing.T, st *Memory) Request {
	t.Helper()
	r, err := st.Submit(context.Background(), NewRequest{
		Tenant: "acme", SubjectKind: "estimate", SubjectID: "e-1",
		AskedBy: "op-1", Reason: "over-limit", TTL: time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	if r.State != StatePending || r.ID == "" {
		t.Fatalf("submitted = %+v", r)
	}
	return r
}

func TestApprovals_ApproveFlow(t *testing.T) {
	st, _ := newTestStore()
	r := submit(t, st)
	got, err := st.Decide(context.Background(), "acme", r.ID, "owner-1", true, "looks good")
	if err != nil {
		t.Fatal(err)
	}
	if got.State != StateApproved || got.DecidedBy != "owner-1" {
		t.Fatalf("decided = %+v", got)
	}
	if _, err := st.Decide(context.Background(), "acme", r.ID, "owner-2", false, "x"); err == nil {
		t.Fatal("double decide accepted")
	}
}

func TestApprovals_DenyAndCancel(t *testing.T) {
	st, _ := newTestStore()
	r := submit(t, st)
	if _, err := st.Decide(context.Background(), "acme", r.ID, "owner-1", false, "no"); err != nil {
		t.Fatal(err)
	}
	got, err := st.Get(context.Background(), "acme", r.ID)
	if err != nil || got.State != StateDenied {
		t.Fatalf("get = %+v, %v", got, err)
	}
	r2 := submit(t, st)
	if _, err := st.Cancel(context.Background(), "acme", r2.ID, "op-1"); err != nil {
		t.Fatal(err)
	}
	got, _ = st.Get(context.Background(), "acme", r2.ID)
	if got.State != StateCanceled {
		t.Fatalf("canceled = %+v", got)
	}
	if _, err := st.Decide(context.Background(), "acme", r2.ID, "o", true, "x"); err == nil {
		t.Fatal("decide-after-cancel accepted")
	}
}

func TestApprovals_WaitUnblocksOnDecision(t *testing.T) {
	st, _ := newTestStore()
	r := submit(t, st)
	done := make(chan Request, 1)
	errc := make(chan error, 1)
	go func() {
		got, err := st.Wait(context.Background(), "acme", r.ID)
		if err != nil {
			errc <- err
			return
		}
		done <- got
	}()
	if _, err := st.Decide(context.Background(), "acme", r.ID, "owner-1", true, "yes"); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-done:
		if got.State != StateApproved {
			t.Fatalf("waited = %+v", got)
		}
	case err := <-errc:
		t.Fatalf("wait err = %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("Wait never unblocked")
	}
}

func TestApprovals_WaitRespectsCtx(t *testing.T) {
	st, _ := newTestStore()
	r := submit(t, st)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, err := st.Wait(ctx, "acme", r.ID); done <- err }()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Wait ignored ctx cancel")
	}
}

func TestApprovals_LazyExpiry(t *testing.T) {
	st, clk := newTestStore()
	r, err := st.Submit(context.Background(), NewRequest{
		Tenant: "t", SubjectKind: "k", SubjectID: "s",
		AskedBy: "o", TTL: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	clk.Advance(2 * time.Minute) // no sweeper; expiry is lazy
	got, err := st.Get(context.Background(), "t", r.ID)
	if err != nil || got.State != StateExpired {
		t.Fatalf("get = %+v, %v, want expired", got, err)
	}
	if _, err := st.Decide(context.Background(), "t", r.ID, "o", true, "late"); !errors.Is(err, ErrExpired) {
		t.Fatalf("decide-after-expiry = %v, want ErrExpired", err)
	}
}

func TestApprovals_Validation(t *testing.T) {
	st, _ := newTestStore()
	for _, bad := range []NewRequest{
		{SubjectKind: "k", SubjectID: "s", AskedBy: "o"},
		{Tenant: "t", SubjectID: "s", AskedBy: "o"},
		{Tenant: "t", SubjectKind: "k", AskedBy: "o"},
		{Tenant: "t", SubjectKind: "k", SubjectID: "s"},
	} {
		if _, err := st.Submit(context.Background(), bad); err == nil {
			t.Fatalf("submit %+v accepted", bad)
		}
	}
	if _, err := st.Decide(context.Background(), "acme", "missing", "o", true, "x"); err == nil {
		t.Fatal("decide unknown id accepted")
	}
}

func TestApprovals_MemoryConformance(t *testing.T) {
	Conformance(t, func() Store { return NewMemory(evalkit.SystemClock{}) })
}
