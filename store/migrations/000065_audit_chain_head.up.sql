-- 000065: lock-ordered audit-chain head (W4 writer fix).
--
-- CORRECTS the 000062 trigger linkage rule. 000062 linked each
-- insert to the MAX-ID row — but id allocation order is not
-- lock/commit order: a low-id txn committing after a high-id
-- txn links to the high row while the high row's id-siblings
-- dangle, forking the chain (proven: deterministic explicit-id
-- repro + natural 16-way race hit, tips [900050, 900128]).
-- The review's linearity induction was invalid at exactly this
-- step ("own id exceeds all committed ids" is false for late
-- committers). No verifier can fix a forked write path.
--
-- New rule: a durable per-tenant head hash
-- (app.audit_chain_head), read AND advanced under the SAME
-- advisory xact lock, in the SAME transaction as the event.
-- Chain order := lock order, independent of ids. Ids are
-- identifiers, never chain-ordering authority (inverted ids
-- along a chain are VALID — the 000064 verifier accepts them).
--
-- Table second: backfill runs BEFORE RLS is enabled (the
-- backfill reads all tenants; no privilege assumptions).
-- Writes restricted: app role gets SELECT/INSERT/UPDATE, NO
-- DELETE (append-only precedent); only the trigger writes
-- (mechanical grep test in audit_chain_links_test.go — Go
-- production code must never reference head writes).
--
-- Backfill contract: per tenant with hashed rows, the LIVE
-- 000064 verifier must report ZERO breaks first; else this
-- migration RAISES (fail closed — forked/malformed history
-- stops here for explicit remediation; NEVER pick a winner
-- or silently repair). Head := the single tip's hash.
--
-- PRE-APPLICATION (shared Neon, owner terminal): 000062's
-- application status there is UNVERIFIED from the agent side.
-- Sequence: (1) verify 000062 applied; (2) apply 000064;
-- (3) run app.verify_audit_chain per tenant (read-only) —
-- must be clean; (4) only then apply 000065. If any tenant
-- is forked, STOP and report (do not invent an ordering).
-- No production application is authorized by this file.

