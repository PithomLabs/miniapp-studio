-- 000044: Grant DELETE on orch_leases to studio_app. Release() deletes
-- rows the caller owns; the grant was omitted from 000038, leaving the
-- documented API broken under production grants (masked because tests run
-- as the owner role). Applied as a new migration: 000036-043 are already
-- live and must never be edited.
GRANT DELETE ON studio.orch_leases TO studio_app;
