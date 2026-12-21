package execb

// Gate 1 F01 consistency harness, runtime half.
//
// Binds declarations through the REAL Host and BindCapability /
// BindReadCapability paths, then dumps DeclaredCapabilities(). The
// root-module test (admit/capability_consistency_test.go) parses THIS
// file with go/types and compares its own extraction against the dump.
// One fixture file is the single source of truth, so the two views
// cannot drift.
//
// DB-gated: the B1 world needs a real pool and kernel store. Run on the
// Docker PG18 lane via scripts/admit/consistency.sh.

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

// helperDecl is deliberately built by a helper: the runtime accepts it,
// while static admission MUST reject it with v3/capability-unresolved.
func helperDecl() sdk.CapabilityDeclaration {
	return sdk.CapabilityDeclaration{
		Name: "cap.helper", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.NoProviderIdempotency,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}},
	}
}

// consistencyRead is a read capability for the zero-value shape.
type consistencyRead struct{ id string }

func (c *consistencyRead) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: c.id} }

func (c *consistencyRead) Read(ctx any, conn sdk.Connection, req followupIn) (sendResp, error) {
	return sendResp{Sent: true}, nil
}

func bindConsistencyDecls(t *testing.T, w *b1World, conn *fx.Conn) {
	t.Helper()
	// 1. Literal declaration (schema IDs included in the projection).
	if err := BindCapability(w.host, &httpCap{id: "cap.lit"}, sdk.CapabilityDeclaration{
		Name: "cap.lit", Kind: sdk.CapabilityMutatingEffect,
		RequestType: "followupIn", ResponseType: "sendResp",
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.NoProviderIdempotency,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}},
	}, conn); err != nil {
		t.Fatal(err)
	}
	// 2. Identical duplicate in the same build: idempotent (static view
	// collapses it; runtime keeps one entry).
	if err := BindCapability(w.host, &httpCap{id: "cap.lit"}, sdk.CapabilityDeclaration{
		Name: "cap.lit", Kind: sdk.CapabilityMutatingEffect,
		RequestType: "followupIn", ResponseType: "sendResp",
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.NoProviderIdempotency,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}},
	}, conn); err != nil {
		t.Fatal(err)
	}
	// 2. Zero value + field assignments (and a constant alias).
	var d sdk.CapabilityDeclaration
	d.Name = "cap.zero"
	const readOnly = sdk.CapabilityReadOnly
	d.Kind = readOnly
	d.Idempotency = sdk.ProviderIdempotency{Mode: sdk.IdempotencyNotApplicable,
		Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}}
	if err := BindReadCapability(w.host, &consistencyRead{id: "cap.zero"}, d, conn); err != nil {
		t.Fatal(err)
	}
	// 4. Helper-built: runtime accepts, static rejects (fail closed).
	if err := BindCapability(w.host, &httpCap{id: "cap.helper"}, helperDecl(), conn); err != nil {
		t.Fatal(err)
	}
	// 5. Dot-import declaration from the companion fixture file.
	bindDot(t, w.host, conn)
}

// TestAgentConsistencyDump writes the real runtime view for the AST
// comparison. Skipped without a database binding.
func TestAgentConsistencyDump(t *testing.T) {
	path := os.Getenv("AGENT_CONSISTENCY_DUMP")
	w := newB1World(t)
	conn, err := fx.NewConn(http.DefaultClient, w.srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	bindConsistencyDecls(t, w, conn)
	got := w.host.DeclaredCapabilities()
	for _, want := range []string{"cap.lit", "cap.zero", "cap.helper", "cap.dot"} {
		if _, ok := got[want]; !ok {
			t.Fatalf("runtime did not bind %q: %v", want, got)
		}
	}
	if path == "" {
		t.Logf("declared %d capabilities (set AGENT_CONSISTENCY_DUMP to write the dump)", len(got))
		return
	}
	raw, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}
