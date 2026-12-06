-- 000055 down: drop v2.2 SOS core tables (reverse dependency order).
-- Destroys Phase-0-only data; no production path depends on these yet.
DROP TABLE IF EXISTS studio.skill_versions;
DROP TABLE IF EXISTS studio.plans;
DROP TABLE IF EXISTS studio.intents;
DROP TABLE IF EXISTS studio.projects;
