package intake

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

// SlackTimestampWindow is the replay freshness bound (Slack's own
// guidance: rejectabs older than 5 minutes).
const SlackTimestampWindow = 5 * time.Minute

// MaxSlackBody caps inbound event bodies (events are small JSON;
// bulk never rides the event path).
const MaxSlackBody = 1 << 20

// VerifySlackSignature checks the X-Slack-Signature HMAC
// (v0=hex(hmac("v0:{ts}:{body}"))) and timestamp freshness. Pure.
func VerifySlackSignature(secret []byte, timestamp, signature string, body []byte, now time.Time) error {
	if len(secret) == 0 {
		return fmt.Errorf("intake: slack signing unconfigured")
	}
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || ts <= 0 {
		return fmt.Errorf("intake: bad slack timestamp")
	}
	age := now.Unix() - ts
	if age > int64(SlackTimestampWindow.Seconds()) || age < -60 {
		return fmt.Errorf("intake: stale slack event")
	}
	mac := hmac.New(sha256.New, secret)
	fmt.Fprintf(mac, "v0:%s:", timestamp)
	mac.Write(body)
	want := "v0=" + hex.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(want), []byte(signature)) != 1 {
		return fmt.Errorf("intake: slack signature mismatch")
	}
	return nil
}

// SlackEvent is the parsed subset W2 acts on. NOTE: envelope/slack.go
// validates the W3 approval-via-Slack shape (command proofs); this is
// the raw Events API shape — different surface, different validator.
type SlackEvent struct {
	Type      string `json:"type"`
	EventID   string `json:"event_id"`
	TeamID    string `json:"team_id"`
	Challenge string `json:"challenge,omitempty"`
	Event     struct {
		Type    string `json:"type"`
		User    string `json:"user"`
		Text    string `json:"text"`
		Channel string `json:"channel"`
		Thread  string `json:"thread_ts"`
		TS      string `json:"ts"`
	} `json:"event"`
}

// ParseSlackEvent strict-decodes one event body. Unknown fields are
// refused (Slack adds fields often; explicit update beats silent
// drift).
func ParseSlackEvent(body []byte) (SlackEvent, error) {
	var e SlackEvent
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		return SlackEvent{}, parseSlackErr(err)
	}
	if e.Type != "url_verification" && e.Type != "event_callback" {
		return SlackEvent{}, fmt.Errorf("intake: unsupported slack type")
	}
	return e, nil
}

// parseSlackErr sanitizes decode failures: encoding/json errors echo
// input (unknown field names, offending values), so only the failure
// KIND plus our own struct path survive — never caller bytes.
func parseSlackErr(err error) error {
	var syn *json.SyntaxError
	if errors.As(err, &syn) {
		return fmt.Errorf("intake: bad slack body: syntax at offset %d", syn.Offset)
	}
	var ute *json.UnmarshalTypeError
	if errors.As(err, &ute) {
		return fmt.Errorf("intake: bad slack body: type for %s", ute.Field)
	}
	if strings.Contains(err.Error(), "unknown field") {
		return fmt.Errorf("intake: bad slack body: unknown field")
	}
	return fmt.Errorf("intake: bad slack body")
}

// ActorBinding is one resolved row: tenant + scope + broker
// credential name for outbound posts to this installation.
type ActorBinding struct {
	Tenant     string
	TaskScope  string
	Credential string
}

