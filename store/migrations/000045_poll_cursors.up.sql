-- 000045: W2 poll cursors (R1/R2/R12). One row per polled folder.
--
-- Gate-1 settlement: Box folder-listing has NO durable change feed.
-- The list `marker` paginates one scan only, and `stream_position`
-- belongs to the separate Events API (unused here). Every poll
-- restarts the listing from the beginning; new/changed files are
-- detected by Box file ID + version/etag through orch dedup.
-- page_checkpoint holds the within-scan marker and is NULL whenever
-- no scan is in flight — it must never be read as a change cursor.
--
-- No lease columns by design: orch_leases (kind 'cursor',
-- id connection/folder) is the single lease authority (v2 §7).
CREATE TABLE studio.poll_cursors (
  tenant_id        TEXT NOT NULL,
  connection_id    TEXT NOT NULL,
  folder_id        TEXT NOT NULL,
  next_poll_at     TIMESTAMPTZ NOT NULL,
  interval_seconds INTEGER NOT NULL DEFAULT 30,
  backoff_until    TIMESTAMPTZ,
  attempts         BIGINT NOT NULL DEFAULT 0,
  page_checkpoint  JSONB,
  last_scan_at     TIMESTAMPTZ,
  last_scan_files  BIGINT NOT NULL DEFAULT 0,
  notify_channel   TEXT NOT NULL DEFAULT '',
  notify_credential TEXT NOT NULL DEFAULT '',
  updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, connection_id, folder_id),
  CONSTRAINT poll_cursors_interval CHECK (interval_seconds > 0),
  CONSTRAINT poll_cursors_attempts CHECK (attempts >= 0)
);
CREATE INDEX poll_cursors_due_idx
  ON studio.poll_cursors (tenant_id, next_poll_at);
CREATE POLICY tenant_isolation ON studio.poll_cursors
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE studio.poll_cursors ENABLE ROW LEVEL SECURITY;
ALTER TABLE studio.poll_cursors FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON studio.poll_cursors TO studio_app;
