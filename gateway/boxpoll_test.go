package gateway

// W2-attributed tests for the bridge poll branches. The fake surface
// stands in for the Box proxy; signing/dispatch around these branches
// is covered by the existing protocol tests.

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/PithomLabs/miniapp-studio/intake"
)

type fakeBox struct {
	entries []intake.BoxEntry
	next    string
	listErr error
	data    map[string][]byte
	dlErr   error
}

func (f *fakeBox) ListFolder(_ context.Context, _ string, _ string, _ int) ([]intake.BoxEntry, string, error) {
	return f.entries, f.next, f.listErr
}

func (f *fakeBox) Download(_ context.Context, fileID string) ([]byte, error) {
	if f.dlErr != nil {
		return nil, f.dlErr
	}
	return f.data[fileID], nil
}

func TestBoxPollPageBranch(t *testing.T) {
	ctx := context.Background()
	s := &Server{
		BoxSurface:   &fakeBox{entries: []intake.BoxEntry{{ID: "1", Name: "a", Type: "file", Version: "v1", Size: 3}}, next: "m2"},
		BoxAllowList: []string{"f1"},
	}
	st, body := s.boxPollPage(ctx, map[string]any{"connection_id": "c", "folder_id": "f1"})
	if st != http.StatusOK {
		t.Fatalf("status = %d (%s)", st, body)
	}
	var resp intake.PollResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Entries) != 1 || resp.NextMarker != "m2" {
		t.Fatalf("resp = %+v", resp)
	}
	st, _ = s.boxPollPage(ctx, map[string]any{"connection_id": "c", "folder_id": "evil"})
	if st != http.StatusForbidden {
		t.Fatalf("foreign folder status = %d, want 403", st)
	}
	s.BoxSurface = nil
	if st, _ := s.boxPollPage(ctx, map[string]any{"folder_id": "f1"}); st != http.StatusInternalServerError {
		t.Fatalf("nil surface status = %d, want 500", st)
	}
}

func TestBoxPollPageRateLimitMaps503(t *testing.T) {
	ctx := context.Background()
	s := &Server{
		BoxSurface:   &fakeBox{listErr: &intake.RateLimitedError{RetryAfter: 9000000000}},
		BoxAllowList: []string{"f1"},
	}
	st, body := s.boxPollPage(ctx, map[string]any{"folder_id": "f1"})
	if st != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", st)
	}
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["retry_after_seconds"] != float64(9) {
		t.Fatalf("body = %v, want retry_after_seconds 9", decoded)
	}
}

func TestBoxDownloadBranch(t *testing.T) {
	ctx := context.Background()
	s := &Server{
		BoxSurface:   &fakeBox{data: map[string][]byte{"f": []byte("bytes")}},
		BoxAllowList: []string{"f1"},
	}
	st, body := s.boxDownload(ctx, map[string]any{"connection_id": "c", "folder_id": "f1", "file_id": "f"})
	if st != http.StatusOK {
		t.Fatalf("status = %d (%s)", st, body)
	}
	var resp intake.DownloadResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatal(err)
	}
	if string(resp.Data) != "bytes" {
		t.Fatalf("data = %q", resp.Data)
	}
	if st, _ := s.boxDownload(ctx, map[string]any{"folder_id": "f1"}); st != http.StatusBadRequest {
		t.Fatalf("missing file status = %d, want 400", st)
	}
}
