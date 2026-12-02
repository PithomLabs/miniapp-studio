package intake

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeSurface struct {
	entries []BoxEntry
	next    string
	listErr error
	data    map[string][]byte
	dlErr   error
	sawAuth bool
}

func (f *fakeSurface) ListFolder(_ context.Context, _ string, _ string, _ int) ([]BoxEntry, string, error) {
	return f.entries, f.next, f.listErr
}

func (f *fakeSurface) Download(_ context.Context, fileID string) ([]byte, error) {
	if f.dlErr != nil {
		return nil, f.dlErr
	}
	return f.data[fileID], nil
}

func TestServeListPageAllowList(t *testing.T) {
	ctx := context.Background()
	s := &fakeSurface{entries: []BoxEntry{{ID: "1", Name: "a", Type: "file", Version: "v1"}}}
	if _, err := ServeListPage(ctx, s, []string{"f1"}, PollRequest{FolderID: "f2"}); err == nil {
		t.Fatal("foreign folder accepted")
	} else {
		var scope *ScopeError
		if !errors.As(err, &scope) {
			t.Fatalf("foreign folder gave non-scope %v", err)
		}
	}
	if _, err := ServeListPage(ctx, s, nil, PollRequest{FolderID: "f1"}); err == nil {
		t.Fatal("empty allow-list accepted")
	}
	if _, err := ServeListPage(ctx, s, []string{"f1"}, PollRequest{FolderID: "f1"}); err != nil {
		t.Fatalf("listed folder refused: %v", err)
	}
	if _, err := ServeListPage(ctx, nil, []string{"f1"}, PollRequest{FolderID: "f1"}); err == nil {
		t.Fatal("nil surface accepted")
	}
}

func TestServeListPageCaps(t *testing.T) {
	ctx := context.Background()
	big := make([]BoxEntry, MaxPageEntries+1)
	for i := range big {
		big[i] = BoxEntry{ID: "x", Type: "file", Version: "v"}
	}
	if _, err := ServeListPage(ctx, &fakeSurface{entries: big}, []string{"f"}, PollRequest{FolderID: "f"}); err == nil {
		t.Fatal("over-limit page accepted")
	}
	huge := []BoxEntry{{ID: "x", Type: "file", Version: "v", Size: MaxChunkBytes + 1}}
	if _, err := ServeListPage(ctx, &fakeSurface{entries: huge}, []string{"f"}, PollRequest{FolderID: "f"}); err != nil {
		t.Fatalf("byte-heavy listing refused at list time (chunking owns bytes now): %v", err)
	}
	neg := []BoxEntry{{ID: "x", Type: "file", Version: "v", Size: -1}}
	if _, err := ServeListPage(ctx, &fakeSurface{entries: neg}, []string{"f"}, PollRequest{FolderID: "f"}); err == nil {
		t.Fatal("negative declared size accepted")
	}
	bad := []BoxEntry{{ID: "", Type: "file", Version: "v"}}
	if _, err := ServeListPage(ctx, &fakeSurface{entries: bad}, []string{"f"}, PollRequest{FolderID: "f"}); err == nil {
		t.Fatal("identity-less entry accepted")
	}
}

func TestServeDownloadCaps(t *testing.T) {
	ctx := context.Background()
	s := &fakeSurface{data: map[string][]byte{"ok": []byte("bytes")}}
	got, err := ServeDownload(ctx, s, []string{"f"}, DownloadRequest{FolderID: "f", FileID: "ok"})
	if err != nil || string(got.Data) != "bytes" {
		t.Fatalf("download = %q %v", got.Data, err)
	}
	if _, err := ServeDownload(ctx, s, []string{"f"}, DownloadRequest{FolderID: "g", FileID: "ok"}); err == nil {
		t.Fatal("foreign folder download accepted")
	}
}

func TestGatewayClientTaxonomy(t *testing.T) {
	ctx := context.Background()
	var sawAuth bool
	var sawPaths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			sawAuth = true
		}
		sawPaths = append(sawPaths, r.URL.Path)
		switch {
		case strings.Contains(r.URL.Path, "/folders/ok/"):
			w.Write([]byte(`{"entries":[{"id":"1","name":"a","type":"file","size":3,"etag":"v1"}],"next_marker":""}`))
		case strings.Contains(r.URL.Path, "/folders/empty/"):
			w.Write([]byte(`{"entries":[]}`))
		case strings.Contains(r.URL.Path, "/folders/ratelimited/"):
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(http.StatusTooManyRequests)
		case strings.Contains(r.URL.Path, "/folders/boom/"):
			w.WriteHeader(http.StatusInternalServerError)
		case strings.Contains(r.URL.Path, "/folders/denied/"):
			w.WriteHeader(http.StatusForbidden)
		case strings.Contains(r.URL.Path, "/files/f1/content"):
			w.Write([]byte("file-bytes"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	c := &GatewayBoxClient{Base: srv.URL, Client: srv.Client()}

	entries, next, err := c.ListFolder(ctx, "ok", "", 0)
	if err != nil || len(entries) != 1 || entries[0].Version != "v1" || next != "" {
		t.Fatalf("list = %+v %q %v", entries, next, err)
	}
	if _, _, err := c.ListFolder(ctx, "empty", "m", 50); err != nil {
		t.Fatalf("empty list: %v", err)
	}
	if _, _, err := c.ListFolder(ctx, "ratelimited", "", 0); err == nil {
		t.Fatal("429 accepted")
	} else {
		var rl *RateLimitedError
		if !errors.As(err, &rl) || rl.RetryAfter != 7*time.Second {
			t.Fatalf("429 gave %v", err)
		}
	}
	if _, _, err := c.ListFolder(ctx, "boom", "", 0); err == nil {
		t.Fatal("500 accepted")
	} else {
		var te *TransientError
		if !errors.As(err, &te) {
			t.Fatalf("500 gave non-transient %v", err)
		}
	}
	if _, _, err := c.ListFolder(ctx, "denied", "", 0); err == nil {
		t.Fatal("403 accepted")
	} else {
		var se *ScopeError
		if !errors.As(err, &se) {
			t.Fatalf("403 gave non-scope %v", err)
		}
	}
	data, err := c.Download(ctx, "f1")
	if err != nil || string(data) != "file-bytes" {
		t.Fatalf("download = %q %v", data, err)
	}
	if sawAuth {
		t.Fatal("client sent Authorization (gateway must inject)")
	}
	for _, p := range sawPaths {
		if !strings.HasPrefix(p, "/2.0/") {
			t.Fatalf("client path %q lacks the /2.0 segment", p)
		}
	}
}
