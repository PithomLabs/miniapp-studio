package flowtranslate

// Translator battery (ADR-0019 proof condition): the accept
// fixture must extract the exact site order + pins with a
// stable fingerprint (fidelity); every reject fixture must
// diagnose (never silently accept). One case per rule — a rule
// without a fixture does not exist.

import (
	"strings"
	"testing"
)

func TestTranslateAccept(t *testing.T) {
	ms, err := Translate("testdata", []string{"ok_flow.go"})
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	if len(ms) != 2 {
		t.Fatalf("manifests = %d, want 2", len(ms))
	}
	m := ms[0]
	want := []Site{
		{Name: "profile", Verb: "Load"},
		{Name: "send", Verb: "Effect", Cap: "demo.mailer"},
		{Name: "approval", Verb: "Wait", Signal: "approve"},
		{Name: "settle", Verb: "Sleep"},
		{Name: "commit", Verb: "Tx"},
	}
	if len(m.Sites) != len(want) {
		t.Fatalf("sites = %+v", m.Sites)
	}
	for i, w := range want {
		if m.Sites[i] != w {
			t.Fatalf("site %d = %+v, want %+v", i, m.Sites[i], w)
		}
	}
	if m.Flow != "approve.flow" || m.Handler != "approveFlow" || m.Subset != SubsetVersion {
		t.Fatalf("manifest = %+v", m)
	}
	if m.Fingerprint == "" || m.Fingerprint != FingerprintOf(m.Flow, m.Handler, m.Sites) {
		t.Fatalf("fingerprint = %q", m.Fingerprint)
	}
	// Second flow: literal handler, string signal pin.
	lit := ms[1]
	if lit.Flow != "ping.flow" || !strings.HasPrefix(lit.Handler, "literal@") {
		t.Fatalf("literal manifest = %+v", lit)
	}
	if len(lit.Sites) != 1 || lit.Sites[0] != (Site{Name: "ping", Verb: "Wait", Signal: "ping-signal"}) {
		t.Fatalf("literal sites = %+v", lit.Sites)
	}
	// Fidelity: re-extraction reproduces byte-identically.
	ms2, err := Translate("testdata", []string{"ok_flow.go"})
	if err != nil {
		t.Fatal(err)
	}
	if ms2[0].Fingerprint != m.Fingerprint || ms2[1].Fingerprint != lit.Fingerprint {
		t.Fatal("re-extraction diverged (fidelity gate broken)")
	}
}

