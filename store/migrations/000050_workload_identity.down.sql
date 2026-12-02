-- Down-only for dev/run databases.
DROP FUNCTION IF EXISTS studio.workload_binding_upsert(TEXT, TEXT, BOOLEAN);
DROP FUNCTION IF EXISTS studio.workload_identity_revoke(TEXT);
DROP FUNCTION IF EXISTS studio.workload_identity_issue(TEXT, TEXT, TEXT, TEXT, TIMESTAMPTZ);
DROP FUNCTION IF EXISTS studio.workload_identity_lookup(TEXT);
DROP TABLE IF EXISTS studio.workload_identities;
DROP TABLE IF EXISTS studio.workload_bindings;
