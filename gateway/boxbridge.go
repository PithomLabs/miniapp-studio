package gateway

// W2 Studio-side bridge transport: an intake.Bridge over the signed
// gateway protocol. Single attempt per call (Retries 0): retry policy
// belongs to the poll worker (cursor backoff), not the transport.
// CallError statuses map back onto the intake taxonomy; the Box
// Retry-After survives in the 503 body. For bridge commands the
// envelope BuildID carries the bridge ID (session-less commands
// ignore it); the bridge URL is explicit config, never resolved from
// the request.

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/PithomLabs/miniapp-studio/intake"
)

// BoxBridge is an intake.Bridge speaking to one bridge sprite.
type BoxBridge struct {
	Client   *Client
	Key      []byte
	URL      string
	BridgeID string
}

// NewBoxBridge builds the production transport: 60s timeout for
// multi-MB downloads, no transport retries (worker owns retry).
func NewBoxBridge(url string, key []byte, bridgeID string) *BoxBridge {
	return &BoxBridge{
		Client:   &Client{Timeout: 60 * time.Second, Retries: 0},
		Key:      key,
		URL:      url,
		BridgeID: bridgeID,
	}
}

func (b *BoxBridge) ListPage(ctx context.Context, req intake.PollRequest) (intake.PollResponse, error) {
	out, err := b.Client.Send(ctx, b.URL, b.Key, b.BridgeID, CmdBoxPollPage, map[string]any{
		"connection_id": req.ConnectionID, "folder_id": req.FolderID,
		"marker": req.Marker, "limit": req.Limit,
	})
	if err != nil {
		return intake.PollResponse{}, mapCallError(err)
	}
	raw, _ := json.Marshal(out)
	var resp intake.PollResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return intake.PollResponse{}, &intake.TransientError{Msg: "bad page body"}
	}
	return resp, nil
}

func (b *BoxBridge) Download(ctx context.Context, req intake.DownloadRequest) (intake.DownloadResponse, error) {
	out, err := b.Client.Send(ctx, b.URL, b.Key, b.BridgeID, CmdBoxDownload, map[string]any{
		"connection_id": req.ConnectionID, "folder_id": req.FolderID,
		"file_id": req.FileID,
	})
	if err != nil {
		return intake.DownloadResponse{}, mapCallError(err)
	}
	raw, _ := json.Marshal(out)
	var resp intake.DownloadResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return intake.DownloadResponse{}, &intake.TransientError{Msg: "bad download body"}
	}
	return resp, nil
}

// mapCallError restores the intake taxonomy from transport outcomes.
// 2xx-unreadable is transient here (list/download are read-only, so a
// retry cannot double-apply); anything unshaped fails closed as fatal.
func mapCallError(err error) error {
	ce, ok := err.(*CallError)
	if !ok {
		return &intake.TransientError{Msg: err.Error()}
	}
	switch {
	case ce.Status == 503:
		if ce.Body != nil {
			if n, ok := ce.Body["retry_after_seconds"].(float64); ok && n > 0 {
				return &intake.RateLimitedError{RetryAfter: time.Duration(n) * time.Second}
			}
		}
		return &intake.TransientError{Msg: "bridge unavailable"}
	case ce.Status == 403:
		return &intake.ScopeError{Msg: fmt.Sprint(codeMsg(ce))}
	case ce.Status >= 200 && ce.Status < 300:
		return &intake.TransientError{Msg: "unreadable success"}
	case ce.Status >= 500:
		return &intake.TransientError{Msg: fmt.Sprint(codeMsg(ce))}
	default:
		return &intake.FatalError{Msg: fmt.Sprint(codeMsg(ce))}
	}
}

func codeMsg(ce *CallError) any {
	if ce.Body != nil {
		if m, ok := ce.Body["error"]; ok {
			return m
		}
	}
	return ce.Error()
}
