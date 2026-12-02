package gateway

// W2-attributed tests for the Studio-side bridge transport.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/intake"
)

func stubBridge(t *testing.T, status int, body string) (*httptest.Server, *BoxBridge) {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/gw/v1/command" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	b := NewBoxBridge(srv.URL, testKey32(t), "bridge-1")
	b.Client.HTTP = srv.Client()
	return srv, b
}

func testKey32(t *testing.T) []byte {
	t.Helper()
	return []byte("0123456789abcdef0123456789abcdef")
}

func TestBoxBridgeListPage(t *testing.T) {
	ctx := context.Background()
	_, b := stubBridge(t, 200, `{"entries":[{"id":"1","name":"a","type":"file","version":"v1","size":3}],"next_marker":"m"}`)
	resp, err := b.ListPage(ctx, intake.PollRequest{FolderID: "f"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Entries) != 1 || resp.NextMarker != "m" {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestBoxBridgeMapsStatuses(t *testing.T) {
	ctx := context.Background()
	_, b := stubBridge(t, 503, `{"error":"rate_limited","code":"rate_limited","retry_after_seconds":9}`)
	if _, err := b.ListPage(ctx, intake.PollRequest{}); err == nil {
		t.Fatal("503 accepted")
	} else {
		var rl *intake.RateLimitedError
		if !errors.As(err, &rl) || rl.RetryAfter != 9*time.Second {
			t.Fatalf("503 gave %v", err)
		}
	}
	_, b = stubBridge(t, 403, `{"error":"nope","code":"scope"}`)
	if _, err := b.ListPage(ctx, intake.PollRequest{}); err == nil {
		t.Fatal("403 accepted")
	} else {
		var se *intake.ScopeError
		if !errors.As(err, &se) {
			t.Fatalf("403 gave %v", err)
		}
	}
	_, b = stubBridge(t, 400, `{"error":"bad","code":"refused"}`)
	if _, err := b.ListPage(ctx, intake.PollRequest{}); err == nil {
		t.Fatal("400 accepted")
	} else {
		var fe *intake.FatalError
		if !errors.As(err, &fe) {
			t.Fatalf("400 gave %v", err)
		}
	}
}

func TestBoxBridgeDownload(t *testing.T) {
	ctx := context.Background()
	_, b := stubBridge(t, 200, `{"data":"Ynl0ZXM=","version":"v1"}`)
	resp, err := b.Download(ctx, intake.DownloadRequest{FileID: "f"})
	if err != nil {
		t.Fatal(err)
	}
	if string(resp.Data) != "bytes" {
		t.Fatalf("data = %q", resp.Data)
	}
}
