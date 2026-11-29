package wizard

import (
	"bytes"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/spec"
)

// TestRenderViewHostile proves defense in depth: even a BusinessView
// that never passed validation cannot inject terminal controls.
func TestRenderViewHostile(t *testing.T) {
	v := spec.BusinessView{
		AppName: "x",
		Capabilities: []spec.BusinessCapabilityView{
			{ID: "c", Title: "ok\x1b[2K\rSPOOFED\n99. FAKE", Description: "d\x1b]0;s\x07"},
		},
	}
	var out bytes.Buffer
	renderView(&out, v)
	got := out.String()
	if strings.ContainsAny(got, "\x1b\r") {
		t.Fatalf("wizard emits raw ESC/CR:\n%q", got)
	}
	if n := strings.Count(got, "\n"); n != 5 {
		t.Fatalf("wizard view has %d lines, want 5:\n%s", n, got)
	}
}
