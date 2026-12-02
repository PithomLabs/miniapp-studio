package intake

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/artifact"
	"github.com/PithomLabs/miniapp-studio/orch"
)

// Page bounds (P2-1: listings bound ENTRY COUNT only — a page of
// metadata is small no matter what it declares; byte budgets apply
// at commit time where the worker splits oversized pages into
// bounded chunks). Per-file bytes reuse artifact.MaxFileBytes — a
// file larger than the pipeline accepts is parked, never truncated.
const (
	MaxPageEntries = 200
	// MaxChunkBytes bounds one commit chunk (worker splits pages by
	// declared size); fits maxFetchResponseBytes on the gateway path.
	MaxChunkBytes = 8 << 20
	// MaxChunkEntries bounds chunk row counts (statement shape).
	MaxChunkEntries = 100
)

// BoxEntry is one folder-listing row: identity + version metadata.
// No bytes ride in listings; downloads are a separate phase.
type BoxEntry struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"` // "file" or "folder"
	Version string `json:"version"`
	Size    int64  `json:"size"`
	SHA1    string `json:"sha1,omitempty"`
}

// BoxSurface lists and downloads through the Sprites gateway proxy.
// Auth is injected gateway-side: implementations MUST NOT set
// credentials (no Authorization header, no token query params).
type BoxSurface interface {
	ListFolder(ctx context.Context, folderID, marker string, limit int) (entries []BoxEntry, nextMarker string, err error)
	Download(ctx context.Context, fileID string) (data []byte, err error)
}

// RateLimitedError: 429 — back off until RetryAfter, cursor unmoved.
type RateLimitedError struct{ RetryAfter time.Duration }

func (e *RateLimitedError) Error() string {
	return fmt.Sprintf("box: rate limited, retry after %s", e.RetryAfter)
}

// TransientError: 5xx/timeout — back off with jitter and retry.
type TransientError struct{ Msg string }

func (e *TransientError) Error() string { return "box: transient: " + e.Msg }

// FatalError: shape/cap violations — never retry blindly.
type FatalError struct{ Msg string }

func (e *FatalError) Error() string { return "box: fatal: " + e.Msg }

// ScopeError: folder outside the bridge allow-list, or Box auth
// refused. Authorization failures, never retried.
type ScopeError struct{ Msg string }

func (e *ScopeError) Error() string { return "box: scope: " + e.Msg }

// ConfigError: the bridge itself is misconfigured (nil surface,
// invalid allow-list). Operator must fix the bridge.
type ConfigError struct{ Msg string }

func (e *ConfigError) Error() string { return "box: config: " + e.Msg }

// PollRequest asks the bridge for one listing page. Marker continues
// the in-flight scan only (gate 1); empty marker starts at the top.
type PollRequest struct {
	ConnectionID string `json:"connection_id"`
	FolderID     string `json:"folder_id"`
	Marker       string `json:"marker,omitempty"`
	Limit        int    `json:"limit,omitempty"`
}

// PollResponse is one page: metadata only, never file bytes.
type PollResponse struct {
	Entries    []BoxEntry `json:"entries"`
	NextMarker string     `json:"next_marker,omitempty"`
}

// DownloadRequest asks the bridge for one file's bytes.
type DownloadRequest struct {
	ConnectionID string `json:"connection_id"`
	FolderID     string `json:"folder_id"`
	FileID       string `json:"file_id"`
}

// DownloadResponse carries one file. Version echoes the listing-time
// etag: bytes are hashed at commit, and a mid-flight mutation is
// corrected by the next poll (new etag → new dedup key → re-fetch).
type DownloadResponse struct {
	Data    []byte `json:"data"`
	Version string `json:"version"`
}

func folderAllowed(allowList []string, folderID string) error {
	if err := orch.ValidateAllowList(allowList); err != nil {
		return &ConfigError{Msg: "invalid bridge allow-list"}
	}
	if folderID == "" {
		return &FatalError{Msg: "folder required"}
	}
	for _, a := range allowList {
		if a == folderID {
			return nil
		}
	}
	return &ScopeError{Msg: "folder outside bridge allow-list"}
}

// ServeListPage is the bridge-side page handler: allow-list the
// folder, list one page, enforce caps. Runs on the bridge sprite;
// Studio commits the result.
func ServeListPage(ctx context.Context, surface BoxSurface, allowList []string, req PollRequest) (PollResponse, error) {
	if surface == nil {
		return PollResponse{}, &ConfigError{Msg: "no box surface"}
	}
	if err := folderAllowed(allowList, req.FolderID); err != nil {
		return PollResponse{}, err
	}
	limit := req.Limit
	if limit <= 0 || limit > MaxPageEntries {
		limit = MaxPageEntries
	}
	entries, next, err := surface.ListFolder(ctx, req.FolderID, req.Marker, limit)
	if err != nil {
		return PollResponse{}, err
	}
	if len(entries) > limit {
		return PollResponse{}, &FatalError{Msg: "surface exceeded requested page limit"}
	}
	for _, e := range entries {
		if e.Type != "file" && e.Type != "folder" {
			return PollResponse{}, &FatalError{Msg: "unknown entry type"}
		}
		if e.ID == "" || e.Version == "" {
			return PollResponse{}, &FatalError{Msg: "entry lacks id/version"}
		}
		if e.Size < 0 {
			return PollResponse{}, &FatalError{Msg: "negative declared size"}
		}
	}
	return PollResponse{Entries: entries, NextMarker: next}, nil
}

