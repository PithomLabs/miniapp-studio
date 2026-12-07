-- 000062: audit hash chain (W4/NSP-04).
--
-- Appends prev_hash/this_hash to app.audit_events, maintained by a
-- BEFORE INSERT trigger (writers include the external miniapp audit
-- Service, so the chain MUST live in the database, not Go code):
-- per-tenant advisory xact lock serializes appends (no forks);
-- this_hash = sha256(prev || '|' || canonical row sans hashes/epoch).
-- Canonical form = to_jsonb(row minus hash cols minus at) + epoch(at):
-- to_jsonb key order is deterministic per server, and epoch text is
-- timezone-independent, so no session config can skew the chain.
-- Verification (app.verify_audit_chain) recomputes with the IDENTICAL
-- expression on the SAME server: no cross-language canonicalization
-- risk, ever.
--
-- Honest guarantee: detects post-hoc update/delete/reorder by any
-- writer that does not maintain the chain. A superuser who rewrites
-- rows AND recomputes the chain forward is undetectable by
-- construction (out-of-band tip anchoring is future work, not
-- claimed here). Pre-chain rows keep NULL links (verified
-- prologue: skipped, never false-positive).
--
-- Requires pgcrypto (Neon-allowlisted; stock PG18). The down
-- migration deliberately does NOT drop the extension (shared).

CREATE EXTENSION IF NOT EXISTS pgcrypto;

ALTER TABLE app.audit_events
  ADD COLUMN prev_hash TEXT,
  ADD COLUMN this_hash TEXT;

CREATE OR REPLACE FUNCTION app.audit_chain_trigger() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
  pred TEXT;
  canon TEXT;
BEGIN
  PERFORM pg_advisory_xact_lock(hashtext('audit-chain-v1'), hashtext(NEW.tenant_id));
  SELECT t.this_hash INTO pred FROM app.audit_events t
  WHERE t.tenant_id = NEW.tenant_id AND t.this_hash IS NOT NULL
  ORDER BY t.id DESC LIMIT 1;
  NEW.prev_hash := COALESCE(pred, '');
  canon := ((to_jsonb(NEW) - 'prev_hash') - 'this_hash' - 'at')::text
    || '|' || EXTRACT(EPOCH FROM NEW.at)::text;
  NEW.this_hash := encode(digest(NEW.prev_hash || '|' || canon, 'sha256'), 'hex');
  RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS audit_chain_bi ON app.audit_events;
CREATE TRIGGER audit_chain_bi BEFORE INSERT ON app.audit_events
FOR EACH ROW EXECUTE FUNCTION app.audit_chain_trigger();

CREATE OR REPLACE FUNCTION app.verify_audit_chain(p_tenant TEXT)
RETURNS TABLE (bad_id BIGINT, reason TEXT)
LANGUAGE sql STABLE
AS $$
  WITH ordered AS (
    SELECT t.id,
           t.prev_hash,
           t.this_hash,
           LAG(t.this_hash) OVER (ORDER BY t.id) AS pred_hash,
           encode(digest(
             COALESCE(LAG(t.this_hash) OVER (ORDER BY t.id), '') || '|' ||
             (((to_jsonb(t) - 'prev_hash') - 'this_hash') - 'at')::text || '|' ||
             EXTRACT(EPOCH FROM t.at)::text,
             'sha256'), 'hex') AS recomputed
    FROM app.audit_events t
    WHERE t.tenant_id = p_tenant AND t.this_hash IS NOT NULL
  )
  SELECT id,
    CASE
      WHEN prev_hash IS DISTINCT FROM COALESCE(pred_hash, '') THEN 'linkage break (deleted/reordered predecessor?)'
      WHEN this_hash != recomputed THEN 'content mismatch (updated?)'
    END
  FROM ordered
  WHERE (prev_hash IS DISTINCT FROM COALESCE(pred_hash, ''))
     OR this_hash != recomputed;
$$;

GRANT EXECUTE ON FUNCTION app.verify_audit_chain(TEXT) TO studio_app;
