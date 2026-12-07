package sdk

import (
	"context"
	"strings"
	"testing"
	"time"
)

func sigPolicy(r SignalPolicyReader, p string, v string) error { return nil }
func sigBinder(r ApprovalReader, in In) (ApprovalSubject[string], error) {
	return ApprovalSubject[string]{ID: in.ID, Revision: 1, View: in.ID}, nil
}

func TestSignalRegistry(t *testing.T) {
	NewSignal[string]("reg-once", Once(), RequirePermission("s.send"), Authorize(sigPolicy), Expires(time.Hour))
	d, err := SignalDeclOf("reg-once")
	if err != nil {
		t.Fatal(err)
	}
	if d.Mode != DeliveryOnce || d.Permission != "s.send" || !d.HasAuth || !strings.Contains(d.AuthName, "sigPolicy") {
		t.Fatalf("decl = %+v", d)
	}
	if !d.HasExpiry || d.NoExpiry || d.Expiry != time.Hour {
		t.Fatalf("expiry = %+v", d)
	}
	// Identical re-declaration is idempotent.
	NewSignal[string]("reg-once", Once(), RequirePermission("s.send"), Authorize(sigPolicy), Expires(time.Hour))
	// Different content under the same name panics.
	mustPanic(t, "redeclare", func() {
		NewSignal[string]("reg-once", Repeat(), NoExpiry())
	})
	// Approvals: implied once + binder required.
	Approval[In, string, string]("reg-appr", RequirePermission("a.decide"), BindTo(sigBinder), Authorize(sigPolicy2), NoExpiry())
	ad, err := SignalDeclOf("reg-appr")
	if err != nil {
		t.Fatal(err)
	}
	if !ad.IsApproval || ad.Mode != DeliveryOnce || !ad.HasBinder || !strings.Contains(ad.BinderName, "sigBinder") {
		t.Fatalf("approval = %+v", ad)
	}
	if !ad.NoExpiry {
		t.Fatalf("approval expiry = %+v", ad)
	}
	mustPanic(t, "approval no binder", func() {
		Approval[In, string, string]("reg-appr-nb", RequirePermission("a"), NoExpiry())
	})
	mustPanic(t, "bad arity", func() {
		NewSignal[string]("reg-arity", Once(), NoExpiry(), Authorize(func() {}))
	})
	if _, err := SignalDeclOf("reg-missing"); err == nil {
		t.Fatal("missing decl accepted")
	}
}

func sigPolicy2(r SignalPolicyReader, p string, v string) error { return nil }

type stubQuerier struct{}

func (stubQuerier) Query(ctx context.Context, sql string, args ...any) (Rows, error) {
	return nil, nil
}
func (stubQuerier) QueryRow(ctx context.Context, sql string, args ...any) Row { return nil }

func TestSignalReaders(t *testing.T) {
	now := time.Now()
	pr := NewSignalPolicyReader(now, stubQuerier{})
	if !pr.Now().Equal(now) || pr.DB() == nil {
		t.Fatal("policy reader wrong")
	}
	ar := NewApprovalReader(now, stubQuerier{})
	if !ar.Now().Equal(now) || ar.DB() == nil {
		t.Fatal("approval reader wrong")
	}
	mustPanic(t, "nil querier", func() { NewSignalPolicyReader(now, nil) })
	mustPanic(t, "nil querier", func() { NewApprovalReader(now, nil) })
}

type stubDeliverHook struct {
	site, target, signal, event string
	value                       any
}

func (s *stubDeliverHook) DeliverSignal(w Writer, site, targetName, signalName, eventID string, value any) error {
	s.site, s.target, s.signal, s.event, s.value = site, targetName, signalName, eventID, value
	return nil
}

func TestDeliverDispatch(t *testing.T) {
	app := New("deliverdispatch")
	j := Job[string](app, "j.do", Spec[string]{Permission: "j", LogicalKey: func(s string) string { return s }, Version: 1}, nil)
	_ = j
	// Writer wordplay: build a writer via the test seam (NewWriter? none —
	// use an unbound writer value: dispatch must refuse loudly).
	mustPanic(t, "unbound deliver", func() {
		_ = Deliver[string](nil, "v1:x", "s", Signal[string]{Name: "sig"}, "v")
	})
	mustPanic(t, "empty event", func() {
		_ = DeliverEvent[string](nil, "v1:x", "s", Signal[string]{Name: "sig"}, "", "v")
	})
}
