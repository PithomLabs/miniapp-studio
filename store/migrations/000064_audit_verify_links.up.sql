-- 000064: link-ordered audit-chain verifier (W4-followup F1).
--
-- REPLACES app.verify_audit_chain(TEXT) ONLY. The trigger is
-- PROVEN correct (adversarial review §A1: lock-through-commit
-- + monotonic nextval ⇒ writer always maintains one linear
-- chain) and is NOT touched here — do not "fix" its
-- ORDER BY id DESC tip lookup (review §A3 verdict 3).
--
-- Why: the 000062 verifier walks id order (LAG OVER ORDER BY
-- id), but commit order can invert id order under concurrency
-- (higher id chains before a lower id commits — review §A1
-- adversarial schedule). The chain is linear; the verifier
-- false-positives. This replacement verifies LINK order per
-- the F2 10-point normative spec (review §A3):
--   1. recompute every this_hash (byte-identical canonical
--      expression — the trigger's text, with the row's OWN
--      stored prev_hash instead of positional LAG);
--   2. root uniqueness (0 iff empty; 2+ = fork);
--   3. reference integrity (dangling prev = break);
--   4. reachability from the single root via prev links
--      (recursive CTE over LINKS, not ids);
--   5. tip singularity (exactly one unreferenced-as-prev row);
--   6. duplicate this_hash refusal;
--   7. strict tenant scope on every predicate;
--   8. NULL policy: leading-NULL prologue skipped via the
--      suffix-root rule (0 roots + exactly 1 dangling row =
--      prologue suffix, verified from there); a NULL hole
--      (genesis present + dangling successor) refuses;
--   9. determinism: id orders PRESENTATION only, never linkage;
--  10. reason taxonomy: content mismatch / fork / dangling
--      link / disconnected / tip count / duplicate hash.
--
-- KNOWN RESIDUALS (disclosed, not defects of this change):
--   - Tip truncation (deleting the newest rows) is UNDETECTABLE
--     link-locally — no rows dangle. Detection needs out-of-band
--     tip anchoring (future design). The old matrix row claiming
--     predecessor-deletion detection is rescoped to INTERIOR
--     deletion only.
--   - Genesis truncation (deleting the oldest rows) is
--     indistinguishable from a pre-chain NULL prologue by
--     construction (unverifiable history is unverifiable).
--   - Canonical form keeps EXTRACT(EPOCH...)::text float
--     rendering (F5 deferred per owner condition: no trigger
--     change without new contradictory evidence; review §A5
--     found no live divergence — trigger and verifier share a
--     server/config in every current path).
--
-- NOTE (review §A5): 000062's header calls to_jsonb key order
-- "deterministic per server" — over-cautious; jsonb object keys
-- sort deterministically (length-then-lexicographic), stable
-- cross-server. Recorded here; 000062 is NEVER edited.

CREATE OR REPLACE FUNCTION app.verify_audit_chain(p_tenant TEXT)
RETURNS TABLE (bad_id BIGINT, reason TEXT)
LANGUAGE plpgsql STABLE
AS $$
DECLARE
  r RECORD;
  bid BIGINT;
  n_hashed INT;
  root_ids BIGINT[];
  dang_ids BIGINT[];
  tip_ids BIGINT[];
  walk_root BIGINT := NULL;
  hpref TEXT;
