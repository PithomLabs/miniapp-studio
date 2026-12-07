package sdk

import (
	"testing"
)

func TestTaskEffectDispatch(t *testing.T) {
	var gotSite, gotID string
	var gotIn any
	h := TaskHooks{Effect: func(site string, cap CapabilityRef, in any) (any, error) {
		gotSite, gotID, gotIn = site, cap.ID, in
		return "resp", nil
	}}
	task := NewTask("ten1", "u1", h)
	if TenantOf(task) != "ten1" || PrincipalOf(task) != "u1" {
		t.Fatal("task carriers wrong")
	}
	out, err := Effect(task, "site-1", CapabilityRef{ID: "mailer"}, "payload")
	if err != nil || out != "resp" {
		t.Fatalf("out=%v err=%v", out, err)
	}
	if gotSite != "site-1" || gotID != "mailer" || gotIn != "payload" {
		t.Fatalf("hook got %q %q %v", gotSite, gotID, gotIn)
	}
	mustPanic(t, "unbound task", func() {
		_, _ = Effect(NewTask("t", "u", TaskHooks{}), "s", CapabilityRef{}, nil)
	})
	mustPanic(t, "foreign ctx", func() { _, _ = Effect("nope", "s", CapabilityRef{}, nil) })
	mustPanic(t, "nil ctx", func() { _, _ = Effect(nil, "s", CapabilityRef{}, nil) })
	mustPanic(t, "empty site", func() { _, _ = Effect(task, "", CapabilityRef{}, nil) })
	mustPanic(t, "empty tenant", func() { NewTask("", "u", h) })
	if TenantOf(nil) != "" || PrincipalOf(nil) != "" {
		t.Fatal("nil task carriers non-empty")
	}
}

func TestLoadTxDispatch(t *testing.T) {
	task := NewTask("ten1", "u1", TaskHooks{
		Load: func(site string, fn any) ([]byte, error) { return []byte(`{"n":1}`), nil },
		Tx:   func(site string, fn any) ([]byte, error) { return []byte(`{"n":2}`), nil },
	})
	type N struct {
		N int `json:"n"`
	}
	out, err := LoadAs[N](task, "s", func(r LoadReader) (N, error) { return N{}, nil })
	if err != nil || out.N != 1 {
		t.Fatalf("LoadAs = %+v, %v", out, err)
	}
	out2, err := TxAs[N](task, "s", func(w Writer) (N, error) { return N{}, nil })
	if err != nil || out2.N != 2 {
		t.Fatalf("TxAs = %+v, %v", out2, err)
	}
	if _, err := Load(task, "s", 42); err != nil {
		t.Fatalf("dynamic Load = %v", err)
	}
	mustPanic(t, "unbound Load", func() {
		_, _ = Load(NewTask("t", "u", TaskHooks{}), "s", nil)
	})
	mustPanic(t, "foreign Load", func() { _, _ = Load("x", "s", nil) })
	mustPanic(t, "empty site Tx", func() { _, _ = Tx(task, "", nil) })
}

func TestItemDispatch(t *testing.T) {
	var gotSite string
	h := TaskHooks{
		Effect: func(site string, cap CapabilityRef, in any) (any, error) { gotSite = site; return "ok", nil },
		Load:   func(site string, fn any) ([]byte, error) { return []byte(`1`), nil },
		Tx:     func(site string, fn any) ([]byte, error) { return []byte(`2`), nil },
	}
	item := NewItem("ten1", "u1", "r-7", h)
	if RecordOf(item) != "r-7" {
		t.Fatal("item record wrong")
	}
	if item.Context() == nil {
		t.Fatal("item ctx nil")
	}
	if _, err := Effect(item, "es", CapabilityRef{ID: "c"}, nil); err != nil || gotSite != "es" {
		t.Fatalf("effect: %v %q", err, gotSite)
	}
	if _, err := Load(item, "ls", func(LoadReader) (int, error) { return 0, nil }); err != nil {
		t.Fatalf("load: %v", err)
	}
	if _, err := Tx(item, "ts", func(Writer) (int, error) { return 0, nil }); err != nil {
		t.Fatalf("tx: %v", err)
	}
	mustPanic(t, "empty record", func() { NewItem("t", "u", "", h) })
	mustPanic(t, "unbound item", func() {
		_, _ = Effect(NewItem("t", "u", "r", TaskHooks{}), "s", CapabilityRef{}, nil)
	})
	if RecordOf(nil) != "" {
		t.Fatal("nil item record non-empty")
	}
}