// ResolveActor maps (team, user) to bindings via the definer lookup.
// Zero rows = unknown actor = deny (callers must not default).
func ResolveActor(ctx context.Context, pool *pgxpool.Pool, teamID, userID string) ([]ActorBinding, error) {
	if pool == nil {
		return nil, fmt.Errorf("intake: resolve requires a pool")
	}
	if teamID == "" || userID == "" {
		return nil, fmt.Errorf("intake: team and user required")
	}
	rows, err := pool.Query(ctx, `SELECT tenant_id, task_scope, credential FROM studio.slack_binding_for_actor($1, $2)`, teamID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ActorBinding
	for rows.Next() {
		var b ActorBinding
		if err := rows.Scan(&b.Tenant, &b.TaskScope, &b.Credential); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// SlackPostKind is the outbox kind for outbound Slack messages.
const SlackPostKind = "slack-post"

// IngestEvent records one verified event durably: dedup by provider
// event ID (Slack retries on slow/5xx — retries collapse here). Runs
// in the resolved tenant scope. inserted=false means a redelivery.
//
// P3-3: ingest deliberately enqueues NOTHING. An earlier revision
// wrote the raw event to a slack-event outbox row that no worker
// ever claimed — unbounded queued growth of human message text
// outside the canary audit. Answers journal directly (see
// AnswerClarification); the dedup row is the only persisted trace.
func IngestEvent(ctx context.Context, pool *pgxpool.Pool, tenant, eventID string) (inserted bool, err error) {
	if pool == nil {
		return false, fmt.Errorf("intake: ingest requires a pool")
	}
	if !orch.ValidTenantID(tenant) || eventID == "" {
		return false, fmt.Errorf("intake: ingest requires tenant + event id")
	}
	err = store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		ok, _, err := orch.TryInsert(ctx, tx, tenant, orch.DedupKey("slack-event", eventID), []byte(`{"seen":true}`))
		if err != nil {
			return err
		}
		inserted = ok
		return nil
	})
	return inserted, err
}

// ClarifyKind is the outbox kind for clarification notifications.
const ClarifyKind = "slack-clarify"

// RequestClarification journals one question on the spine (under the
// cursor lease — tasks do not exist yet; W3 finds questions via
// ListSince on the cursor) and enqueues its Slack notification. The
// answer path (AnswerClarification) matches by channel+thread.
func RequestClarification(ctx context.Context, pool *pgxpool.Pool, tenant, owner string, epoch int64, conn, folder, questionID, question string) error {
	if pool == nil {
		return fmt.Errorf("intake: clarify requires a pool")
	}
	if !orch.ValidTenantID(tenant) || conn == "" || folder == "" || questionID == "" {
		return fmt.Errorf("intake: clarify requires tenant/cursor/question")
	}
	return store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		// Marshal the consuming struct, never a hand-built map: map
		// keys drifted from ClarifyPayload tags once (silent empty
		// routing) and the compiler cannot catch a repeat.
		q, _ := json.Marshal(ClarifyPayload{ConnectionID: conn, FolderID: folder, QuestionID: questionID, Question: question})
		if _, err := orch.Append(ctx, tx, tenant, CursorLeaseKind, scopeID(conn, folder), orch.JournalEffect, owner, epoch, q); err != nil {
			return err
		}
		_, _, err := orch.Enqueue(ctx, tx, tenant, orch.DedupKey("clarify", conn, folder, questionID), ClarifyKind, q)
		return err
	})
}

// ClarifyPayload is the slack-clarify job body.
type ClarifyPayload struct {
	ConnectionID string `json:"connection_id"`
	FolderID     string `json:"folder_id"`
	QuestionID   string `json:"question_id"`
	Question     string `json:"question"`
}

