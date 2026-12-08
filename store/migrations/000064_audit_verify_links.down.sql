-- 000064 down: restore the 000062 id-ordered verifier VERBATIM.
--
-- The function body below is byte-identical to
-- store/migrations/000062_audit_chain.up.sql (do not
-- "improve" it here). Downgrade restores the id-ordered
-- false-positive behavior under concurrency — acceptable
-- for a down path (downgrade is a last resort, never
-- routine), documented so no one mistakes it for a fix.
-- The trigger is untouched in both directions (it was
-- never modified by 000064).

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