func TestTranslateRejects(t *testing.T) {
	header := `package demo

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var app = miniapp.New("d")

type In struct{ ID string }

`
	mkFlow := func(body string) string {
		return header + `func f(ctx miniapp.Run, in In) (string, error) {
` + body + `
}

var _ = miniapp.Flow(app, "f.run", miniapp.Spec[In]{Permission: "f",
	LogicalKey: func(in In) string { return in.ID }, Version: 1},
	f)
`
	}
	cases := map[string]string{
		"if-branch":          "if in.ID == \"x\" {\n return \"a\", nil\n}\nreturn \"b\", nil",
		"if-else":            "if err == nil {\n return \"a\", nil\n} else {\n return \"b\", nil\n}",
		"for-loop":           "for i := 0; i < 3; i++ {\n}\nreturn \"\", nil",
		"range-loop":         "for _, x := range in.ID {\n _ = x\n}\nreturn \"\", nil",
		"switch":             "switch in.ID {\ncase \"x\":\n return \"a\", nil\n}\nreturn \"b\", nil",
		"goto":               "goto done\ndone:\nreturn \"\", nil",
		"go-stmt":            "go func() {}()\nreturn \"\", nil",
		"defer-closure":      "defer func() {}()\nreturn \"\", nil",
		"defer-foreign":      "defer cleanup()\nreturn \"\", nil",
		"panic-call":         "panic(\"boom\")",
		"recover-call":       "_ = recover()\nreturn \"\", nil",
		"nonliteral-site":    "s := \"dyn\"\n_, err := miniapp.Effect(ctx, s, miniapp.CapabilityRef{ID: \"c\"}, in)\nif err != nil {\n return \"\", err\n}\nreturn \"\", nil",
		"dup-site":           "_, err := miniapp.Effect(ctx, \"s\", miniapp.CapabilityRef{ID: \"c\"}, in)\nif err != nil {\n return \"\", err\n}\n_, err = miniapp.Effect(ctx, \"s\", miniapp.CapabilityRef{ID: \"c\"}, in)\nif err != nil {\n return \"\", err\n}\nreturn \"\", nil",
		"unchecked-error":    "_, err := miniapp.Effect(ctx, \"s\", miniapp.CapabilityRef{ID: \"c\"}, in)\n_, err2 := miniapp.Effect(ctx, \"t\", miniapp.CapabilityRef{ID: \"c\"}, in)\nif err2 != nil {\n return \"\", err2\n}\n_ = err\nreturn \"\", nil",
		"blank-error":        "_, _ = miniapp.Effect(ctx, \"s\", miniapp.CapabilityRef{ID: \"c\"}, in)\nreturn \"\", nil",
		"overwritten-error":  "_, err := miniapp.Effect(ctx, \"s\", miniapp.CapabilityRef{ID: \"c\"}, in)\nerr = nil\nreturn \"\", err",
		"foreign-ctx":        "_, err := miniapp.Effect(other, \"s\", miniapp.CapabilityRef{ID: \"c\"}, in)\nif err != nil {\n return \"\", err\n}\nreturn \"\", nil",
		"package-var":        "_ = pkgVar\nreturn \"\", nil",
		"method-call":        "_, err := in.Validate()\nif err != nil {\n return \"\", err\n}\nreturn \"\", nil",
		"time-now":           "_ = time.Now()\nreturn \"\", nil",
		"time-local":         "_ = time.Local\nreturn \"\", nil",
		"unallowlisted-call": "_, err := os.Hostname()\nif err != nil {\n return \"\", err\n}\nreturn \"\", nil",
		"address-global":     "p := &pkgVar\n_ = p\nreturn \"\", nil",
		"nested-verb":        "_, err := miniapp.LoadAs(ctx, \"s\", func(r miniapp.LoadReader) (string, error) {\n _, err := miniapp.Effect(ctx, \"t\", miniapp.CapabilityRef{ID: \"c\"}, 1)\n return \"\", err\n})\nif err != nil {\n return \"\", err\n}\nreturn \"\", nil",
		"computed-cap":       "_, err := miniapp.Effect(ctx, \"s\", capFor(in), in)\nif err != nil {\n return \"\", err\n}\nreturn \"\", nil",
		"early-return":       "if in.ID == \"\" {\n return \"\", nil\n}\nreturn in.ID, nil",
		"nonterminal-plain":  "return \"\", nil\n_ = 1",
		"recursion":          "_, err := f(ctx, in)\nif err != nil {\n return \"\", err\n}\nreturn \"\", nil",
		"send-stmt":          "ch := make(chan int)\nch <- 1\nreturn \"\", nil",
		"select-stmt":        "select {\ndefault:\n}\nreturn \"\", nil",
		"type-switch":        "switch v := any(in).(type) {\ncase In:\n _ = v\n}\nreturn \"\", nil",
		"reserved-site":      "_, err := miniapp.Effect(ctx, \"return\", miniapp.CapabilityRef{ID: \"c\"}, in)\nif err != nil {\n return \"\", err\n}\nreturn \"\", nil",
		"raw-http":           "resp, err := http.Post(\"http://x\", \"text/plain\", nil)\nif err != nil {\n return \"\", err\n}\n_ = resp\nreturn \"\", nil",
	}
	_ = cases
	for name, body := range cases {
		src := mkFlow(body)
		ms, err := TranslateSource("main.go", src)
		if err == nil {
			t.Errorf("%s: ACCEPTED (sites %+v) — must diagnose", name, ms)
			continue
		}
		if !strings.Contains(err.Error(), "flow/") {
			t.Errorf("%s: error %v lacks flow/ rule", name, err)
		}
	}
}

// D-03 decl-resolution rejects: every Wait pin must be subscribed
// + declared with a valid disposition (one case per rule).
func TestTranslateSignalRejects(t *testing.T) {
	header := `package demo

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var app = miniapp.New("d")

type In struct{ ID string }

var sig = miniapp.Signal[string]{Name: "wake"}

`
	mkSigFlow := func(decl, sub string, body string) string {
		return header + decl + `func f(ctx miniapp.Run, in In) (string, error) {
` + body + `
}

var _ = miniapp.Flow(app, "f.run", miniapp.Spec[In]{Permission: "f",
	LogicalKey: func(in In) string { return in.ID }, Version: 1},
	` + sub + `f)
`
	}
	waitBody := `sig, err := miniapp.Wait(ctx, "gate", sig)
if err != nil {
 return "", err
}
_ = sig
return "", nil`
	cases := map[string]struct {
		decl string
		sub  string
		rule string
	}{
		// No WithSignals at all.
		"unsubscribed": {`var _ = miniapp.NewSignal[string]("wake", miniapp.Repeat(), miniapp.NoExpiry())

`, "", "flow/signal-unsubscribed"},
		// Subscribed, but no decl in file.
		"nodecl": {``, "miniapp.WithSignals(\"wake\"),\n\t", "flow/signal-nodecl"},
		// Decl without mode.
		"nomode": {`var _ = miniapp.NewSignal[string]("wake", miniapp.NoExpiry())

`, "miniapp.WithSignals(\"wake\"),\n\t", "flow/signal-baddecl"},
		// Decl without expiry disposition.
		"noexpiry": {`var _ = miniapp.NewSignal[string]("wake", miniapp.Repeat())

`, "miniapp.WithSignals(\"wake\"),\n\t", "flow/signal-baddecl"},
		// Approval without binder.
		"nobinder": {`var _ = miniapp.Approval[string, string, string]("wake", miniapp.NoExpiry())

`, "miniapp.WithSignals(\"wake\"),\n\t", "flow/signal-baddecl"},
	}
	for name, c := range cases {
		src := mkSigFlow(c.decl, c.sub, waitBody)
		_, err := TranslateSource("main.go", src)
		if err == nil {
			t.Errorf("%s: ACCEPTED — must diagnose", name)
			continue
		}
		if !strings.Contains(err.Error(), c.rule) {
			t.Errorf("%s: error %v lacks rule %s", name, err, c.rule)
		}
	}
	// Positive control: subscribed + declared + valid ⇒ accept.
	ok := mkSigFlow("var _ = miniapp.NewSignal[string](\"wake\", miniapp.Repeat(), miniapp.NoExpiry())\n\n",
		"miniapp.WithSignals(\"wake\"),\n\t", waitBody)
	ms, err := TranslateSource("main.go", ok)
	if err != nil {
		t.Fatalf("positive control rejected: %v", err)
	}
	if len(ms) != 1 || len(ms[0].Sites) != 1 || ms[0].Sites[0].Signal != "wake" {
		t.Fatalf("positive control sites = %+v", ms)
	}
}

