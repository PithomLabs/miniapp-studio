package execb

// G2-09a read-capability proofs: ctx threading (cancel
// mid-read), output bounds at the adapter boundary, and
// bind-time read-only enforcement. Hermetic httptest doubles.

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	sdkpolicy "github.com/PithomLabs/miniapp-studio/sdk/policy"
)

type readReq struct{ Msg string }
type readResp struct{ Msg string }

type readStub struct {
	id string
	fn func(ctx context.Context, conn sdk.Connection, req readReq) (readResp, error)
}

func (c readStub) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: c.id} }
func (c readStub) Read(ctx any, conn sdk.Connection, req readReq) (readResp, error) {
	return c.fn(ctx.(context.Context), conn, req)
}

func readHost(t *testing.T, pol sdkpolicy.Profile) *Host {
	t.Helper()
	h, err := NewHost(&fx.Driver{}, &pgxpool.Pool{}, idempotency.NewMemory(), pol)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func readDecl() sdk.CapabilityDeclaration {
	return sdk.CapabilityDeclaration{Name: "test.reader", Kind: sdk.CapabilityReadOnly,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.IdempotencyNotApplicable,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}}}
}

func TestReadCapabilityHappyAndBounds(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "hello-read")
	}))
	defer srv.Close()
	conn, err := fx.NewConn(&http.Client{Timeout: 5 * time.Second}, srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	h := readHost(t, sdkpolicy.Default())
	stub := readStub{id: "test.reader", fn: func(ctx context.Context, c sdk.Connection, req readReq) (readResp, error) {
		resp, err := c.Do(ctx, sdk.ProviderRequest{Method: "GET", Path: "/x"})
		if err != nil {
			return readResp{}, err
		}
		return readResp{Msg: string(resp.Body)}, nil
	}}
	if err := BindReadCapability(h, stub, readDecl(), conn); err != nil {
		t.Fatalf("bind read: %v", err)
	}
	r := &loadReader{host: h, invCtx: context.Background()}
	out, err := r.Read(sdk.CapabilityRef{ID: "test.reader"}, readReq{Msg: "q"})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if out.(readResp).Msg != "hello-read" {
		t.Fatalf("read out = %+v", out)
	}
	// Unbound capability fails closed.
	if _, err := r.Read(sdk.CapabilityRef{ID: "test.absent"}, readReq{}); err == nil {
		t.Fatal("unbound read accepted")
	}
	// Mutating declaration refused at bind time.
	bad := readDecl()
	bad.Kind = sdk.CapabilityMutatingEffect
	bad.Idempotency = sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID, Scope: "x",
		Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}}
	if err := BindReadCapability(h, stub, bad, conn); err == nil {
		t.Fatal("mutating decl bound as read capability")
	}
}

func TestReadCapabilityCancelAndOversize(t *testing.T) {
	// Cancel mid-read: handler blocks until request ctx ends.
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
		_, _ = io.WriteString(w, "late")
	}))
	defer srv.Close()
	defer close(release)
	conn, err := fx.NewConn(&http.Client{Timeout: 5 * time.Second}, srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	h := readHost(t, sdkpolicy.Default())
	stub := readStub{id: "test.reader", fn: func(ctx context.Context, c sdk.Connection, req readReq) (readResp, error) {
		resp, err := c.Do(ctx, sdk.ProviderRequest{Method: "GET", Path: "/slow"})
		if err != nil {
			return readResp{}, err
		}
		return readResp{Msg: string(resp.Body)}, nil
	}}
	if err := BindReadCapability(h, stub, readDecl(), conn); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	r := &loadReader{host: h, invCtx: ctx}
	if _, err := r.Read(sdk.CapabilityRef{ID: "test.reader"}, readReq{}); err == nil {
		t.Fatal("cancelled read accepted")
	}
	if time.Since(start) > 4*time.Second {
		t.Fatalf("cancel took %v (ctx not threaded into read)", time.Since(start))
	}

	// Oversize output refused at adapter boundary.
	big := readHost(t, func() sdkpolicy.Profile { p := sdkpolicy.Default(); p.MaxResultBytes = 16; return p }())
	bigStub := readStub{id: "test.reader", fn: func(ctx context.Context, c sdk.Connection, req readReq) (readResp, error) {
		return readResp{Msg: strings.Repeat("x", 100)}, nil
	}}
	if err := BindReadCapability(big, bigStub, readDecl(), conn); err != nil {
		t.Fatal(err)
	}
	br := &loadReader{host: big, invCtx: context.Background()}
	if _, err := br.Read(sdk.CapabilityRef{ID: "test.reader"}, readReq{}); err == nil ||
		!strings.Contains(fmt.Sprint(err), "exceeds bound") {
		t.Fatalf("oversize read err = %v, want exceeds bound", err)
	}
}
