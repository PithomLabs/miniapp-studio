-- 000063 down: drop the promotions ledger. Resume
-- anchors go with it (in-flight promotions must restart
-- from a fresh key after a down-migration — never silently
-- resume against a rolled-back schema).

DROP TABLE IF EXISTS studio.promotions;
