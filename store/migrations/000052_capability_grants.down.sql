-- Down-only for dev/run databases.
DROP FUNCTION IF EXISTS studio.grant_subject_check(TEXT, TEXT, TEXT);
DROP TABLE IF EXISTS studio.capability_grants;
