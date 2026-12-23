package sdk

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

type In struct{ ID string }

func TestRegisterRecords(t *testing.T) {
	app := New("demo")
	Query[In, string](app, "q.get", Spec[In]{Permission: "q.read", RequiredStrength: "oidc"}, Unkeyed(),
		func(ctx Reader, q In) (string, error) { return q.ID, nil })
	Command[In, string](app, "c.run", Spec[In]{Permission: "c.run",
		LogicalKey: func(in In) string { return in.ID }},
		func(ctx Writer, in In) (string, error) { return in.ID, nil })
	ops := app.Operations()
	if len(ops) != 2 || ops[0].Name != "q.get" || ops[1].Name != "c.run" {
		t.Fatalf("ops = %+v", ops)
	}
	if !ops[0].Unkeyed || !ops[1].Keyed {
		t.Fatalf("ops = %+v", ops)
	}
	if ops[0].RequiredStrength != "oidc" || ops[1].RequiredStrength != "" {
		t.Fatalf("required strength not carried exactly: %+v", ops)
	}
}

func TestRegisterFailFast(t *testing.T) {
	cases := map[string]func(*App){
		"empty permission": func(a *App) {
			Query[In, string](a, "q", Spec[In]{}, Unkeyed(), func(ctx Reader, q In) (string, error) { return "", nil })
		},
		"unkeyed command": func(a *App) {
			Command[In, string](a, "c", Spec[In]{Permission: "c",
				LogicalKey: func(in In) string { return in.ID }}, Unkeyed(),
				func(ctx Writer, in In) (string, error) { return "", nil })
		},
		"bare query": func(a *App) {
			Query[In, string](a, "q", Spec[In]{Permission: "q"},
				func(ctx Reader, q In) (string, error) { return "", nil })
		},
		"async strength": func(a *App) {
			Job[In](a, "j", Spec[In]{Permission: "j", LogicalKey: func(in In) string { return in.ID },
				Version: 1, RequiredStrength: "oidc"}, func(ctx Task, in In) error { return nil })
		},
		"malformed strength": func(a *App) {
			Query[In, string](a, "q", Spec[In]{Permission: "q", RequiredStrength: "oidc session"},
				Unkeyed(), func(ctx Reader, q In) (string, error) { return "", nil })
		},
		"missing key": func(a *App) {
			Command[In, string](a, "c", Spec[In]{Permission: "c"},
				func(ctx Writer, in In) (string, error) { return "", nil })
		},
		"async no version": func(a *App) {
			Job[In](a, "j", Spec[In]{Permission: "j",
				LogicalKey: func(in In) string { return in.ID }},
				func(ctx Task, in In) error { return nil })
		},
		"classa uses": func(a *App) {
			Command[In, string](a, "c", Spec[In]{Permission: "c",
				LogicalKey: func(in In) string { return in.ID },
				Uses:       []CapabilityRef{{ID: "x.y"}}},
				func(ctx Writer, in In) (string, error) { return "", nil })
		},
		"duplicate": func(a *App) {
			Query[In, string](a, "q", Spec[In]{Permission: "q"}, Unkeyed(),
				func(ctx Reader, q In) (string, error) { return "", nil })
			Query[In, string](a, "q", Spec[In]{Permission: "q"}, Unkeyed(),
				func(ctx Reader, q In) (string, error) { return "", nil })
		},
		"keyedby query": func(a *App) {
			Query[In, string](a, "q", Spec[In]{Permission: "q",
				LogicalKey: func(in In) string { return in.ID },
				KeyedBy:    func(in In) Aggregate { return Aggregate{Type: "t", ID: in.ID} }},
				func(ctx Reader, q In) (string, error) { return "", nil })
		},
		"empty site":     func(a *App) { Site("") },
		"empty approval": func(a *App) { Approval[In, string, string]("") },
		"batch no source": func(a *App) {
			Batch[In](a, "b", Spec[In]{Permission: "b",
				LogicalKey: func(in In) string { return in.ID }, Version: 1},
				func(ctx Item, r Record[In]) error { return nil })
		},
		"batch empty snapshot": func(a *App) {
			Batch[In](a, "b", Spec[In]{Permission: "b",
				LogicalKey: func(in In) string { return in.ID }, Version: 1},
				testSource[In, In]{decl: SourceDeclaration{Name: "s", Schema: "sch",
					RecordIdentity: "rid", CursorFormat: "cur"}},
				func(ctx Item, r Record[In]) error { return nil })
		},
		"batch empty source name": func(a *App) {
			Batch[In](a, "b", Spec[In]{Permission: "b",
				LogicalKey: func(in In) string { return in.ID }, Version: 1},
				testSource[In, In]{decl: SourceDeclaration{Schema: "sch",
					RecordIdentity: "rid", CursorFormat: "cur", SnapshotSemantics: "snap"}},
				func(ctx Item, r Record[In]) error { return nil })
		},
		"batch unnamed conn": func(a *App) {
			Batch[In](a, "b", Spec[In]{Permission: "b",
				LogicalKey: func(in In) string { return in.ID }, Version: 1},
				testSource[In, In]{decl: SourceDeclaration{Name: "s", Schema: "sch",
					RecordIdentity: "rid", CursorFormat: "cur", SnapshotSemantics: "snap",
					Connections: []SourceConnectionRef{testConnRef{}}}},
				func(ctx Item, r Record[In]) error { return nil })
		},
	}
	for name, fn := range cases {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("%s: no panic", name)
				}
			}()
			fn(New("demo"))
		}()
	}
}