// ClarifyOnce claims one clarification job and routes it to Slack:
// look up the cursor's notify_channel/credential; if either is empty
// the question stays durable on the spine (journal + Done clarify
// job) and completes WITHOUT posting — the Done job row plus the
// absent post job is the queryable record (no journal marker is
// written: ClarifyOnce holds no lease to journal under, and
// acquiring one here could contend with the poll worker). Otherwise
// enqueue a slack-post job and complete. The question text (names +
// digests + question, never contents) is the human surface by design
// — see the S7 audit scope.
func ClarifyOnce(ctx context.Context, pool *pgxpool.Pool, tenant, claimer string, claimTTLSeconds int64) (claimed bool, err error) {
	if pool == nil {
		return false, fmt.Errorf("intake: clarify requires a pool")
	}
	if !orch.ValidTenantID(tenant) {
		return false, fmt.Errorf("intake: invalid tenant")
	}
	var job orch.OutboxItem
	err = store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		got, err := orch.ClaimKind(ctx, tx, tenant, claimer, ClarifyKind, 1, claimTTLSeconds)
		if err != nil {
			return err
		}
		if len(got) == 0 {
			return nil
		}
		job = got[0]
		return nil
	})
	if err != nil {
		return false, err
	}
	if job.ID == 0 {
		return false, nil
	}
	settle := func(terminal bool, reason string) (bool, error) {
		detail, _ := json.Marshal(map[string]string{"job": fmt.Sprint(job.ID), "reason": reason})
		err := store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
			if err := orch.Fail(ctx, tx, job.ID, terminal); err != nil {
				return err
			}
			if terminal {
				_, _, err := orch.Record(ctx, tx, tenant, "clarify", fmt.Sprint(job.ID), fmt.Sprintf("clarify:%d", job.ID), detail)
				return err
			}
			return nil
		})
		return true, err
	}
	var payload ClarifyPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return settle(true, fmt.Sprintf("bad payload: %v", err))
	}
	var channel, credential string
	err = store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT notify_channel, notify_credential FROM studio.poll_cursors WHERE tenant_id = $1 AND connection_id = $2 AND folder_id = $3`,
			tenant, payload.ConnectionID, payload.FolderID).Scan(&channel, &credential); err != nil {
			return err
		}
		if channel == "" || credential == "" {
			return nil
		}
		post, _ := json.Marshal(SlackPostPayload{Channel: channel, Text: payload.Question, Credential: credential})
		_, _, err := orch.Enqueue(ctx, tx, tenant, orch.DedupKey("clarify-post", payload.QuestionID), SlackPostKind, post)
		return err
	})
	if err != nil {
		return settle(true, fmt.Sprintf("route: %v", err))
	}
	if err := store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		return orch.Done(ctx, tx, job.ID)
	}); err != nil {
		return true, err
	}
	return true, nil
}

// AnswerPayload is the journaled answer shape (W3 parses this).
type AnswerPayload struct {
	Channel string `json:"channel"`
	Thread  string `json:"thread"`
	User    string `json:"user"`
	Text    string `json:"text"`
}

// AnswerClarification records one human answer durably: dedup by
// event ts (Slack retries a 500 — retries must not duplicate rows),
// then thread lease (ordered, fenced) + journal append. W3 consumes
// answers via ListSince; W2 never acts on task state itself.
func AnswerClarification(ctx context.Context, pool *pgxpool.Pool, tenant, channel, thread, userID, ts, text string) error {
	if pool == nil {
		return fmt.Errorf("intake: answer requires a pool")
	}
	if !orch.ValidTenantID(tenant) || channel == "" || thread == "" || userID == "" || ts == "" {
		return fmt.Errorf("intake: answer requires tenant/channel/thread/user/ts")
	}
	return store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		ok, _, err := orch.TryInsert(ctx, tx, tenant, orch.DedupKey("slack-answer", channel, thread, ts), []byte(`{"seen":true}`))
		if err != nil {
			return err
		}
		if !ok {
			return nil
		}
		l, err := orch.Acquire(ctx, tx, tenant, "slack-thread", scopeID(channel, thread), "slack-ingress", 60)
		if err != nil {
			return err
		}
		a, _ := json.Marshal(AnswerPayload{Channel: channel, Thread: thread, User: userID, Text: text})
		_, err = orch.Append(ctx, tx, tenant, "slack-thread", scopeID(channel, thread), orch.JournalEffect, l.Owner, l.Epoch, a)
		return err
	})
}

// PostMessage posts one chat message. Token is passed per call
// (broker-minted by the worker — intake never fetches credentials).
// 429 honors Retry-After; auth failures are fatal; transport/5xx
// transient. Text is sender-composed (IDs/status only, never prompt
// bytes — enforced by the S7 audit, not this function).
// DefaultPostClient bounds ad-hoc posts (P3-5): callers SHOULD pass
// their own client, but a nil client must never mean unbounded.
var DefaultPostClient = &http.Client{Timeout: 30 * time.Second}

func PostMessage(ctx context.Context, client *http.Client, apiBase, token, channel, thread, text string) (string, error) {
	if client == nil {
		client = DefaultPostClient
	}
	if token == "" || channel == "" || text == "" {
		return "", &FatalError{Msg: "post requires token/channel/text"}
	}
	if apiBase == "" {
		apiBase = "https://slack.com/api"
	}
	body, _ := json.Marshal(map[string]string{"channel": channel, "text": text, "thread_ts": thread})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiBase+"/chat.postMessage", bytes.NewReader(body))
	if err != nil {
		return "", &FatalError{Msg: err.Error()}
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", &TransientError{Msg: err.Error()}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", &TransientError{Msg: err.Error()}
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		retry := 60 * time.Second
		if s := resp.Header.Get("Retry-After"); s != "" {
			if n, err := strconv.Atoi(s); err == nil && n > 0 {
				retry = time.Duration(n) * time.Second
			}
		}
		return "", &RateLimitedError{RetryAfter: retry}
	}
	var decoded struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
		TS    string `json:"ts"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return "", &TransientError{Msg: "bad post body"}
	}
	if !decoded.OK {
		switch decoded.Error {
		case "invalid_auth", "account_inactive", "token_revoked", "not_authed":
			return "", &ScopeError{Msg: "slack auth refused: " + decoded.Error}
		default:
			return "", &FatalError{Msg: "slack refused: " + decoded.Error}
		}
	}
	return decoded.TS, nil
}

