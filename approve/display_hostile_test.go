package approve

import (
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/spec"
)

const hostileTitle = "ok\x1b[2K\rSPOOFED\n  Must ask before: FORGED"
const hostileTenant = "t1\nTenant: FORGED TENANT"

// hostileSpec bypasses validation deliberately: rendering must stay
// safe even for inputs that never went through Validate.
func hostileSpec() *spec.MiniappSpec {
	return &spec.MiniappSpec{
		App: spec.AppSection{ID: "x", Name: hostileTitle, Owner: hostileTenant},
		Business: spec.BusinessSection{Capabilities: []spec.BusinessCapability{
			{ID: "c1", Title: hostileTitle, Description: "d\x1b]0;spoof\x07"},
		}},
		Data: spec.DataSection{Entities: []spec.Entity{{Name: "invoices"}}},
	}
}

func assertNoTerminalAbuse(t *testing.T, out, where string) {
	t.Helper()
	if strings.ContainsAny(out, "\x1b\r") {
		t.Fatalf("%s emits raw ESC/CR:\n%q", where, out)
	}
	// Section structure survives in order.
	want := []string{"It will:", "Permissions:", "Tenant:", "Status:"}
	last := -1
	for _, h := range want {
		i := strings.Index(out, h)
		if i < 0 || i < last {
			t.Fatalf("%s lost section %q:\n%s", where, h, out)
		}
		last = i
	}
}

// cleanTwin renders the same shape with benign strings: the hostile
// card must have an identical line structure (no injected rows).
func lineCount(t *testing.T, out string) int {
	t.Helper()
	return strings.Count(out, "\n")
}

func TestRenderCardHostile(t *testing.T) {
	var out strings.Builder
	RenderCard(&out, hostileSpec(), CardStatus{Validation: "passed"})
	assertNoTerminalAbuse(t, out.String(), "card")
	clean := hostileSpec()
	clean.App.Name, clean.App.Owner = "Name", "tenant"
	clean.Business.Capabilities[0].Title = "Title"
	clean.Business.Capabilities[0].Description = "Desc"
	var want strings.Builder
	RenderCard(&want, clean, CardStatus{Validation: "passed"})
	if lineCount(t, out.String()) != lineCount(t, want.String()) {
		t.Fatalf("hostile card has %d lines, clean has %d:\n%s",
			lineCount(t, out.String()), lineCount(t, want.String()), out.String())
	}
	// The true content is still recognizable (sanitized, not dropped).
	if !strings.Contains(out.String(), "ok\uFFFD") {
		t.Fatalf("sanitized marker missing:\n%s", out.String())
	}
}

func TestCeremonyHostileBinding(t *testing.T) {
	b := Binding{AppID: "a\x1bb", Operation: "deploy\r\n  operation:  stop",
		Target: "x\nTarget: FORGED", SpecDigest: "00", BundleDigest: "11"}
	fp := b.Fingerprint()
	var out strings.Builder
	rec, err := Ceremony(&out, strings.NewReader("approve "+fp[:12]+"\n"), true, b)
	if err != nil {
		t.Fatalf("Ceremony: %v", err)
	}
	if rec == nil {
		t.Fatal("no record")
	}
	assertNoCeremonyAbuse(t, out.String())
}

func assertNoCeremonyAbuse(t *testing.T, out string) {
	t.Helper()
	if strings.ContainsAny(out, "\x1b\r") {
		t.Fatalf("ceremony emits raw ESC/CR:\n%q", out)
	}
	// Fixed 8-line display: no injected rows possible.
	if n := strings.Count(out, "\n"); n != 8 {
		t.Fatalf("ceremony has %d lines, want 8:\n%s", n, out)
	}
}