CREATE TABLE app.audit_chain_head (
  tenant_id TEXT PRIMARY KEY,
  head_hash TEXT NOT NULL CHECK (head_hash <> ''),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Backfill from the hash-linked graph (NEVER from MAX(id)):
-- verifier-clean first, then tip hash. Any malformed tenant
-- aborts the migration with its breaks listed.
DO $$
DECLARE
  r RECORD;
  tip_hash TEXT;
  n_breaks INT;
  sample TEXT;
BEGIN
  FOR r IN SELECT DISTINCT tenant_id FROM app.audit_events WHERE this_hash IS NOT NULL LOOP
    SELECT count(*) INTO n_breaks FROM app.verify_audit_chain(r.tenant_id);
    IF n_breaks > 0 THEN
      SELECT string_agg('row ' || bad_id || ': ' || reason, '; ' ORDER BY bad_id) INTO sample
      FROM app.verify_audit_chain(r.tenant_id);
      RAISE EXCEPTION 'audit head backfill refused: tenant % has a malformed chain (% breaks: %)',
        r.tenant_id, n_breaks, sample;
    END IF;
    SELECT t.this_hash INTO tip_hash FROM app.audit_events t
    WHERE t.tenant_id = r.tenant_id AND t.this_hash IS NOT NULL
      AND NOT EXISTS (SELECT 1 FROM app.audit_events c
        WHERE c.tenant_id = r.tenant_id AND c.this_hash IS NOT NULL AND c.prev_hash = t.this_hash);
    IF tip_hash IS NULL THEN
      RAISE EXCEPTION 'audit head backfill refused: tenant % verified clean but has no tip (logic error, refusing blindly)', r.tenant_id;
    END IF;
    INSERT INTO app.audit_chain_head (tenant_id, head_hash) VALUES (r.tenant_id, tip_hash);
  END LOOP;
END $$;

CREATE POLICY tenant_isolation ON app.audit_chain_head
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
ALTER TABLE app.audit_chain_head ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.audit_chain_head FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON app.audit_chain_head TO studio_app;

-- Trigger rewrite: head (not max id) determines the
-- predecessor. Same lock, same txn, same canonical bytes —
-- only the predecessor source changes. Same-txn multi-insert
-- chains via txn visibility; rollback retracts head and row
-- together (atomicity test-pinned).
CREATE OR REPLACE FUNCTION app.audit_chain_trigger() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
  pred TEXT;
  canon TEXT;
BEGIN
  PERFORM pg_advisory_xact_lock(hashtext('audit-chain-v1'), hashtext(NEW.tenant_id));
  SELECT t.head_hash INTO pred FROM app.audit_chain_head t
  WHERE t.tenant_id = NEW.tenant_id;
  NEW.prev_hash := COALESCE(pred, '');
  canon := ((to_jsonb(NEW) - 'prev_hash') - 'this_hash' - 'at')::text
    || '|' || EXTRACT(EPOCH FROM NEW.at)::text;
  NEW.this_hash := encode(digest(NEW.prev_hash || '|' || canon, 'sha256'), 'hex');
  INSERT INTO app.audit_chain_head AS h (tenant_id, head_hash, updated_at)
  VALUES (NEW.tenant_id, NEW.this_hash, now())
  ON CONFLICT (tenant_id) DO UPDATE SET head_hash = EXCLUDED.head_hash, updated_at = EXCLUDED.updated_at;
  RETURN NEW;
END;
$$;

-- Verifier cross-check (owner-directed 7th reason): on a
-- single-tip graph the head MUST equal the tip's hash.
-- Catches head/event divergence (superuser tamper with the
-- head row, backfill bugs, trigger bypass) that link-local
-- checks cannot see. Skipped unless exactly one tip (fork
-- findings already fire otherwise).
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
  tiphash TEXT;
  headhash TEXT;
BEGIN
  SELECT count(*) INTO n_hashed FROM app.audit_events t
  WHERE t.tenant_id = p_tenant AND t.this_hash IS NOT NULL;
  IF n_hashed = 0 THEN
    RETURN;
  END IF;

  FOR r IN SELECT t.id, t.prev_hash, t.this_hash,
      encode(digest(t.prev_hash || '|' || (((to_jsonb(t) - 'prev_hash') - 'this_hash') - 'at')::text || '|' || EXTRACT(EPOCH FROM t.at)::text, 'sha256'), 'hex') AS want
    FROM app.audit_events t
    WHERE t.tenant_id = p_tenant AND t.this_hash IS NOT NULL
  LOOP
    IF r.this_hash != r.want THEN
      bad_id := r.id; reason := 'content mismatch (updated?)'; RETURN NEXT;
    END IF;
  END LOOP;

  SELECT array_agg(id ORDER BY id) INTO root_ids FROM app.audit_events t
  WHERE t.tenant_id = p_tenant AND t.this_hash IS NOT NULL AND t.prev_hash = '';
  root_ids := COALESCE(root_ids, '{}');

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
      walk_root := dang_ids[1];
    END IF;
  ELSE
    walk_root := root_ids[1];
  END IF;

  FOR i IN 1 .. COALESCE(cardinality(dang_ids), 0) LOOP
    IF walk_root IS NOT NULL AND dang_ids[i] = walk_root THEN
      CONTINUE;
    END IF;
    SELECT left(t.prev_hash, 8) INTO hpref FROM app.audit_events t
    WHERE t.tenant_id = p_tenant AND t.id = dang_ids[i];
    bad_id := dang_ids[i];
    reason := 'dangling link: row ' || dang_ids[i] || ' prev ' || hpref || '... matches nothing';
    RETURN NEXT;
  END LOOP;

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
  ELSE
    SELECT t.this_hash INTO tiphash FROM app.audit_events t WHERE t.id = tip_ids[1];
    SELECT h.head_hash INTO headhash FROM app.audit_chain_head h WHERE h.tenant_id = p_tenant;
    IF headhash IS NULL THEN
      bad_id := tip_ids[1];
      reason := 'head mismatch: no head record for ' || n_hashed || ' hashed rows';
      RETURN NEXT;
    ELSIF headhash != tiphash THEN
      bad_id := tip_ids[1];
      reason := 'head mismatch: head ' || left(headhash, 8) || '... != tip ' || tip_ids[1] || ' ' || left(tiphash, 8) || '...';
      RETURN NEXT;
    END IF;
  END IF;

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