func TestTranslateTxApproval(t *testing.T) {
	header := `package demo

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var app = miniapp.New("d")

type In struct{ ID string }

`
	mkFlow := func(body string) string {
		return header + `func f(ctx miniapp.Run, in In) (string, error) {
` + body + `
}

var _ = miniapp.Flow(app, "f.run", miniapp.Spec[In]{Permission: "f",
	LogicalKey: func(in In) string { return in.ID }, Version: 1},
	f)
`
	}
	applyBody := `_, err := miniapp.TxApproval(ctx, "apply", "sig.appr", func(wr miniapp.Writer) (string, error) {
	return "ok", nil
})
if err != nil {
	return "", err
}
return "ok", nil`
	ms, err := TranslateSource("main.go", mkFlow(applyBody))
	if err != nil {
		t.Fatalf("TxApproval rejected: %v", err)
	}
	if len(ms) != 1 || len(ms[0].Sites) != 1 {
		t.Fatalf("sites = %+v", ms)
	}
	got := ms[0].Sites[0]
	if got != (Site{Name: "apply", Verb: "Tx", Approval: "sig.appr"}) {
		t.Fatalf("site = %+v (want Tx + approval pin)", got)
	}
	// Typed form normalizes identically.
	typedBody := `_, err := miniapp.TxApprovalAs[string](ctx, "apply", "sig.appr", func(wr miniapp.Writer) (string, error) {
	return "ok", nil
})
if err != nil {
	return "", err
}
return "ok", nil`
	ms, err = TranslateSource("main.go", mkFlow(typedBody))
	if err != nil {
		t.Fatalf("TxApprovalAs rejected: %v", err)
	}
	if len(ms) != 1 || ms[0].Sites[0] != got {
		t.Fatalf("typed sites = %+v", ms)
	}
	// The mark is fingerprint-load-bearing (marked vs unmarked
	// same-flow diverge; unmarked flows hash exactly as before
	// — omitempty keeps their JSON byte-identical).
	plainBody := `_, err := miniapp.Tx(ctx, "apply", func(wr miniapp.Writer) (string, error) {
	return "ok", nil
})
if err != nil {
	return "", err
}
return "ok", nil`
	ms, err = TranslateSource("main.go", mkFlow(plainBody))
	if err != nil {
		t.Fatal(err)
	}
	if ms[0].Fingerprint == FingerprintOf("f.run", "f",
		[]Site{{Name: "apply", Verb: "Tx", Approval: "sig.appr"}}) {
		t.Fatal("marked and unmarked fingerprints COLLIDE (mark must be load-bearing)")
	}
	// Rejects: wrong arity, empty signal, non-literal fn.
	badArity := `_, err := miniapp.TxApproval(ctx, "apply", func(wr miniapp.Writer) (string, error) {
	return "ok", nil
})
if err != nil {
	return "", err
}
return "ok", nil`
	if _, err := TranslateSource("main.go", mkFlow(badArity)); err == nil {
		t.Error("3-arg TxApproval ACCEPTED (must diagnose arity)")
	}
	emptySig := `_, err := miniapp.TxApproval(ctx, "apply", "", func(wr miniapp.Writer) (string, error) {
	return "ok", nil
})
if err != nil {
	return "", err
}
return "ok", nil`
	if _, err := TranslateSource("main.go", mkFlow(emptySig)); err == nil {
		t.Error("empty-signal TxApproval ACCEPTED (must diagnose)")
	}
}