// TokenSource mints one outbound token per call (broker-backed in
// production — never a stored secret in intake).
type TokenSource interface {
	Token(ctx context.Context, tenant, credential string) (string, error)
}

// SlackPostPayload is the slack-post job body.
type SlackPostPayload struct {
	Channel    string `json:"channel"`
	Thread     string `json:"thread,omitempty"`
	Text       string `json:"text"`
	Credential string `json:"credential"`
}

// MaxPostAttempts bounds poison-post retries.
const MaxPostAttempts = 10

// PostOnce claims one slack-post job, mints its token, and posts.
// Claimed=false means no job awaited. Rate-limit → requeue (Slack
// backoff is implicit — attempts pace via claim TTL); auth/shape →
// terminal + UNKNOWN.
func PostOnce(ctx context.Context, pool *pgxpool.Pool, tenant, claimer string, claimTTLSeconds int64, src TokenSource, post func(ctx context.Context, token, channel, thread, text string) (string, error)) (claimed bool, err error) {
	if pool == nil || src == nil || post == nil {
		return false, fmt.Errorf("intake: post requires pool, token source, and sender")
	}
	if !orch.ValidTenantID(tenant) {
		return false, fmt.Errorf("intake: invalid tenant")
	}
	var job orch.OutboxItem
	err = store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		got, err := orch.ClaimKind(ctx, tx, tenant, claimer, SlackPostKind, 1, claimTTLSeconds)
		if err != nil {
			return err
		}
		if len(got) == 0 {
			return nil
		}
		job = got[0]
		return nil
	})
	if err != nil {
		return false, err
	}
	if job.ID == 0 {
		return false, nil
	}
	settle := func(terminal bool, reason string) (bool, error) {
		detail, _ := json.Marshal(map[string]string{"job": fmt.Sprint(job.ID), "reason": reason})
		err := store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
			if err := orch.Fail(ctx, tx, job.ID, terminal); err != nil {
				return err
			}
			if terminal {
				_, _, err := orch.Record(ctx, tx, tenant, "slack-post", fmt.Sprint(job.ID), fmt.Sprintf("slack-post:%d", job.ID), detail)
				return err
			}
			return nil
		})
		return true, err
	}
	var payload SlackPostPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return settle(true, fmt.Sprintf("bad payload: %v", err))
	}
	posted_attempts, err := attempts(ctx, pool, tenant, job.ID)
	if err != nil {
		return true, fmt.Errorf("intake: attempts unreadable: %w", err)
	}
	if posted_attempts >= MaxPostAttempts {
		return settle(true, "attempt cap exceeded")
	}
	token, err := src.Token(ctx, tenant, payload.Credential)
	if err != nil {
		// Broker outages requeue (cap bounds poison); only the cap
		// terminals (P3-4).
		return settle(false, fmt.Sprintf("token: %v", err))
	}
	if _, err := post(ctx, token, payload.Channel, payload.Thread, payload.Text); err != nil {
		var rl *RateLimitedError
		var te *TransientError
		switch {
		case errors.As(err, &rl), errors.As(err, &te):
			return settle(false, "transient")
		default:
			return settle(true, err.Error())
		}
	}
	if err := store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		return orch.Done(ctx, tx, job.ID)
	}); err != nil {
		return true, err
	}
	return true, nil
}