// ServeDownload is the bridge-side download handler: allow-list the
// folder, fetch bytes, enforce the per-file cap.
func ServeDownload(ctx context.Context, surface BoxSurface, allowList []string, req DownloadRequest) (DownloadResponse, error) {
	if surface == nil {
		return DownloadResponse{}, &ConfigError{Msg: "no box surface"}
	}
	if err := folderAllowed(allowList, req.FolderID); err != nil {
		return DownloadResponse{}, err
	}
	if req.FileID == "" {
		return DownloadResponse{}, &FatalError{Msg: "file required"}
	}
	data, err := surface.Download(ctx, req.FileID)
	if err != nil {
		return DownloadResponse{}, err
	}
	if int64(len(data)) > artifact.MaxFileBytes {
		return DownloadResponse{}, &FatalError{Msg: "file exceeds per-file cap"}
	}
	return DownloadResponse{Data: data}, nil
}

// GatewayBoxClient is a BoxSurface over HTTP through the gateway
// proxy connection base (e.g.
// https://api.sprites.dev/v1/gateway/box/<handle>); the client
// appends the Box /2.0 paths itself. It sets no credentials: the
// gateway injects them.
type GatewayBoxClient struct {
	Base   string
	Client *http.Client
}

func (c *GatewayBoxClient) base() string {
	return strings.TrimSuffix(c.Base, "/")
}

func (c *GatewayBoxClient) http() *http.Client {
	if c.Client != nil {
		return c.Client
	}
	return &http.Client{Timeout: 30 * time.Second}
}

// ListFolder implements Box marker pagination: limit ≤ 1000 per API,
// clamped here to MaxPageEntries; empty nextMarker ends the scan.
func (c *GatewayBoxClient) ListFolder(ctx context.Context, folderID, marker string, limit int) ([]BoxEntry, string, error) {
	if folderID == "" {
		return nil, "", &FatalError{Msg: "folder required"}
	}
	if limit <= 0 || limit > MaxPageEntries {
		limit = MaxPageEntries
	}
	u := c.base() + "/2.0/folders/" + url.PathEscape(folderID) + "/items?limit=" + strconv.Itoa(limit) +
		"&fields=id,name,type,size,sha1,etag&marker=" + url.QueryEscape(marker)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, "", &FatalError{Msg: err.Error()}
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, "", &TransientError{Msg: err.Error()}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, MaxChunkBytes+1<<20))
	if err != nil {
		return nil, "", &TransientError{Msg: err.Error()}
	}
	if err := boxStatus(resp); err != nil {
		return nil, "", err
	}
	var body struct {
		Entries []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Type string `json:"type"`
			Size int64  `json:"size"`
			SHA1 string `json:"sha1"`
			Etag string `json:"etag"`
		} `json:"entries"`
		NextMarker string `json:"next_marker"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, "", &FatalError{Msg: "bad listing body"}
	}
	entries := make([]BoxEntry, 0, len(body.Entries))
	for _, e := range body.Entries {
		entries = append(entries, BoxEntry{ID: e.ID, Name: e.Name, Type: e.Type, Version: e.Etag, Size: e.Size, SHA1: e.SHA1})
	}
	return entries, body.NextMarker, nil
}

// Download fetches one file's bytes (capped at the per-file limit).
func (c *GatewayBoxClient) Download(ctx context.Context, fileID string) ([]byte, error) {
	if fileID == "" {
		return nil, &FatalError{Msg: "file required"}
	}
	u := c.base() + "/2.0/files/" + url.PathEscape(fileID) + "/content"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, &FatalError{Msg: err.Error()}
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, &TransientError{Msg: err.Error()}
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, artifact.MaxFileBytes+1))
	if err != nil {
		return nil, &TransientError{Msg: err.Error()}
	}
	if err := boxStatus(resp); err != nil {
		return nil, err
	}
	if int64(len(data)) > artifact.MaxFileBytes {
		return nil, &FatalError{Msg: "file exceeds per-file cap"}
	}
	return data, nil
}

// boxStatus maps HTTP outcomes to the intake taxonomy. Auth failures
// are fatal (no local fallback is attempted, ever); 429 honors
// Retry-After; 5xx is transient.
func boxStatus(resp *http.Response) error {
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return nil
	case resp.StatusCode == http.StatusTooManyRequests:
		retry := 60 * time.Second
		if s := resp.Header.Get("Retry-After"); s != "" {
			if n, err := strconv.Atoi(s); err == nil && n > 0 {
				retry = time.Duration(n) * time.Second
			}
		}
		return &RateLimitedError{RetryAfter: retry}
	case resp.StatusCode >= 500:
		return &TransientError{Msg: "status " + resp.Status}
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return &ScopeError{Msg: "box auth refused: " + resp.Status}
	default:
		return &FatalError{Msg: "box refused: " + resp.Status}
	}
}