BEGIN
  SELECT count(*) INTO n_hashed FROM app.audit_events t
  WHERE t.tenant_id = p_tenant AND t.this_hash IS NOT NULL;
  IF n_hashed = 0 THEN
    RETURN; -- empty chain verifies clean (F2.8/9)
  END IF;

  -- 1. Recompute every row (trigger-identical expression,
  --    row's OWN stored prev — never positional).
  FOR r IN SELECT t.id, t.prev_hash, t.this_hash,
      encode(digest(t.prev_hash || '|' || (((to_jsonb(t) - 'prev_hash') - 'this_hash') - 'at')::text || '|' || EXTRACT(EPOCH FROM t.at)::text, 'sha256'), 'hex') AS want
    FROM app.audit_events t
    WHERE t.tenant_id = p_tenant AND t.this_hash IS NOT NULL
  LOOP
    IF r.this_hash != r.want THEN
      bad_id := r.id; reason := 'content mismatch (updated?)'; RETURN NEXT;
    END IF;
  END LOOP;

  -- 2. Roots.
  SELECT array_agg(id ORDER BY id) INTO root_ids FROM app.audit_events t
  WHERE t.tenant_id = p_tenant AND t.this_hash IS NOT NULL AND t.prev_hash = '';
  root_ids := COALESCE(root_ids, '{}');

  -- 3. Dangling prev links (non-root prev matching nothing).
  SELECT array_agg(id ORDER BY id) INTO dang_ids FROM app.audit_events t
  WHERE t.tenant_id = p_tenant AND t.this_hash IS NOT NULL AND t.prev_hash <> ''
    AND NOT EXISTS (SELECT 1 FROM app.audit_events p
      WHERE p.tenant_id = p_tenant AND p.this_hash IS NOT NULL AND p.this_hash = t.prev_hash);
  dang_ids := COALESCE(dang_ids, '{}');

  IF cardinality(root_ids) > 1 THEN
    FOR i IN 1 .. cardinality(root_ids) LOOP
      bad_id := root_ids[i];
      reason := 'fork: ' || cardinality(root_ids) || ' roots [' || array_to_string(root_ids, ', ') || ']';
      RETURN NEXT;
    END LOOP;
  ELSIF cardinality(root_ids) = 0 THEN
    IF cardinality(dang_ids) = 1 THEN
      walk_root := dang_ids[1]; -- suffix-root (prologue) mode
    END IF;
    -- Else (0 roots + 0/2+ dangling): no walk root; the
    -- dangling rows report below and the tip check fires
    -- (0-tip cycle) — no silent pass either way.
  ELSE
    walk_root := root_ids[1];
  END IF;

  FOR i IN 1 .. COALESCE(cardinality(dang_ids), 0) LOOP
    IF walk_root IS NOT NULL AND dang_ids[i] = walk_root THEN
      CONTINUE; -- the suffix root itself (prologue), not a break
    END IF;
    SELECT left(t.prev_hash, 8) INTO hpref FROM app.audit_events t
    WHERE t.tenant_id = p_tenant AND t.id = dang_ids[i];
    bad_id := dang_ids[i];
    reason := 'dangling link: row ' || dang_ids[i] || ' prev ' || hpref || '... matches nothing';
    RETURN NEXT;
  END LOOP;

  -- 4. Reachability from the single walk root (links only).
  IF walk_root IS NOT NULL THEN
    FOR r IN WITH RECURSIVE walk(h) AS (
        SELECT t.this_hash FROM app.audit_events t WHERE t.id = walk_root
        UNION
        SELECT c.this_hash FROM app.audit_events c JOIN walk w ON c.prev_hash = w.h
        WHERE c.tenant_id = p_tenant AND c.this_hash IS NOT NULL
      )
      SELECT t.id FROM app.audit_events t
      WHERE t.tenant_id = p_tenant AND t.this_hash IS NOT NULL
        AND t.this_hash NOT IN (SELECT h FROM walk)
      ORDER BY t.id
    LOOP
      bad_id := r.id;
      reason := 'disconnected: row ' || r.id || ' unreachable from chain root';
      RETURN NEXT;
    END LOOP;
  END IF;

  -- 5. Tip singularity.
  SELECT array_agg(t.id ORDER BY t.id) INTO tip_ids FROM app.audit_events t
  WHERE t.tenant_id = p_tenant AND t.this_hash IS NOT NULL
    AND NOT EXISTS (SELECT 1 FROM app.audit_events c
      WHERE c.tenant_id = p_tenant AND c.this_hash IS NOT NULL AND c.prev_hash = t.this_hash);
  tip_ids := COALESCE(tip_ids, '{}');
  IF cardinality(tip_ids) != 1 THEN
    IF cardinality(tip_ids) = 0 THEN
      SELECT min(id) INTO bid FROM app.audit_events t
      WHERE t.tenant_id = p_tenant AND t.this_hash IS NOT NULL;
      bad_id := bid;
      reason := 'tip count: 0 tips over ' || n_hashed || ' hashed rows (cycle?)';
      RETURN NEXT;
    ELSE
      FOR i IN 1 .. cardinality(tip_ids) LOOP
        bad_id := tip_ids[i];
        reason := 'tip count: ' || cardinality(tip_ids) || ' tips [' || array_to_string(tip_ids, ', ') || ']';
        RETURN NEXT;
      END LOOP;
    END IF;
  END IF;

  -- 6. Duplicate hashes (impossible via the trigger — id is
  --    inside the canonical bytes — so always tampering).
  FOR r IN SELECT t.this_hash AS h, array_agg(t.id ORDER BY t.id) AS ids
    FROM app.audit_events t
    WHERE t.tenant_id = p_tenant AND t.this_hash IS NOT NULL
    GROUP BY t.this_hash HAVING count(*) > 1
  LOOP
    FOR j IN 1 .. cardinality(r.ids) LOOP
      bad_id := (r.ids)[j];
      reason := 'duplicate hash ' || left(r.h, 8) || '... on rows [' || array_to_string(r.ids, ', ') || ']';
      RETURN NEXT;
    END LOOP;
  END LOOP;
  RETURN;
END;
$$;

GRANT EXECUTE ON FUNCTION app.verify_audit_chain(TEXT) TO studio_app;