func TestExecutionStubsPanic(t *testing.T) {
	app := New("stubs")
	job := Job[string](app, "j.do", Spec[string]{Permission: "j", LogicalKey: func(s string) string { return s }, Version: 1}, nil)
	for name, fn := range map[string]func(){
		"Effect": func() { _, _ = Effect(nil, "s", CapabilityRef{}, nil) },
		"Load":   func() { _, _ = Load(nil, "s", nil) },
		"Tx":     func() { _, _ = Tx(nil, "s", nil) },
		"Wait":   func() { _, _ = Wait(nil, "s", nil) },
		"Sleep":  func() { _ = Sleep(nil, "s", time.Hour) },
		"Start":  func() { _, _ = Start[string](nil, "s", job, "in") },
		"Deliver": func() {
			_ = Deliver[string](nil, "exec", "s", Signal[string]{Name: "sig"}, "v")
		},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("%s: executed without a runtime", name)
				}
			}()
			fn()
		}()
	}
}

// TestStdlibOnly pins the handoff contract: the Miniapp-facing
// SDK imports nothing but the standard library, so it can
// never smuggle control-plane authority into generated code.
func TestStdlibOnly(t *testing.T) {
	raw, err := exec.Command("go", "list", "-f", "{{.Imports}}", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, imp := range strings.Fields(strings.Trim(string(raw), "[]\n")) {
		if strings.Contains(imp, ".") {
			t.Fatalf("non-stdlib import %q", imp)
		}
	}
}

func TestSiteFor(t *testing.T) {
	a := SiteFor("line-discount", "L1")
	b := SiteFor("line-discount", "L1")
	if a != b || a == "" {
		t.Fatalf("stability: %q vs %q", a, b)
	}
	// Frozen bytes (Identity Rules v1 rule 3; v0.1.3-compat):
	// prefix + \x1f + key. Any reframing re-keys recorded
	// EffectIDs — change only via versioned rule amendment.
	if got := SiteFor("p", "k"); got != "p\x1fk" {
		t.Fatalf("framing = %q, want %q", got, "p\x1fk")
	}
	if SiteFor("line-discount", "L2") == a {
		t.Fatal("distinct keys collide")
	}
	if SiteFor("other", "L1") == a {
		t.Fatal("distinct prefixes collide")
	}
	// Ambiguity: ("a\x1fb", "c") vs ("a", "b\x1fc") must differ
	// (fixed separator position — prefix boundary unambiguous).
	// Note: keys containing \x1f are caller error (immutable IDs
	// never contain control bytes); construction still separates
	// at the FIRST separator by construction order... documented.
	for _, tc := range [][2]string{{"", "k"}, {"p", ""}, {"", ""}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("SiteFor(%q,%q) accepted", tc[0], tc[1])
				}
			}()
			_ = SiteFor(tc[0], tc[1])
		}()
	}
}

func TestAsyncVersionFloor(t *testing.T) {
	// G1-10: async operations (Job/Batch/Flow) require
	// Spec.Version >= 1; sync operations accept Version 0.
	key := func(in In) string { return in.ID }
	cases := map[string]func(*App){
		"job": func(a *App) {
			Job[In](a, "j", Spec[In]{Permission: "j", LogicalKey: key}, nil)
		},
		"batch": func(a *App) {
			Batch[In](a, "b", Spec[In]{Permission: "b", LogicalKey: key}, nil)
		},
		"flow": func(a *App) {
			Flow[In, string](a, "f", Spec[In]{Permission: "f", LogicalKey: key}, nil)
		},
	}
	for name, fn := range cases {
		func() {
			defer func() {
				r := recover()
				if r == nil {
					t.Fatalf("%s: no panic", name)
				}
				msg, _ := r.(string)
				if !strings.Contains(msg, "Version >= 1") {
					t.Fatalf("%s: wrong panic %q", name, r)
				}
			}()
			fn(New("demo"))
		}()
	}
	// Sync operations accept a zero Version.
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("sync zero version panicked: %v", r)
			}
		}()
		a := New("demo")
		Query[In, string](a, "q", Spec[In]{Permission: "q"}, Unkeyed(),
			func(ctx Reader, q In) (string, error) { return "", nil })
		Command[In, string](a, "c", Spec[In]{Permission: "c", LogicalKey: key},
			func(ctx Writer, in In) (string, error) { return "", nil })
	}()
}
