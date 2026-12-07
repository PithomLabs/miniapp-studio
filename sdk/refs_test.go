package sdk

import (
	"context"
	"testing"
	"time"
)

// TestRefSplit proves the Sync/Async compile-time split also holds
// at runtime: a Query/Command ref satisfies SyncOperationRef and
// NOT AsyncOperationRef, and vice versa for Job/Batch/Flow.
func TestRefSplit(t *testing.T) {
	app := New("refsplit")
	q := Query[string, string](app, "q.get", Spec[string]{Permission: "q"}, Unkeyed(), nil)
	c := Command[string, string](app, "c.put", Spec[string]{Permission: "c", LogicalKey: func(s string) string { return s }}, nil)
	j := Job[string](app, "j.do", Spec[string]{Permission: "j", LogicalKey: func(s string) string { return s }, Version: 1}, nil)
	b := Batch[string](app, "b.run", Spec[string]{Permission: "b", LogicalKey: func(s string) string { return s }, Version: 1},
		testSource[string, string]{decl: SourceDeclaration{Name: "s", Schema: "sch",
			RecordIdentity: "rid", CursorFormat: "cur", SnapshotSemantics: "snap"}}, nil)
	f := Flow[string, string](app, "f.go", Spec[string]{Permission: "f", LogicalKey: func(s string) string { return s }, Version: 1}, nil)

	for _, r := range []struct {
		name string
		ref  any
		sync bool
	}{
		{"q", q, true}, {"c", c, true},
		{"j", j, false}, {"b", b, false}, {"f", f, false},
	} {
		if got := r.ref.(OperationRef[string]).Name(); got == "" {
			t.Fatalf("%s: empty Name", r.name)
		}
		_, isSync := r.ref.(SyncOperationRef[string])
		_, isAsync := r.ref.(AsyncOperationRef[string])
		if isSync == isAsync {
			t.Fatalf("%s: sync=%v async=%v (must differ)", r.name, isSync, isAsync)
		}
		if isSync != r.sync {
			t.Fatalf("%s: sync=%v, want %v", r.name, isSync, r.sync)
		}
	}
}

// TestRefNamesMatchRegistration proves refs report their registered names.
func TestRefNamesMatchRegistration(t *testing.T) {
	app := New("refnames")
	q := Query[string, string](app, "lead.get", Spec[string]{Permission: "p"}, Unkeyed(), nil)
	if q.Name() != "lead.get" {
		t.Fatalf("Name = %q", q.Name())
	}
	if ops := app.Operations(); len(ops) != 1 || ops[0].Name != "lead.get" {
		t.Fatalf("ops = %+v", ops)
	}
}

func TestTriggerBuilders(t *testing.T) {
	s := OnSchedule("daily")
	if s.ID != "daily" || s.Kind != "schedule" {
		t.Fatalf("schedule = %+v", s)
	}
	w := OnWebhook("invoice-event")
	if w.ID != "invoice-event" || w.Kind != "webhook" {
		t.Fatalf("webhook = %+v", w)
	}
	mustPanic(t, "empty schedule id", func() { OnSchedule("") })
	mustPanic(t, "empty webhook id", func() { OnWebhook("") })
	// WithTriggers accepts zero or more (attachment validated at runtime wiring).
	_ = WithTriggers()
	_ = WithTriggers(s, w)
}

func TestSignalBuilders(t *testing.T) {
	if NewSignal[string]("shipment-arrived", Once(), NoExpiry()) != "shipment-arrived" {
		t.Fatal("NewSignal name mismatch")
	}
	_ = Once()
	_ = Repeat()
	mustPanic(t, "empty signal", func() { NewSignal[string]("", Once(), NoExpiry()) })
	mustPanic(t, "missing expiry", func() { NewSignal[string]("noexp", Once()) })
	mustPanic(t, "missing mode", func() { NewSignal[string]("nomode", NoExpiry()) })
	mustPanic(t, "both expiries", func() {
		NewSignal[string]("bothexp", Once(), Expires(time.Hour), NoExpiry())
	})
}

func TestStartRequiresAsync(t *testing.T) {
	// Start's target parameter is AsyncOperationRef[I]: passing a
	// SyncOperationRef must NOT compile. That negative is
	// compile-time by construction; here we prove the positive
	// shape type-checks against a Job ref (the call panics —
	// execution is runtime work, verified by the panic text).
	app := New("startshape")
	j := Job[string](app, "j.do", Spec[string]{Permission: "j", LogicalKey: func(s string) string { return s }, Version: 1}, nil)
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Start did not panic (shapes phase: must panic)")
		}
	}()
	_, _ = Start[string](nil, Site("s"), j, "in")
}

type stubHook struct {
	site, target string
	in           any
}

func (s *stubHook) StartJob(w Writer, site string, targetName string, in any) (string, error) {
	s.site, s.target, s.in = site, targetName, in
	return "exec:test", nil
}

func TestStartDispatch(t *testing.T) {
	app := New("startdispatch")
	j := Job[string](app, "j.do", Spec[string]{Permission: "j", LogicalKey: func(s string) string { return s }, Version: 1}, nil)
	db := &fakeDB{}
	w := NewWriter(context.Background(), db, time.Now())
	// Unbound: loud panic (never a silent no-op).
	mustPanic(t, "unbound Start", func() { _, _ = Start[string](w, "s", j, "in") })
	// Bound: routes with site/target/input intact.
	h := &stubHook{}
	BindExecution(w, h)
	ref, err := Start[string](w, "site-1", j, "payload")
	if err != nil || ref != "exec:test" {
		t.Fatalf("ref=%q err=%v", ref, err)
	}
	if h.site != "site-1" || h.target != "j.do" || h.in != "payload" {
		t.Fatalf("hook got %+v", h)
	}
	mustPanic(t, "empty site", func() { _, _ = Start[string](w, "", j, "in") })
	mustPanic(t, "nil hook bind", func() { BindExecution(w, nil) })
}

func mustPanic(t *testing.T, what string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatalf("%s: did not panic", what)
		}
	}()
	fn()
}

type testConnRef struct{ name string }

func (r testConnRef) Name() string { return r.name }
func (r testConnRef) Declaration() SourceConnectionDeclaration {
	return SourceConnectionDeclaration{Name: r.name}
}

type testSource[Q, T any] struct{ decl SourceDeclaration }

func (s testSource[Q, T]) Name() string                   { return s.decl.Name }
func (s testSource[Q, T]) Declaration() SourceDeclaration { return s.decl }
func (s testSource[Q, T]) Read(ctx any, sc SourceContext, q Q, c Cursor) (Page[T], error) {
	return Page[T]{Done: true}, nil
}

func TestBatchSourceAdmits(t *testing.T) {
	app := New("demo")
	ref := Batch[In](app, "b.run", Spec[In]{Permission: "b.run",
		LogicalKey: func(in In) string { return in.ID }, Version: 2},
		testSource[In, In]{decl: SourceDeclaration{Name: "src", Schema: "sch",
			RecordIdentity: "rid", CursorFormat: "cur", SnapshotSemantics: "snap",
			Connections: []SourceConnectionRef{testConnRef{name: "db"}}}},
		func(ctx Item, r Record[In]) error { return nil })
	if ref.Name() != "b.run" {
		t.Fatalf("ref = %q", ref.Name())
	}
	ops := app.Operations()
	if len(ops) != 1 || ops[0].Kind != OpBatch || ops[0].Version != 2 || !ops[0].Keyed {
		t.Fatalf("ops = %+v", ops)
	}
}
