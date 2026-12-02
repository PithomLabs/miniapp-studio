package gateway

// W2 bridge-side Box poll handlers. The bridge sprite serves listing
// pages and file bytes through its proxy surface; Studio commits.
// Status contract (mirrored by the Studio adapter): 2xx page/bytes;
// 503 transient or rate-limited (body may carry retry_after_seconds);
// 403 scope/auth; 500 bridge misconfigured; 400 shape/cap refusal.

import (
	"context"
	"errors"
	"net/http"

	"github.com/PithomLabs/miniapp-studio/intake"
)

func (s *Server) boxPollPage(ctx context.Context, payload map[string]any) (int, []byte) {
	limit := 0
	if n, ok := payload["limit"].(float64); ok {
		limit = int(n)
	}
	resp, err := intake.ServeListPage(ctx, s.BoxSurface, s.BoxAllowList, intake.PollRequest{
		ConnectionID: strField(payload, "connection_id"),
		FolderID:     strField(payload, "folder_id"),
		Marker:       strField(payload, "marker"),
		Limit:        limit,
	})
	if err != nil {
		return boxErrStatus(err)
	}
	return http.StatusOK, commandBody(resp)
}

func (s *Server) boxDownload(ctx context.Context, payload map[string]any) (int, []byte) {
	resp, err := intake.ServeDownload(ctx, s.BoxSurface, s.BoxAllowList, intake.DownloadRequest{
		ConnectionID: strField(payload, "connection_id"),
		FolderID:     strField(payload, "folder_id"),
		FileID:       strField(payload, "file_id"),
	})
	if err != nil {
		return boxErrStatus(err)
	}
	return http.StatusOK, commandBody(resp)
}

func boxErrStatus(err error) (int, []byte) {
	var rl *intake.RateLimitedError
	var te *intake.TransientError
	var se *intake.ScopeError
	var ce *intake.ConfigError
	switch {
	case errors.As(err, &rl):
		return http.StatusServiceUnavailable, commandBody(map[string]any{
			"error": "rate_limited", "code": "rate_limited",
			"retry_after_seconds": int(rl.RetryAfter.Seconds()),
		})
	case errors.As(err, &te):
		return http.StatusServiceUnavailable, commandError("transient", te.Msg)
	case errors.As(err, &se):
		return http.StatusForbidden, commandError("scope", se.Msg)
	case errors.As(err, &ce):
		return http.StatusInternalServerError, commandError("bridge_config", ce.Msg)
	default:
		return http.StatusBadRequest, commandError("refused", err.Error())
	}
}
